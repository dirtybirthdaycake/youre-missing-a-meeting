package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func test_settings() config.Settings {
	return config.Settings{
		CheckIntervalSeconds: 60,
		LateWindowMinutes:    2,
		DesktopNotifications: true,
		Calendars: []config.CalendarConfig{
			{
				URL:             "http://example.com/cal.ics",
				ReminderMinutes: []int{5, 10},
			},
		},
	}
}

func test_state(t *testing.T) *calendar.State {
	t.Helper()
	s, err := calendar.LoadState(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestNew_CreatesEngine(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	if e == nil {
		t.Fatal("expected non-nil engine")
	}
	if e.snoozed == nil {
		t.Error("snoozed map should be initialised")
	}
}

func TestStop_NeverStartedReturns(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	stopped := make(chan struct{})
	go func() {
		e.Stop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("Stop on a never-started engine blocked")
	}
}

func TestNew_LoadsSnoozeFromFile(t *testing.T) {
	dir := t.TempDir()
	snooze_file := filepath.Join(dir, "snooze.json")

	// Pre-write a snooze entry.
	future := time.Now().Add(10 * time.Minute)
	data := `{"uid-abc":"` + future.Format(time.RFC3339Nano) + `"}`
	if err := os.WriteFile(snooze_file, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}

	e := New(test_settings(), test_state(t), nil, snooze_file)
	e.snoozeMu.Lock()
	_, ok := e.snoozed["uid-abc"]
	e.snoozeMu.Unlock()
	if !ok {
		t.Error("expected snooze entry to be loaded from file")
	}
}

// A snooze that ran out while the app was closed is still loaded, so the
// meeting is announced on the first check after startup.
func TestNew_KeepsExpiredSnoozeOnLoad(t *testing.T) {
	dir := t.TempDir()
	snooze_file := filepath.Join(dir, "snooze.json")

	past := time.Now().Add(-10 * time.Minute)
	data := `{"uid-old":"` + past.Format(time.RFC3339Nano) + `"}`
	if err := os.WriteFile(snooze_file, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}

	e := New(test_settings(), test_state(t), nil, snooze_file)
	e.snoozeMu.Lock()
	_, ok := e.snoozed["uid-old"]
	e.snoozeMu.Unlock()
	if !ok {
		t.Error("expired snooze entry should be loaded so it can fire")
	}
}

func TestSnooze_SetsEntry(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	e.Snooze("uid1", 5*time.Minute)
	e.snoozeMu.Lock()
	until, ok := e.snoozed["uid1"]
	e.snoozeMu.Unlock()
	if !ok {
		t.Fatal("expected snooze entry after Snooze()")
	}
	if until.Before(time.Now()) {
		t.Error("snooze until should be in the future")
	}
}

func TestSnooze_PersistsToFile(t *testing.T) {
	dir := t.TempDir()
	snooze_file := filepath.Join(dir, "snooze.json")
	e := New(test_settings(), test_state(t), nil, snooze_file)
	e.Snooze("uid-persist", 10*time.Minute)
	e.wait_for_saves()

	// Verify file exists and has the entry.
	data, err := os.ReadFile(snooze_file)
	if err != nil {
		t.Fatal("snooze file not written:", err)
	}
	if len(data) == 0 {
		t.Error("snooze file is empty")
	}
}

func TestSnooze_ExpiredEntryRemovedWhenFired(t *testing.T) {
	dir := t.TempDir()
	snooze_file := filepath.Join(dir, "snooze.json")
	e := New(test_settings(), test_state(t), nil, snooze_file)

	// Insert an already-expired entry directly.
	e.snoozeMu.Lock()
	e.snoozed["uid-expired"] = time.Now().Add(-keep_past - time.Hour)
	e.snoozeMu.Unlock()

	e.Snooze("uid-fresh", 5*time.Minute)
	e.fire_expired_snoozes(context.Background(), nil, time.Now())
	e.wait_for_saves()

	data, err := os.ReadFile(snooze_file)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) == "" {
		t.Fatal("empty snooze file")
	}
	// The expired entry should have been pruned from the file.
	if containsString(string(data), "uid-expired") {
		t.Error("expired entry should have been pruned from snooze file")
	}
}

func TestStatus_InitiallyIdle(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	s, err := e.Status()
	if s != StatusIdle {
		t.Errorf("expected StatusIdle, got %v", s)
	}
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
}

func TestStatusString(t *testing.T) {
	cases := []struct {
		s    Status
		want string
	}{
		{StatusIdle, "idle"},
		{StatusFetching, "fetching"},
		{StatusOK, "ok"},
		{StatusFetchFail, "fetch failed"},
	}
	for _, c := range cases {
		if c.s.String() != c.want {
			t.Errorf("Status(%d).String() = %q, want %q", c.s, c.s.String(), c.want)
		}
	}
}

func TestUpcomingMeetings_Empty(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	meetings := e.UpcomingMeetings()
	if meetings == nil {
		t.Error("UpcomingMeetings should return non-nil slice")
	}
	if len(meetings) != 0 {
		t.Errorf("expected 0 meetings, got %d", len(meetings))
	}
}

func TestUpdateSettings(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	new_settings := test_settings()
	new_settings.LateWindowMinutes = 99
	e.UpdateSettings(new_settings)
	if e.settings.LateWindowMinutes != 99 {
		t.Error("settings not updated")
	}
}

func TestNextAgendaFire_Today(t *testing.T) {
	now := time.Date(2026, 1, 1, 7, 0, 0, 0, time.UTC)
	fire := next_agenda_fire(now, "8:00")
	if fire.Hour() != 8 || fire.Minute() != 0 {
		t.Errorf("expected 8:00, got %v", fire)
	}
	if !fire.After(now) {
		t.Error("fire time should be after now")
	}
}

func TestNextAgendaFire_Tomorrow(t *testing.T) {
	// 9:00 has already passed today.
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	fire := next_agenda_fire(now, "9:00")
	if fire.Day() != 2 {
		t.Errorf("expected tomorrow (day 2), got day %d", fire.Day())
	}
	if fire.Hour() != 9 {
		t.Errorf("expected hour 9, got %d", fire.Hour())
	}
}

func TestNextAgendaFire_InvalidFormat(t *testing.T) {
	now := time.Date(2026, 1, 1, 7, 0, 0, 0, time.UTC)
	// Should fall back to 8:00
	fire := next_agenda_fire(now, "not-a-time")
	if fire.Hour() != 8 {
		t.Errorf("expected fallback to 8:00, got hour %d", fire.Hour())
	}
}

func TestMeetingsForDay(t *testing.T) {
	ref := time.Date(2026, 6, 1, 9, 0, 0, 0, time.UTC)
	meetings := []calendar.Meeting{
		{Summary: "Today", Start: time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)},
		{Summary: "Tomorrow", Start: time.Date(2026, 6, 2, 10, 0, 0, 0, time.UTC)},
		{Summary: "Also today", Start: time.Date(2026, 6, 1, 14, 0, 0, 0, time.UTC)},
	}
	got := meetings_for_day(meetings, ref)
	if len(got) != 2 {
		t.Errorf("expected 2 meetings for the day, got %d", len(got))
	}
}

func TestWebhookAppliesToCalendar_EmptyMeansAll(t *testing.T) {
	wh := config.WebhookConfig{Calendars: nil}
	if !webhook_applies_to_calendar(wh, 0) {
		t.Error("empty Calendars should match all")
	}
	if !webhook_applies_to_calendar(wh, 5) {
		t.Error("empty Calendars should match all")
	}
}

func TestWebhookAppliesToCalendar_Specific(t *testing.T) {
	wh := config.WebhookConfig{Calendars: []int{1, 3}} // 1-indexed
	if !webhook_applies_to_calendar(wh, 0) {
		t.Error("calendar index 0 (1-indexed: 1) should match")
	}
	if !webhook_applies_to_calendar(wh, 2) {
		t.Error("calendar index 2 (1-indexed: 3) should match")
	}
	if webhook_applies_to_calendar(wh, 1) {
		t.Error("calendar index 1 (1-indexed: 2) should not match")
	}
}

// containsString is a simple substring check used by tests above.
func containsString(haystack, needle string) bool {
	return len(haystack) >= len(needle) && (haystack == needle ||
		len(haystack) > 0 && searchString(haystack, needle))
}

func searchString(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestRefresh_ClosesAfterFetch(t *testing.T) {
	var fetches atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetches.Add(1)
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nEND:VCALENDAR\r\n"))
	}))
	defer srv.Close()
	state, _ := calendar.LoadState(t.TempDir())
	e := New(config.Settings{CheckIntervalSeconds: 3600, Calendars: []config.CalendarConfig{{URL: srv.URL}}}, state, nil, "")
	e.Start()
	defer e.Stop()

	for i := 0; i < 2; i++ {
		before := fetches.Load()
		select {
		case <-e.Refresh():
		case <-time.After(5 * time.Second):
			t.Fatal("Refresh never completed")
		}
		if fetches.Load() <= before {
			t.Errorf("refresh %d completed without fetching", i)
		}
	}
}

func TestRefresh_StoppedEngineReleasesWaiters(t *testing.T) {
	state, _ := calendar.LoadState(t.TempDir())
	e := New(config.Settings{CheckIntervalSeconds: 3600}, state, nil, "")
	e.Start()
	e.Stop()
	done := e.Refresh()
	e.Start()
	e.Stop()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("a waiter must be released when the engine stops or ticks")
	}
}

func TestSetCalendarMuted_AtRuntime(t *testing.T) {
	state, _ := calendar.LoadState(t.TempDir())
	s := test_settings()
	s.Calendars = append(s.Calendars, config.CalendarConfig{URL: "http://example.com/b.ics", Muted: true})
	e := New(s, state, nil, "")
	if e.CalendarMuted(0) || !e.CalendarMuted(1) {
		t.Fatal("mute flags not loaded from settings")
	}
	e.SetCalendarMuted(0, true)
	e.SetCalendarMuted(1, false)
	e.SetCalendarMuted(7, true) // ignored
	if !e.CalendarMuted(0) || e.CalendarMuted(1) || e.CalendarMuted(7) || e.CalendarMuted(-1) {
		t.Error("runtime mute not applied")
	}
	e.UpdateSettings(s)
	if e.CalendarMuted(0) || !e.CalendarMuted(1) {
		t.Error("new settings reload the mute flags")
	}
}
