package updater

import (
	"context"
	"errors"
	"os"
	"runtime"
	"sync"
	"time"
)

// ErrFileChanged means the downloaded update on disk is no longer the file
// that was verified, so it must not be installed.
var ErrFileChanged = errors.New("the downloaded update changed after it was verified")

// State is where the update process is.
type State int

const (
	// StateIdle: nothing checked yet.
	StateIdle State = iota
	// StateChecking: asking GitHub for the latest release.
	StateChecking
	// StateUpToDate: the latest release is not newer than this one.
	StateUpToDate
	// StateAvailable: a newer release exists and has not been downloaded.
	StateAvailable
	// StateDownloading: the newer release is downloading.
	StateDownloading
	// StateReady: the newer release is downloaded, verified and waiting for
	// the user to install it.
	StateReady
	// StateFailed: the last check, download or install failed; Err says why.
	StateFailed
)

// Snapshot is the update status shown to the user.
type Snapshot struct {
	State   State
	Current string // running version
	Latest  string // newer release tag, when one was found
	// ReleaseURL is the release's web page ("What's new").
	ReleaseURL string
	// CanInstall is true when the release has a download for this platform.
	CanInstall bool
	// Progress is 0..1 while downloading.
	Progress  float64
	Err       string
	CheckedAt time.Time
	// CheckErr is set when looking for a newer release failed while an
	// update was waiting to be installed. The download is kept and can
	// still be installed; this warns that it may not be the newest (#210).
	CheckErr string
	// ManagedBy names the package manager that installed the app, when one
	// did ("Homebrew", "Scoop"). The app then never downloads or installs
	// an update itself: UpdateCommand is what the user runs instead.
	ManagedBy     string
	UpdateCommand string
}

// Options configures a Service. Only Current and Dir are required.
type Options struct {
	Current string // running version, e.g. "0.1.10" or "dev"
	Dir     string // where downloads are kept
	// AutoDownload reports whether a found update downloads on its own.
	AutoDownload func() bool
	// Writable reports whether the app can be replaced where it is
	// installed. When it fails, nothing is downloaded: the install would
	// fail the same way after the download (#210).
	Writable func() error
	// PackageManager reports the package manager that installed the app, if
	// any; such an install is updated by it, not in the app.
	PackageManager func() (PackageManager, bool)

	// Seams for tests; nil means the real implementation.
	GOOS, GOARCH string
	Fetch        func(context.Context) (Release, error)
	Download     func(context.Context, Release, Asset, string, ProgressFunc) (Downloaded, error)
	Install      func(string) (RelaunchFunc, error)
	Now          func() time.Time
}

// Service runs checks, downloads and installs one at a time and tells
// subscribers about every change. It is safe for concurrent use.
type Service struct {
	opts Options

	mu        sync.Mutex
	snap      Snapshot
	release   Release
	asset     Asset
	ready     Downloaded // the verified download, in StateReady
	busy      bool
	listeners map[int]func(Snapshot)
	next_id   int
}

// NewService creates a Service in StateIdle.
func NewService(opts Options) *Service {
	if opts.GOOS == "" {
		opts.GOOS = runtime.GOOS
	}
	if opts.GOARCH == "" {
		opts.GOARCH = runtime.GOARCH
	}
	if opts.Fetch == nil {
		opts.Fetch = LatestRelease
	}
	if opts.Download == nil {
		opts.Download = Download
	}
	if opts.Install == nil {
		opts.Install = Install
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.AutoDownload == nil {
		opts.AutoDownload = func() bool { return false }
	}
	if opts.Writable == nil {
		opts.Writable = check_writable
	}
	if opts.PackageManager == nil {
		goos := opts.GOOS
		opts.PackageManager = func() (PackageManager, bool) { return installed_by(goos) }
	}
	return &Service{
		opts:      opts,
		snap:      Snapshot{State: StateIdle, Current: opts.Current},
		listeners: map[int]func(Snapshot){},
	}
}

// Snapshot returns the current status.
func (s *Service) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snap
}

// Subscribe calls f with every new status, on the goroutine that changed
// it. The returned func stops the calls.
func (s *Service) Subscribe(f func(Snapshot)) func() {
	s.mu.Lock()
	id := s.next_id
	s.next_id++
	s.listeners[id] = f
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		delete(s.listeners, id)
		s.mu.Unlock()
	}
}

// update changes the status under the lock and then notifies subscribers.
func (s *Service) update(change func(*Snapshot)) {
	s.mu.Lock()
	change(&s.snap)
	snap := s.snap
	listeners := make([]func(Snapshot), 0, len(s.listeners))
	for _, f := range s.listeners {
		listeners = append(listeners, f)
	}
	s.mu.Unlock()
	for _, f := range listeners {
		f(snap)
	}
}

// begin claims the service for one operation; false means one is running.
func (s *Service) begin() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.busy {
		return false
	}
	s.busy = true
	return true
}

func (s *Service) end() {
	s.mu.Lock()
	s.busy = false
	s.mu.Unlock()
}

// Check asks GitHub for the latest release. When it is newer and
// AutoDownload is on, it downloads it too. It returns when done.
func (s *Service) Check(ctx context.Context) {
	if !s.begin() {
		return
	}
	defer s.end()

	s.mu.Lock()
	ready_tag := ""
	if s.snap.State == StateReady {
		ready_tag = s.snap.Latest
	}
	s.mu.Unlock()

	s.update(func(sn *Snapshot) {
		sn.State = StateChecking
		sn.Err = ""
		sn.CheckErr = ""
	})
	rel, err := s.opts.Fetch(ctx)
	now := s.opts.Now()
	if err != nil {
		s.update(func(sn *Snapshot) {
			// A failed check must not cost the update that is waiting to be
			// installed: keep it and say that it may not be the newest (#210).
			if ready_tag != "" {
				sn.State = StateReady
				sn.CheckErr = "Couldn't check for a newer update. Check your connection and try again."
				return
			}
			sn.State = StateFailed
			sn.Latest = ""
			sn.CanInstall = false
			sn.Err = "Couldn't check for updates. Check your connection and try again."
		})
		return
	}
	if !IsNewer(rel.Tag, s.opts.Current) {
		if ready_tag != "" {
			s.discard_ready()
		}
		s.update(func(sn *Snapshot) {
			sn.State = StateUpToDate
			sn.Latest = ""
			sn.ReleaseURL = rel.URL
			sn.CanInstall = false
			sn.CheckedAt = now
		})
		return
	}
	asset, ok := PickAsset(rel, s.opts.GOOS, s.opts.GOARCH)
	// A package manager's install is updated by the package manager.
	manager, managed := s.opts.PackageManager()
	// Nothing is downloaded that could not be installed (#210).
	var writable error
	if managed {
		ok = false
	} else {
		writable = s.opts.Writable()
	}
	if ok && writable != nil {
		ok = false
	}
	s.mu.Lock()
	s.release = rel
	s.asset = asset
	s.mu.Unlock()
	if ready_tag != "" && !IsNewer(rel.Tag, ready_tag) {
		// The waiting update is still the newest: keep it.
		s.update(func(sn *Snapshot) {
			sn.State = StateReady
			sn.CheckedAt = now
		})
		return
	}
	if ready_tag != "" {
		// A newer release supersedes the download that was waiting.
		s.discard_ready()
	}
	s.update(func(sn *Snapshot) {
		sn.State = StateAvailable
		sn.Latest = rel.Tag
		sn.ReleaseURL = rel.URL
		sn.CanInstall = ok
		sn.ManagedBy = manager.Name
		sn.UpdateCommand = manager.Command
		if writable != nil {
			sn.Err = "Couldn't download the update: " + friendly(writable)
		}
		sn.Progress = 0
		sn.CheckedAt = now
	})
	if ok && s.opts.AutoDownload() {
		s.download(ctx)
	}
}

// Download fetches the update found by the last check. It returns when done.
func (s *Service) Download(ctx context.Context) {
	if !s.begin() {
		return
	}
	defer s.end()
	s.download(ctx)
}

func (s *Service) download(ctx context.Context) {
	s.mu.Lock()
	rel, asset := s.release, s.asset
	can := s.snap.CanInstall && s.snap.Latest != "" && (s.snap.State == StateAvailable || s.snap.State == StateFailed)
	s.mu.Unlock()
	if !can {
		return
	}

	s.update(func(sn *Snapshot) {
		sn.State = StateDownloading
		sn.Progress = 0
		sn.Err = ""
	})
	last := -1
	progress := func(done, total int64) {
		if total <= 0 {
			return
		}
		pct := int(done * 100 / total)
		if pct == last {
			return
		}
		last = pct
		s.update(func(sn *Snapshot) { sn.Progress = float64(pct) / 100 })
	}
	dl, err := s.opts.Download(ctx, rel, asset, s.opts.Dir, progress)
	if err != nil {
		s.update(func(sn *Snapshot) {
			sn.State = StateFailed
			sn.Err = "Couldn't download the update: " + friendly(err)
		})
		return
	}
	s.mu.Lock()
	s.ready = dl
	s.mu.Unlock()
	s.update(func(sn *Snapshot) {
		sn.State = StateReady
		sn.Progress = 1
	})
}

// Install puts the downloaded update in place. On success the caller quits
// the app and then runs the returned func to start the new version.
func (s *Service) Install() (RelaunchFunc, error) {
	if !s.begin() {
		return nil, errors.New("an update is already in progress")
	}
	defer s.end()

	s.mu.Lock()
	ready := s.ready
	is_ready := s.snap.State == StateReady
	s.mu.Unlock()
	if !is_ready || ready.Path == "" {
		return nil, errors.New("no update is ready to install")
	}
	// The file has sat on disk since it was verified, and on Windows the
	// next step runs the installer, which may start itself elevated to
	// remove a Program Files copy left by an earlier release: it must still
	// be the file that was verified (#203), and stay that file until the
	// installer runs. So it is held, from before this check until the
	// installer has run, and no other process can write, replace or delete
	// it in between: checked and then let go, another program run by the
	// user could swap it while the app quits, and Windows would run the swap
	// as administrator. A file that cannot be held, or no longer matches, is
	// discarded, and the update can be downloaded again.
	release, err := hold_for_install(ready.Path)
	if err == nil {
		if got, hash_err := file_sha256(ready.Path); hash_err != nil || got != ready.SHA256 {
			release()
			err = ErrFileChanged
		}
	}
	if err != nil {
		s.discard_ready()
		s.update(func(sn *Snapshot) {
			sn.State = StateAvailable
			sn.Progress = 0
			sn.Err = "Couldn't install the update: " + friendly(ErrFileChanged)
		})
		return nil, ErrFileChanged
	}
	relaunch, err := s.opts.Install(ready.Path)
	if err != nil || relaunch == nil {
		release()
		if err != nil {
			s.update(func(sn *Snapshot) {
				sn.Err = "Couldn't install the update: " + friendly(err)
			})
		}
		return nil, err
	}
	return func() error {
		defer release()
		return relaunch()
	}, nil
}

// hold_for_install is hold_file; tests replace it.
var hold_for_install = hold_file

// RemoveLeftovers deletes the downloads directory when no update is
// downloading or waiting to be installed. A Service starts with nothing
// downloaded, so on start-up whatever Dir holds is an update that was
// already installed (or abandoned) and only takes up disk space. It does
// nothing, and returns nil, while an update is in progress.
func (s *Service) RemoveLeftovers() error {
	if s.opts.Dir == "" || !s.begin() {
		return nil
	}
	defer s.end()
	s.mu.Lock()
	keep := s.ready.Path != "" || s.snap.State == StateDownloading || s.snap.State == StateReady
	s.mu.Unlock()
	if keep {
		return nil
	}
	return os.RemoveAll(s.opts.Dir)
}

// discard_ready forgets the ready download and deletes its file.
func (s *Service) discard_ready() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ready.Path != "" {
		os.Remove(s.ready.Path)
	}
	s.ready = Downloaded{}
}

// Run checks after initial_delay and then whenever the last check is
// older than interval, while enabled reports true. It returns when ctx ends.
func (s *Service) Run(ctx context.Context, initial_delay, interval time.Duration, enabled func() bool) {
	wait := initial_delay
	for {
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if enabled() && s.due(interval) {
			s.Check(ctx)
		}
		wait = minimum(interval, time.Hour)
	}
}

// due reports whether the last successful check is older than interval. An
// update waiting to be installed does not stop the checks: a newer release
// must still be found, or a download left for weeks is installed although
// one exists (#210).
func (s *Service) due(interval time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.snap.State == StateDownloading {
		return false
	}
	return s.snap.CheckedAt.IsZero() || s.opts.Now().Sub(s.snap.CheckedAt) >= interval
}

func minimum(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

// friendly turns the package's errors into short sentences.
func friendly(err error) string {
	switch {
	case errors.Is(err, ErrChecksumMismatch):
		return "the file didn't match its published checksum, so it was discarded."
	case errors.Is(err, ErrFileChanged):
		return "the downloaded file changed after it was verified, so it was discarded. Download it again."
	case errors.Is(err, ErrDownloadStalled):
		return "the download made no progress for too long, so it was discarded. Try again."
	case errors.Is(err, ErrNoChecksum):
		return "the release has no checksum to verify it against."
	case errors.Is(err, ErrNoSignature):
		return "the release isn't signed, so it can't be verified. Get the update from the releases page."
	case errors.Is(err, ErrBadSignature):
		return "the release's signature isn't valid, so it was not installed. Get the update from the releases page."
	case errors.Is(err, ErrNoTrustRoot):
		return "the update could not be verified because the Sigstore trust root could not be loaded (check your internet connection). Get the update from the releases page."
	case errors.Is(err, ErrNotWritable):
		return "the app is installed where it can't update itself. Get the update from the releases page."
	case errors.Is(err, ErrUnsupported):
		return "this build can't update itself. Get the update from the releases page."
	}
	return err.Error()
}
