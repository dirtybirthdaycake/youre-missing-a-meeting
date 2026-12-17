package config

import (
	"strings"
	"testing"
)

func TestOnlyAccepted_RoundTrip(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://cal1.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_URL=https://cal2.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CALENDAR_2_ONLY_ACCEPTED=true\n"
	ef, s, err := LoadSettingsFromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if s.Calendars[0].OnlyAccepted || !s.Calendars[1].OnlyAccepted {
		t.Errorf("only accepted = %v, %v; want off by default and on for calendar 2", s.Calendars[0].OnlyAccepted, s.Calendars[1].OnlyAccepted)
	}
	s.Calendars[0].OnlyAccepted = true
	s.Calendars[1].OnlyAccepted = false
	apply_settings_to_env(ef, s)
	if ef.get("OUTLOOK_ALERTS_CALENDAR_ONLY_ACCEPTED") != "true" || ef.get("OUTLOOK_ALERTS_CALENDAR_2_ONLY_ACCEPTED") != "" {
		t.Error("only accepted is written when on and removed when off")
	}
}
