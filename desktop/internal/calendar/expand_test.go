package calendar

import (
	"sort"
	"testing"
	"time"

	ics "github.com/arran4/golang-ical"
)

func TestExpandWeeklyRecurrence(t *testing.T) {
	data := loadTestdata(t, "recurring_weekly.ics")
	meetings, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(meetings) < 2 {
		t.Fatalf("want >= 2 occurrences, got %d", len(meetings))
	}
	// All occurrences should share the same UID.
	uid := meetings[0].UID
	for _, m := range meetings {
		if m.UID != uid {
			t.Errorf("UID mismatch: %q vs %q", m.UID, uid)
		}
	}
}

func TestCancelledOccurrence(t *testing.T) {
	data := loadTestdata(t, "cancelled_occurrence.ics")
	meetings, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	// One occurrence is cancelled and should be excluded.
	for _, m := range meetings {
		if m.Status == StatusCancelled {
			t.Errorf("cancelled occurrence leaked through: %v", m.Start)
		}
	}
}

func TestMovedOccurrence(t *testing.T) {
	data := loadTestdata(t, "moved_occurrence.ics")
	meetings, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	// No duplicate start times.
	seen := map[time.Time]bool{}
	for _, m := range meetings {
		key := m.Start.UTC().Truncate(time.Second)
		if seen[key] {
			t.Errorf("duplicate occurrence at %v", m.Start)
		}
		seen[key] = true
	}
}

// expandMaster with an unparseable RRULE returns the master as a single event.
func TestExpandMaster_InvalidRRule(t *testing.T) {
	master := raw_event{
		uid:     "bad-rrule@test",
		summary: "Bad RRule",
		rrule:   "FREQ=NOTAFREQ",
		start:   time.Now().Add(time.Hour),
		end:     time.Now().Add(2 * time.Hour),
	}
	result := expand_master_alone(master, time.Now().Add(-time.Hour), time.Now().Add(10*24*time.Hour))
	if len(result) != 1 {
		t.Fatalf("expected 1 event for invalid RRULE, got %d", len(result))
	}
	if result[0].uid != master.uid {
		t.Errorf("uid = %q, want %q", result[0].uid, master.uid)
	}
}

// expand_recurrences emits overrides whose master was not present in the feed.
func TestExpandRecurrences_OrphanOverride(t *testing.T) {
	start := time.Now().Add(time.Hour)
	orphan := raw_event{
		uid:           "orphan@test",
		summary:       "Orphan Override",
		start:         start.Add(7 * 24 * time.Hour),
		end:           start.Add(7*24*time.Hour + time.Hour),
		recurrence_id: start,
	}
	result := expand_recurrences([]raw_event{orphan})
	found := false
	for _, ev := range result {
		if ev.uid == "orphan@test" {
			found = true
		}
	}
	if !found {
		t.Error("orphan override should be included in expanded result")
	}
}

func TestDedup(t *testing.T) {
	t0 := mustParseTime(time.RFC3339, "2024-03-01T10:00:00Z")
	events := []raw_event{
		{uid: "a", start: t0, sequence: 0},
		{uid: "a", start: t0, sequence: 1}, // higher sequence wins
		{uid: "b", start: t0},
	}
	dedup(&events)
	if len(events) != 2 {
		t.Fatalf("want 2 after dedup, got %d", len(events))
	}
	for _, e := range events {
		if e.uid == "a" && e.sequence != 1 {
			t.Error("wrong sequence kept for uid a")
		}
	}
}

// Every occurrence of a recurring event shares a UID, so reminder tracking
// has to key on the occurrence, not the series.
func TestRecurringOccurrences_HaveDistinctKeys(t *testing.T) {
	start := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:daily@test\r\nSUMMARY:Standup\r\n" +
		"DTSTART:" + start.Format("20060102T150405Z") + "\r\n" +
		"DTEND:" + start.Add(15*time.Minute).Format("20060102T150405Z") + "\r\n" +
		"RRULE:FREQ=DAILY;COUNT=3\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	meetings, err := Parse([]byte(ics), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(meetings) != 3 {
		t.Fatalf("want 3 occurrences, got %d", len(meetings))
	}
	seen := map[string]bool{}
	for _, m := range meetings {
		if seen[m.Key()] {
			t.Errorf("duplicate key %q for a different occurrence", m.Key())
		}
		seen[m.Key()] = true
	}
}

// A multi-date EXDATE line excludes every listed occurrence, in the UTC,
// TZID and VALUE=DATE forms (#93).
func TestExDateList(t *testing.T) {
	data := loadTestdata(t, "exdate_list.ics")
	meetings, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skipf("no tzdata: %v", err)
	}
	want := map[string][]time.Time{
		"exdate-list-utc@test": {
			time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC),
			time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC),
			time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC),
		},
		"exdate-list-tzid@test": {
			time.Date(2026, 11, 2, 9, 0, 0, 0, berlin),
			time.Date(2026, 11, 4, 9, 0, 0, 0, berlin),
			time.Date(2026, 11, 6, 9, 0, 0, 0, berlin),
		},
		"exdate-list-date@test": {
			time.Date(2026, 11, 2, 0, 0, 0, 0, time.Local),
			time.Date(2026, 11, 3, 0, 0, 0, 0, time.Local),
			time.Date(2026, 11, 5, 0, 0, 0, 0, time.Local),
		},
	}
	got := map[string][]time.Time{}
	for _, m := range meetings {
		got[m.UID] = append(got[m.UID], m.Start)
	}
	for uid, starts := range want {
		g := got[uid]
		sort.Slice(g, func(i, j int) bool { return g[i].Before(g[j]) })
		if len(g) != len(starts) {
			t.Errorf("%s: got %d occurrences %v, want %d", uid, len(g), g, len(starts))
			continue
		}
		for i := range starts {
			if !g[i].Equal(starts[i]) {
				t.Errorf("%s[%d]: got %v, want %v", uid, i, g[i], starts[i])
			}
		}
	}
}

// A bad value in an EXDATE list does not drop the readable ones.
func TestParseExdates_SkipsBadValues(t *testing.T) {
	p := ics.IANAProperty{BaseProperty: ics.BaseProperty{
		IANAToken: "EXDATE",
		Value:     "20261103T100000Z, nonsense ,,20261104T100000Z",
	}}
	got := parse_date_list(p, nil, nil)
	if len(got) != 2 {
		t.Fatalf("got %v, want 2 dates", got)
	}
}

// An occurrence originally scheduled outside the expansion window but moved
// into it is emitted once, at its new time (#98).
func TestExpandRecurrences_OverrideMovedIntoWindow(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Hour)
	// Quarterly series with occurrences 82 days ago, in 9 days and in 100
	// days; the last is beyond the 90-day horizon and has been moved to
	// tomorrow.
	first := now.Add(100*24*time.Hour - 2*91*24*time.Hour)
	original := now.Add(100 * 24 * time.Hour)
	moved := now.Add(24 * time.Hour)
	f := func(t time.Time) string { return t.Format("20060102T150405Z") }
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\nUID:quarterly@test\r\nSUMMARY:Quarterly review\r\n" +
		"DTSTART:" + f(first) + "\r\nDTEND:" + f(first.Add(time.Hour)) + "\r\n" +
		"RRULE:FREQ=DAILY;INTERVAL=91;COUNT=3\r\nEND:VEVENT\r\n" +
		"BEGIN:VEVENT\r\nUID:quarterly@test\r\nSUMMARY:Quarterly review (moved)\r\n" +
		"RECURRENCE-ID:" + f(original) + "\r\nSEQUENCE:1\r\n" +
		"DTSTART:" + f(moved) + "\r\nDTEND:" + f(moved.Add(time.Hour)) + "\r\n" +
		"END:VEVENT\r\nEND:VCALENDAR\r\n"

	meetings, err := Parse([]byte(ics), 0)
	if err != nil {
		t.Fatal(err)
	}
	var count int
	for _, m := range meetings {
		if m.Start.Equal(original) {
			t.Errorf("occurrence still at its original time %v", original)
		}
		if m.Start.Equal(moved) {
			count++
			if m.Summary != "Quarterly review (moved)" {
				t.Errorf("moved occurrence summary = %q", m.Summary)
			}
		}
	}
	if count != 1 {
		t.Fatalf("moved occurrence emitted %d times, want 1 (meetings: %v)", count, meetings)
	}
}

// Overrides matched to an occurrence inside the window are swapped in, not
// emitted a second time; overrides that stay outside the window stay out (#98).
func TestExpandRecurrencesIn_OverrideWindowEdges(t *testing.T) {
	base := time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	from, until := base, base.Add(10*day)
	master := raw_event{
		uid: "weekly@test", summary: "Weekly",
		start: base, end: base.Add(time.Hour),
		rrule: "FREQ=WEEKLY;COUNT=4", // base, +7d, +14d, +21d
	}
	inside := raw_event{ // matched: +7d moved to +8d
		uid: "weekly@test", summary: "inside", recurrence_id: base.Add(7 * day),
		start: base.Add(8 * day), end: base.Add(8*day + time.Hour),
	}
	movedIn := raw_event{ // +14d (outside) moved to +3d (inside)
		uid: "weekly@test", summary: "moved-in", recurrence_id: base.Add(14 * day),
		start: base.Add(3 * day), end: base.Add(3*day + time.Hour),
	}
	stillOut := raw_event{ // +21d (outside) moved to +20d (outside)
		uid: "weekly@test", summary: "still-out", recurrence_id: base.Add(21 * day),
		start: base.Add(20 * day), end: base.Add(20*day + time.Hour),
	}
	got := expand_recurrences_in([]raw_event{master, inside, movedIn, stillOut}, from, until)

	var summaries []string
	for _, ev := range got {
		summaries = append(summaries, ev.summary)
	}
	want := []string{"Weekly", "moved-in", "inside"}
	if len(summaries) != len(want) {
		t.Fatalf("got %v, want %v", summaries, want)
	}
	for i := range want {
		if summaries[i] != want[i] {
			t.Fatalf("got %v, want %v", summaries, want)
		}
	}
}

// daily_series_ics is a daily 30-minute series that began years before now
// and never ends, plus optional extra VEVENT blocks.
func daily_series_ics(now time.Time, extra string) []byte {
	first := now.AddDate(-3, 0, 0).Truncate(24 * time.Hour).Add(9 * time.Hour)
	f := func(t time.Time) string { return t.UTC().Format("20060102T150405Z") }
	return []byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\nUID:daily@test\r\nSUMMARY:Standup\r\n" +
		"DTSTART:" + f(first) + "\r\nDTEND:" + f(first.Add(30*time.Minute)) + "\r\n" +
		"RRULE:FREQ=DAILY\r\nEND:VEVENT\r\n" + extra + "END:VCALENDAR\r\n")
}

// ParseWindow expands a recurring series only over the window it is given,
// and ParseIn's default window is still a year back to 90 days ahead (#91).
func TestParseWindow_BoundsExpansion(t *testing.T) {
	now := time.Now().UTC()
	data := daily_series_ics(now, "")

	from, until := now.Add(-24*time.Hour), now.Add(45*24*time.Hour)
	bounded, err := ParseWindow(data, 0, time.UTC, from, until)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(bounded); n < 45 || n > 47 {
		t.Errorf("bounded parse gave %d occurrences, want about 46", n)
	}
	for _, m := range bounded {
		if m.End.Before(from) || m.Start.After(until) {
			t.Errorf("occurrence %v outside [%v, %v]", m.Start, from, until)
		}
	}

	wide, err := ParseIn(data, 0, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(wide); n < 450 || n > 460 {
		t.Errorf("default parse gave %d occurrences, want about 455", n)
	}
}

// An occurrence that started before the window but is still running at its
// start is kept; one that ended before it is not.
func TestExpandRecurrencesIn_KeepsOccurrenceRunningAtFrom(t *testing.T) {
	base := time.Date(2026, 1, 5, 22, 0, 0, 0, time.UTC)
	master := raw_event{
		uid: "night@test", summary: "Night shift",
		start: base, end: base.Add(10 * time.Hour), // 22:00-08:00
		rrule: "FREQ=DAILY;COUNT=10",
	}
	from := base.Add(3*24*time.Hour + 5*time.Hour) // 03:00 during the 4th shift
	until := from.Add(24 * time.Hour)
	got := expand_recurrences_in([]raw_event{master}, from, until)
	var starts []time.Time
	for _, ev := range got {
		starts = append(starts, ev.start)
	}
	want := []time.Time{base.Add(3 * 24 * time.Hour), base.Add(4 * 24 * time.Hour)}
	if len(starts) != len(want) || !starts[0].Equal(want[0]) || !starts[1].Equal(want[1]) {
		t.Fatalf("got %v, want %v", starts, want)
	}
}

// With the engine's narrow window, an occurrence moved from beyond the
// horizon (or from before the window) into it is still emitted once, and its
// original slot is not (#98 with #91's window).
func TestParseWindow_OverrideMovedIntoNarrowWindow(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Hour)
	from, until := now.Add(-24*time.Hour), now.Add(45*24*time.Hour)
	f := func(t time.Time) string { return t.Format("20060102T150405Z") }
	override := func(original, moved time.Time, summary string) string {
		return "BEGIN:VEVENT\r\nUID:daily@test\r\nSUMMARY:" + summary + "\r\n" +
			"RECURRENCE-ID:" + f(original) + "\r\nSEQUENCE:1\r\n" +
			"DTSTART:" + f(moved) + "\r\nDTEND:" + f(moved.Add(30*time.Minute)) + "\r\n" +
			"END:VEVENT\r\n"
	}
	// Occurrences of the daily series are at 09:00 UTC.
	slot := func(days int) time.Time {
		return now.AddDate(0, 0, days).Truncate(24 * time.Hour).Add(9 * time.Hour)
	}
	fromAhead, toAhead := slot(60), now.Add(2*24*time.Hour+30*time.Minute)
	fromPast, toPast := slot(-10), now.Add(3*24*time.Hour+15*time.Minute)
	data := daily_series_ics(now, override(fromAhead, toAhead, "moved-from-ahead")+
		override(fromPast, toPast, "moved-from-past"))

	meetings, err := ParseWindow(data, 0, time.UTC, from, until)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, m := range meetings {
		counts[m.Summary]++
		if m.Start.Equal(fromAhead) || m.Start.Equal(fromPast) {
			t.Errorf("occurrence still at its original time %v", m.Start)
		}
	}
	if counts["moved-from-ahead"] != 1 || counts["moved-from-past"] != 1 {
		t.Fatalf("moved occurrences emitted %v, want each once", counts)
	}
}

// BenchmarkParseDailySeries compares the default (year-back) expansion with
// the engine's 24h-back / 45d-ahead window for a long-running daily series.
func BenchmarkParseDailySeries(b *testing.B) {
	now := time.Now().UTC()
	data := daily_series_ics(now, "")
	b.Run("default_window", func(b *testing.B) {
		b.ReportAllocs()
		var n int
		for i := 0; i < b.N; i++ {
			ms, err := ParseIn(data, 0, time.UTC)
			if err != nil {
				b.Fatal(err)
			}
			n = len(ms)
		}
		b.ReportMetric(float64(n), "occurrences")
	})
	b.Run("engine_window", func(b *testing.B) {
		b.ReportAllocs()
		from, until := now.Add(-24*time.Hour), now.Add(45*24*time.Hour)
		var n int
		for i := 0; i < b.N; i++ {
			ms, err := ParseWindow(data, 0, time.UTC, from, until)
			if err != nil {
				b.Fatal(err)
			}
			n = len(ms)
		}
		b.ReportMetric(float64(n), "occurrences")
	})
}

func TestDedupOrdersEqualStartsByUID(t *testing.T) {
	start := time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)
	for i := 0; i < 20; i++ {
		events := []raw_event{{uid: "c", start: start}, {uid: "a", start: start}, {uid: "b", start: start}}
		dedup(&events)
		if events[0].uid != "a" || events[1].uid != "b" || events[2].uid != "c" {
			t.Fatalf("order = %s %s %s, want a b c", events[0].uid, events[1].uid, events[2].uid)
		}
	}
}
