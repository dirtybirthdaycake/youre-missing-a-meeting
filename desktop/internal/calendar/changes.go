package calendar

import (
	"fmt"
	"sort"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/clockfmt"
)

// ChangeKind is what happened to a meeting between two fetches.
type ChangeKind string

const (
	ChangeAdded           ChangeKind = "added"
	ChangeMoved           ChangeKind = "moved"
	ChangeCancelled       ChangeKind = "cancelled"
	ChangeRenamed         ChangeKind = "renamed"
	ChangeLocationChanged ChangeKind = "location_changed"
)

// min_entries_for_vanish_check is the smallest snapshot the "more than half
// vanished" guard applies to. Below it, one cancellation is already half.
const min_entries_for_vanish_check = 4

// SnapshotEntry is one meeting as it looked at the last successful fetch.
type SnapshotEntry struct {
	MatchID    string    `json:"id"`
	Key        string    `json:"key"`
	UID        string    `json:"uid"`
	Summary    string    `json:"summary"`
	Location   string    `json:"location,omitempty"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	IsFreeBusy bool      `json:"free_busy,omitempty"`
	// Declined is set when the owner declined the meeting. Declined meetings
	// stay in the snapshot, so declining one is not mistaken for a
	// cancellation, but they never produce a change alert.
	Declined bool `json:"declined,omitempty"`
	// Missing counts consecutive successful fetches the meeting was absent
	// from. A disappearance is reported only once it reaches 2.
	Missing int `json:"missing,omitempty"`
}

// Snapshot is the stored view of one calendar's upcoming meetings.
type Snapshot struct {
	Entries []SnapshotEntry `json:"entries"`
	// Until is how far ahead the meetings it was taken from reached; zero
	// when not known (a snapshot written before it was recorded). A meeting
	// starting after it was never visible, so it is not "added" when it
	// comes into view.
	Until time.Time `json:"until,omitzero"`
}

// Change is one alert-worthy difference. Changes to several occurrences of
// one recurring meeting are folded into one Change with Count > 1.
type Change struct {
	Kind        ChangeKind
	UID         string
	Summary     string
	Start, End  time.Time // the meeting as it is now (as it was, if cancelled)
	PrevStart   time.Time // moved only
	PrevEnd     time.Time // moved only
	PrevSummary string    // renamed only
	Location    string    // location_changed only
	IsFreeBusy  bool
	CalendarIdx int
	Count       int
	// Keys are the Meeting.Key values of the old occurrences, so snoozes on
	// a cancelled meeting can be dropped.
	Keys []string
}

// CompareOptions controls CompareSnapshot.
type CompareOptions struct {
	Now         time.Time
	Window      time.Duration // only meetings starting within this are reported
	Details     bool          // also report renames and location changes
	CalendarIdx int
	// MyEmail is the address whose answer decides whether a meeting is
	// declined, as in ResponseFor; "" uses the feed owner's answer.
	MyEmail string
	// Until is how far ahead meetings reaches (the end of the window it was
	// expanded over); zero when not known.
	Until time.Time
}

// CompareSnapshot compares a calendar's fresh meetings with its previous
// snapshot and returns the next snapshot plus the changes worth an alert.
// Meetings the owner declined are tracked but never alerted on, whether they
// appear, move, change or go away.
//
// prev == nil means there is no usable baseline (first fetch, or the
// calendar's settings changed): the fresh list becomes the snapshot and
// nothing is reported. An empty fetch, or one where more than half of a
// sizeable snapshot vanished at once, is treated as a feed problem: the old
// snapshot is kept and nothing is reported. A meeting has to be missing from
// two successful fetches in a row before it is reported as cancelled.
func CompareSnapshot(prev *Snapshot, meetings []Meeting, opts CompareOptions) (Snapshot, []Change) {
	now := opts.Now
	current := live_entries(meetings, now, opts.MyEmail)
	if prev == nil {
		return Snapshot{Entries: current, Until: opts.Until}, nil
	}

	var old []SnapshotEntry
	for _, e := range prev.Entries {
		if e.End.After(now) {
			old = append(old, e)
		}
	}
	kept := Snapshot{Entries: old, Until: prev.Until}
	if len(current) == 0 && len(old) > 0 {
		return kept, nil
	}

	by_id := make(map[string]SnapshotEntry, len(current))
	for _, e := range current {
		by_id[e.MatchID] = e
	}
	old_ids := make(map[string]bool, len(old))
	vanished := 0
	for _, e := range old {
		old_ids[e.MatchID] = true
		if _, ok := by_id[e.MatchID]; !ok {
			vanished++
		}
	}
	if len(old) >= min_entries_for_vanish_check && vanished*2 > len(old) {
		return kept, nil
	}

	in_window := func(start, end time.Time) bool {
		return end.After(now) && !start.After(now.Add(opts.Window))
	}

	var changes []Change
	next := Snapshot{Entries: current, Until: opts.Until}

	// unseen: a meeting past the previous snapshot's reach. It comes into
	// view as the reach moves on, which is not an addition (a recurring
	// meeting's next occurrence, or anything after a long feed outage).
	unseen := func(start time.Time) bool {
		return !prev.Until.IsZero() && start.After(prev.Until)
	}
	for _, cur := range current {
		if !old_ids[cur.MatchID] && !cur.Declined && !unseen(cur.Start) {
			if in_window(cur.Start, cur.End) {
				changes = append(changes, change_from(ChangeAdded, cur, opts.CalendarIdx))
			}
		}
	}
	for _, was := range old {
		cur, ok := by_id[was.MatchID]
		if !ok {
			was.Missing++
			if was.Missing < 2 {
				next.Entries = append(next.Entries, was)
				continue
			}
			if in_window(was.Start, was.End) && !was.Declined {
				changes = append(changes, change_from(ChangeCancelled, was, opts.CalendarIdx))
			}
			continue
		}
		relevant := in_window(cur.Start, cur.End) || in_window(was.Start, was.End)
		if !relevant || cur.Declined {
			continue
		}
		if !cur.Start.Equal(was.Start) || !cur.End.Equal(was.End) {
			c := change_from(ChangeMoved, cur, opts.CalendarIdx)
			c.PrevStart, c.PrevEnd = was.Start, was.End
			c.Keys = []string{was.Key}
			changes = append(changes, c)
		}
		if opts.Details && cur.Summary != was.Summary {
			c := change_from(ChangeRenamed, cur, opts.CalendarIdx)
			c.PrevSummary = was.Summary
			changes = append(changes, c)
		}
		if opts.Details && cur.Location != was.Location {
			c := change_from(ChangeLocationChanged, cur, opts.CalendarIdx)
			c.Location = cur.Location
			changes = append(changes, c)
		}
	}

	sort.SliceStable(next.Entries, func(i, j int) bool { return next.Entries[i].Start.Before(next.Entries[j].Start) })
	return next, summarize(changes)
}

// live_entries turns meetings that have not yet ended into snapshot entries.
func live_entries(meetings []Meeting, now time.Time, my_email string) []SnapshotEntry {
	out := make([]SnapshotEntry, 0, len(meetings))
	seen := make(map[string]bool, len(meetings))
	for _, m := range meetings {
		if !m.End.After(now) {
			continue
		}
		id := m.MatchID()
		if seen[id] {
			// A feed that reuses a UID for unrelated single events: tell
			// them apart by start rather than lose one.
			id += "@" + m.Start.UTC().Format(time.RFC3339)
		}
		seen[id] = true
		out = append(out, SnapshotEntry{
			MatchID:    id,
			Key:        m.Key(),
			UID:        m.UID,
			Summary:    m.Summary,
			Location:   m.Location,
			Start:      m.Start,
			End:        m.End,
			IsFreeBusy: m.IsFreeBusy,
			Declined:   m.Declined(my_email),
		})
	}
	return out
}

func change_from(kind ChangeKind, e SnapshotEntry, cal_idx int) Change {
	return Change{
		Kind:        kind,
		UID:         e.UID,
		Summary:     e.Summary,
		Start:       e.Start,
		End:         e.End,
		IsFreeBusy:  e.IsFreeBusy,
		CalendarIdx: cal_idx,
		Count:       1,
		Keys:        []string{e.Key},
	}
}

// summarize folds changes of the same kind to the same recurring meeting
// (same UID) into one, keeping the earliest occurrence's details.
func summarize(changes []Change) []Change {
	sort.SliceStable(changes, func(i, j int) bool { return changes[i].Start.Before(changes[j].Start) })
	type group_key struct {
		kind ChangeKind
		uid  string
	}
	index := map[group_key]int{}
	var out []Change
	for _, c := range changes {
		k := group_key{c.Kind, c.UID}
		if i, ok := index[k]; ok {
			out[i].Count++
			out[i].Keys = append(out[i].Keys, c.Keys...)
			continue
		}
		index[k] = len(out)
		out = append(out, c)
	}
	return out
}

// In returns c with its times in loc. Snapshot times come back from disk in
// whatever zone they were saved in, so callers put them in the display zone
// before formatting.
func (c Change) In(loc *time.Location) Change {
	in := func(t time.Time) time.Time {
		if t.IsZero() {
			return t
		}
		return t.In(loc)
	}
	c.Start, c.End = in(c.Start), in(c.End)
	c.PrevStart, c.PrevEnd = in(c.PrevStart), in(c.PrevEnd)
	return c
}

// Text is the alert line, e.g. "Moved: Standup 10:00 AM → 10:30 AM". Times
// are shown in now's zone.
func (c Change) Text(now time.Time) string {
	c = c.In(now.Location())
	var s string
	switch c.Kind {
	case ChangeAdded:
		label := "New"
		if c.IsFreeBusy {
			// A block has no identity beyond its slot, so a moved block
			// arrives as a cancellation plus an addition.
			label = "New or moved"
		}
		s = fmt.Sprintf("%s: %s %s %s", label, c.Summary, day_word(c.Start, now), clock_range(c.Start, c.End))
	case ChangeCancelled:
		label := "Cancelled"
		if c.IsFreeBusy {
			label = "Cancelled or moved"
		}
		s = fmt.Sprintf("%s: %s %s at %s", label, c.Summary, day_word(c.Start, now), clockfmt.Clock(c.Start))
	case ChangeMoved:
		s = "Moved: " + c.Summary + " " + moved_text(c, now)
	case ChangeRenamed:
		s = fmt.Sprintf("Renamed: %s → %s %s at %s", c.PrevSummary, c.Summary, day_word(c.Start, now), clockfmt.Clock(c.Start))
	case ChangeLocationChanged:
		where := c.Location
		if where == "" {
			where = "no location"
		}
		s = fmt.Sprintf("Location changed: %s %s at %s is now %s", c.Summary, day_word(c.Start, now), clockfmt.Clock(c.Start), where)
	default:
		s = string(c.Kind) + ": " + c.Summary
	}
	if c.Count > 1 {
		s += fmt.Sprintf(" (%d occurrences)", c.Count)
	}
	return s
}

// moved_text shows only the start times when the length is unchanged.
func moved_text(c Change, now time.Time) string {
	same_length := c.End.Sub(c.Start) == c.PrevEnd.Sub(c.PrevStart)
	from := clockfmt.Clock(c.PrevStart)
	to := clockfmt.Clock(c.Start)
	if !same_length {
		from = clock_range(c.PrevStart, c.PrevEnd)
		to = clock_range(c.Start, c.End)
	}
	if !same_day(c.PrevStart, c.Start) {
		return fmt.Sprintf("%s %s → %s %s", day_word(c.PrevStart, now), from, day_word(c.Start, now), to)
	}
	return fmt.Sprintf("%s %s → %s", day_word(c.Start, now), from, to)
}

func clock_range(start, end time.Time) string {
	return clockfmt.Range(start, end)
}

// day_word is "today", "tomorrow" or a short date, relative to now.
func day_word(t, now time.Time) string {
	t = t.In(now.Location())
	if same_day(t, now) {
		return "today"
	}
	if same_day(t, now.AddDate(0, 0, 1)) {
		return "tomorrow"
	}
	return t.Format("Mon Jan 2")
}

func same_day(a, b time.Time) bool {
	b = b.In(a.Location())
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}
