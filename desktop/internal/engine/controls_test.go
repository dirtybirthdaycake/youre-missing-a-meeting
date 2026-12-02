package engine

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func TestPauseFor_ExpiresOnItsOwn(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	e.PauseFor(time.Hour)
	paused, until, forever := e.PauseState()
	if !paused || forever || until.Before(time.Now().Add(59*time.Minute)) {
		t.Fatalf("PauseFor(1h): paused=%v until=%v forever=%v", paused, until, forever)
	}
	e.PauseUntil(time.Now().Add(-time.Second))
	if e.Paused() {
		t.Error("a pause that ended in the past must not count as paused")
	}
}

func TestSetPaused_IsIndefiniteAndResumes(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	e.SetPaused(true)
	paused, until, forever := e.PauseState()
	if !paused || !forever || !until.IsZero() {
		t.Fatalf("SetPaused(true): paused=%v until=%v forever=%v", paused, until, forever)
	}
	e.Resume()
	if e.Paused() {
		t.Error("Resume must clear the pause")
	}
}

func TestControls_PersistAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	snooze := filepath.Join(dir, "snooze.json")
	e := New(test_settings(), test_state(t), nil, snooze)
	e.PauseFor(2 * time.Hour)
	e.SetCalendarMuted("https://example.com/a.ics", true)

	again := New(test_settings(), test_state(t), nil, snooze)
	if !again.Paused() {
		t.Error("timed pause was not restored")
	}
	if !again.CalendarMuted("https://example.com/a.ics") {
		t.Error("calendar mute was not restored")
	}
	if again.CalendarMuted("https://example.com/b.ics") {
		t.Error("unrelated calendar reported as muted")
	}
}

func TestMutedCalendar_DropsReminders(t *testing.T) {
	notified := false
	settings := test_settings()
	settings.DesktopNotifications = true
	settings.Calendars = []config.CalendarConfig{
		{URL: "https://example.com/muted.ics", ReminderMinutes: []int{5}},
		{URL: "https://example.com/loud.ics", ReminderMinutes: []int{5}},
	}
	e := New(settings, test_state(t), func(string, string) { notified = true }, "")
	e.SetCalendarMuted("https://example.com/muted.ics", true)

	muted := calendar.Reminder{
		Meeting:       calendar.Meeting{UID: "m1", Summary: "Muted", Start: time.Now().Add(5 * time.Minute), CalendarIdx: 0},
		MinutesBefore: 5,
	}
	e.dispatch(context.Background(), muted)
	if notified {
		t.Fatal("muted calendar must not notify")
	}
	if !e.state.HasSent(muted.Meeting.Key(), 5) {
		t.Error("reminder dropped for a muted calendar should be marked sent")
	}

	loud := calendar.Reminder{
		Meeting:       calendar.Meeting{UID: "m2", Summary: "Loud", Start: time.Now().Add(5 * time.Minute), CalendarIdx: 1},
		MinutesBefore: 5,
	}
	e.dispatch(context.Background(), loud)
	if !notified {
		t.Error("unmuted calendar should still notify")
	}

	e.SetCalendarMuted("https://example.com/muted.ics", false)
	if e.CalendarMuted("https://example.com/muted.ics") {
		t.Error("unmute did not take effect")
	}
}

func TestRefresh_DoesNotBlock(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	done := make(chan struct{})
	go func() {
		e.Refresh()
		e.Refresh() // second call with the wake channel full must not block
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Refresh blocked")
	}
}
