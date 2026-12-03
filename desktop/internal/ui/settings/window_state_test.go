package settings

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

func sample_settings() config.Settings {
	cfg := config.DefaultSettings()
	cfg.Calendars = []config.CalendarConfig{
		{URL: "https://a.example.com/a.ics", Name: "Work", ReminderMinutes: []int{5}},
		{URL: "https://b.example.com/b.ics", Name: "Home", ReminderMinutes: []int{10}},
	}
	cfg.Webhooks = []config.WebhookConfig{
		{URL: "https://hooks.example.com/x", Format: config.FormatSlack, Calendars: []int{2}},
	}
	return cfg
}

func new_test_state(t *testing.T, cfg config.Settings, on_save OnSaveFunc) *state {
	t.Helper()
	a := new_themed_app()
	t.Cleanup(a.Quit)
	s := &state{
		cfg:        clone_settings(cfg),
		app:        a,
		win:        a.NewWindow("t"),
		open_cals:  map[int]bool{},
		open_hooks: map[int]bool{},
	}
	s.saver = new_saver(on_save, w.NewSavedIndicator(), s.snapshot)
	s.builders = map[string]func() fyne.CanvasObject{
		pane_calendars: s.build_calendars_pane,
		pane_alerts:    s.build_alerts_pane,
		pane_general:   s.build_general_pane,
		pane_webhooks:  s.build_webhooks_pane,
		pane_about:     s.build_about_pane,
	}
	s.pane_host = w.Relayout()
	return s
}

func TestShow_BuildsEveryPane(t *testing.T) {
	a := new_themed_app()
	defer a.Quit()
	win := ShowWithExtras(a, sample_settings(), func(config.Settings) error { return nil },
		Extras{IsMuted: func(string) bool { return true }, Version: "1.2.3"})
	s := win.Content()
	if s == nil {
		t.Fatal("no content")
	}
	win.Close()
}

func TestPanes_Build(t *testing.T) {
	a := new_themed_app()
	defer a.Quit()
	win := Show(a, sample_settings(), func(config.Settings) error { return nil })
	defer win.Close()
	// Every pane must build without panicking, including with rows open.
	cfg := sample_settings()
	s := &state{cfg: cfg, app: a, win: win, open_cals: map[int]bool{0: true}, open_hooks: map[int]bool{0: true}}
	for _, build := range []func() fyne.CanvasObject{s.build_calendars_pane, s.build_alerts_pane, s.build_general_pane, s.build_webhooks_pane} {
		if build() == nil {
			t.Fatal("pane built nil")
		}
	}
}

func TestCompleteSettings_DropsIncompleteAndRemaps(t *testing.T) {
	cfg := sample_settings()
	cfg.Calendars = append([]config.CalendarConfig{{Name: "draft"}}, cfg.Calendars...)
	// Indices shift by one because of the draft at the front.
	cfg.Webhooks = []config.WebhookConfig{
		{URL: "https://hooks.example.com/x", Calendars: []int{1, 3}},
		{Format: config.FormatJSON}, // no URL yet
	}
	out := complete_settings(cfg)
	if len(out.Calendars) != 2 {
		t.Fatalf("calendars = %d, want 2", len(out.Calendars))
	}
	if len(out.Webhooks) != 1 {
		t.Fatalf("webhooks = %d, want 1", len(out.Webhooks))
	}
	if got := out.Webhooks[0].Calendars; len(got) != 1 || got[0] != 2 {
		t.Errorf("webhook calendars = %v, want [2]", got)
	}
	// The input is untouched.
	if len(cfg.Calendars) != 3 {
		t.Error("complete_settings modified its input")
	}
}

func TestCloneSettings_IsDeep(t *testing.T) {
	cfg := sample_settings()
	cfg.Webhooks[0].Headers = map[string]string{"A": "1"}
	c := clone_settings(cfg)
	c.Calendars[0].ReminderMinutes[0] = 99
	c.Webhooks[0].Calendars[0] = 99
	c.Webhooks[0].Headers["A"] = "2"
	if cfg.Calendars[0].ReminderMinutes[0] == 99 || cfg.Webhooks[0].Calendars[0] == 99 || cfg.Webhooks[0].Headers["A"] == "2" {
		t.Error("clone shares memory with the original")
	}
}

func TestSaver_DebouncesAndSaves(t *testing.T) {
	timers := sync_seams(t)
	var saves []config.Settings
	s := new_test_state(t, sample_settings(), func(c config.Settings) error {
		saves = append(saves, c)
		return nil
	})
	s.cfg.Calendars[0].Name = "One"
	s.changed()
	s.cfg.Calendars[0].Name = "Two"
	s.changed()
	if s.saver.indicator.State != w.Saving {
		t.Error("indicator shows Saving while a save is pending")
	}
	for _, f := range *timers {
		f()
	}
	if len(saves) != 1 || saves[0].Calendars[0].Name != "Two" {
		t.Fatalf("saves = %+v, want one save of the last edit", saves)
	}
	if s.saver.indicator.State != w.Saved {
		t.Error("indicator shows Saved after the save")
	}
}

func TestSaver_ReportsSaveError(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return errors.New("disk full") })
	s.changed()
	s.saver.flush()
	if s.saver.indicator.State != w.SaveFailed || s.saver.indicator.Reason != "Couldn't save: disk full" {
		t.Errorf("indicator = %v %q", s.saver.indicator.State, s.saver.indicator.Reason)
	}
	s.saver.save_now() // nothing pending: no-op
}

func TestSaver_NewerChangeWinsOverFinishedSave(t *testing.T) {
	sync_seams(t)
	var s *state
	s = new_test_state(t, sample_settings(), func(config.Settings) error {
		s.saver.pending = true // a change lands while saving
		return nil
	})
	s.changed()
	s.saver.flush()
	if s.saver.indicator.State != w.Saving {
		t.Error("a newer pending change keeps the indicator on Saving")
	}
}

// queued_saves makes three saves while on_save is slow, and returns the queued
// save goroutines (not yet started), the names on_save wrote, and a release for
// the slow first save. The first save is already running and holds save_mu.
func queued_saves(t *testing.T) (s *state, queued []func(), written func() []string, release func()) {
	t.Helper()
	old_async, old_ui, old_after := run_async, run_on_ui, after
	t.Cleanup(func() { run_async, run_on_ui, after = old_async, old_ui, old_after })
	var ui sync.Mutex // stands in for the Fyne goroutine
	run_on_ui = func(f func()) { ui.Lock(); defer ui.Unlock(); f() }
	after = func(time.Duration, func()) {}
	var async []func()
	run_async = func(f func()) { async = append(async, f) }

	var mu sync.Mutex
	var names []string
	gate := make(chan struct{})
	started := make(chan struct{})
	s = new_test_state(t, sample_settings(), func(c config.Settings) error {
		mu.Lock()
		first := len(names) == 0
		names = append(names, c.Calendars[0].Name)
		mu.Unlock()
		if first {
			close(started)
			<-gate // a slow write (antivirus scan, network home directory)
		}
		return nil
	})
	for _, name := range []string{"One", "Two", "Three"} {
		run_on_ui(func() {
			s.cfg.Calendars[0].Name = name
			s.changed()
			s.saver.flush()
		})
	}
	if len(async) != 3 {
		t.Fatalf("queued %d saves, want 3", len(async))
	}
	done := make(chan struct{})
	go func() { async[0](); close(done) }()
	<-started
	written = func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), names...) }
	release = func() { close(gate); <-done }
	return s, async[1:], written, release
}

func TestSaver_DropsSaveOlderThanOneWritten(t *testing.T) {
	_, queued, written, release := queued_saves(t)
	release()
	// The lock is free again; the newest save takes it before the older one,
	// as a non-FIFO mutex may let it.
	queued[1]()
	queued[0]()
	got := written()
	if len(got) != 2 || got[len(got)-1] != "Three" {
		t.Fatalf("on_save wrote %v, want the newest (Three) last and Two dropped", got)
	}
}

func TestSaver_QueuedSavesEndWithNewest(t *testing.T) {
	s, queued, written, release := queued_saves(t)
	var wg sync.WaitGroup
	for _, f := range queued {
		wg.Add(1)
		go func() { defer wg.Done(); f() }()
	}
	release()
	wg.Wait()
	if got := written(); got[len(got)-1] != "Three" {
		t.Fatalf("on_save wrote %v, want the newest (Three) last", got)
	}
	run_on_ui(func() {
		if s.saver.indicator.State != w.Saved {
			t.Errorf("indicator = %v, want Saved", s.saver.indicator.State)
		}
	})
}

func TestSaver_InvalidSettingsAreNotSaved(t *testing.T) {
	called := false
	s := new_test_state(t, sample_settings(), func(config.Settings) error {
		called = true
		return nil
	})
	s.cfg.Calendars = nil // nothing to remind about is invalid
	s.saver.pending = true
	s.saver.save_now()
	if called {
		t.Error("on_save called for invalid settings")
	}
	if s.saver.indicator.State != w.SaveFailed {
		t.Errorf("indicator = %v, want SaveFailed", s.saver.indicator.State)
	}
}

func TestSaver_FlushSavesPending(t *testing.T) {
	// Keep the real save goroutine, but not the debounce timer: it would fire
	// on its own goroutine after the test and race with flush on sv.gen.
	old_after := after
	after = func(time.Duration, func()) {}
	t.Cleanup(func() { after = old_after })
	done := make(chan struct{}, 1)
	s := new_test_state(t, sample_settings(), func(config.Settings) error {
		done <- struct{}{}
		return nil
	})
	s.changed()
	s.saver.flush()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("flush did not save")
	}
}

// stub_close stops the debounce timer and records close prompts and closes.
func stub_close(t *testing.T, s *state) (prompts *[]string, answer *func(bool), closed *bool) {
	t.Helper()
	old_after, old_discard := after, show_discard
	after = func(time.Duration, func()) {}
	prompts, answer, closed = new([]string), new(func(bool)), new(bool)
	show_discard = func(problem string, cb func(bool), _ fyne.Window) {
		*prompts = append(*prompts, problem)
		*answer = cb
	}
	t.Cleanup(func() { after, show_discard = old_after, old_discard })
	s.win.SetOnClosed(func() { *closed = true })
	return prompts, answer, closed
}

func TestRequestClose_ValidChangesSaveAndClose(t *testing.T) {
	saved := make(chan struct{}, 1)
	s := new_test_state(t, sample_settings(), func(config.Settings) error {
		saved <- struct{}{}
		return nil
	})
	prompts, _, closed := stub_close(t, s)
	s.cfg.Calendars[0].Name = "Office"
	s.changed()
	s.request_close()
	if len(*prompts) != 0 {
		t.Errorf("asked %v, want no prompt", *prompts)
	}
	if !*closed {
		t.Error("window not closed")
	}
	select {
	case <-saved:
	case <-time.After(2 * time.Second):
		t.Fatal("changes not saved on close")
	}
}

func TestRequestClose_InvalidChangesAskFirst(t *testing.T) {
	called := false
	s := new_test_state(t, sample_settings(), func(config.Settings) error {
		called = true
		return nil
	})
	prompts, answer, closed := stub_close(t, s)
	s.cfg.Calendars = nil // a URL cleared while retyping it
	s.changed()

	s.request_close()
	if len(*prompts) != 1 || (*prompts)[0] != "Add a calendar to save" {
		t.Fatalf("prompts = %q, want the validation problem", *prompts)
	}
	if *closed {
		t.Fatal("window closed before the user chose")
	}
	(*answer)(false) // keep editing
	if *closed {
		t.Fatal("window closed after Keep editing")
	}
	if s.cfg.Calendars != nil {
		t.Error("edits lost after Keep editing")
	}

	s.request_close()
	if len(*prompts) != 2 {
		t.Fatalf("closing again did not ask (prompts = %q)", *prompts)
	}
	(*answer)(true) // discard
	if !*closed {
		t.Error("window not closed after Discard")
	}
	if called {
		t.Error("invalid settings were saved")
	}
}

func TestRequestClose_FixedChangesCloseWithoutAsking(t *testing.T) {
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	prompts, _, closed := stub_close(t, s)
	orig := clone_settings(s.cfg).Calendars
	s.cfg.Calendars = nil
	s.changed()
	s.saver.flush()
	s.cfg.Calendars = orig // fixed again
	s.changed()
	s.request_close()
	if len(*prompts) != 0 || !*closed {
		t.Errorf("prompts = %q, closed = %v; want closed without asking", *prompts, *closed)
	}
}

func TestRequestClose_UntouchedFirstRunClosesWithoutAsking(t *testing.T) {
	cfg := config.DefaultSettings()
	cfg.Calendars = []config.CalendarConfig{{ReminderMinutes: []int{5}}} // new, no URL
	s := new_test_state(t, cfg, func(config.Settings) error { return nil })
	prompts, _, closed := stub_close(t, s)
	s.request_close()
	if len(*prompts) != 0 || !*closed {
		t.Errorf("prompts = %q, closed = %v; want closed without asking", *prompts, *closed)
	}
}

func TestFriendlyError(t *testing.T) {
	if got := friendly_error(errors.New("at least one calendar URL is required")); got != "Add a calendar to save" {
		t.Errorf("got %q", got)
	}
	joined := errors.Join(errors.New("first"), errors.New("second"))
	if got := friendly_error(joined); got != "Couldn't save: first" {
		t.Errorf("got %q", got)
	}
}

func TestRemoveCalendar_UndoRestoresWebhookScope(t *testing.T) {
	// Removing autosaves; run that inline so it cannot race the test.
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	s.pane = pane_calendars
	s.remove_calendar(0)
	if len(s.cfg.Calendars) != 1 || s.cfg.Calendars[0].Name != "Home" {
		t.Fatalf("after remove: %+v", s.cfg.Calendars)
	}
	if got := s.cfg.Webhooks[0].Calendars; len(got) != 1 || got[0] != 1 {
		t.Fatalf("webhook scope after remove = %v, want [1]", got)
	}
	if s.undo == nil {
		t.Fatal("no undo offered")
	}
	s.undo.restore()
	if len(s.cfg.Calendars) != 2 || s.cfg.Calendars[0].Name != "Work" {
		t.Fatalf("after undo: %+v", s.cfg.Calendars)
	}
	if got := s.cfg.Webhooks[0].Calendars; len(got) != 1 || got[0] != 2 {
		t.Errorf("webhook scope after undo = %v, want [2]", got)
	}
}

func TestRemoveCalendar_RemovesWebhookScopedOnlyToIt(t *testing.T) {
	// A webhook that targets only the removed calendar must not be left with
	// an empty list, which would mean "all calendars".
	sync_seams(t)
	cfg := sample_settings()
	cfg.Webhooks = []config.WebhookConfig{
		{URL: "https://hooks.example.com/work", Format: config.FormatSlack, Calendars: []int{1}},
		{URL: "https://hooks.example.com/all", Format: config.FormatJSON},
		{URL: "https://hooks.example.com/home", Format: config.FormatDiscord, Calendars: []int{2}},
	}
	s := new_test_state(t, cfg, func(config.Settings) error { return nil })
	s.pane = pane_calendars
	s.remove_calendar(0)
	if len(s.cfg.Webhooks) != 2 {
		t.Fatalf("webhooks after remove = %+v, want the Work-only one removed", s.cfg.Webhooks)
	}
	if h := s.cfg.Webhooks[0]; h.URL != "https://hooks.example.com/all" || len(h.Calendars) != 0 {
		t.Errorf("all-calendars webhook changed: %+v", h)
	}
	if h := s.cfg.Webhooks[1]; h.URL != "https://hooks.example.com/home" || len(h.Calendars) != 1 || h.Calendars[0] != 1 {
		t.Errorf("Home webhook = %+v, want scope [1]", h)
	}
	if s.undo == nil || s.undo.label != "Work and its Slack webhook" {
		t.Fatalf("undo = %+v", s.undo)
	}
	s.undo.restore()
	if len(s.cfg.Calendars) != 2 || s.cfg.Calendars[0].Name != "Work" {
		t.Fatalf("calendars after undo: %+v", s.cfg.Calendars)
	}
	if len(s.cfg.Webhooks) != 3 {
		t.Fatalf("webhooks after undo: %+v", s.cfg.Webhooks)
	}
	for i, want := range cfg.Webhooks {
		got := s.cfg.Webhooks[i]
		if got.URL != want.URL || len(got.Calendars) != len(want.Calendars) ||
			(len(want.Calendars) == 1 && got.Calendars[0] != want.Calendars[0]) {
			t.Errorf("webhook %d after undo = %+v, want %+v", i, got, want)
		}
	}
}

func TestRemoveCalendar_KeepsMultiCalendarWebhook(t *testing.T) {
	sync_seams(t)
	cfg := sample_settings()
	cfg.Calendars = append(cfg.Calendars, config.CalendarConfig{URL: "https://c.example.com/c.ics", Name: "Team", ReminderMinutes: []int{5}})
	cfg.Webhooks = []config.WebhookConfig{
		{URL: "https://hooks.example.com/x", Format: config.FormatSlack, Calendars: []int{1, 3}},
		{URL: "https://hooks.example.com/y", Format: config.FormatNtfy, Calendars: []int{1}},
		{URL: "https://hooks.example.com/z", Format: config.FormatJSON, Calendars: []int{1}},
	}
	s := new_test_state(t, cfg, func(config.Settings) error { return nil })
	s.pane = pane_calendars
	s.remove_calendar(0)
	if len(s.cfg.Webhooks) != 1 {
		t.Fatalf("webhooks after remove = %+v", s.cfg.Webhooks)
	}
	if got := s.cfg.Webhooks[0].Calendars; len(got) != 1 || got[0] != 2 {
		t.Errorf("multi-calendar webhook scope = %v, want [2]", got)
	}
	if s.undo.label != "Work and its 2 webhooks" {
		t.Errorf("undo label = %q", s.undo.label)
	}
	s.undo.restore()
	if len(s.cfg.Webhooks) != 3 {
		t.Fatalf("webhooks after undo: %+v", s.cfg.Webhooks)
	}
	if got := s.cfg.Webhooks[0].Calendars; len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Errorf("scope after undo = %v, want [1 3]", got)
	}
}

func TestRemoveCalendar_UndoKeepsLaterWebhookEdits(t *testing.T) {
	// Remove a calendar, edit and add webhooks, then undo: the edits must
	// survive and only the removed calendar's references come back (#109).
	sync_seams(t)
	cfg := sample_settings()
	cfg.Calendars = append(cfg.Calendars, config.CalendarConfig{URL: "https://c.example.com/c.ics", Name: "Team", ReminderMinutes: []int{5}})
	cfg.Webhooks = []config.WebhookConfig{
		{URL: "https://hooks.example.com/a", Format: config.FormatSlack, Calendars: []int{1, 2}},
		{URL: "https://hooks.example.com/b", Format: config.FormatNtfy, Calendars: []int{1}},
		{URL: "https://hooks.example.com/c", Format: config.FormatJSON, Calendars: []int{3}},
		{URL: "https://hooks.example.com/d", Format: config.FormatDiscord, Calendars: []int{1, 3}},
	}
	s := new_test_state(t, cfg, func(config.Settings) error { return nil })
	s.pane = pane_calendars
	s.remove_calendar(0) // Work; drops webhook b
	if len(s.cfg.Webhooks) != 3 {
		t.Fatalf("webhooks after remove = %+v", s.cfg.Webhooks)
	}
	// Edits in between: a gains Team (now 2), c switches from Team to Home,
	// d is widened to all calendars, and a new webhook on Team is added.
	s.cfg.Webhooks[0].Calendars = append(s.cfg.Webhooks[0].Calendars, 2)
	s.cfg.Webhooks[1].Calendars = []int{1}
	s.cfg.Webhooks[1].URL = "https://hooks.example.com/c2"
	s.cfg.Webhooks[2].Calendars = nil
	s.cfg.Webhooks = append(s.cfg.Webhooks, config.WebhookConfig{URL: "https://hooks.example.com/e", Format: config.FormatJSON, Calendars: []int{2}})
	s.undo.restore()

	if len(s.cfg.Calendars) != 3 || s.cfg.Calendars[0].Name != "Work" {
		t.Fatalf("calendars after undo: %+v", s.cfg.Calendars)
	}
	want := []struct {
		url  string
		cals []int
	}{
		{"https://hooks.example.com/a", []int{1, 2, 3}},
		{"https://hooks.example.com/b", []int{1}},
		{"https://hooks.example.com/c2", []int{2}},
		{"https://hooks.example.com/d", nil},
		{"https://hooks.example.com/e", []int{3}},
	}
	if len(s.cfg.Webhooks) != len(want) {
		t.Fatalf("webhooks after undo: %+v", s.cfg.Webhooks)
	}
	for k, wnt := range want {
		got := s.cfg.Webhooks[k]
		if got.URL != wnt.url || fmt.Sprint(got.Calendars) != fmt.Sprint(wnt.cals) {
			t.Errorf("webhook %d after undo = %s %v, want %s %v", k, got.URL, got.Calendars, wnt.url, wnt.cals)
		}
	}
}

func TestRemoveWebhook_Undo(t *testing.T) {
	// Removing autosaves; run that inline so it cannot race the test.
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	s.pane = pane_webhooks
	s.remove_webhook(0)
	if len(s.cfg.Webhooks) != 0 {
		t.Fatal("webhook not removed")
	}
	s.undo.restore()
	if len(s.cfg.Webhooks) != 1 || s.cfg.Webhooks[0].Format != config.FormatSlack {
		t.Errorf("after undo: %+v", s.cfg.Webhooks)
	}
}

func TestUrlProblems(t *testing.T) {
	cases := map[string]bool{
		"":                          true,
		"not a url":                 true,
		"ftp://x.example.com/a.ics": true,
		"https://x.example.com/a":   false,
		"webcal://x.example.com/a":  false,
	}
	for in, bad := range cases {
		if got := calendar_url_problem(in) != ""; got != bad {
			t.Errorf("calendar_url_problem(%q) bad=%v, want %v", in, got, bad)
		}
	}
	if webhook_url_problem("https://h.example.com") != "" || webhook_url_problem("h.example.com") == "" {
		t.Error("webhook_url_problem")
	}
}

func TestShortUrl_HidesToken(t *testing.T) {
	got := short_url("https://outlook.office365.com/owa/calendar/SECRET123/reachcal.ics")
	if got != "outlook.office365.com/…/reachcal.ics" {
		t.Errorf("short_url = %q", got)
	}
	if short_url("https://example.com/") != "example.com" {
		t.Error("bare host")
	}
}

func TestTestResult(t *testing.T) {
	now := time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)
	msg, _ := test_result(nil, errors.New("boom"), now)
	if msg != "Couldn't read the feed: boom" {
		t.Errorf("got %q", msg)
	}
}

func TestLeadingInt(t *testing.T) {
	if n, ok := leading_int("60 s"); !ok || n != 60 {
		t.Error("60 s")
	}
	if _, ok := leading_int("abc"); ok {
		t.Error("abc parsed")
	}
	if _, ok := leading_int(""); ok {
		t.Error("empty parsed")
	}
}

func TestSortedDescAndWithout(t *testing.T) {
	got := sorted_desc([]int{5, 15, 0})
	if got[0] != 15 || got[2] != 0 {
		t.Errorf("sorted_desc = %v", got)
	}
	if w := without([]int{1, 2, 1}, 1); len(w) != 1 || w[0] != 2 {
		t.Errorf("without = %v", w)
	}
}
