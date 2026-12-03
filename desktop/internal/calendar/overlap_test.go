package calendar

import (
	"testing"
	"time"
)

func TestOverlapping(t *testing.T) {
	base := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	review := Meeting{UID: "review", Start: base.Add(30 * time.Minute), End: base.Add(75 * time.Minute)}
	one_on_one := Meeting{UID: "1on1", Start: base.Add(45 * time.Minute), End: base.Add(60 * time.Minute)}
	later := Meeting{UID: "later", Start: base.Add(75 * time.Minute), End: base.Add(90 * time.Minute)}
	holiday := Meeting{UID: "hol", Start: base.Add(-10 * time.Hour), End: base.Add(14 * time.Hour), IsAllDay: true}
	all := []Meeting{review, one_on_one, later, holiday}

	got := Overlapping(review, all)
	if len(got) != 1 || got[0].UID != "1on1" {
		t.Fatalf("Overlapping(review) = %v, want only the 1:1", got)
	}
	if got = Overlapping(later, all); len(got) != 0 {
		t.Errorf("back-to-back meetings must not conflict, got %v", got)
	}
	if got = Overlapping(holiday, all); len(got) != 0 {
		t.Errorf("all-day events never conflict, got %v", got)
	}
}

func TestOverlapping_FreeBusyBlocks(t *testing.T) {
	start := time.Date(2026, time.December, 8, 10, 0, 0, 0, time.Local)
	block := func(uid string, from, mins int) Meeting {
		s := start.Add(time.Duration(from) * time.Minute)
		return Meeting{UID: uid, Start: s, End: s.Add(time.Duration(mins) * time.Minute), IsFreeBusy: true}
	}
	first := block("freebusy-0-a", 0, 30)
	adjacent := block("freebusy-0-b", 30, 30)
	overlap := block("freebusy-1-c", 15, 30)
	if len(Overlapping(first, []Meeting{first, adjacent})) > 0 {
		t.Error("back-to-back blocks do not conflict")
	}
	if len(Overlapping(first, []Meeting{first, overlap})) != 1 {
		t.Error("overlapping blocks conflict, as for full feeds")
	}
}
