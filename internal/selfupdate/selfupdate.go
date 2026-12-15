// Package selfupdate implements `adb-mcp update`: fetch the latest GitHub
// release, verify its checksum, and atomically replace the running binary.
// It mirrors what install.sh does, so an installed binary can update itself
// without Go, curl scripts, or a package manager.
package selfupdate

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/iksnerd/adb-mcp/internal/concurrent"
)

const repo = "iksnerd/adb-mcp"

// maxArchiveBytes bounds release downloads (and the extracted binary) so a
// compromised or corrupted release can't OOM the updater. Real archives are
// a few MB.
const maxArchiveBytes = 200 << 20

// Run checks the latest release and, when it is newer than currentVersion,
// downloads, verifies, and installs it over the running executable. Progress
// goes to out.
func Run(ctx context.Context, currentVersion string, out io.Writer) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate running binary: %w", err)
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return fmt.Errorf("resolve running binary path: %w", err)
	}
	if pluginManaged(exe) {
		return fmt.Errorf("%s is the server the Claude plugin's launcher keeps; it re-checks that file against the checksum pinned in the plugin and would undo an update. Update the plugin instead (/plugin update adb-mcp), or install adb-mcp separately with install.sh", exe)
	}

	client := &http.Client{Timeout: 120 * time.Second}

	tag, err := latestTag(ctx, client)
	if err != nil {
		return err
	}
	if !isUpgrade(tag, currentVersion) {
		fmt.Fprintf(out, "adb-mcp %s is already up to date (latest release: %s).\n", currentVersion, tag)
		return nil
	}
	fmt.Fprintf(out, "updating adb-mcp %s -> %s\n", currentVersion, tag)

	asset := assetName(tag, runtime.GOOS, runtime.GOARCH)
	base := "https://github.com/" + repo + "/releases/download/" + tag + "/"

	// The archive and its checksums are two independent GETs — fetch them
	// concurrently instead of paying for both round-trips back to back.
	var archive, sums []byte
	var archiveErr, sumsErr error
	concurrent.RunAll(
		func() { archive, archiveErr = fetch(ctx, client, base+asset) },
		func() { sums, sumsErr = fetch(ctx, client, base+"checksums.txt") },
	)
	if archiveErr != nil {
		return fmt.Errorf("download %s: %w", asset, archiveErr)
	}
	if sumsErr != nil {
		return fmt.Errorf("download checksums.txt: %w", sumsErr)
	}
	if err := verifyChecksum(archive, string(sums), asset); err != nil {
		return err
	}
	fmt.Fprintln(out, "checksum verified")

	bin, err := extractBinary(archive, asset)
	if err != nil {
		return err
	}
	if err := replaceBinary(exe, bin); err != nil {
		return err
	}
	fmt.Fprintf(out, "installed %s at %s\n", tag, exe)
	return nil
}

// Check reports, without installing anything, whether currentVersion is the
// latest release. It returns false (behind) when a newer release exists.
func Check(ctx context.Context, currentVersion string, out io.Writer) (upToDate bool, err error) {
	tag, err := LatestTag(ctx)
	if err != nil {
		return false, err
	}
	return reportCheck(out, tag, currentVersion), nil
}

func reportCheck(out io.Writer, tag, currentVersion string) (upToDate bool) {
	if isUpgrade(tag, currentVersion) {
		fmt.Fprintf(out, "current %s, latest %s: behind (run adb-mcp update)\n", currentVersion, tag)
		return false
	}
	fmt.Fprintf(out, "current %s, latest %s: up to date\n", currentVersion, tag)
	return true
}

// LatestTag returns the tag of the latest GitHub release. The request is
// bounded by a short timeout so callers on a request path (doctor) cannot hang.
func LatestTag(ctx context.Context) (string, error) {
	return latestTag(ctx, &http.Client{Timeout: 10 * time.Second})
}

// IsUpgrade reports whether release tag is strictly newer than current.
func IsUpgrade(tag, current string) bool { return isUpgrade(tag, current) }

// pluginManaged reports whether exe is the copy the plugin launcher
// (plugin/adb-mcp/launcher/launch.js) caches under the plugin's data directory:
// <data>/adb-mcp/<version>/<os>-<arch>/adb-mcp[.exe]. The launcher hashes that
// file on every start and replaces anything that differs from its pin, so an
// in-place update would be silently reverted.
func pluginManaged(exe string) bool {
	return pluginCachePath.MatchString(filepath.ToSlash(exe))
}

var pluginCachePath = regexp.MustCompile(`/adb-mcp/\d+\.\d+\.\d+[^/]*/(darwin|linux|windows)-(amd64|arm64)/adb-mcp(\.exe)?$`)

// isUpgrade reports whether release tag is strictly newer than current. Both are
// compared as dotted numeric versions (a leading "v" and any pre-release/build
// suffix are ignored). If either can't be parsed that way (a "dev" build, an odd
// tag), it falls back to a plain inequality so an update still proceeds for
// unrecognized versions rather than silently refusing — but two parseable
// versions never trigger a downgrade when the release tag is older or equal.
func isUpgrade(tag, current string) bool {
	t, tok := parseVersion(tag)
	c, cok := parseVersion(current)
	if !tok || !cok {
		return strings.TrimPrefix(tag, "v") != strings.TrimPrefix(current, "v")
	}
	for i := range 3 {
		if t[i] != c[i] {
			return t[i] > c[i]
		}
	}
	return false
}

// parseVersion parses a "vMAJOR.MINOR.PATCH" (or bare "MAJOR.MINOR.PATCH")
// string into its three numeric components, dropping any leading "v" and any
// "-rc1"/"+build" suffix. ok is false when the numeric core isn't exactly three
// integers.
func parseVersion(s string) (v [3]int, ok bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	if i := strings.IndexAny(s, "-+"); i >= 0 {
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return v, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return [3]int{}, false
		}
		v[i] = n
	}
	return v, true
}

func latestTag(ctx context.Context, client *http.Client) (string, error) {
	body, err := fetch(ctx, client, "https://api.github.com/repos/"+repo+"/releases/latest")
	if err != nil {
		return "", fmt.Errorf("query latest release: %w", err)
	}
	var rel struct {
		TagName string `json:"tag_name"`
	}
	if err := json.Unmarshal(body, &rel); err != nil || rel.TagName == "" {
		return "", fmt.Errorf("unexpected release metadata from GitHub")
	}
	return rel.TagName, nil
}

func fetch(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxArchiveBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxArchiveBytes {
		return nil, fmt.Errorf("GET %s: response exceeds %d bytes", url, maxArchiveBytes)
	}
	return data, nil
}

// assetName mirrors the naming scheme of .github/workflows/release.yml.
func assetName(tag, goos, goarch string) string {
	ext := ".tar.gz"
	if goos == "windows" {
		ext = ".zip"
	}
	return "adb-mcp_" + tag + "_" + goos + "_" + goarch + ext
}

// verifyChecksum checks data against the `sha256sum`-format checksums file
// shipped with each release.
func verifyChecksum(data []byte, checksums, asset string) error {
	want := ""
	for line := range strings.SplitSeq(checksums, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == asset {
			want = fields[0]
			break
		}
	}
	if want == "" {
		return fmt.Errorf("%s not found in checksums.txt", asset)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != want {
		return fmt.Errorf("checksum mismatch for %s (got %s, want %s) — aborting update", asset, got, want)
	}
	return nil
}

// extractBinary pulls the adb-mcp binary out of a release archive
// (.tar.gz everywhere, .zip on Windows).
func extractBinary(archive []byte, asset string) ([]byte, error) {
	want := "adb-mcp"
	if strings.HasSuffix(asset, ".zip") {
		want = "adb-mcp.exe"
		zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, fmt.Errorf("open release zip: %w", err)
		}
		for _, f := range zr.File {
			if filepath.Base(f.Name) != want {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return readAllLimited(rc)
		}
		return nil, fmt.Errorf("%s not found in %s", want, asset)
	}
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("open release archive: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("%s not found in %s", want, asset)
		}
		if err != nil {
			return nil, fmt.Errorf("read release archive: %w", err)
		}
		if hdr.Typeflag == tar.TypeReg && filepath.Base(hdr.Name) == want {
			return readAllLimited(tr)
		}
	}
}

func readAllLimited(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxArchiveBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxArchiveBytes {
		return nil, fmt.Errorf("extracted binary exceeds %d bytes", maxArchiveBytes)
	}
	return data, nil
}

// replaceBinary swaps the file at exe for the new binary as atomically as the
// platform allows: write next to it, then rename into place (the running
// process keeps executing its old inode). The old binary is first moved aside
// rather than overwritten, which also works on Windows where a running
// executable cannot be replaced in place.
func replaceBinary(exe string, bin []byte) error {
	dir := filepath.Dir(exe)
	tmp, err := os.CreateTemp(dir, ".adb-mcp-update-*")
	if err != nil {
		return fmt.Errorf("stage new binary (is %s writable?): %w", dir, err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op after the successful rename

	if _, err := tmp.Write(bin); err != nil {
		tmp.Close()
		return err
	}
	// Flush the new bytes to disk before the renames: a crash between them
	// must not leave a renamed-but-empty file as the only binary.
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, 0o755); err != nil {
		return err
	}

	old := exe + ".old"
	os.Remove(old) // a leftover from a previous update; ignore errors
	if err := os.Rename(exe, old); err != nil {
		return fmt.Errorf("move current binary aside: %w", err)
	}
	if err := os.Rename(tmpName, exe); err != nil {
		// Try to put the old binary back so the install isn't left broken.
		if rbErr := os.Rename(old, exe); rbErr != nil {
			return fmt.Errorf("install new binary: %w (and restoring the old one failed: %v — reinstall manually)", err, rbErr)
		}
		return fmt.Errorf("install new binary: %w (old binary restored)", err)
	}
	// Best-effort: Windows can refuse to delete the still-running old binary;
	// the next update's os.Remove(old) will clean it up.
	os.Remove(old)
	return nil
}
