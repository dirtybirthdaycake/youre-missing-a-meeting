package coalesce

import (
	"sync/atomic"
	"testing"
	"time"
)

// Requests made while a save runs collapse into one more run, and Wait
// returns once that run is done.
func TestRunner_CollapsesRequestsMadeWhileRunning(t *testing.T) {
	var b Runner
	b.Wait() // nothing running: returns at once

	var runs atomic.Int32
	gate := make(chan struct{})
	started := make(chan struct{}, 10)
	save := func() {
		runs.Add(1)
		started <- struct{}{}
		<-gate
	}
	b.Request(save)
	<-started
	for i := 0; i < 5; i++ {
		b.Request(save)
	}
	close(gate)
	b.Wait()
	if got := runs.Load(); got != 2 {
		t.Errorf("save ran %d times, want 2 (the first and one for the requests made meanwhile)", got)
	}

	// Once idle, a new request runs again.
	b.Request(save)
	b.Wait()
	if got := runs.Load(); got != 3 {
		t.Errorf("save ran %d times after an idle request, want 3", got)
	}
}

// Request never waits for the save it starts.
func TestRunner_RequestDoesNotWait(t *testing.T) {
	var b Runner
	gate := make(chan struct{})
	returned := make(chan struct{})
	go func() {
		b.Request(func() { <-gate })
		b.Request(func() { <-gate })
		close(returned)
	}()
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("Request waited for the save")
	}
	close(gate)
	b.Wait()
}
