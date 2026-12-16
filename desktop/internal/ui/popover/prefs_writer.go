package popover

import (
	"sync"

	"fyne.io/fyne/v2"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/coalesce"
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

	mu     sync.Mutex
	latest bool // the value to store; guarded by mu
	writes coalesce.Runner
}

// set stores v under the writer's key in the background.
func (pw *prefs_writer) set(v bool) {
	pw.mu.Lock()
	pw.latest = v
	pw.mu.Unlock()
	pw.writes.Request(pw.store)
}

// store writes the latest value. A value set while it runs is written by
// the run the Runner adds for it.
func (pw *prefs_writer) store() {
	pw.mu.Lock()
	v := pw.latest
	pw.mu.Unlock()
	pw.prefs.SetBool(pw.key, v)
}

// wait returns once every value set so far has been stored.
func (pw *prefs_writer) wait() { pw.writes.Wait() }
