package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// muted_settings has a muted first calendar and an unmuted second one, both
// sending to the given webhook.
func muted_settings(webhook_url string) config.Settings {
	return config.Settings{
		CheckIntervalSeconds: 60,
		LateWindowMinutes:    2,
		DesktopNotifications: true,
		Calendars: []config.CalendarConfig{
			{URL: "http://example.com/muted.ics", ReminderMinutes: []int{5}, Muted: true},
			{URL: "http://example.com/loud.ics", ReminderMinutes: []int{5}},
		},
		Webhooks: []config.WebhookConfig{{URL: webhook_url, Format: config.FormatJSON}},
	}
}

func TestMuted_DispatchSendsNothing(t *testing.T) {
	var hooks atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hooks.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	var notified atomic.Int32
	e := New(muted_settings(srv.URL), test_state(t), func(string, string) { notified.Add(1) }, "")

	muted := calendar.Reminder{
		Meeting:       calendar.Meeting{UID: "m1", Summary: "Muted", Start: time.Now().Add(5 * time.Minute), CalendarIdx: 0},
		MinutesBefore: 5,
	}
	e.dispatch(context.Background(), muted)
	e.sends.Wait()
	if notified.Load() != 0 || hooks.Load() != 0 {
		t.Errorf("muted calendar sent alerts: desktop=%d webhook=%d", notified.Load(), hooks.Load())
	}
	if !e.state.HasSent(muted.Meeting.Key(), 5) {
		t.Error("muted reminder should be marked sent so unmuting does not replay it")
	}

	loud := calendar.Reminder{
		Meeting:       calendar.Meeting{UID: "l1", Summary: "Loud", Start: time.Now().Add(5 * time.Minute), CalendarIdx: 1},
		MinutesBefore: 5,
	}
	e.dispatch(context.Background(), loud)
	e.sends.Wait()
	if notified.Load() != 1 || hooks.Load() != 1 {
		t.Errorf("unmuted calendar: desktop=%d webhook=%d, want 1 and 1", notified.Load(), hooks.Load())
	}
}

func TestMuted_ExpiredSnoozeNotAnnounced(t *testing.T) {
	var notified atomic.Int32
	e := New(muted_settings("http://127.0.0.1:0"), test_state(t), func(string, string) { notified.Add(1) }, "")
	e.settings.Webhooks = nil

	now := time.Now()
	m := calendar.Meeting{UID: "s1", Summary: "Snoozed", Start: now.Add(2 * time.Minute), End: now.Add(time.Hour), CalendarIdx: 0}
	e.snoozed[m.Key()] = now.Add(-time.Second)
	e.fire_expired_snoozes(context.Background(), []calendar.Meeting{m}, now)
	if notified.Load() != 0 {
		t.Error("snooze on a muted calendar must not be announced")
	}
	if len(e.snoozed) != 0 {
		t.Error("expired snooze should still be cleared")
	}
}

func TestMuted_LeftOutOfAgenda(t *testing.T) {
	e := New(muted_settings("http://127.0.0.1:0"), test_state(t), nil, "")
	ref := time.Now()
	e.meetings = []calendar.Meeting{
		{UID: "a", Summary: "Muted", Start: ref, End: ref.Add(time.Hour), CalendarIdx: 0},
		{UID: "b", Summary: "Loud", Start: ref, End: ref.Add(time.Hour), CalendarIdx: 1},
	}
	got := e.agenda_meetings(ref)
	if len(got) != 1 || got[0].Summary != "Loud" {
		t.Errorf("agenda = %+v, want only the unmuted meeting", got)
	}
}

func TestMuted_MeetingsStillListed(t *testing.T) {
	e := New(muted_settings("http://127.0.0.1:0"), test_state(t), nil, "")
	ref := time.Now()
	e.meetings = []calendar.Meeting{{UID: "a", Summary: "Muted", Start: ref.Add(time.Hour), CalendarIdx: 0}}
	if len(e.UpcomingMeetings()) != 1 {
		t.Error("muted calendar's meetings must stay visible")
	}
}
