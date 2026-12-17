package engine

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
)

// The daily agenda tests run the engine on an injected clock (wake_clock):
// the clock starts at 07:00, the agenda is due at 07:30, and advancing the
// clock past it fires the agenda within one ten-millisecond step. Earlier
// versions set the agenda time to the current minute of the real clock,
// which made it due tomorrow, so they never saw it fire and passed whatever
// the engine did.

// agenda_base is 07:00 on a Thursday; the agenda is due at 07:30.
var agenda_base = time.Date(2026, time.December, 3, 7, 0, 0, 0, time.Local)

// agenda_feed serves one meeting per name, an hour apart from 09:00.
func agenda_feed(t *testing.T, names ...string) *httptest.Server {
	t.Helper()
	starts := make([]time.Time, len(names))
	for i := range names {
		starts[i] = agenda_base.Add(time.Duration(2+i) * time.Hour)
	}
	body := ics_meetings_on(names, starts)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// past_agenda_time moves the clock from 07:00 to 08:00, after the agenda
// loop has armed its wait.
func past_agenda_time(clock *wake_clock) {
	time.Sleep(50 * time.Millisecond)
	clock.advance(time.Hour)
}

// expect_no_agenda waits long enough for many agenda steps and fails if an
// agenda arrives.
func expect_no_agenda(t *testing.T, notified chan string) {
	t.Helper()
	select {
	case body := <-notified:
		t.Fatalf("agenda sent: %q", body)
	case <-time.After(300 * time.Millisecond):
	}
}

// A day with nothing on it sends no agenda.
func TestDailyAgenda_NoMeetings(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nEND:VCALENDAR\r\n"))
	}))
	defer srv.Close()
	clock := &wake_clock{now: agenda_base}
	notified := make(chan string, 1)
	e := wake_engine(t, wake_settings(t, srv, "07:30"), clock, notified)
	e.Start()
	defer e.Stop()
	time.Sleep(50 * time.Millisecond) // the first fetch
	past_agenda_time(clock)
	expect_no_agenda(t, notified)
}

// The agenda lists five meetings and counts the rest.
func TestDailyAgenda_ManyMeetings(t *testing.T) {
	srv := agenda_feed(t, "M1", "M2", "M3", "M4", "M5", "M6", "M7")
	clock := &wake_clock{now: agenda_base}
	notified := make(chan string, 1)
	e := wake_engine(t, wake_settings(t, srv, "07:30"), clock, notified)
	e.Start()
	defer e.Stop()
	wait_for_feed(t, e)
	past_agenda_time(clock)

	select {
	case body := <-notified:
		if !strings.HasPrefix(body, "7 meeting(s) today") {
			t.Errorf("agenda %q does not count 7 meetings", body)
		}
		if !strings.Contains(body, "M5") || strings.Contains(body, "M6") {
			t.Errorf("agenda %q should list the first five meetings only", body)
		}
		if !strings.Contains(body, "…and 2 more") {
			t.Errorf("agenda %q should end with the two left out", body)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("agenda did not fire")
	}
}

// With no desktop notifier (as in ymmd) the agenda is skipped without a
// panic, and the day still counts as done.
func TestDailyAgenda_NilNotify(t *testing.T) {
	srv := agenda_feed(t, "Standup")
	clock := &wake_clock{now: agenda_base}
	s, _ := calendar.LoadState(t.TempDir())
	e := New(wake_settings(t, srv, "07:30"), s, nil, "")
	e.now_fn = clock.Now
	e.agenda_step = 10 * time.Millisecond
	e.Start()
	wait_for_feed(t, e)
	past_agenda_time(clock)
	time.Sleep(100 * time.Millisecond)
	e.Stop()
	if e.agenda_sent_day != agenda_base.YearDay() {
		t.Errorf("agenda_sent_day = %d, want %d", e.agenda_sent_day, agenda_base.YearDay())
	}
}

// Once a day's agenda has gone out it is not sent again that day, but the
// next day's is.
func TestDailyAgenda_DoubleFire(t *testing.T) {
	body := ics_meetings_on([]string{"Thursday", "Friday"},
		[]time.Time{agenda_base.Add(2 * time.Hour), agenda_base.Add(26 * time.Hour)})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	clock := &wake_clock{now: agenda_base}
	notified := make(chan string, 1)
	e := wake_engine(t, wake_settings(t, srv, "07:30"), clock, notified)
	e.agenda_sent_day = agenda_base.YearDay() // today's has gone out already
	e.Start()
	defer e.Stop()
	wait_for_feed(t, e)
	past_agenda_time(clock)
	expect_no_agenda(t, notified)

	clock.advance(24 * time.Hour) // 08:00 the next day
	select {
	case got := <-notified:
		if !strings.Contains(got, "Friday") {
			t.Errorf("next day's agenda %q does not list Friday", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the next day's agenda did not fire")
	}
}
