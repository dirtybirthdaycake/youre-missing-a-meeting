package main

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func TestEngineSettingsChanged(t *testing.T) {
	a := config.DefaultSettings()
	a.Calendars = []config.CalendarConfig{{URL: "https://x", ReminderMinutes: []int{5}}}
	b := a
	b.StartAtLogin = true
	if engine_settings_changed(a, b) {
		t.Error("start at login does not concern the engine")
	}
	b.AutoCheckUpdates = !a.AutoCheckUpdates
	b.AutoDownloadUpdates = !a.AutoDownloadUpdates
	if engine_settings_changed(a, b) {
		t.Error("the update settings do not concern the engine")
	}
	b.TimeFormat = config.TimeFormat24h
	if engine_settings_changed(a, b) {
		t.Error("the time format is applied by the app, not the engine")
	}
	b.Calendars = []config.CalendarConfig{{URL: "https://x", ReminderMinutes: []int{10}}}
	if !engine_settings_changed(a, b) {
		t.Error("reminder minutes concern the engine")
	}
}

func TestCoalescerRunsOnceAfterTheLastTrigger(t *testing.T) {
	// The bubble's fake clock keeps the triggers 10 ms apart however busy
	// the machine is; with the real clock a pause of 50 ms between two of
	// them ran the restart twice.
	synctest.Test(t, func(t *testing.T) {
		var runs atomic.Int32
		c := &coalescer{delay: 50 * time.Millisecond, run: func() { runs.Add(1) }}
		for i := 0; i < 5; i++ {
			c.trigger()
			time.Sleep(10 * time.Millisecond)
			synctest.Wait()
			if n := runs.Load(); n != 0 {
				t.Fatalf("ran %d times before the triggers settled", n)
			}
		}
		time.Sleep(50 * time.Millisecond)
		synctest.Wait()
		if n := runs.Load(); n != 1 {
			t.Fatalf("ran %d times %v after the last trigger, want 1", n, c.delay)
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if n := runs.Load(); n != 1 {
			t.Errorf("ran %d times in all, want 1", n)
		}
	})
}

// Two restarts must never interleave: the second UpdateSettings then arrived
// after the first Start and was ignored, leaving the engine on old settings.
func TestCoalescerRunsNeverOverlap(t *testing.T) {
	var running, overlaps, runs atomic.Int32
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	c := &coalescer{delay: time.Millisecond, run: func() {
		if running.Add(1) > 1 {
			overlaps.Add(1)
		}
		entered <- struct{}{}
		<-release
		running.Add(-1)
		runs.Add(1)
	}}
	c.trigger()
	<-entered // the first run is in progress, like a slow engine Stop
	c.trigger()
	select {
	case <-entered:
		t.Fatal("the second run started while the first was still going")
	case <-time.After(100 * time.Millisecond):
	}
	release <- struct{}{}
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("the second run never started")
	}
	release <- struct{}{}
	c.stop()
	if overlaps.Load() != 0 {
		t.Errorf("%d runs overlapped", overlaps.Load())
	}
	if runs.Load() != 2 {
		t.Errorf("ran %d times, want 2", runs.Load())
	}
}

// A restart still waiting when the app quits must not start the engine again.
func TestCoalescerStopCancelsPendingRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var runs atomic.Int32
		c := &coalescer{delay: 30 * time.Millisecond, run: func() { runs.Add(1) }}
		c.trigger()
		c.stop()
		c.trigger() // ignored once stopped
		time.Sleep(time.Second)
		synctest.Wait()
		if runs.Load() != 0 {
			t.Errorf("ran %d times after stop, want 0", runs.Load())
		}
	})
}

// stop waits for a run in progress, so the caller can stop the engine after
// it without racing the restart.
func TestCoalescerStopWaitsForRunInProgress(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var finished atomic.Bool
	c := &coalescer{delay: time.Millisecond, run: func() {
		close(entered)
		<-release
		finished.Store(true)
	}}
	c.trigger()
	<-entered
	stopped := make(chan struct{})
	go func() {
		c.stop()
		close(stopped)
	}()
	select {
	case <-stopped:
		t.Fatal("stop returned while a run was in progress")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("stop never returned")
	}
	if !finished.Load() {
		t.Error("stop returned before the run finished")
	}
}
