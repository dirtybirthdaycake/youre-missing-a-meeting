package calendar

import (
	"fmt"
	"sort"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// min_late_window keeps a "0 minutes before" reminder deliverable even when the
// late window is configured as 0: the engine can only ever wake at or just
// after the fire time, never exactly on it.
const min_late_window = time.Minute

// Reminder is one pending alert for one meeting at one advance-warning time.
type Reminder struct {
	Meeting       Meeting
	MinutesBefore int
	FireAt        time.Time // == meeting.Start - MinutesBefore minutes
	// Superseded lists less urgent reminders for the same meeting that were
	// also due. They are covered by this one and must be marked sent with it,
	// or they would fire one after another on the following checks.
	Superseded []int
	// Overlaps lists the other meetings that clash with this one and would
	// themselves be reminded (declined, free or all-day ones are left out
	// when their calendar skips them), so the alert can warn of the clash.
	Overlaps []Meeting
}

// Title is the notification headline, phrased from how far away the meeting
// really is at now rather than from the configured lead time (a reminder
// delivered late should not claim "in 15 min" three minutes before the start).
//
// A free/busy block has no title of its own, so its generated name leads:
// "Busy block on Work starts in 5 min".
func (r Reminder) Title(now time.Time) string {
	until := r.Meeting.Start.Sub(now)
	mins := MinutesUntil(r.Meeting.Start, now)
	if r.Meeting.IsFreeBusy {
		name := r.Meeting.Summary
		if until >= 30*time.Second {
			return fmt.Sprintf("%s starts in %d min", name, mins)
		}
		if until > -time.Minute {
			return name + " starting now"
		}
		return fmt.Sprintf("%s started %d min ago", name, int(-until/time.Minute))
	}
	switch {
	case until >= 30*time.Second:
		return fmt.Sprintf("Meeting in %d min", mins)
	case until > -time.Minute:
		return "Meeting starting now"
	default:
		return fmt.Sprintf("Meeting started %d min ago", int(-until/time.Minute))
	}
}

// Body is the notification text under the title: the meeting's title, or for
// a free/busy block (whose name is already in the title) its time range,
// followed by a line naming any meeting it overlaps.
func (r Reminder) Body() string {
	body := r.Meeting.Summary
	if r.Meeting.IsFreeBusy {
		body = TimeRange(r.Meeting)
	}
	if note := r.OverlapNote(); note != "" {
		body += "\n" + note
	}
	return body
}

// OverlapNote is "Overlaps Cabal Leads" (or "... and 2 more"), or "" when
// the meeting clashes with nothing.
func (r Reminder) OverlapNote() string {
	if len(r.Overlaps) == 0 {
		return ""
	}
	note := "Overlaps " + r.Overlaps[0].Summary
	if len(r.Overlaps) > 1 {
		note += fmt.Sprintf(" and %d more", len(r.Overlaps)-1)
	}
	return note
}

// MinutesUntil returns the time from now until start rounded to the nearest
// minute. Reminder titles and the tray menu both count down with it, so a
// notification and the menu opened beside it never disagree.
func MinutesUntil(start, now time.Time) int {
	return int((start.Sub(now) + 30*time.Second) / time.Minute)
}

// PendingReminders returns reminders that should fire now.
//
// Rules:
//   - A reminder for m at N minutes before becomes due at fire_at = start - N
//     and stays due until late_window after the meeting starts, so a reminder
//     missed while the machine was asleep is still delivered.
//   - When several reminders for the same meeting are due in the same check,
//     only the most urgent one (smallest MinutesBefore) is returned; the rest
//     are reported in Reminder.Superseded.
//   - The skip-free, skip-all-day and skip-declined filters are applied per
//     calendar settings.
//   - Each reminder lists the remindable meetings its meeting overlaps.
//   - On a free/busy calendar with FirstOfBackToBack set, a block that starts
//     exactly when another one ends is not reminded.
//
// already_sent is called with Meeting.Key(), not the bare UID.
func PendingReminders(
	meetings []Meeting,
	now time.Time,
	settings config.Settings,
	already_sent func(key string, minutes_before int) bool,
) []Reminder {
	late_window := time.Duration(settings.LateWindowMinutes) * time.Minute
	if late_window < min_late_window {
		late_window = min_late_window
	}

	var out []Reminder

	for _, m := range meetings {
		if now.After(m.Start.Add(late_window)) {
			continue
		}

		cal_cfg := calendar_config(settings, m.CalendarIdx)

		if !IsRemindable(m, cal_cfg) {
			continue
		}

		// Collect all reminders that are due for this meeting.
		key := m.Key()
		var due_minutes []int
		for _, mins := range cal_cfg.ReminderMinutes {
			fire_at := m.Start.Add(-time.Duration(mins) * time.Minute)
			if now.Before(fire_at) {
				continue
			}
			if already_sent(key, mins) {
				continue
			}
			due_minutes = append(due_minutes, mins)
		}

		if len(due_minutes) == 0 {
			continue
		}
		// Checked only for a meeting with a reminder due: the scan is over
		// every meeting, and doing it for each one made a tick quadratic in
		// the calendar.
		if m.IsFreeBusy && cal_cfg.FirstOfBackToBack && follows_back_to_back(m, meetings, cal_cfg) {
			continue
		}

		// Keep only the most urgent (smallest minutes before = closest to start).
		sort.Ints(due_minutes)
		mins := due_minutes[0]
		out = append(out, Reminder{
			Meeting:       m,
			MinutesBefore: mins,
			FireAt:        m.Start.Add(-time.Duration(mins) * time.Minute),
			Superseded:    due_minutes[1:],
			Overlaps:      remindable_overlaps(m, meetings, settings),
		})
	}

	return out
}

// NextCheckTime returns the next time the engine should wake to check for
// reminders, given meetings and the check interval.
func NextCheckTime(meetings []Meeting, now time.Time, settings config.Settings) time.Time {
	interval := time.Duration(settings.CheckIntervalSeconds) * time.Second
	next := now.Add(interval)

	for _, m := range meetings {
		for _, mins := range calendar_config(settings, m.CalendarIdx).ReminderMinutes {
			fire_at := m.Start.Add(-time.Duration(mins) * time.Minute)
			if fire_at.After(now) && fire_at.Before(next) {
				next = fire_at
			}
		}
	}
	return next
}

// IsRemindable applies the per-calendar filters: skip free, skip all-day and
// only accepted, judged by MyEmail's answer. A declined meeting is never
// reminded. An invitation not yet
// answered is kept even when it is marked free, unless only accepted
// meetings are wanted.
func IsRemindable(m Meeting, cal config.CalendarConfig) bool {
	response := m.ResponseFor(cal.MyEmail)
	if response == ResponseDeclined {
		return false
	}
	if cal.OnlyAccepted && !m.accepted(response) {
		return false
	}
	pending := response == ResponseNeedsAction || response == ResponseTentative
	if cal.SkipFree && m.ShowAs == ShowAsFree && !pending {
		return false
	}
	return !cal.SkipAllDay || !m.IsAllDay
}

// remindable_overlaps returns the meetings that overlap m and pass their own
// calendar's filters: a meeting you declined is not a clash.
func remindable_overlaps(m Meeting, all []Meeting, settings config.Settings) []Meeting {
	var out []Meeting
	for _, o := range Overlapping(m, all) {
		if IsRemindable(o, calendar_config(settings, o.CalendarIdx)) {
			out = append(out, o)
		}
	}
	return out
}

func calendar_config(s config.Settings, idx int) config.CalendarConfig {
	if idx >= 0 && idx < len(s.Calendars) {
		return s.Calendars[idx]
	}
	// Fallback: empty config with safe defaults.
	return config.CalendarConfig{ReminderMinutes: []int{5}}
}
