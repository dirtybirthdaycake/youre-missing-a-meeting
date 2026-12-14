package engine

import "sync"

// background_save runs a save off the caller's goroutine. The tray and the
// popover pause and snooze on the UI goroutine, and a save syncs a file to
// disk, which can take long enough on a busy or scanned disk to freeze the
// window. The state changes in memory at once; only the write waits.
//
// One save runs at a time. Requests that arrive while it runs collapse into
// one more run, which writes whatever is current by then, so the last
// request always reaches the disk.
type background_save struct {
	mu      sync.Mutex
	running bool
	again   bool
	idle    chan struct{} // closed when the current run ends; nil when idle
}

// request runs save in the background, or once more after the run in
// progress.
func (b *background_save) request(save func()) {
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

// wait returns once no save is running or waiting to run.
func (b *background_save) wait() {
	b.mu.Lock()
	idle := b.idle
	b.mu.Unlock()
	if idle != nil {
		<-idle
	}
}
