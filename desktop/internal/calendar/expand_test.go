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
	master := rawEvent{
		uid:     "bad-rrule@test",
		summary: "Bad RRule",
		rrule:   "FREQ=NOTAFREQ",
		start:   time.Now().Add(time.Hour),
		end:     time.Now().Add(2 * time.Hour),
	}
	result := expandMaster(master, time.Now().Add(-time.Hour), time.Now().Add(10*24*time.Hour))
	if len(result) != 1 {
		t.Fatalf("expected 1 event for invalid RRULE, got %d", len(result))
	}
	if result[0].uid != master.uid {
		t.Errorf("uid = %q, want %q", result[0].uid, master.uid)
	}
}

// expandRecurrences emits overrides whose master was not present in the feed.
func TestExpandRecurrences_OrphanOverride(t *testing.T) {
	start := time.Now().Add(time.Hour)
	orphan := rawEvent{
		uid:          "orphan@test",
		summary:      "Orphan Override",
		start:        start.Add(7 * 24 * time.Hour),
		end:          start.Add(7*24*time.Hour + time.Hour),
		recurrenceID: start,
	}
	result := expandRecurrences([]rawEvent{orphan})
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
	events := []rawEvent{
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
	got := parseExdates(p, nil, nil)
	if len(got) != 2 {
		t.Fatalf("got %v, want 2 dates", got)
	}
}
