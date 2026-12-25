package calendar

import (
	"testing"
	"time"

	ics "github.com/arran4/golang-ical"
)

// parse_dt with nil property must return an error.
func TestParseDT_Nil(t *testing.T) {
	_, _, err := parse_dt(nil, nil, nil)
	if err == nil {
		t.Error("expected error for nil property")
	}
}

// parse_dt with a floating time (no Z, no TZID) is treated as UTC.
func TestParseDT_FloatingTime(t *testing.T) {
	prop := &ics.IANAProperty{
		BaseProperty: ics.BaseProperty{
			IANAToken:      "DTSTART",
			Value:          "20260601T100000",
			ICalParameters: map[string][]string{},
		},
	}
	got, all_day, err := parse_dt(prop, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if all_day {
		t.Error("floating datetime should not be all-day")
	}
	if got.Hour() != 10 {
		t.Errorf("hour = %d, want 10 (floating treated as UTC)", got.Hour())
	}
}

// An event with no UID and no SUMMARY gets a synthetic "noid-unknown" UID.
func TestParseVEvent_NoUIDNoSummary(t *testing.T) {
	raw := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"DTSTART:20260601T100000Z\r\n" +
		"DTEND:20260601T110000Z\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	meetings, err := Parse([]byte(raw), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(meetings) == 0 {
		t.Fatal("expected at least one meeting")
	}
	if meetings[0].UID != "noid-unknown" {
		t.Errorf("UID = %q, want noid-unknown", meetings[0].UID)
	}
}

// An event with an invalid DTSTART is skipped (error path in parse_vevent).
func TestParseVEvent_BadDTSTART(t *testing.T) {
	raw := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:baddt@test\r\n" +
		"SUMMARY:Bad DT\r\n" +
		"DTSTART:NOTADATE\r\n" +
		"DTEND:20260601T110000Z\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	meetings, _ := Parse([]byte(raw), 0)
	for _, m := range meetings {
		if m.UID == "baddt@test" {
			t.Error("event with bad DTSTART should be skipped")
		}
	}
}

// An event with an invalid DTEND falls back to Start == End.
func TestParseVEvent_BadDTEND(t *testing.T) {
	raw := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:badend@test\r\n" +
		"SUMMARY:Bad End\r\n" +
		"DTSTART:20260601T100000Z\r\n" +
		"DTEND:NOTADATE\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	meetings, err := Parse([]byte(raw), 0)
	if err != nil || len(meetings) == 0 {
		t.Fatal("parse failed")
	}
	m := meetings[0]
	if !m.End.Equal(m.Start) {
		t.Errorf("bad DTEND should fall back to Start; start=%v end=%v", m.Start, m.End)
	}
}

// EXDATE paths: a recurring event with one occurrence excluded.
func TestParseVEvent_ExDate(t *testing.T) {
	start := time.Now().UTC().Truncate(time.Second).Add(24 * time.Hour)
	start_str := start.Format("20060102T150405Z")
	end_str := start.Add(time.Hour).Format("20060102T150405Z")

	raw := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:exdate@test\r\n" +
		"SUMMARY:ExDate Meeting\r\n" +
		"DTSTART:" + start_str + "\r\n" +
		"DTEND:" + end_str + "\r\n" +
		"RRULE:FREQ=WEEKLY;COUNT=3\r\n" +
		"EXDATE:" + start_str + "\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"

	meetings, err := Parse([]byte(raw), 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range meetings {
		if m.Start.Equal(start) {
			t.Error("excluded date should not appear in expanded meetings")
		}
	}
}

// SEQUENCE property is parsed and stored on the meeting.
func TestParseVEvent_Sequence(t *testing.T) {
	raw := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:seq@test\r\n" +
		"SUMMARY:Sequence Test\r\n" +
		"DTSTART:20260601T100000Z\r\n" +
		"DTEND:20260601T110000Z\r\n" +
		"SEQUENCE:3\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	meetings, err := Parse([]byte(raw), 0)
	if err != nil || len(meetings) == 0 {
		t.Fatal("parse failed")
	}
	if meetings[0].Sequence != 3 {
		t.Errorf("Sequence = %d, want 3", meetings[0].Sequence)
	}
}
