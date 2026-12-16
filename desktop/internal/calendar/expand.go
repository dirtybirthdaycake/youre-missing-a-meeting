package calendar

import (
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/teambition/rrule-go"
)

// Recurrence expansion is bounded. A feed is outside input: whoever can put
// an event in the calendar (an invitation is enough) chooses its RRULE, and
// rrule-go sets no limits of its own. Unbounded, one event could make it
// loop forever (FREQ=HOURLY;INTERVAL=2;BYHOUR=1 from an even hour never
// reaches hour 1), walk to the year 9999 a second at a time looking for a
// day that never comes (FREQ=SECONDLY;BYMONTH=2;BYMONTHDAY=30), step through
// billions of seconds to reach the window (FREQ=SECONDLY from 2000) or yield
// millions of occurrences (FREQ=SECONDLY over the window: about four
// million, 5 GB). The engine sends nothing while a parse runs, so every
// calendar's reminders stopped. A rule rrule-go cannot expand within these
// limits is read as its first occurrence alone, as an unreadable rule is.
// Calendar apps write none of them: they repeat daily at most.
const (
	// max_rule_steps bounds the occurrences one series is stepped through,
	// before the window and inside it. A daily series begun in 1900 takes
	// about 46,000.
	max_rule_steps = 100_000
	// max_rule_work bounds the times of day rrule-go tries for one series
	// that repeats hourly or more often, as it looks for the ones BYHOUR,
	// BYMINUTE and BYSECOND allow: a few milliseconds' work. Each step of
	// FREQ=SECONDLY;BYHOUR=9;BYMINUTE=0;BYSECOND=0 tries 86,400.
	max_rule_work = 10_000_000
	// max_series_occurrences bounds what one series adds: an hourly series
	// over Parse's default window (455 days) adds about 11,000.
	max_series_occurrences = 20_000
	// max_rule_interval bounds INTERVAL. Larger ones repeat less than once a
	// lifetime even by the second, and overflow rrule-go's arithmetic.
	max_rule_interval = 1_000_000
	// max_setpos bounds BYSETPOS, which rrule-go applies to every day it
	// steps through, matched or not, up to the year 9999.
	max_setpos = 16
	// max_burst bounds the occurrences one step of a daily or coarser rule
	// makes, all at once and before any is looked at: every BYHOUR,
	// BYMINUTE and BYSECOND on every day of a year is 31 million.
	max_burst = 100_000
	// max_filtered_cycle bounds the times of day a rule that repeats hourly
	// or more often may step through each day when it also picks days
	// (BYDAY, BYMONTH, BYMONTHDAY, BYYEARDAY, BYWEEKNO): rrule-go tries them
	// on every day it rejects, up to the year 9999 when no day matches.
	// 24 is every hour, and half a second to reach 9999; by the minute or
	// second, that took a minute or hours.
	max_filtered_cycle = 24
)

// max_expanded bounds what all the series of one feed add: 2,000 daily
// series over the engine's 46-day window add 92,000. A var so tests can
// lower it.
var max_expanded = 100_000

// expand_time_limit bounds the time one parse spends on recurrences. Real
// feeds take milliseconds. A series whose BY parts never match (February
// 30) costs rrule-go a fraction of a second, as it looks for an occurrence
// until the year 9999; a feed made of them would otherwise take hours. A
// var so tests can shorten it.
var expand_time_limit = 10 * time.Second

// expand_clock is time.Now; tests replace it.
var expand_clock = time.Now

// ErrFeedTooComplex means the feed's recurring events went past the limits
// above. The feed is not read rather than read in part: a partial read
// would announce the meetings left out as cancelled.
var ErrFeedTooComplex = errors.New("the feed's recurring events are too many or too costly to expand")

// expansion_budget is what one parse may still spend on recurrences.
type expansion_budget struct {
	deadline time.Time
	left     int // occurrences the remaining series may add
}

func new_expansion_budget() *expansion_budget {
	return &expansion_budget{deadline: expand_clock().Add(expand_time_limit), left: max_expanded}
}

func (b *expansion_budget) expired() bool {
	return expand_clock().After(b.deadline)
}

// Default expansion window for Parse and ParseIn, whose callers name no
// window: wide enough for a settings preview or a test with fixed dates.
// The engine passes its own, much narrower, window to ParseWindow.
const (
	default_lookback = 365 * 24 * time.Hour // 1 year back
	default_horizon  = 90 * 24 * time.Hour  // 90 days ahead
)

// default_window is the expansion window Parse and ParseIn use at now.
func default_window(now time.Time) (from, until time.Time) {
	return now.Add(-default_lookback), now.Add(default_horizon)
}

// expand_recurrences takes the raw parsed events (which may include recurring
// master events and per-occurrence overrides) and returns a flat list of
// individual occurrences, deduplicated by UID+start-time. It expands within
// the default window around the current time.
func expand_recurrences(events []raw_event) []raw_event {
	from, until := default_window(time.Now())
	return expand_recurrences_in(events, from, until)
}

// expand_recurrences_in is expand_recurrences with an explicit window: it emits
// the occurrences that overlap [from, until], i.e. that end after from and
// start no later than until. Single events are passed through untouched.
// A feed past the expansion limits yields nothing; ParseWindow reports it.
func expand_recurrences_in(events []raw_event, from, until time.Time) []raw_event {
	out, _ := expand_window(events, from, until)
	return out
}

// expand_window is expand_recurrences_in, failing with ErrFeedTooComplex when
// the feed's series go past the expansion limits.
func expand_window(events []raw_event, from, until time.Time) ([]raw_event, error) {
	budget := new_expansion_budget()
	// Separate masters (they have an RRULE or RDATEs) from overrides (they
	// have a RECURRENCE-ID).
	type masterKey struct{ uid string }
	masters := map[masterKey]raw_event{}
	overrides := map[string][]raw_event{} // keyed by uid
	singles := []raw_event{}

	for _, ev := range events {
		if !ev.recurrence_id.IsZero() {
			ev.original_start = ev.recurrence_id
			overrides[ev.uid] = append(overrides[ev.uid], ev)
			continue
		}
		if ev.rrule != "" || len(ev.rdates) > 0 {
			masters[masterKey{ev.uid}] = ev
			continue
		}
		singles = append(singles, ev)
	}

	var out []raw_event
	out = append(out, singles...)

	// Expand each master.
	for _, master := range masters {
		// An occurrence that starts before from can still be running at
		// from, so the rule is expanded from one event length earlier.
		lo := from
		if d := master.end.Sub(master.start); d > 0 {
			lo = from.Add(-d)
		}
		in_window := func(t time.Time) bool {
			return !t.Before(lo) && !t.After(until)
		}
		occurrences, err := expand_master(master, lo, until, budget)
		if err != nil {
			return nil, err
		}
		for _, occ := range occurrences {
			// Apply override if one exists for this start time.
			occ = apply_override(occ, overrides[master.uid])
			out = append(out, occ)
		}

		// An occurrence originally scheduled outside the window but moved
		// into it (so that it overlaps the window) has no generated
		// occurrence to replace, so emit it as is (#98).
		// Overrides whose RECURRENCE-ID lies inside the window were either
		// swapped in above or point at an occurrence the rule does not
		// produce (e.g. one removed by EXDATE), so they are left alone.
		for _, ov := range overrides[master.uid] {
			if !in_window(ov.recurrence_id) && !ov.start.After(until) && !ov.end.Before(from) {
				out = append(out, ov)
			}
		}
	}

	// Also emit overrides whose master we didn't see (edge case).
	seen := map[string]bool{}
	for _, ev := range masters {
		seen[ev.uid] = true
	}
	for uid, ovs := range overrides {
		if !seen[uid] {
			out = append(out, ovs...)
		}
	}

	dedup(&out)
	return out, nil
}

// expandMaster is expand_master with a budget of its own.
func expandMaster(master raw_event, from, until time.Time) []raw_event {
	out, _ := expand_master(master, from, until, new_expansion_budget())
	return out
}

// expand_master lists the occurrences of master that start in [from, until],
// within the expansion limits. A series that goes past its own limits is read
// as its first occurrence alone; ErrFeedTooComplex means the feed as a whole
// went past them.
func expand_master(master raw_event, from, until time.Time, budget *expansion_budget) (out []raw_event, err error) {
	// rrule-go panics on some rules a feed can hold: an index out of range
	// for "the tenth Friday" of a month (FREQ=MONTHLY;BYDAY=10FR), or for a
	// series that starts in the year 0. Nothing above recovers, so one
	// invitation took the app or ymmd down on every fetch. Such a rule is
	// read as its first occurrence, as an unreadable one is.
	defer func() {
		if recover() != nil {
			out, err = []raw_event{master}, nil
		}
	}()
	if budget.expired() {
		return nil, ErrFeedTooComplex
	}
	set := rrule.Set{}
	limit := max_rule_steps
	if master.rrule != "" {
		r, steps, ok := bounded_rule(master.rrule, master.start, from)
		if !ok {
			// Unreadable, or past the limits: a single event.
			return []raw_event{master}, nil
		}
		limit = steps
		until_in_zone(r, master.rrule, master.start.Location())
		set.RRule(r)
	} else {
		// No rule: the event happens at its start and on each RDATE (#206).
		set.RDate(master.start)
	}
	for _, rdate := range master.rdates {
		set.RDate(rdate)
	}
	for _, exdt := range master.exdates {
		set.ExDate(exdt)
	}

	// This is set.Between(from, until, true), counted as it goes.
	var times []time.Time
	next := set.Iterator()
	for steps := 0; ; steps++ {
		if steps == limit || len(times) > max_series_occurrences {
			return []raw_event{master}, nil
		}
		if steps%1024 == 1023 && budget.expired() {
			return nil, ErrFeedTooComplex
		}
		t, ok := next()
		if !ok || t.After(until) {
			break
		}
		if !t.Before(from) {
			times = append(times, t)
		}
	}
	if len(times) > budget.left {
		return nil, ErrFeedTooComplex
	}
	budget.left -= len(times)

	duration := master.end.Sub(master.start)
	days := all_day_days(master)

	out = make([]raw_event, 0, len(times))
	for _, t := range times {
		occ := master
		occ.start = t
		// An all-day occurrence ends at local midnight whole days later, so
		// the day the clocks go back is 25 hours long; adding a fixed
		// duration ended it at 23:00 (#206).
		if days > 0 {
			occ.end = t.AddDate(0, 0, days)
		} else {
			occ.end = t.Add(duration)
		}
		occ.original_start = t
		occ.rrule = "" // expanded occurrence is not itself recurring
		occ.rdates = nil
		occ.exdates = nil
		out = append(out, occ)
	}
	return out, nil
}

// bounded_rule reads rule, for a series that starts at start, in a shape
// rrule-go expands within the limits above, starting it as close to from
// as fast_forward can. It returns the rule and the most steps its series
// may take. ok is false for a rule that cannot be read, or that rrule-go
// could spend minutes on, or forever.
func bounded_rule(rule string, start, from time.Time) (r *rrule.RRule, steps int, ok bool) {
	o, err := rrule.StrToROption(rule)
	// rrule-go reads a zero start as "now", which this series is not, and
	// handles only the years 1 to 9999.
	if err != nil || start.IsZero() || start.Year() < 1 || start.Year() > 9999 {
		return nil, 0, false
	}
	// The BY parts are sets, but rrule-go keeps every repeat and scans the
	// lists on every step, so a part can be made a million entries long.
	o.Bysetpos, o.Bymonth, o.Bymonthday = distinct(o.Bysetpos), distinct(o.Bymonth), distinct(o.Bymonthday)
	o.Byyearday, o.Byweekno, o.Byweekday = distinct(o.Byyearday), distinct(o.Byweekno), distinct(o.Byweekday)
	o.Byhour, o.Byminute, o.Bysecond, o.Byeaster = distinct(o.Byhour), distinct(o.Byminute), distinct(o.Bysecond), distinct(o.Byeaster)
	if o.Interval > max_rule_interval || len(o.Bysetpos) > max_setpos {
		return nil, 0, false
	}
	steps = max_rule_steps
	if sub_daily_unit(o.Freq) > 0 {
		cycle, allowed := time_of_day_slots(*o, start)
		// No allowed time of day: rrule-go looks for one forever. BYSETPOS
		// or days that never match: it steps through every hour, minute or
		// second up to the year 9999.
		if allowed == 0 || len(o.Bysetpos) > 0 || picks_days(*o) && cycle > max_filtered_cycle {
			return nil, 0, false
		}
		steps = min(steps, max_rule_work/((cycle+allowed-1)/allowed))
	} else if burst(*o) > max_burst {
		return nil, 0, false
	}
	o.Dtstart = fast_forward(*o, start, from)
	r, err = rrule.NewRRule(*o)
	if err != nil {
		return nil, 0, false
	}
	return r, steps, true
}

// distinct is values with repeats left out, in their first order.
func distinct[T comparable](values []T) []T {
	seen := make(map[T]bool, len(values))
	out := values[:0]
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// picks_days reports whether a rule leaves some days out.
func picks_days(o rrule.ROption) bool {
	return len(o.Bymonth)+len(o.Bymonthday)+len(o.Byyearday)+len(o.Byweekno)+len(o.Byweekday)+len(o.Byeaster) > 0
}

// burst is the most occurrences one step of a daily or coarser rule can
// make: each time of day BYHOUR, BYMINUTE and BYSECOND allow, on each day
// of the step.
func burst(o rrule.ROption) int {
	days := 1
	switch o.Freq {
	case rrule.YEARLY:
		days = 366
	case rrule.MONTHLY:
		days = 31
	case rrule.WEEKLY:
		days = 7
	}
	return days * max(len(o.Byhour), 1) * max(len(o.Byminute), 1) * max(len(o.Bysecond), 1)
}

// sub_daily_unit is the length in seconds of the step of a rule that
// repeats hourly or more often, and 0 for any other rule.
func sub_daily_unit(freq rrule.Frequency) int {
	switch freq {
	case rrule.HOURLY:
		return 3600
	case rrule.MINUTELY:
		return 60
	case rrule.SECONDLY:
		return 1
	}
	return 0
}

const seconds_per_day = 24 * 60 * 60

// time_of_day_slots is, for a rule that repeats hourly or more often, the
// number of times of day it steps through before they repeat (cycle), and
// how many of them its BYHOUR, BYMINUTE and BYSECOND allow (allowed).
// Stepping INTERVAL units at a time from its start, the rule only ever
// reaches the times of day a multiple of gcd(INTERVAL units, one day) away.
// rrule-go tries them in turn until one is allowed, so a rule with none
// allowed loops forever (Python's dateutil refuses such a rule), and one
// with few allowed tries cycle / allowed of them for each occurrence.
func time_of_day_slots(o rrule.ROption, start time.Time) (cycle, allowed int) {
	unit := sub_daily_unit(o.Freq)
	interval := max(o.Interval, 1)
	g := gcd(interval, seconds_per_day/unit)
	step := unit * g
	h0, m0, s0 := start.Clock()
	from := h0*3600 + m0*60 + s0
	// rrule-go only moves the parts the rule steps: minutes and seconds keep
	// their start values in an hourly rule, seconds in a minutely one.
	hours := allowed_values(o.Byhour, 24)
	minutes := allowed_values(o.Byminute, 60)
	seconds := allowed_values(o.Bysecond, 60)
	if o.Freq == rrule.HOURLY {
		minutes = []int{m0}
	}
	if o.Freq != rrule.SECONDLY {
		seconds = []int{s0}
	}
	for _, h := range hours {
		for _, m := range minutes {
			for _, s := range seconds {
				if ((h*3600+m*60+s-from)%step+step)%step == 0 {
					allowed++
				}
			}
		}
	}
	return seconds_per_day / unit / g, allowed
}

// allowed_values is the set of values a BY part allows, each once: all of
// 0..n-1 when the part is empty. Values out of range, which StrToRRule
// refuses anyway, are left out.
func allowed_values(by []int, n int) []int {
	seen := make([]bool, n)
	for _, v := range by {
		if v >= 0 && v < n {
			seen[v] = true
		}
	}
	if len(by) == 0 {
		for i := range seen {
			seen[i] = true
		}
	}
	out := make([]int, 0, n)
	for v, ok := range seen {
		if ok {
			out = append(out, v)
		}
	}
	return out
}

func gcd[T int | int64](a, b T) T {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// fast_forward moves the start of an open-ended rule that repeats hourly or
// more often forward, to just before from, so that a series begun years ago
// is not stepped through one hour, minute or second at a time to reach the
// window. It moves by a whole number of periods, each a multiple of both the
// rule's step and a day, so the new start is a time the rule steps through
// anyway, at the same time of day, and every occurrence from it on is
// unchanged. A rule with COUNT keeps its start, since its occurrences are
// counted from there, and so does every other kind of rule.
func fast_forward(o rrule.ROption, start, from time.Time) time.Time {
	unit := sub_daily_unit(o.Freq)
	if unit == 0 || o.Count > 0 {
		return start
	}
	step := int64(unit) * int64(max(o.Interval, 1))
	period := step / gcd(step, seconds_per_day) * seconds_per_day
	// rrule-go steps the wall clock, so do the sums on it, read as UTC, with
	// two days to spare for the zone's offset.
	wall := func(t time.Time) int64 {
		y, mo, d := t.Date()
		h, mi, s := t.Clock()
		return time.Date(y, mo, d, h, mi, s, 0, time.UTC).Unix()
	}
	begin, target := wall(start), wall(from)-2*seconds_per_day
	if target-begin < period {
		return start
	}
	h, mi, s := start.Clock()
	periods := (target - begin) / period
	// A start that would fall in a DST gap is moved off its time of day by
	// time.Date, so try an earlier day.
	for k := periods; k > 0 && k > periods-3; k-- {
		day := time.Unix(begin+k*period, 0).UTC()
		moved := time.Date(day.Year(), day.Month(), day.Day(), h, mi, s, 0, start.Location())
		if mh, mm, ms := moved.Clock(); mh == h && mm == mi && ms == s {
			return moved
		}
	}
	return start
}

// all_day_days is the length of an all-day master in whole days, or 0 for a
// timed event or one with no length, whose occurrences keep the master's
// duration. The loop is bounded so a corrupt end date cannot hold up a
// parse.
func all_day_days(master raw_event) int {
	if !master.is_all_day || !master.end.After(master.start) {
		return 0
	}
	days := 1
	for day := master.start.AddDate(0, 0, 1); day.Before(master.end) && days < 3660; day = day.AddDate(0, 0, 1) {
		days++
	}
	return days
}

// until_in_zone re-reads a floating UNTIL in loc, the zone of the master
// event. StrToRRule takes every UNTIL as UTC, but without a Z it is
// floating: read as UTC, a date-only UNTIL fell before the local midnight
// of its own day everywhere west of UTC, so an all-day series lost its last
// occurrence there (#196). The date form stands for its whole day.
func until_in_zone(r *rrule.RRule, rule string, loc *time.Location) {
	value, ok := rule_part(rule, "UNTIL")
	if !ok || strings.HasSuffix(value, "Z") {
		return
	}
	if day, err := time.ParseInLocation("20060102", value, loc); err == nil {
		r.Until(day.AddDate(0, 0, 1).Add(-time.Second))
		return
	}
	if at, err := time.ParseInLocation("20060102T150405", value, loc); err == nil {
		r.Until(at)
	}
}

// rule_part returns the value of name in an RRULE such as
// "FREQ=DAILY;UNTIL=20261205".
func rule_part(rule, name string) (string, bool) {
	for _, part := range strings.Split(rule, ";") {
		key, value, found := strings.Cut(part, "=")
		if found && strings.EqualFold(strings.TrimSpace(key), name) {
			return strings.TrimSpace(value), true
		}
	}
	return "", false
}

// apply_override replaces occ with the matching override if one exists
// (matched by recurrence_id ≈ occ.start, within 1 second).
func apply_override(occ raw_event, overrides []raw_event) raw_event {
	for _, ov := range overrides {
		if abs(ov.recurrence_id.Sub(occ.start)) < time.Second {
			return ov
		}
	}
	return occ
}

// dedup removes exact UID+Start duplicates, keeping the highest Sequence. The
// result is ordered by start, then UID, so equal starts are stable across parses.
func dedup(events *[]raw_event) {
	type key struct {
		uid   string
		start time.Time
	}
	best := map[key]raw_event{}
	for _, ev := range *events {
		k := key{ev.uid, ev.start.UTC().Truncate(time.Second)}
		if existing, ok := best[k]; !ok || ev.sequence > existing.sequence {
			best[k] = ev
		}
	}
	out := make([]raw_event, 0, len(best))
	for _, ev := range best {
		out = append(out, ev)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].start.Equal(out[j].start) {
			return out[i].start.Before(out[j].start)
		}
		return out[i].uid < out[j].uid
	})
	*events = out
}

func abs(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}
