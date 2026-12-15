package selfupdate

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestAssetName(t *testing.T) {
	if got := assetName("v0.11.0", "darwin", "arm64"); got != "adb-mcp_v0.11.0_darwin_arm64.tar.gz" {
		t.Errorf("assetName darwin = %q", got)
	}
	if got := assetName("v0.11.0", "windows", "amd64"); got != "adb-mcp_v0.11.0_windows_amd64.zip" {
		t.Errorf("assetName windows = %q", got)
	}
}

func TestIsUpgrade(t *testing.T) {
	cases := []struct {
		tag, current string
		want         bool
	}{
		{"v0.16.0", "0.15.0", true},      // newer minor
		{"v0.15.1", "0.15.0", true},      // newer patch
		{"v1.0.0", "0.15.0", true},       // newer major
		{"v0.15.0", "0.15.0", false},     // same
		{"v0.15.0", "v0.15.0", false},    // same, both v-prefixed
		{"v0.14.0", "0.15.0", false},     // older — must NOT downgrade
		{"v0.9.0", "0.15.0", false},      // older, numeric (not lexical) compare
		{"v0.15.0-rc1", "0.15.0", false}, // pre-release suffix stripped => equal
		{"v0.16.0", "dev", true},         // unparseable current => update on difference
		{"dev", "dev", false},            // unparseable but identical => no update
	}
	for _, c := range cases {
		if got := isUpgrade(c.tag, c.current); got != c.want {
			t.Errorf("isUpgrade(%q, %q) = %v, want %v", c.tag, c.current, got, c.want)
		}
	}
}

func TestVerifyChecksum(t *testing.T) {
	data := []byte("release archive bytes")
	sum := sha256.Sum256(data)
	good := hex.EncodeToString(sum[:]) + "  adb-mcp_v1_darwin_arm64.tar.gz\nabc123  other.zip\n"

	if err := verifyChecksum(data, good, "adb-mcp_v1_darwin_arm64.tar.gz"); err != nil {
		t.Errorf("expected checksum to verify: %v", err)
	}
	if err := verifyChecksum([]byte("tampered"), good, "adb-mcp_v1_darwin_arm64.tar.gz"); err == nil {
		t.Error("expected mismatch error for tampered data")
	}
	if err := verifyChecksum(data, good, "missing.tar.gz"); err == nil {
		t.Error("expected error for asset absent from checksums")
	}
}

func TestExtractBinaryTarGz(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	payload := []byte("fake-elf")
	_ = tw.WriteHeader(&tar.Header{Name: "adb-mcp", Mode: 0o755, Size: int64(len(payload)), Typeflag: tar.TypeReg})
	_, _ = tw.Write(payload)
	_ = tw.Close()
	_ = gz.Close()

	got, err := extractBinary(buf.Bytes(), "adb-mcp_v1_linux_amd64.tar.gz")
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("extractBinary tar.gz = %q, %v", got, err)
	}

	if _, err := extractBinary(buf.Bytes(), "adb-mcp_v1_windows_amd64.zip"); err == nil {
		t.Error("expected zip parse of a tar.gz to fail")
	}
}

func TestExtractBinaryZip(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("adb-mcp.exe")
	payload := []byte("fake-pe")
	_, _ = w.Write(payload)
	_ = zw.Close()

	got, err := extractBinary(buf.Bytes(), "adb-mcp_v1_windows_amd64.zip")
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("extractBinary zip = %q, %v", got, err)
	}
}

func TestReportCheck(t *testing.T) {
	cases := []struct {
		tag, current, want string
		upToDate           bool
	}{
		{"v0.25.1", "0.25.0", "current 0.25.0, latest v0.25.1: behind (run adb-mcp update)\n", false},
		{"v0.25.0", "0.25.0", "current 0.25.0, latest v0.25.0: up to date\n", true},
		{"v0.24.0", "0.25.0", "current 0.25.0, latest v0.24.0: up to date\n", true},
	}
	for _, c := range cases {
		var out strings.Builder
		if got := reportCheck(&out, c.tag, c.current); got != c.upToDate || out.String() != c.want {
			t.Errorf("reportCheck(%q, %q) = %v, %q; want %v, %q", c.tag, c.current, got, out.String(), c.upToDate, c.want)
		}
	}
}

type stubTransport func(*http.Request) (*http.Response, error)

func (f stubTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLatestTag(t *testing.T) {
	client := &http.Client{Transport: stubTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"tag_name":"v1.2.3"}`))}, nil
	})}
	tag, err := latestTag(context.Background(), client)
	if err != nil || tag != "v1.2.3" {
		t.Fatalf("latestTag = %q, %v; want v1.2.3", tag, err)
	}
}
