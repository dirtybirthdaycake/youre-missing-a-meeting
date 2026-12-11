package popover

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// Performance coverage for the popover while it is open (#183).
//
// While the popover is visible the tray calls Tick once a second and
// UpdateIfChanged every 30 seconds. These benchmarks measure what one call
// of each costs, idle and interactive, and the tests below pin how often
// each path rebuilds the panel.
//
// Run with: go test ./internal/ui/popover -run '^$' -bench . -benchmem

// busy_day is a heavy but realistic agenda: n meetings spread over a week,
// with long fields so that hashing them is not free.
func busy_day(n int) []calendar.Meeting {
	out := make([]calendar.Meeting, 0, n)
	start := at(8, 0)
	for i := 0; i < n; i++ {
		s := start.Add(time.Duration(i) * 25 * time.Minute)
		m := mtg(fmt.Sprintf("Meeting %d with a fairly long title", i), s, s.Add(20*time.Minute))
		m.Location = "https://zoom.us/j/1234567890?pwd=abcdefghijklmnopqrstuvwxyz"
		m.JoinURL = m.Location
		m.Organizer = "someone@example.com"
		m.CalendarIdx = i % 2
		out = append(out, m)
	}
	return out
}

func bench_harness(b *testing.B, meetings []calendar.Meeting, now time.Time) *harness {
	b.Helper()
	h := new_harness(b, meetings, two_cals)
	h.now = now
	h.p.Update()
	b.ReportAllocs()
	b.ResetTimer()
	return h
}

// The hero is hours away, so its countdown is in minutes and a one-second
// Tick has nothing to redraw.
func BenchmarkPopover_TickIdle_FarHero(b *testing.B) {
	h := bench_harness(b, busy_day(300), at(6, 0))
	for i := 0; i < b.N; i++ {
		h.p.Tick()
	}
}

// No meeting left today: Tick has nothing to count down.
func BenchmarkPopover_TickIdle_NoHero(b *testing.B) {
	h := bench_harness(b, nil, at(6, 0))
	for i := 0; i < b.N; i++ {
		h.p.Tick()
	}
}

// The hero is under an hour away: every Tick redraws the seconds.
func BenchmarkPopover_TickCountdown(b *testing.B) {
	h := bench_harness(b, busy_day(300), at(7, 0))
	start := h.now
	for i := 0; i < b.N; i++ {
		// Stay inside the hour before the first meeting.
		h.now = start.Add(time.Duration(i%3000) * time.Second)
		h.p.Tick()
	}
}

// The 30-second periodic refresh when nothing has changed.
func BenchmarkPopover_UpdateIfChanged_Unchanged(b *testing.B) {
	h := bench_harness(b, busy_day(300), at(6, 0))
	for i := 0; i < b.N; i++ {
		h.p.UpdateIfChanged()
	}
}

// A full rebuild: opening the popover, or a click that changes state.
func BenchmarkPopover_Update(b *testing.B) {
	h := bench_harness(b, busy_day(300), at(6, 0))
	for i := 0; i < b.N; i++ {
		h.p.Update()
	}
}

// open_for drives the popover the way the tray does while it is open: Tick
// every second and UpdateIfChanged every 30 seconds.
func (h *harness) open_for(d time.Duration) {
	for s := time.Duration(0); s < d; s += time.Second {
		h.now = h.now.Add(time.Second)
		h.p.Tick()
		if (s/time.Second+1)%30 == 0 {
			h.p.UpdateIfChanged()
		}
	}
}

// An open popover with nothing changing must not rebuild itself. Hashing the
// clock by the minute rebuilt it once a minute (#183).
func TestPopover_IdleOpenDoesNotRebuild(t *testing.T) {
	cases := map[string]time.Time{
		"hero hours away":   at(6, 0),  // countdown in minutes
		"hero minutes away": at(10, 0), // countdown in seconds
		"no meetings left":  at(23, 0), // empty state
	}
	for name, start := range cases {
		t.Run(name, func(t *testing.T) {
			h := new_harness(t, sample_meetings(), two_cals)
			h.now = start
			h.p.Update()
			n := h.p.rebuilds
			first := h.p.root.Objects[0]
			h.open_for(10 * time.Minute)
			if got := h.p.rebuilds - n; got != 0 {
				t.Errorf("an idle popover rebuilt itself %d times in 10 minutes", got)
			}
			if h.p.root.Objects[0] != first {
				t.Error("the panel's widgets were replaced while idle")
			}
		})
	}
}

// The countdown still moves without a rebuild.
func TestPopover_IdleCountdownStillTicks(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	h.now = at(10, 20)
	h.p.Update()
	before := h.p.count.Text
	h.open_for(5 * time.Second)
	if h.p.count.Text == before {
		t.Errorf("countdown stuck at %q", before)
	}
}

// Dropping the clock from the signature must not hide changes the clock
// makes: a "Later today" meeting that ends while the hero stays the same,
// and the day rolling over.
func TestPopover_RebuildsWhenTheClockChangesWhatIsShown(t *testing.T) {
	long := mtg("All hands", at(9, 0), at(12, 0))
	short := mtg("Quick sync", at(9, 30), at(10, 0))
	h := new_harness(t, []calendar.Meeting{long, short}, two_cals)
	h.now = at(9, 45)
	h.p.Update()
	if !strings.Contains(h.texts(), "Later today|") {
		t.Fatalf("Quick sync should be listed under Later today: %s", h.texts())
	}
	n := h.p.rebuilds
	h.now = at(10, 1)
	h.p.Tick() // the hero has not changed, so Tick leaves the panel alone
	h.p.UpdateIfChanged()
	if h.p.rebuilds == n {
		t.Error("a meeting that ended did not leave the agenda")
	}
	if strings.Contains(h.texts(), "Later today|") {
		t.Errorf("Quick sync is over but still listed: %s", h.texts())
	}

	tomorrow := mtg("Planning", at(9, 0).AddDate(0, 0, 2), at(10, 0).AddDate(0, 0, 2))
	h = new_harness(t, []calendar.Meeting{tomorrow}, two_cals)
	h.now = at(23, 59)
	h.p.Update()
	n = h.p.rebuilds
	h.now = at(0, 1).AddDate(0, 0, 1)
	h.p.UpdateIfChanged()
	if h.p.rebuilds == n {
		t.Error("the day rolled over without a rebuild")
	}
	if !strings.Contains(h.texts(), "tomorrow 09:00") {
		t.Errorf("next meeting should now read tomorrow: %s", h.texts())
	}
}

// Folding "Later today" and muting a calendar change the panel in place.
// The next periodic refresh must not rebuild a panel that already shows
// them: a rebuild resets hover state and can drop a click.
func TestPopover_InPlaceChangesAreNotRebuiltLater(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	h.p.opts.OnMute = func(i int, m bool) { h.src.muted[i] = m }
	h.p.Update()
	n := h.p.rebuilds

	find[*w.SectionToggle](h)[0].Tapped(nil)
	h.p.UpdateIfChanged()
	if got := h.p.rebuilds - n; got != 0 {
		t.Errorf("folding Later today led to %d rebuilds, want 0", got)
	}
	find[*w.CalendarPill](h)[0].Tapped(nil)
	if !h.src.muted[0] {
		t.Fatal("the pill muted its calendar")
	}
	h.p.UpdateIfChanged()
	if got := h.p.rebuilds - n; got != 0 {
		t.Errorf("muting a calendar led to %d rebuilds, want 0", got)
	}
}

// A change that was waiting to be drawn is still drawn after an in-place
// change.
func TestPopover_InPlaceChangeKeepsPendingRedraw(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	h.p.Update()
	n := h.p.rebuilds
	h.src.meetings = h.src.meetings[:len(h.src.meetings)-1] // not drawn yet

	find[*w.SectionToggle](h)[0].Tapped(nil)
	h.p.UpdateIfChanged()
	if h.p.rebuilds == n {
		t.Error("a changed agenda was not redrawn after Later today was folded")
	}
}

// The engine fetches every check interval. A fetch that brings nothing new
// must not rebuild an open panel; only the refresh icon follows it.
func TestPopover_FetchWithNothingNewDoesNotRebuild(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	h.p.Update()
	n := h.p.rebuilds

	h.src.status = engine.StatusFetching
	h.p.Tick()
	if !h.p.refresh_btn.Busy {
		t.Error("the refresh icon is busy while the engine fetches")
	}
	h.p.UpdateIfChanged() // the tray's periodic refresh lands mid-fetch
	h.src.status = engine.StatusOK
	h.p.Tick()
	h.p.UpdateIfChanged()
	if got := h.p.rebuilds - n; got != 0 {
		t.Errorf("a fetch with nothing new led to %d rebuilds, want 0", got)
	}
	if h.p.refresh_btn.Busy {
		t.Error("the refresh icon is idle again after the fetch")
	}

	// A fetch that does bring something is drawn as it ends.
	h.src.status = engine.StatusFetching
	h.p.Tick()
	h.src.meetings = h.src.meetings[:len(h.src.meetings)-1]
	h.src.status = engine.StatusOK
	h.p.Tick()
	if got := h.p.rebuilds - n; got != 1 {
		t.Errorf("a fetch with a changed agenda led to %d rebuilds, want 1", got)
	}

	// So is one that fails.
	h.src.status, h.src.status_err = engine.StatusFetchFail, errors.New("offline")
	h.p.UpdateIfChanged()
	if got := h.p.rebuilds - n; got != 2 {
		t.Errorf("a failed fetch led to %d rebuilds, want 2", got)
	}
}

// A refresh the user asked for that brings nothing new does not rebuild
// either.
func TestPopover_ManualRefreshWithNothingNewDoesNotRebuild(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	h.p.Update()
	n := h.p.rebuilds
	h.p.refresh_btn.Tapped(nil)
	if !h.p.refresh_btn.Busy {
		t.Fatal("the refresh icon is busy during the refresh")
	}
	close(h.src.refresh_ch)
	(<-h.ui)()
	if got := h.p.rebuilds - n; got != 0 {
		t.Errorf("a refresh with nothing new led to %d rebuilds, want 0", got)
	}
	if h.p.refresh_btn.Busy || h.p.fetching {
		t.Error("the refresh icon is idle again after the refresh")
	}
}

// A timed pause that runs out is shown at the next tick, not up to half a
// minute later.
func TestPopover_TickNoticesPauseRunningOut(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	h.src.until = h.now.Add(30 * time.Minute)
	h.p.Update()
	n := h.p.rebuilds
	h.p.Tick()
	if h.p.rebuilds != n {
		t.Fatal("a tick during the pause rebuilt the panel")
	}
	h.src.until = time.Time{} // the engine reports the pause over
	h.p.Tick()
	if h.p.rebuilds != n+1 {
		t.Errorf("rebuilds = %d after the pause ran out, want 1", h.p.rebuilds-n)
	}
}
