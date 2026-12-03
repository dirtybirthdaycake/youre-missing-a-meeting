package calendar

import (
	"strings"
	"testing"
	"time"
)

func TestParseCustomTimezoneFromVTimezone(t *testing.T) {
	data := loadTestdata(t, "custom_tz.ics")
	meetings, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(meetings) != 2 {
		t.Fatalf("want 2 meetings, got %d", len(meetings))
	}
	// 10:00 at +0100 in winter, 10:00 at +0200 in summer.
	want := map[string]time.Time{
		"Winter Meeting": time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
		"Summer Meeting": time.Date(2024, 7, 15, 8, 0, 0, 0, time.UTC),
	}
	for _, m := range meetings {
		w, ok := want[m.Summary]
		if !ok {
			t.Fatalf("unexpected meeting %q", m.Summary)
		}
		if !m.Start.Equal(w) {
			t.Errorf("%s: start %v, want %v", m.Summary, m.Start.UTC(), w)
		}
		if got := m.End.Sub(m.Start); got != time.Hour {
			t.Errorf("%s: duration %v, want 1h", m.Summary, got)
		}
	}
}

// vtz_feed wraps VTIMEZONE observances and one event at the given local time.
func vtz_feed(tzid, observances, local string) []byte {
	return []byte(strings.Join([]string{
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:-//test//EN",
		"BEGIN:VTIMEZONE",
		"TZID:" + tzid,
		observances,
		"END:VTIMEZONE",
		"BEGIN:VEVENT",
		"UID:e1@test",
		"SUMMARY:E",
		`DTSTART;TZID="` + tzid + `":` + local,
		`DTEND;TZID="` + tzid + `":` + local,
		"END:VEVENT",
		"END:VCALENDAR",
		"",
	}, "\r\n"))
}

func parse_one_start(t *testing.T, data []byte) time.Time {
	t.Helper()
	meetings, err := ParseIn(data, 0, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if len(meetings) != 1 {
		t.Fatalf("want 1 meeting, got %d", len(meetings))
	}
	return meetings[0].Start
}

func TestVTimezoneVariants(t *testing.T) {
	southern := strings.Join([]string{
		// Sydney-like: DST from the first Sunday of October to the first
		// Sunday of April.
		"BEGIN:STANDARD",
		"DTSTART:16010101T030000",
		"TZOFFSETFROM:+1100",
		"TZOFFSETTO:+1000",
		"RRULE:FREQ=YEARLY;BYDAY=1SU;BYMONTH=4",
		"END:STANDARD",
		"BEGIN:DAYLIGHT",
		"DTSTART:16010101T020000",
		"TZOFFSETFROM:+1000",
		"TZOFFSETTO:+1100",
		"RRULE:FREQ=YEARLY;BYDAY=1SU;BYMONTH=10",
		"END:DAYLIGHT",
	}, "\r\n")
	monthday := strings.Join([]string{
		// US-style rules written with BYMONTHDAY, as some CalDAV servers do.
		"BEGIN:STANDARD",
		"DTSTART:19701101T020000",
		"TZOFFSETFROM:-0400",
		"TZOFFSETTO:-0500",
		"RRULE:FREQ=YEARLY;BYMONTH=11;BYMONTHDAY=1,2,3,4,5,6,7;BYDAY=SU",
		"END:STANDARD",
		"BEGIN:DAYLIGHT",
		"DTSTART:19700308T020000",
		"TZOFFSETFROM:-0500",
		"TZOFFSETTO:-0400",
		"RRULE:FREQ=YEARLY;BYMONTH=3;BYMONTHDAY=8,9,10,11,12,13,14;BYDAY=SU",
		"END:DAYLIGHT",
	}, "\r\n")
	fixed := strings.Join([]string{
		"BEGIN:STANDARD",
		"DTSTART:16010101T000000",
		"TZOFFSETFROM:+0530",
		"TZOFFSETTO:+0530",
		"END:STANDARD",
	}, "\r\n")
	abolished := strings.Join([]string{
		// DST rules that ended, then a later fixed standard offset.
		"BEGIN:STANDARD",
		"DTSTART:19701025T030000",
		"TZOFFSETFROM:+0400",
		"TZOFFSETTO:+0300",
		"RRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU;UNTIL=20101031T000000Z",
		"END:STANDARD",
		"BEGIN:DAYLIGHT",
		"DTSTART:19700329T020000",
		"TZOFFSETFROM:+0300",
		"TZOFFSETTO:+0400",
		"RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=-1SU;UNTIL=20100328T000000Z",
		"END:DAYLIGHT",
		"BEGIN:STANDARD",
		"DTSTART:20141026T020000",
		"TZOFFSETFROM:+0400",
		"TZOFFSETTO:+0300",
		"END:STANDARD",
	}, "\r\n")
	daylight_only := strings.Join([]string{
		"BEGIN:DAYLIGHT",
		"DTSTART:16010101T000000",
		"TZOFFSETFROM:-0300",
		"TZOFFSETTO:-0300",
		"END:DAYLIGHT",
	}, "\r\n")

	tests := []struct {
		name  string
		obs   string
		local string
		want  time.Time
	}{
		{"southern summer", southern, "20240115T100000", time.Date(2024, 1, 14, 23, 0, 0, 0, time.UTC)},
		{"southern winter", southern, "20240715T100000", time.Date(2024, 7, 15, 0, 0, 0, 0, time.UTC)},
		{"monthday winter", monthday, "20240301T100000", time.Date(2024, 3, 1, 15, 0, 0, 0, time.UTC)},
		{"monthday summer", monthday, "20240311T100000", time.Date(2024, 3, 11, 14, 0, 0, 0, time.UTC)},
		{"fixed", fixed, "20240715T100000", time.Date(2024, 7, 15, 4, 30, 0, 0, time.UTC)},
		{"abolished dst", abolished, "20240715T100000", time.Date(2024, 7, 15, 7, 0, 0, 0, time.UTC)},
		{"daylight only", daylight_only, "20240715T100000", time.Date(2024, 7, 15, 13, 0, 0, 0, time.UTC)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parse_one_start(t, vtz_feed("My Custom Zone", tc.obs, tc.local))
			if !got.Equal(tc.want) {
				t.Errorf("start %v, want %v", got.UTC(), tc.want)
			}
		})
	}
}

// A VTIMEZONE does not override an IANA or Windows TZID of the same name.
func TestVTimezoneDoesNotOverrideKnownNames(t *testing.T) {
	bogus := strings.Join([]string{
		"BEGIN:STANDARD",
		"DTSTART:16010101T000000",
		"TZOFFSETFROM:+0900",
		"TZOFFSETTO:+0900",
		"END:STANDARD",
	}, "\r\n")
	got := parse_one_start(t, vtz_feed("Europe/Berlin", bogus, "20240715T100000"))
	if want := time.Date(2024, 7, 15, 8, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("IANA: start %v, want %v", got.UTC(), want)
	}
	got = parse_one_start(t, vtz_feed("W. Europe Standard Time", bogus, "20240115T100000"))
	if want := time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("Windows: start %v, want %v", got.UTC(), want)
	}
}

// Unreadable VTIMEZONE blocks leave the TZID on the UTC fallback.
func TestVTimezoneUnreadable(t *testing.T) {
	for _, obs := range []string{
		"",
		"BEGIN:STANDARD\r\nDTSTART:bad\r\nTZOFFSETTO:+0100\r\nEND:STANDARD",
		"BEGIN:STANDARD\r\nDTSTART:16010101T000000\r\nEND:STANDARD",
		"BEGIN:STANDARD\r\nDTSTART:16010101T000000\r\nTZOFFSETTO:0100\r\nEND:STANDARD",
	} {
		got := parse_one_start(t, vtz_feed("Odd Zone", obs, "20240715T100000"))
		if want := time.Date(2024, 7, 15, 10, 0, 0, 0, time.UTC); !got.Equal(want) {
			t.Errorf("%q: start %v, want %v", obs, got.UTC(), want)
		}
	}
}

func TestParseUTCOffset(t *testing.T) {
	tests := []struct {
		in   string
		want int
		ok   bool
	}{
		{"+0100", 3600, true},
		{"-0530", -(5*3600 + 30*60), true},
		{"+013015", 3600 + 30*60 + 15, true},
		{"0100", 0, false},
		{"+01", 0, false},
		{"+01x0", 0, false},
	}
	for _, tc := range tests {
		got, ok := parse_utc_offset(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("parse_utc_offset(%q) = %d, %v; want %d, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestPosixRule(t *testing.T) {
	start := time.Date(1601, 1, 1, 2, 0, 0, 0, time.UTC)
	tests := []struct {
		rrule string
		want  string
		ok    bool
	}{
		{"FREQ=YEARLY;BYDAY=2SU;BYMONTH=3", "M3.2.0/2:00:00", true},
		{"FREQ=YEARLY;BYDAY=-1SU;BYMONTH=10", "M10.5.0/2:00:00", true},
		{"FREQ=YEARLY;BYDAY=+5FR;BYMONTH=10", "M10.5.5/2:00:00", true},
		{"FREQ=YEARLY;BYMONTH=4;BYMONTHDAY=15,16,17,18,19,20,21;BYDAY=SA", "M4.3.6/2:00:00", true},
		{"", "", false},
		{"FREQ=MONTHLY;BYDAY=2SU;BYMONTH=3", "", false},
		{"FREQ=YEARLY;INTERVAL=2;BYDAY=2SU;BYMONTH=3", "", false},
		{"FREQ=YEARLY;BYDAY=2SU;BYMONTH=13", "", false},
		{"FREQ=YEARLY;BYDAY=2XX;BYMONTH=3", "", false},
		{"FREQ=YEARLY;BYDAY=S;BYMONTH=3", "", false},
		{"FREQ=YEARLY;BYDAY=-2SU;BYMONTH=3", "", false},
		{"FREQ=YEARLY;BYDAY=xSU;BYMONTH=3", "", false},
		{"FREQ=YEARLY;BYDAY=SU;BYMONTH=3", "", false},
		{"FREQ=YEARLY;BYDAY=SU;BYMONTH=3;BYMONTHDAY=x,1,2,3,4,5,6", "", false},
		{"FREQ=YEARLY;BYDAY=SU;BYMONTH=3;BYMONTHDAY=2,3,4,5,6,7,8", "", false},
		{"FREQ=YEARLY;BYDAY=2SU;BYMONTH=3;COUNT=3;junk", "", false},
	}
	for _, tc := range tests {
		got, ok := posix_rule(&observance{start: start, rrule: tc.rrule})
		if got != tc.want || ok != tc.ok {
			t.Errorf("posix_rule(%q) = %q, %v; want %q, %v", tc.rrule, got, ok, tc.want, tc.ok)
		}
	}
}

func TestOffsetNames(t *testing.T) {
	if got := offset_name(-(3*3600 + 30*60)); got != "-0330" {
		t.Errorf("offset_name = %q", got)
	}
	if got := offset_name(3600 + 15); got != "+010015" {
		t.Errorf("offset_name = %q", got)
	}
	if got := posix_offset(-(3*3600 + 30*60)); got != "3:30:00" {
		t.Errorf("posix_offset = %q", got)
	}
	if got := posix_offset(3600); got != "-1:00:00" {
		t.Errorf("posix_offset = %q", got)
	}
}
