package calendar

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/atomicfile"
)

// StateFileName is the name of the sent-reminder log in the state directory.
const StateFileName = "state.json"

// state_prune_age is how long a sent reminder is kept. For an entry that
// knows its meeting's start it counts from the start, which is past the
// reminder's due time (start plus the late window, at most
// config.MaxLateWindowMinutes); for one that does not, from when it was sent.
const state_prune_age = 48 * time.Hour

// state_entry tracks one sent reminder.
type state_entry struct {
	SentAt time.Time `json:"sent_at"`
	// Start is when the meeting starts. Files written before it was
	// recorded hold only SentAt; such entries are kept by SentAt alone.
	Start time.Time `json:"start"`
}

// State tracks which reminders have already been delivered so a restart
// does not resend them.
type State struct {
	mu      sync.Mutex
	path    string
	entries map[string]state_entry // key: uid::minutes
	// before_save, when set, runs at the start of every save. Tests count
	// writes with it.
	before_save func()
}

// LoadState reads (or creates) the state file at dir/state.json.
func LoadState(dir string) (*State, error) {
	s := &State{
		path:    filepath.Join(dir, StateFileName),
		entries: map[string]state_entry{},
	}
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read state: %w", err)
	}
	if err = json.Unmarshal(data, &s.entries); err != nil || s.entries == nil {
		// Corrupt file (or a bare null): start fresh rather than crash. The
		// reminders still inside the late window will be sent once more, so
		// say so (#207), and keep the bad file for inspection.
		log.Printf("state file %s is unreadable (%v): starting with no sent reminders", s.path, err)
		_ = os.Rename(s.path, s.path+".corrupt")
		s.entries = map[string]state_entry{}
	}
	s.prune(time.Now())
	return s, nil
}

// HasSent reports whether the reminder for uid at minutesBefore was already sent.
// Callers pass Meeting.Key() so each occurrence of a recurring event is tracked
// separately.
func (s *State) HasSent(uid string, minutes_before int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.entries[state_key(uid, minutes_before)]
	return ok
}

// Sent is one reminder to record: the occurrence key (Meeting.Key()) of a
// meeting starting at Start, and how many minutes before it the reminder
// asked for.
type Sent struct {
	Key           string
	Start         time.Time
	MinutesBefore int
}

// MarkSent records that one reminder was sent at now, and flushes to disk.
func (s *State) MarkSent(key string, start time.Time, minutes_before int, now time.Time) error {
	return s.MarkSentBatch([]Sent{{Key: key, Start: start, MinutesBefore: minutes_before}}, now)
}

// MarkSentBatch records every reminder in sent as sent at now and flushes to
// disk once. The engine records a whole check this way after sending it, so
// a check that reminds about several meetings does not rewrite the file once
// per reminder (#199).
func (s *State) MarkSentBatch(sent []Sent, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(sent) == 0 {
		return nil
	}
	for _, r := range sent {
		s.entries[state_key(r.Key, r.MinutesBefore)] = state_entry{SentAt: now, Start: r.Start}
	}
	return s.save()
}

// Prune removes the entries whose reminder can no longer be due at now. It
// saves only when it removed one: the engine calls it on every check, and an
// idle check must not rewrite the file (#199).
func (s *State) Prune(now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.prune(now) == 0 {
		return nil
	}
	return s.save()
}

// prune drops the entries whose reminder can no longer be due at now and
// returns how many it removed.
func (s *State) prune(now time.Time) int {
	removed := 0
	for k, v := range s.entries {
		// A reminder stays due until the late window after its meeting
		// starts, so an entry that knows the start is kept until
		// state_prune_age after it. Going by SentAt alone forgot a reminder
		// asked for more than two days ahead while it was still due, and
		// it fired a second time (#195).
		kept_from := v.Start
		if kept_from.IsZero() {
			kept_from = v.SentAt
		}
		if kept_from.Add(state_prune_age).Before(now) {
			delete(s.entries, k)
			removed++
		}
	}
	return removed
}

func (s *State) save() error {
	if s.before_save != nil {
		s.before_save()
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(s.entries)
	if err != nil {
		return err
	}
	return atomicfile.WriteFile(s.path, data, 0o600)
}

func state_key(uid string, minutes_before int) string {
	return fmt.Sprintf("%s::%d", uid, minutes_before)
}
