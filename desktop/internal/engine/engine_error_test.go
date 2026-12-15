package engine

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func TestStartStop_ParseFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return invalid iCal data — will cause parse error.
		_, _ = w.Write([]byte("not ical at all"))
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
	time.Sleep(200 * time.Millisecond)
	e.Stop()

	status, _ := e.Status()
	if status != StatusFetchFail {
		t.Errorf("expected StatusFetchFail for parse error, got %v", status)
	}
}

func TestSaveSnooze_CorruptDir(t *testing.T) {
	dir := t.TempDir()
	// Use a file as the "snooze file path directory" — so WriteFile will fail.
	blocker := filepath.Join(dir, "blocker")
	if err := os.MkdirAll(blocker, 0o700); err != nil {
		t.Fatal(err)
	}
	snooze_file := filepath.Join(blocker, "sub", "snooze.json") // sub dir doesn't exist

	e := New(test_settings(), test_state(t), nil, snooze_file)
	// Should not panic — just log.
	e.Snooze("uid1", 5*time.Minute)
	e.wait_for_saves()
}

func TestLoadSnooze_CorruptJSON(t *testing.T) {
	dir := t.TempDir()
	snooze_file := filepath.Join(dir, "snooze.json")
	if err := os.WriteFile(snooze_file, []byte("not json {{"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Should not panic — just log and start empty.
	e := New(test_settings(), test_state(t), nil, snooze_file)
	e.snoozeMu.Lock()
	n := len(e.snoozed)
	e.snoozeMu.Unlock()
	if n != 0 {
		t.Errorf("expected 0 snoozed entries after corrupt file, got %d", n)
	}
}
