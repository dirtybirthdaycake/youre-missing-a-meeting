package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// A minimal .ics feed with a meeting 1 minute from now.
func ics_with_meeting_in(d time.Duration) string {
	start := time.Now().UTC().Add(d)
	end := start.Add(30 * time.Minute)
	const fmt_dt = "20060102T150405Z"
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:eng-test@test\r\n" +
		"SUMMARY:Engine Test Meeting\r\n" +
		"DTSTART:" + start.Format(fmt_dt) + "\r\n" +
		"DTEND:" + end.Format(fmt_dt) + "\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
}

func TestStartStop(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nEND:VCALENDAR\r\n"))
	}))
	defer srv.Close()

	s, _ := calendar.LoadState(t.TempDir())
	settings := config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    2,
		Calendars: []config.CalendarConfig{
			{URL: srv.URL, ReminderMinutes: []int{5}},
		},
	}

	e := New(settings, s, nil, "")
	e.Start()
	wait_for_fetch(t, e)
	e.Stop()

	// Verify the engine reached OK status after fetching.
	status, err := e.Status()
	if status != StatusOK {
		t.Errorf("expected StatusOK after fetch, got %v (err=%v)", status, err)
	}
}

// wait_for_fetch returns once a fetch round that started after the call has
// finished. A fixed sleep instead fails on a slow or busy CI runner.
func wait_for_fetch(t *testing.T, e *Engine) {
	t.Helper()
	select {
	case <-e.Refresh():
	case <-time.After(10 * time.Second):
		t.Fatal("no fetch round finished")
	}
}

func TestStartStop_FetchFail(t *testing.T) {
	s, _ := calendar.LoadState(t.TempDir())
	settings := config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    2,
		Calendars: []config.CalendarConfig{
			{URL: "http://127.0.0.1:1", ReminderMinutes: []int{5}}, // unreachable
		},
	}

	e := New(settings, s, nil, "")
	e.Start()
	wait_for_fetch(t, e)
	e.Stop()

	status, err := e.Status()
	if status != StatusFetchFail {
		t.Errorf("expected StatusFetchFail, got %v (err=%v)", status, err)
	}
}

func TestDispatch_Notify(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return a meeting 2 minutes from now so the 5-min reminder fires.
		_, _ = w.Write([]byte(ics_with_meeting_in(2 * time.Minute)))
	}))
	defer srv.Close()

	s, _ := calendar.LoadState(t.TempDir())
	settings := config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    10, // wide window so the reminder fires
		DesktopNotifications: true,
		Calendars: []config.CalendarConfig{
			{URL: srv.URL, ReminderMinutes: []int{5}},
		},
	}

	notified := make(chan struct{}, 1)
	notify_fn := func(title, body string) {
		select {
		case notified <- struct{}{}:
		default:
		}
	}

	e := New(settings, s, notify_fn, "")
	e.Start()

	select {
	case <-notified:
		// Good — notification fired.
	case <-time.After(2 * time.Second):
		t.Error("notification was not sent within 2 seconds")
	}

	e.Stop()
}

func TestDispatch_Snoozed(t *testing.T) {
	// Fixed feed so the occurrence key is stable across fetches.
	ics := ics_with_meeting_in(2 * time.Minute)
	parsed, err := calendar.Parse([]byte(ics), 0)
	if err != nil || len(parsed) != 1 {
		t.Fatalf("parse test feed: %v (%d meetings)", err, len(parsed))
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics))
	}))
	defer srv.Close()

	s, _ := calendar.LoadState(t.TempDir())
	settings := config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    10,
		DesktopNotifications: true,
		Calendars: []config.CalendarConfig{
			{URL: srv.URL, ReminderMinutes: []int{5}},
		},
	}

	notified := make(chan struct{}, 1)
	notify_fn := func(title, body string) {
		select {
		case notified <- struct{}{}:
		default:
		}
	}

	e := New(settings, s, notify_fn, "")
	// Pre-snooze the meeting so no notification fires.
	e.Snooze(parsed[0].Key(), 10*time.Minute)
	e.Start()

	select {
	case <-notified:
		t.Error("notification should not fire for snoozed meeting")
	case <-time.After(500 * time.Millisecond):
		// Good — no notification.
	}

	// A short snooze on a running engine re-announces the meeting when it
	// expires, without waiting for the next poll.
	e.Snooze(parsed[0].Key(), 100*time.Millisecond)
	select {
	case <-notified:
	case <-time.After(3 * time.Second):
		t.Error("snoozed meeting was not re-announced after the snooze expired")
	}

	e.Stop()
}

// Regression: Stop used to block forever on an engine that was never started
// (first launch with no config), which froze the app on Save and on Quit.
func TestStop_WithoutStart(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	done := make(chan struct{})
	go func() {
		e.Stop()
		e.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Stop blocked on an engine that was never started")
	}
}

func TestRestartWithNewSettings(t *testing.T) {
	ics := ics_with_meeting_in(2 * time.Minute)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics))
	}))
	defer srv.Close()

	notified := make(chan struct{}, 4)
	e := New(config.Settings{CheckIntervalSeconds: 1}, test_state(t), func(string, string) {
		notified <- struct{}{}
	}, "")
	e.Start()
	e.Stop()

	e.UpdateSettings(config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    10,
		DesktopNotifications: true,
		Calendars:            []config.CalendarConfig{{URL: srv.URL, ReminderMinutes: []int{5}}},
	})
	e.Start()
	defer e.Stop()
	select {
	case <-notified:
	case <-time.After(3 * time.Second):
		t.Fatal("restarted engine did not pick up the new calendar")
	}
}

func TestPaused_DropsReminders(t *testing.T) {
	notified := false
	e := New(test_settings(), test_state(t), func(string, string) { notified = true }, "")
	e.SetPaused(true)
	r := calendar.Reminder{
		Meeting:       calendar.Meeting{UID: "p1", Summary: "Paused", Start: time.Now().Add(5 * time.Minute)},
		MinutesBefore: 5,
	}
	e.dispatch(context.Background(), r)
	if notified {
		t.Error("paused engine must not notify")
	}
	if !e.state.HasSent(r.Meeting.Key(), 5) {
		t.Error("reminder dropped while paused should be marked sent, not replayed on resume")
	}
}

// One calendar going down must not hide the meetings of the others.
func TestFetchAll_KeepsHealthyCalendars(t *testing.T) {
	ics := ics_with_meeting_in(30 * time.Minute)
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics))
	}))
	defer good.Close()
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer bad.Close()

	e := New(config.Settings{
		CheckIntervalSeconds: 60,
		Calendars: []config.CalendarConfig{
			{URL: bad.URL, Name: "Broken", ReminderMinutes: []int{5}},
			{URL: good.URL, ReminderMinutes: []int{5}},
		},
	}, test_state(t), nil, "")
	meetings, err := e.fetch_all(context.Background())
	if err == nil || !strings.Contains(err.Error(), "Broken") || !strings.Contains(err.Error(), "401") {
		t.Errorf("want an error naming the broken calendar and its cause, got %v", err)
	}
	if len(meetings) != 1 {
		t.Errorf("want the healthy calendar's meeting, got %d", len(meetings))
	}
}
