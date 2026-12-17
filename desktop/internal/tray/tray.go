package tray

import (
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/systray"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/assets"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/openurl"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/placement"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/popover"
)

// alert_duration is how long the tray icon stays in the alerted state
// after the last alert fires before reverting to the normal icon.
const alert_duration = 5 * time.Minute

// reopen_guard ignores a tray click that arrives right after the popover
// hid itself on focus loss: that click is what took the focus away, and the
// user meant it to close the popover, not to reopen it.
const reopen_guard = 400 * time.Millisecond

// focus_grace is how long after the popover opens a loss of focus by
// another app window is taken as the popover taking focus, not as a click
// elsewhere. Past it, a window manager that never gave the popover focus
// cannot leave it open for good.
const focus_grace = time.Second

const releases_url = "https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/latest"

// icon_state is which of the tray icons is showing.
type icon_state int

const (
	icon_normal icon_state = iota
	icon_alerted
	icon_paused
)

// Options wires the tray to the rest of the app.
type Options struct {
	// OnSettings opens the settings window.
	OnSettings func()
	// Calendars returns the current calendar list (names and feed URLs).
	Calendars func() []config.CalendarConfig
	// OnMute mutes or unmutes a calendar (0-indexed) and persists it.
	OnMute func(cal_idx int, muted bool)
	// OnUpdate handles a click on the popover's update link; nil opens the
	// releases page.
	OnUpdate func()
	// OnUpdatedNotice is told of a click on the "Updated to" notice, which
	// SetUpdatedNotice shows, after its page has opened; it should
	// acknowledge the notice.
	OnUpdatedNotice func()
}

// Manager owns the system-tray icon, its right-click menu and the popover
// that opens on left-click (design language section 7).
// On non-desktop platforms (or when the driver does not support trays)
// all methods become no-ops so the app can still run.
type Manager struct {
	fyneApp        fyne.App
	deskApp        desktop.App // nil when tray is unavailable
	eng            *engine.Engine
	opts           Options
	mu             sync.Mutex
	last_alert_at  time.Time
	icon_shown     icon_state // which icon the tray currently shows
	update_version string     // non-empty when a newer release is available
	update_ready   bool       // the newer release is downloaded
	updated_to     string     // the version just installed, until acknowledged
	updated_url    string     // that release's "What's new" page

	// menu_paused is the pause state the native menu was built for; the menu
	// is only rebuilt when it changes. Touched only on the Fyne goroutine.
	menu_built   bool
	menu_paused  bool
	menu_updated string

	// Popover state; touched only on the Fyne goroutine.
	pop         *popover.Popover
	pop_win     fyne.Window
	pop_visible bool
	pop_anchor  *placement.Anchor // where the visible popover was placed; nil while it is hidden
	pop_hid_at  time.Time
	// pop_awaiting_focus is set from when the popover opens until it gains
	// focus; pop_shown_at is when it opened.
	pop_awaiting_focus bool
	pop_shown_at       time.Time
	pop_stop           chan struct{}
	// near_pointer places the popover when it opens and at_anchor puts it
	// back after a resize. Variables so tests can stand in for the window
	// system.
	near_pointer func(fyne.Window) *placement.Anchor
	at_anchor    func(fyne.Window, placement.Anchor)
}

// New creates a Manager, sets the tray icon and builds the menu and popover.
func New(a fyne.App, eng *engine.Engine, opts Options) *Manager {
	m := &Manager{fyneApp: a, eng: eng, opts: opts}
	desk, ok := a.(desktop.App)
	if !ok {
		return m
	}
	m.deskApp = desk
	// The tap handler must be registered before the first tray call: on
	// Linux the StatusNotifierItem decides once, at start, whether the icon
	// is a menu or can be activated (docs/research/tray-click-position.md).
	// SetSystemTrayWindow is deliberately not used; it would replace this
	// handler with one that cannot position the window.
	systray.SetOnTapped(func() { fyne.Do(m.toggle_popover) })
	// The tray picks up the app icon when it starts. Setting the tray icon
	// directly before the first menu exists just logs "tray not ready yet".
	if a.Icon() == nil {
		a.SetIcon(assets.IconNormal())
	}
	// New runs on the main goroutine before the event loop starts.
	m.setup_popover()
	m.rebuild()
	return m
}

func (m *Manager) setup_popover() {
	m.pop = popover.New(m.popover_options())

	var win fyne.Window
	if drv, ok := m.fyneApp.Driver().(desktop.Driver); ok {
		win = drv.CreateSplashWindow()
	} else {
		win = m.fyneApp.NewWindow("")
	}
	win.SetTitle("You're Missing a Meeting")
	win.SetPadded(false)
	win.SetContent(container.NewVScroll(m.pop.Content()))
	win.SetCloseIntercept(m.hide_popover)
	win.Canvas().SetOnTypedKey(func(k *fyne.KeyEvent) {
		if k.Name == fyne.KeyEscape {
			m.hide_popover()
		}
	})
	m.pop_win = win
	m.near_pointer = placement.NearPointer
	m.at_anchor = placement.AtAnchor
	m.fit_popover()

	m.fyneApp.Lifecycle().SetOnEnteredForeground(m.on_entered_foreground)
	m.fyneApp.Lifecycle().SetOnExitedForeground(m.on_exited_foreground)
}

// on_entered_foreground runs when one of the app's windows gains focus. The
// first one after the popover opens is the popover taking focus.
func (m *Manager) on_entered_foreground() {
	if m.pop_visible && m.pop_awaiting_focus {
		m.pop_awaiting_focus = false
	}
}

// on_exited_foreground runs when the focused app window loses focus and no
// other app window had it yet. It hides the popover, so a click anywhere
// else closes it, except while the popover is still taking focus: opening it
// while the Settings window has focus makes Settings lose focus first, and
// that must not close the popover that is just opening.
func (m *Manager) on_exited_foreground() {
	if !m.pop_visible {
		return
	}
	if m.pop_awaiting_focus && time.Since(m.pop_shown_at) < focus_grace {
		return
	}
	m.hide_popover()
	m.pop_hid_at = time.Now()
}

// popover_options wires the popover's actions to the tray and the app.
func (m *Manager) popover_options() popover.Options {
	return popover.Options{
		Source:    m.eng,
		Calendars: m.calendars,
		// The Timezone setting, not the process zone, decides "today".
		Now: m.eng.Now,
		OnSettings: func() {
			m.hide_popover()
			m.open_settings()
		},
		OnOpenURL: func(u string) {
			open_url(m.fyneApp, u)
			m.hide_popover()
		},
		OnMute: func(idx int, muted bool) {
			if m.opts.OnMute != nil {
				m.opts.OnMute(idx, muted)
			}
		},
		UpdateVersion: func() string {
			m.mu.Lock()
			defer m.mu.Unlock()
			return m.update_version
		},
		UpdateReady: func() bool {
			m.mu.Lock()
			defer m.mu.Unlock()
			return m.update_ready
		},
		UpdatedVersion: m.updated_version,
		OnUpdatedNotice: func() {
			m.hide_popover()
			m.updated_notice_clicked()
		},
		OnUpdate: func() {
			m.hide_popover()
			if m.opts.OnUpdate != nil {
				m.opts.OnUpdate()
				return
			}
			open_url(m.fyneApp, releases_url)
		},
		Prefs:    m.fyneApp.Preferences(),
		OnLayout: m.fit_popover,
	}
}

func (m *Manager) calendars() []config.CalendarConfig {
	if m.opts.Calendars == nil {
		return nil
	}
	return m.opts.Calendars()
}

func (m *Manager) open_settings() {
	if m.opts.OnSettings != nil {
		m.opts.OnSettings()
	}
}

// fit_popover is the popover's OnLayout callback, which runs on the Fyne
// goroutine; Resize and the re-placement after it both need it there.
func (m *Manager) fit_popover() {
	if m.pop_win == nil {
		return
	}
	m.pop_win.Resize(fyne.NewSize(popover.Width, m.pop.Height()))
	// A resize keeps the top-left corner, so a popover that opened above the
	// taskbar would grow under it. Put it back against the edge it was
	// anchored to, from the size it has now.
	if m.pop_anchor != nil {
		m.at_anchor(m.pop_win, *m.pop_anchor)
	}
}

func (m *Manager) toggle_popover() {
	if m.pop_visible {
		m.hide_popover()
		return
	}
	if time.Since(m.pop_hid_at) < reopen_guard {
		return
	}
	m.show_popover()
}

func (m *Manager) show_popover() {
	if m.pop_win == nil || m.pop_visible {
		return
	}
	m.pop.Update()
	m.fit_popover()
	// Deferred (#205): Fyne offers no way to position a window before it is
	// shown, so the first frame can paint at screen center before near_pointer
	// moves it. Revisit if Fyne adds a pre-show position.
	m.pop_win.Show()
	m.pop_anchor = m.near_pointer(m.pop_win)
	m.pop_win.RequestFocus()
	m.pop_visible = true
	m.pop_awaiting_focus = true
	m.pop_shown_at = time.Now()

	stop := make(chan struct{})
	m.pop_stop = stop
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				fyne.Do(func() {
					if m.pop_visible {
						m.pop.Tick()
					}
				})
			}
		}
	}()
}

func (m *Manager) hide_popover() {
	if !m.pop_visible {
		return
	}
	m.pop_visible = false
	m.pop_anchor = nil
	if m.pop_stop != nil {
		close(m.pop_stop)
		m.pop_stop = nil
	}
	m.pop_win.Hide()
}

// StartPeriodicUpdate refreshes the tray on a 30-second ticker.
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

// Update forces an immediate refresh. Safe to call from any goroutine.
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

// SetUpdateAvailable stores a newer release version string and refreshes so
// the popover shows an "Update available" link.
func (m *Manager) SetUpdateAvailable(version string) {
	m.SetUpdate(version, false)
}

// SetUpdate stores the newer release ("" for none) and whether it is
// downloaded and ready to install, and refreshes the popover.
func (m *Manager) SetUpdate(version string, ready bool) {
	m.mu.Lock()
	changed := m.update_version != version || m.update_ready != ready
	m.update_version = version
	m.update_ready = ready
	m.mu.Unlock()
	if changed {
		m.refresh()
	}
}

// SetUpdatedNotice shows a notice that the app was updated to version, in
// the popover and the tray menu, until the user clicks it; a click opens
// release_url. "" removes it.
func (m *Manager) SetUpdatedNotice(version, release_url string) {
	m.mu.Lock()
	changed := m.updated_to != version
	m.updated_to = version
	m.updated_url = release_url
	m.mu.Unlock()
	if changed {
		m.refresh()
	}
}

func (m *Manager) updated_version() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.updated_to
}

// updated_notice_clicked opens the release's page, hides the notice and
// hands the click on.
func (m *Manager) updated_notice_clicked() {
	m.mu.Lock()
	page := m.updated_url
	m.mu.Unlock()
	if page != "" {
		open_url(m.fyneApp, page)
	}
	m.SetUpdatedNotice("", "")
	if m.opts.OnUpdatedNotice != nil {
		m.opts.OnUpdatedNotice()
	}
}

// refresh rebuilds the icon, menu and popover. It is called from the engine,
// ticker and updater goroutines, and Fyne requires UI calls to be marshalled
// onto its main goroutine. fyne.Do is asynchronous, so this never blocks the
// caller (the engine may be waiting on the UI thread during a settings save).
func (m *Manager) refresh() {
	if m.deskApp == nil {
		return
	}
	fyne.Do(func() {
		m.rebuild()
		if m.pop_visible {
			m.pop.UpdateIfChanged()
		}
	})
}

// rebuild must run on the Fyne main goroutine. The native menu is the
// right-click fallback (Open, Settings, Pause, Quit); everything else lives
// in the popover.
func (m *Manager) rebuild() {
	m.mu.Lock()
	is_alerted := time.Since(m.last_alert_at) < alert_duration
	updated := m.updated_to
	m.mu.Unlock()
	is_paused := m.eng.Paused()

	m.set_icon(tray_icon(is_paused, is_alerted))

	// Rebuilding the native menu replaces every OS menu item, so it is only
	// done when an item that can change (Pause or Resume, the "Updated to"
	// notice) changes.
	if m.menu_built && m.menu_paused == is_paused && m.menu_updated == updated {
		return
	}
	m.menu_built = true
	m.menu_paused = is_paused
	m.menu_updated = updated
	var items []*fyne.MenuItem
	if updated != "" {
		items = append(items,
			fyne.NewMenuItem("Updated to "+updated+". See what's new", m.updated_notice_clicked),
			fyne.NewMenuItemSeparator())
	}
	items = append(items,
		fyne.NewMenuItem("Open", m.show_popover),
		fyne.NewMenuItem("Settings…", m.open_settings),
		m.pause_item(is_paused),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Quit", m.fyneApp.Quit),
	)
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
			m.eng.PauseUntil(until(m.eng.Now()))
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

func open_url(a fyne.App, raw string) {
	// Never hand an arbitrary scheme from a calendar feed to the OS.
	u, ok := openurl.Parse(raw)
	if !ok {
		return
	}
	go func() { _ = a.OpenURL(u) }()
}
