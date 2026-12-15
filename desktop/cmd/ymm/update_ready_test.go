package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

// fake_update_status records what update_status does.
type fake_update_status struct {
	shown   []string
	ready   []bool
	asked   []string
	install bool
}

func (f *fake_update_status) status() *update_status {
	return &update_status{
		set_update: func(version string, ready bool) {
			f.shown = append(f.shown, version)
			f.ready = append(f.ready, ready)
		},
		auto_install: func(updater.Snapshot) bool { return f.install },
		notify_ready: func(tag string) { f.asked = append(f.asked, tag) },
	}
}

// The app's listener asks once per release, as ready_notice does; a check
// while the update waits must not ask again. Merging two branches once
// dropped this from main.
func TestUpdateStatus_AsksOncePerRelease(t *testing.T) {
	var f fake_update_status
	u := f.status()
	for _, s := range []updater.State{
		updater.StateAvailable, updater.StateDownloading, updater.StateReady,
		updater.StateChecking, updater.StateReady,
		updater.StateChecking, updater.StateReady,
	} {
		u.on_snapshot(updater.Snapshot{State: s, Latest: "v2.0.0"})
	}
	if len(f.asked) != 1 || f.asked[0] != "v2.0.0" {
		t.Errorf("asked %v, want once for v2.0.0", f.asked)
	}
	// Available, Downloading and three Readys show in the tray; Checking
	// leaves it as it is.
	if len(f.shown) != 5 {
		t.Fatalf("tray set %d times, want 5: %v", len(f.shown), f.shown)
	}
	if f.ready[0] || f.ready[1] || !f.ready[2] {
		t.Errorf("ready flags = %v, want false, false, true…", f.ready)
	}
	u.on_snapshot(updater.Snapshot{State: updater.StateUpToDate})
	if got := f.shown[len(f.shown)-1]; got != "" {
		t.Errorf("up to date shows %q in the tray, want none", got)
	}
}

// An update that installs on its own is not announced; if its install then
// fails within this run, the next Ready asks the user.
func TestUpdateStatus_AutoInstallTakesPrecedence(t *testing.T) {
	f := fake_update_status{install: true}
	u := f.status()
	ready := updater.Snapshot{State: updater.StateReady, Latest: "v2.0.0"}
	u.on_snapshot(ready)
	if len(f.asked) != 0 {
		t.Errorf("asked %v for an update that installs on its own", f.asked)
	}
	f.install = false
	ready.Err = "Couldn't install the update"
	u.on_snapshot(ready)
	if len(f.asked) != 1 {
		t.Errorf("asked %v after a failed automatic install, want once", f.asked)
	}
}

// ready_service is a service with v9.0.0 downloaded and ready; install is
// its platform install step.
func ready_service(t *testing.T, install func(string) (updater.RelaunchFunc, error)) *updater.Service {
	t.Helper()
	rel := updater.Release{Tag: "v9.0.0", Assets: []updater.Asset{{Name: "ymm_9.0.0_linux_amd64.tar.gz"}}}
	dir := t.TempDir()
	path := filepath.Join(dir, "dl")
	// The empty file's SHA-256, so Install finds it unchanged.
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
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
			return updater.Downloaded{Path: path, SHA256: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"}, nil
		},
		Install: install,
	})
	svc.Check(context.Background())
	if got := svc.Snapshot().State; got != updater.StateReady {
		t.Fatalf("state = %v, want ready", got)
	}
	return svc
}

// An install that is under way records the notice, then announces it, then
// quits the app with the relaunch the service returned.
func TestUpdateController_InstallOrder(t *testing.T) {
	relaunched := false
	svc := ready_service(t, func(string) (updater.RelaunchFunc, error) {
		return func() error { relaunched = true; return nil }, nil
	})
	var steps []string
	var quit updater.RelaunchFunc
	u := &update_controller{
		svc:          svc,
		ctx:          context.Background(),
		on_install:   func(to string) { steps = append(steps, "record "+to) },
		on_installed: func(r updater.RelaunchFunc) { steps = append(steps, "quit"); quit = r },
	}
	u.install(func(to string) { steps = append(steps, "announce "+to) })
	want := []string{"record v9.0.0", "announce v9.0.0", "quit"}
	if strings.Join(steps, ",") != strings.Join(want, ",") {
		t.Fatalf("steps = %v, want %v", steps, want)
	}
	if quit == nil {
		t.Fatal("no relaunch was handed over")
	}
	if err := quit(); err != nil || !relaunched {
		t.Errorf("relaunch: err %v, ran %v", err, relaunched)
	}
}

// An install that fails at once neither records, announces nor quits: the
// user was not told the app would restart for nothing.
func TestUpdateController_InstallFailsQuietly(t *testing.T) {
	svc := ready_service(t, func(string) (updater.RelaunchFunc, error) {
		return nil, errors.New("not writable")
	})
	called := false
	u := &update_controller{
		svc:          svc,
		ctx:          context.Background(),
		on_install:   func(string) { called = true },
		on_installed: func(updater.RelaunchFunc) { called = true },
	}
	u.install(func(string) { called = true })
	if called {
		t.Error("a failed install recorded, announced or quit")
	}
	if svc.Snapshot().Err == "" {
		t.Error("the failure is not shown in the status")
	}
}

// The controller's other actions pass through to the service.
func TestUpdateController_PassesThrough(t *testing.T) {
	svc := ready_service(t, func(string) (updater.RelaunchFunc, error) { return nil, errors.New("no") })
	u := &update_controller{svc: svc, ctx: context.Background()}
	// Check reports through the service.
	if u.Snapshot().Latest != "v9.0.0" {
		t.Errorf("Snapshot = %+v", u.Snapshot())
	}
	got := make(chan updater.Snapshot, 8)
	stop := u.Subscribe(func(s updater.Snapshot) { got <- s })
	defer stop()
	u.Check()
	select {
	case <-got:
	case <-time.After(5 * time.Second):
		t.Fatal("Check did not reach the service")
	}
	// Install runs in the background and ends in a quit.
	quit := make(chan struct{})
	u2 := &update_controller{
		svc: ready_service(t, func(string) (updater.RelaunchFunc, error) {
			return func() error { return nil }, nil
		}),
		ctx:          context.Background(),
		// Running the relaunch lets go of the download, which Windows
		// otherwise keeps from the temp directory's cleanup.
		on_installed: func(r updater.RelaunchFunc) {
			_ = r()
			close(quit)
		},
	}
	u2.Install()
	select {
	case <-quit:
	case <-time.After(5 * time.Second):
		t.Fatal("Install did not quit the app")
	}
}
