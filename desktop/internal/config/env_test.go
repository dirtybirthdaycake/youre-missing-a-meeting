package config

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleEnv = `# My calendar service
OUTLOOK_ALERTS_CALENDAR_URL=webcal://example.com/cal.ics
OUTLOOK_ALERTS_REMINDER_MINUTES=15,5,1
OUTLOOK_ALERTS_SKIP_FREE=true
OUTLOOK_ALERTS_SKIP_ALL_DAY=false

# Webhook
OUTLOOK_ALERTS_WEBHOOK_URL=https://discord.com/api/webhooks/123/abc
OUTLOOK_ALERTS_WEBHOOK_FORMAT=discord

OUTLOOK_ALERTS_TIMEZONE=America/New_York
OUTLOOK_ALERTS_CHECK_INTERVAL=60
OUTLOOK_ALERTS_LATE_WINDOW_MINUTES=10
OUTLOOK_ALERTS_DESKTOP_NOTIFICATIONS=true
OUTLOOK_ALERTS_START_AT_LOGIN=false
`

func TestParseEnvPreservesComments(t *testing.T) {
	ef, err := parse_env_file(strings.NewReader(sampleEnv))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err = ef.write_to(&buf); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.Contains(got, "# My calendar service") {
		t.Error("comment was lost")
	}
	if !strings.Contains(got, "# Webhook") {
		t.Error("second comment was lost")
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	ef, err := parse_env_file(strings.NewReader(sampleEnv))
	if err != nil {
		t.Fatal(err)
	}
	s := SettingsFromEnvFile(ef)

	if len(s.Calendars) != 1 {
		t.Fatalf("want 1 calendar, got %d", len(s.Calendars))
	}
	if s.Calendars[0].URL != "webcal://example.com/cal.ics" {
		t.Errorf("calendar URL = %q", s.Calendars[0].URL)
	}
	if want := []int{15, 5, 1}; !intSliceEq(s.Calendars[0].ReminderMinutes, want) {
		t.Errorf("reminder minutes = %v, want %v", s.Calendars[0].ReminderMinutes, want)
	}
	if !s.Calendars[0].SkipFree {
		t.Error("SkipFree should be true")
	}
	if s.Calendars[0].SkipAllDay {
		t.Error("SkipAllDay should be false")
	}
	if s.Webhooks[0].Format != FormatDiscord {
		t.Errorf("webhook format = %q, want discord", s.Webhooks[0].Format)
	}
	if s.Timezone != "America/New_York" {
		t.Errorf("timezone = %q", s.Timezone)
	}
}

func TestSaveAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")

	ef, err := parse_env_file(strings.NewReader(sampleEnv))
	if err != nil {
		t.Fatal(err)
	}
	ef.set("OUTLOOK_ALERTS_TIMEZONE", "Europe/London")
	if err = ef.save_atomic(path); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Europe/London") {
		t.Error("updated value not found in saved file")
	}
	if !strings.Contains(string(data), "# My calendar service") {
		t.Error("comment lost after save")
	}
}

func TestMultipleCalendars(t *testing.T) {
	src := `OUTLOOK_ALERTS_CALENDAR_URL=webcal://a.example.com/cal.ics
OUTLOOK_ALERTS_REMINDER_MINUTES=5
OUTLOOK_ALERTS_CALENDAR_2_URL=webcal://b.example.com/cal.ics
OUTLOOK_ALERTS_CALENDAR_2_REMINDER_MINUTES=10
`
	ef, _ := parse_env_file(strings.NewReader(src))
	s := SettingsFromEnvFile(ef)
	if len(s.Calendars) != 2 {
		t.Fatalf("want 2 calendars, got %d", len(s.Calendars))
	}
	if s.Calendars[1].URL != "webcal://b.example.com/cal.ics" {
		t.Errorf("calendar 2 URL = %q", s.Calendars[1].URL)
	}
}

func intSliceEq(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestMyEmailRoundTrip(t *testing.T) {
	s := DefaultSettings()
	s.Calendars = []CalendarConfig{
		{URL: "https://a/cal.ics", ReminderMinutes: []int{5}, MyEmail: "me@example.com"},
		{URL: "https://b/cal.ics", ReminderMinutes: []int{5}, MyEmail: "sam@example.com"},
		{URL: "https://c/cal.ics", ReminderMinutes: []int{5}},
	}
	var buf bytes.Buffer
	if err := SaveSettingsToWriter(NewEnvFile(), s, &buf); err != nil {
		t.Fatal(err)
	}
	text := buf.String()
	for _, want := range []string{
		"OUTLOOK_ALERTS_CALENDAR_MY_EMAIL=me@example.com",
		"OUTLOOK_ALERTS_CALENDAR_2_MY_EMAIL=sam@example.com",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("saved file lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "CALENDAR_3_MY_EMAIL") {
		t.Errorf("unset options must not add lines:\n%s", text)
	}
	_, got, err := LoadSettingsFromReader(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	if got.Calendars[0].MyEmail != "me@example.com" {
		t.Errorf("calendar 1 = %+v", got.Calendars[0])
	}
	if got.Calendars[1].MyEmail != "sam@example.com" {
		t.Errorf("calendar 2 = %+v", got.Calendars[1])
	}
	if got.Calendars[2].MyEmail != "" {
		t.Errorf("calendar 3 = %+v", got.Calendars[2])
	}
}
