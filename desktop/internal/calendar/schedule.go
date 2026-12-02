package calendar

import (
	"fmt"
	"sort"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// minLateWindow keeps a "0 minutes before" reminder deliverable even when the
// late window is configured as 0: the engine can only ever wake at or just
// after the fire time, never exactly on it.
const minLateWindow = time.Minute

// Reminder is one pending alert for one meeting at one advance-warning time.
type Reminder struct {
	Meeting       Meeting
	MinutesBefore int
	FireAt        time.Time // == meeting.Start - MinutesBefore minutes
	// Superseded lists less urgent reminders for the same meeting that were
	// also due. They are covered by this one and must be marked sent with it,
	// or they would fire one after another on the following checks.
	Superseded []int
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
// a free/busy block (whose name is already in the title) its time range.
func (r Reminder) Body() string {
	if r.Meeting.IsFreeBusy {
		return TimeRange(r.Meeting)
	}
	return r.Meeting.Summary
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
//   - A reminder for m at N minutes before becomes due at fireAt = start - N
//     and stays due until lateWindow after the meeting starts, so a reminder
//     missed while the machine was asleep is still delivered.
//   - When several reminders for the same meeting are due in the same check,
//     only the most urgent one (smallest MinutesBefore) is returned; the rest
//     are reported in Reminder.Superseded.
//   - A skipFree / skipAllDay filter is applied per calendar settings.
//   - On a free/busy calendar with FirstOfBackToBack set, a block that starts
//     exactly when another one ends is not reminded.
//
// alreadySent is called with Meeting.Key(), not the bare UID.
func PendingReminders(
	meetings []Meeting,
	now time.Time,
	settings config.Settings,
	alreadySent func(key string, minutesBefore int) bool,
) []Reminder {
	lateWindow := time.Duration(settings.LateWindowMinutes) * time.Minute
	if lateWindow < minLateWindow {
		lateWindow = minLateWindow
	}

	var out []Reminder

	for _, m := range meetings {
		if now.After(m.Start.Add(lateWindow)) {
			continue
		}

		calCfg := calendarConfig(settings, m.CalendarIdx)

		if !is_remindable(m, calCfg) {
			continue
		}
		if m.IsFreeBusy && calCfg.FirstOfBackToBack && follows_back_to_back(m, meetings, calCfg) {
			continue
		}

		// Collect all reminders that are due for this meeting.
		key := m.Key()
		var dueMinutes []int
		for _, mins := range calCfg.ReminderMinutes {
			fireAt := m.Start.Add(-time.Duration(mins) * time.Minute)
			if now.Before(fireAt) {
				continue
			}
			if alreadySent(key, mins) {
				continue
			}
			dueMinutes = append(dueMinutes, mins)
		}

		if len(dueMinutes) == 0 {
			continue
		}

		// Keep only the most urgent (smallest minutes before = closest to start).
		sort.Ints(dueMinutes)
		mins := dueMinutes[0]
		out = append(out, Reminder{
			Meeting:       m,
			MinutesBefore: mins,
			FireAt:        m.Start.Add(-time.Duration(mins) * time.Minute),
			Superseded:    dueMinutes[1:],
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
		for _, mins := range calendarConfig(settings, m.CalendarIdx).ReminderMinutes {
			fireAt := m.Start.Add(-time.Duration(mins) * time.Minute)
			if fireAt.After(now) && fireAt.Before(next) {
				next = fireAt
			}
		}
	}
	return next
}

// is_remindable applies the per-calendar skip-free and skip-all-day filters.
func is_remindable(m Meeting, cal config.CalendarConfig) bool {
	if cal.SkipFree && m.ShowAs == ShowAsFree {
		return false
	}
	return !cal.SkipAllDay || !m.IsAllDay
}

func calendarConfig(s config.Settings, idx int) config.CalendarConfig {
	if idx >= 0 && idx < len(s.Calendars) {
		return s.Calendars[idx]
	}
	// Fallback: empty config with safe defaults.
	return config.CalendarConfig{ReminderMinutes: []int{5}}
}
