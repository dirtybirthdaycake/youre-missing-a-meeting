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
