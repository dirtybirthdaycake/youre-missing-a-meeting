package calendar

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/fsutil"
)

const stateFileName = "state.json"
const statePruneAge = 48 * time.Hour

// stateEntry tracks one sent reminder.
type stateEntry struct {
	SentAt time.Time `json:"sent_at"`
}

// State tracks which reminders have already been delivered so a restart
// does not resend them.
type State struct {
	mu      sync.Mutex
	path    string
	entries map[string]stateEntry // key: uid::minutes
}

// LoadState reads (or creates) the state file at dir/state.json.
func LoadState(dir string) (*State, error) {
	s := &State{
		path:    filepath.Join(dir, stateFileName),
		entries: map[string]stateEntry{},
	}
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read state: %w", err)
	}
	if err = json.Unmarshal(data, &s.entries); err != nil {
		// Corrupt file: start fresh rather than crash.
		s.entries = map[string]stateEntry{}
	}
	s.prune(time.Now())
	return s, nil
}

// HasSent reports whether the reminder for uid at minutesBefore was already sent.
// Callers pass Meeting.Key() so each occurrence of a recurring event is tracked
// separately.
func (s *State) HasSent(uid string, minutesBefore int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.entries[stateKey(uid, minutesBefore)]
	return ok
}

// MarkSent records that the reminder was sent and flushes to disk.
func (s *State) MarkSent(uid string, minutesBefore int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[stateKey(uid, minutesBefore)] = stateEntry{SentAt: time.Now()}
	return s.save()
}

// Prune removes entries older than statePruneAge and saves when any were
// removed. The engine calls it on every check, so an unchanged state must
// not cost a disk write each time.
func (s *State) Prune() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.prune(time.Now()) {
		return nil
	}
	return s.save()
}

// prune removes old entries and reports whether it removed any.
func (s *State) prune(now time.Time) bool {
	cutoff := now.Add(-statePruneAge)
	removed := false
	for k, v := range s.entries {
		if v.SentAt.Before(cutoff) {
			delete(s.entries, k)
			removed = true
		}
	}
	return removed
}

func (s *State) save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(s.entries)
	if err != nil {
		return err
	}
	return fsutil.WritePrivateFile(s.path, data)
}

func stateKey(uid string, minutesBefore int) string {
	return fmt.Sprintf("%s::%d", uid, minutesBefore)
}
