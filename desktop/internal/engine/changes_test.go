package engine

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// feed serves an .ics body that tests can swap between fetches.
type feed struct {
	mu  sync.Mutex
	ics string
	srv *httptest.Server
}

func new_feed(t *testing.T, ics string) *feed {
	t.Helper()
	f := &feed{ics: ics}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		_, _ = w.Write([]byte(f.ics))
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *feed) set(ics string) {
	f.mu.Lock()
	f.ics = ics
	f.mu.Unlock()
}

// event is one 30-minute VEVENT at start.
func event(uid, summary string, start time.Time) string {
	const fmt_dt = "20060102T150405Z"
	return "BEGIN:VEVENT\r\nUID:" + uid + "\r\nSUMMARY:" + summary + "\r\n" +
		"DTSTART:" + start.UTC().Format(fmt_dt) + "\r\nDTEND:" + start.Add(30*time.Minute).UTC().Format(fmt_dt) + "\r\n" +
		"END:VEVENT\r\n"
}

func ics_of(events ...string) string {
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" + strings.Join(events, "") + "END:VCALENDAR\r\n"
}

type notes struct {
	mu   sync.Mutex
	list []string
}

func (n *notes) fn(title, body string) {
	n.mu.Lock()
	n.list = append(n.list, title+": "+body)
	n.mu.Unlock()
}

func (n *notes) changes() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	var out []string
	for _, s := range n.list {
		if strings.HasPrefix(s, change_title+": ") {
			out = append(out, strings.TrimPrefix(s, change_title+": "))
		}
	}
	return out
}

func change_settings(url string) config.Settings {
	return config.Settings{
		CheckIntervalSeconds: 60,
		LateWindowMinutes:    2,
		DesktopNotifications: true,
		ChangeWindowHours:    24,
		Calendars:            []config.CalendarConfig{{URL: url, Name: "Work", ReminderMinutes: []int{5}}},
	}
}

// base is a start time far enough out that no reminder fires during a test.
func base() time.Time { return time.Now().Add(3 * time.Hour).Truncate(time.Minute) }

func TestChangeAlerts_MovedMeeting(t *testing.T) {
	start := base()
	f := new_feed(t, ics_of(event("a", "Standup", start), event("b", "1:1", start.Add(time.Hour))))
	var n notes
	e := New(change_settings(f.srv.URL), test_state(t), n.fn, "")

	e.tick(context.Background())
	if got := n.changes(); len(got) != 0 {
		t.Fatalf("first fetch must only store a snapshot, got %v", got)
	}

	f.set(ics_of(event("a", "Standup", start.Add(30*time.Minute)), event("b", "1:1", start.Add(time.Hour))))
	e.tick(context.Background())
	got := n.changes()
	if len(got) != 1 || !strings.HasPrefix(got[0], "Moved: Standup ") {
		t.Errorf("changes = %v, want one move", got)
	}
}

func TestChangeAlerts_CancellationDropsSnooze(t *testing.T) {
	start := base()
	keep := event("a", "Standup", start)
	f := new_feed(t, ics_of(keep, event("b", "1:1", start.Add(time.Hour))))
	var n notes
	e := New(change_settings(f.srv.URL), test_state(t), n.fn, "")
	e.tick(context.Background())

	var snoozed_key string
	for _, m := range e.UpcomingMeetings() {
		if m.UID == "b" {
			snoozed_key = m.Key()
		}
	}
	e.Snooze(snoozed_key, time.Hour)

	f.set(ics_of(keep))
	e.tick(context.Background())
	if got := n.changes(); len(got) != 0 {
		t.Fatalf("one absence must not alert yet: %v", got)
	}
	e.tick(context.Background())
	got := n.changes()
	if len(got) != 1 || !strings.HasPrefix(got[0], "Cancelled: 1:1 ") {
		t.Errorf("changes = %v, want one cancellation", got)
	}
	if _, still := e.snoozed[snoozed_key]; still {
		t.Error("snooze on a cancelled meeting should be dropped")
	}
}

func TestChangeAlerts_SilencedByPauseMuteAndToggle(t *testing.T) {
	start := base()
	before := ics_of(event("a", "Standup", start))
	after := ics_of(event("a", "Standup", start.Add(30*time.Minute)))

	cases := map[string]func(e *Engine){
		"paused": func(e *Engine) { e.SetPaused(true) },
		"muted":  func(e *Engine) { e.SetCalendarMuted(0, true) },
		"off":    func(e *Engine) { e.settings.Calendars[0].NoChangeAlerts = true },
	}
	for name, silence := range cases {
		f := new_feed(t, before)
		var n notes
		e := New(change_settings(f.srv.URL), test_state(t), n.fn, "")
		silence(e)
		e.tick(context.Background())
		f.set(after)
		e.tick(context.Background())
		if got := n.changes(); len(got) != 0 {
			t.Errorf("%s: change alert delivered: %v", name, got)
		}
	}
}

func TestChangeAlerts_SnapshotSurvivesRestart(t *testing.T) {
	start := base()
	f := new_feed(t, ics_of(event("a", "Standup", start)))
	snooze_file := filepath.Join(t.TempDir(), "snooze.json")

	first := New(change_settings(f.srv.URL), test_state(t), nil, snooze_file)
	first.tick(context.Background())

	// Added while the app was closed.
	f.set(ics_of(event("a", "Standup", start), event("c", "Design review", start.Add(2*time.Hour))))
	var n notes
	second := New(change_settings(f.srv.URL), test_state(t), n.fn, snooze_file)
	second.tick(context.Background())
	got := n.changes()
	if len(got) != 1 || !strings.HasPrefix(got[0], "New: Design review ") {
		t.Errorf("changes = %v, want the meeting added while closed", got)
	}
}

func TestChangeAlerts_SettingsChangeRebaselines(t *testing.T) {
	start := base()
	f := new_feed(t, ics_of(event("a", "Standup", start)))
	var n notes
	e := New(change_settings(f.srv.URL), test_state(t), n.fn, "")
	e.tick(context.Background())

	renamed := change_settings(f.srv.URL)
	renamed.Calendars[0].Name = "Day job"
	e.UpdateSettings(renamed)
	f.set(ics_of(event("a", "Standup", start), event("c", "Design review", start.Add(time.Hour))))
	e.tick(context.Background())
	if got := n.changes(); len(got) != 0 {
		t.Errorf("first fetch after a calendar settings change must not alert: %v", got)
	}
	if len(e.snapshots) != 1 {
		t.Errorf("the old calendar's snapshot should be forgotten, have %d", len(e.snapshots))
	}
}

func TestChangeAlerts_FailedFetchIsNotCancellation(t *testing.T) {
	start := base()
	f := new_feed(t, ics_of(event("a", "Standup", start), event("b", "1:1", start.Add(time.Hour))))
	var n notes
	e := New(change_settings(f.srv.URL), test_state(t), n.fn, "")
	e.tick(context.Background())

	f.srv.Close()
	e.tick(context.Background())
	e.tick(context.Background())
	if got := n.changes(); len(got) != 0 {
		t.Errorf("failed fetches must not read as cancellations: %v", got)
	}
}

func TestChangeAlerts_SentToMatchingWebhooks(t *testing.T) {
	start := base()
	f := new_feed(t, ics_of(event("a", "Standup", start)))
	bodies := make(chan string, 4)
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := new(strings.Builder)
		_, _ = io.Copy(buf, r.Body)
		bodies <- buf.String()
	}))
	defer hook.Close()

	settings := change_settings(f.srv.URL)
	settings.DesktopNotifications = false
	settings.Webhooks = []config.WebhookConfig{
		{URL: hook.URL, Format: config.FormatJSON},
		{URL: hook.URL, Format: config.FormatSlack, Calendars: []int{2}}, // another calendar
	}
	e := New(settings, test_state(t), nil, "")
	e.tick(context.Background())
	f.set(ics_of(event("a", "Standup", start.Add(time.Hour))))
	e.tick(context.Background())

	select {
	case body := <-bodies:
		if !strings.Contains(body, `"kind":"change"`) || !strings.Contains(body, `"change":"moved"`) {
			t.Errorf("webhook body = %s", body)
		}
	default:
		t.Fatal("change alert not sent to the webhook")
	}
	if len(bodies) != 0 {
		t.Error("a webhook scoped to another calendar must not get the alert")
	}
}

func TestSnapshots_CorruptFileIgnored(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, snapshot_file_name), []byte("{nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	e := New(change_settings("http://127.0.0.1:0"), test_state(t), nil, filepath.Join(dir, "snooze.json"))
	if len(e.snapshots) != 0 {
		t.Error("corrupt snapshot file should be ignored")
	}
}

func TestSnapshots_UnwritableDirLogsOnly(t *testing.T) {
	e := New(change_settings("http://127.0.0.1:0"), test_state(t), nil, filepath.Join(t.TempDir(), "missing", "snooze.json"))
	e.snapshots["x"] = calendar.Snapshot{}
	e.save_snapshots() // must not panic
	if e.saved_snapshots != nil {
		t.Error("a failed write must not be remembered as saved")
	}
}

// The change window defaults to a day and never reaches past the meetings
// the engine holds; a huge setting used to overflow.
func TestChangeWindow_Bounds(t *testing.T) {
	cases := map[int]time.Duration{
		0:       24 * time.Hour,
		48:      48 * time.Hour,
		100000:  keep_ahead,
		1 << 40: keep_ahead,
	}
	for hours, want := range cases {
		e := &Engine{settings: config.Settings{ChangeWindowHours: hours}}
		if got := e.change_window(); got != want {
			t.Errorf("ChangeWindowHours %d: window %v, want %v", hours, got, want)
		}
	}
}

// TestChangeAlerts_SnapshotRecordsReach checks the snapshot carries how far
// ahead the fetch reached, so meetings coming into view later are not
// reported as new.
func TestChangeAlerts_SnapshotRecordsReach(t *testing.T) {
	f := new_feed(t, ics_of(event("a", "Standup", base())))
	e := New(change_settings(f.srv.URL), test_state(t), nil, "")
	e.tick(context.Background())
	if len(e.snapshots) != 1 {
		t.Fatalf("snapshots = %d, want 1", len(e.snapshots))
	}
	for _, snap := range e.snapshots {
		want := e.parsed[0].parsed_at.Add(keep_ahead)
		if !snap.Until.Equal(want) {
			t.Errorf("snapshot Until = %v, want %v", snap.Until, want)
		}
	}
}

// TestChangeAlerts_ReachKeptWhileFresh checks a fresh parse a little later
// does not move the stored reach, so snapshot.json is not rewritten for a
// feed whose bytes change on every fetch.
func TestChangeAlerts_ReachKeptWhileFresh(t *testing.T) {
	f := new_feed(t, ics_of(event("a", "Standup", base())))
	e := New(change_settings(f.srv.URL), test_state(t), nil, "")
	cal := e.settings.Calendars[0]
	meetings := []calendar.Meeting{}
	at := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	e.compare_calendar(0, cal, meetings, at, at.Add(keep_ahead))
	first := e.snapshots[calendar_fingerprint(cal)].Until
	e.compare_calendar(0, cal, meetings, at.Add(time.Minute), at.Add(time.Minute+keep_ahead))
	if got := e.snapshots[calendar_fingerprint(cal)].Until; !got.Equal(first) {
		t.Errorf("reach moved after a minute: %v, want %v", got, first)
	}
	e.compare_calendar(0, cal, meetings, at.Add(reparse_after), at.Add(reparse_after+keep_ahead))
	if got := e.snapshots[calendar_fingerprint(cal)].Until; !got.Equal(at.Add(reparse_after + keep_ahead)) {
		t.Errorf("reach not moved after %v: %v", reparse_after, got)
	}
}
