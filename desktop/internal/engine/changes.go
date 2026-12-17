package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/atomicfile"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/webhook"
)

// snapshot_file_name is the file, next to state.json, that holds the last
// view of each calendar for change alerts.
const snapshot_file_name = "snapshot.json"

// change_title is the desktop notification headline for a change alert.
const change_title = "Calendar change"

// calendar_fingerprint identifies a calendar and the settings that shape its
// meeting list. A snapshot taken under another fingerprint is no baseline,
// so the first fetch after adding a calendar or changing these settings
// only stores a snapshot. Hashed so the URL (which may embed a token) is
// not written out again.
func calendar_fingerprint(cal config.CalendarConfig) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%s\x00%t\x00%v",
		cal.URL, cal.Name, cal.FreeBusy, cal.IncludeAway, cal.Labels)))
	return hex.EncodeToString(h[:])
}

func (e *Engine) change_window() time.Duration {
	hours := e.settings.ChangeWindowHours
	if hours <= 0 {
		hours = config.DefaultChangeWindowHours
	}
	// The engine holds keep_ahead of meetings, so a wider window sees no
	// more; capping it also keeps a huge setting from overflowing.
	return time.Duration(min(hours, int(keep_ahead/time.Hour))) * time.Hour
}

// compare_calendar updates calendar idx's snapshot from a successful fetch
// and queues any change alerts. Loop goroutine only.
// until is how far ahead meetings reach.
func (e *Engine) compare_calendar(idx int, cal config.CalendarConfig, meetings []calendar.Meeting, now, until time.Time) {
	fp := calendar_fingerprint(cal)
	var prev *calendar.Snapshot
	if snap, ok := e.snapshots[fp]; ok {
		prev = &snap
	}
	// Keep the stored reach until it is reparse_after behind: a feed whose
	// bytes change on every fetch (Outlook stamps each copy) is parsed
	// again each time, and a new reach would rewrite snapshot.json every
	// minute. A reach that much lower only reaches less far past the window.
	if prev != nil && !until.Before(prev.Until) && until.Sub(prev.Until) < reparse_after {
		until = prev.Until
	}
	next, changes := calendar.CompareSnapshot(prev, meetings, calendar.CompareOptions{
		Now:         now,
		Window:      e.change_window(),
		Details:     e.settings.ChangeAlertDetails,
		CalendarIdx: idx,
		MyEmail:     cal.MyEmail,
		Until:       until,
	})
	e.snapshots[fp] = next
	if !cal.NoChangeAlerts {
		e.pending_changes = append(e.pending_changes, changes...)
	}
}

// forget_removed_calendars drops snapshots no current calendar uses, so a
// calendar removed and later re-added starts from a fresh baseline.
func (e *Engine) forget_removed_calendars() {
	in_use := make(map[string]bool, len(e.settings.Calendars))
	for _, cal := range e.settings.Calendars {
		in_use[calendar_fingerprint(cal)] = true
	}
	for fp := range e.snapshots {
		if !in_use[fp] {
			delete(e.snapshots, fp)
		}
	}
}

// dispatch_change delivers one change alert, after dropping snoozes on a
// cancelled meeting. Pause and per-calendar mute silence it like a reminder.
func (e *Engine) dispatch_change(ctx context.Context, c calendar.Change, now time.Time) {
	if c.Kind == calendar.ChangeCancelled {
		e.drop_snoozes(c.Keys)
	}
	if e.paused_at(now) || e.is_muted(c.CalendarIdx) {
		return
	}
	if e.settings.DesktopNotifications && e.notify != nil {
		e.notify(change_title, c.Text(now))
	}
	for _, wh := range e.settings.Webhooks {
		if !webhook_applies_to_calendar(wh, c.CalendarIdx) {
			continue
		}
		payload, err := webhook.Format(wh.Format, webhook.Payload{Change: &c, Now: now})
		if err != nil {
			log.Printf("format webhook: %v", err)
			continue
		}
		e.send_webhook(ctx, wh, payload)
	}
}

func (e *Engine) drop_snoozes(keys []string) {
	e.snoozeMu.Lock()
	dropped := false
	for _, k := range keys {
		if _, ok := e.snoozed[k]; ok {
			delete(e.snoozed, k)
			dropped = true
		}
	}
	e.snoozeMu.Unlock()
	if dropped {
		e.save_snooze()
	}
}

func (e *Engine) load_snapshots() {
	if e.snapshot_file == "" {
		return
	}
	data, err := os.ReadFile(e.snapshot_file)
	if err != nil {
		return // missing file is normal on first run
	}
	var raw map[string]calendar.Snapshot
	if err = json.Unmarshal(data, &raw); err != nil {
		log.Printf("snapshot load: %v", err)
		return
	}
	if raw == nil {
		return // a file holding null: keep the empty map
	}
	e.snapshots = raw
	e.saved_snapshots = data
}

// save_snapshots writes the snapshots when they differ from what is on disk.
func (e *Engine) save_snapshots() {
	if e.snapshot_file == "" {
		return
	}
	data, err := json.Marshal(e.snapshots)
	if err != nil {
		log.Printf("snapshot marshal: %v", err)
		return
	}
	if bytes.Equal(data, e.saved_snapshots) {
		return
	}
	if err = atomicfile.WriteFile(e.snapshot_file, data, 0o600); err != nil {
		log.Printf("snapshot save: %v", err)
		return
	}
	e.saved_snapshots = data
}
