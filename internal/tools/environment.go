package tools

import (
	"context"
	"time"

	"github.com/iksnerd/adb-mcp/internal/adb"
	"github.com/iksnerd/adb-mcp/internal/concurrent"
	"github.com/iksnerd/adb-mcp/internal/gradle"
	"github.com/iksnerd/adb-mcp/internal/selfupdate"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---- Arguments ----

type darkModeArgs struct {
	serialArg
	Enabled bool `json:"enabled" jsonschema:"true = dark theme on, false = off."`
}

type locationArgs struct {
	serialArg
	Longitude float64 `json:"longitude" jsonschema:"Longitude of the mock GPS fix."`
	Latitude  float64 `json:"latitude" jsonschema:"Latitude of the mock GPS fix."`
}

type statusBarArgs struct {
	serialArg
	Enabled              bool   `json:"enabled" jsonschema:"true = enter demo mode (clean, fixed status bar); false = exit and restore the live status bar."`
	Clock                string `json:"clock,omitempty" jsonschema:"Fixed clock as 4 digits HHMM, e.g. \"1200\". Only when enabled=true; omit to leave unchanged."`
	Battery              *int   `json:"battery,omitempty" jsonschema:"Fixed battery level 0-100 (shown unplugged). Only when enabled=true; omit to leave unchanged."`
	NetworkType          string `json:"network_type,omitempty" jsonschema:"Network icon: \"wifi\" (default, full signal), \"mobile\", or \"none\" (hide network icons). Only when enabled=true."`
	MobileLevel          *int   `json:"mobile_level,omitempty" jsonschema:"Mobile signal bars 0-4. Only used when network_type=mobile. Default 4."`
	DataType             string `json:"data_type,omitempty" jsonschema:"Mobile data-type icon shown next to the signal, e.g. lte, 4g, 5g, 3g, edge, 1x, h, h+, roam. Only used when network_type=mobile."`
	Carrier              string `json:"carrier,omitempty" jsonschema:"Carrier/operator name shown in the status bar. Only used when network_type=mobile."`
	NotificationsVisible *bool  `json:"notifications_visible,omitempty" jsonschema:"Show notification icons in the status bar. Default false (hidden, for clean screenshots). Only when enabled=true."`
	NotificationIcon     string `json:"notification_icon,omitempty" jsonschema:"Best-effort: an AOSP SystemUI icon resource name to show in the first notification slot. Support varies by SystemUI/Android version. Only when enabled=true."`
}

type doctorArgs struct{}

// ---- Handlers ----

func setDarkMode(ctx context.Context, in darkModeArgs) (*mcp.CallToolResult, error) {
	c, err := resolve(ctx, in.Serial)
	if err != nil {
		return nil, err
	}
	if err := c.SetDarkMode(ctx, in.Enabled); err != nil {
		return nil, err
	}
	return text("Dark mode: %v", in.Enabled), nil
}

type stayAwakeArgs struct {
	serialArg
	Enabled bool `json:"enabled" jsonschema:"true = keep the screen on while charging (svc power stayon true); false = restore the normal display timeout."`
}

func stayAwake(ctx context.Context, in stayAwakeArgs) (*mcp.CallToolResult, error) {
	c, err := resolve(ctx, in.Serial)
	if err != nil {
		return nil, err
	}
	if err := c.StayAwake(ctx, in.Enabled); err != nil {
		return nil, err
	}
	if in.Enabled {
		return text("Screen will stay on while %s is charging (emulators always are). Call again with enabled=false to restore the normal timeout.", c.Serial), nil
	}
	return text("Restored the normal display timeout on %s.", c.Serial), nil
}

func setLocation(ctx context.Context, in locationArgs) (*mcp.CallToolResult, error) {
	c, err := resolve(ctx, in.Serial)
	if err != nil {
		return nil, err
	}
	if err := c.SetLocation(ctx, in.Longitude, in.Latitude); err != nil {
		return nil, err
	}
	return text("Location set to (lon %v, lat %v).", in.Longitude, in.Latitude), nil
}

func setStatusBar(ctx context.Context, in statusBarArgs) (*mcp.CallToolResult, error) {
	c, err := resolve(ctx, in.Serial)
	if err != nil {
		return nil, err
	}
	opts := adb.StatusBarOptions{
		Clock:                in.Clock,
		Battery:              in.Battery,
		NetworkType:          in.NetworkType,
		MobileLevel:          in.MobileLevel,
		DataType:             in.DataType,
		Carrier:              in.Carrier,
		NotificationsVisible: in.NotificationsVisible,
		NotificationIcon:     in.NotificationIcon,
	}
	if err := c.StatusBarDemo(ctx, in.Enabled, opts); err != nil {
		return nil, err
	}
	if in.Enabled {
		return text("Status bar demo mode on for %s (clean bar for screenshots). Call again with enabled=false to restore.", c.Serial), nil
	}
	return text("Status bar demo mode off for %s (live bar restored).", c.Serial), nil
}

// ServerVersion is set by main at startup so doctor can report which build is
// actually serving — the first question when a documented tool or param seems
// to be missing is "is this install current?", and this answers it in-band.
var ServerVersion = "unknown"

// fetchLatestTag is a variable so tests can run doctor without the network.
var fetchLatestTag = selfupdate.LatestTag

// latestNote describes the newest release for doctor. It fails soft: offline or
// slow, doctor falls back to the releases URL rather than erroring or hanging.
func latestNote(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	tag, err := fetchLatestTag(ctx)
	if err != nil {
		return "latest: https://github.com/iksnerd/adb-mcp/releases — update with `adb-mcp update`; a restarted MCP client picks up the new binary"
	}
	if selfupdate.IsUpgrade(tag, ServerVersion) {
		return "latest: " + tag + " (behind: update with `adb-mcp update`; a restarted MCP client picks up the new binary)"
	}
	return "latest: " + tag + " (up to date)"
}

func doctor(ctx context.Context, _ doctorArgs) (*mcp.CallToolResult, error) {
	// The device checks and the host build-toolchain checks come from two
	// different layers and are independent, so run them concurrently and
	// compose here — internal/adb has no business probing for a JDK.
	var device, toolchain, latest string
	concurrent.RunAll(
		func() { device = adb.Doctor(ctx) },
		func() { toolchain = gradle.ToolchainReport(ctx) },
		func() { latest = latestNote(ctx) },
	)
	// doctor and list_devices are the near-universal session openers, which makes
	// them the cheapest place to catch an agent BEFORE the expensive RN/Expo
	// mistakes are available to make. One line, at step one.
	return text("adb-mcp server version: %s (%s)\n\n%s\n%s\n\nDriving a React Native/Expo dev build? Follow the rn-expo guide first (a skill, or the android://guide/rn-expo resource) — adb_reverse BEFORE launching, app_state before believing anything on screen.", ServerVersion, latest, device, toolchain), nil
}
