package calendar

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/teambition/rrule-go"
)

// within fails the test when f has not returned after limit. Without the
// expansion limits these inputs never return, so the check must not wait on
// them forever.
func within(t *testing.T, limit time.Duration, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(limit):
		t.Fatalf("still running after %v", limit)
	}
}

// one_series is a feed holding one recurring event.
func one_series(uid, rule, start, end string) string {
	return "BEGIN:VEVENT\r\nUID:" + uid + "\r\nSUMMARY:" + uid + "\r\nDTSTART:" + start +
		"\r\nDTEND:" + end + "\r\nRRULE:" + rule + "\r\nEND:VEVENT\r\n"
}

func feed_of(events ...string) []byte {
	return []byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//test//EN\r\n" + strings.Join(events, "") + "END:VCALENDAR\r\n")
}

// A rule that can never reach an allowed time of day made rrule-go loop
// forever, so the parse, and with it every reminder of every calendar,
// never finished. Such a rule is now read as its first occurrence.
func TestParseWindow_UnreachableTimeOfDayDoesNotHang(t *testing.T) {
	from := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	until := from.Add(45 * 24 * time.Hour)
	for _, rule := range []string{
		"FREQ=HOURLY;INTERVAL=2;BYHOUR=1",
		"FREQ=HOURLY;INTERVAL=6;BYHOUR=3,9,15,21",
		"FREQ=MINUTELY;INTERVAL=2;BYMINUTE=1",
		"FREQ=MINUTELY;INTERVAL=120;BYHOUR=1",
		"FREQ=SECONDLY;INTERVAL=2;BYSECOND=1",
		"FREQ=SECONDLY;INTERVAL=7200;BYHOUR=1;BYMINUTE=0;BYSECOND=0",
	} {
		t.Run(rule, func(t *testing.T) {
			data := feed_of(
				one_series("hostile", rule, "20261210T000000Z", "20261210T003000Z"),
				one_series("standup", "FREQ=DAILY", "20261201T090000Z", "20261201T091500Z"),
			)
			var got []Meeting
			var err error
			within(t, 5*time.Second, func() {
				got, err = ParseWindow(data, 0, time.UTC, from, until)
			})
			if err != nil {
				t.Fatalf("ParseWindow: %v", err)
			}
			counts := map[string]int{}
			for _, m := range got {
				counts[m.UID]++
			}
			if counts["hostile"] != 1 {
				t.Errorf("hostile series gave %d meetings, want its first occurrence alone", counts["hostile"])
			}
			if counts["standup"] != 45 {
				t.Errorf("standup gave %d meetings, want 45: the other series must be unaffected", counts["standup"])
			}
		})
	}
}

// Stepping FREQ=SECONDLY from 2000 to the window took more than 800 million
// steps; over the window it yielded about four million meetings (5 GB).
func TestParseWindow_DenseOrLongSeriesAreBounded(t *testing.T) {
	from := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	until := from.Add(45 * 24 * time.Hour)
	cases := []struct {
		name, rule, start string
	}{
		{"every second from 2000", "FREQ=SECONDLY", "20000101T000000Z"},
		{"every second from 2000, counted", "FREQ=SECONDLY;COUNT=2000000000", "20000101T000000Z"},
		{"every second over the window", "FREQ=SECONDLY", "20261209T000000Z"},
		{"every minute from 1970", "FREQ=MINUTELY", "19700101T000000Z"},
		{"one second a day from 1900, counted", "FREQ=SECONDLY;BYHOUR=0;BYMINUTE=0;BYSECOND=0;COUNT=99999999", "19000101T000000Z"},
		{"interval past int64", "FREQ=MONTHLY;INTERVAL=9000000000000000000", "20261201T090000Z"},
		// Days that never come: rrule-go tried every second of every day
		// up to the year 9999 (minutes), or every minute of it.
		{"seconds on February 30", "FREQ=SECONDLY;BYMONTH=2;BYMONTHDAY=30;BYHOUR=23;BYMINUTE=59;BYSECOND=59", "20261210T000000Z"},
		{"minutes on February 30", "FREQ=MINUTELY;BYMONTH=2;BYMONTHDAY=30;BYHOUR=23;BYMINUTE=59", "20261210T000000Z"},
		{"half hours on February 30", "FREQ=MINUTELY;INTERVAL=30;BYMONTH=2;BYMONTHDAY=30;BYHOUR=23;BYMINUTE=30", "20261210T000000Z"},
		// BYSETPOS past the one time each step has: nothing ever matches.
		{"second BYSETPOS by the second", "FREQ=SECONDLY;BYSETPOS=2", "20261210T000000Z"},
		{"second BYSETPOS by the hour", "FREQ=HOURLY;BYSETPOS=2", "20261210T000000Z"},
		{"every BYSETPOS by the day", "FREQ=DAILY;BYSETPOS=" + numbers(1, 366), "20261210T090000Z"},
		// Every time of day on every day of the year, made in one step.
		{"every second of a year at once", "FREQ=YEARLY;BYYEARDAY=" + numbers(1, 366) + ";BYHOUR=" + numbers(0, 23) + ";BYMINUTE=" + numbers(0, 59) + ";BYSECOND=" + numbers(0, 59), "20261210T090000Z"},
		// A part repeated a hundred thousand times, scanned on every step.
		{"BYHOUR repeated", "FREQ=SECONDLY;BYHOUR=" + strings.Repeat("23,", 100_000) + "23;BYMINUTE=59;BYSECOND=59", "20261209T000000Z"},
		// A start in the year 1 is the zero time, which rrule-go reads as
		// now: from the current second the half hours never come.
		{"start in the year 1", "FREQ=MINUTELY;INTERVAL=30;BYHOUR=23;BYMINUTE=30", "00010101T000000Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			start, err := time.Parse("20060102T150405Z", c.start)
			if err != nil {
				t.Fatal(err)
			}
			end := start.Add(time.Second).Format("20060102T150405Z")
			var got []Meeting
			within(t, 10*time.Second, func() {
				got, err = ParseWindow(feed_of(one_series("dense", c.rule, c.start, end)), 0, time.UTC, from, until)
			})
			if err != nil {
				t.Fatalf("ParseWindow: %v", err)
			}
			if len(got) > max_series_occurrences {
				t.Errorf("%d meetings, want at most %d", len(got), max_series_occurrences)
			}
		})
	}
}

// Real series keep every occurrence: limits only bite on input no calendar
// produces. Each is compared with the rule stepped from its real start, as
// before the limits.
func TestParseWindow_RealSeriesAreUnchanged(t *testing.T) {
	from := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	until := from.Add(45 * 24 * time.Hour)
	cases := []struct {
		rule, start string
		same_as     string // the rule to compare with, when not rule itself
	}{
		{"FREQ=DAILY", "19000101T090000Z", ""},
		{"FREQ=WEEKLY;BYDAY=MO,WE,FR", "19900101T090000Z", ""},
		{"FREQ=MONTHLY;BYDAY=MO,TU,WE,TH,FR;BYSETPOS=-1", "19900101T090000Z", ""},
		{"FREQ=YEARLY;BYMONTH=1;BYDAY=1SU", "19700104T090000Z", ""},
		{"FREQ=HOURLY;INTERVAL=5", "20000101T030000Z", ""},
		{"FREQ=HOURLY;BYHOUR=9,17", "20200101T090000Z", ""},
		{"FREQ=HOURLY;BYDAY=MO,TU,WE,TH,FR;BYHOUR=9,17", "20200101T090000Z", ""},
		{"FREQ=MINUTELY;INTERVAL=30;BYHOUR=9", "20200101T090000Z", ""},
		{"FREQ=MINUTELY;INTERVAL=60;BYDAY=MO,TU,WE,TH,FR;BYHOUR=9,10", "20200101T090000Z", ""},
		{"FREQ=SECONDLY;INTERVAL=900;BYHOUR=9,10", "20200101T090000Z", ""},
		// Repeats in a BY part are dropped: rrule-go made each time twice.
		{"FREQ=DAILY;BYHOUR=9,9,17,17", "20200101T090000Z", "FREQ=DAILY;BYHOUR=9,17"},
	}
	for _, c := range cases {
		t.Run(c.rule, func(t *testing.T) {
			start, err := time.Parse("20060102T150405Z", c.start)
			if err != nil {
				t.Fatal(err)
			}
			end := start.Add(15*time.Hour - time.Second)
			got, err := ParseWindow(feed_of(one_series("real", c.rule, c.start, end.Format("20060102T150405Z"))), 0, time.UTC, from, until)
			if err != nil {
				t.Fatalf("ParseWindow: %v", err)
			}
			same_as := c.same_as
			if same_as == "" {
				same_as = c.rule
			}
			want := reference_between(t, same_as, start, from.Add(-end.Sub(start)), until)
			if len(want) == 0 {
				t.Fatal("the reference has no occurrences: pick a rule that has some")
			}
			if len(got) != len(want) {
				t.Fatalf("%d meetings, want %d", len(got), len(want))
			}
			for i := range got {
				if !got[i].Start.Equal(want[i]) {
					t.Fatalf("meeting %d at %v, want %v", i, got[i].Start, want[i])
				}
			}
		})
	}
}

func TestTimeOfDaySlots(t *testing.T) {
	at := func(h, m, s int) time.Time { return time.Date(2026, 12, 10, h, m, s, 0, time.UTC) }
	cases := []struct {
		rule           string
		start          time.Time
		cycle, allowed int
	}{
		{"FREQ=HOURLY;INTERVAL=2;BYHOUR=1", at(0, 0, 0), 12, 0},
		{"FREQ=HOURLY;INTERVAL=2;BYHOUR=1", at(1, 0, 0), 12, 1},
		{"FREQ=HOURLY;INTERVAL=2;BYHOUR=1,2", at(0, 0, 0), 12, 1},
		{"FREQ=HOURLY;INTERVAL=5;BYHOUR=3", at(0, 0, 0), 24, 1}, // 5 and 24 share no factor
		{"FREQ=HOURLY;INTERVAL=24;BYHOUR=9", at(10, 0, 0), 1, 0},
		{"FREQ=HOURLY;BYMINUTE=30", at(0, 0, 0), 24, 24}, // minutes are not stepped
		{"FREQ=MINUTELY;INTERVAL=2;BYMINUTE=1", at(0, 0, 0), 720, 0},
		{"FREQ=MINUTELY;INTERVAL=2;BYMINUTE=1", at(0, 1, 0), 720, 24},
		{"FREQ=MINUTELY;INTERVAL=120;BYHOUR=1", at(0, 0, 0), 12, 0},
		{"FREQ=MINUTELY;INTERVAL=90;BYHOUR=1;BYMINUTE=30", at(0, 0, 0), 16, 1},
		{"FREQ=MINUTELY;INTERVAL=30;BYHOUR=9", at(9, 0, 0), 48, 2},
		{"FREQ=SECONDLY;INTERVAL=2;BYSECOND=1", at(0, 0, 0), 43200, 0},
		{"FREQ=SECONDLY;INTERVAL=2;BYSECOND=1,2", at(0, 0, 0), 43200, 1440},
		{"FREQ=SECONDLY;INTERVAL=86400;BYHOUR=1", at(0, 0, 0), 1, 0},
		{"FREQ=SECONDLY;BYHOUR=9;BYMINUTE=0;BYSECOND=0", at(0, 0, 0), 86400, 1},
		{"FREQ=SECONDLY", at(0, 0, 0), 86400, 86400},
	}
	for _, c := range cases {
		o, err := rrule.StrToROption(c.rule)
		if err != nil {
			t.Fatalf("%s: %v", c.rule, err)
		}
		cycle, allowed := time_of_day_slots(*o, c.start)
		if cycle != c.cycle || allowed != c.allowed {
			t.Errorf("%s from %s: %d of %d allowed, want %d of %d", c.rule, c.start.Format("15:04:05"), allowed, cycle, c.allowed, c.cycle)
		}
	}
}

func TestBoundedRule(t *testing.T) {
	start := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	from := start.Add(24 * time.Hour)
	cases := []struct {
		rule  string
		start time.Time
		steps int // 0: read as one event
	}{
		{"FREQ=DAILY", start, max_rule_steps},
		{"FREQ=DAILY", time.Time{}, 0},
		{"FREQ=BOGUS", start, 0},
		{"FREQ=DAILY;INTERVAL=1000001", start, 0},
		{"FREQ=MONTHLY;BYSETPOS=" + numbers(1, 16), start, max_rule_steps},
		{"FREQ=MONTHLY;BYSETPOS=" + numbers(1, 17), start, 0},
		{"FREQ=MONTHLY;BYSETPOS=" + strings.Repeat("1,", 1000) + "1", start, max_rule_steps},
		{"FREQ=HOURLY;BYSETPOS=1", start, 0},
		{"FREQ=WEEKLY;BYHOUR=" + numbers(0, 23) + ";BYMINUTE=" + numbers(0, 59), start, max_rule_steps},
		{"FREQ=MONTHLY;BYHOUR=" + numbers(0, 23) + ";BYMINUTE=" + numbers(0, 59) + ";BYSECOND=0,1", start, max_rule_steps},
		{"FREQ=MONTHLY;BYHOUR=" + numbers(0, 23) + ";BYMINUTE=" + numbers(0, 59) + ";BYSECOND=0,1,2,3", start, 0},
		{"FREQ=HOURLY;BYDAY=MO", start, max_rule_steps},
		{"FREQ=MINUTELY;INTERVAL=60;BYDAY=MO", start, max_rule_steps},
		{"FREQ=MINUTELY;INTERVAL=30;BYDAY=MO", start, 0},
		{"FREQ=SECONDLY;BYMONTH=2", start, 0},
		{"FREQ=MINUTELY;INTERVAL=20", start, max_rule_steps},
		{"FREQ=SECONDLY;BYHOUR=9;BYMINUTE=0;BYSECOND=0", start, max_rule_work / 86400},
		{"FREQ=SECONDLY;BYHOUR=9;BYMINUTE=0;BYSECOND=0,1,2", start, max_rule_work / 28800},
		{"FREQ=SECONDLY;BYHOUR=" + strings.Repeat("9,", 1000) + "9;BYMINUTE=0;BYSECOND=0", start, max_rule_work / 86400},
	}
	for _, c := range cases {
		r, steps, ok := bounded_rule(c.rule, c.start, from)
		if ok != (c.steps > 0) || steps != c.steps {
			t.Errorf("%.80s: %d steps (ok %v), want %d", c.rule, steps, ok, c.steps)
			continue
		}
		if ok && len(r.OrigOptions.Byhour) > 24 {
			t.Errorf("%.80s: BYHOUR kept %d entries", c.rule, len(r.OrigOptions.Byhour))
		}
	}
}

// numbers is "first,first+1,...,last".
func numbers(first, last int) string {
	var b strings.Builder
	for n := first; n <= last; n++ {
		if n > first {
			b.WriteByte(',')
		}
		fmt.Fprint(&b, n)
	}
	return b.String()
}

// fast_forward must not change a single occurrence: compare against the
// rule stepped from its real start, in zones with DST gaps of an hour and of
// half an hour.
func TestFastForward_KeepsEveryOccurrence(t *testing.T) {
	zones := []string{"UTC", "America/New_York", "Europe/London", "Australia/Lord_Howe", "Asia/Kolkata"}
	rules := []string{
		"FREQ=HOURLY",
		"FREQ=HOURLY;INTERVAL=5",
		"FREQ=HOURLY;INTERVAL=7;BYHOUR=1,8,15,22",
		"FREQ=HOURLY;INTERVAL=3;BYDAY=MO,TH",
		"FREQ=HOURLY;BYMONTHDAY=1,15;BYHOUR=2,3",
		"FREQ=MINUTELY;INTERVAL=45",
		"FREQ=MINUTELY;INTERVAL=1440;BYMINUTE=30",
		"FREQ=MINUTELY;INTERVAL=97",
		"FREQ=SECONDLY;INTERVAL=86399",
		"FREQ=SECONDLY;INTERVAL=7;BYHOUR=2;BYMINUTE=30;BYSECOND=0,1,2,3,4,5,6",
		"FREQ=HOURLY;INTERVAL=2;UNTIL=20270101T000000Z",
		"FREQ=MINUTELY;INTERVAL=120;BYDAY=MO,WE;BYHOUR=1,2,3",
	}
	from := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	until := from.Add(60 * 24 * time.Hour)
	for _, zone := range zones {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		for _, rule := range rules {
			start := time.Date(2025, 9, 14, 2, 30, 0, 0, loc)
			want := reference_between(t, rule, start, from, until)
			master := raw_event{uid: "ff", rrule: rule, start: start, end: start.Add(10 * time.Minute)}
			got, err := expand_master(master, from, until, new_expansion_budget())
			if err != nil {
				t.Fatalf("%s %s: %v", zone, rule, err)
			}
			if len(got) != len(want) {
				t.Errorf("%s %s: %d occurrences, want %d", zone, rule, len(got), len(want))
				continue
			}
			for i := range got {
				if !got[i].start.Equal(want[i]) {
					t.Errorf("%s %s: occurrence %d at %v, want %v", zone, rule, i, got[i].start, want[i])
					break
				}
			}
		}
	}
}

// reference_between steps rule from its real start with nothing skipped.
func reference_between(t *testing.T, rule string, start, from, until time.Time) []time.Time {
	t.Helper()
	r, err := rrule.StrToRRule(rule)
	if err != nil {
		t.Fatalf("%s: %v", rule, err)
	}
	r.DTStart(start)
	set := rrule.Set{}
	set.RRule(r)
	return set.Between(from, until, true)
}

func TestFastForward_LeavesOtherRulesAlone(t *testing.T) {
	start := time.Date(2000, 1, 1, 9, 0, 0, 0, time.UTC)
	from := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	for _, rule := range []string{"FREQ=DAILY", "FREQ=WEEKLY", "FREQ=HOURLY;COUNT=500000"} {
		r, err := rrule.StrToRRule(rule)
		if err != nil {
			t.Fatal(err)
		}
		if got := fast_forward(r.OrigOptions, start, from); !got.Equal(start) {
			t.Errorf("%s: start moved to %v", rule, got)
		}
	}
	r, _ := rrule.StrToRRule("FREQ=HOURLY")
	if got := fast_forward(r.OrigOptions, from.Add(-time.Hour), from); !got.Equal(from.Add(-time.Hour)) {
		t.Errorf("a start already near the window moved to %v", got)
	}
}

// A feed whose series together go past the limits is refused as a whole,
// not read in part: the meetings left out would be announced as cancelled.
func TestParseWindow_FeedPastTheOccurrenceLimitFails(t *testing.T) {
	saved := max_expanded
	max_expanded = 100
	t.Cleanup(func() { max_expanded = saved })
	from := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	var events []string
	for i := range 3 {
		events = append(events, one_series(fmt.Sprintf("daily-%d", i), "FREQ=DAILY", "20261201T090000Z", "20261201T091500Z"))
	}
	_, err := ParseWindow(feed_of(events...), 0, time.UTC, from, from.Add(45*24*time.Hour))
	if !errors.Is(err, ErrFeedTooComplex) {
		t.Fatalf("err = %v, want ErrFeedTooComplex", err)
	}
	// Two series fit.
	if _, err = ParseWindow(feed_of(events[:2]...), 0, time.UTC, from, from.Add(45*24*time.Hour)); err != nil {
		t.Fatalf("two series: %v", err)
	}
}

func TestParseWindow_FeedPastTheTimeLimitFails(t *testing.T) {
	saved := expand_clock
	clock := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	// Each look at the clock costs a minute: the second series starts past
	// the limit.
	expand_clock = func() time.Time {
		clock = clock.Add(time.Minute)
		return clock
	}
	t.Cleanup(func() { expand_clock = saved })
	from := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	data := feed_of(
		one_series("a", "FREQ=DAILY", "20261201T090000Z", "20261201T091500Z"),
		one_series("b", "FREQ=DAILY", "20261201T100000Z", "20261201T101500Z"),
	)
	_, err := ParseWindow(data, 0, time.UTC, from, from.Add(45*24*time.Hour))
	if !errors.Is(err, ErrFeedTooComplex) {
		t.Fatalf("err = %v, want ErrFeedTooComplex", err)
	}
}

// expand_recurrences_in keeps its old shape for callers that cannot fail: a
// feed past the limits yields nothing.
func TestExpandRecurrencesIn_PastTheLimitsYieldsNothing(t *testing.T) {
	saved := max_expanded
	max_expanded = 10
	t.Cleanup(func() { max_expanded = saved })
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	master := raw_event{uid: "d", rrule: "FREQ=DAILY", start: start, end: start.Add(time.Hour)}
	if got := expand_recurrences_in([]raw_event{master}, start, start.Add(30*24*time.Hour)); len(got) != 0 {
		t.Errorf("%d events, want none", len(got))
	}
}

// rrule-go panicked on these rules (an index out of range), and nothing
// recovered: one invitation took the app, or ymmd, down on every fetch.
// Fuzzing found both. Each is now read as its first occurrence.
func TestParseWindow_RulesThatPanickedRRuleGo(t *testing.T) {
	from := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	for name, event := range map[string]string{
		"the tenth Friday of a month": "BEGIN:VEVENT\r\nUID:crash\r\nDTSTART:20261201T090000Z\r\nRRULE:FREQ=MONTHLY;BYDAY=10FR;BYSETPOS=1\r\nEND:VEVENT\r\n",
		"a start in the year 0":       "BEGIN:VEVENT\r\nUID:crash\r\nDTSTART;TZID=America/New_York:00000110T000000\r\nRRULE:FREQ=WEEKLY\r\nEND:VEVENT\r\n",
	} {
		t.Run(name, func(t *testing.T) {
			standup := one_series("standup", "FREQ=DAILY", "20261201T090000Z", "20261201T091500Z")
			got, err := ParseWindow(feed_of(event, standup), 0, time.UTC, from, from.Add(45*24*time.Hour))
			if err != nil {
				t.Fatalf("ParseWindow: %v", err)
			}
			counts := map[string]int{}
			for _, m := range got {
				counts[m.UID]++
			}
			if counts["crash"] != 1 || counts["standup"] != 45 {
				t.Errorf("crash %d, standup %d meetings; want 1 and 45", counts["crash"], counts["standup"])
			}
		})
	}
}

// A panic anywhere in reading a feed fails that feed with an error that
// does not quote it.
func TestParseWindow_PanicFailsTheFeed(t *testing.T) {
	saved := expand_clock
	expand_clock = func() time.Time { panic("feed text: s3cret") }
	t.Cleanup(func() { expand_clock = saved })
	from := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	_, err := ParseWindow(feed_of(one_series("a", "FREQ=DAILY", "20261201T090000Z", "20261201T091500Z")), 0, time.UTC, from, from.Add(time.Hour))
	if err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Fatalf("err = %v, want a failure that does not quote the panic", err)
	}
}
