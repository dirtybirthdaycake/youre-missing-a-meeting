package tray

import (
	"fmt"
	"net/url"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/assets"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
)

// alert_duration is how long the tray icon stays in the alerted state
// after the last alert fires before reverting to the normal icon.
const alert_duration = 5 * time.Minute

// icon_state is which of the tray icons is showing.
type icon_state int

const (
	icon_normal icon_state = iota
	icon_alerted
	icon_paused
)

// Manager owns the system-tray icon and menu.
// On non-desktop platforms (or when the driver does not support trays)
// all methods become no-ops so the app can still run.
type Manager struct {
	fyneApp        fyne.App
	deskApp        desktop.App // nil when tray is unavailable
	eng            *engine.Engine
	on_settings    func()
	mu             sync.Mutex
	last_alert_at  time.Time
	icon_shown     icon_state // which icon the tray currently shows
	update_version string     // non-empty when a newer release is available
}

// New creates a Manager, sets the tray icon and builds the initial menu.
func New(a fyne.App, eng *engine.Engine, on_settings func()) *Manager {
	m := &Manager{
		fyneApp:     a,
		eng:         eng,
		on_settings: on_settings,
	}
	if desk, ok := a.(desktop.App); ok {
		m.deskApp = desk
		// The tray picks up the app icon when it starts. Setting the tray icon
		// directly before the first menu exists just logs "tray not ready yet".
		if a.Icon() == nil {
			a.SetIcon(assets.IconNormal())
		}
		// New runs on the main goroutine before the event loop starts.
		m.rebuild()
	}
	return m
}

// StartPeriodicUpdate refreshes the menu on a 30-second ticker.
func (m *Manager) StartPeriodicUpdate() {
	if m.deskApp == nil {
		return
	}
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for range t.C {
			m.refresh()
		}
	}()
}

// Update forces an immediate menu refresh. Safe to call from any goroutine.
func (m *Manager) Update() {
	if m.deskApp != nil {
		m.refresh()
	}
}

// IsPaused reports whether alerts are currently paused.
func (m *Manager) IsPaused() bool {
	return m.eng.Paused()
}

// SetAlerted marks that an alert just fired, switching the tray icon to the
// alerted state for alert_duration before it reverts on the next refresh.
func (m *Manager) SetAlerted() {
	m.mu.Lock()
	m.last_alert_at = time.Now()
	m.mu.Unlock()
	m.refresh()
}

// SetUpdateAvailable stores a newer release version string and refreshes the
// menu so an "Update available" item appears.
func (m *Manager) SetUpdateAvailable(version string) {
	m.mu.Lock()
	m.update_version = version
	m.mu.Unlock()
	m.refresh()
}

// refresh rebuilds the icon and menu. It is called from the engine, ticker
// and updater goroutines, and Fyne requires UI calls to be marshalled onto
// its main goroutine. fyne.Do is asynchronous, so this never blocks the caller
// (the engine may be waiting on the UI thread during a settings save).
func (m *Manager) refresh() {
	if m.deskApp == nil {
		return
	}
	fyne.Do(m.rebuild)
}

// rebuild must run on the Fyne main goroutine.
func (m *Manager) rebuild() {
	m.mu.Lock()
	is_paused := m.eng.Paused()
	is_alerted := time.Since(m.last_alert_at) < alert_duration
	update_ver := m.update_version
	m.mu.Unlock()

	m.set_icon(tray_icon(is_paused, is_alerted))

	header := next_meeting_header(m.eng.UpcomingMeetings(), time.Now())
	header.Disabled = true
	items := []*fyne.MenuItem{header, fyne.NewMenuItemSeparator()}
	items = append(items, m.meeting_items()...)
	items = append(items, fyne.NewMenuItemSeparator())

	status, status_err := m.eng.Status()
	status_text := "Status: " + status.String()
	if status_err != nil {
		status_text += " (" + truncate(status_err.Error(), 60) + ")"
	}
	if is_paused {
		status_text = "Status: " + pause_status(m.eng.PausedUntil(), time.Now())
	}
	status_item := fyne.NewMenuItem(status_text, nil)
	status_item.Disabled = true
	items = append(items, status_item)

	if update_ver != "" {
		upd_item := fyne.NewMenuItem("Update available: "+update_ver, func() {
			open_url(m.fyneApp, "https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/latest")
		})
		items = append(items, upd_item)
	}

	items = append(items, fyne.NewMenuItemSeparator())
	items = append(items, fyne.NewMenuItem("Settings…", m.on_settings))

	items = append(items, m.pause_item(is_paused))

	items = append(items, fyne.NewMenuItemSeparator())
	items = append(items, fyne.NewMenuItem("Quit", m.fyneApp.Quit))

	m.deskApp.SetSystemTrayMenu(fyne.NewMenu("", items...))
}

// pause_item is "Resume alerts" while paused, otherwise a "Pause alerts"
// submenu with the pause durations.
func (m *Manager) pause_item(is_paused bool) *fyne.MenuItem {
	if is_paused {
		return fyne.NewMenuItem("Resume alerts", func() {
			m.eng.Resume()
			m.refresh()
		})
	}
	pause_for := func(until func(now time.Time) time.Time) func() {
		return func() {
			m.eng.PauseUntil(until(time.Now()))
			m.refresh()
		}
	}
	item := fyne.NewMenuItem("Pause alerts", nil)
	item.ChildMenu = fyne.NewMenu("",
		fyne.NewMenuItem("For 30 minutes", pause_for(func(now time.Time) time.Time { return now.Add(30 * time.Minute) })),
		fyne.NewMenuItem("For 1 hour", pause_for(func(now time.Time) time.Time { return now.Add(time.Hour) })),
		fyne.NewMenuItem("For the rest of today", pause_for(engine.EndOfDay)),
		fyne.NewMenuItem("Until I resume", pause_for(func(time.Time) time.Time { return engine.PausedIndefinitely })),
	)
	return item
}

// pause_status describes the current pause for the status line.
func pause_status(until, now time.Time) string {
	if until.IsZero() || !until.Before(engine.PausedIndefinitely) {
		return "alerts paused"
	}
	// A pause read back from disk carries the offset it was saved with.
	until = until.In(now.Location())
	if until.Equal(engine.EndOfDay(now)) {
		return "alerts paused for the rest of today"
	}
	if until.YearDay() == now.YearDay() && until.Year() == now.Year() {
		return "alerts paused until " + until.Format("3:04 PM")
	}
	return "alerts paused until " + until.Format("Mon 3:04 PM")
}

// tray_icon picks the icon for the current state. Paused wins over alerted:
// no alerts fire while paused, so the paused state is what the user needs
// to see.
func tray_icon(is_paused, is_alerted bool) icon_state {
	if is_paused {
		return icon_paused
	}
	if is_alerted {
		return icon_alerted
	}
	return icon_normal
}

// set_icon swaps the tray icon when the state changes. Main goroutine only.
func (m *Manager) set_icon(state icon_state) {
	if state == m.icon_shown {
		return
	}
	m.icon_shown = state
	switch state {
	case icon_paused:
		m.deskApp.SetSystemTrayIcon(assets.IconPaused())
	case icon_alerted:
		m.deskApp.SetSystemTrayIcon(assets.IconAlerted())
	default:
		m.deskApp.SetSystemTrayIcon(assets.IconNormal())
	}
}

func (m *Manager) meeting_items() []*fyne.MenuItem {
	all := m.eng.UpcomingMeetings()
	now := time.Now()

	var upcoming []calendar.Meeting
	for _, meet := range all {
		if shown_in_tray(meet, now) {
			upcoming = append(upcoming, meet)
		}
	}
	if len(upcoming) > 5 {
		upcoming = upcoming[:5]
	}

	if len(upcoming) == 0 {
		no_meetings := fyne.NewMenuItem("No upcoming meetings", nil)
		no_meetings.Disabled = true
		return []*fyne.MenuItem{no_meetings}
	}

	items := make([]*fyne.MenuItem, 0, len(upcoming))
	for _, meet := range upcoming {
		meet := meet
		label := meeting_label(meet, now)
		overlaps := calendar.Overlapping(meet, upcoming)
		if len(overlaps) > 0 {
			label = "[!] " + label
		}

		// When a join URL is present, clicking the top-level item opens it directly.
		var top_action func()
		if meet.JoinURL != "" {
			join_url := meet.JoinURL
			top_action = func() { open_url(m.fyneApp, join_url) }
		}
		item := fyne.NewMenuItem(label, top_action)

		// Build child menu: open link (if available) + snooze options.
		var children []*fyne.MenuItem
		if meet.JoinURL != "" {
			join_url := meet.JoinURL
			children = append(children, fyne.NewMenuItem("Open meeting", func() {
				open_url(m.fyneApp, join_url)
			}))
			children = append(children, fyne.NewMenuItemSeparator())
		}
		if len(overlaps) > 0 {
			conflict := fyne.NewMenuItem(overlap_label(overlaps), nil)
			conflict.Disabled = true
			children = append(children, conflict, fyne.NewMenuItemSeparator())
		}
		key := meet.Key()
		eng := m.eng
		children = append(children,
			fyne.NewMenuItem("Remind me in 5 min", func() { eng.Snooze(key, 5*time.Minute) }),
			fyne.NewMenuItem("Remind me in 10 min", func() { eng.Snooze(key, 10*time.Minute) }),
			fyne.NewMenuItem("Remind me in 30 min", func() { eng.Snooze(key, 30*time.Minute) }),
		)
		item.ChildMenu = fyne.NewMenu("", children...)
		items = append(items, item)
	}
	return items
}

// shown_in_tray reports whether m belongs in the menu: anything starting in
// the next 24 hours, plus meetings already under way so the join link stays
// one click away after the start time.
func shown_in_tray(m calendar.Meeting, now time.Time) bool {
	if !m.Start.Before(now.Add(24 * time.Hour)) {
		return false
	}
	if m.Start.After(now) {
		return true
	}
	return !m.IsAllDay && m.End.After(now)
}

// overlap_label names the meeting(s) a meeting clashes with:
// "Overlaps 1:1 with Sam", or "Overlaps Review and 2 more".
func overlap_label(overlaps []calendar.Meeting) string {
	label := "Overlaps " + truncate(overlaps[0].Summary, 30)
	if len(overlaps) > 1 {
		label += fmt.Sprintf(" and %d more", len(overlaps)-1)
	}
	return label
}

func meeting_label(m calendar.Meeting, now time.Time) string {
	return fmt.Sprintf("%s — %s", countdown(m.Start, now), truncate(m.Summary, 30))
}

// countdown is the "when" part of a menu label. It rounds the same way as
// reminder titles ("Meeting in 6 min" shows as "in 6m"), and switches to the
// clock time an hour or more out.
func countdown(start, now time.Time) string {
	mins := calendar.MinutesUntil(start, now)
	if mins < 1 {
		return "now"
	}
	if mins < 60 {
		return fmt.Sprintf("in %dm", mins)
	}
	return start.Format("3:04 PM")
}

// truncate shortens s to at most max characters, counting runes so that
// non-ASCII titles are never cut in the middle of a character.
func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-1]) + "…"
}

func open_url(a fyne.App, raw string) {
	u, err := url.Parse(raw)
	if err != nil {
		return
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return // never hand an arbitrary scheme from a calendar feed to the OS
	}
	go func() { _ = a.OpenURL(u) }()
}

// next_meeting_header returns a disabled label item showing the soonest
// upcoming meeting within the next 24 hours, or "No upcoming meetings".
func next_meeting_header(all []calendar.Meeting, now time.Time) *fyne.MenuItem {
	var soonest *calendar.Meeting
	for i := range all {
		m := &all[i]
		if !shown_in_tray(*m, now) {
			continue
		}
		if soonest == nil || m.Start.Before(soonest.Start) {
			soonest = m
		}
	}
	if soonest == nil {
		return fyne.NewMenuItem("No upcoming meetings", nil)
	}
	when := countdown(soonest.Start, now)
	return fyne.NewMenuItem(fmt.Sprintf("Next: %s (%s)", truncate(soonest.Summary, 28), when), nil)
}
