package engine

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
)

func TestPauseUntil_FutureTimePauses(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	until := time.Now().Add(30 * time.Minute)
	e.PauseUntil(until)
	if !e.Paused() {
		t.Fatal("expected paused")
	}
	if !e.PausedUntil().Equal(until) {
		t.Errorf("PausedUntil = %v, want %v", e.PausedUntil(), until)
	}
}

func TestPauseUntil_PastTimeResumes(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	e.PauseUntil(time.Now().Add(time.Hour))
	e.PauseUntil(time.Now().Add(-time.Minute))
	if e.Paused() {
		t.Error("a pause-until in the past must not pause")
	}
	if !e.PausedUntil().IsZero() {
		t.Errorf("PausedUntil = %v, want zero", e.PausedUntil())
	}
}

func TestResume_ClearsPause(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	e.PauseUntil(time.Now().Add(time.Hour))
	e.Resume()
	if e.Paused() {
		t.Error("expected not paused after Resume")
	}
}

func TestSetPaused_IsIndefinitePause(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	e.SetPaused(true)
	if !e.PausedUntil().Equal(PausedIndefinitely) {
		t.Errorf("PausedUntil = %v, want PausedIndefinitely", e.PausedUntil())
	}
	if _, ok := e.pause_expiry(); ok {
		t.Error("an indefinite pause must not schedule a wake-up")
	}
	e.SetPaused(false)
	if e.Paused() {
		t.Error("SetPaused(false) must resume")
	}
}

func TestPause_ExpiresOnItsOwn(t *testing.T) {
	e := New(test_settings(), test_state(t), nil, "")
	until := time.Now().Add(time.Hour)
	e.PauseUntil(until)

	got, ok := e.pause_expiry()
	if !ok || !got.Equal(until) {
		t.Fatalf("pause_expiry = %v, %v; want %v, true", got, ok, until)
	}
	if e.paused_at(until) {
		t.Error("pause must have ended at its until time")
	}
	if !e.paused_at(until.Add(-time.Second)) {
		t.Error("pause must still hold just before its until time")
	}

	e.clear_expired_pause(until.Add(time.Second))
	if _, ok = e.pause_expiry(); ok {
		t.Error("expired pause should have been cleared")
	}
}

func TestPause_AlertsResumeAfterExpiry(t *testing.T) {
	var notified atomic.Int32
	e := New(test_settings(), test_state(t), func(string, string) { notified.Add(1) }, "")
	e.PauseUntil(time.Now().Add(50 * time.Millisecond))

	start := time.Now().Add(5 * time.Minute)
	e.dispatch(context.Background(), calendar.Reminder{
		Meeting:       calendar.Meeting{UID: "during", Summary: "During", Start: start},
		MinutesBefore: 5,
	})
	if notified.Load() != 0 {
		t.Fatal("paused engine must not notify")
	}

	deadline := time.Now().Add(2 * time.Second)
	for e.Paused() {
		if time.Now().After(deadline) {
			t.Fatal("pause never expired")
		}
		time.Sleep(10 * time.Millisecond)
	}
	e.dispatch(context.Background(), calendar.Reminder{
		Meeting:       calendar.Meeting{UID: "after", Summary: "After", Start: start},
		MinutesBefore: 5,
	})
	if notified.Load() != 1 {
		t.Errorf("notified %d times after expiry, want 1", notified.Load())
	}
}

func TestPause_SurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	snooze_file := filepath.Join(dir, "snooze.json")
	until := time.Now().Add(time.Hour).Truncate(time.Second)

	first := New(test_settings(), test_state(t), nil, snooze_file)
	first.PauseUntil(until)

	second := New(test_settings(), test_state(t), nil, snooze_file)
	if !second.PausedUntil().Equal(until) {
		t.Errorf("reloaded PausedUntil = %v, want %v", second.PausedUntil(), until)
	}
}

func TestPause_IndefiniteSurvivesRestart(t *testing.T) {
	snooze_file := filepath.Join(t.TempDir(), "snooze.json")
	New(test_settings(), test_state(t), nil, snooze_file).SetPaused(true)

	e := New(test_settings(), test_state(t), nil, snooze_file)
	if !e.PausedUntil().Equal(PausedIndefinitely) {
		t.Errorf("reloaded PausedUntil = %v, want PausedIndefinitely", e.PausedUntil())
	}
}

func TestPause_ResumeRemovesFile(t *testing.T) {
	dir := t.TempDir()
	snooze_file := filepath.Join(dir, "snooze.json")
	e := New(test_settings(), test_state(t), nil, snooze_file)
	e.PauseUntil(time.Now().Add(time.Hour))
	pause_path := filepath.Join(dir, pause_file_name)
	if _, err := os.Stat(pause_path); err != nil {
		t.Fatalf("pause file not written: %v", err)
	}
	e.Resume()
	if _, err := os.Stat(pause_path); !os.IsNotExist(err) {
		t.Errorf("pause file should be removed on resume, stat err = %v", err)
	}
}

func TestPause_ExpiredFileIgnoredOnLoad(t *testing.T) {
	dir := t.TempDir()
	data := `{"until":"` + time.Now().Add(-time.Hour).Format(time.RFC3339) + `"}`
	if err := os.WriteFile(filepath.Join(dir, pause_file_name), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	e := New(test_settings(), test_state(t), nil, filepath.Join(dir, "snooze.json"))
	if e.Paused() {
		t.Error("a pause that ended while the app was closed must not apply")
	}
}

func TestPause_CorruptFileIgnored(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, pause_file_name), []byte("not json {{"), 0o600); err != nil {
		t.Fatal(err)
	}
	e := New(test_settings(), test_state(t), nil, filepath.Join(dir, "snooze.json"))
	if e.Paused() {
		t.Error("corrupt pause file must be ignored")
	}
}

func TestEndOfDay(t *testing.T) {
	loc := time.FixedZone("test", 2*60*60)
	now := time.Date(2026, time.March, 14, 15, 30, 0, 0, loc)
	want := time.Date(2026, time.March, 15, 0, 0, 0, 0, loc)
	if got := EndOfDay(now); !got.Equal(want) {
		t.Errorf("EndOfDay = %v, want %v", got, want)
	}
	month_end := time.Date(2026, time.March, 31, 23, 59, 0, 0, loc)
	want = time.Date(2026, time.April, 1, 0, 0, 0, 0, loc)
	if got := EndOfDay(month_end); !got.Equal(want) {
		t.Errorf("EndOfDay at month end = %v, want %v", got, want)
	}
}
