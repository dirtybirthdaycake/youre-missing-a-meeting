package engine

import (
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// agenda_engine returns an engine holding meetings, with notifications
// recorded in the returned slice.
func agenda_engine(t *testing.T, meetings []calendar.Meeting) (*Engine, *[]string) {
	t.Helper()
	settings := config.DefaultSettings()
	settings.Calendars = []config.CalendarConfig{{URL: "http://unused", ReminderMinutes: []int{5}, SkipAllDay: true}}
	var bodies []string
	state, _ := calendar.LoadState(t.TempDir())
	e := New(settings, state, func(_, body string) { bodies = append(bodies, body) }, "")
	e.meetings = meetings
	return e, &bodies
}

func TestSendDailyAgenda(t *testing.T) {
	fire_at := time.Date(2026, 3, 10, 8, 0, 0, 0, time.Local)
	meetings := []calendar.Meeting{
		{UID: "a", Summary: "Standup", Start: fire_at.Add(time.Hour), End: fire_at.Add(90 * time.Minute)},
		{UID: "b", Summary: "Holiday", Start: fire_at.Add(-8 * time.Hour), End: fire_at.Add(16 * time.Hour), IsAllDay: true},
		{UID: "c", Summary: "Tomorrow", Start: fire_at.Add(25 * time.Hour), End: fire_at.Add(26 * time.Hour)},
	}
	e, bodies := agenda_engine(t, meetings)

	e.send_daily_agenda(fire_at, fire_at)
	if len(*bodies) != 1 {
		t.Fatalf("agendas sent = %d, want 1", len(*bodies))
	}
	body := (*bodies)[0]
	if !strings.Contains(body, "1 meeting(s) today") || !strings.Contains(body, "Standup") {
		t.Errorf("body = %q", body)
	}
	if strings.Contains(body, "Holiday") || strings.Contains(body, "Tomorrow") {
		t.Errorf("skipped or other-day meetings listed: %q", body)
	}

	// Same day again: not repeated.
	e.send_daily_agenda(fire_at.Add(time.Minute), fire_at.Add(time.Minute))
	// The same day of the year a year later is a different day.
	next_year := fire_at.AddDate(1, 0, 0)
	e.meetings = []calendar.Meeting{{UID: "d", Summary: "Review", Start: next_year.Add(time.Hour), End: next_year.Add(2 * time.Hour)}}
	e.send_daily_agenda(next_year, next_year)
	if len(*bodies) != 2 {
		t.Errorf("agendas sent = %d, want 2 (one per day)", len(*bodies))
	}
}

func TestSendDailyAgenda_Silenced(t *testing.T) {
	fire_at := time.Date(2026, 3, 10, 8, 0, 0, 0, time.Local)
	one := []calendar.Meeting{{UID: "a", Summary: "Standup", Start: fire_at.Add(time.Hour), End: fire_at.Add(2 * time.Hour)}}

	e, bodies := agenda_engine(t, nil)
	e.send_daily_agenda(fire_at, fire_at)
	if len(*bodies) != 0 {
		t.Error("an empty day must not send an agenda")
	}

	e, bodies = agenda_engine(t, one)
	e.PauseUntil(PausedIndefinitely)
	e.send_daily_agenda(fire_at, time.Now())
	if len(*bodies) != 0 {
		t.Error("a paused engine must not send an agenda")
	}

	e, bodies = agenda_engine(t, one)
	e.settings.DesktopNotifications = false
	e.send_daily_agenda(fire_at, fire_at)
	if len(*bodies) != 0 {
		t.Error("agenda sent with desktop notifications off")
	}
}

func TestAgendaBody_AllDayAndOverflow(t *testing.T) {
	start := time.Date(2026, 3, 10, 9, 0, 0, 0, time.Local)
	meetings := []calendar.Meeting{{Summary: "Offsite", Start: start, IsAllDay: true}}
	for i := 0; i < 6; i++ {
		meetings = append(meetings, calendar.Meeting{Summary: "M", Start: start.Add(time.Duration(i) * time.Hour)})
	}
	body := agenda_body(meetings)
	if !strings.Contains(body, "All day — Offsite") || !strings.Contains(body, "…and 2 more") {
		t.Errorf("body = %q", body)
	}
}

func TestStartTwiceAndUpdateWhileRunning(t *testing.T) {
	settings := config.DefaultSettings()
	settings.Calendars = []config.CalendarConfig{{URL: "http://127.0.0.1:1/cal.ics", ReminderMinutes: []int{5}}}
	state, _ := calendar.LoadState(t.TempDir())
	e := New(settings, state, nil, "")
	e.Start()
	e.Start() // no second loop
	changed := settings
	changed.LateWindowMinutes = 3
	e.UpdateSettings(changed) // ignored while running
	e.Stop()
	if e.settings.LateWindowMinutes != settings.LateWindowMinutes {
		t.Error("UpdateSettings applied while the engine was running")
	}
}
