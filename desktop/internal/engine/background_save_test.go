package engine

import (
	"sync/atomic"
	"testing"
	"time"
)

// Requests made while a save runs collapse into one more run, and wait
// returns once that run is done.
func TestBackgroundSave_CollapsesRequestsMadeWhileRunning(t *testing.T) {
	var b background_save
	b.wait() // nothing running: returns at once

	var runs atomic.Int32
	gate := make(chan struct{})
	started := make(chan struct{}, 10)
	save := func() {
		runs.Add(1)
		started <- struct{}{}
		<-gate
	}
	b.request(save)
	<-started
	for i := 0; i < 5; i++ {
		b.request(save)
	}
	close(gate)
	b.wait()
	if got := runs.Load(); got != 2 {
		t.Errorf("save ran %d times, want 2 (the first and one for the requests made meanwhile)", got)
	}

	// Once idle, a new request runs again.
	b.request(save)
	b.wait()
	if got := runs.Load(); got != 3 {
		t.Errorf("save ran %d times after an idle request, want 3", got)
	}
}

// request never waits for the save it starts.
func TestBackgroundSave_RequestDoesNotWait(t *testing.T) {
	var b background_save
	gate := make(chan struct{})
	returned := make(chan struct{})
	go func() {
		b.request(func() { <-gate })
		b.request(func() { <-gate })
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("request waited for the save")
	}
	close(gate)
	b.wait()
}
