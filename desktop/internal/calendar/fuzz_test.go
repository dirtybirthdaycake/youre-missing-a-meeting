package calendar

import (
	"net/url"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

// The fuzz targets in this file use nothing from the package's other test
// files: ClusterFuzzLite builds each one with the package's own code alone.

// fuzz_from is the start of the window the targets expand, a fixed now.
var fuzz_from = time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)

// fuzz_slow is the most one input may take. The bounded expansion costs
// about half a second for the worst rules (security-audit notes); the race
// detector makes that ten times slower or more, and a shared CI runner
// slower again (a seed took 16.5 s there under -race), so the bound is
// wider in a race build.
var fuzz_slow = slow_bound(15*time.Second, 4)

// slow_bound is base, times race_factor in a binary built with -race.
func slow_bound(base time.Duration, race_factor int) time.Duration {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return base
	}
	for _, s := range info.Settings {
		if s.Key == "-race" && s.Value == "true" {
			return base * time.Duration(race_factor)
		}
	}
	return base
}

// Any feed parses, or fails, without a panic and in bounded time: a feed is
// written by whoever can put an event in the calendar.
func FuzzParseWindow(f *testing.F) {
	event := func(lines ...string) string {
		return "BEGIN:VEVENT\r\nUID:u\r\nSUMMARY:s\r\n" + strings.Join(lines, "\r\n") + "\r\nEND:VEVENT\r\n"
	}
	feed := func(events ...string) []byte {
		return []byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//fuzz//EN\r\n" + strings.Join(events, "") + "END:VCALENDAR\r\n")
	}
	f.Add(feed(event("DTSTART:20261210T090000Z", "DTEND:20261210T100000Z", "LOCATION:https://meet.example/x")))
	f.Add(feed(event("DTSTART;TZID=America/New_York:20261210T090000", "DURATION:P1DT2H30M", "RRULE:FREQ=WEEKLY;BYDAY=MO,WE;COUNT=10", "EXDATE;TZID=America/New_York:20261216T090000")))
	f.Add(feed(event("DTSTART;VALUE=DATE:20261210", "DTEND;VALUE=DATE:20261211", "RRULE:FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=29")))
	f.Add(feed(event("DTSTART:20261210T000000Z", "DTEND:20261210T003000Z", "RRULE:FREQ=HOURLY;INTERVAL=2;BYHOUR=1")))
	f.Add(feed(event("DTSTART:20261210T000000Z", "RRULE:FREQ=SECONDLY;BYMONTH=2;BYMONTHDAY=30"), event("RECURRENCE-ID:20261211T000000Z", "DTSTART:20261211T050000Z")))
	f.Add([]byte("BEGIN:VCALENDAR\r\nBEGIN:VTIMEZONE\r\nTZID:Custom\r\nBEGIN:STANDARD\r\nDTSTART:19700101T000000\r\nTZOFFSETFROM:+0100\r\nTZOFFSETTO:+0000\r\nEND:STANDARD\r\nEND:VTIMEZONE\r\nEND:VCALENDAR\r\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		began := time.Now()
		meetings, err := ParseWindow(data, 0, time.UTC, fuzz_from, fuzz_from.Add(45*24*time.Hour))
		if took := time.Since(began); took > fuzz_slow {
			t.Fatalf("parse took %v", took)
		}
		if err == nil && len(meetings) > max_expanded+strings.Count(string(data), "BEGIN:VEVENT") {
			t.Fatalf("%d meetings from %d events", len(meetings), strings.Count(string(data), "BEGIN:VEVENT"))
		}
	})
}

// Any RRULE, from any start, expands without a panic and in bounded time,
// to occurrences inside the window or to the first occurrence alone.
func FuzzExpandRule(f *testing.F) {
	for _, rule := range []string{
		"FREQ=DAILY", "FREQ=WEEKLY;BYDAY=MO,WE,FR;UNTIL=20270101", "FREQ=MONTHLY;BYDAY=-1FR;BYSETPOS=1",
		"FREQ=YEARLY;BYWEEKNO=53;BYDAY=TH", "FREQ=HOURLY;INTERVAL=7;BYHOUR=1,8", "FREQ=MINUTELY;INTERVAL=2;BYMINUTE=1",
		"FREQ=SECONDLY;BYHOUR=0;BYMINUTE=0;BYSECOND=0;COUNT=99999999", "FREQ=MONTHLY;INTERVAL=9000000000000000000",
		"FREQ=DAILY;BYSETPOS=2", "FREQ=HOURLY;BYMONTH=2;BYMONTHDAY=30;BYHOUR=23",
	} {
		f.Add(rule, int64(946684800), int64(3600))
	}
	f.Fuzz(func(t *testing.T, rule string, start_unix, length int64) {
		start := time.Unix(start_unix%(400*365*24*3600), 0).UTC()
		end := start.Add(time.Duration(length%(30*24*3600)) * time.Second)
		master := raw_event{uid: "fuzz", rrule: rule, start: start, end: end}
		until := fuzz_from.Add(45 * 24 * time.Hour)
		began := time.Now()
		out, err := expand_master(master, fuzz_from, until, new_expansion_budget())
		if took := time.Since(began); took > fuzz_slow {
			t.Fatalf("%q from %v took %v", rule, start, took)
		}
		if err != nil {
			return
		}
		if len(out) > max_series_occurrences+1 {
			t.Fatalf("%q: %d occurrences", rule, len(out))
		}
		if len(out) == 1 && out[0].rrule != "" {
			return // read as its first occurrence alone
		}
		for _, occ := range out {
			if occ.start.Before(fuzz_from) || occ.start.After(until) {
				t.Fatalf("%q: occurrence at %v is outside the window", rule, occ.start)
			}
		}
	})
}

// A join link is taken from an invitation's text only when it is an http
// or https URL, and only as text that was in the invitation.
func FuzzExtractConferenceURL(f *testing.F) {
	for _, seed := range []string{
		"Join: <https://teams.microsoft.com/l/meetup-join/abc>", "https://zoom.us/j/1?pwd=x, or https://other.example",
		"javascript:alert(1) file:///etc/passwd", "(https://meet.google.com/abc-defg-hij)", "\x00https://\xff",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, text string) {
		got := extract_conference_url(text)
		if got == "" {
			return
		}
		if !strings.Contains(text, got) {
			t.Fatalf("%q is not in the text", got)
		}
		u, err := url.ParseRequestURI(got)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			t.Fatalf("%q is not an http(s) URL", got)
		}
	})
}

// A DURATION reads without a panic, as a length no feed can overflow.
func FuzzICSDuration(f *testing.F) {
	for _, seed := range []string{"P1DT2H30M", "PT15M", "-PT15M", "+P1D", "P2W", "PT", "P99999999999999999999D", "P1D1D"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		days, clock := ics_duration(s)
		if days < 0 || clock < 0 {
			t.Fatalf("%q: %d days %v", s, days, clock)
		}
	})
}
