package settings

import (
	"testing"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// ---- reminder_summary ----

func TestReminderSummary_Empty(t *testing.T) {
	got := reminder_summary(nil)
	want := "5 min"
	if got != want {
		t.Errorf("reminder_summary(nil) = %q, want %q", got, want)
	}
}

func TestReminderSummary_Single(t *testing.T) {
	got := reminder_summary([]int{10})
	want := "10 min"
	if got != want {
		t.Errorf("reminder_summary([10]) = %q, want %q", got, want)
	}
}

func TestReminderSummary_Multiple(t *testing.T) {
	got := reminder_summary([]int{5, 10, 15})
	want := "15, 10, 5 min"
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
		{config.FormatApprise, "Apprise"},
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

// ---- webhook_formats ----

func TestWebhookFormats_EachFormatOnceWithItsOwnLabel(t *testing.T) {
	want := []config.WebhookFormat{config.FormatJSON, config.FormatDiscord, config.FormatSlack, config.FormatNtfy, config.FormatApprise}
	seen_format := map[config.WebhookFormat]bool{}
	seen_label := map[string]bool{}
	for _, opt := range webhook_formats {
		if seen_format[opt.format] || seen_label[opt.label] {
			t.Errorf("%q / %q listed twice", opt.format, opt.label)
		}
		seen_format[opt.format] = true
		seen_label[opt.label] = true
	}
	for _, f := range want {
		if !seen_format[f] {
			t.Errorf("format %q has no chip", f)
		}
	}
	if len(webhook_formats) != len(want) {
		t.Errorf("%d formats listed, want %d", len(webhook_formats), len(want))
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
