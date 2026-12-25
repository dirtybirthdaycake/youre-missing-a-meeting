package calendar

import (
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/clockfmt"
)

// Change alerts and free/busy ranges follow the 12h/24h setting.
func TestTimes_Follow24HourSetting(t *testing.T) {
	clockfmt.Set24h(true)
	t.Cleanup(func() { clockfmt.Set24h(false) })

	prev := baseline(t, mtg("a", "1:1", time.Hour, 30*time.Minute))
	moved := mtg("a", "1:1", 25*time.Hour, time.Hour)
	c := only_change(t, func() []Change { _, ch := CompareSnapshot(prev, []Meeting{moved}, opts()); return ch }())
	if got, want := c.Text(change_now), "Moved: 1:1 today 10:00–10:30 → tomorrow 10:00–11:00"; got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}

	cancelled := Change{Kind: ChangeCancelled, Summary: "Review", Start: change_now.Add(6 * time.Hour), End: change_now.Add(7 * time.Hour)}
	if got, want := cancelled.Text(change_now), "Cancelled: Review today at 15:00"; got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}

	block := Meeting{Start: change_now.Add(5 * time.Hour), End: change_now.Add(5*time.Hour + 30*time.Minute)}
	if got, want := TimeRange(block), "14:00–14:30, 30 min"; got != want {
		t.Errorf("TimeRange = %q, want %q", got, want)
	}
}
