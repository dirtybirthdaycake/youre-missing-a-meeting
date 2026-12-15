package popover

import (
	"sync"

	"fyne.io/fyne/v2"
)

// prefs_writer stores a boolean preference off the UI goroutine. Fyne
// writes the whole preferences file, synced to disk, on every Set, which is
// too slow for a click handler on a busy or scanned disk.
//
// Writes run one at a time on their own goroutine, and a value set while one
// runs replaces any value still waiting, so the last value set is the one
// stored.
type prefs_writer struct {
	prefs fyne.Preferences
	key   string

	mu      sync.Mutex
	pending *bool
	idle    chan struct{} // closed when the writer goroutine ends; nil when idle
}

// set stores v under the writer's key in the background.
func (pw *prefs_writer) set(v bool) {
	pw.mu.Lock()
	defer pw.mu.Unlock()
	pw.pending = &v
	if pw.idle != nil {
		return // the running writer picks it up
	}
	pw.idle = make(chan struct{})
	go pw.run(pw.idle)
}

func (pw *prefs_writer) run(idle chan struct{}) {
	for {
		pw.mu.Lock()
		next := pw.pending
		pw.pending = nil
		if next == nil {
			pw.idle = nil
			close(idle)
			pw.mu.Unlock()
			return
		}
		pw.mu.Unlock()
		pw.prefs.SetBool(pw.key, *next)
	}
}

// wait returns once every value set so far has been stored.
func (pw *prefs_writer) wait() {
	pw.mu.Lock()
	idle := pw.idle
	pw.mu.Unlock()
	if idle != nil {
		<-idle
	}
}
