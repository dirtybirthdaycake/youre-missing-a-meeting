package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunVersion(t *testing.T) {
	var out bytes.Buffer
	if code := run(context.Background(), []string{"--version"}, nil, &out, &out); code != 0 {
		t.Fatalf("code = %d", code)
	}
	if !strings.HasPrefix(out.String(), "ymmd ") {
		t.Fatalf("out = %q", out.String())
	}
}

func TestRunBadFlag(t *testing.T) {
	var out bytes.Buffer
	if code := run(context.Background(), []string{"--nope"}, nil, &out, &out); code != 2 {
		t.Fatalf("code = %d", code)
	}
}

func TestRunHelpAndStrayArguments(t *testing.T) {
	var out bytes.Buffer
	if code := run(context.Background(), []string{"-h"}, nil, &out, &out); code != 0 {
		t.Fatalf("-h: code = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "-config") {
		t.Fatalf("-h did not print usage: %q", out.String())
	}
	out.Reset()
	if code := run(context.Background(), []string{"settings.env"}, nil, &out, &out); code != 2 {
		t.Fatalf("stray argument: code = %d, want 2", code)
	}
	if !strings.Contains(out.String(), "--config") {
		t.Fatalf("stray argument message = %q", out.String())
	}
}

func TestRunInvalidSettings(t *testing.T) {
	var out bytes.Buffer
	code := run(context.Background(), []string{"--state-dir", t.TempDir()}, nil, &out, &out)
	if code != 1 || !strings.Contains(out.String(), "webhook") {
		t.Fatalf("code = %d, out = %q", code, out.String())
	}
}

func TestRunStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	environ := []string{
		"OUTLOOK_ALERTS_CALENDAR_URL=http://127.0.0.1:1/cal.ics",
		"OUTLOOK_ALERTS_WEBHOOK_URL=http://127.0.0.1:1/hook",
		"YMM_STATE_DIR=" + t.TempDir(),
	}
	var out bytes.Buffer
	if code := run(ctx, nil, environ, &out, &out); code != 0 {
		t.Fatalf("code = %d, out = %q", code, out.String())
	}
}

// The daemon must carry its own time zone database: on Windows, or in a
// scratch container, there is no zoneinfo on disk, and a failed
// LoadLocation would push reminders hours off (#197). ZONEINFO points at an
// empty file so only the embedded data can answer.
func TestEmbeddedTimezoneDatabase(t *testing.T) {
	empty := filepath.Join(t.TempDir(), "zoneinfo.zip")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ZONEINFO", empty)
	// Take the toolchain's zoneinfo.zip out of play as well, so a pass here
	// can only come from the embedded database.
	t.Setenv("GOROOT", filepath.Join(t.TempDir(), "no-go-root"))

	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}
	// Berlin is UTC+1 on 15 January and UTC+2 on 15 July.
	january := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC).In(loc).Format("-0700")
	if january != "+0100" {
		t.Errorf("January offset = %s, want +0100", january)
	}
	july := time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC).In(loc).Format("-0700")
	if july != "+0200" {
		t.Errorf("July offset = %s, want +0200", july)
	}
}
