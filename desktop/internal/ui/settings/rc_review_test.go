package settings

import (
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// A webhook scoped to a calendar whose link is not typed in yet (a new
// calendar, or one whose link was cleared to paste another) must not be
// saved with an empty list: that means "all calendars", and it would post
// every other calendar's reminders until the link is finished.
func TestCompleteSettings_DoesNotWidenWebhookOfIncompleteCalendar(t *testing.T) {
	cfg := sample_settings()
	cfg.Calendars = append(cfg.Calendars, config.CalendarConfig{Name: "Draft"})
	cfg.Webhooks = []config.WebhookConfig{
		{URL: "https://hooks.example.com/draft", Calendars: []int{3}},
		{URL: "https://hooks.example.com/mixed", Calendars: []int{1, 3}},
		{URL: "https://hooks.example.com/all"},
	}
	out := complete_settings(cfg)
	if len(out.Webhooks) != 2 {
		t.Fatalf("webhooks = %+v, want the one scoped only to the draft left out", out.Webhooks)
	}
	if got := out.Webhooks[0]; got.URL != "https://hooks.example.com/mixed" || len(got.Calendars) != 1 || got.Calendars[0] != 1 {
		t.Errorf("mixed webhook = %+v, want calendars [1]", got)
	}
	if got := out.Webhooks[1]; got.URL != "https://hooks.example.com/all" || len(got.Calendars) != 0 {
		t.Errorf("all-calendars webhook = %+v, want it kept for all", got)
	}
	// The webhook is only left out of the save; the editor keeps it.
	if len(cfg.Webhooks) != 3 || len(cfg.Webhooks[0].Calendars) != 1 {
		t.Error("complete_settings modified its input")
	}
}

// A save that finishes after later changes turned out to be invalid must not
// replace the reason they cannot be saved with "Saved".
func TestSaver_FinishedSaveDoesNotHideBlockedChanges(t *testing.T) {
	old_async, old_ui, old_after := run_async, run_on_ui, after
	t.Cleanup(func() { run_async, run_on_ui, after = old_async, old_ui, old_after })
	var async []func()
	run_async = func(f func()) { async = append(async, f) }
	run_on_ui = func(f func()) { f() }
	after = func(time.Duration, func()) {}

	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	s.cfg.Calendars[0].Name = "One"
	s.changed()
	s.saver.flush() // a valid save, still being written
	s.cfg.Calendars = nil
	s.changed()
	s.saver.flush() // invalid: nothing to remind about
	if len(async) != 1 {
		t.Fatalf("saves started = %d, want only the valid one", len(async))
	}
	blocked := s.saver.indicator.Reason
	if s.saver.indicator.State != w.SaveFailed || blocked == "" {
		t.Fatalf("indicator = %v %q, want the reason the changes are blocked", s.saver.indicator.State, blocked)
	}
	async[0]() // the earlier save finishes
	if s.saver.indicator.State != w.SaveFailed || s.saver.indicator.Reason != blocked {
		t.Errorf("indicator = %v %q after the earlier save finished, want it to keep %q",
			s.saver.indicator.State, s.saver.indicator.Reason, blocked)
	}
}

// The row header hooks reach the rows of the pane that registered them, so
// they go when that pane is replaced, and none is left for a removed row.
func TestRebuildPane_DropsHeaderHooksOfTheOldPane(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	s.win.SetContent(s.pane_host)
	s.show_pane(pane_calendars)
	if len(s.cal_hooks) != 2 {
		t.Fatalf("calendar hooks = %d, want one per calendar", len(s.cal_hooks))
	}
	s.remove_calendar(1)
	if len(s.cal_hooks) != 1 {
		t.Errorf("calendar hooks = %d after a removal, want 1", len(s.cal_hooks))
	}
	s.show_pane(pane_webhooks)
	if len(s.cal_hooks) != 0 {
		t.Errorf("calendar hooks = %d on the Webhooks pane, want 0", len(s.cal_hooks))
	}
	s.show_pane(pane_general)
	if len(s.hook_hooks) != 0 {
		t.Errorf("webhook hooks = %d on the General pane, want 0", len(s.hook_hooks))
	}
	// Edits still reach the header after a rebuild.
	s.show_pane(pane_calendars)
	s.cfg.Calendars[0].Name = "Renamed"
	s.cal_changed(0)
	if got := of_type[*w.ExpandableRow](s.pane_host)[0].Title.Text; got != "Renamed" {
		t.Errorf("row title = %q, want Renamed", got)
	}
}

// A map has no order; the header lines must not change places each time the
// webhook editor is built.
func TestFormatHeadersText_IsSorted(t *testing.T) {
	h := map[string]string{"X-Team": "platform", "Authorization": "Bearer t", "X-Env": "prod", "Accept": "*/*"}
	want := "Accept: */*\nAuthorization: Bearer t\nX-Env: prod\nX-Team: platform"
	for range 20 {
		if got := format_headers_text(h); got != want {
			t.Fatalf("format_headers_text = %q, want %q", got, want)
		}
	}
}
