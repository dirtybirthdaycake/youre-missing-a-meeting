package settings

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// sync_seams runs the window's background work inline for one test, and
// returns the scheduled undo expiries so a test can fire them.
func sync_seams(t testing.TB) *[]func() {
	t.Helper()
	old_async, old_ui, old_after := run_async, run_on_ui, after
	var timers []func()
	run_async = func(f func()) { f() }
	run_on_ui = func(f func()) { f() }
	after = func(_ time.Duration, f func()) { timers = append(timers, f) }
	t.Cleanup(func() { run_async, run_on_ui, after = old_async, old_ui, old_after })
	return &timers
}

// shown builds the named pane in the state's window and returns its root.
func shown(t testing.TB, s *state, pane string) fyne.CanvasObject {
	t.Helper()
	s.win.SetContent(s.pane_host)
	s.win.Resize(fyne.NewSize(window_width, 2000))
	s.pane = pane
	s.rebuild_pane()
	return s.pane_host
}

func all_objects(root fyne.CanvasObject) []fyne.CanvasObject {
	var out []fyne.CanvasObject
	var walk func(o fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		out = append(out, o)
		switch v := o.(type) {
		case *fyne.Container:
			for _, c := range v.Objects {
				walk(c)
			}
		case fyne.Widget:
			for _, c := range test.WidgetRenderer(v).Objects() {
				walk(c)
			}
		}
	}
	walk(root)
	return out
}

// visible_objects is all_objects without hidden branches.
func visible_objects(root fyne.CanvasObject) []fyne.CanvasObject {
	var out []fyne.CanvasObject
	var walk func(o fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		if !o.Visible() {
			return
		}
		out = append(out, o)
		switch v := o.(type) {
		case *fyne.Container:
			for _, c := range v.Objects {
				walk(c)
			}
		case fyne.Widget:
			for _, c := range test.WidgetRenderer(v).Objects() {
				walk(c)
			}
		}
	}
	walk(root)
	return out
}

func of_type[T any](root fyne.CanvasObject) []T {
	var out []T
	for _, o := range all_objects(root) {
		if v, ok := o.(T); ok {
			out = append(out, v)
		}
	}
	return out
}

func button(root fyne.CanvasObject, label string) *w.Button {
	for _, b := range of_type[*w.Button](root) {
		if b.Label == label {
			return b
		}
	}
	return nil
}

func chip(root fyne.CanvasObject, label string) *w.Chip {
	for _, o := range visible_objects(root) {
		if c, ok := o.(*w.Chip); ok && c.Label == label {
			return c
		}
	}
	return nil
}

// switch_after returns the switch in the row whose label is text.
func switch_after(root fyne.CanvasObject, text string) *w.Switch {
	found := false
	for _, o := range visible_objects(root) {
		if txt, ok := o.(*w.Text); ok && txt.Text == text {
			found = true
		}
		if sw, ok := o.(*w.Switch); ok && found {
			return sw
		}
	}
	return nil
}

func entry_with(root fyne.CanvasObject, text string) *widget.Entry {
	for _, e := range of_type[*widget.Entry](root) {
		if e.Text == text {
			return e
		}
	}
	return nil
}

func entry_placeholder(root fyne.CanvasObject, ph string) *widget.Entry {
	for _, e := range of_type[*widget.Entry](root) {
		if e.PlaceHolder == ph {
			return e
		}
	}
	return nil
}

func texts(root fyne.CanvasObject) string {
	var b strings.Builder
	for _, txt := range of_type[*w.Text](root) {
		b.WriteString(txt.Text + "|")
	}
	return b.String()
}

func open_calendar(t *testing.T, s *state, i int) fyne.CanvasObject {
	t.Helper()
	s.open_cals[i] = true
	return shown(t, s, pane_calendars)
}

func TestCalendarEditor_EditsFields(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	root := open_calendar(t, s, 0)

	entry_with(root, "https://a.example.com/a.ics").SetText("ftp://nope")
	if !strings.Contains(texts(root), "Use an https:// or webcal:// link.|") {
		t.Error("a bad URL shows an inline error")
	}
	entry_with(root, "ftp://nope").SetText("https://new.example.com/feed/cal.ics")
	if s.cfg.Calendars[0].URL != "https://new.example.com/feed/cal.ics" {
		t.Error("URL not saved to state")
	}
	entry_with(root, "Work").SetText("Office")
	if !strings.Contains(texts(root), "Office|") || !strings.Contains(texts(root), "new.example.com/…/cal.ics · 5 min|") {
		t.Errorf("row header not refreshed: %s", texts(root))
	}

	switch_after(root, "Skip meetings marked Free").Tapped(nil)
	switch_after(root, "Skip all-day events").Tapped(nil)
	switch_after(root, "Remind me about invitations I haven't accepted").Tapped(nil)
	switch_after(root, change_alerts_label).Tapped(nil)
	c := s.cfg.Calendars[0]
	if !c.SkipFree || !c.SkipAllDay || !c.OnlyAccepted || !c.NoChangeAlerts {
		t.Errorf("switches not applied: %+v", c)
	}

	entry_placeholder(root, "Bearer token").SetText(" tok ")
	entry_placeholder(root, "Username").SetText(" me ")
	entry_placeholder(root, "Password").SetText("pw")
	c = s.cfg.Calendars[0]
	if c.BearerToken != "tok" || c.Username != "me" || c.Password != "pw" {
		t.Errorf("sign-in not applied: %+v", c)
	}
	if !s.saver.pending {
		t.Error("edits mark the settings for saving")
	}
}

func TestCalendarEditor_ReminderChips(t *testing.T) {
	sync_seams(t)
	cfg := sample_settings()
	cfg.Calendars[0].ReminderMinutes = []int{5, 45}
	s := new_test_state(t, cfg, func(config.Settings) error { return nil })
	root := open_calendar(t, s, 0)

	if chip(root, "45m") == nil {
		t.Fatal("a custom reminder shows as a chip")
	}
	chip(root, "15m").Tapped(nil)
	if got := s.cfg.Calendars[0].ReminderMinutes; len(got) != 3 || got[0] != 45 || got[1] != 15 {
		t.Errorf("after adding 15: %v", got)
	}
	chip(root, "45m").Tapped(nil)
	chip(root, "15m").Tapped(nil)
	last := chip(root, "5m")
	last.Tapped(nil)
	if got := s.cfg.Calendars[0].ReminderMinutes; len(got) != 1 || got[0] != 5 || !last.Selected {
		t.Errorf("the last reminder cannot be turned off: %v", got)
	}

	add := entry_placeholder(root, "+ min")
	add.SetText("20")
	add.OnSubmitted("20")
	if got := s.cfg.Calendars[0].ReminderMinutes; len(got) != 2 || got[0] != 20 {
		t.Errorf("after typing 20: %v", got)
	}
	root = shown(t, s, pane_calendars)
	add = entry_placeholder(root, "+ min")
	add.SetText("20")
	add.OnSubmitted("20") // already there: no duplicate
	if got := s.cfg.Calendars[0].ReminderMinutes; len(got) != 2 {
		t.Errorf("duplicate added: %v", got)
	}
	// A week ahead is allowed in the settings file, so the pane takes it too.
	root = shown(t, s, pane_calendars)
	add = entry_placeholder(root, "+ min")
	add.SetText("10080")
	add.OnSubmitted("10080")
	if got := s.cfg.Calendars[0].ReminderMinutes; len(got) != 3 || got[0] != 10080 {
		t.Errorf("after typing 10080: %v", got)
	}
}

func TestCalendarEditor_FreeBusy(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	root := open_calendar(t, s, 0)

	if !chip(root, "Detect").Selected {
		t.Error("auto is the default")
	}
	away := switch_after(root, "Remind for out-of-office blocks")
	away.Tapped(nil)
	switch_after(root, "Only the first of back-to-back blocks").Tapped(nil)
	if !s.cfg.Calendars[0].IncludeAway || !s.cfg.Calendars[0].FirstOfBackToBack {
		t.Error("free/busy options not applied")
	}
	chip(root, "Never").Tapped(nil)
	if s.cfg.Calendars[0].FreeBusy != config.FreeBusyOff || switch_after(root, "Remind for out-of-office blocks") != nil || away == nil {
		t.Error("Never hides the free/busy options")
	}
	chip(root, "Always").Tapped(nil)
	if s.cfg.Calendars[0].FreeBusy != config.FreeBusyOn || !chip(root, "Always").Selected || chip(root, "Never").Selected {
		t.Error("Always selects only itself")
	}
	if free_busy_or_auto("bogus") != config.FreeBusyAuto {
		t.Error("unknown modes read as auto")
	}
	s.cfg.Calendars[1].FreeBusy = config.FreeBusyOff
	s.open_cals[0] = false
	root = open_calendar(t, s, 1)
	if !chip(root, "Never").Selected {
		t.Error("a saved mode is shown")
	}
}

func TestCalendarEditor_TestFeed(t *testing.T) {
	sync_seams(t)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			rw.WriteHeader(http.StatusForbidden)
			return
		}
		start := time.Now().Add(30 * time.Minute).UTC().Format("20060102T150405Z")
		_, _ = rw.Write([]byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:a\r\nSUMMARY:x\r\nDTSTART:" + start + "\r\nDTEND:" + start + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"))
	}))
	defer srv.Close()

	cfg := sample_settings()
	cfg.Calendars[0].URL = srv.URL
	s := new_test_state(t, cfg, func(config.Settings) error { return nil })
	root := open_calendar(t, s, 0)
	button(root, "Test feed").Tapped(nil)
	if got := texts(root); !strings.Contains(got, "Couldn't read the feed:") {
		t.Errorf("a refused feed reports the error: %s", got)
	}
	entry_placeholder(root, "Bearer token").SetText("tok")
	button(root, "Test feed").Tapped(nil)
	if got := texts(root); !strings.Contains(got, "OK · 1 events, next in 30 min|") && !strings.Contains(got, "OK · 1 events, next in 31 min|") {
		t.Errorf("a working feed reports OK: %s", got)
	}
}

func TestTestResult_NextLaterAndNone(t *testing.T) {
	now := time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)
	later := calendar.Meeting{Start: now.Add(26 * time.Hour)}
	past := calendar.Meeting{Start: now.Add(-time.Hour)}
	msg, token := test_result([]calendar.Meeting{past, later}, nil, now)
	if msg != "OK · 2 events, next Wed 11:00 AM" || token != theme.ColorOk {
		t.Errorf("got %q", msg)
	}
	use_24h(t)
	if msg, _ = test_result([]calendar.Meeting{past, later}, nil, now); msg != "OK · 2 events, next Wed 11:00" {
		t.Errorf("24-hour: %q", msg)
	}
	msg, _ = test_result([]calendar.Meeting{past}, nil, now)
	if msg != "OK · 1 events" {
		t.Errorf("got %q", msg)
	}
	msg, token = test_result(nil, errors.New("boom"), now)
	if msg != "Couldn't read the feed: boom" || token != theme.ColorAlert {
		t.Errorf("got %q", msg)
	}
}

func TestCalendars_AddRemoveUndo(t *testing.T) {
	timers := sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	root := shown(t, s, pane_calendars)

	button(root, "+ Add").Tapped(nil)
	if len(s.cfg.Calendars) != 3 || !s.open_cals[2] {
		t.Fatal("Add appends an open calendar")
	}
	root = s.pane_host
	if !strings.Contains(texts(root), "New calendar|") || !strings.Contains(texts(root), "Paste a feed link to finish|") {
		t.Errorf("new calendar row: %s", texts(root))
	}
	if len(s.snapshot().Calendars) != 2 {
		t.Error("an unfinished calendar is not saved")
	}

	// Collapse and reopen a row by tapping its header.
	rows := of_type[*w.ExpandableRow](root)
	rows[0].SetOpen(true)
	rows[0].OnToggle(true)
	if !s.open_cals[0] {
		t.Error("row open state is remembered")
	}

	button(root, "Remove").Tapped(nil)
	root = s.pane_host
	if !strings.Contains(texts(root), "Removed Work|") {
		t.Fatalf("undo bar missing: %s", texts(root))
	}
	button(root, "Undo").Tapped(nil)
	if len(s.cfg.Calendars) != 3 || s.cfg.Calendars[0].Name != "Work" {
		t.Error("undo restores the calendar")
	}

	s.remove_calendar(2) // unnamed
	if s.undo.label != "calendar" {
		t.Errorf("unnamed label = %q", s.undo.label)
	}
	for _, f := range *timers {
		f()
	}
	if s.undo != nil {
		t.Error("the undo offer expires")
	}
	if strings.Contains(texts(s.pane_host), "Removed") {
		t.Error("the undo bar goes away when it expires")
	}
}

func TestCalendars_EmptyAndMutedAndTitles(t *testing.T) {
	sync_seams(t)
	cfg := sample_settings()
	cfg.Calendars = append(cfg.Calendars, config.CalendarConfig{URL: "https://c.example.com/", ReminderMinutes: []int{5}})
	s := new_test_state(t, cfg, func(config.Settings) error { return nil })
	s.extras.IsMuted = func(u string) bool { return u == "https://b.example.com/b.ics" }
	root := shown(t, s, pane_calendars)
	got := texts(root)
	if !strings.Contains(got, "Muted · b.example.com/…/b.ics|") {
		t.Errorf("muted subtitle: %s", got)
	}
	if !strings.Contains(got, "Calendar 3|") || !strings.Contains(got, "c.example.com · 5 min|") {
		t.Errorf("unnamed calendar title: %s", got)
	}

	empty := new_test_state(t, config.DefaultSettings(), func(config.Settings) error { return nil })
	root = shown(t, empty, pane_calendars)
	if button(root, "+ Add") == nil || len(of_type[*w.ExpandableRow](root)) != 0 {
		t.Error("empty state has only the Add button")
	}
}

func TestAlertsPane(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	root := shown(t, s, pane_alerts)

	before := s.cfg.DesktopNotifications
	switch_after(root, "Desktop notifications").Tapped(nil)
	if s.cfg.DesktopNotifications == before {
		t.Error("desktop switch")
	}
	switch_after(root, "Morning agenda").Tapped(nil)
	if !s.cfg.DailyAgendaEnabled {
		t.Error("agenda switch")
	}
	agenda := entry_placeholder(root, "08:00")
	agenda.SetText("25:99")
	if !strings.Contains(texts(root), "Use 24-hour time, like 08:00|") {
		t.Error("bad agenda time shows an error")
	}
	agenda.SetText("07:45")
	if s.cfg.DailyAgendaTime != "07:45" || strings.Contains(texts(root), "Use 24-hour") {
		t.Error("good agenda time clears the error")
	}

	late := entry_suffix(root, " min")
	late.SetText("-1")
	if !strings.Contains(texts(root), "Enter a number of minutes, 0 or more|") {
		t.Error("negative late window")
	}
	late.SetText("7 min")
	if s.cfg.LateWindowMinutes != 7 {
		t.Error("late window")
	}

	window := entry_with(root, "24 h")
	window.SetText("0")
	if !strings.Contains(texts(root), "Enter a number of hours, 1 or more|") {
		t.Error("zero change window")
	}
	window.SetText("48 h")
	if s.cfg.ChangeWindowHours != 48 || strings.Contains(texts(root), "Enter a number of hours") {
		t.Error("change window")
	}
	switch_after(root, "Renames and location changes").Tapped(nil)
	if !s.cfg.ChangeAlertDetails {
		t.Error("change details switch")
	}
	button(root, "Send a test notification").Tapped(nil)
}

func entry_suffix(root fyne.CanvasObject, suffix string) *widget.Entry {
	for _, e := range of_type[*widget.Entry](root) {
		if strings.HasSuffix(e.Text, suffix) {
			return e
		}
	}
	return nil
}

func TestGeneralPane(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	root := shown(t, s, pane_general)
	if strings.Contains(texts(root), "Version") {
		t.Errorf("version moved to About: %s", texts(root))
	}

	switch_after(root, "Start at login").Tapped(nil)
	if !s.cfg.StartAtLogin {
		t.Error("login switch")
	}
	switch_after(root, "Reopen if closed").Tapped(nil)
	if !s.cfg.ReopenIfClosed {
		t.Error("reopen switch")
	}

	tz := of_type[*widget.SelectEntry](root)[0]
	tz.SetText("Mars/Olympus")
	if !strings.Contains(texts(root), "Unknown time zone. Use a name like Europe/Berlin.|") {
		t.Error("bad zone")
	}
	tz.SetText("Europe/Berlin")
	if s.cfg.Timezone != "Europe/Berlin" {
		t.Error("zone not applied")
	}
	tz.SetText(system_zone_label)
	if s.cfg.Timezone != "" {
		t.Error("system zone maps to empty")
	}

	clock := of_type[*widget.Select](root)[0]
	if clock.Selected != "System default" {
		t.Errorf("time format starts at %q", clock.Selected)
	}
	clock.SetSelected("24-hour (15:04)")
	if s.cfg.TimeFormat != config.TimeFormat24h {
		t.Errorf("24-hour choice: %q", s.cfg.TimeFormat)
	}
	clock.SetSelected("12-hour (3:04 PM)")
	if s.cfg.TimeFormat != config.TimeFormat12h {
		t.Errorf("12-hour choice: %q", s.cfg.TimeFormat)
	}
	clock.SetSelected("System default")
	if s.cfg.TimeFormat != config.TimeFormatSystem {
		t.Errorf("system choice: %q", s.cfg.TimeFormat)
	}

	interval := entry_with(root, "60 s")
	interval.SetText("5")
	if !strings.Contains(texts(root), "Check at least every 10 seconds|") {
		t.Error("short interval")
	}
	interval.SetText("90 s")
	if s.cfg.CheckIntervalSeconds != 90 {
		t.Error("interval")
	}
	interval.SetText("")

	s.cfg.Timezone = "Asia/Tokyo"
	root = shown(t, s, pane_general)
	if of_type[*widget.SelectEntry](root)[0].Text != "Asia/Tokyo" {
		t.Error("saved zone shown")
	}
	for f, want := range map[config.TimeFormat]string{
		config.TimeFormat12h: "12-hour (3:04 PM)",
		config.TimeFormat24h: "24-hour (15:04)",
	} {
		s.cfg.TimeFormat = f
		if got := of_type[*widget.Select](shown(t, s, pane_general))[0].Selected; got != want {
			t.Errorf("saved %q shows %q", f, got)
		}
	}
	root = shown(t, s, pane_general)
	button(root, "Import").Tapped(nil)
	button(root, "Export").Tapped(nil)
}

func TestImportExport(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	shown(t, s, pane_general)
	var buf bytes.Buffer
	if err := s.export_to(&buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "https://a.example.com/a.ics") {
		t.Errorf("export: %s", buf.String())
	}
	s.cfg.Calendars = nil
	if err := s.import_from(&buf); err != nil {
		t.Fatal(err)
	}
	if len(s.cfg.Calendars) != 2 || !s.saver.pending {
		t.Error("import replaces the settings and saves")
	}
	if err := s.import_from(failing_reader{}); err == nil {
		t.Error("read errors are reported")
	}
	if err := s.import_from(strings.NewReader(strings.Repeat("#", max_import_size+1))); err == nil ||
		!strings.Contains(err.Error(), "too large") {
		t.Errorf("oversized file: %v", err)
	}
	if err := s.export_to(failing_writer{}); err == nil {
		t.Error("write errors are reported")
	}
}

func TestImport_WrongFileRefused(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	shown(t, s, pane_general)
	before := clone_settings(s.cfg)
	for _, body := range []string{
		"",
		"just some notes\nnothing to see here\n",
		"DATABASE_URL=postgres://x\nAPI_KEY=abc\n",
	} {
		err := s.import_from(strings.NewReader(body))
		if err == nil || !strings.Contains(err.Error(), "no settings for this app") {
			t.Errorf("%q: err = %v", body, err)
		}
	}
	if len(s.cfg.Calendars) != len(before.Calendars) || len(s.cfg.Webhooks) != len(before.Webhooks) {
		t.Errorf("a refused import changes nothing: %+v", s.cfg)
	}
	if s.saver.pending {
		t.Error("a refused import does not save")
	}
	if s.undo != nil {
		t.Error("a refused import offers no undo")
	}
}

func TestImport_Undo(t *testing.T) {
	timers := sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	shown(t, s, pane_general)
	before := clone_settings(s.cfg)
	body := "OUTLOOK_ALERTS_CALENDAR_URL=https://z.example.com/z.ics\nOUTLOOK_ALERTS_CALENDAR_NAME=Imported\n"
	if err := s.import_from(strings.NewReader(body)); err != nil {
		t.Fatal(err)
	}
	if len(s.cfg.Calendars) != 1 || s.cfg.Calendars[0].Name != "Imported" || !s.saver.pending {
		t.Fatalf("valid import applies and saves: %+v", s.cfg.Calendars)
	}
	root := shown(t, s, pane_general)
	if !strings.Contains(texts(root), "Imported settings") {
		t.Fatalf("undo bar missing on General: %s", texts(root))
	}
	button(root, "Undo").Tapped(nil)
	if len(s.cfg.Calendars) != len(before.Calendars) || s.cfg.Calendars[0].URL != before.Calendars[0].URL ||
		len(s.cfg.Webhooks) != len(before.Webhooks) {
		t.Errorf("undo restores the previous settings: %+v", s.cfg)
	}
	if s.undo != nil {
		t.Error("undo clears the offer")
	}
	if err := s.import_from(strings.NewReader(body)); err != nil {
		t.Fatal(err)
	}
	for _, fire := range *timers {
		fire()
	}
	if s.undo != nil {
		t.Error("the import undo offer expires")
	}
}

type failing_reader struct{}

func (failing_reader) Read([]byte) (int, error) { return 0, errors.New("disk gone") }

type failing_writer struct{}

func (failing_writer) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestWebhooksPane(t *testing.T) {
	timers := sync_seams(t)
	got_body := make(chan string, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		got_body <- r.URL.Path
		if r.URL.Path == "/fail" {
			rw.WriteHeader(http.StatusBadRequest) // not retried, so the test is quick
		}
	}))
	defer srv.Close()

	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	s.open_hooks[0] = true
	root := shown(t, s, pane_webhooks)
	if !strings.Contains(texts(root), "hooks.example.com/…/x · Home|") {
		t.Errorf("subtitle: %s", texts(root))
	}

	url := entry_with(root, "https://hooks.example.com/x")
	url.SetText("hooks")
	if !strings.Contains(texts(root), "Webhook URLs start with https://.|") {
		t.Error("bad webhook URL")
	}
	url.SetText("https:///hook")
	if !strings.Contains(texts(root), "This URL has no host. Paste the full link the service gave you.|") {
		t.Error("webhook URL without a host")
	}
	url.SetText(srv.URL + "/ok")
	chip(root, "Discord").Tapped(nil)
	if s.cfg.Webhooks[0].Format != config.FormatDiscord || !strings.Contains(texts(root), "Discord|") {
		t.Error("format chip")
	}
	chip(root, "Work").Tapped(nil)
	chip(root, "Home").Tapped(nil)
	if got := s.cfg.Webhooks[0].Calendars; len(got) != 1 || got[0] != 1 {
		t.Errorf("scope = %v", got)
	}

	sections := of_type[*w.SectionToggle](root)
	sections[0].Tapped(nil)
	headers := entry_placeholder(root, "X-Team: platform")
	headers.SetText("X-Team: core")
	if s.cfg.Webhooks[0].Headers["X-Team"] != "core" {
		t.Error("headers")
	}
	sections[0].Tapped(nil)

	button(root, "Send test").Tapped(nil)
	<-got_body
	if !strings.Contains(texts(root), "Delivered|") {
		t.Errorf("test result: %s", texts(root))
	}
	url.SetText(srv.URL + "/fail")
	button(root, "Send test").Tapped(nil)
	<-got_body
	if !strings.Contains(texts(root), "Couldn't send:") {
		t.Errorf("failed test: %s", texts(root))
	}

	button(root, "Remove").Tapped(nil)
	if len(s.cfg.Webhooks) != 0 || !strings.Contains(texts(s.pane_host), "Removed Discord webhook|") {
		t.Error("remove offers undo")
	}
	for _, f := range *timers {
		f()
	}

	button(s.pane_host, "+ Add").Tapped(nil)
	if len(s.cfg.Webhooks) != 1 || !strings.Contains(texts(s.pane_host), "Paste the webhook URL to finish|") {
		t.Error("add webhook")
	}
	of_type[*w.ExpandableRow](s.pane_host)[0].OnToggle(false)
	if webhook_url_problem("") == "" || webhook_url_problem("https://x") != "" ||
		webhook_url_problem("https://") == "" || webhook_url_problem("https:///path") == "" ||
		webhook_url_problem("HTTPS://hooks.example/x") != "" {
		t.Error("webhook_url_problem")
	}
}

func TestWebhooksPane_HeadersOpenWhenSet(t *testing.T) {
	sync_seams(t)
	cfg := sample_settings()
	cfg.Webhooks[0].Headers = map[string]string{"A": "b"}
	cfg.Calendars[1].Name = ""
	s := new_test_state(t, cfg, func(config.Settings) error { return nil })
	s.open_hooks[0] = true
	root := shown(t, s, pane_webhooks)
	if !strings.Contains(texts(root), "Calendar 2|") {
		t.Error("unnamed calendar chip")
	}
	if e := entry_placeholder(root, "X-Team: platform"); e == nil || e.Text != "A: b" {
		t.Error("existing headers are shown")
	}
}

func TestShowWithExtras_SidebarAndClose(t *testing.T) {
	sync_seams(t)
	a := new_themed_app()
	defer a.Quit()
	saved := make(chan config.Settings, 1)
	win := ShowWithExtras(a, config.DefaultSettings(), func(c config.Settings) error {
		saved <- c
		return nil
	}, Extras{})
	items := of_type[*w.SidebarItem](win.Content())
	if len(items) != 5 || items[4].Label != "About" {
		t.Fatalf("sidebar items = %d", len(items))
	}
	for _, it := range items {
		it.Tapped(nil)
		if !it.Current {
			t.Errorf("%s not current after tap", it.Label)
		}
	}
	items[0].Tapped(nil)
	rows := of_type[*w.ExpandableRow](win.Content())
	if len(rows) != 1 || !rows[0].Open {
		t.Error("first run opens a new calendar")
	}
	win.Close()
}
