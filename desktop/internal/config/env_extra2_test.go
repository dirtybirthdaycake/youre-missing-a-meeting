package config

import (
	"bytes"
	"strings"
	"testing"
)

func TestApplySettingsToEnv_MultipleCalendarsAndWebhooks(t *testing.T) {
	ef := NewEnvFile()
	s := DefaultSettings()
	s.Calendars = []CalendarConfig{
		{URL: "https://cal1.example.com/cal.ics", ReminderMinutes: []int{5}},
		{URL: "https://cal2.example.com/cal.ics", ReminderMinutes: []int{10}, Name: "Work"},
	}
	s.Webhooks = []WebhookConfig{
		{URL: "https://hook1.example.com", Format: FormatJSON},
		{URL: "https://hook2.example.com", Format: FormatDiscord},
	}
	apply_settings_to_env(ef, s)

	if ef.get("OUTLOOK_ALERTS_CALENDAR_URL") != "https://cal1.example.com/cal.ics" {
		t.Error("calendar 1 URL not set")
	}
	if ef.get("OUTLOOK_ALERTS_CALENDAR_2_URL") != "https://cal2.example.com/cal.ics" {
		t.Error("calendar 2 URL not set")
	}
	if ef.get("OUTLOOK_ALERTS_WEBHOOK_URL") != "https://hook1.example.com" {
		t.Error("webhook 1 URL not set")
	}
	if ef.get("OUTLOOK_ALERTS_WEBHOOK_2_URL") != "https://hook2.example.com" {
		t.Error("webhook 2 URL not set")
	}
}

func TestApplySettingsToEnv_ClearsOldNumberedEntries(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://cal1.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_REMINDER_MINUTES=5\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_URL=https://old.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_REMINDER_MINUTES=10\n"
	ef, s, _ := LoadSettingsFromReader(strings.NewReader(src))
	// Now shrink to 1 calendar — the _2_ keys should be cleared.
	s.Calendars = s.Calendars[:1]
	apply_settings_to_env(ef, s)

	if ef.get("OUTLOOK_ALERTS_CALENDAR_2_URL") != "" {
		t.Error("calendar 2 URL should have been cleared")
	}
}

func TestApplySettingsToEnv_AuthFields(t *testing.T) {
	ef := NewEnvFile()
	s := DefaultSettings()
	s.Calendars = []CalendarConfig{
		{
			URL:             "https://example.com/cal.ics",
			ReminderMinutes: []int{5},
			BearerToken:     "mytoken",
			Username:        "alice",
			Password:        "secret",
		},
	}
	apply_settings_to_env(ef, s)

	if ef.get("OUTLOOK_ALERTS_CALENDAR_BEARER_TOKEN") != "mytoken" {
		t.Errorf("bearer token not set, got %q", ef.get("OUTLOOK_ALERTS_CALENDAR_BEARER_TOKEN"))
	}
	if ef.get("OUTLOOK_ALERTS_CALENDAR_USERNAME") != "alice" {
		t.Errorf("username not set, got %q", ef.get("OUTLOOK_ALERTS_CALENDAR_USERNAME"))
	}
}

func TestApplySettingsToEnv_WebhookWithHeaders(t *testing.T) {
	ef := NewEnvFile()
	s := DefaultSettings()
	s.Calendars = []CalendarConfig{
		{URL: "https://example.com/cal.ics", ReminderMinutes: []int{5}},
	}
	s.Webhooks = []WebhookConfig{
		{
			URL:     "https://hook.example.com",
			Format:  FormatJSON,
			Headers: map[string]string{"X-Token": "abc"},
		},
	}
	apply_settings_to_env(ef, s)

	headers_val := ef.get("OUTLOOK_ALERTS_WEBHOOK_HEADERS")
	if !strings.Contains(headers_val, "X-Token") {
		t.Errorf("webhook headers not saved, got %q", headers_val)
	}
}

func TestSettingsFromEnv_AuthFields(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_REMINDER_MINUTES=5\n" +
		"OUTLOOK_ALERTS_CALENDAR_BEARER_TOKEN=mytoken\n" +
		"OUTLOOK_ALERTS_CALENDAR_USERNAME=alice\n" +
		"OUTLOOK_ALERTS_CALENDAR_PASSWORD=secret\n"
	ef, _ := parse_env_file(strings.NewReader(src))
	s := SettingsFromEnvFile(ef)
	if len(s.Calendars) != 1 {
		t.Fatal("expected 1 calendar")
	}
	if s.Calendars[0].BearerToken != "mytoken" {
		t.Errorf("BearerToken = %q", s.Calendars[0].BearerToken)
	}
	if s.Calendars[0].Username != "alice" {
		t.Errorf("Username = %q", s.Calendars[0].Username)
	}
}

func TestParseFormat_AllValues(t *testing.T) {
	cases := []struct {
		in   string
		want WebhookFormat
	}{
		{"discord", FormatDiscord},
		{"slack", FormatSlack},
		{"ntfy", FormatNtfy},
		{"NTFY", FormatNtfy},
		{"json", FormatJSON},
		{"unknown", FormatJSON},
		{"", FormatJSON},
	}
	for _, c := range cases {
		got := parse_format(c.in)
		if got != c.want {
			t.Errorf("parse_format(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSettingsFromEnv_DailyAgenda(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_REMINDER_MINUTES=5\n" +
		"OUTLOOK_ALERTS_DAILY_AGENDA=true\n" +
		"OUTLOOK_ALERTS_DAILY_AGENDA_TIME=8:30\n"
	ef, _ := parse_env_file(strings.NewReader(src))
	s := SettingsFromEnvFile(ef)
	if !s.DailyAgendaEnabled {
		t.Error("DailyAgendaEnabled should be true")
	}
	if s.DailyAgendaTime != "8:30" {
		t.Errorf("DailyAgendaTime = %q", s.DailyAgendaTime)
	}
}

func TestValidate_MultipleErrors(t *testing.T) {
	s := Settings{
		CheckIntervalSeconds: 5,
		LateWindowMinutes:    -1,
		Calendars: []CalendarConfig{
			{URL: "bad-url", ReminderMinutes: []int{-5}},
		},
	}
	errs := Validate(s)
	if len(errs) < 3 {
		t.Errorf("expected at least 3 errors, got %d: %v", len(errs), errs)
	}
}

func TestCalendarLabel_Second(t *testing.T) {
	if calendar_label(1) != "calendar 2" {
		t.Errorf("calendar_label(1) = %q", calendar_label(1))
	}
}

func TestWebhookLabel_Second(t *testing.T) {
	if webhook_label(1) != "webhook 2" {
		t.Errorf("webhook_label(1) = %q", webhook_label(1))
	}
}

// Values containing quotes and backslashes must survive a save/load cycle.
func TestEnvQuoting_RoundTrip(t *testing.T) {
	for _, value := range []string{
		`plain`,
		`has space`,
		`say "hi"`,
		`C:\Users\me\cal dir`,
		`trailing\`,
		`mixed \" already`,
		`p@ss#word`,
	} {
		ef := NewEnvFile()
		ef.set("KEY", value)
		var buf bytes.Buffer
		if err := ef.write_to(&buf); err != nil {
			t.Fatal(err)
		}
		back, err := parse_env_file(&buf)
		if err != nil {
			t.Fatal(err)
		}
		if got := back.get("KEY"); got != value {
			t.Errorf("round trip of %q gave %q", value, got)
		}
	}
}

// Regression: an ntfy webhook used to be read back as plain JSON and was
// rejected by Validate, so it could never be saved and kept.
func TestNtfyFormat_LoadsAndValidates(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_WEBHOOK_URL=https://ntfy.sh/my-topic\n" +
		"OUTLOOK_ALERTS_WEBHOOK_FORMAT=ntfy\n"
	_, s, err := LoadSettingsFromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Webhooks) != 1 || s.Webhooks[0].Format != FormatNtfy {
		t.Fatalf("ntfy format not preserved: %+v", s.Webhooks)
	}
	if errs := Validate(s); len(errs) != 0 {
		t.Errorf("ntfy webhook should validate, got %v", errs)
	}
}

func TestEnvFile_HasSettings(t *testing.T) {
	for body, want := range map[string]bool{
		"":                                   false,
		"# OUTLOOK_ALERTS_CALENDAR_URL=x\n":  false,
		"notes\nAPI_KEY=1\n":                 false,
		"OUTLOOK_ALERTS_CHECK_INTERVAL=60\n": true,
	} {
		ef, _, err := LoadSettingsFromReader(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if got := ef.HasSettings(); got != want {
			t.Errorf("%q: HasSettings = %v, want %v", body, got, want)
		}
	}
}
