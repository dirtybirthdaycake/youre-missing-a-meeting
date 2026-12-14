package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/updater"
)

// A downloaded update is announced once. The daily check, or Check now,
// moves a ready update through Checking and back to Ready, and used to
// announce it again each time.
func TestReadyNotice_OncePerRelease(t *testing.T) {
	var r ready_notice
	steps := []struct {
		state  updater.State
		latest string
		want   bool
	}{
		{updater.StateAvailable, "v1.0.0", false},
		{updater.StateDownloading, "v1.0.0", false},
		{updater.StateReady, "v1.0.0", true},
		// A later check while it waits to be installed.
		{updater.StateChecking, "v1.0.0", false},
		{updater.StateReady, "v1.0.0", false},
		// A failed check keeps it ready.
		{updater.StateChecking, "v1.0.0", false},
		{updater.StateReady, "v1.0.0", false},
		// A newer release replaces it and is announced in turn.
		{updater.StateAvailable, "v1.0.1", false},
		{updater.StateDownloading, "v1.0.1", false},
		{updater.StateReady, "v1.0.1", true},
		{updater.StateReady, "", false},
	}
	for i, s := range steps {
		got := r.should_notify(updater.Snapshot{State: s.state, Latest: s.latest})
		if got != s.want {
			t.Errorf("step %d (%v %q): should_notify = %v, want %v", i, s.state, s.latest, got, s.want)
		}
	}
}

// The notice follows the real service: a check while an update is ready
// must not announce it twice.
func TestReadyNotice_WithService(t *testing.T) {
	rel := updater.Release{Tag: "v9.0.0", Assets: []updater.Asset{{Name: "ymm_9.0.0_linux_amd64.tar.gz"}}}
	svc := updater.NewService(updater.Options{
		Current:        "1.0.0",
		Dir:            t.TempDir(),
		GOOS:           "linux",
		GOARCH:         "amd64",
		AutoDownload:   func() bool { return true },
		Writable:       func() error { return nil },
		PackageManager: func() (updater.PackageManager, bool) { return updater.PackageManager{}, false },
		Fetch:          func(context.Context) (updater.Release, error) { return rel, nil },
		Download: func(context.Context, updater.Release, updater.Asset, string, updater.ProgressFunc) (updater.Downloaded, error) {
			return updater.Downloaded{Path: filepath.Join(t.TempDir(), "dl"), SHA256: "x"}, nil
		},
	})
	var r ready_notice
	notices := 0
	svc.Subscribe(func(snap updater.Snapshot) {
		if r.should_notify(snap) {
			notices++
		}
	})
	for range 3 {
		svc.Check(context.Background())
	}
	if got := svc.Snapshot().State; got != updater.StateReady {
		t.Fatalf("state = %v, want ready", got)
	}
	if notices != 1 {
		t.Errorf("announced %d times over 3 checks, want 1", notices)
	}
}
