package popover

import (
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/clockfmt"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
)

var base = time.Date(2026, 3, 10, 10, 25, 0, 0, time.UTC)

func at(h, m int) time.Time {
	return time.Date(2026, 3, 10, h, m, 0, 0, time.UTC)
}

func mtg(summary string, start, end time.Time) calendar.Meeting {
	return calendar.Meeting{UID: summary, Summary: summary, Start: start, End: end}
}

func TestBuildAgenda(t *testing.T) {
	all := []calendar.Meeting{
		mtg("Over", at(9, 0), at(9, 30)),
		{UID: "holiday", Summary: "Holiday", Start: at(0, 0), End: at(0, 0).Add(24 * time.Hour), IsAllDay: true},
		mtg("Review", at(10, 30), at(11, 15)),
		mtg("1:1", at(11, 0), at(11, 30)),
		mtg("Retro", at(16, 0), at(17, 0)),
		mtg("Tomorrow", at(9, 0).Add(24*time.Hour), at(10, 0).Add(24*time.Hour)),
	}
	a := build_agenda(all, base)
	if a.hero == nil || a.hero.Summary != "Review" {
		t.Fatalf("hero = %+v, want Review", a.hero)
	}
	var names []string
	for _, m := range a.later {
		names = append(names, m.Summary)
	}
	want := []string{"Holiday", "1:1", "Retro"}
	if len(names) != len(want) {
		t.Fatalf("later = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("later = %v, want %v", names, want)
		}
	}
	if a.next_day == nil || a.next_day.Summary != "Tomorrow" {
		t.Errorf("next_day = %+v", a.next_day)
	}
}

func TestBuildAgenda_InProgressIsHero(t *testing.T) {
	a := build_agenda([]calendar.Meeting{mtg("Standup", at(10, 15), at(10, 45))}, base)
	if a.hero == nil || a.hero.Summary != "Standup" {
		t.Fatalf("hero = %+v", a.hero)
	}
}

func TestBuildAgenda_Empty(t *testing.T) {
	a := build_agenda(nil, base)
	if a.hero != nil || len(a.later) != 0 || a.next_day != nil {
		t.Errorf("non-empty agenda: %+v", a)
	}
}

func TestCountdown(t *testing.T) {
	cases := []struct {
		start        time.Time
		big, caption string
	}{
		{base.Add(4*time.Minute + 12*time.Second), "4:12", "until start"},
		{base.Add(2 * time.Hour), "2h", "until start"},
		{base.Add(2*time.Hour + 5*time.Minute), "2h 5m", "until start"},
		{base, "Now", "starting now"},
		{base.Add(-7 * time.Minute), "Now", "started 7 min ago"},
		{base.Add(30 * time.Hour), "16:25", "start"},
	}
	for _, c := range cases {
		big, caption := countdown(mtg("x", c.start, c.start.Add(time.Hour)), base)
		if big != c.big || caption != c.caption {
			t.Errorf("countdown(%v) = %q, %q; want %q, %q", c.start.Sub(base), big, caption, c.big, c.caption)
		}
	}
}

func TestImminent(t *testing.T) {
	cals := []config.CalendarConfig{{ReminderMinutes: []int{15, 1}}, {}}
	m := mtg("x", base.Add(12*time.Minute), base.Add(time.Hour))
	if !imminent(m, cals, base) {
		t.Error("12 min out with a 15 min reminder should be imminent")
	}
	m.CalendarIdx = 1 // falls back to the 5 min default
	if imminent(m, cals, base) {
		t.Error("12 min out with the default 5 min reminder should not be imminent")
	}
	m.Start = base.Add(-time.Minute)
	if !imminent(m, cals, base) {
		t.Error("a meeting under way is imminent")
	}
}

func TestMetaLine(t *testing.T) {
	cals := []config.CalendarConfig{{Name: "Work"}}
	review := mtg("Review", at(10, 30), at(11, 15))
	one := mtg("1:1 with Sam", at(11, 0), at(11, 30))
	other := mtg("Lunch", at(11, 10), at(12, 0))
	meta, conflict := meta_line(review, []calendar.Meeting{review, one}, cals)
	if meta != "10:30 to 11:15 · Work" {
		t.Errorf("meta = %q", meta)
	}
	if conflict != "Overlaps 1:1 with Sam" {
		t.Errorf("conflict = %q", conflict)
	}
	_, conflict = meta_line(review, []calendar.Meeting{review, one, other}, cals)
	if conflict != "Overlaps 1:1 with Sam and 1 more" {
		t.Errorf("conflict = %q", conflict)
	}
	_, conflict = meta_line(review, []calendar.Meeting{review}, cals)
	if conflict != "" {
		t.Errorf("conflict = %q, want none", conflict)
	}
}

func TestCalendarName(t *testing.T) {
	cals := []config.CalendarConfig{{Name: "Work"}, {}}
	if calendar_name(cals, 0) != "Work" || calendar_name(cals, 1) != "Calendar 2" || calendar_name(cals, 5) != "Calendar 6" {
		t.Error("calendar_name")
	}
}

func TestJoinLabel(t *testing.T) {
	cases := map[string]string{
		"https://acme.zoom.us/j/123":                  "Join Zoom",
		"https://teams.microsoft.com/l/meetup-join/x": "Join Teams",
		"https://meet.google.com/abc-defg-hij":        "Join Meet",
		"https://acme.webex.com/meet/x":               "Join Webex",
		"https://example.com/room":                    "Join",
		"::bad":                                       "Join",
		"https://teams.live.com/meet/1":               "Join Teams",
		"https://ZOOM.US/j/1":                         "Join Zoom",
		// Lookalike domains from an invitation do not get a service's name.
		"https://evilzoom.us/j/1":                 "Join",
		"https://teams.microsoft.example.com/l/x": "Join",
		"https://meet.google.com.example.net/abc": "Join",
		"https://notwebex.com/meet/x":             "Join",
	}
	for in, want := range cases {
		if got := join_label(in); got != want {
			t.Errorf("join_label(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPauseText(t *testing.T) {
	if got := pause_text(time.Time{}, true, base); got != "Alerts paused until you resume" {
		t.Errorf("forever: %q", got)
	}
	if got := pause_text(engine.EndOfDay(base), false, base); got != "Alerts paused for the rest of today" {
		t.Errorf("today: %q", got)
	}
	if got := pause_text(at(11, 25), false, base); got != "Alerts paused until 11:25" {
		t.Errorf("timed: %q", got)
	}
	tomorrow := at(11, 25).AddDate(0, 0, 1)
	if got := pause_text(tomorrow, false, base); got != "Alerts paused until "+tomorrow.Format("Mon")+" 11:25" {
		t.Errorf("next day: %q", got)
	}
}

func TestSnoozeText(t *testing.T) {
	if got := snooze_text(5); got != "Snoozed. You'll be reminded again in 5 minutes." {
		t.Errorf("got %q", got)
	}
}

func TestClock_FollowsTimeFormat(t *testing.T) {
	t.Cleanup(func() { clockfmt.Set24h(true) })
	clockfmt.Set24h(false)
	if got := pause_text(at(14, 25), false, base); got != "Alerts paused until 2:25 PM" {
		t.Errorf("12-hour: %q", got)
	}
	clockfmt.Set24h(true)
	if got := pause_text(at(14, 25), false, base); got != "Alerts paused until 14:25" {
		t.Errorf("24-hour: %q", got)
	}
}
