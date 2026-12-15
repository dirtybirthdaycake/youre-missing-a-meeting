package calendar

import (
	"testing"
	"time"
)

// change_now is a fixed Tuesday morning; tests build meetings around it.
var change_now = time.Date(2026, time.December, 8, 9, 0, 0, 0, time.Local)

func opts() CompareOptions {
	return CompareOptions{Now: change_now, Window: 24 * time.Hour}
}

// mtg is a single meeting starting `in` from change_now.
func mtg(uid, summary string, in, length time.Duration) Meeting {
	start := change_now.Add(in)
	return Meeting{UID: uid, Summary: summary, Start: start, End: start.Add(length)}
}

// occ is one occurrence of a recurring meeting, identified by its original
// start, now at `in` from change_now.
func occ(uid, summary string, original, in time.Duration) Meeting {
	m := mtg(uid, summary, in, 30*time.Minute)
	m.occurrence = change_now.Add(original).UTC().Format("20060102T150405Z")
	return m
}

func baseline(t *testing.T, meetings ...Meeting) *Snapshot {
	t.Helper()
	snap, changes := CompareSnapshot(nil, meetings, opts())
	if len(changes) != 0 {
		t.Fatalf("baseline must not report changes, got %v", changes)
	}
	return &snap
}

func only_change(t *testing.T, changes []Change) Change {
	t.Helper()
	if len(changes) != 1 {
		t.Fatalf("got %d changes, want 1: %+v", len(changes), changes)
	}
	return changes[0]
}

func TestCompare_FirstFetchOnlyStoresSnapshot(t *testing.T) {
	snap, changes := CompareSnapshot(nil, []Meeting{mtg("a", "Standup", time.Hour, 30*time.Minute)}, opts())
	if len(changes) != 0 || len(snap.Entries) != 1 {
		t.Errorf("first fetch: %d changes, %d entries; want 0 and 1", len(changes), len(snap.Entries))
	}
}

func TestCompare_NoChange(t *testing.T) {
	m := mtg("a", "Standup", time.Hour, 30*time.Minute)
	_, changes := CompareSnapshot(baseline(t, m), []Meeting{m}, opts())
	if len(changes) != 0 {
		t.Errorf("unchanged feed reported %+v", changes)
	}
}

func TestCompare_Added(t *testing.T) {
	prev := baseline(t, mtg("a", "Standup", time.Hour, 30*time.Minute))
	added := mtg("b", "Design review", 5*time.Hour, 30*time.Minute)
	_, changes := CompareSnapshot(prev, []Meeting{mtg("a", "Standup", time.Hour, 30*time.Minute), added}, opts())
	c := only_change(t, changes)
	if c.Kind != ChangeAdded || c.Summary != "Design review" {
		t.Errorf("change = %+v", c)
	}
	if got := c.Text(change_now); got != "New: Design review today 2:00 PM–2:30 PM" {
		t.Errorf("Text = %q", got)
	}
}

func TestCompare_AddedOutsideWindowIgnored(t *testing.T) {
	prev := baseline(t, mtg("a", "Standup", time.Hour, 30*time.Minute))
	far := mtg("b", "Offsite", 72*time.Hour, time.Hour)
	_, changes := CompareSnapshot(prev, []Meeting{mtg("a", "Standup", time.Hour, 30*time.Minute), far}, opts())
	if len(changes) != 0 {
		t.Errorf("meeting outside the window reported: %+v", changes)
	}
}

func TestCompare_Moved(t *testing.T) {
	prev := baseline(t, mtg("a", "Standup", time.Hour, 30*time.Minute))
	moved := mtg("a", "Standup", 90*time.Minute, 30*time.Minute)
	_, changes := CompareSnapshot(prev, []Meeting{moved}, opts())
	c := only_change(t, changes)
	if c.Kind != ChangeMoved || !c.PrevStart.Equal(change_now.Add(time.Hour)) {
		t.Errorf("change = %+v", c)
	}
	if got := c.Text(change_now); got != "Moved: Standup today 10:00 AM → 10:30 AM" {
		t.Errorf("Text = %q", got)
	}
	if len(c.Keys) != 1 || c.Keys[0] != mtg("a", "", time.Hour, 0).Key() {
		t.Errorf("moved change should carry the old key, got %v", c.Keys)
	}
}

func TestCompare_MovedWithNewLengthAndDay(t *testing.T) {
	prev := baseline(t, mtg("a", "1:1", time.Hour, 30*time.Minute))
	moved := mtg("a", "1:1", 25*time.Hour, time.Hour)
	c := only_change(t, func() []Change { _, ch := CompareSnapshot(prev, []Meeting{moved}, opts()); return ch }())
	want := "Moved: 1:1 today 10:00 AM–10:30 AM → tomorrow 10:00 AM–11:00 AM"
	if got := c.Text(change_now); got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}
}

func TestCompare_MovedOutOfWindowStillReported(t *testing.T) {
	prev := baseline(t, mtg("a", "Review", 2*time.Hour, 30*time.Minute))
	_, changes := CompareSnapshot(prev, []Meeting{mtg("a", "Review", 72*time.Hour, 30*time.Minute)}, opts())
	if only_change(t, changes).Kind != ChangeMoved {
		t.Error("a meeting moved away from the window is still news")
	}
}

// A moved occurrence of a recurring meeting must match its old self by
// RECURRENCE-ID, not read as one deletion plus one addition.
func TestCompare_MovedOccurrenceMatchedByRecurrenceID(t *testing.T) {
	prev := baseline(t,
		occ("series", "Standup", time.Hour, time.Hour),
		occ("series", "Standup", 25*time.Hour, 25*time.Hour),
	)
	_, changes := CompareSnapshot(prev, []Meeting{
		occ("series", "Standup", time.Hour, 90*time.Minute), // this one moved
		occ("series", "Standup", 25*time.Hour, 25*time.Hour),
	}, opts())
	if only_change(t, changes).Kind != ChangeMoved {
		t.Errorf("want one move, got %+v", changes)
	}
}

func TestCompare_CancelledNeedsTwoFetches(t *testing.T) {
	keep := mtg("a", "Standup", time.Hour, 30*time.Minute)
	gone := mtg("b", "1:1", 6*time.Hour, 30*time.Minute)
	prev := baseline(t, keep, gone)

	snap, changes := CompareSnapshot(prev, []Meeting{keep}, opts())
	if len(changes) != 0 {
		t.Fatalf("first absence must not be reported yet: %+v", changes)
	}
	if len(snap.Entries) != 2 {
		t.Fatalf("missing meeting should stay in the snapshot, got %d entries", len(snap.Entries))
	}

	_, changes = CompareSnapshot(&snap, []Meeting{keep}, opts())
	c := only_change(t, changes)
	if c.Kind != ChangeCancelled {
		t.Errorf("change = %+v", c)
	}
	if got := c.Text(change_now); got != "Cancelled: 1:1 today at 3:00 PM" {
		t.Errorf("Text = %q", got)
	}
	if len(c.Keys) != 1 || c.Keys[0] != gone.Key() {
		t.Errorf("cancellation should carry the old key for snooze cleanup, got %v", c.Keys)
	}
}

func TestCompare_ReappearingMeetingNotCancelled(t *testing.T) {
	keep := mtg("a", "Standup", time.Hour, 30*time.Minute)
	flaky := mtg("b", "1:1", 6*time.Hour, 30*time.Minute)
	prev := baseline(t, keep, flaky)
	snap, _ := CompareSnapshot(prev, []Meeting{keep}, opts())
	snap, changes := CompareSnapshot(&snap, []Meeting{keep, flaky}, opts())
	if len(changes) != 0 {
		t.Fatalf("a meeting that came back is not a change: %+v", changes)
	}
	for _, e := range snap.Entries {
		if e.Missing != 0 {
			t.Errorf("entry %s still marked missing", e.MatchID)
		}
	}
	// Missing once more must again wait for confirmation.
	_, changes = CompareSnapshot(&snap, []Meeting{keep}, opts())
	if len(changes) != 0 {
		t.Errorf("missing counter was not reset: %+v", changes)
	}
}

func TestCompare_EmptyFetchIsNotMassCancellation(t *testing.T) {
	prev := baseline(t, mtg("a", "Standup", time.Hour, 30*time.Minute), mtg("b", "1:1", 2*time.Hour, 30*time.Minute))
	snap, changes := CompareSnapshot(prev, nil, opts())
	if len(changes) != 0 {
		t.Fatalf("empty fetch reported %+v", changes)
	}
	snap, changes = CompareSnapshot(&snap, nil, opts())
	if len(changes) != 0 || len(snap.Entries) != 2 {
		t.Errorf("repeated empty fetches: %d changes, %d entries; want 0 and 2", len(changes), len(snap.Entries))
	}
}

func TestCompare_MostOfSnapshotVanishingIsFeedProblem(t *testing.T) {
	all := []Meeting{
		mtg("a", "A", 1*time.Hour, 30*time.Minute),
		mtg("b", "B", 2*time.Hour, 30*time.Minute),
		mtg("c", "C", 3*time.Hour, 30*time.Minute),
		mtg("d", "D", 4*time.Hour, 30*time.Minute),
		mtg("e", "E", 5*time.Hour, 30*time.Minute),
	}
	prev := baseline(t, all...)
	snap, changes := CompareSnapshot(prev, all[:2], opts())
	snap, more := CompareSnapshot(&snap, all[:2], opts())
	if len(changes)+len(more) != 0 {
		t.Errorf("3 of 5 vanishing must not alert: %+v %+v", changes, more)
	}
	if len(snap.Entries) != 5 {
		t.Errorf("snapshot should be kept as it was, got %d entries", len(snap.Entries))
	}
}

func TestCompare_EndedMeetingsIgnored(t *testing.T) {
	past := mtg("old", "Earlier", -2*time.Hour, 30*time.Minute)
	keep := mtg("a", "Standup", time.Hour, 30*time.Minute)
	prev := &Snapshot{Entries: []SnapshotEntry{
		{MatchID: "old", UID: "old", Summary: "Earlier", Start: past.Start, End: past.End, Missing: 1},
	}}
	prev.Entries = append(prev.Entries, baseline(t, keep).Entries...)
	snap, changes := CompareSnapshot(prev, []Meeting{keep}, opts())
	if len(changes) != 0 {
		t.Errorf("an ended meeting must not be reported: %+v", changes)
	}
	if len(snap.Entries) != 1 {
		t.Errorf("ended meetings should be dropped from the snapshot, got %d", len(snap.Entries))
	}
}

func TestCompare_RenameAndLocationOnlyWithDetails(t *testing.T) {
	before := mtg("a", "Standup", time.Hour, 30*time.Minute)
	after := before
	after.Summary = "Daily standup"
	after.Location = "Room 4"
	prev := baseline(t, before)

	if _, changes := CompareSnapshot(prev, []Meeting{after}, opts()); len(changes) != 0 {
		t.Errorf("renames are off by default, got %+v", changes)
	}

	o := opts()
	o.Details = true
	_, changes := CompareSnapshot(prev, []Meeting{after}, o)
	if len(changes) != 2 {
		t.Fatalf("want rename and location change, got %+v", changes)
	}
	texts := changes[0].Text(change_now) + " | " + changes[1].Text(change_now)
	want := "Renamed: Standup → Daily standup today at 10:00 AM | Location changed: Daily standup today at 10:00 AM is now Room 4"
	if texts != want {
		t.Errorf("texts = %q, want %q", texts, want)
	}
}

func TestCompare_SeriesMoveIsOneAlert(t *testing.T) {
	o := opts()
	o.Window = 72 * time.Hour
	prev, _ := CompareSnapshot(nil, []Meeting{
		occ("series", "Standup", time.Hour, time.Hour),
		occ("series", "Standup", 25*time.Hour, 25*time.Hour),
		occ("series", "Standup", 49*time.Hour, 49*time.Hour),
	}, o)
	_, changes := CompareSnapshot(&prev, []Meeting{
		occ("series", "Standup", time.Hour, 90*time.Minute),
		occ("series", "Standup", 25*time.Hour, 25*time.Hour+30*time.Minute),
		occ("series", "Standup", 49*time.Hour, 49*time.Hour+30*time.Minute),
	}, o)
	c := only_change(t, changes)
	if c.Kind != ChangeMoved || c.Count != 3 || len(c.Keys) != 3 {
		t.Errorf("change = %+v", c)
	}
	if got := c.Text(change_now); got != "Moved: Standup today 10:00 AM → 10:30 AM (3 occurrences)" {
		t.Errorf("Text = %q", got)
	}
}

func TestCompare_FreeBusyWording(t *testing.T) {
	block := mtg("freebusy-0-1-2", "Busy block on Work", time.Hour, 30*time.Minute)
	block.IsFreeBusy = true
	moved := mtg("freebusy-0-3-4", "Busy block on Work", 2*time.Hour, 30*time.Minute)
	moved.IsFreeBusy = true

	prev := baseline(t, block)
	snap, changes := CompareSnapshot(prev, []Meeting{moved}, opts())
	if got := only_change(t, changes).Text(change_now); got != "New or moved: Busy block on Work today 11:00 AM–11:30 AM" {
		t.Errorf("added block Text = %q", got)
	}
	_, changes = CompareSnapshot(&snap, []Meeting{moved}, opts())
	if got := only_change(t, changes).Text(change_now); got != "Cancelled or moved: Busy block on Work today at 10:00 AM" {
		t.Errorf("cancelled block Text = %q", got)
	}
}

func TestDayWord(t *testing.T) {
	cases := map[time.Duration]string{
		time.Hour:      "today",
		20 * time.Hour: "tomorrow",
		50 * time.Hour: "Thu Dec 10",
	}
	for in, want := range cases {
		if got := day_word(change_now.Add(in), change_now); got != want {
			t.Errorf("day_word(+%v) = %q, want %q", in, got, want)
		}
	}
}

// TestChangeText_InNowZone checks that times saved in another zone (as a
// snapshot read back from disk is) are shown in now's zone.
func TestChangeText_InNowZone(t *testing.T) {
	tokyo := time.FixedZone("JST", 9*3600)
	berlin := time.FixedZone("CET", 3600)
	now := time.Date(2026, time.December, 8, 9, 0, 0, 0, berlin)
	c := Change{
		Kind:      ChangeMoved,
		Summary:   "Standup",
		PrevStart: time.Date(2026, time.December, 8, 18, 0, 0, 0, tokyo), // 10:00 CET
		PrevEnd:   time.Date(2026, time.December, 8, 18, 30, 0, 0, tokyo),
		Start:     time.Date(2026, time.December, 8, 11, 0, 0, 0, berlin),
		End:       time.Date(2026, time.December, 8, 11, 30, 0, 0, berlin),
	}
	if got, want := c.Text(now), "Moved: Standup today 10:00 AM → 11:00 AM"; got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}
	if in := c.In(tokyo); in.Start.Location() != tokyo || in.PrevEnd.Location() != tokyo {
		t.Error("In did not move every time")
	}
	if in := (Change{}).In(tokyo); !in.PrevStart.IsZero() {
		t.Error("In changed a zero time")
	}
}

func declined(m Meeting) Meeting {
	m.Response = ResponseDeclined
	return m
}

func TestCompare_DeclinedMeetingsNeverAlert(t *testing.T) {
	// Appearing already declined: no "added".
	_, changes := CompareSnapshot(baseline(t), []Meeting{declined(mtg("a", "Standup", time.Hour, 30*time.Minute))}, opts())
	if len(changes) != 0 {
		t.Errorf("new declined meeting reported %+v", changes)
	}

	// A declined meeting that moves, is renamed or changes location: silent.
	d := declined(mtg("a", "Standup", time.Hour, 30*time.Minute))
	base := baseline(t, d)
	moved := declined(mtg("a", "Standup 2", 2*time.Hour, 30*time.Minute))
	moved.Location = "Room 1"
	o := opts()
	o.Details = true
	if _, changes = CompareSnapshot(base, []Meeting{moved}, o); len(changes) != 0 {
		t.Errorf("declined meeting change reported %+v", changes)
	}

	// A declined meeting that goes away: no "cancelled".
	other := mtg("b", "Other", 3*time.Hour, 30*time.Minute)
	base = baseline(t, d, other)
	next, _ := CompareSnapshot(base, []Meeting{other}, opts())
	if _, changes = CompareSnapshot(&next, []Meeting{other}, opts()); len(changes) != 0 {
		t.Errorf("declined meeting removal reported %+v", changes)
	}
}

func TestCompare_DecliningIsNotACancellation(t *testing.T) {
	a := mtg("a", "Standup", time.Hour, 30*time.Minute)
	b := mtg("b", "Other", 3*time.Hour, 30*time.Minute)
	base := baseline(t, a, b)
	// The owner declines a: it stays in the feed, flagged, and stays quiet,
	// however many fetches pass.
	snap := base
	for i := 0; i < 3; i++ {
		next, changes := CompareSnapshot(snap, []Meeting{declined(a), b}, opts())
		if len(changes) != 0 {
			t.Fatalf("fetch %d: declining reported %+v", i, changes)
		}
		snap = &next
	}
	if !snap.Entries[0].Declined {
		t.Errorf("declined entry not flagged: %+v", snap.Entries)
	}
}

func TestCompare_DeclinedUsesMyEmail(t *testing.T) {
	m := mtg("a", "Standup", time.Hour, 30*time.Minute)
	m.attendance = map[string]Response{"me@example.com": ResponseDeclined}
	o := opts()
	o.MyEmail = "me@example.com"
	snap, _ := CompareSnapshot(nil, []Meeting{m}, o)
	if !snap.Entries[0].Declined {
		t.Errorf("MyEmail's decline not recorded")
	}
	o.MyEmail = "other@example.com"
	snap, _ = CompareSnapshot(nil, []Meeting{m}, o)
	if snap.Entries[0].Declined {
		t.Errorf("another address's decline recorded")
	}
}

// TestCompare_ComingIntoReachIsNotAdded checks a meeting that was past the
// previous snapshot's reach is not reported as new when it comes into view:
// with the window as wide as the reach, every recurring meeting's next
// occurrence used to alert "New" as the reach moved on, and so did the whole
// far end of the window after a long feed outage.
func TestCompare_ComingIntoReachIsNotAdded(t *testing.T) {
	o := opts()
	o.Until = change_now.Add(20 * time.Hour)
	prev, _ := CompareSnapshot(nil, []Meeting{mtg("a", "Standup", time.Hour, 30*time.Minute)}, o)
	if !prev.Until.Equal(o.Until) {
		t.Fatalf("first snapshot Until = %v, want %v", prev.Until, o.Until)
	}

	later := o
	later.Now = change_now.Add(time.Hour)
	later.Until = change_now.Add(25 * time.Hour)
	beyond := mtg("b", "Weekly", 22*time.Hour, 30*time.Minute) // past prev.Until, inside the window
	within := mtg("c", "New one", 3*time.Hour, 30*time.Minute) // inside prev.Until: a real addition
	next, changes := CompareSnapshot(&prev, []Meeting{mtg("a", "Standup", time.Hour, 30*time.Minute), beyond, within}, later)
	c := only_change(t, changes)
	if c.Kind != ChangeAdded || c.UID != "c" {
		t.Fatalf("change = %+v, want only c added", c)
	}
	if !next.Until.Equal(later.Until) || len(next.Entries) != 3 {
		t.Fatalf("next = %+v, want Until %v and all three entries", next, later.Until)
	}

	// A snapshot without Until (written by an older version) keeps the
	// old behaviour.
	legacy := Snapshot{Entries: prev.Entries}
	_, changes = CompareSnapshot(&legacy, []Meeting{mtg("a", "Standup", time.Hour, 30*time.Minute), beyond}, later)
	if c := only_change(t, changes); c.UID != "b" {
		t.Fatalf("legacy snapshot: change = %+v, want b added", c)
	}

	// A feed problem keeps the old snapshot, with its reach.
	kept, _ := CompareSnapshot(&prev, nil, later)
	if !kept.Until.Equal(prev.Until) {
		t.Fatalf("kept Until = %v, want %v", kept.Until, prev.Until)
	}
}
