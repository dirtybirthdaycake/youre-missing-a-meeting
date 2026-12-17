package calendar

import (
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func TestNextCheckTime_UsesInterval(t *testing.T) {
	now := time.Now()
	settings := config.Settings{
		CheckIntervalSeconds: 300,
		Calendars:            []config.CalendarConfig{},
	}
	next := NextCheckTime(nil, now, settings)
	expected := now.Add(300 * time.Second)
	diff := next.Sub(expected)
	if diff < 0 {
		diff = -diff
	}
	if diff > time.Second {
		t.Errorf("NextCheckTime without meetings should be ~interval, diff=%v", diff)
	}
}

func TestNextCheckTime_ShortenedByReminder(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	// Meeting in 3 minutes, reminder at 5 minutes before → fireAt = 2 minutes ago (past)
	// Meeting in 7 minutes, reminder at 5 minutes before → fireAt = 2 minutes from now
	meetings := []Meeting{
		{
			CalendarIdx: 0,
			Start:       now.Add(7 * time.Minute),
		},
	}
	settings := config.Settings{
		CheckIntervalSeconds: 300, // 5 minutes normally
		Calendars: []config.CalendarConfig{
			{ReminderMinutes: []int{5}},
		},
	}
	next := NextCheckTime(meetings, now, settings)
	// fireAt = now + 7min - 5min = now + 2min; should be before the 5min interval
	expected_fire := now.Add(2 * time.Minute)
	diff := next.Sub(expected_fire)
	if diff < 0 {
		diff = -diff
	}
	if diff > time.Second {
		t.Errorf("NextCheckTime should return fireAt=%v, got %v (diff %v)", expected_fire, next, diff)
	}
}

func TestCalendarConfig_ValidIdx(t *testing.T) {
	s := config.Settings{
		Calendars: []config.CalendarConfig{
			{ReminderMinutes: []int{10, 5}},
			{ReminderMinutes: []int{1}},
		},
	}
	cfg := calendar_config(s, 1)
	if len(cfg.ReminderMinutes) != 1 || cfg.ReminderMinutes[0] != 1 {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestCalendarConfig_OutOfBounds(t *testing.T) {
	s := config.Settings{
		Calendars: []config.CalendarConfig{
			{ReminderMinutes: []int{10}},
		},
	}
	cfg := calendar_config(s, 5) // out of bounds
	if len(cfg.ReminderMinutes) == 0 {
		t.Error("fallback config should have default reminder minutes")
	}
}

func TestPendingReminders_SkipAllDay(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 55, 0, 0, time.UTC)
	start := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	meetings := []Meeting{
		{UID: "ad1", Start: start, End: start.Add(time.Hour), IsAllDay: true},
	}
	settings := config.Settings{
		Calendars:         []config.CalendarConfig{{ReminderMinutes: []int{5}, SkipAllDay: true}},
		LateWindowMinutes: 10,
	}
	reminders := PendingReminders(meetings, now, settings, func(string, int) bool { return false })
	if len(reminders) != 0 {
		t.Errorf("expected 0 reminders for all-day event, got %d", len(reminders))
	}
}

func TestPendingReminders_SkipFree(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 55, 0, 0, time.UTC)
	start := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	meetings := []Meeting{
		{UID: "sf1", Start: start, End: start.Add(time.Hour), ShowAs: ShowAsFree},
	}
	settings := config.Settings{
		Calendars:         []config.CalendarConfig{{ReminderMinutes: []int{5}, SkipFree: true}},
		LateWindowMinutes: 10,
	}
	reminders := PendingReminders(meetings, now, settings, func(string, int) bool { return false })
	if len(reminders) != 0 {
		t.Errorf("expected 0 reminders for free event with SkipFree, got %d", len(reminders))
	}
}

func TestPendingReminders_FallbackCalendarIdx(t *testing.T) {
	// CalendarIdx out of bounds — should use fallback config (5 min reminder)
	now := time.Date(2026, 1, 1, 9, 55, 0, 0, time.UTC)
	start := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	meetings := []Meeting{
		{UID: "fb1", Start: start, End: start.Add(time.Hour), CalendarIdx: 99},
	}
	settings := config.Settings{
		Calendars:         []config.CalendarConfig{},
		LateWindowMinutes: 10,
	}
	reminders := PendingReminders(meetings, now, settings, func(string, int) bool { return false })
	// Fallback has 5 min reminder; now is 5 min before start → should fire
	if len(reminders) != 1 {
		t.Errorf("expected 1 reminder via fallback config, got %d", len(reminders))
	}
}
