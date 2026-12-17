package engine

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/atomicfile"
)

// pause_file_name is the file, next to the snooze file, that holds the pause.
const pause_file_name = "pause.json"

// PausedIndefinitely is the pause-until value that means "until resumed".
var PausedIndefinitely = time.Date(9999, time.December, 31, 0, 0, 0, 0, time.UTC)

type pause_record struct {
	Until time.Time `json:"until"`
}

// PauseUntil stops alert delivery until the given time. While paused the
// engine keeps fetching so the tray stays current, but reminders that come
// due are dropped rather than queued up for a burst on resume. Alerts resume
// on their own once until has passed. A zero or past time resumes at once.
func (e *Engine) PauseUntil(until time.Time) {
	if !until.After(time.Now()) {
		until = time.Time{}
	}
	e.pause_mu.Lock()
	e.pause_until = until
	e.pause_mu.Unlock()
	// The tray and the popover call this on the UI goroutine.
	e.pause_saves.Request(e.save_pause)
	e.poke()
}

// Resume turns alert delivery back on.
func (e *Engine) Resume() { e.PauseUntil(time.Time{}) }

// Paused reports whether alerts are currently paused.
func (e *Engine) Paused() bool { return e.paused_at(time.Now()) }

// PausedUntil returns when the current pause ends: the zero time when alerts
// are not paused, or PausedIndefinitely when they are paused until resumed.
func (e *Engine) PausedUntil() time.Time {
	now := time.Now()
	e.pause_mu.Lock()
	defer e.pause_mu.Unlock()
	if !e.pause_until.After(now) {
		return time.Time{}
	}
	return e.pause_until
}

// EndOfDay returns the next local midnight after now, for "pause for the rest
// of today".
func EndOfDay(now time.Time) time.Time {
	// time.Date normalises day+1 and stays on the wall clock across DST.
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
}

func (e *Engine) paused_at(now time.Time) bool {
	e.pause_mu.Lock()
	defer e.pause_mu.Unlock()
	return e.pause_until.After(now)
}

// pause_expiry returns when a timed pause ends, so the loop can wake then.
// An indefinite pause has no expiry.
func (e *Engine) pause_expiry() (time.Time, bool) {
	e.pause_mu.Lock()
	defer e.pause_mu.Unlock()
	if e.pause_until.IsZero() || !e.pause_until.Before(PausedIndefinitely) {
		return time.Time{}, false
	}
	return e.pause_until, true
}

// clear_expired_pause forgets a pause whose time has passed, so the
// persisted file does not outlive it.
func (e *Engine) clear_expired_pause(now time.Time) {
	e.pause_mu.Lock()
	is_expired := !e.pause_until.IsZero() && !e.pause_until.After(now)
	if is_expired {
		e.pause_until = time.Time{}
	}
	e.pause_mu.Unlock()
	if is_expired {
		e.save_pause()
	}
}

// load_pause reads the pause file. A pause that has already ended is ignored.
func (e *Engine) load_pause() {
	if e.pause_file == "" {
		return
	}
	data, err := os.ReadFile(e.pause_file)
	if err != nil {
		return // missing file is normal when alerts are not paused
	}
	var rec pause_record
	if err = json.Unmarshal(data, &rec); err != nil {
		log.Printf("pause load: %v", err)
		return
	}
	if !rec.Until.After(time.Now()) {
		return
	}
	e.pause_mu.Lock()
	e.pause_until = rec.Until
	e.pause_mu.Unlock()
}

// save_pause writes the pause to disk, or removes the file when not paused.
func (e *Engine) save_pause() {
	if e.pause_file == "" {
		return
	}
	// Read and write under one lock, so two saves cannot land in the wrong
	// order and leave the older pause on disk.
	e.pause_save_mu.Lock()
	defer e.pause_save_mu.Unlock()
	e.pause_mu.Lock()
	until := e.pause_until
	e.pause_mu.Unlock()

	if until.IsZero() {
		if err := os.Remove(e.pause_file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Printf("pause clear: %v", err)
		}
		return
	}
	data, err := json.Marshal(pause_record{Until: until})
	if err != nil {
		log.Printf("pause marshal: %v", err)
		return
	}
	if err = atomicfile.WriteFile(e.pause_file, data, 0o600); err != nil {
		log.Printf("pause save: %v", err)
	}
}
