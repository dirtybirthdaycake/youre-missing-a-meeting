package main

import (
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/updater"
)

// fake_auto wires an auto_installer to plain fields: timers are queued and
// run by hand, so a test decides when a retry happens.
type fake_auto struct {
	enabled  bool
	snap     updater.Snapshot
	quiet    bool
	installs int
	timers   []queued_timer
}

type queued_timer struct {
	d time.Duration
	f func()
}

func (f *fake_auto) installer() *auto_installer {
	return &auto_installer{
		enabled:  func() bool { return f.enabled },
		snapshot: func() updater.Snapshot { return f.snap },
		quiet:    func() bool { return f.quiet },
		install:  func(string) { f.installs++ },
		after:    func(d time.Duration, fn func()) { f.timers = append(f.timers, queued_timer{d, fn}) },
	}
}

// run_timers runs the timers queued so far, and returns their delays.
func (f *fake_auto) run_timers() []time.Duration {
	queued := f.timers
	f.timers = nil
	var delays []time.Duration
	for _, q := range queued {
		delays = append(delays, q.d)
		q.f()
	}
	return delays
}

func ready(tag string) updater.Snapshot {
	return updater.Snapshot{State: updater.StateReady, Latest: tag, CanInstall: true}
}

func TestAutoInstaller_InstallsAReadyUpdateWithoutAClick(t *testing.T) {
	f := &fake_auto{enabled: true, quiet: true, snap: ready("v1.1.0")}
	a := f.installer()
	if !a.consider(f.snap) {
		t.Fatal("a ready update should install on its own")
	}
	// The same release reported again (a later check) is not scheduled twice.
	if !a.consider(f.snap) {
		t.Error("a scheduled release should still suppress the ready notice")
	}
	if delays := f.run_timers(); len(delays) != 1 || delays[0] != 0 {
		t.Fatalf("want one immediate attempt, got %v", delays)
	}
	if f.installs != 1 {
		t.Errorf("installs = %d, want 1", f.installs)
	}
	// An install that sent the update back to download again can be
	// scheduled once more when it is ready.
	if !a.consider(f.snap) || len(f.timers) != 1 {
		t.Error("a release whose install was started should be schedulable again")
	}
}

func TestAutoInstaller_WaitsForAQuietMoment(t *testing.T) {
	f := &fake_auto{enabled: true, quiet: false, snap: ready("v1.1.0")}
	a := f.installer()
	a.consider(f.snap)
	f.run_timers()
	if f.installs != 0 {
		t.Fatal("must not install while the moment is busy")
	}
	if len(f.timers) != 1 || f.timers[0].d != auto_install_retry {
		t.Fatalf("want a retry after %v, got %+v", auto_install_retry, f.timers)
	}
	f.quiet = true
	f.run_timers()
	if f.installs != 1 {
		t.Errorf("installs = %d, want 1 once quiet", f.installs)
	}
}

func TestAutoInstaller_LeavesItToTheUser(t *testing.T) {
	cases := map[string]struct {
		enabled bool
		snap    updater.Snapshot
	}{
		"setting off":     {false, ready("v1.1.0")},
		"not ready":       {true, updater.Snapshot{State: updater.StateAvailable, Latest: "v1.1.0"}},
		"no release":      {true, ready("")},
		"install failed":  {true, updater.Snapshot{State: updater.StateReady, Latest: "v1.1.0", Err: "Couldn't install"}},
		"package manager": {true, updater.Snapshot{State: updater.StateReady, Latest: "v1.1.0", ManagedBy: "Scoop"}},
	}
	for name, c := range cases {
		f := &fake_auto{enabled: c.enabled, quiet: true, snap: c.snap}
		if f.installer().consider(c.snap) {
			t.Errorf("%s: should not install on its own", name)
		}
		if len(f.timers) != 0 {
			t.Errorf("%s: scheduled an attempt", name)
		}
	}
}

func TestAutoInstaller_SkipsAReleaseWhoseInstallFailed(t *testing.T) {
	f := &fake_auto{enabled: true, quiet: true, snap: ready("v1.1.0")}
	a := f.installer()
	a.skip_release("v1.1.0")
	if a.consider(f.snap) {
		t.Error("a release whose install did not happen must wait for a click")
	}
	// A newer release installs on its own again.
	f.snap = ready("v1.2.0")
	if !a.consider(f.snap) {
		t.Error("a newer release should install on its own")
	}
	f.run_timers()
	if f.installs != 1 {
		t.Errorf("installs = %d, want 1", f.installs)
	}
}

func TestAutoInstaller_GivesUpWhenThingsChange(t *testing.T) {
	// A newer release replaced the one that was waiting.
	f := &fake_auto{enabled: true, quiet: false, snap: ready("v1.1.0")}
	a := f.installer()
	a.consider(f.snap)
	f.run_timers() // busy: retry queued
	f.snap = updater.Snapshot{State: updater.StateDownloading, Latest: "v1.2.0"}
	f.quiet = true
	f.run_timers()
	if f.installs != 0 || len(f.timers) != 0 {
		t.Fatalf("a replaced release must not install: installs=%d timers=%d", f.installs, len(f.timers))
	}
	// Once it was dropped, the same release can be scheduled again.
	f.snap = ready("v1.1.0")
	if !a.consider(f.snap) || len(f.timers) != 1 {
		t.Error("a dropped release should be schedulable again")
	}

	// The setting was turned off while waiting.
	g := &fake_auto{enabled: true, quiet: false, snap: ready("v1.1.0")}
	b := g.installer()
	b.consider(g.snap)
	g.run_timers()
	g.enabled = false
	g.quiet = true
	g.run_timers()
	if g.installs != 0 {
		t.Error("turning the setting off must stop a waiting install")
	}
}

func TestNoMeetingSoon(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	at := func(d time.Duration) calendar.Meeting { return calendar.Meeting{Start: now.Add(d)} }
	cases := []struct {
		name     string
		meetings []calendar.Meeting
		want     bool
	}{
		{"none", nil, true},
		{"starts now", []calendar.Meeting{at(0)}, false},
		{"starts in 9 min", []calendar.Meeting{at(9 * time.Minute)}, false},
		{"starts in 10 min", []calendar.Meeting{at(auto_install_quiet_before)}, true},
		{"under way", []calendar.Meeting{at(-5 * time.Minute)}, true},
		{"one of several soon", []calendar.Meeting{at(time.Hour), at(2 * time.Minute)}, false},
	}
	for _, c := range cases {
		if got := no_meeting_soon(c.meetings, now); got != c.want {
			t.Errorf("%s: no_meeting_soon = %v, want %v", c.name, got, c.want)
		}
	}
}
