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

func TestFetchOne_ReusesParseOfUnchangedFeed(t *testing.T) {
	var body atomic.Value
	body.Store(ics_with_meeting_in(30 * time.Minute))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body.Load().(string)))
	}))
	defer srv.Close()

	e := &Engine{}
	cal := config.CalendarConfig{URL: srv.URL}
	first, err := e.fetch_one(context.Background(), cal, nil, 0)
	if err != nil || len(first) != 1 {
		t.Fatalf("first fetch: %v %v", first, err)
	}
	again, _ := e.fetch_one(context.Background(), cal, nil, 0)
	if &again[0] != &first[0] {
		t.Error("unchanged feed was parsed again")
	}

	// A changed body is parsed again.
	body.Store(ics_with_meeting_in(90 * time.Minute))
	changed, _ := e.fetch_one(context.Background(), cal, nil, 0)
	if &changed[0] == &first[0] || !changed[0].Start.After(first[0].Start) {
		t.Error("changed feed was not parsed again")
	}

	// So is an unchanged one whose parse has grown old.
	p := e.parsed[0]
	p.parsed_at = time.Now().Add(-2 * reparse_after)
	e.parsed[0] = p
	stale, _ := e.fetch_one(context.Background(), cal, nil, 0)
	if &stale[0] == &changed[0] {
		t.Error("stale parse was reused")
	}

	// Settings that change the parse (the name of free/busy blocks) do too.
	renamed, _ := e.fetch_one(context.Background(), config.CalendarConfig{URL: srv.URL, Name: "Work"}, nil, 0)
	if &renamed[0] == &stale[0] {
		t.Error("parse reused across a settings change")
	}
}

func TestTrimWindow(t *testing.T) {
	now := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	mk := func(start time.Time) calendar.Meeting {
		return calendar.Meeting{UID: start.String(), Start: start, End: start.Add(30 * time.Minute)}
	}
	got := trim_window([]calendar.Meeting{
		mk(now.Add(-48 * time.Hour)), // long finished
		mk(now.Add(-2 * time.Hour)),  // earlier today
		mk(now.Add(time.Hour)),       // soon
		mk(now.Add(keep_ahead - time.Hour)),
		mk(now.Add(keep_ahead + time.Hour)), // too far
	}, now)
	if len(got) != 3 {
		t.Fatalf("kept %d meetings, want 3: %+v", len(got), got)
	}
}

func TestUpdateSettings_KeepsMeetingsWhenFeedsAreUnchanged(t *testing.T) {
	cal := config.CalendarConfig{URL: "https://a.example/a.ics", Name: "Work", ReminderMinutes: []int{5}}
	e := New(config.Settings{Calendars: []config.CalendarConfig{cal}}, nil, nil, "")
	e.meetings = []calendar.Meeting{{UID: "x"}}
	e.by_calendar = [][]calendar.Meeting{{{UID: "x"}}}

	// A reminder-time change keeps what was fetched.
	cal.ReminderMinutes = []int{10}
	e.UpdateSettings(config.Settings{Calendars: []config.CalendarConfig{cal}})
	if len(e.UpcomingMeetings()) != 1 || e.by_calendar == nil {
		t.Fatal("meetings dropped for a change that does not touch the feed")
	}

	// New credentials, a new URL or another calendar start over.
	for _, next := range [][]config.CalendarConfig{
		{{URL: cal.URL, Name: "Work", BearerToken: "t"}},
		{{URL: "https://b.example/b.ics", Name: "Work"}},
		{cal, {URL: "https://c.example/c.ics"}},
	} {
		e.meetings = []calendar.Meeting{{UID: "x"}}
		e.settings.Calendars = []config.CalendarConfig{cal}
		e.UpdateSettings(config.Settings{Calendars: next})
		if len(e.UpcomingMeetings()) != 0 {
			t.Errorf("meetings kept after feeds changed to %+v", next)
		}
	}
}

// fetch_one expands a long-running series only over the window it keeps (#91).
func TestFetchOne_ExpandsOnlyKeptWindow(t *testing.T) {
	first := time.Now().UTC().AddDate(-3, 0, 0).Truncate(24 * time.Hour).Add(9 * time.Hour)
	f := func(t time.Time) string { return t.Format("20060102T150405Z") }
	feed := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:daily@test\r\nSUMMARY:Standup\r\n" +
		"DTSTART:" + f(first) + "\r\nDTEND:" + f(first.Add(30*time.Minute)) + "\r\n" +
		"RRULE:FREQ=DAILY\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(feed))
	}))
	defer srv.Close()

	e := &Engine{}
	got, err := e.fetch_one(context.Background(), config.CalendarConfig{URL: srv.URL}, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(got); n < 45 || n > 47 {
		t.Errorf("kept %d occurrences, want about 46", n)
	}
}

func TestFetchOne_SendsValidatorsAndTreats304AsUnchanged(t *testing.T) {
	var full, conditional int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"v1"` {
			atomic.AddInt32(&conditional, 1)
			w.WriteHeader(http.StatusNotModified)
			return
		}
		atomic.AddInt32(&full, 1)
		w.Header().Set("ETag", `"v1"`)
		_, _ = w.Write([]byte(ics_with_meeting_in(30 * time.Minute)))
	}))
	defer srv.Close()

	e := &Engine{}
	cal := config.CalendarConfig{URL: srv.URL}
	first, err := e.fetch_one(context.Background(), cal, nil, 0)
	if err != nil || len(first) != 1 {
		t.Fatalf("first fetch: %v %v", first, err)
	}
	again, err := e.fetch_one(context.Background(), cal, nil, 0)
	if err != nil || len(again) != 1 || &again[0] != &first[0] {
		t.Fatalf("304 should reuse the parse: %v %v", again, err)
	}
	if atomic.LoadInt32(&full) != 1 || atomic.LoadInt32(&conditional) != 1 {
		t.Errorf("full=%d conditional=%d, want 1 and 1", full, conditional)
	}

	// A stale parse is fetched in full again rather than reused on a 304.
	p := e.parsed[0]
	p.parsed_at = time.Now().Add(-2 * reparse_after)
	e.parsed[0] = p
	if _, err := e.fetch_one(context.Background(), cal, nil, 0); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&full) != 2 {
		t.Errorf("stale parse: full=%d, want 2", full)
	}
}

// A feed server that never answers must not hold back a reminder that is due
// from the last good copy (#194).
func TestTick_DueReminderDoesNotWaitForFeed(t *testing.T) {
	var hang atomic.Bool
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hang.Load() {
			select {
			case <-release:
			case <-r.Context().Done():
			}
			return
		}
		_, _ = w.Write([]byte(ics_with_meeting_in(2 * time.Minute)))
	}))
	defer srv.Close()
	defer close(release)

	s, _ := calendar.LoadState(t.TempDir())
	settings := config.Settings{
		CheckIntervalSeconds: 60,
		DesktopNotifications: true,
		LateWindowMinutes:    2,
		Calendars:            []config.CalendarConfig{{URL: srv.URL, ReminderMinutes: []int{5}}},
	}
	sent := make(chan struct{}, 4)
	e := New(settings, s, func(title, body string) { sent <- struct{}{} }, "")

	// Seed the last good copy without sending anything: the reminder is
	// marked as due but the first tick has not run yet.
	meetings, err := e.fetchAll(context.Background())
	if err != nil || len(meetings) != 1 {
		t.Fatalf("seed fetch: %v %v", meetings, err)
	}
	e.meetingsMu.Lock()
	e.meetings = meetings
	e.meetingsMu.Unlock()

	hang.Store(true)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() { e.tick(ctx); close(done) }()

	select {
	case <-sent:
	case <-time.After(time.Second):
		t.Fatal("reminder was held back by a feed that never answers")
	}
	cancel()
	<-done
}
