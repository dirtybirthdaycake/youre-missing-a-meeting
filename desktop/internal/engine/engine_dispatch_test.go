package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// ics for a meeting that fires a reminder immediately (now inside the late window).
func ics_reminder_now() string {
	// Meeting 1 minute from now, late window 10 min → fireAt (5 min before) is 4 min ago.
	start := time.Now().UTC().Add(1 * time.Minute)
	end := start.Add(30 * time.Minute)
	const fmt_dt = "20060102T150405Z"
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:dispatch-test@test\r\n" +
		"SUMMARY:Dispatch Test\r\n" +
		"DTSTART:" + start.Format(fmt_dt) + "\r\n" +
		"DTEND:" + end.Format(fmt_dt) + "\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
}

func TestDispatch_WebhookFired(t *testing.T) {
	webhook_hit := make(chan struct{}, 1)
	webhook_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case webhook_hit <- struct{}{}:
		default:
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer webhook_srv.Close()

	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_reminder_now()))
	}))
	defer cal_srv.Close()

	s, _ := calendar.LoadState(t.TempDir())
	settings := config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    10,
		DesktopNotifications: false,
		Calendars: []config.CalendarConfig{
			{URL: cal_srv.URL, ReminderMinutes: []int{5}},
		},
		Webhooks: []config.WebhookConfig{
			{URL: webhook_srv.URL, Format: config.FormatJSON},
		},
	}

	e := New(settings, s, nil, "")
	e.Start()

	select {
	case <-webhook_hit:
		// good
	case <-time.After(2 * time.Second):
		t.Error("webhook was not called within 2 seconds")
	}

	e.Stop()
}

func TestDispatch_PausedDropsReminder(t *testing.T) {
	webhook_hit := make(chan struct{}, 1)
	webhook_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case webhook_hit <- struct{}{}:
		default:
		}
	}))
	defer webhook_srv.Close()

	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_reminder_now()))
	}))
	defer cal_srv.Close()

	s, _ := calendar.LoadState(t.TempDir())
	settings := config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    10,
		DesktopNotifications: true,
		Calendars:            []config.CalendarConfig{{URL: cal_srv.URL, ReminderMinutes: []int{5}}},
		Webhooks:             []config.WebhookConfig{{URL: webhook_srv.URL, Format: config.FormatJSON}},
	}
	notified := make(chan struct{}, 1)
	notify_fn := func(title, body string) {
		select {
		case notified <- struct{}{}:
		default:
		}
	}

	e := New(settings, s, notify_fn, "")
	e.SetPaused(true)
	e.Start()
	deadline := time.After(2 * time.Second)
	is_sent := func() bool {
		meetings := e.UpcomingMeetings()
		return len(meetings) == 1 && s.HasSent(meetings[0].Key(), 5)
	}
	for !is_sent() {
		select {
		case <-deadline:
			e.Stop()
			t.Fatal("paused reminder was not marked sent")
		case <-time.After(20 * time.Millisecond):
		}
	}
	e.Stop()

	select {
	case <-notified:
		t.Error("desktop notification sent while paused")
	case <-webhook_hit:
		t.Error("webhook called while paused")
	default:
	}
}

func TestDispatch_BrokenCalendarDoesNotBlockOthers(t *testing.T) {
	broken_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer broken_srv.Close()
	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_reminder_now()))
	}))
	defer cal_srv.Close()

	s, _ := calendar.LoadState(t.TempDir())
	settings := config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    10,
		DesktopNotifications: true,
		Calendars: []config.CalendarConfig{
			{URL: broken_srv.URL, ReminderMinutes: []int{5}},
			{URL: cal_srv.URL, ReminderMinutes: []int{5}},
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
	case <-time.After(2 * time.Second):
		t.Error("reminder from the healthy calendar was blocked by the broken one")
	}
	e.Stop()

	if status, err := e.Status(); status != StatusFetchFail || err == nil {
		t.Errorf("status = %v (%v), want fetch failed with an error", status, err)
	}
}

func TestFetchAll_FailedCalendarKeepsLastGoodMeetings(t *testing.T) {
	failing := false
	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failing {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(ics_reminder_now()))
	}))
	defer cal_srv.Close()

	settings := config.Settings{
		Calendars: []config.CalendarConfig{{URL: cal_srv.URL, ReminderMinutes: []int{5}}},
	}
	e := New(settings, nil, nil, "")

	first, err := e.fetchAll(context.Background())
	if err != nil || len(first) != 1 {
		t.Fatalf("first fetch: %d meetings, err %v", len(first), err)
	}

	failing = true
	second, err := e.fetchAll(context.Background())
	if err == nil {
		t.Error("expected an error when the feed fails")
	}
	if len(second) != 1 || second[0].UID != first[0].UID {
		t.Errorf("failed fetch should fall back to last good meetings, got %+v", second)
	}
}

func TestDispatch_ExpiredSnoozeCleared(t *testing.T) {
	notified := make(chan struct{}, 1)
	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_reminder_now()))
	}))
	defer cal_srv.Close()

	s, _ := calendar.LoadState(t.TempDir())
	settings := config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    10,
		DesktopNotifications: true,
		Calendars: []config.CalendarConfig{
			{URL: cal_srv.URL, ReminderMinutes: []int{5}},
		},
	}

	notify_fn := func(title, body string) {
		select {
		case notified <- struct{}{}:
		default:
		}
	}

	e := New(settings, s, notify_fn, "")
	// Set a snooze that has already expired — it should be cleared during dispatch.
	e.snoozeMu.Lock()
	e.snoozed["dispatch-test@test"] = time.Now().Add(-1 * time.Minute)
	e.snoozeMu.Unlock()

	e.Start()

	select {
	case <-notified:
		// Good — expired snooze was cleared and notification fired.
	case <-time.After(2 * time.Second):
		t.Error("notification should fire after expired snooze is cleared")
	}

	e.Stop()

	// Verify the expired snooze entry was removed.
	e.snoozeMu.Lock()
	_, still_there := e.snoozed["dispatch-test@test"]
	e.snoozeMu.Unlock()
	if still_there {
		t.Error("expired snooze entry should have been removed from map")
	}
}

// A webhook that never answers must not hold back the desktop alert for
// another meeting in the same check.
func TestDispatch_SlowWebhookDoesNotBlockLoop(t *testing.T) {
	release := make(chan struct{})
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	defer hook.Close()
	defer close(release)

	now := time.Now()
	settings := config.DefaultSettings()
	settings.Calendars = []config.CalendarConfig{{URL: "http://unused", ReminderMinutes: []int{5}}}
	settings.Webhooks = []config.WebhookConfig{{URL: hook.URL}}
	var titles []string
	notify := func(title, _ string) { titles = append(titles, title) }
	state, _ := calendar.LoadState(t.TempDir())
	e := New(settings, state, notify, "")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i, uid := range []string{"a", "b"} {
			m := calendar.Meeting{UID: uid, Summary: uid, Start: now.Add(time.Duration(5+i) * time.Minute), End: now.Add(time.Hour)}
			e.dispatch(ctx, calendar.Reminder{Meeting: m, MinutesBefore: 5, FireAt: now})
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("dispatch blocked on a webhook that never answers")
	}
	if len(titles) != 2 {
		t.Errorf("desktop alerts = %v, want two", titles)
	}
	cancel()
	e.sends.Wait()
}
