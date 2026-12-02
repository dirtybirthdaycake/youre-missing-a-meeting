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
func (r Reminder) Title(now time.Time) string {
	until := r.Meeting.Start.Sub(now)
	mins := int((until + 30*time.Second) / time.Minute)
	switch {
	case until >= 30*time.Second:
		return fmt.Sprintf("Meeting in %d min", mins)
	case until > -time.Minute:
		return "Meeting starting now"
	default:
		return fmt.Sprintf("Meeting started %d min ago", int(-until/time.Minute))
	}
}

// MinutesLeft returns the whole minutes from now until the meeting starts,
// rounded up, so a reminder delivered late states the real time remaining.
// It is 0 once the meeting has started.
func (r Reminder) MinutesLeft(now time.Time) int {
	left := r.Meeting.Start.Sub(now)
	if left <= 0 {
		return 0
	}
	return int((left + time.Minute - 1) / time.Minute)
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

		if calCfg.SkipFree && m.ShowAs == ShowAsFree {
			continue
		}
		if calCfg.SkipAllDay && m.IsAllDay {
			continue
		}

		// Collect all reminders that are due for this meeting. A reminder
		// that was already sent still counts: once a more urgent one has gone
		// out, the less urgent ones behind it must never fire afterwards.
		key := m.Key()
		var dueMinutes []int
		most_urgent_sent := -1
		for _, mins := range calCfg.ReminderMinutes {
			fireAt := m.Start.Add(-time.Duration(mins) * time.Minute)
			if now.Before(fireAt) {
				continue
			}
			if alreadySent(key, mins) {
				if most_urgent_sent < 0 || mins < most_urgent_sent {
					most_urgent_sent = mins
				}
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
		if most_urgent_sent >= 0 && most_urgent_sent < mins {
			continue
		}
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

func calendarConfig(s config.Settings, idx int) config.CalendarConfig {
	if idx >= 0 && idx < len(s.Calendars) {
		return s.Calendars[idx]
	}
	// Fallback: empty config with safe defaults.
	return config.CalendarConfig{ReminderMinutes: []int{5}}
}
