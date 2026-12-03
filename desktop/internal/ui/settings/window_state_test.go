package settings

import (
	"errors"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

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
	}
	s.pane_host = container.NewStack()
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
