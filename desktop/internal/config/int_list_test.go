package config

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

func capture_log(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev_out, prev_flags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(prev_out)
		log.SetFlags(prev_flags)
	})
	return &buf
}

func TestParseIntList_LogsDroppedEntries(t *testing.T) {
	buf := capture_log(t)
	_, s, err := LoadSettingsFromReader(strings.NewReader(
		"OUTLOOK_ALERTS_CALENDAR_URL=https://example.com/cal.ics\n" +
			"OUTLOOK_ALERTS_REMINDER_MINUTES=5,1o\n" +
			"OUTLOOK_ALERTS_WEBHOOK_URL=https://example.com/hook\n" +
			"OUTLOOK_ALERTS_WEBHOOK_CALENDARS=1,x\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Calendars[0].ReminderMinutes; len(got) != 1 || got[0] != 5 {
		t.Errorf("reminder minutes = %v, want [5]", got)
	}
	if got := s.Webhooks[0].Calendars; len(got) != 1 || got[0] != 1 {
		t.Errorf("webhook calendars = %v, want [1]", got)
	}
	out := buf.String()
	for _, want := range []string{
		`OUTLOOK_ALERTS_REMINDER_MINUTES: ignoring "1o"`,
		`OUTLOOK_ALERTS_WEBHOOK_CALENDARS: ignoring "x"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("log %q does not contain %q", out, want)
		}
	}
}

func TestParseIntList_QuietWhenValid(t *testing.T) {
	buf := capture_log(t)
	got := parse_int_list("K", " 15, 5 ,,1 ")
	if len(got) != 3 || got[0] != 15 || got[1] != 5 || got[2] != 1 {
		t.Errorf("parse_int_list = %v", got)
	}
	if buf.Len() != 0 {
		t.Errorf("unexpected log: %q", buf.String())
	}
}
