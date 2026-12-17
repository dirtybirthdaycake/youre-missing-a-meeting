package main

import (
	"sync"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/updater"
)

// auto_install_retry is how often a pending automatic install looks again
// for a quiet moment to restart the app.
const auto_install_retry = time.Minute

// auto_install_quiet_before is how close to a meeting's start the app does
// not restart itself: a reminder may be about to fire.
const auto_install_quiet_before = 10 * time.Minute

// auto_installer installs a downloaded update on its own, with no click,
// when the "Install updates automatically" setting is on. It waits for a
// quiet moment: not while the settings window is open, and not shortly
// before a meeting. Safe for concurrent use; the updater calls consider
// from its own goroutines.
type auto_installer struct {
	// enabled reports the setting.
	enabled func() bool
	// snapshot is the updater's current status.
	snapshot func() updater.Snapshot
	// quiet reports whether now is a good moment to restart.
	quiet func() bool
	// install starts the install of tag; the app quits and restarts.
	install func(tag string)
	// after runs f once d has passed; time.AfterFunc in the app.
	after func(d time.Duration, f func())

	mu sync.Mutex
	// skip is a release whose install did not happen last time (a failed
	// installer, a declined permission prompt); it waits for the user's
	// click.
	skip string
	// pending is the release waiting for a quiet moment, or "".
	pending string
}

// consider looks at a status change and, when it brings a downloaded update
// that should install on its own, schedules the install. It reports
// whether the update will install without the user: the caller then does
// not ask them to install it.
func (a *auto_installer) consider(snap updater.Snapshot) bool {
	if !a.wanted(snap) {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if snap.Latest == a.skip {
		return false
	}
	if a.pending == snap.Latest {
		return true
	}
	a.pending = snap.Latest
	tag := snap.Latest
	a.after(0, func() { a.attempt(tag) })
	return true
}

// wanted reports whether snap is a downloaded update the app may install
// by itself, with the setting on.
func (a *auto_installer) wanted(snap updater.Snapshot) bool {
	if snap.State != updater.StateReady || snap.Latest == "" {
		return false
	}
	// An install that already failed shows its reason and waits for the
	// user; a package manager's install is never touched.
	if snap.Err != "" || snap.ManagedBy != "" {
		return false
	}
	return a.enabled()
}

// attempt installs tag now if the moment is quiet, or looks again later.
// It gives up when tag is no longer the update that is ready, or the
// setting was turned off.
func (a *auto_installer) attempt(tag string) {
	snap := a.snapshot()
	if snap.Latest != tag || !a.wanted(snap) {
		a.mu.Lock()
		if a.pending == tag {
			a.pending = ""
		}
		a.mu.Unlock()
		return
	}
	if !a.quiet() {
		a.after(auto_install_retry, func() { a.attempt(tag) })
		return
	}
	// Once started, the install either quits the app or fails. A failure
	// that sends the update back to be downloaded again (the file changed
	// on disk) must be able to schedule it again.
	a.mu.Lock()
	if a.pending == tag {
		a.pending = ""
	}
	a.mu.Unlock()
	a.install(tag)
}

// skip_release keeps tag from installing on its own: its last install did
// not happen.
func (a *auto_installer) skip_release(tag string) {
	a.mu.Lock()
	a.skip = tag
	a.mu.Unlock()
}

// no_meeting_soon reports whether no meeting starts within
// auto_install_quiet_before of now, so a restart misses no reminder.
// Meetings already under way do not count: their reminders have fired.
func no_meeting_soon(meetings []calendar.Meeting, now time.Time) bool {
	for _, m := range meetings {
		if !m.Start.Before(now) && m.Start.Sub(now) < auto_install_quiet_before {
			return false
		}
	}
	return true
}
