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
