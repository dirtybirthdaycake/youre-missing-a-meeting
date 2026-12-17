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

// --- dispatch direct tests ---

func TestDispatch_MeetingStartingNow(t *testing.T) {
	var got_title string
	notify_fn := func(title, body string) { got_title = title }

	s := test_state(t)
	settings := test_settings()
	settings.DesktopNotifications = true
	e := New(settings, s, notify_fn, "")

	r := calendar.Reminder{
		Meeting:       calendar.Meeting{UID: "uid-now", Summary: "Stand-up", Start: time.Now()},
		MinutesBefore: 0,
	}
	e.dispatch(context.Background(), r)

	if got_title != "Meeting starting now" {
		t.Errorf("want 'Meeting starting now', got %q", got_title)
	}
}

func TestDispatch_WebhookSendFails(t *testing.T) {
	s := test_state(t)
	settings := config.Settings{
		CheckIntervalSeconds: 60,
		LateWindowMinutes:    2,
		DesktopNotifications: false,
		Calendars: []config.CalendarConfig{
			{URL: "http://example.com", ReminderMinutes: []int{5}},
		},
		Webhooks: []config.WebhookConfig{
			// Port 1 is never open — connection refused.
			{URL: "http://127.0.0.1:1", Format: config.FormatJSON},
		},
	}
	e := New(settings, s, nil, "")

	r := calendar.Reminder{
		Meeting:       calendar.Meeting{UID: "uid-wh-fail", Summary: "Webhook Fail Meeting", CalendarIdx: 0},
		MinutesBefore: 5,
	}
	// Should not panic; logs the error and continues. Bound the retries so the
	// test does not wait out the full backoff.
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	e.dispatch(ctx, r)
}

func TestDispatch_WebhookCalendarIdxFiltered(t *testing.T) {
	webhook_hit := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case webhook_hit <- struct{}{}:
		default:
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	s := test_state(t)
	settings := config.Settings{
		CheckIntervalSeconds: 60,
		LateWindowMinutes:    2,
		DesktopNotifications: false,
		Calendars: []config.CalendarConfig{
			{URL: "http://example.com", ReminderMinutes: []int{5}},
			{URL: "http://example.com/2", ReminderMinutes: []int{5}},
		},
		Webhooks: []config.WebhookConfig{
			// Calendars: [2] means only 1-indexed calendar 2 (index 1)
			{URL: srv.URL, Format: config.FormatJSON, Calendars: []int{2}},
		},
	}
	e := New(settings, s, nil, "")

	// Reminder for calendar 0 — webhook is for calendar 1, should be skipped.
	r := calendar.Reminder{
		Meeting:       calendar.Meeting{UID: "uid-filter", Summary: "Filtered", CalendarIdx: 0},
		MinutesBefore: 5,
	}
	e.dispatch(context.Background(), r)

	select {
	case <-webhook_hit:
		t.Error("webhook should not have been called for calendar index 0")
	case <-time.After(200 * time.Millisecond):
		// Good — webhook was filtered out.
	}
}

// dispatch skips everything (notification + webhook) when meeting is actively snoozed.
func TestDispatch_ActiveSnooze_SkipsNotification(t *testing.T) {
	notified := false
	notify_fn := func(title, body string) { notified = true }

	s := test_state(t)
	settings := test_settings()
	settings.DesktopNotifications = true
	e := New(settings, s, notify_fn, "")

	r := calendar.Reminder{
		Meeting:       calendar.Meeting{UID: "uid-snoozed", Summary: "Snoozed Meeting", Start: time.Now().Add(5 * time.Minute)},
		MinutesBefore: 5,
	}
	e.snoozeMu.Lock()
	e.snoozed[r.Meeting.Key()] = time.Now().Add(10 * time.Minute)
	e.snoozeMu.Unlock()

	e.dispatch(context.Background(), r)

	if notified {
		t.Error("notification must not fire for an actively snoozed meeting")
	}
}

// --- fetch_all with auth ---

func TestFetchAll_WithBearerAuth(t *testing.T) {
	var got_auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got_auth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nEND:VCALENDAR\r\n"))
	}))
	defer srv.Close()

	settings := config.Settings{
		Calendars: []config.CalendarConfig{
			{URL: srv.URL, BearerToken: "tok123", ReminderMinutes: []int{5}},
		},
	}
	e := New(settings, test_state(t), nil, "")

	_, err := e.fetch_all(context.Background())
	if err != nil {
		t.Fatalf("fetch_all failed: %v", err)
	}
	if got_auth != "Bearer tok123" {
		t.Errorf("want 'Bearer tok123', got %q", got_auth)
	}
}

// --- agenda_body ---

func TestAgendaBody_FewMeetings(t *testing.T) {
	now := time.Now()
	meetings := []calendar.Meeting{
		{Summary: "Alpha", Start: now.Add(1 * time.Hour)},
		{Summary: "Beta", Start: now.Add(2 * time.Hour)},
	}
	body := agenda_body(meetings)
	if !strings.Contains(body, "2 meeting(s) today") {
		t.Errorf("expected count line, got %q", body)
	}
	if !strings.Contains(body, "Alpha") || !strings.Contains(body, "Beta") {
		t.Errorf("expected meeting names in body, got %q", body)
	}
}

func TestAgendaBody_MoreThanFiveMeetings(t *testing.T) {
	now := time.Now()
	var meetings []calendar.Meeting
	for i := 0; i < 7; i++ {
		meetings = append(meetings, calendar.Meeting{
			Summary: "M",
			Start:   now.Add(time.Duration(i+1) * time.Hour),
		})
	}
	body := agenda_body(meetings)
	if !strings.Contains(body, "7 meeting(s) today") {
		t.Errorf("expected count line, got %q", body)
	}
	if !strings.Contains(body, "and 2 more") {
		t.Errorf("expected 'and 2 more', got %q", body)
	}
}
