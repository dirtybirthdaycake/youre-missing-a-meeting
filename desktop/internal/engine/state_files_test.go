package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// A snapshot file holding null used to leave a nil map that panicked at
// every start (#207).
func TestSnapshots_NullFileKeepsUsableMap(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, snapshot_file_name), []byte("null"), 0o600); err != nil {
		t.Fatal(err)
	}
	e := New(change_settings("http://127.0.0.1:0"), test_state(t), nil, filepath.Join(dir, "snooze.json"))
	if e.snapshots == nil {
		t.Fatal("snapshots is nil")
	}
	e.snapshots["x"] = calendar.Snapshot{} // would panic on a nil map
}

func TestLoadState_NullFileIsUsable(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, calendar.StateFileName), []byte("null"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := calendar.LoadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSentBatch([]calendar.Sent{{Key: "k", Start: time.Now(), MinutesBefore: 5}}, time.Now()); err != nil { // would panic on a nil map
		t.Fatal(err)
	}
	if !s.HasSent("k", 5) {
		t.Error("sent reminder not recorded")
	}
}

// A snooze whose meeting is missing from the data (restart, feed
// unreachable) survives until the meeting is back (#207).
func TestSnooze_KeptWhileMeetingIsUnknown(t *testing.T) {
	snooze_file := filepath.Join(t.TempDir(), "snooze.json")
	e := New(test_settings(), test_state(t), nil, snooze_file)
	e.snoozeMu.Lock()
	e.snoozed["gone"] = time.Now().Add(-time.Minute)
	e.snoozeMu.Unlock()

	e.fire_expired_snoozes(context.Background(), nil, time.Now())

	e.snoozeMu.Lock()
	_, kept := e.snoozed["gone"]
	e.snoozeMu.Unlock()
	if !kept {
		t.Fatal("snooze was dropped although its meeting is not in the data")
	}
	if _, ok := e.next_snooze_expiry(); ok {
		t.Error("a kept, expired snooze must not schedule an immediate wake-up")
	}
}

func TestSnooze_SurvivesFailedFetchThenFires(t *testing.T) {
	var up bool
	var feed string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !up {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(feed))
	}))
	defer srv.Close()
	feed = ics_with_meeting_in(10 * time.Minute)

	settings := test_settings()
	settings.DesktopNotifications = true
	settings.Calendars = []config.CalendarConfig{{URL: srv.URL}}
	var notified int
	e := New(settings, test_state(t), func(string, string) { notified++ }, filepath.Join(t.TempDir(), "snooze.json"))

	up = true
	meetings, err := e.fetch_all(context.Background())
	if err != nil || len(meetings) != 1 {
		t.Fatalf("seed: %v %v", meetings, err)
	}
	key := meetings[0].Key()

	// Restart with the feed down: no meetings are known.
	e2 := New(settings, test_state(t), func(string, string) { notified++ }, e.snooze_file)
	e2.snoozeMu.Lock()
	e2.snoozed[key] = time.Now().Add(-time.Minute)
	e2.snoozeMu.Unlock()
	up = false
	data, _ := e2.fetch_all(context.Background())
	e2.fire_expired_snoozes(context.Background(), data, time.Now())
	if notified != 0 {
		t.Fatal("nothing to announce yet")
	}

	up = true
	data, err = e2.fetch_all(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	e2.fire_expired_snoozes(context.Background(), data, time.Now())
	if notified != 1 {
		t.Errorf("snooze should fire once the feed is back, got %d notifications", notified)
	}
}

func TestSaveSnooze_NoTempFilesLeftBehind(t *testing.T) {
	dir := t.TempDir()
	e := New(test_settings(), test_state(t), nil, filepath.Join(dir, "snooze.json"))
	e.Snooze("a", time.Minute)
	e.Snooze("b", time.Minute)
	e.wait_for_saves()
	entries, _ := os.ReadDir(dir)
	for _, ent := range entries {
		if strings.Contains(ent.Name(), ".tmp.") {
			t.Errorf("leftover temp file %s", ent.Name())
		}
	}
}

// An engine that never started (settings invalid) used to hand out a channel
// that was never closed, leaving the popover's Refresh button dimmed (#205).
func TestRefresh_NeverStartedEngineReturnsClosedChannel(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	select {
	case <-e.Refresh():
	case <-time.After(time.Second):
		t.Fatal("Refresh on an engine that is not running must not wait")
	}
	e.Start()
	e.Stop()
	select {
	case <-e.Refresh():
	case <-time.After(time.Second):
		t.Fatal("Refresh on a stopped engine must not wait")
	}
}
