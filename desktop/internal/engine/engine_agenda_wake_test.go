package engine

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// wake_clock is an injectable wall clock shared between the test and the
// engine goroutine: advancing it stands in for a machine waking from sleep,
// where the wall clock jumps while monotonic timers stand still.
type wake_clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *wake_clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *wake_clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// ics_meetings_on builds a calendar with one named meeting per start time.
func ics_meetings_on(names []string, starts []time.Time) string {
	out := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n"
	for i, s := range starts {
		out += "BEGIN:VEVENT\r\n" +
			"UID:wake-" + string(rune('0'+i)) + "@test\r\n" +
			"SUMMARY:" + names[i] + "\r\n" +
			"DTSTART:" + s.UTC().Format("20060102T150405Z") + "\r\n" +
			"DTEND:" + s.Add(30*time.Minute).UTC().Format("20060102T150405Z") + "\r\n" +
			"END:VEVENT\r\n"
	}
	return out + "END:VCALENDAR\r\n"
}

// wake_settings builds settings whose daily agenda fires at agenda_time, with
// a one-second check so the engine keeps fetching during the test.
func wake_settings(t *testing.T, cal_srv *httptest.Server, agenda_time string) config.Settings {
	t.Helper()
	return config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    2,
		DesktopNotifications: true,
		DailyAgendaEnabled:   true,
		DailyAgendaTime:      agenda_time,
		Calendars: []config.CalendarConfig{
			{URL: cal_srv.URL, ReminderMinutes: []int{5}},
		},
	}
}

// wake_engine builds an engine on the injected clock with a ten-millisecond
// agenda step, so a clock jump is noticed within one step.
func wake_engine(t *testing.T, settings config.Settings, clock *wake_clock, notified chan string) *Engine {
	t.Helper()
	s, _ := calendar.LoadState(t.TempDir())
	e := New(settings, s, func(title, body string) {
		if title == "Your day at a glance" {
			select {
			case notified <- body:
			default:
			}
		}
	}, "")
	e.now_fn = clock.Now
	e.agenda_step = 10 * time.Millisecond
	return e
}

// wait_for_feed blocks until the engine has fetched its calendar, or fails.
func wait_for_feed(t *testing.T, e *Engine) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for len(e.UpcomingMeetings()) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the calendar feed never loaded")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// A clock jump forward past the agenda time must send the current day's
// agenda within one step (#191): a suspended machine jumps the wall clock
// while its timers stand still.
func TestDailyAgenda_ClockJumpFiresCurrentDay(t *testing.T) {
	base := time.Date(2026, time.December, 3, 7, 0, 0, 0, time.Local) // a Thursday
	fire := base.Add(30 * time.Minute)
	meeting_at := base.Add(5 * time.Hour)

	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_meetings_on([]string{"Thursday Standup"}, []time.Time{meeting_at})))
	}))
	defer cal_srv.Close()

	clock := &wake_clock{now: base}
	notified := make(chan string, 1)
	e := wake_engine(t, wake_settings(t, cal_srv, fire.Format("15:04")), clock, notified)
	e.Start()
	defer e.Stop()
	wait_for_feed(t, e)

	time.Sleep(50 * time.Millisecond) // let the agenda loop arm its wait
	clock.advance(90 * time.Minute)   // wake at 08:30, past the 07:30 fire time

	select {
	case body := <-notified:
		if !strings.Contains(body, "Thursday Standup") {
			t.Errorf("agenda body %q is not the current day's", body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("agenda did not fire within one step of the clock jump")
	}
}

// Waking after the agenda time on a later day must send that day's agenda,
// not the stale day the wait was armed for (#191).
func TestDailyAgenda_WakeOnLaterDaySendsThatDay(t *testing.T) {
	base := time.Date(2026, time.December, 3, 7, 0, 0, 0, time.Local) // a Thursday
	fire := base.Add(30 * time.Minute)
	thursday_noon := base.Add(5 * time.Hour)
	monday_noon := time.Date(2026, time.December, 7, 12, 0, 0, 0, time.Local)

	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_meetings_on(
			[]string{"Thursday Session", "Monday Session"},
			[]time.Time{thursday_noon, monday_noon},
		)))
	}))
	defer cal_srv.Close()

	clock := &wake_clock{now: base}
	notified := make(chan string, 1)
	e := wake_engine(t, wake_settings(t, cal_srv, fire.Format("15:04")), clock, notified)
	// Thursday's agenda has already been sent; the machine then sleeps
	// through to Monday morning.
	e.agenda_sent_day = base.YearDay()
	e.Start()
	defer e.Stop()
	wait_for_feed(t, e)

	time.Sleep(50 * time.Millisecond)
	clock.advance(4*24*time.Hour + 75*time.Minute) // Monday 08:15, past Monday's 07:30

	select {
	case body := <-notified:
		if !strings.Contains(body, "Monday Session") {
			t.Errorf("agenda body %q is not Monday's", body)
		}
		if strings.Contains(body, "Thursday Session") {
			t.Errorf("stale agenda sent after the wake: %q", body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no agenda sent after waking past the later day's fire time")
	}
	select {
	case body := <-notified:
		t.Errorf("agenda fired a second time: %q", body)
	default:
	}
}

// Waking on a later day but before that day's agenda time must wait for the
// agenda time, not send the agenda early: an early send also marked the day
// as done, so the agenda never came at the time the user chose.
func TestDailyAgenda_WakeBeforeLaterDaysTimeWaits(t *testing.T) {
	base := time.Date(2026, time.December, 3, 7, 0, 0, 0, time.Local) // a Thursday
	fire := base.Add(30 * time.Minute)
	friday_noon := time.Date(2026, time.December, 4, 12, 0, 0, 0, time.Local)

	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_meetings_on([]string{"Friday Review"}, []time.Time{friday_noon})))
	}))
	defer cal_srv.Close()

	clock := &wake_clock{now: base}
	notified := make(chan string, 1)
	e := wake_engine(t, wake_settings(t, cal_srv, fire.Format("15:04")), clock, notified)
	// Thursday's agenda has gone out; the machine sleeps until Friday 07:15,
	// a quarter of an hour before Friday's agenda time.
	e.agenda_sent_day = base.YearDay()
	e.Start()
	defer e.Stop()
	wait_for_feed(t, e)

	time.Sleep(50 * time.Millisecond)
	clock.advance(24*time.Hour + 15*time.Minute)

	select {
	case body := <-notified:
		t.Fatalf("agenda sent before Friday's agenda time: %q", body)
	case <-time.After(200 * time.Millisecond):
	}

	clock.advance(20 * time.Minute) // Friday 07:35
	select {
	case body := <-notified:
		if !strings.Contains(body, "Friday Review") {
			t.Errorf("agenda body %q is not Friday's", body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no agenda sent once Friday's agenda time passed")
	}
}
