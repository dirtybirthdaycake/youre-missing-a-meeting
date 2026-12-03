package tray

import (
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// fake_desktop wraps the Fyne test app with the desktop tray API, recording
// the last menu and icon so the Manager's real code can be exercised.
type fake_desktop struct {
	fyne.App
	mu    sync.Mutex
	menu  *fyne.Menu
	icon  fyne.Resource
	icons int
}

func (f *fake_desktop) SetSystemTrayMenu(m *fyne.Menu) {
	f.mu.Lock()
	f.menu = m
	f.mu.Unlock()
}

func (f *fake_desktop) SetSystemTrayIcon(r fyne.Resource) {
	f.mu.Lock()
	f.icon = r
	f.icons++
	f.mu.Unlock()
}

func (f *fake_desktop) SetSystemTrayWindow(fyne.Window) {}

func (f *fake_desktop) labels() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, it := range f.menu.Items {
		out = append(out, it.Label)
	}
	return out
}

func (f *fake_desktop) item(prefix string) *fyne.MenuItem {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, it := range f.menu.Items {
		if strings.HasPrefix(it.Label, prefix) {
			return it
		}
	}
	return nil
}

func new_fake(t *testing.T) *fake_desktop {
	t.Helper()
	a := test.NewApp()
	a.Settings().SetTheme(theme.New())
	t.Cleanup(a.Quit)
	return &fake_desktop{App: a}
}

func idle_engine(t *testing.T) *engine.Engine {
	t.Helper()
	state, err := calendar.LoadState(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return engine.New(config.Settings{CheckIntervalSeconds: 60}, state, nil, "")
}

func TestManager_WithoutDesktopIsNoOp(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	m := New(a, idle_engine(t), Options{})
	m.Update()
	m.StartPeriodicUpdate()
	m.SetAlerted()
	m.SetUpdateAvailable("v9")
	if m.IsPaused() {
		t.Error("fresh engine should not be paused")
	}
	if m.pop != nil {
		t.Error("no popover without a tray")
	}
}

func TestManager_ReducedMenu(t *testing.T) {
	f := new_fake(t)
	opened := false
	New(f, idle_engine(t), Options{OnSettings: func() { opened = true }})

	got := strings.Join(f.labels(), "|")
	if got != "Open|Settings…|Pause alerts||Quit" {
		t.Errorf("menu = %q", got)
	}
	f.item("Settings").Action()
	if !opened {
		t.Error("Settings item should call OnSettings")
	}
}

func TestManager_OpenShowsAndHidesPopover(t *testing.T) {
	f := new_fake(t)
	m := New(f, idle_engine(t), Options{})
	f.item("Open").Action()
	if !m.pop_visible || !m.pop_win.Content().Visible() {
		t.Fatal("Open should show the popover")
	}
	f.item("Open").Action() // already open: no-op
	m.toggle_popover()
	if m.pop_visible {
		t.Error("a second tray click hides the popover")
	}
	// A click arriving right after a focus-loss hide must not reopen it.
	m.pop_hid_at = time.Now()
	m.toggle_popover()
	if m.pop_visible {
		t.Error("reopen guard ignored")
	}
	m.pop_hid_at = time.Time{}
	m.toggle_popover()
	if !m.pop_visible {
		t.Error("tray click should reopen after the guard")
	}
	m.pop_win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if m.pop_visible {
		t.Error("Esc hides the popover")
	}
	m.hide_popover() // already hidden: no-op
}

func TestManager_PopoverCallbacks(t *testing.T) {
	f := new_fake(t)
	settings := 0
	var mutes []int
	cals := []config.CalendarConfig{{URL: "http://a", Name: "Work"}}
	m := New(f, idle_engine(t), Options{
		OnSettings: func() { settings++ },
		Calendars:  func() []config.CalendarConfig { return cals },
		OnMute:     func(i int, muted bool) { mutes = append(mutes, i) },
	})
	m.show_popover()
	m.popover_options().OnSettings()
	if settings != 1 || m.pop_visible {
		t.Error("settings from the popover hides it and opens settings")
	}
	m.popover_options().OnMute(0, true)
	if len(mutes) != 1 {
		t.Error("mute is forwarded")
	}
	m.show_popover()
	m.popover_options().OnOpenURL("https://example.com")
	if m.pop_visible {
		t.Error("joining hides the popover")
	}
	m.SetUpdateAvailable("v1.2.3")
	if m.popover_options().UpdateVersion() != "v1.2.3" {
		t.Error("update version not shared with the popover")
	}
	m.popover_options().OnUpdate()

	bare := New(new_fake(t), idle_engine(t), Options{})
	bare.popover_options().OnMute(0, true) // nil callback
	bare.open_settings()
	if bare.calendars() != nil {
		t.Error("no calendars func means no calendars")
	}
}

func TestManager_PauseAndResume(t *testing.T) {
	f := new_fake(t)
	eng := idle_engine(t)
	m := New(f, eng, Options{})

	pause := f.item("Pause alerts")
	if pause == nil || pause.ChildMenu == nil || len(pause.ChildMenu.Items) != 4 {
		t.Fatalf("pause submenu = %+v", pause)
	}
	for _, child := range pause.ChildMenu.Items {
		child.Action()
		if !m.IsPaused() {
			t.Errorf("%q did not pause", child.Label)
		}
		m.rebuild()
		resume := f.item("Resume alerts")
		if resume == nil {
			t.Fatalf("after %q the menu should offer Resume, got %v", child.Label, f.labels())
		}
		resume.Action()
		m.rebuild()
		if m.IsPaused() {
			t.Error("Resume did not resume")
		}
	}
}

func TestManager_IconFollowsState(t *testing.T) {
	f := new_fake(t)
	eng := idle_engine(t)
	m := New(f, eng, Options{})

	m.SetAlerted()
	m.rebuild()
	if m.icon_shown != icon_alerted {
		t.Errorf("icon = %v, want alerted", m.icon_shown)
	}
	eng.SetPaused(true)
	m.rebuild()
	if m.icon_shown != icon_paused {
		t.Errorf("icon = %v, want paused", m.icon_shown)
	}
	eng.SetPaused(false)
	m.last_alert_at = time.Time{}
	m.rebuild()
	if m.icon_shown != icon_normal {
		t.Errorf("icon = %v, want normal", m.icon_shown)
	}
	before := f.icons
	m.rebuild()
	if f.icons != before {
		t.Error("an unchanged state must not reset the icon")
	}
}

func TestOpenURL_RejectsOtherSchemes(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	open_url(a, "file:///etc/passwd")
	open_url(a, "://bad")
	open_url(a, "https://example.com")
}
