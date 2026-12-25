package calendar

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// write_state_file writes a state.json whose entries are given as raw JSON,
// so tests can pin the on-disk format rather than reuse the marshaller.
func write_state_file(t *testing.T, entries map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	body := "{"
	for key, entry := range entries {
		if len(body) > 1 {
			body += ","
		}
		body += fmt.Sprintf("%q:%s", key, entry)
	}
	body += "}"
	if err := os.WriteFile(filepath.Join(dir, StateFileName), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// A reminder asked for further ahead than state_prune_age is due from its fire
// time until its meeting starts. Its entry must live that long, not 48 hours
// from when it was sent, or the reminder fires a second time (#195).
func TestLoadState_KeepsEntryForMeetingStillAhead(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	start := now.Add(23 * time.Hour) // its 4320-minute reminder fell due 49 hours ago
	key := (Meeting{UID: "far", Start: start}).Key()
	dir := write_state_file(t, map[string]string{
		key + "::4320": fmt.Sprintf(`{"sent_at":%q,"start":%q}`,
			now.Add(-49*time.Hour).Format(time.RFC3339), start.Format(time.RFC3339)),
	})

	s, err := LoadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !s.HasSent(key, 4320) {
		t.Error("a sent reminder was forgotten while its meeting is still 23 hours ahead")
	}
}

// Once the meeting is long past, no late window can make the reminder due
// again and the entry goes.
func TestLoadState_DropsEntryForMeetingLongPast(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	start := now.Add(-49 * time.Hour)
	key := (Meeting{UID: "past", Start: start}).Key()
	dir := write_state_file(t, map[string]string{
		key + "::5": fmt.Sprintf(`{"sent_at":%q,"start":%q}`,
			now.Add(-time.Hour).Format(time.RFC3339), start.Format(time.RFC3339)),
	})

	s, err := LoadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.HasSent(key, 5) {
		t.Error("an entry for a meeting that started 49 hours ago should be pruned on load")
	}
}

// state.json files written before the meeting start was recorded hold only
// sent_at; they must still load, and go by when they were sent.
func TestLoadState_FileWithoutStart(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	dir := write_state_file(t, map[string]string{
		"fresh@1700000000::5": fmt.Sprintf(`{"sent_at":%q}`, now.Add(-time.Hour).Format(time.RFC3339)),
		"stale@1700000000::5": fmt.Sprintf(`{"sent_at":%q}`, now.Add(-state_prune_age-time.Hour).Format(time.RFC3339)),
	})

	s, err := LoadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !s.HasSent("fresh@1700000000", 5) {
		t.Error("an entry without a meeting start should load")
	}
	if s.HasSent("stale@1700000000", 5) {
		t.Error("an entry without a meeting start should be pruned by sent_at")
	}
}

// The done-when of #195 at the state level: a 4320-minute reminder is
// recorded and the clock advances past 48 hours in steps; the entry survives
// every prune and nothing is due again before the meeting.
func TestPrune_LongLeadReminderStaysSent(t *testing.T) {
	t0 := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	start := t0.Add(72 * time.Hour) // the 4320-minute reminder falls due at t0
	meetings := []Meeting{{UID: "far", Summary: "Offsite", Start: start, End: start.Add(time.Hour)}}
	settings := config.Settings{
		LateWindowMinutes: 10,
		Calendars:         []config.CalendarConfig{{ReminderMinutes: []int{4320}}},
	}
	s, _ := LoadState(t.TempDir())
	key := meetings[0].Key()
	if err := mark_sent(s, key, start, 4320, t0); err != nil {
		t.Fatal(err)
	}

	for now := t0.Add(12 * time.Hour); now.Before(start); now = now.Add(12 * time.Hour) {
		if err := s.Prune(now); err != nil {
			t.Fatal(err)
		}
		if got := PendingReminders(meetings, now, settings, s.HasSent); len(got) != 0 {
			t.Fatalf("the reminder is due again %v after it was sent: %+v", now.Sub(t0), got)
		}
	}

	// Two days after the meeting it is forgotten, like any other entry.
	if err := s.Prune(start.Add(state_prune_age + time.Hour)); err != nil {
		t.Fatal(err)
	}
	if s.HasSent(key, 4320) {
		t.Error("the entry should be pruned once the meeting is two days past")
	}
}

func TestPrune_Rules(t *testing.T) {
	t0 := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	hour := time.Hour
	cases := []struct {
		name  string
		entry state_entry
		kept  bool
	}{
		// A reminder asked for further ahead than state_prune_age is sent long
		// before its meeting; the entry must outlive the meeting (#195).
		{"meeting still ahead, sent 49 h ago", state_entry{SentAt: t0.Add(-49 * hour), Start: t0.Add(23 * hour)}, true},
		{"meeting started 49 h ago, sent an hour ago", state_entry{SentAt: t0.Add(-hour), Start: t0.Add(-49 * hour)}, false},
		{"meeting started 47 h ago", state_entry{SentAt: t0.Add(-50 * hour), Start: t0.Add(-47 * hour)}, true},
		// Entries from files written before the start was recorded.
		{"no start, sent 49 h ago", state_entry{SentAt: t0.Add(-49 * hour)}, false},
		{"no start, sent 47 h ago", state_entry{SentAt: t0.Add(-47 * hour)}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := &State{
				path:    filepath.Join(t.TempDir(), StateFileName),
				entries: map[string]state_entry{state_key("m", 5): c.entry},
			}
			if err := s.Prune(t0); err != nil {
				t.Fatal(err)
			}
			if got := s.HasSent("m", 5); got != c.kept {
				t.Errorf("entry kept = %t, want %t", got, c.kept)
			}
		})
	}
}

// prune keeps an entry until state_prune_age after its meeting starts, which
// only outlasts the reminder's due time while the late window is shorter.
func TestStatePruneAge_ExceedsMaxLateWindow(t *testing.T) {
	if late := config.MaxLateWindowMinutes * time.Minute; late >= state_prune_age {
		t.Errorf("the late window may be %v, which outlives the %v a sent reminder is kept after its meeting starts", late, state_prune_age)
	}
}

func TestLoadState_NewDir(t *testing.T) {
	dir := t.TempDir()
	s, err := LoadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s == nil {
		t.Fatal("expected non-nil state")
	}
}

func TestLoadState_MissingFile(t *testing.T) {
	dir := t.TempDir()
	s, err := LoadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.HasSent("uid", 5) {
		t.Error("fresh state should have no sent entries")
	}
}

func TestMarkSent_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, _ := LoadState(dir)
	now := time.Now()
	start := now.Add(time.Hour)

	if err := mark_sent(s, "uid1", start, 5, now); err != nil {
		t.Fatal(err)
	}
	if !s.HasSent("uid1", 5) {
		t.Error("expected HasSent true after MarkSent")
	}
	if s.HasSent("uid1", 10) {
		t.Error("different minutesBefore should not be marked")
	}
	if s.HasSent("uid2", 5) {
		t.Error("different uid should not be marked")
	}
}

func TestMarkSent_Persistence(t *testing.T) {
	dir := t.TempDir()
	s, _ := LoadState(dir)
	now := time.Now()
	start := now.Add(time.Hour)
	if err := mark_sent(s, "uid1", start, 5, now); err != nil {
		t.Fatal(err)
	}

	// Reload from disk.
	s2, err := LoadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !s2.HasSent("uid1", 5) {
		t.Error("state not persisted across reload")
	}
	if got := s2.entries[state_key("uid1", 5)].Start; !got.Equal(start) {
		t.Errorf("meeting start on disk = %v, want %v", got, start)
	}
}

func TestPrune_RemovesOldEntries(t *testing.T) {
	dir := t.TempDir()
	s, _ := LoadState(dir)
	now := time.Now()
	// An entry from a file written before meeting starts were recorded.
	_ = mark_sent(s, "old", time.Time{}, 5, now.Add(-state_prune_age-time.Hour))

	if err := s.Prune(now); err != nil {
		t.Fatal(err)
	}
	if s.HasSent("old", 5) {
		t.Error("old entry should have been pruned")
	}
}

// count_saves returns s with a hook that counts writes to its file.
func count_saves(s *State) *int {
	writes := new(int)
	s.before_save = func() { *writes++ }
	return writes
}

// Prune runs on every engine check. With nothing to remove it must not
// touch the file: that was a write a minute on an idle machine (#199).
func TestPrune_WritesOnlyWhenItRemoves(t *testing.T) {
	now := time.Now().Add(state_prune_age) // ahead of LoadState's real-time prune
	s, err := LoadState(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writes := count_saves(s)

	for i := 0; i < 10; i++ {
		if err := s.Prune(now.Add(time.Duration(i) * time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if *writes != 0 {
		t.Errorf("ten prunes with nothing to remove wrote the file %d times, want 0", *writes)
	}

	past := now.Add(-state_prune_age - time.Hour)
	if err := mark_sent(s, "past", time.Time{}, 5, past); err != nil {
		t.Fatal(err)
	}
	*writes = 0
	if err := s.Prune(now); err != nil {
		t.Fatal(err)
	}
	if *writes != 1 {
		t.Errorf("a prune that removed an entry wrote the file %d times, want 1", *writes)
	}
	if s.HasSent("past", 5) {
		t.Error("the expired entry survived the prune")
	}
}

// The reminders of one check are recorded in one write, not one per
// reminder (#199).
func TestMarkSentBatch_WritesOnce(t *testing.T) {
	now := time.Now().Add(state_prune_age) // ahead of LoadState's real-time prune
	dir := t.TempDir()
	s, err := LoadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	writes := count_saves(s)
	sent := []Sent{
		{Key: "a@1", Start: now.Add(time.Hour), MinutesBefore: 5},
		{Key: "a@1", Start: now.Add(time.Hour), MinutesBefore: 10},
		{Key: "b@1", Start: now.Add(2 * time.Hour), MinutesBefore: 5},
	}

	if err := s.MarkSentBatch(sent, now); err != nil {
		t.Fatal(err)
	}
	if *writes != 1 {
		t.Errorf("recording %d reminders wrote the file %d times, want 1", len(sent), *writes)
	}

	reloaded, err := LoadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range sent {
		if !reloaded.HasSent(r.Key, r.MinutesBefore) {
			t.Errorf("%s at %d minutes was not recorded", r.Key, r.MinutesBefore)
		}
	}

	if err := s.MarkSentBatch(nil, now); err != nil {
		t.Errorf("an empty batch: %v", err)
	}
	if *writes != 1 {
		t.Errorf("an empty batch wrote the file: %d writes, want 1", *writes)
	}
}

func TestPrune_KeepsRecentEntries(t *testing.T) {
	dir := t.TempDir()
	s, _ := LoadState(dir)
	now := time.Now()
	_ = mark_sent(s, "recent", now.Add(time.Hour), 5, now)

	if err := s.Prune(now); err != nil {
		t.Fatal(err)
	}
	if !s.HasSent("recent", 5) {
		t.Error("recent entry should not be pruned")
	}
}

func TestLoadState_CorruptFile(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/state.json"
	if err := os.WriteFile(path, []byte("not json {{"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := LoadState(dir)
	if err != nil {
		t.Fatal("corrupt state should not return error, got:", err)
	}
	if s.HasSent("any", 5) {
		t.Error("corrupt state should start empty")
	}
}

// save() should return an error when the target directory is not writable.
func TestState_Save_ReadOnlyDir(t *testing.T) {
	skip_without_unix_permissions(t)
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	s := &State{
		path:    dir + "/state.json",
		entries: map[string]state_entry{state_key("x", 5): {SentAt: time.Now()}},
	}
	if err := s.save(); err == nil {
		t.Error("expected error saving to read-only directory")
	}
}

// LoadState returns an error when the file exists but is not readable.
func TestLoadState_UnreadableFile(t *testing.T) {
	skip_without_unix_permissions(t)
	dir := t.TempDir()
	path := dir + "/state.json"
	if err := os.WriteFile(path, []byte("{}"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })

	_, err := LoadState(dir)
	if err == nil {
		t.Error("expected error for unreadable state file")
	}
}

func TestStateKey(t *testing.T) {
	k := state_key("my-uid", 10)
	if k != "my-uid::10" {
		t.Errorf("unexpected key: %q", k)
	}
}

func TestLoadState_PrunesOnLoad(t *testing.T) {
	dir := t.TempDir()
	s, _ := LoadState(dir)
	_ = mark_sent(s, "old", time.Time{}, 5, time.Now().Add(-state_prune_age-time.Hour))

	s2, err := LoadState(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s2.HasSent("old", 5) {
		t.Error("old entry should be pruned on load")
	}
}

// skip_without_unix_permissions skips tests that rely on chmod to make a path
// unreadable or unwritable: Windows only honours the read-only bit on files,
// and root bypasses permission checks altogether.
func skip_without_unix_permissions(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits are not enforced on Windows")
	}
	if os.Getuid() == 0 {
		t.Skip("root ignores file permissions")
	}
}

// TestState_SaveError_UnwritablePath verifies that save() surfaces an error
// when the path is under a file (not a directory), making MkdirAll fail.
func TestState_SaveError_UnwritablePath(t *testing.T) {
	dir := t.TempDir()

	// Create a regular file where the state subdirectory would need to go.
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Point the state path inside the file (treating it as a dir) so MkdirAll fails.
	s := &State{
		path:    filepath.Join(blocker, "state.json"),
		entries: map[string]state_entry{},
	}

	if err := s.save(); err == nil {
		t.Error("expected error saving to unwritable path, got nil")
	}
}

// TestState_SaveError_WriteFileFails verifies that save() surfaces an error
// when the tmp file cannot be written (path under a read-only directory).
func TestState_SaveError_WriteFileFails(t *testing.T) {
	skip_without_unix_permissions(t)

	dir := t.TempDir()
	state_dir := filepath.Join(dir, "state")
	if err := os.MkdirAll(state_dir, 0o700); err != nil {
		t.Fatal(err)
	}

	s := &State{
		path:    filepath.Join(state_dir, "state.json"),
		entries: map[string]state_entry{},
	}

	// Make the directory read-only so WriteFile fails on the .tmp file.
	if err := os.Chmod(state_dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(state_dir, 0o700) })

	if err := s.save(); err == nil {
		t.Error("expected error when write is blocked by permissions, got nil")
	}
}

func TestLoadState_CorruptFileIsLoggedAndSetAside(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, StateFileName)
	if err := os.WriteFile(path, []byte("{nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	s, err := LoadState(dir)
	if err != nil || s.HasSent("x", 5) {
		t.Fatalf("state: %v", err)
	}
	if !strings.Contains(buf.String(), "unreadable") {
		t.Errorf("reset was not logged: %q", buf.String())
	}
	if _, err = os.Stat(path + ".corrupt"); err != nil {
		t.Errorf("corrupt file was not kept: %v", err)
	}
}

// mark_sent records one reminder as sent at now.
func mark_sent(s *State, key string, start time.Time, minutes_before int, now time.Time) error {
	return s.MarkSentBatch([]Sent{{Key: key, Start: start, MinutesBefore: minutes_before}}, now)
}
