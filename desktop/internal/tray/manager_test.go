package tray

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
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

// engine_with_meetings runs an engine against a feed until it has fetched.
func engine_with_meetings(t *testing.T, ics string) *engine.Engine {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics))
	}))
	t.Cleanup(srv.Close)
	state, err := calendar.LoadState(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := engine.New(config.Settings{
		CheckIntervalSeconds: 60,
		Calendars:            []config.CalendarConfig{{URL: srv.URL, ReminderMinutes: []int{5}}},
	}, state, nil, "")
	e.Start()
	deadline := time.Now().Add(3 * time.Second)
	for len(e.UpcomingMeetings()) == 0 {
		if time.Now().After(deadline) {
			e.Stop()
			t.Fatal("engine never fetched")
		}
		time.Sleep(10 * time.Millisecond)
	}
	e.Stop()
	return e
}

func vevent(uid, summary, extra string, start time.Time) string {
	const f = "20060102T150405Z"
	return "BEGIN:VEVENT\r\nUID:" + uid + "\r\nSUMMARY:" + summary + "\r\n" + extra +
		"DTSTART:" + start.UTC().Format(f) + "\r\nDTEND:" + start.Add(30*time.Minute).UTC().Format(f) + "\r\nEND:VEVENT\r\n"
}

func TestManager_WithoutDesktopIsNoOp(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	m := New(a, idle_engine(t), func() {})
	m.Update()
	m.StartPeriodicUpdate()
	m.SetAlerted()
	m.SetUpdateAvailable("v9")
	if m.IsPaused() {
		t.Error("fresh engine should not be paused")
	}
}

func TestManager_InitialMenu(t *testing.T) {
	f := new_fake(t)
	opened := false
	New(f, idle_engine(t), func() { opened = true })

	got := strings.Join(f.labels(), "|")
	for _, want := range []string{"No upcoming meetings", "Status: idle", "Settings…", "Pause alerts", "Quit"} {
		if !strings.Contains(got, want) {
			t.Errorf("menu %q is missing %q", got, want)
		}
	}
	f.item("Settings").Action()
	if !opened {
		t.Error("Settings item should call on_settings")
	}
}

func TestManager_PauseAndResume(t *testing.T) {
	f := new_fake(t)
	eng := idle_engine(t)
	m := New(f, eng, func() {})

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
		if f.item("Status: alerts paused") == nil {
			t.Errorf("status line should say paused, got %v", f.labels())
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
	m := New(f, eng, func() {})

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

func TestManager_UpdateAvailable(t *testing.T) {
	f := new_fake(t)
	m := New(f, idle_engine(t), func() {})
	m.SetUpdateAvailable("v1.2.3")
	m.rebuild()
	item := f.item("Update available: v1.2.3")
	if item == nil {
		t.Fatalf("menu = %v", f.labels())
	}
	item.Action()
}

func TestManager_MeetingItems(t *testing.T) {
	now := time.Now()
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		vevent("a", "Standup", "LOCATION:https://meet.google.com/abc-defg-hij\r\n", now.Add(20*time.Minute)) +
		vevent("b", "Overlap", "", now.Add(30*time.Minute)) +
		vevent("c", "Later", "", now.Add(3*time.Hour)) +
		"END:VCALENDAR\r\n"
	eng := engine_with_meetings(t, ics)
	f := new_fake(t)
	m := New(f, eng, func() {})
	m.rebuild()

	header := f.item("Next: Standup")
	if header == nil || !header.Disabled {
		t.Fatalf("header missing or enabled: %v", f.labels())
	}
	standup := f.item("[!] in ")
	if standup == nil {
		t.Fatalf("overlapping meeting should be flagged: %v", f.labels())
	}
	if standup.Action == nil {
		t.Error("a meeting with a join link should open it when clicked")
	} else {
		standup.Action()
	}
	children := standup.ChildMenu.Items
	if children[0].Label != "Open meeting" {
		t.Errorf("first child = %q", children[0].Label)
	}
	found_partner := false
	for _, c := range children {
		if c.Label == "Overlaps Overlap" && c.Disabled {
			found_partner = true
		}
	}
	if !found_partner {
		t.Error("an overlapping meeting names the meeting it clashes with")
	}
	children[0].Action()
	for _, c := range children {
		if strings.HasPrefix(c.Label, "Remind me in") {
			c.Action()
		}
	}

	later := f.item(now.Add(3 * time.Hour).Format("3:04 PM"))
	if later == nil || later.Action != nil {
		t.Errorf("meeting without a link should have no click action: %v", f.labels())
	}
}

func TestManager_LimitsToFiveMeetings(t *testing.T) {
	now := time.Now()
	var events string
	for i := 0; i < 7; i++ {
		events += vevent(string(rune('a'+i)), "M", "", now.Add(time.Duration(i+1)*time.Hour))
	}
	eng := engine_with_meetings(t, "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n"+events+"END:VCALENDAR\r\n")
	f := new_fake(t)
	New(f, eng, func() {})
	count := 0
	for _, l := range f.labels() {
		if strings.HasSuffix(l, "— M") {
			count++
		}
	}
	if count != 5 {
		t.Errorf("menu lists %d meetings, want 5", count)
	}
}

func TestManager_StatusShowsFetchError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	state, _ := calendar.LoadState(t.TempDir())
	eng := engine.New(config.Settings{CheckIntervalSeconds: 60, Calendars: []config.CalendarConfig{{URL: srv.URL, Name: "Work"}}}, state, nil, "")
	eng.Start()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if st, _ := eng.Status(); st == engine.StatusFetchFail {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("fetch never failed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	eng.Stop()

	f := new_fake(t)
	New(f, eng, func() {})
	if f.item("Status: fetch failed (Work") == nil {
		t.Errorf("status should carry the error, got %v", f.labels())
	}
}

func TestOpenURL_RejectsOtherSchemes(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	open_url(a, "file:///etc/passwd")
	open_url(a, "://bad")
	open_url(a, "https://example.com")
}
