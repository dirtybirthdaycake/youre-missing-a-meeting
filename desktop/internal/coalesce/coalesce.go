// Package coalesce runs slow writes, such as a file synced to disk, off the
// UI goroutine: on a busy or scanned disk a sync can take long enough to
// freeze the window. The state changes in memory at once; only the write
// waits.
package coalesce

import "sync"

// Runner runs a write off the caller's goroutine. The zero value is ready.
//
// One run happens at a time. Requests that arrive while it runs collapse
// into one more run of the function the first request gave, which must
// write whatever is current by then, so the last request always reaches
// the disk.
type Runner struct {
	mu      sync.Mutex
	running bool
	again   bool
	idle    chan struct{} // closed when the current run ends; nil when idle
}

// Request runs save in the background, or once more after the run in
// progress. It never waits for a run.
func (b *Runner) Request(save func()) {
	b.mu.Lock()
	if b.running {
		b.again = true
		b.mu.Unlock()
		return
	}
	b.running = true
	b.idle = make(chan struct{})
	b.mu.Unlock()
	go func() {
		for {
			save()
			b.mu.Lock()
			if !b.again {
				b.running = false
				close(b.idle)
				b.idle = nil
				b.mu.Unlock()
				return
			}
			b.again = false
			b.mu.Unlock()
		}
	}()
}

// Wait returns once no run is in progress or waiting to start.
func (b *Runner) Wait() {
	b.mu.Lock()
	idle := b.idle
	b.mu.Unlock()
	if idle != nil {
		<-idle
	}
}
