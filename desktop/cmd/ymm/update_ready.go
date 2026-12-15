package main

import (
	"sync"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/updater"
)

// ready_notice decides when to tell the user a downloaded update is ready
// to install: once per release. A check made while an update waits to be
// installed passes through Checking and back to Ready (the daily check, or
// Check now in About), and must not repeat the notice for the same release.
// Safe for concurrent use; the updater calls its listeners from its own
// goroutines.
type ready_notice struct {
	mu       sync.Mutex
	notified string // the release last announced as ready
}

// should_notify reports whether snap announces a release not announced yet.
func (r *ready_notice) should_notify(snap updater.Snapshot) bool {
	if snap.State != updater.StateReady || snap.Latest == "" {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if snap.Latest == r.notified {
		return false
	}
	r.notified = snap.Latest
	return true
}

// update_status is the app's listener on the update service: the tray shows
// a found update, a finished download installs itself when automatic
// install takes it, and otherwise the user is told once per release that it
// is ready to install. It lives outside main so it can be tested: merging
// two branches once dropped the once-per-release check from main, and the
// ready notice came back after every daily check.
type update_status struct {
	// set_update shows version in the tray ("" for none); ready tells
	// whether it has downloaded.
	set_update func(version string, ready bool)
	// auto_install reports whether snap will install without the user.
	auto_install func(snap updater.Snapshot) bool
	// notify_ready asks the user to install tag.
	notify_ready func(tag string)

	ready ready_notice
}

// on_snapshot handles one status change. The updater calls it from its own
// goroutines.
func (u *update_status) on_snapshot(snap updater.Snapshot) {
	switch snap.State {
	case updater.StateAvailable, updater.StateDownloading, updater.StateReady:
		u.set_update(snap.Latest, snap.State == updater.StateReady)
	case updater.StateUpToDate:
		u.set_update("", false)
	}
	// An update that installs on its own needs no question. It is not
	// marked as announced, so an install that fails is still announced.
	if u.auto_install(snap) {
		return
	}
	if u.ready.should_notify(snap) {
		u.notify_ready(snap.Latest)
	}
}
