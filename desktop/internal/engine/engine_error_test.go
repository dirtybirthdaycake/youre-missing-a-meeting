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
	wait_for_fetch(t, e)
	e.Stop()

	status, _ := e.Status()
	if status != StatusFetchFail {
		t.Errorf("expected StatusFetchFail for parse error, got %v", status)
	}
}

func TestSaveSnooze_CorruptDir(t *testing.T) {
	dir := t.TempDir()
	// The snooze file's folder does not exist, so the write fails.
	blocker := filepath.Join(dir, "blocker")
	if err := os.MkdirAll(blocker, 0o700); err != nil {
		t.Fatal(err)
	}
	snooze_file := filepath.Join(blocker, "sub", "snooze.json") // sub dir doesn't exist

	e := New(test_settings(), test_state(t), nil, snooze_file)
	// A failed write is logged; the snooze still holds for this run.
	e.Snooze("uid1", 5*time.Minute)
	e.wait_for_saves()
	e.snoozeMu.Lock()
	_, held := e.snoozed["uid1"]
	e.snoozeMu.Unlock()
	if !held {
		t.Error("snooze was dropped when its file could not be written")
	}
	if _, err := os.Stat(snooze_file); !os.IsNotExist(err) {
		t.Errorf("snooze file should not exist: %v", err)
	}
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
