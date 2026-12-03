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
// the engine uses. Start at login is applied by the app, not the engine.
func engine_settings_changed(old, next config.Settings) bool {
	old.StartAtLogin = false
	next.StartAtLogin = false
	old.AutoDownloadUpdates = false
	next.AutoDownloadUpdates = false
	return !reflect.DeepEqual(old, next)
}

// coalescer runs run once, delay after the last trigger. Runs never
// overlap: a trigger during a slow run (an engine restart waits for its
// fetch to stop) starts the next run only once that one has finished, so the
// later run is the one whose settings stick.
type coalescer struct {
	mu     sync.Mutex
	run_mu sync.Mutex
	delay  time.Duration
	run    func()
	timer  *time.Timer
}

func (c *coalescer) trigger() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.timer != nil {
		c.timer.Stop()
	}
	c.timer = time.AfterFunc(c.delay, c.fire)
}

func (c *coalescer) fire() {
	c.run_mu.Lock()
	defer c.run_mu.Unlock()
	c.run()
}
