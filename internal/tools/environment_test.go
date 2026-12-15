package tools

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestLatestNote(t *testing.T) {
	oldFetch, oldVersion := fetchLatestTag, ServerVersion
	defer func() { fetchLatestTag, ServerVersion = oldFetch, oldVersion }()
	ServerVersion = "0.25.0"

	cases := []struct {
		name string
		tag  string
		err  error
		want string
	}{
		{"up to date", "v0.25.0", nil, "latest: v0.25.0 (up to date)"},
		{"behind", "v0.25.1", nil, "latest: v0.25.1 (behind: update with `adb-mcp update`"},
		{"offline", "", errors.New("no network"), "latest: https://github.com/iksnerd/adb-mcp/releases"},
	}
	for _, c := range cases {
		fetchLatestTag = func(context.Context) (string, error) { return c.tag, c.err }
		if got := latestNote(context.Background()); !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: latestNote = %q, want prefix %q", c.name, got, c.want)
		}
	}
}
