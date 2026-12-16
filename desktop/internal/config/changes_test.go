package config

import (
	"strings"
	"testing"
)

func TestChangeAlertSettings_Defaults(t *testing.T) {
	_, s, err := LoadSettingsFromReader(strings.NewReader("OUTLOOK_ALERTS_CALENDAR_URL=https://cal1.example.com/cal.ics\n"))
	if err != nil {
		t.Fatal(err)
	}
	if s.ChangeWindowHours != DefaultChangeWindowHours || s.ChangeAlertDetails || s.Calendars[0].NoChangeAlerts {
		t.Errorf("defaults = window %d, details %v, calendar off %v", s.ChangeWindowHours, s.ChangeAlertDetails, s.Calendars[0].NoChangeAlerts)
	}
}

func TestChangeAlertSettings_RoundTrip(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://cal1.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_CHANGE_ALERTS=false\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_URL=https://cal2.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_CHANGE_ALERTS=true\n" +
		"OUTLOOK_ALERTS_CHANGE_WINDOW_HOURS=48\n" +
		"OUTLOOK_ALERTS_CHANGE_ALERT_DETAILS=true\n"
	ef, s, err := LoadSettingsFromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if !s.Calendars[0].NoChangeAlerts || s.Calendars[1].NoChangeAlerts {
		t.Errorf("per-calendar toggles = %v, %v", s.Calendars[0].NoChangeAlerts, s.Calendars[1].NoChangeAlerts)
	}
	if s.ChangeWindowHours != 48 || !s.ChangeAlertDetails {
		t.Errorf("window %d, details %v", s.ChangeWindowHours, s.ChangeAlertDetails)
	}

	apply_settings_to_env(ef, s)
	if ef.get("OUTLOOK_ALERTS_CALENDAR_2_CHANGE_ALERTS") != "" {
		t.Error("the default (on) should not leave a key behind")
	}
	again := SettingsFromEnvFile(ef)
	if !again.Calendars[0].NoChangeAlerts || again.ChangeWindowHours != 48 || !again.ChangeAlertDetails {
		t.Errorf("round trip lost change settings: %+v", again)
	}

	s.ChangeWindowHours = DefaultChangeWindowHours
	apply_settings_to_env(ef, s)
	if ef.get("OUTLOOK_ALERTS_CHANGE_WINDOW_HOURS") != "" {
		t.Error("the default window should not leave a key behind")
	}
}

func TestChangeAlertSettings_BadWindowIgnored(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://cal1.example.com/cal.ics\nOUTLOOK_ALERTS_CHANGE_WINDOW_HOURS=-3\n"
	_, s, _ := LoadSettingsFromReader(strings.NewReader(src))
	if s.ChangeWindowHours != DefaultChangeWindowHours {
		t.Errorf("window = %d, want default", s.ChangeWindowHours)
	}
}
