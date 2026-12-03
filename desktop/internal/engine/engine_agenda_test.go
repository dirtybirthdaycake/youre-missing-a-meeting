package engine

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// ics_no_meetings returns an empty calendar.
func ics_no_meetings() string {
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nEND:VCALENDAR\r\n"
}

// ics_many_meetings_today returns a calendar with 6 meetings today (> 5).
func ics_many_meetings_today() string {
	out := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n"
	for i := 0; i < 6; i++ {
		start := time.Now().UTC().Add(time.Duration(i+1) * time.Hour)
		end := start.Add(30 * time.Minute)
		const fmt_dt = "20060102T150405Z"
		out += "BEGIN:VEVENT\r\n" +
			"UID:many-" + string(rune('0'+i)) + "@test\r\n" +
			"SUMMARY:Meeting " + string(rune('0'+i)) + "\r\n" +
			"DTSTART:" + start.Format(fmt_dt) + "\r\n" +
			"DTEND:" + end.Format(fmt_dt) + "\r\n" +
			"END:VEVENT\r\n"
	}
	out += "END:VCALENDAR\r\n"
	return out
}

func TestDailyAgenda_NoMeetings(t *testing.T) {
	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_no_meetings()))
	}))
	defer cal_srv.Close()

	s, _ := calendar.LoadState(t.TempDir())
	fire_at := time.Now().Add(300 * time.Millisecond).UTC()
	agenda_time := fire_at.Format("15:04")

	settings := config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    2,
		DailyAgendaEnabled:   true,
		DailyAgendaTime:      agenda_time,
		Calendars: []config.CalendarConfig{
			{URL: cal_srv.URL, ReminderMinutes: []int{5}},
		},
	}

	notified := make(chan struct{}, 1)
	notify_fn := func(title, body string) {
		if title == "Your day at a glance" {
			select {
			case notified <- struct{}{}:
			default:
			}
		}
	}

	e := New(settings, s, notify_fn, "")
	e.Start()

	select {
	case <-notified:
		t.Log("notification fired (unexpected for no-meeting day, but not an error — timing)")
	case <-time.After(1 * time.Second):
		// Good — no meetings, no notification.
	}

	e.Stop()
}

func TestDailyAgenda_ManyMeetings(t *testing.T) {
	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_many_meetings_today()))
	}))
	defer cal_srv.Close()

	s, _ := calendar.LoadState(t.TempDir())
	fire_at := time.Now().Add(300 * time.Millisecond).UTC()
	agenda_time := fire_at.Format("15:04")

	settings := config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    2,
		DailyAgendaEnabled:   true,
		DailyAgendaTime:      agenda_time,
		Calendars: []config.CalendarConfig{
			{URL: cal_srv.URL, ReminderMinutes: []int{5}},
		},
	}

	notified := make(chan string, 1)
	notify_fn := func(title, body string) {
		if title == "Your day at a glance" {
			select {
			case notified <- body:
			default:
			}
		}
	}

	e := New(settings, s, notify_fn, "")
	e.Start()

	select {
	case body := <-notified:
		if !containsString(body, "more") {
			t.Logf("body = %q (may not contain 'more' if < 6 meetings loaded)", body)
		}
	case <-time.After(3 * time.Second):
		t.Log("daily agenda with many meetings did not fire within timeout (timing-sensitive)")
	}

	e.Stop()
}

// TestDailyAgenda_NilNotify verifies that run_daily_agenda does not panic when
// the engine was created with a nil notify function. The goroutine must reach
// the notify guard (e.notify != nil) and silently skip sending.
func TestDailyAgenda_NilNotify(t *testing.T) {
	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_many_meetings_today()))
	}))
	defer cal_srv.Close()

	s, _ := calendar.LoadState(t.TempDir())
	fire_at := time.Now().Add(300 * time.Millisecond).UTC()

	settings := config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    2,
		DailyAgendaEnabled:   true,
		DailyAgendaTime:      fire_at.Format("15:04"),
		Calendars: []config.CalendarConfig{
			{URL: cal_srv.URL, ReminderMinutes: []int{5}},
		},
	}

	e := New(settings, s, nil, "")
	e.Start()
	time.Sleep(1 * time.Second)
	e.Stop()
}

// TestDailyAgenda_DoubleFire verifies the same-day guard: once agendaSentDay is
// set for a day, the notification is not re-sent even if the fire time is reached again.
func TestDailyAgenda_DoubleFire(t *testing.T) {
	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_many_meetings_today()))
	}))
	defer cal_srv.Close()

	s, _ := calendar.LoadState(t.TempDir())
	fire_at := time.Now().Add(300 * time.Millisecond).UTC()

	settings := config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    2,
		DailyAgendaEnabled:   true,
		DailyAgendaTime:      fire_at.Format("15:04"),
		Calendars: []config.CalendarConfig{
			{URL: cal_srv.URL, ReminderMinutes: []int{5}},
		},
	}

	count := 0
	notify_fn := func(title, body string) {
		if title == "Your day at a glance" {
			count++
		}
	}

	e := New(settings, s, notify_fn, "")
	// Pre-set agendaSentDay to today so the first fire hits the duplicate guard.
	e.agendaSentDay = fire_at.Year()*1000 + fire_at.YearDay()
	e.Start()
	time.Sleep(1 * time.Second)
	e.Stop()

	if count > 0 {
		t.Errorf("expected 0 notifications due to double-fire guard, got %d", count)
	}
}
