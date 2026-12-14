package popover

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
)

// agenda is what the popover shows, worked out from the meeting list.
type agenda struct {
	hero  *calendar.Meeting  // next or current meeting today; nil when none
	later []calendar.Meeting // the rest of today after hero
	// next_day is the first meeting after today, for the empty state.
	next_day *calendar.Meeting
}

func end_of_day(now time.Time) time.Time {
	y, m, d := now.Date()
	return time.Date(y, m, d+1, 0, 0, 0, 0, now.Location())
}

// build_agenda picks the hero meeting and the "Later today" list. All-day
// events never become the hero; they are listed at the top of later.
func build_agenda(all []calendar.Meeting, now time.Time) agenda {
	var a agenda
	midnight := end_of_day(now)
	for i := range all {
		m := all[i]
		if !m.End.After(now) {
			continue // over
		}
		if !m.Start.Before(midnight) {
			if a.next_day == nil && !m.IsAllDay {
				mm := m
				a.next_day = &mm
			}
			continue
		}
		if a.hero == nil && !m.IsAllDay {
			mm := m
			a.hero = &mm
			continue
		}
		a.later = append(a.later, m)
	}
	// All-day events first, then by start time (input is already sorted).
	var all_day, timed []calendar.Meeting
	for _, m := range a.later {
		if m.IsAllDay {
			all_day = append(all_day, m)
		} else {
			timed = append(timed, m)
		}
	}
	a.later = append(all_day, timed...)
	return a
}

// countdown returns the big number and the caption under the hero title.
func countdown(m calendar.Meeting, now time.Time) (big, caption string) {
	d := m.Start.Sub(now)
	if d <= 0 {
		ago := int(now.Sub(m.Start) / time.Minute)
		if ago < 1 {
			return "Now", "starting now"
		}
		return "Now", fmt.Sprintf("started %d min ago", ago)
	}
	if d < time.Hour {
		secs := int(d.Round(time.Second) / time.Second)
		return fmt.Sprintf("%d:%02d", secs/60, secs%60), "until start"
	}
	mins := int(d.Round(time.Minute) / time.Minute)
	if mins < 24*60 {
		if mins%60 == 0 {
			return fmt.Sprintf("%dh", mins/60), "until start"
		}
		return fmt.Sprintf("%dh %dm", mins/60, mins%60), "until start"
	}
	return clock(m.Start), "start"
}

// imminent reports whether the hero should switch to the alert styling: the
// meeting is under way or inside its calendar's first reminder window.
func imminent(m calendar.Meeting, cals []config.CalendarConfig, now time.Time) bool {
	window := 5 // the app's default reminder
	if m.CalendarIdx >= 0 && m.CalendarIdx < len(cals) && len(cals[m.CalendarIdx].ReminderMinutes) > 0 {
		window = 0
		for _, r := range cals[m.CalendarIdx].ReminderMinutes {
			if r > window {
				window = r
			}
		}
	}
	return m.Start.Sub(now) <= time.Duration(window)*time.Minute
}

// clock formats a time of day the way the mockup does (24-hour).
func clock(t time.Time) string {
	return t.Format("15:04")
}

func calendar_name(cals []config.CalendarConfig, idx int) string {
	if idx >= 0 && idx < len(cals) && cals[idx].Name != "" {
		return cals[idx].Name
	}
	return fmt.Sprintf("Calendar %d", idx+1)
}

// meta_line returns "10:30 to 11:15 · Work" and, separately, the conflict
// text ("Overlaps 1:1 with Sam") or "".
func meta_line(m calendar.Meeting, all []calendar.Meeting, cals []config.CalendarConfig) (meta, conflict string) {
	meta = clock(m.Start) + " to " + clock(m.End) + " · " + calendar_name(cals, m.CalendarIdx)
	var others []calendar.Meeting
	for _, o := range calendar.Overlapping(m, all) {
		// A meeting you declined, or one its calendar skips, is no clash.
		if o.CalendarIdx >= 0 && o.CalendarIdx < len(cals) && !calendar.IsRemindable(o, cals[o.CalendarIdx]) {
			continue
		}
		others = append(others, o)
	}
	if len(others) == 0 {
		return meta, ""
	}
	conflict = "Overlaps " + others[0].Summary
	if len(others) > 1 {
		conflict += fmt.Sprintf(" and %d more", len(others)-1)
	}
	return meta, conflict
}

// join_label names the conferencing provider in the join button.
func join_label(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "Join"
	}
	host := strings.ToLower(u.Hostname())
	// The link comes from an invitation anyone can send: only the service's
	// own domains earn its name, not lookalikes such as evilzoom.us or
	// teams.microsoft.example.com.
	switch {
	case on_domain(host, "zoom.us", "zoom.com"):
		return "Join Zoom"
	case on_domain(host, "teams.microsoft.com", "teams.live.com", "teams.microsoft.us"):
		return "Join Teams"
	case host == "meet.google.com":
		return "Join Meet"
	case on_domain(host, "webex.com"):
		return "Join Webex"
	}
	return "Join"
}

// pause_text is the paused banner text.
// on_domain reports whether host is one of domains or a subdomain of one.
func on_domain(host string, domains ...string) bool {
	for _, d := range domains {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

func pause_text(until time.Time, forever bool, now time.Time) string {
	if forever {
		return "Alerts paused until you resume"
	}
	// A pause read back from disk carries the offset it was saved with.
	until = until.In(now.Location())
	if until.Equal(engine.EndOfDay(now)) {
		return "Alerts paused for the rest of today"
	}
	if until.Before(end_of_day(now)) {
		return "Alerts paused until " + clock(until)
	}
	return "Alerts paused until " + until.Format("Mon") + " " + clock(until)
}

// snooze_text confirms a snooze inline.
func snooze_text(mins int) string {
	return fmt.Sprintf("Snoozed. You'll be reminded again in %d minutes.", mins)
}
