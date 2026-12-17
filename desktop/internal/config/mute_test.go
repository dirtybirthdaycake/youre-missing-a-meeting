package config

import (
	"strings"
	"testing"
)

func TestMuted_LoadsFromEnv(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://cal1.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_MUTED=true\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_URL=https://cal2.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_3_URL=https://cal3.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_3_MUTED=true\n"
	_, s, err := LoadSettingsFromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	want := []bool{true, false, true}
	if len(s.Calendars) != len(want) {
		t.Fatalf("got %d calendars, want %d", len(s.Calendars), len(want))
	}
	for i, w := range want {
		if s.Calendars[i].Muted != w {
			t.Errorf("calendar %d Muted = %v, want %v", i+1, s.Calendars[i].Muted, w)
		}
	}
}

func TestMuted_RoundTrips(t *testing.T) {
	ef := NewEnvFile()
	s := DefaultSettings()
	s.Calendars = []CalendarConfig{
		{URL: "https://cal1.example.com/cal.ics", ReminderMinutes: []int{5}},
		{URL: "https://cal2.example.com/cal.ics", ReminderMinutes: []int{5}, Muted: true},
	}
	apply_settings_to_env(ef, s)

	if got := ef.get("OUTLOOK_ALERTS_CALENDAR_2_MUTED"); got != "true" {
		t.Errorf("calendar 2 MUTED = %q, want true", got)
	}
	if got := ef.get("OUTLOOK_ALERTS_CALENDAR_MUTED"); parse_bool(got) {
		t.Errorf("calendar 1 MUTED = %q, want false", got)
	}

	loaded := SettingsFromEnvFile(ef)
	if loaded.Calendars[0].Muted || !loaded.Calendars[1].Muted {
		t.Errorf("round trip lost mute: %+v", loaded.Calendars)
	}
}

func TestMuted_UnmuteWritesFalse(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://cal1.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_MUTED=true\n"
	ef, s, err := LoadSettingsFromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	s.Calendars[0].Muted = false
	apply_settings_to_env(ef, s)
	if got := ef.get("OUTLOOK_ALERTS_CALENDAR_MUTED"); parse_bool(got) {
		t.Errorf("MUTED = %q after unmute, want false", got)
	}
}

func TestMuted_RemovedCalendarClearsKey(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://cal1.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_URL=https://cal2.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_MUTED=true\n"
	ef, s, err := LoadSettingsFromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	s.Calendars = s.Calendars[:1]
	apply_settings_to_env(ef, s)
	if got := ef.get("OUTLOOK_ALERTS_CALENDAR_2_MUTED"); got != "" {
		t.Errorf("removed calendar's MUTED should be cleared, got %q", got)
	}
}
