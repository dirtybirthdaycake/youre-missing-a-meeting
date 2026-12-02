package engine

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
)

// controls is the user's quick-toggle state from the tray: pause and
// per-calendar mute. It is runtime state rather than configuration, so it is
// stored next to the snooze file instead of in the .env.
type controls struct {
	// PausedUntil is when alerts resume. Zero means not paused.
	PausedUntil time.Time `json:"paused_until,omitempty"`
	// PausedForever means paused until the user resumes, whatever PausedUntil says.
	PausedForever bool `json:"paused_forever,omitempty"`
	// Muted holds the feed URLs of calendars whose alerts are silenced.
	Muted map[string]bool `json:"muted,omitempty"`
}

// controls_path returns where controls are persisted, or "" for none.
func controls_path(snooze_file string) string {
	if snooze_file == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(snooze_file), "controls.json")
}

func (e *Engine) load_controls() {
	if e.controls_file == "" {
		return
	}
	data, err := os.ReadFile(e.controls_file)
	if err != nil {
		return // missing file is normal on first run
	}
	var c controls
	if err = json.Unmarshal(data, &c); err != nil {
		log.Printf("controls load: %v", err)
		return
	}
	e.ctlMu.Lock()
	e.ctl = c
	if e.ctl.Muted == nil {
		e.ctl.Muted = map[string]bool{}
	}
	e.ctlMu.Unlock()
}

// save_controls writes the controls to disk. Call without ctlMu held.
func (e *Engine) save_controls() {
	if e.controls_file == "" {
		return
	}
	e.ctlMu.Lock()
	data, err := json.Marshal(e.ctl)
	e.ctlMu.Unlock()
	if err != nil {
		log.Printf("controls marshal: %v", err)
		return
	}
	if err = os.WriteFile(e.controls_file, data, 0o600); err != nil {
		log.Printf("controls save: %v", err)
	}
}

// SetPaused pauses alerts until Resume (true) or resumes them (false).
// While paused the engine keeps fetching so the tray stays current, but
// reminders that come due are dropped rather than queued up for a burst on
// resume.
func (e *Engine) SetPaused(paused bool) {
	e.ctlMu.Lock()
	e.ctl.PausedForever = paused
	e.ctl.PausedUntil = time.Time{}
	e.ctlMu.Unlock()
	e.save_controls()
}

// PauseUntil pauses alerts until t. A time in the past resumes them.
func (e *Engine) PauseUntil(t time.Time) {
	e.ctlMu.Lock()
	e.ctl.PausedForever = false
	e.ctl.PausedUntil = t
	e.ctlMu.Unlock()
	e.save_controls()
}

// PauseFor pauses alerts for d from now.
func (e *Engine) PauseFor(d time.Duration) {
	e.PauseUntil(time.Now().Add(d))
}

// Resume turns alerts back on.
func (e *Engine) Resume() {
	e.SetPaused(false)
}

// Paused reports whether alerts are currently paused.
func (e *Engine) Paused() bool {
	paused, _, _ := e.PauseState()
	return paused
}

// PauseState reports whether alerts are paused, until when, and whether the
// pause lasts until the user resumes (in which case until is zero).
func (e *Engine) PauseState() (paused bool, until time.Time, forever bool) {
	e.ctlMu.Lock()
	defer e.ctlMu.Unlock()
	if e.ctl.PausedForever {
		return true, time.Time{}, true
	}
	if e.ctl.PausedUntil.After(time.Now()) {
		return true, e.ctl.PausedUntil, false
	}
	return false, time.Time{}, false
}

// SetCalendarMuted silences (or un-silences) alerts for the calendar with the
// given feed URL. Its meetings stay visible in the tray.
func (e *Engine) SetCalendarMuted(url string, muted bool) {
	e.ctlMu.Lock()
	if e.ctl.Muted == nil {
		e.ctl.Muted = map[string]bool{}
	}
	if muted {
		e.ctl.Muted[url] = true
	} else {
		delete(e.ctl.Muted, url)
	}
	e.ctlMu.Unlock()
	e.save_controls()
}

// CalendarMuted reports whether alerts for the calendar with this feed URL
// are silenced.
func (e *Engine) CalendarMuted(url string) bool {
	e.ctlMu.Lock()
	defer e.ctlMu.Unlock()
	return e.ctl.Muted[url]
}

// meeting_muted reports whether m comes from a muted calendar.
func (e *Engine) meeting_muted(m calendar.Meeting) bool {
	if m.CalendarIdx < 0 || m.CalendarIdx >= len(e.settings.Calendars) {
		return false
	}
	return e.CalendarMuted(e.settings.Calendars[m.CalendarIdx].URL)
}

// Refresh asks the engine to fetch every calendar now instead of waiting for
// the next scheduled check. It returns immediately; Status reports progress.
func (e *Engine) Refresh() {
	e.poke()
}
