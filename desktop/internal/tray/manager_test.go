package tray

import (
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/placement"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// fake_desktop wraps the Fyne test app with the desktop tray API, recording
// the last menu and icon so the Manager's real code can be exercised.
type fake_desktop struct {
	fyne.App
	mu    sync.Mutex
	menu  *fyne.Menu
	menus int
	icon  fyne.Resource
	icons int
}

func (f *fake_desktop) SetSystemTrayMenu(m *fyne.Menu) {
	f.mu.Lock()
	f.menu = m
	f.menus++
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

func new_fake(t testing.TB) *fake_desktop {
	t.Helper()
	a := test.NewApp()
	a.Settings().SetTheme(theme.New())
	t.Cleanup(a.Quit)
	return &fake_desktop{App: a}
}

func idle_engine(t testing.TB) *engine.Engine {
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
	if m.popover_options().UpdateReady() {
		t.Error("an available update is not ready yet")
	}
	m.SetUpdate("v1.2.3", true)
	if !m.popover_options().UpdateReady() {
		t.Error("ready flag not shared with the popover")
	}
	m.SetUpdate("v1.2.3", true) // unchanged: no refresh needed
	updates := 0
	m.opts.OnUpdate = func() { updates++ }
	m.popover_options().OnUpdate()
	if updates != 1 {
		t.Error("OnUpdate should be forwarded to the app")
	}

	bare := New(new_fake(t), idle_engine(t), Options{})
	bare.popover_options().OnMute(0, true) // nil callback
	bare.open_settings()
	if bare.calendars() != nil {
		t.Error("no calendars func means no calendars")
	}
}

func TestManager_PopoverGrowsAgainstItsAnchor(t *testing.T) {
	f := new_fake(t)
	m := New(f, idle_engine(t), Options{})
	// The test driver's windows have no native handle, so stand in for the
	// window system and record where the popover is placed.
	anchor := &placement.Anchor{Pointer: placement.Point{X: 1800, Y: 1060}}
	placed := 0
	var replaced []placement.Anchor
	m.near_pointer = func(fyne.Window) *placement.Anchor { placed++; return anchor }
	m.at_anchor = func(_ fyne.Window, a placement.Anchor) { replaced = append(replaced, a) }

	// Before the first show there is no anchor to come back to.
	m.fit_popover()
	if m.pop_anchor != nil || placed != 0 || len(replaced) != 0 {
		t.Fatalf("before the first show: anchor %v, placed %d times, replaced %v", m.pop_anchor, placed, replaced)
	}

	m.show_popover()
	if placed != 1 || m.pop_anchor != anchor {
		t.Fatalf("show: placed %d times, anchor %v", placed, m.pop_anchor)
	}

	// Pausing adds the banner and the duration chips, so the popover grows.
	before := m.pop_win.Canvas().Size().Height
	m.eng.PauseUntil(time.Now().Add(time.Hour))
	m.pop.Update()
	if h := m.pop_win.Canvas().Size().Height; h <= before {
		t.Errorf("height = %v, want more than %v", h, before)
	}
	if len(replaced) != 1 || replaced[0] != *anchor {
		t.Errorf("after growing: placed at %v, want the anchor %v", replaced, *anchor)
	}
	if placed != 1 {
		t.Errorf("placed %d times; a height change must not capture a new anchor", placed)
	}

	// Resuming removes them again: back to the same anchor, still one capture.
	m.show_popover() // already open: no new anchor either
	m.eng.Resume()
	m.pop.Update()
	if h := m.pop_win.Canvas().Size().Height; h != before {
		t.Errorf("height = %v, want %v back", h, before)
	}
	if placed != 1 || len(replaced) != 2 || replaced[1] != *anchor {
		t.Errorf("after shrinking: placed %d times, placed at %v", placed, replaced)
	}

	// Once hidden, a height change only resizes.
	m.hide_popover()
	if m.pop_anchor != nil {
		t.Errorf("anchor %v kept after hiding", m.pop_anchor)
	}
	m.eng.PauseUntil(time.Now().Add(time.Hour))
	m.pop.Update()
	if len(replaced) != 2 || placed != 1 {
		t.Errorf("after hiding: placed %d times, replaced %v", placed, replaced)
	}

	// Reopening anchors afresh, at wherever the pointer is by then.
	m.show_popover()
	if placed != 2 || m.pop_anchor != anchor {
		t.Fatalf("reopen: placed %d times, anchor %v", placed, m.pop_anchor)
	}
	m.pop.Update()
	if len(replaced) != 3 || replaced[2] != *anchor {
		t.Errorf("after reopening: replaced %v", replaced)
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

// url_recorder is an app that records the links it is asked to open.
type url_recorder struct {
	fyne.App
	opened chan string
}

func (a *url_recorder) OpenURL(u *url.URL) error {
	a.opened <- u.String()
	return nil
}

// Only http(s) links from a feed reach the OS; others are dropped.
func TestOpenURL_RejectsOtherSchemes(t *testing.T) {
	a := &url_recorder{App: test.NewApp(), opened: make(chan string, 4)}
	defer a.Quit()
	open_url(a, "file:///etc/passwd")
	open_url(a, "://bad")
	open_url(a, "javascript:alert(1)")
	open_url(a, "https://example.com")
	select {
	case got := <-a.opened:
		if got != "https://example.com" {
			t.Errorf("opened %q, want only https://example.com", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the https link was not opened")
	}
	select {
	case got := <-a.opened:
		t.Errorf("also opened %q", got)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestManager_MenuRebuiltOnlyWhenPauseChanges(t *testing.T) {
	f := new_fake(t)
	m := New(f, idle_engine(t), Options{})
	built := f.menus
	m.rebuild()
	m.rebuild()
	if f.menus != built {
		t.Errorf("menu rebuilt %d times with nothing changed", f.menus-built)
	}
	m.eng.PauseUntil(time.Now().Add(time.Hour))
	m.rebuild()
	if f.menus != built+1 || !strings.Contains(strings.Join(f.labels(), "|"), "Resume alerts") {
		t.Errorf("pausing should rebuild the menu once, got %d and %v", f.menus-built, f.labels())
	}
}

// After an update the app announces the new version in the menu and the
// popover until the user clicks the notice, which opens the release page.
func TestManager_UpdatedNotice(t *testing.T) {
	f := new_fake(t)
	clicks := 0
	m := New(f, idle_engine(t), Options{OnUpdatedNotice: func() { clicks++ }})
	if m.popover_options().UpdatedVersion() != "" {
		t.Fatal("no notice before one is set")
	}
	built := f.menus
	m.SetUpdatedNotice("v1.2.0", "https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/tag/v1.2.0")
	if f.menus != built+1 {
		t.Errorf("the menu should be rebuilt once for the notice, got %d", f.menus-built)
	}
	if got := strings.Join(f.labels(), "|"); got != "Updated to v1.2.0. See what's new||Open|Settings…|Pause alerts||Quit" {
		t.Errorf("menu = %q", got)
	}
	if m.popover_options().UpdatedVersion() != "v1.2.0" {
		t.Error("the popover should show the notice")
	}
	m.SetUpdatedNotice("v1.2.0", "https://example.com") // unchanged version: no rebuild
	if f.menus != built+1 {
		t.Error("an unchanged notice should not rebuild the menu")
	}

	f.item("Updated to").Action()
	if clicks != 1 {
		t.Errorf("clicks = %d, want 1", clicks)
	}
	if m.updated_version() != "" {
		t.Error("a click should remove the notice")
	}
	if got := strings.Join(f.labels(), "|"); got != "Open|Settings…|Pause alerts||Quit" {
		t.Errorf("menu after click = %q", got)
	}

	// From the popover: the popover hides, and a notice with no page and
	// no callback is just removed.
	bare := New(new_fake(t), idle_engine(t), Options{})
	bare.SetUpdatedNotice("v1.3.0", "")
	bare.show_popover()
	bare.popover_options().OnUpdatedNotice()
	if bare.pop_visible || bare.updated_version() != "" {
		t.Error("clicking the popover notice should hide the popover and the notice")
	}
}

// Opening the popover while the Settings window has focus makes Settings
// lose focus before the popover gains it. That loss must not close the
// popover; a loss after the popover took focus must.
func TestManager_PopoverSurvivesFocusHandOff(t *testing.T) {
	f := new_fake(t)
	m := New(f, idle_engine(t), Options{})

	m.show_popover()
	m.on_exited_foreground() // Settings loses focus to the opening popover
	if !m.pop_visible {
		t.Fatal("the hand-off from another app window closed the popover")
	}
	m.on_entered_foreground() // the popover gains focus
	if m.pop_awaiting_focus {
		t.Error("gaining focus should end the wait for it")
	}
	m.on_exited_foreground() // a click elsewhere
	if m.pop_visible {
		t.Fatal("losing focus after taking it should close the popover")
	}
	if m.pop_hid_at.IsZero() {
		t.Error("a focus-loss hide should arm the reopen guard")
	}
	m.on_entered_foreground() // hidden: no-op
	m.on_exited_foreground()  // hidden: no-op
}

// A window manager that never gives the popover focus must not leave it
// open for good: past the grace period a focus loss closes it.
func TestManager_PopoverFocusGraceExpires(t *testing.T) {
	f := new_fake(t)
	m := New(f, idle_engine(t), Options{})

	m.show_popover()
	m.pop_shown_at = time.Now().Add(-2 * focus_grace)
	m.on_exited_foreground()
	if m.pop_visible {
		t.Error("a focus loss after the grace period should close the popover")
	}
}
