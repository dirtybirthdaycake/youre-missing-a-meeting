package updater

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type fake_backend struct {
	rel        Release
	fetch_err  error
	dl_err     error
	inst_err   error
	downloads  int
	installed  string
	relaunched bool
}

func new_test_service(b *fake_backend, auto bool) *Service {
	clock := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	return NewService(Options{
		Current:      "1.0.0",
		Dir:          "/tmp/unused",
		AutoDownload: func() bool { return auto },
		GOOS:         "linux",
		GOARCH:       "amd64",
		Fetch:        func(context.Context) (Release, error) { return b.rel, b.fetch_err },
		Download: func(_ context.Context, _ Release, a Asset, _ string, p ProgressFunc) (string, error) {
			b.downloads++
			p(0, 0)
			p(50, 100)
			p(50, 100)
			p(100, 100)
			if b.dl_err != nil {
				return "", b.dl_err
			}
			return "/tmp/" + a.Name, nil
		},
		Install: func(path string) (RelaunchFunc, error) {
			if b.inst_err != nil {
				return nil, b.inst_err
			}
			b.installed = path
			return func() error { b.relaunched = true; return nil }, nil
		},
		Now: func() time.Time { return clock },
	})
}

func newer_release() Release {
	return Release{Tag: "v1.1.0", URL: "https://example.com/v1.1.0", Assets: []Asset{
		{Name: "ymm_1.1.0_linux_amd64.tar.gz"},
	}}
}

func TestService_UpToDate(t *testing.T) {
	b := &fake_backend{rel: Release{Tag: "v1.0.0"}}
	s := new_test_service(b, false)
	var states []State
	stop := s.Subscribe(func(sn Snapshot) { states = append(states, sn.State) })
	s.Check(context.Background())
	stop()
	snap := s.Snapshot()
	if snap.State != StateUpToDate || snap.CheckedAt.IsZero() || snap.Latest != "" {
		t.Errorf("snapshot = %+v", snap)
	}
	if len(states) != 2 || states[0] != StateChecking {
		t.Errorf("states = %v", states)
	}
}

func TestService_AvailableThenManualDownloadAndInstall(t *testing.T) {
	b := &fake_backend{rel: newer_release()}
	s := new_test_service(b, false)
	if _, err := s.Install(); err == nil {
		t.Error("install with nothing downloaded should fail")
	}
	s.Check(context.Background())
	snap := s.Snapshot()
	if snap.State != StateAvailable || snap.Latest != "v1.1.0" || !snap.CanInstall || b.downloads != 0 {
		t.Fatalf("snapshot = %+v, downloads %d", snap, b.downloads)
	}
	var progress []float64
	s.Subscribe(func(sn Snapshot) {
		if sn.State == StateDownloading {
			progress = append(progress, sn.Progress)
		}
	})
	s.Download(context.Background())
	if s.Snapshot().State != StateReady {
		t.Fatalf("state = %v", s.Snapshot().State)
	}
	if len(progress) != 3 { // start, 50%, 100%; repeats are dropped
		t.Errorf("progress = %v", progress)
	}
	relaunch, err := s.Install()
	if err != nil || b.installed != "/tmp/ymm_1.1.0_linux_amd64.tar.gz" {
		t.Fatalf("install: %v %q", err, b.installed)
	}
	_ = relaunch()
	if !b.relaunched {
		t.Error("relaunch not returned")
	}

	// A later check of the same release keeps the download.
	s.Check(context.Background())
	if s.Snapshot().State != StateReady || b.downloads != 1 {
		t.Errorf("recheck lost the download: %+v", s.Snapshot())
	}
	if s.due(time.Hour) {
		t.Error("no checks while an update waits to be installed")
	}
}

func TestService_AutoDownload(t *testing.T) {
	b := &fake_backend{rel: newer_release()}
	s := new_test_service(b, true)
	s.Check(context.Background())
	if s.Snapshot().State != StateReady || b.downloads != 1 {
		t.Errorf("auto download: %+v", s.Snapshot())
	}
}

func TestService_NoAssetForPlatform(t *testing.T) {
	rel := newer_release()
	rel.Assets = nil
	b := &fake_backend{rel: rel}
	s := new_test_service(b, true)
	s.Check(context.Background())
	if snap := s.Snapshot(); snap.State != StateAvailable || snap.CanInstall || b.downloads != 0 {
		t.Errorf("snapshot = %+v", snap)
	}
	s.Download(context.Background())
	if b.downloads != 0 {
		t.Error("nothing to download")
	}
}

func TestService_Failures(t *testing.T) {
	b := &fake_backend{fetch_err: errors.New("offline")}
	s := new_test_service(b, false)
	s.Check(context.Background())
	if snap := s.Snapshot(); snap.State != StateFailed || snap.Err == "" || snap.Latest != "" {
		t.Errorf("fetch failure: %+v", snap)
	}

	b = &fake_backend{rel: newer_release(), dl_err: ErrChecksumMismatch}
	s = new_test_service(b, true)
	s.Check(context.Background())
	snap := s.Snapshot()
	if snap.State != StateFailed || snap.Latest != "v1.1.0" || snap.Err == "" {
		t.Errorf("download failure: %+v", snap)
	}
	// Try again downloads again.
	b.dl_err = nil
	s.Download(context.Background())
	if s.Snapshot().State != StateReady {
		t.Errorf("retry: %+v", s.Snapshot())
	}
	b.inst_err = ErrNotWritable
	if _, err := s.Install(); err == nil {
		t.Error("install error should be returned")
	}
	if snap := s.Snapshot(); snap.State != StateReady || snap.Err == "" {
		t.Errorf("install failure: %+v", snap)
	}
}

func TestService_OneOperationAtATime(t *testing.T) {
	gate := make(chan struct{})
	entered := make(chan struct{})
	calls := 0
	var mu sync.Mutex
	s := NewService(Options{Current: "1.0.0", Fetch: func(context.Context) (Release, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		close(entered)
		<-gate
		return Release{Tag: "v1.0.0"}, nil
	}})
	done := make(chan struct{})
	go func() { s.Check(context.Background()); close(done) }()
	<-entered
	s.Check(context.Background())    // busy: returns at once
	s.Download(context.Background()) // busy
	if _, err := s.Install(); err == nil {
		t.Error("install while busy should fail")
	}
	close(gate)
	<-done
	if calls != 1 {
		t.Errorf("fetch calls = %d", calls)
	}
}

func TestService_Run(t *testing.T) {
	b := &fake_backend{rel: Release{Tag: "v1.0.0"}}
	s := new_test_service(b, false)
	checked := make(chan struct{}, 4)
	s.Subscribe(func(sn Snapshot) {
		if sn.State == StateUpToDate {
			checked <- struct{}{}
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() {
		s.Run(ctx, time.Millisecond, time.Millisecond, func() bool { return true })
		close(ended)
	}()
	select {
	case <-checked:
	case <-time.After(5 * time.Second):
		t.Fatal("Run never checked")
	}
	cancel()
	<-ended

	// Disabled: never checks.
	s2 := new_test_service(b, false)
	ctx2, cancel2 := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel2()
	s2.Run(ctx2, time.Millisecond, time.Millisecond, func() bool { return false })
	if s2.Snapshot().State != StateIdle {
		t.Error("disabled Run should not check")
	}
}

func TestService_Due(t *testing.T) {
	s := new_test_service(&fake_backend{rel: Release{Tag: "v1.0.0"}}, false)
	if !s.due(time.Hour) {
		t.Error("never checked is due")
	}
	s.Check(context.Background())
	if s.due(time.Hour) {
		t.Error("just checked is not due")
	}
	if !s.due(0) {
		t.Error("zero interval is always due")
	}
}

func TestFriendly(t *testing.T) {
	for _, err := range []error{ErrChecksumMismatch, ErrNoChecksum, ErrNoSignature, ErrBadSignature, ErrNoReleaseKey, ErrNotWritable, ErrUnsupported, errors.New("plain")} {
		if friendly(err) == "" {
			t.Errorf("friendly(%v) empty", err)
		}
	}
}

func TestNewService_Defaults(t *testing.T) {
	s := NewService(Options{Current: "dev"})
	if s.opts.Fetch == nil || s.opts.Download == nil || s.opts.Install == nil || s.opts.GOOS == "" || s.opts.AutoDownload() {
		t.Error("defaults not filled in")
	}
	if s.Snapshot().Current != "dev" {
		t.Error("current version not reported")
	}
}

func write_leftover(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ymm_1.0.0_linux_amd64.tar.gz"), []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestService_RemoveLeftovers(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "updates")
	write_leftover(t, dir)
	s := NewService(Options{Current: "1.0.0", Dir: dir})
	if err := s.RemoveLeftovers(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("updates dir still there: %v", err)
	}
	// Nothing to remove is fine too.
	if err := s.RemoveLeftovers(); err != nil {
		t.Errorf("second call: %v", err)
	}
}

func TestService_RemoveLeftovers_KeepsReadyDownload(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "updates")
	b := &fake_backend{rel: newer_release()}
	s := new_test_service(b, true)
	s.opts.Dir = dir
	s.Check(context.Background())
	if got := s.Snapshot().State; got != StateReady {
		t.Fatalf("state = %v", got)
	}
	write_leftover(t, dir)
	if err := s.RemoveLeftovers(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Errorf("ready download was removed: %v", err)
	}
}

func TestService_RemoveLeftovers_KeepsDownloadInProgress(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "updates")
	entered := make(chan struct{})
	gate := make(chan struct{})
	s := NewService(Options{
		Current:      "1.0.0",
		Dir:          dir,
		AutoDownload: func() bool { return true },
		GOOS:         "linux",
		GOARCH:       "amd64",
		Fetch:        func(context.Context) (Release, error) { return newer_release(), nil },
		Download: func(_ context.Context, _ Release, a Asset, d string, _ ProgressFunc) (string, error) {
			write_leftover(t, d)
			close(entered)
			<-gate
			return filepath.Join(d, a.Name), nil
		},
	})
	done := make(chan struct{})
	go func() { s.Check(context.Background()); close(done) }()
	<-entered
	if err := s.RemoveLeftovers(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Errorf("download in progress was removed: %v", err)
	}
	close(gate)
	<-done
}

func TestService_RemoveLeftovers_NoDir(t *testing.T) {
	if err := NewService(Options{Current: "1.0.0"}).RemoveLeftovers(); err != nil {
		t.Error(err)
	}
}
