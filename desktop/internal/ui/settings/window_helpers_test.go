package settings

import (
	"testing"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// ---- reminder_summary ----

func TestReminderSummary_Empty(t *testing.T) {
	got := reminder_summary(nil)
	want := "5 min reminder"
	if got != want {
		t.Errorf("reminder_summary(nil) = %q, want %q", got, want)
	}
}

func TestReminderSummary_Single(t *testing.T) {
	got := reminder_summary([]int{10})
	want := "10 min reminder"
	if got != want {
		t.Errorf("reminder_summary([10]) = %q, want %q", got, want)
	}
}

func TestReminderSummary_Multiple(t *testing.T) {
	got := reminder_summary([]int{5, 10, 15})
	want := "5 min, 10 min, 15 min reminder"
	if got != want {
		t.Errorf("reminder_summary([5,10,15]) = %q, want %q", got, want)
	}
}

// ---- format_display_name ----

func TestFormatDisplayName_KnownFormats(t *testing.T) {
	cases := []struct {
		format config.WebhookFormat
		want   string
	}{
		{config.FormatJSON, "JSON"},
		{config.FormatDiscord, "Discord"},
		{config.FormatSlack, "Slack"},
		{config.FormatNtfy, "ntfy"},
	}
	for _, c := range cases {
		got := format_display_name(c.format)
		if got != c.want {
			t.Errorf("format_display_name(%q) = %q, want %q", c.format, got, c.want)
		}
	}
}

func TestFormatDisplayName_Unknown(t *testing.T) {
	got := format_display_name(config.WebhookFormat("custom"))
	if got != "custom" {
		t.Errorf("format_display_name(custom) = %q, want \"custom\"", got)
	}
}

// ---- display_name_to_format ----

func TestDisplayNameToFormat_KnownNames(t *testing.T) {
	cases := []struct {
		name string
		want config.WebhookFormat
	}{
		{"JSON", config.FormatJSON},
		{"Discord", config.FormatDiscord},
		{"Slack", config.FormatSlack},
		{"ntfy", config.FormatNtfy},
	}
	for _, c := range cases {
		got := display_name_to_format(c.name)
		if got != c.want {
			t.Errorf("display_name_to_format(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestDisplayNameToFormat_UnknownDefaultsJSON(t *testing.T) {
	got := display_name_to_format("something-else")
	if got != config.FormatJSON {
		t.Errorf("display_name_to_format(unknown) = %q, want %q", got, config.FormatJSON)
	}
}

// ---- webhook_scope_summary ----

func TestWebhookScopeSummary_NoneSelected(t *testing.T) {
	cals := []config.CalendarConfig{{Name: "Work"}, {Name: "Personal"}}
	got := webhook_scope_summary([]int{}, cals)
	want := "All calendars"
	if got != want {
		t.Errorf("webhook_scope_summary([]) = %q, want %q", got, want)
	}
}

func TestWebhookScopeSummary_NilSelected(t *testing.T) {
	got := webhook_scope_summary(nil, nil)
	want := "All calendars"
	if got != want {
		t.Errorf("webhook_scope_summary(nil) = %q, want %q", got, want)
	}
}

func TestWebhookScopeSummary_NamedCalendar(t *testing.T) {
	cals := []config.CalendarConfig{{Name: "Work"}, {Name: "Personal"}}
	got := webhook_scope_summary([]int{1}, cals)
	want := "Work"
	if got != want {
		t.Errorf("webhook_scope_summary([1]) = %q, want %q", got, want)
	}
}

func TestWebhookScopeSummary_UnnamedCalendar(t *testing.T) {
	cals := []config.CalendarConfig{{Name: ""}}
	got := webhook_scope_summary([]int{1}, cals)
	want := "Calendar 1"
	if got != want {
		t.Errorf("webhook_scope_summary([1] unnamed) = %q, want %q", got, want)
	}
}

func TestWebhookScopeSummary_OutOfRange(t *testing.T) {
	cals := []config.CalendarConfig{{Name: "Work"}}
	got := webhook_scope_summary([]int{5}, cals)
	want := "Calendar 5"
	if got != want {
		t.Errorf("webhook_scope_summary([5] out-of-range) = %q, want %q", got, want)
	}
}

func TestWebhookScopeSummary_MultipleCalendars(t *testing.T) {
	cals := []config.CalendarConfig{{Name: "Work"}, {Name: "Personal"}, {Name: "Family"}}
	got := webhook_scope_summary([]int{1, 3}, cals)
	want := "Work, Family"
	if got != want {
		t.Errorf("webhook_scope_summary([1,3]) = %q, want %q", got, want)
	}
}

func TestCalendarSummary_Muted(t *testing.T) {
	cal := config.CalendarConfig{ReminderMinutes: []int{5}}
	if got := calendar_summary(cal); got != "5 min reminder" {
		t.Errorf("unmuted summary = %q", got)
	}
	cal.Muted = true
	if got := calendar_summary(cal); got != "5 min reminder (muted)" {
		t.Errorf("muted summary = %q", got)
	}
}

func TestFreeBusyMode_LabelRoundTrip(t *testing.T) {
	for _, m := range []config.FreeBusyMode{config.FreeBusyAuto, config.FreeBusyOn, config.FreeBusyOff} {
		if got := free_busy_mode(free_busy_label(m)); got != m {
			t.Errorf("round trip of %q gave %q", m, got)
		}
	}
	if free_busy_label("") != "Detect automatically" {
		t.Error("an unset mode should show as automatic")
	}
}
