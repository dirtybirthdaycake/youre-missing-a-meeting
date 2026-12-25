package config

import (
	"strings"
	"testing"
	"time"
)

func valid_settings() Settings {
	return Settings{
		CheckIntervalSeconds: 60,
		LateWindowMinutes:    2,
		Calendars: []CalendarConfig{
			{URL: "https://example.com/cal.ics", ReminderMinutes: []int{5}},
		},
	}
}

func TestValidate_OK(t *testing.T) {
	errs := Validate(valid_settings())
	if len(errs) != 0 {
		t.Errorf("expected no errors, got: %v", errs)
	}
}

func TestValidate_NoCalendars(t *testing.T) {
	s := valid_settings()
	s.Calendars = nil
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for no calendars")
	}
}

func TestValidate_MissingCalendarURL(t *testing.T) {
	s := valid_settings()
	s.Calendars[0].URL = ""
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for empty calendar URL")
	}
}

func TestValidate_InvalidCalendarURL(t *testing.T) {
	s := valid_settings()
	s.Calendars[0].URL = "not-a-url"
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for invalid calendar URL")
	}
}

func TestValidate_WebcalURL_OK(t *testing.T) {
	s := valid_settings()
	s.Calendars[0].URL = "webcal://example.com/cal.ics"
	errs := Validate(s)
	if len(errs) != 0 {
		t.Errorf("webcal:// should be valid, got: %v", errs)
	}
}

func TestValidate_NoReminderMinutes(t *testing.T) {
	s := valid_settings()
	s.Calendars[0].ReminderMinutes = nil
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for no reminder minutes")
	}
}

func TestValidate_NegativeReminderMinutes(t *testing.T) {
	s := valid_settings()
	s.Calendars[0].ReminderMinutes = []int{-1}
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for negative reminder minutes")
	}
}

func TestValidate_CheckIntervalTooLow(t *testing.T) {
	s := valid_settings()
	s.CheckIntervalSeconds = 5
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for check interval < 10")
	}
}

// The numbered .env keys hold at most 20 entries, so saving more would
// silently drop the rest on the next load (#209).
func TestValidate_ListCountCaps(t *testing.T) {
	s := valid_settings()
	for i := 0; i < max_list_entries-1; i++ { // valid_settings already has one
		s.Calendars = append(s.Calendars, CalendarConfig{URL: "https://example.com/cal.ics", ReminderMinutes: []int{5}})
	}
	if errs := Validate(s); len(errs) != 0 {
		t.Errorf("%d calendars must be accepted, got %v", max_list_entries, errs)
	}
	s.Calendars = append(s.Calendars, CalendarConfig{URL: "https://example.com/cal.ics", ReminderMinutes: []int{5}})
	if errs := Validate(s); len(errs) == 0 || !strings.Contains(errs[0].Error(), "at most 20 calendars") {
		t.Errorf("want a calendar count cap error, got %v", errs)
	}

	w := valid_settings()
	for i := 0; i < max_list_entries; i++ {
		w.Webhooks = append(w.Webhooks, WebhookConfig{URL: "https://example.com/hook", Format: FormatJSON})
	}
	if errs := Validate(w); len(errs) != 0 {
		t.Errorf("%d webhooks must be accepted, got %v", max_list_entries, errs)
	}
	w.Webhooks = append(w.Webhooks, WebhookConfig{URL: "https://example.com/hook", Format: FormatJSON})
	if errs := Validate(w); len(errs) == 0 || !strings.Contains(errs[0].Error(), "at most 20 webhooks") {
		t.Errorf("want a webhook count cap error, got %v", errs)
	}
}

// A very long interval would follow the monotonic clock and sit out a
// suspend, delaying every reminder by the sleep (#191).
func TestValidate_CheckIntervalTooHigh(t *testing.T) {
	s := valid_settings()
	s.CheckIntervalSeconds = MaxCheckIntervalSeconds
	if errs := Validate(s); len(errs) != 0 {
		t.Errorf("%d seconds must be accepted, got %v", MaxCheckIntervalSeconds, errs)
	}
	s.CheckIntervalSeconds = MaxCheckIntervalSeconds + 1
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for a check interval above the maximum")
	}
	if !strings.Contains(errs[0].Error(), "at most") {
		t.Errorf("error should state the maximum, got %v", errs[0])
	}
}

func TestValidate_NegativeLateWindow(t *testing.T) {
	s := valid_settings()
	s.LateWindowMinutes = -1
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for negative late window")
	}
}

// The sent log forgets a reminder two days after its meeting starts. A late
// window reaching that far would fire a forgotten reminder again (#195).
func TestValidate_LateWindowTooHigh(t *testing.T) {
	s := valid_settings()
	s.LateWindowMinutes = MaxLateWindowMinutes
	if errs := Validate(s); len(errs) != 0 {
		t.Errorf("%d minutes must be accepted, got %v", MaxLateWindowMinutes, errs)
	}
	s.LateWindowMinutes = MaxLateWindowMinutes + 1
	errs := Validate(s)
	if len(errs) == 0 || !strings.Contains(errs[0].Error(), "at most") {
		t.Errorf("want a late window cap error stating the maximum, got %v", errs)
	}
}

func TestValidate_WebhookMissingURL(t *testing.T) {
	s := valid_settings()
	s.Webhooks = []WebhookConfig{{URL: "", Format: FormatJSON}}
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for webhook with no URL")
	}
}

func TestValidate_WebhookBadURL(t *testing.T) {
	s := valid_settings()
	s.Webhooks = []WebhookConfig{{URL: "ftp://bad.example.com", Format: FormatJSON}}
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for webhook with non-http URL")
	}
}

func TestValidate_WebhookNoHost(t *testing.T) {
	for _, raw := range []string{"https://", "https:///path", "http:///hook"} {
		s := valid_settings()
		s.Webhooks = []WebhookConfig{{URL: raw, Format: FormatJSON}}
		errs := Validate(s)
		found := false
		for _, e := range errs {
			if strings.Contains(e.Error(), "no host") {
				found = true
			}
		}
		if !found {
			t.Errorf("%q: expected a no-host error, got %v", raw, errs)
		}
	}
}

func TestValidate_WebhookUnknownFormat(t *testing.T) {
	s := valid_settings()
	s.Webhooks = []WebhookConfig{{URL: "https://example.com/hook", Format: "xml"}}
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for unknown webhook format")
	}
}

func TestValidate_WebhookAllKnownFormats(t *testing.T) {
	for _, f := range []WebhookFormat{FormatJSON, FormatDiscord, FormatSlack, FormatNtfy} {
		s := valid_settings()
		s.Webhooks = []WebhookConfig{{URL: "https://example.com/hook", Format: f}}
		if errs := Validate(s); len(errs) != 0 {
			t.Errorf("format %q: unexpected errors %v", f, errs)
		}
	}
}

func TestValidate_WebhookCalendarIdxOutOfRange(t *testing.T) {
	s := valid_settings()
	s.Webhooks = []WebhookConfig{
		{URL: "https://example.com/hook", Format: FormatJSON, Calendars: []int{5}},
	}
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for out-of-range calendar index in webhook")
	}
}

func TestValidateCalendarURL_NoHost(t *testing.T) {
	err := validate_calendar_url("https:///path")
	if err == nil {
		t.Error("expected error for URL with no host")
	}
}

func TestValidateCalendarURL_Valid(t *testing.T) {
	if err := validate_calendar_url("https://example.com/cal.ics"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := validate_calendar_url("webcal://example.com/cal.ics"); err != nil {
		t.Errorf("unexpected error for webcal: %v", err)
	}
}

func TestResolveLocation(t *testing.T) {
	if ResolveLocation("") != time.Local {
		t.Error("empty name should be the system zone")
	}
	if ResolveLocation("Not/AZone") != time.Local {
		t.Error("unknown name should be the system zone")
	}
	if got := ResolveLocation("Asia/Tokyo").String(); got != "Asia/Tokyo" {
		t.Errorf("Asia/Tokyo = %s", got)
	}
}

func TestValidateAppriseWebhook(t *testing.T) {
	s := DefaultSettings()
	s.Calendars = []CalendarConfig{{URL: "https://example.com/a.ics", ReminderMinutes: []int{5}}}
	s.Webhooks = []WebhookConfig{{URL: "json://example.com/hook", Format: FormatApprise}}
	if errs := Validate(s); len(errs) != 0 {
		t.Fatalf("valid apprise URL rejected: %v", errs)
	}
	s.Webhooks[0].URL = "nosuchscheme://secret"
	errs := Validate(s)
	if len(errs) != 1 || strings.Contains(errs[0].Error(), "secret") {
		t.Fatalf("want one error without the URL, got %v", errs)
	}
}

func TestValidateAppriseURL(t *testing.T) {
	if err := ValidateAppriseURL("  tgram://token/chat  "); err != nil {
		t.Errorf("supported scheme: %v", err)
	}
	for _, raw := range []string{"", "no scheme", "nope-scheme://x"} {
		if err := ValidateAppriseURL(raw); err == nil {
			t.Errorf("ValidateAppriseURL(%q) accepted", raw)
		}
	}
}

// A reminder earlier than four weeks could not fire on time (the engine
// holds 45 days of meetings), and a huge one overflowed its fire time.
func TestValidate_ReminderMinutesUpperBound(t *testing.T) {
	s := valid_settings()
	s.Calendars[0].ReminderMinutes = []int{MaxReminderMinutes}
	if errs := Validate(s); len(errs) != 0 {
		t.Errorf("four weeks: %v, want valid", errs)
	}
	s.Calendars[0].ReminderMinutes = []int{5, MaxReminderMinutes + 1}
	errs := Validate(s)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "at most") {
		t.Errorf("past four weeks: %v, want one error", errs)
	}
}

func TestFeedFetchURL(t *testing.T) {
	cases := map[string]string{
		"webcal://example.com/a.ics":  "https://example.com/a.ics",
		"WEBCALS://example.com/a.ics": "https://example.com/a.ics",
		"https://example.com/a.ics":   "https://example.com/a.ics",
		"http://example.com/a.ics":    "http://example.com/a.ics",
		"webcal:/":                    "webcal:/",
		"":                            "",
	}
	for in, want := range cases {
		if got := FeedFetchURL(in); got != want {
			t.Errorf("FeedFetchURL(%q) = %q, want %q", in, got, want)
		}
	}
}
