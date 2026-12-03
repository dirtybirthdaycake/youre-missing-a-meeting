package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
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
