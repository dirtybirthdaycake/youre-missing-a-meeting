package popover

import (
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// slow_prefs blocks every SetBool until release, standing in for Fyne's
// synced write of the preferences file on a slow disk.
type slow_prefs struct {
	fyne.Preferences
	gate    chan struct{}
	mu      sync.Mutex
	written []bool
}

func (s *slow_prefs) SetBool(key string, v bool) {
	<-s.gate
	s.mu.Lock()
	s.written = append(s.written, v)
	s.mu.Unlock()
	s.Preferences.SetBool(key, v)
}

// Folding "Later today" must not wait for the preferences file, and quick
// folds in a row store the last state.
func TestPrefsWriter_DoesNotWaitAndKeepsTheLastValue(t *testing.T) {
	a := test.NewTempApp(t)
	prefs := &slow_prefs{Preferences: a.Preferences(), gate: make(chan struct{})}
	pw := &prefs_writer{prefs: prefs, key: prefs_later_open}

	done := make(chan struct{})
	go func() {
		defer close(done)
		pw.set(false)
		pw.set(true)
		pw.set(false)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		close(prefs.gate)
		t.Fatal("set waited for the preferences write")
	}
	close(prefs.gate)
	pw.wait()
	if prefs.Bool(prefs_later_open) {
		t.Error("stored true, want the last value set (false)")
	}
	prefs.mu.Lock()
	n := len(prefs.written)
	prefs.mu.Unlock()
	if n > 2 {
		t.Errorf("%d writes for 3 quick sets, want at most 2 (values set during a write collapse)", n)
	}
	pw.wait() // idle: returns at once
}
