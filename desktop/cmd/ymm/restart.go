package main

import (
	"reflect"
	"sync"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// engine_restart_delay coalesces autosaves: the settings window saves half a
// second after each pause in typing, and restarting the engine refetches
// every feed, so the restart waits until edits have settled.
const engine_restart_delay = 2 * time.Second

// engine_settings_changed reports whether old and next differ in anything
// the engine uses. Start at login, reopen if closed, the time format and the
// update settings are applied by the app, not the engine; a restart for them
// would refetch every feed.
func engine_settings_changed(old, next config.Settings) bool {
	old.TimeFormat = ""
	next.TimeFormat = ""
	old.StartAtLogin = false
	next.StartAtLogin = false
	old.ReopenIfClosed = false
	next.ReopenIfClosed = false
	old.AutoCheckUpdates = false
	next.AutoCheckUpdates = false
	old.AutoDownloadUpdates = false
	next.AutoDownloadUpdates = false
	old.AutoInstallUpdates = false
	next.AutoInstallUpdates = false
	return !reflect.DeepEqual(old, next)
}

// coalescer runs run once, delay after the last trigger. Runs never overlap:
// a trigger that comes due while run is still going waits for it to finish.
// The engine restart is a Stop, UpdateSettings, Start sequence, and Stop can
// take seconds (it lets queued webhooks go out); two sequences interleaved
// left the engine running with the older settings, because the newer
// UpdateSettings arrived after the older Start and was ignored.
type coalescer struct {
	mu      sync.Mutex
	delay   time.Duration
	run     func()
	timer   *time.Timer
	stopped bool

	run_mu sync.Mutex // held for the length of one run
}

func (c *coalescer) trigger() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped {
		return
	}
	if c.timer != nil {
		c.timer.Stop()
	}
	c.timer = time.AfterFunc(c.delay, c.fire)
}

// fire runs run unless the coalescer was stopped while this call waited.
func (c *coalescer) fire() {
	c.run_mu.Lock()
	defer c.run_mu.Unlock()
	c.mu.Lock()
	stopped := c.stopped
	c.mu.Unlock()
	if stopped {
		return
	}
	c.run()
}

// stop cancels a pending run, turns later triggers into no-ops and waits for
// a run in progress. The app calls it on the way out, so a restart that was
// still waiting cannot start the engine again after it has been stopped.
func (c *coalescer) stop() {
	// Taking run_mu first waits for a run in progress; a run that was
	// waiting for it then finds the coalescer stopped.
	c.run_mu.Lock()
	defer c.run_mu.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopped = true
	if c.timer != nil {
		c.timer.Stop()
	}
}
