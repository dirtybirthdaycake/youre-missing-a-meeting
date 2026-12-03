package tray

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
)

func TestTruncate(t *testing.T) {
	cases := []struct {
		in   string
		max  int
		want string
	}{
		{"Standup", 10, "Standup"},
		{"Quarterly planning review", 10, "Quarterly…"},
		{"Réunion d'équipe hebdomadaire", 10, "Réunion d…"},
		{"週次ミーティング定例会議です", 6, "週次ミーテ…"},
	}
	for _, c := range cases {
		got := truncate(c.in, c.max)
		if got != c.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", c.in, c.max, got, c.want)
		}
		if !utf8.ValidString(got) {
			t.Errorf("truncate(%q, %d) produced invalid UTF-8", c.in, c.max)
		}
	}
}

func TestCountdown(t *testing.T) {
	start := time.Date(2026, 12, 2, 20, 22, 0, 0, time.UTC)
	cases := []struct {
		until time.Duration
		want  string
	}{
		{5*time.Minute + 37*time.Second, "in 6m"},
		{5*time.Minute + 29*time.Second, "in 5m"},
		{50 * time.Second, "in 1m"},
		{20 * time.Second, "now"},
		{-10 * time.Minute, "now"},
		{59*time.Minute + 20*time.Second, "in 59m"},
		{59*time.Minute + 40*time.Second, "8:22 PM"},
	}
	for _, c := range cases {
		got := countdown(start, start.Add(-c.until))
		if got != c.want {
			t.Errorf("countdown with %v left = %q, want %q", c.until, got, c.want)
		}
	}
}

// The tray menu and the notification opened beside it must show the same
// number of minutes.
func TestCountdown_MatchesReminderTitle(t *testing.T) {
	start := time.Date(2026, 12, 2, 20, 22, 0, 0, time.UTC)
	r := calendar.Reminder{Meeting: calendar.Meeting{Start: start}, MinutesBefore: 15}
	for secs := 30; secs < 3570; secs += 7 {
		now := start.Add(-time.Duration(secs) * time.Second)
		title := strings.TrimPrefix(r.Title(now), "Meeting in ")
		menu := strings.TrimPrefix(countdown(start, now), "in ")
		if strings.TrimSuffix(title, " min") != strings.TrimSuffix(menu, "m") {
			t.Fatalf("%ds before start: notification %q, menu %q", secs, r.Title(now), countdown(start, now))
		}
	}
}

func TestTrayIcon(t *testing.T) {
	cases := []struct {
		paused, alerted bool
		want            icon_state
	}{
		{false, false, icon_normal},
		{false, true, icon_alerted},
		{true, false, icon_paused},
		{true, true, icon_paused},
	}
	for _, c := range cases {
		if got := tray_icon(c.paused, c.alerted); got != c.want {
			t.Errorf("tray_icon(paused=%v, alerted=%v) = %v, want %v", c.paused, c.alerted, got, c.want)
		}
	}
}

func TestConflicts_FreeBusyBlocks(t *testing.T) {
	start := time.Date(2026, time.December, 8, 10, 0, 0, 0, time.Local)
	block := func(uid string, from, mins int) calendar.Meeting {
		s := start.Add(time.Duration(from) * time.Minute)
		return calendar.Meeting{UID: uid, Start: s, End: s.Add(time.Duration(mins) * time.Minute), IsFreeBusy: true}
	}
	first := block("freebusy-0-a", 0, 30)
	adjacent := block("freebusy-0-b", 30, 30)
	overlap := block("freebusy-1-c", 15, 30)

	if len(calendar.Overlapping(first, []calendar.Meeting{first, adjacent})) > 0 {
		t.Error("back-to-back blocks do not conflict")
	}
	if len(calendar.Overlapping(first, []calendar.Meeting{first, overlap})) == 0 {
		t.Error("overlapping blocks conflict, as for full feeds")
	}
}

func TestPauseStatus(t *testing.T) {
	loc := time.FixedZone("test", -5*60*60)
	now := time.Date(2026, time.March, 10, 14, 0, 0, 0, loc) // a Tuesday
	cases := []struct {
		name  string
		until time.Time
		want  string
	}{
		{"indefinite", engine.PausedIndefinitely, "alerts paused"},
		{"zero", time.Time{}, "alerts paused"},
		{"later today", now.Add(30 * time.Minute), "alerts paused until 2:30 PM"},
		{"rest of today", engine.EndOfDay(now), "alerts paused for the rest of today"},
		{"tomorrow", now.Add(20 * time.Hour), "alerts paused until Wed 10:00 AM"},
		{"saved in another offset", now.Add(time.Hour).UTC(), "alerts paused until 3:00 PM"},
	}
	for _, c := range cases {
		if got := pause_status(c.until, now); got != c.want {
			t.Errorf("%s: pause_status = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestOverlapLabel(t *testing.T) {
	one := []calendar.Meeting{{Summary: "1:1 with Sam"}}
	if got := overlap_label(one); got != "Overlaps 1:1 with Sam" {
		t.Errorf("one = %q", got)
	}
	three := []calendar.Meeting{{Summary: "Review"}, {Summary: "a"}, {Summary: "b"}}
	if got := overlap_label(three); got != "Overlaps Review and 2 more" {
		t.Errorf("three = %q", got)
	}
}
