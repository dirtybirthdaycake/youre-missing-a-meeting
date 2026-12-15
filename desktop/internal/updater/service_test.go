package updater

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type fake_backend struct {
	rel       Release
	fetch_err error
	dl_err    error
	inst_err  error
	downloads int
	path      string // where the fake download wrote the file
	// writable_err is what the app's install location reports.
	writable_err error
	// managed is the package manager that installed the app, if any.
	managed    *PackageManager
	installed  string
	relaunched bool
}

func new_test_service(t *testing.T, b *fake_backend, auto bool) *Service {
	t.Helper()
	clock := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	// The real hold keeps an installed download open until its relaunch
	// runs, and these tests never run it: on Windows the open file stops
	// TempDir's clean-up. hold_test.go covers the hold with a fake and
	// hold_windows_test.go covers the real one.
	saved_hold := hold_for_install
	hold_for_install = func(string) (func(), error) { return func() {}, nil }
	t.Cleanup(func() { hold_for_install = saved_hold })
	return NewService(Options{
		Current:      "1.0.0",
		Dir:          dir,
		AutoDownload: func() bool { return auto },
		Writable:     func() error { return b.writable_err },
		PackageManager: func() (PackageManager, bool) {
			if b.managed == nil {
				return PackageManager{}, false
			}
			return *b.managed, true
		},
		GOOS:   "linux",
		GOARCH: "amd64",
		Fetch:  func(context.Context) (Release, error) { return b.rel, b.fetch_err },
		Download: func(_ context.Context, _ Release, a Asset, _ string, p ProgressFunc) (Downloaded, error) {
			b.downloads++
			p(0, 0)
			p(50, 100)
			p(50, 100)
			p(100, 100)
			if b.dl_err != nil {
				return Downloaded{}, b.dl_err
			}
			// Like the real Download: a file on disk, and its checksum.
			b.path = filepath.Join(dir, a.Name)
			if err := os.WriteFile(b.path, []byte("new ymm"), 0o600); err != nil {
				return Downloaded{}, err
			}
			return Downloaded{Path: b.path, SHA256: sha([]byte("new ymm"))}, nil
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
	s := new_test_service(t, b, false)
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
	s := new_test_service(t, b, false)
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
	if err != nil || b.installed != b.path {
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
	if !s.due(0) {
		t.Error("an update waiting to be installed must not stop later checks (#210)")
	}
}

func TestService_AutoDownload(t *testing.T) {
	b := &fake_backend{rel: newer_release()}
	s := new_test_service(t, b, true)
	s.Check(context.Background())
	if s.Snapshot().State != StateReady || b.downloads != 1 {
		t.Errorf("auto download: %+v", s.Snapshot())
	}
}

// append_to changes the file at path without replacing it.
func append_to(path string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	_, err = f.WriteString("extra")
	if close_err := f.Close(); err == nil {
		err = close_err
	}
	return err
}

// The verified download can sit on disk for days before it is installed,
// and on Windows the next step is an elevated installer. A file that no
// longer matches what was verified is refused and thrown away (#203).
func TestService_InstallRefusesChangedDownload(t *testing.T) {
	for _, tc := range []struct {
		name      string
		damage    func(path string) error
		discarded bool // the damaged file must be gone afterwards
	}{
		{"appended to", append_to, true},
		{"deleted", os.Remove, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &fake_backend{rel: newer_release()}
			s := new_test_service(t, b, true)
			s.Check(context.Background())
			if got := s.Snapshot().State; got != StateReady {
				t.Fatalf("state %v, want StateReady", got)
			}
			if err := tc.damage(b.path); err != nil {
				t.Fatal(err)
			}

			if _, err := s.Install(); !errors.Is(err, ErrFileChanged) {
				t.Fatalf("Install err = %v, want ErrFileChanged", err)
			}
			if b.installed != "" {
				t.Errorf("the changed file %q was handed to Install", b.installed)
			}
			snap := s.Snapshot()
			if snap.State != StateAvailable || !snap.CanInstall || snap.Progress != 0 {
				t.Errorf("after refusing: %+v; want StateAvailable, installable, no progress", snap)
			}
			if !strings.Contains(snap.Err, "changed after it was verified") {
				t.Errorf("message %q does not say why", snap.Err)
			}
			if _, err := os.Stat(b.path); tc.discarded && !os.IsNotExist(err) {
				t.Errorf("the changed file is still on disk (stat err: %v)", err)
			}

			// The update can be downloaded again, and then installs.
			s.Download(context.Background())
			relaunch, err := s.Install()
			if err != nil || relaunch == nil || b.installed != b.path {
				t.Fatalf("after a fresh download: install err %v, installed %q", err, b.installed)
			}
		})
	}
}

// A check that fails while an update waits to be installed keeps the
// download and says so; it used to throw the download away (#210).
func TestService_FailedCheckKeepsReadyDownload(t *testing.T) {
	b := &fake_backend{rel: newer_release()}
	s := new_test_service(t, b, true)
	s.Check(context.Background())

	b.fetch_err = errors.New("offline")
	s.Check(context.Background())

	snap := s.Snapshot()
	if snap.State != StateReady || snap.Latest != "v1.1.0" || !snap.CanInstall || snap.Progress != 1 {
		t.Fatalf("a failed check lost the ready update: %+v", snap)
	}
	if snap.CheckErr == "" || snap.Err != "" {
		t.Errorf("warning %q, error %q; want a warning that the check failed and no error", snap.CheckErr, snap.Err)
	}
	if _, err := os.Stat(b.path); err != nil {
		t.Errorf("the download was deleted: %v", err)
	}
	if _, err := s.Install(); err != nil || b.installed != b.path {
		t.Errorf("the kept update did not install: %v %q", err, b.installed)
	}
}

// A successful check while an update waits keeps it when it is still the
// newest, and clears the warning left by an earlier failure.
func TestService_CheckKeepsReadyDownloadWhenStillNewest(t *testing.T) {
	b := &fake_backend{rel: newer_release()}
	s := new_test_service(t, b, true)
	s.Check(context.Background())
	b.fetch_err = errors.New("offline")
	s.Check(context.Background())

	b.fetch_err = nil
	s.Check(context.Background())

	snap := s.Snapshot()
	if snap.State != StateReady || snap.CheckErr != "" || b.downloads != 1 {
		t.Errorf("recheck: %+v, downloads %d; want the same download kept and no warning", snap, b.downloads)
	}
}

// A newer release found while an update waits supersedes the waiting
// download, which is deleted (#210).
func TestService_NewerReleaseSupersedesReadyDownload(t *testing.T) {
	b := &fake_backend{rel: newer_release()}
	s := new_test_service(t, b, false)
	s.Check(context.Background())
	s.Download(context.Background())
	first := b.path

	b.rel = Release{Tag: "v1.2.0", URL: "https://example.com/v1.2.0", Assets: []Asset{
		{Name: "ymm_1.2.0_linux_amd64.tar.gz"},
	}}
	s.Check(context.Background())

	if snap := s.Snapshot(); snap.State != StateAvailable || snap.Latest != "v1.2.0" || !snap.CanInstall || b.downloads != 1 {
		t.Fatalf("after a newer release: %+v, downloads %d", snap, b.downloads)
	}
	if _, err := os.Stat(first); !os.IsNotExist(err) {
		t.Errorf("the superseded download is still on disk (stat err: %v)", err)
	}
	s.Download(context.Background())
	if _, err := s.Install(); err != nil || b.installed == "" || b.installed == first {
		t.Errorf("the new release did not install: %v %q", err, b.installed)
	}
}

// Checks keep running while an update waits to be installed (#210).
func TestService_DueWhileReady(t *testing.T) {
	b := &fake_backend{rel: newer_release()}
	s := new_test_service(t, b, true)
	s.Check(context.Background())
	if s.due(time.Hour) {
		t.Fatal("a check has just run")
	}
	clock := s.opts.Now()
	s.opts.Now = func() time.Time { return clock.Add(24 * time.Hour) }
	if !s.due(time.Hour) {
		t.Error("no check is due a day later while the update waits")
	}
}

// Where the app cannot be replaced, nothing is downloaded: the install
// would fail the same way after the download (#210).
func TestService_NothingDownloadedWhereTheAppCannotBeReplaced(t *testing.T) {
	b := &fake_backend{rel: newer_release(), writable_err: ErrNotWritable}
	s := new_test_service(t, b, true)
	s.Check(context.Background())

	snap := s.Snapshot()
	if snap.State != StateAvailable || snap.Latest != "v1.1.0" || snap.CanInstall || b.downloads != 0 {
		t.Fatalf("%+v, downloads %d", snap, b.downloads)
	}
	if !strings.Contains(snap.Err, "can't update itself") {
		t.Errorf("message %q does not say why", snap.Err)
	}
	s.Download(context.Background())
	if b.downloads != 0 {
		t.Error("Download should do nothing")
	}

	// Once the location can be written, the same release downloads.
	b.writable_err = nil
	s.Check(context.Background())
	if snap := s.Snapshot(); snap.State != StateReady || b.downloads != 1 {
		t.Errorf("after the location became writable: %+v, downloads %d", snap, b.downloads)
	}
}

func TestService_NoAssetForPlatform(t *testing.T) {
	rel := newer_release()
	rel.Assets = nil
	b := &fake_backend{rel: rel}
	s := new_test_service(t, b, true)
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
	s := new_test_service(t, b, false)
	s.Check(context.Background())
	if snap := s.Snapshot(); snap.State != StateFailed || snap.Err == "" || snap.Latest != "" {
		t.Errorf("fetch failure: %+v", snap)
	}

	b = &fake_backend{rel: newer_release(), dl_err: ErrChecksumMismatch}
	s = new_test_service(t, b, true)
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
	s := new_test_service(t, b, false)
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
	s2 := new_test_service(t, b, false)
	ctx2, cancel2 := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel2()
	s2.Run(ctx2, time.Millisecond, time.Millisecond, func() bool { return false })
	if s2.Snapshot().State != StateIdle {
		t.Error("disabled Run should not check")
	}
}

func TestService_Due(t *testing.T) {
	s := new_test_service(t, &fake_backend{rel: Release{Tag: "v1.0.0"}}, false)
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
	// A download in progress is never interrupted by a scheduled check.
	s.update(func(sn *Snapshot) { sn.State = StateDownloading })
	if s.due(0) {
		t.Error("a check is due while downloading")
	}
}

func TestFriendly(t *testing.T) {
	for _, err := range []error{ErrChecksumMismatch, ErrNoChecksum, ErrNoSignature, ErrBadSignature, ErrNoTrustRoot, ErrNotWritable, ErrUnsupported, errors.New("plain")} {
		if friendly(err) == "" {
			t.Errorf("friendly(%v) empty", err)
		}
	}
}

func TestNewService_Defaults(t *testing.T) {
	s := NewService(Options{Current: "dev"})
	if s.opts.Fetch == nil || s.opts.Download == nil || s.opts.Install == nil || s.opts.GOOS == "" || s.opts.AutoDownload() || s.opts.Writable == nil {
		t.Error("defaults not filled in")
	}
	if s.Snapshot().Current != "dev" {
		t.Error("current version not reported")
	}
	// The test binary was not installed by a package manager.
	if pm, ok := s.opts.PackageManager(); ok {
		t.Errorf("package manager = %+v", pm)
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
	s := new_test_service(t, b, true)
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
		// The default check says the app can't be replaced on macOS, which
		// skipped the download and left the test waiting forever.
		Writable: func() error { return nil },
		Fetch:    func(context.Context) (Release, error) { return newer_release(), nil },
		Download: func(_ context.Context, _ Release, a Asset, d string, _ ProgressFunc) (Downloaded, error) {
			write_leftover(t, d)
			close(entered)
			<-gate
			return Downloaded{Path: filepath.Join(d, a.Name)}, nil
		},
	})
	done := make(chan struct{})
	go func() { s.Check(context.Background()); close(done) }()
	select {
	case <-entered:
	case <-done:
		t.Fatal("Check returned without starting the download")
	}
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

// A copy installed by a package manager is updated by it: the update is
// shown with the command to run, and nothing is downloaded, even with
// automatic downloads on.
func TestService_PackageManagerInstallIsNotUpdatedInApp(t *testing.T) {
	b := &fake_backend{
		rel:          newer_release(),
		managed:      &PackageManager{Name: "Homebrew", Command: "brew upgrade --cask youre-missing-a-meeting"},
		writable_err: errors.New("must not be asked"),
	}
	s := new_test_service(t, b, true)
	s.Check(context.Background())
	snap := s.Snapshot()
	if snap.State != StateAvailable || snap.Latest != "v1.1.0" || snap.CanInstall {
		t.Fatalf("snapshot = %+v, want v1.1.0 available and not installable", snap)
	}
	if snap.ManagedBy != "Homebrew" || snap.UpdateCommand != "brew upgrade --cask youre-missing-a-meeting" {
		t.Errorf("managed by %q with %q", snap.ManagedBy, snap.UpdateCommand)
	}
	if snap.Err != "" {
		t.Errorf("Err = %q, want none: the install location is not the problem", snap.Err)
	}
	s.Download(context.Background())
	if b.downloads != 0 {
		t.Errorf("downloaded %d times, want 0", b.downloads)
	}
	if _, err := s.Install(); err == nil {
		t.Error("Install should refuse: nothing is ready")
	}
}

func TestService_NotManagedLeavesFieldsEmpty(t *testing.T) {
	b := &fake_backend{rel: newer_release()}
	s := new_test_service(t, b, false)
	s.Check(context.Background())
	snap := s.Snapshot()
	if !snap.CanInstall || snap.ManagedBy != "" || snap.UpdateCommand != "" {
		t.Errorf("snapshot = %+v, want installable and not managed", snap)
	}
}
