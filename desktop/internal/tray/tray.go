package tray

import (
	"net/url"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/systray"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/assets"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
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

const releases_url = "https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/latest"

// Manager owns the system-tray icon, its right-click menu and the popover
// that opens on left-click (design language section 7).
// On non-desktop platforms (or when the driver does not support trays)
// all methods become no-ops so the app can still run.
type Manager struct {
	fyneApp        fyne.App
	deskApp        desktop.App // nil when tray is unavailable
	eng            *engine.Engine
	on_settings    func()
	calendars      func() []config.CalendarConfig
	mu             sync.Mutex
	last_alert_at  time.Time
	icon_alerted   bool   // which icon the tray currently shows
	update_version string // non-empty when a newer release is available

	// Popover state; touched only on the Fyne goroutine.
	pop         *popover.Popover
	pop_win     fyne.Window
	pop_visible bool
	pop_hid_at  time.Time
	pop_stop    chan struct{}
}

// New creates a Manager, sets the tray icon and builds the menu and popover.
// calendars returns the current calendar list (names and feed URLs).
func New(a fyne.App, eng *engine.Engine, on_settings func(), calendars func() []config.CalendarConfig) *Manager {
	m := &Manager{
		fyneApp:     a,
		eng:         eng,
		on_settings: on_settings,
		calendars:   calendars,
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
		m.setup_popover()
	}
	return m
}

func (m *Manager) setup_popover() {
	drv, ok := m.fyneApp.Driver().(desktop.Driver)
	if !ok {
		return
	}
	m.pop = popover.New(popover.Options{
		Source:    m.eng,
		Calendars: m.calendars,
		OnSettings: func() {
			m.hide_popover()
			m.on_settings()
		},
		OnOpenURL: func(u string) {
			open_url(m.fyneApp, u)
			m.hide_popover()
		},
		UpdateVersion: func() string {
			m.mu.Lock()
			defer m.mu.Unlock()
			return m.update_version
		},
		OnUpdate: func() { open_url(m.fyneApp, releases_url) },
		Prefs:    m.fyneApp.Preferences(),
		OnLayout: m.fit_popover,
	})

	win := drv.CreateSplashWindow()
	win.SetTitle("You're Missing a Meeting")
	win.SetPadded(false)
	win.SetContent(container.NewVScroll(m.pop.Content()))
	win.Canvas().SetOnTypedKey(func(k *fyne.KeyEvent) {
		if k.Name == fyne.KeyEscape {
			m.hide_popover()
		}
	})
	m.pop_win = win
	m.fit_popover()

	// SetSystemTrayWindow starts the tray's click handling and makes closing
	// the window hide it. The tap handler is then replaced so the popover is
	// positioned before it shows and stays out of the way afterwards.
	m.deskApp.SetSystemTrayWindow(win)
	systray.SetOnTapped(func() { fyne.Do(m.toggle_popover) })

	m.fyneApp.Lifecycle().SetOnExitedForeground(func() {
		if m.pop_visible {
			m.hide_popover()
			m.pop_hid_at = time.Now()
		}
	})
}

func (m *Manager) fit_popover() {
	if m.pop_win == nil {
		return
	}
	m.pop_win.Resize(fyne.NewSize(popover.Width, m.pop.Height()))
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
	if m.pop_win == nil {
		return
	}
	m.pop.Update()
	m.fit_popover()
	m.pop_win.Show()
	placement.NearPointer(m.pop_win)
	m.pop_win.RequestFocus()
	m.pop_visible = true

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
	if m.pop_stop != nil {
		close(m.pop_stop)
		m.pop_stop = nil
	}
	m.pop_win.Hide()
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
	m.mu.Lock()
	m.update_version = version
	m.mu.Unlock()
	m.refresh()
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
			m.pop.Update()
		}
	})
}

// rebuild must run on the Fyne main goroutine. The menu is the right-click
// fallback; everything else lives in the popover.
func (m *Manager) rebuild() {
	m.mu.Lock()
	is_alerted := time.Since(m.last_alert_at) < alert_duration
	m.mu.Unlock()

	if is_alerted != m.icon_alerted {
		m.icon_alerted = is_alerted
		if is_alerted {
			m.deskApp.SetSystemTrayIcon(assets.IconAlerted())
		} else {
			m.deskApp.SetSystemTrayIcon(assets.IconNormal())
		}
	}

	pause_label := "Pause alerts"
	if m.eng.Paused() {
		pause_label = "Resume alerts"
	}
	items := []*fyne.MenuItem{
		fyne.NewMenuItem("Open", func() {
			if !m.pop_visible {
				m.show_popover()
			}
		}),
		fyne.NewMenuItem("Settings…", m.on_settings),
		fyne.NewMenuItem(pause_label, func() {
			m.eng.SetPaused(!m.eng.Paused())
			m.refresh()
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Quit", m.fyneApp.Quit),
	}
	m.deskApp.SetSystemTrayMenu(fyne.NewMenu("", items...))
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
