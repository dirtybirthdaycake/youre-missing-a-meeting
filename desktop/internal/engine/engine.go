package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/atomicfile"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/webhook"
)

// Status describes what the engine is currently doing.
type Status int

const (
	StatusIdle Status = iota
	StatusFetching
	StatusOK
	StatusFetchFail
)

func (s Status) String() string {
	switch s {
	case StatusFetching:
		return "fetching"
	case StatusOK:
		return "ok"
	case StatusFetchFail:
		return "fetch failed"
	default:
		return "idle"
	}
}

// NotifyFunc is called when the engine wants to show a desktop notification.
// Implementations should be non-blocking.
type NotifyFunc func(title, body string)

// Engine runs the calendar-fetch-and-remind loop in the background.
//
// One Engine lives for the whole process. To apply new settings call Stop,
// UpdateSettings, then Start again; snoozes, the pause and the tray's
// reference to the engine all survive the restart.
type Engine struct {
	settings config.Settings
	// loc is the display zone from the Timezone setting. Meeting times are
	// kept in it and wall-clock rules (the daily agenda, "today") use it.
	// Readable from any goroutine; see Location.
	loc         atomic.Pointer[time.Location]
	state       *calendar.State
	notify      NotifyFunc
	status_mu   sync.RWMutex
	status      Status
	last_error  error
	last_fetch  time.Time // see LastFetch
	meetings    []calendar.Meeting
	meetings_mu sync.RWMutex
	// by_calendar is the last successful fetch of each calendar, so one feed
	// being down does not blank out the others (or itself). Loop goroutine only.
	by_calendar [][]calendar.Meeting
	// parsed caches each calendar's last parse by feed body, so a feed that
	// has not changed is not parsed again every minute. Loop goroutine only.
	parsed map[int]parsed_feed
	// fetch_started is when the last fetch round began, or zero before the
	// first one of this run. run uses it to fetch on the check interval
	// alone, not on every wake for a reminder, snooze or pause (#194).
	// Loop goroutine only, and Start while the loop is stopped.
	fetch_started time.Time

	// refresh_open is true while the loop runs and can answer a Refresh.
	// Guarded by refresh_mu.
	refresh_open bool
	run_mu       sync.Mutex // guards cancel and the Start/Stop lifecycle
	cancel       context.CancelFunc
	wg           sync.WaitGroup
	wake         chan struct{} // nudges the loop to re-evaluate its sleep
	// webhooks sends webhook bodies in the background while the engine runs;
	// nil otherwise. See webhook_sender.
	webhooks atomic.Pointer[webhook_sender]

	mute_mu sync.Mutex
	muted   []bool // per calendar; see SetCalendarMuted

	refresh_mu      sync.Mutex
	refresh_waiters []chan struct{} // closed when the next fetch finishes; see Refresh

	pause_mu       sync.Mutex
	pause_until    time.Time  // zero = not paused; PausedIndefinitely = until resumed
	pause_file     string     // path for persistent pause state; "" = no persistence
	pause_save_mu  sync.Mutex // orders pause file writes
	snooze_save_mu sync.Mutex // orders snooze file writes
	// pause_saves and snooze_saves write the files for PauseUntil and
	// Snooze, which the UI goroutine calls, in the background.
	pause_saves     background_save
	snooze_saves    background_save
	snoozeMu        sync.Mutex
	snoozed         map[string]time.Time // Meeting.Key() → remind again at
	snooze_file     string               // path for persistent snooze state; "" = no persistence
	agenda_sent_day int                  // day-of-year when daily agenda was last sent
	// now_fn is the wall clock the engine reasons with; tests replace it to
	// make the clock jump the way a machine waking from sleep does.
	now_fn func() time.Time
	// agenda_step caps how long one wait of the daily agenda may last. Long
	// timers follow the monotonic clock, which does not advance while the
	// machine is suspended, so the wall clock is re-checked this often.
	agenda_step time.Duration

	// Change alerts. Loop goroutine only.
	snapshots       map[string]calendar.Snapshot // calendar_fingerprint → last view
	snapshot_file   string
	saved_snapshots []byte // what is on disk, to skip identical writes
	pending_changes []calendar.Change
}

// New creates an Engine. notify may be nil (desktop notifications will be skipped).
// snooze_file is the path to a JSON file used to persist snooze state across restarts;
// pass an empty string to disable persistence. The pause is persisted to
// pause.json in the same directory, and calendar snapshots for change alerts
// to snapshot.json.
func New(settings config.Settings, state *calendar.State, notify NotifyFunc, snooze_file string) *Engine {
	e := &Engine{
		settings:    settings,
		state:       state,
		notify:      notify,
		wake:        make(chan struct{}, 1),
		snoozed:     make(map[string]time.Time),
		snooze_file: snooze_file,
		now_fn:      time.Now,
		agenda_step: time.Minute,
		snapshots:   make(map[string]calendar.Snapshot),
	}
	e.loc.Store(config.ResolveLocation(settings.Timezone))
	if snooze_file != "" {
		dir := filepath.Dir(snooze_file)
		e.pause_file = filepath.Join(dir, pause_file_name)
		e.snapshot_file = filepath.Join(dir, snapshot_file_name)
	}
	e.load_snooze()
	e.load_muted()
	e.load_pause()
	e.load_snapshots()
	return e
}

// Start launches the background loop. Call Stop to shut it down cleanly.
// Starting an engine that is already running is a no-op.
func (e *Engine) Start() {
	e.run_mu.Lock()
	defer e.run_mu.Unlock()
	if e.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.cancel = cancel
	// A (re)start always fetches at once.
	e.fetch_started = time.Time{}
	e.refresh_mu.Lock()
	e.refresh_open = true
	e.refresh_mu.Unlock()
	// The sender does not use ctx: its sends must outlive the run, which
	// Stop ends before it gives the queues their grace (#193).
	e.webhooks.Store(new_webhook_sender(context.Background()))
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		e.run(ctx)
	}()
	if e.settings.DailyAgendaEnabled && e.settings.DailyAgendaTime != "" {
		e.wg.Add(1)
		go func() {
			defer e.wg.Done()
			e.run_daily_agenda(ctx)
		}()
	}
}

// Stop shuts down the engine and waits for it to exit. It is safe to call on
// an engine that was never started, and to call more than once. Webhook
// alerts that were queued get a short grace period to go out (#193).
func (e *Engine) Stop() {
	// A pause or snooze made just before this is still written.
	e.wait_for_saves()
	e.run_mu.Lock()
	defer e.run_mu.Unlock()
	if e.cancel == nil {
		return
	}
	// From here a Refresh has nothing to wait for. A waiter added before
	// this is closed by the run loop as it exits.
	e.refresh_mu.Lock()
	e.refresh_open = false
	e.refresh_mu.Unlock()
	// End the run first: no more alerts are dispatched, so the queues can
	// only shrink from here.
	e.cancel()
	e.wg.Wait()
	if s := e.webhooks.Swap(nil); s != nil {
		s.flush(webhook_grace)
	}
	e.cancel = nil
}

// UpdateSettings replaces the configuration. The engine must be stopped.
func (e *Engine) UpdateSettings(s config.Settings) {
	e.run_mu.Lock()
	defer e.run_mu.Unlock()
	if e.cancel != nil {
		log.Printf("engine: UpdateSettings called while running; ignored")
		return
	}
	same_feeds := same_feeds(e.settings.Calendars, s.Calendars)
	e.settings = s
	e.load_muted()
	if loc := config.ResolveLocation(s.Timezone); loc != e.Location() {
		e.set_location(loc)
	}
	if same_feeds {
		// Only reminder rules, webhooks or the like changed: keep showing
		// the meetings already fetched rather than blanking the tray until
		// the next fetch.
		return
	}
	// Calendar indices may have changed, so cached meetings are stale.
	e.by_calendar = nil
	e.parsed = nil
	e.meetings_mu.Lock()
	e.meetings = nil
	e.meetings_mu.Unlock()
	e.set_status(StatusIdle, nil)
}

// Location returns the zone meeting times are shown in.
func (e *Engine) Location() *time.Location {
	if loc := e.loc.Load(); loc != nil {
		return loc
	}
	return time.Local // an Engine not made by New
}

// Now returns the current time in the engine's display zone. Use it rather
// than time.Now wherever the wall clock is shown or compared by day.
func (e *Engine) Now() time.Time {
	if e.now_fn == nil {
		return time.Now().In(e.Location())
	}
	return e.now_fn().In(e.Location())
}

// set_location switches the display zone. The meetings already held move to
// the new zone at once; the parse cache is dropped because floating and
// all-day events are read in the zone, so the next fetch parses again.
// The engine must be stopped.
func (e *Engine) set_location(loc *time.Location) {
	e.loc.Store(loc)
	e.parsed = nil
	for _, meetings := range e.by_calendar {
		in_location(meetings, loc)
	}
	e.meetings_mu.Lock()
	moved := make([]calendar.Meeting, len(e.meetings))
	copy(moved, e.meetings)
	in_location(moved, loc)
	e.meetings = moved
	e.meetings_mu.Unlock()
}

// in_location puts each meeting's times in loc, in place.
func in_location(meetings []calendar.Meeting, loc *time.Location) {
	for i := range meetings {
		meetings[i].Start = meetings[i].Start.In(loc)
		meetings[i].End = meetings[i].End.In(loc)
	}
}

// same_feeds reports whether a and b fetch and parse the same feeds in the
// same order.
func same_feeds(a, b []config.CalendarConfig) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if calendar_fingerprint(a[i]) != calendar_fingerprint(b[i]) ||
			a[i].BearerToken != b[i].BearerToken || a[i].Username != b[i].Username || a[i].Password != b[i].Password {
			return false
		}
	}
	return true
}

// SetPaused pauses alerts until Resume is called (true) or resumes them
// (false). It is shorthand for PauseUntil(PausedIndefinitely) and Resume.
func (e *Engine) SetPaused(paused bool) {
	if paused {
		e.PauseUntil(PausedIndefinitely)
		return
	}
	e.Resume()
}

// Snooze asks for the meeting identified by key (Meeting.Key()) to be
// announced again once d has elapsed. Regular reminders for that meeting are
// suppressed in the meantime.
func (e *Engine) Snooze(key string, d time.Duration) {
	e.snoozeMu.Lock()
	e.snoozed[key] = time.Now().Add(d)
	e.snoozeMu.Unlock()
	e.snooze_saves.request(e.save_snooze)
	e.poke()
}

// wait_for_saves returns once the pause and snooze writes that PauseUntil
// and Snooze started have reached the disk.
func (e *Engine) wait_for_saves() {
	e.pause_saves.wait()
	e.snooze_saves.wait()
}

func (e *Engine) poke() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

// load_snooze reads the snooze file and populates the in-memory map.
func (e *Engine) load_snooze() {
	if e.snooze_file == "" {
		return
	}
	data, err := os.ReadFile(e.snooze_file)
	if err != nil {
		return // missing file is normal on first run
	}
	var raw map[string]time.Time
	if err = json.Unmarshal(data, &raw); err != nil {
		log.Printf("snooze load: %v", err)
		return
	}
	e.snoozeMu.Lock()
	for key, until := range raw {
		e.snoozed[key] = until
	}
	e.snoozeMu.Unlock()
}

// save_snooze writes the current snooze map to disk.
func (e *Engine) save_snooze() {
	if e.snooze_file == "" {
		return
	}
	// Marshal and write under one lock, so two saves cannot land in the
	// wrong order and leave the older map on disk (#207). snoozeMu is not
	// held across the write: dispatch reads the map.
	e.snooze_save_mu.Lock()
	defer e.snooze_save_mu.Unlock()
	e.snoozeMu.Lock()
	data, err := json.Marshal(e.snoozed)
	e.snoozeMu.Unlock()
	if err != nil {
		log.Printf("snooze marshal: %v", err)
		return
	}
	if err = atomicfile.WriteFile(e.snooze_file, data, 0o600); err != nil {
		log.Printf("snooze save: %v", err)
	}
}

// Status returns the current engine status.
func (e *Engine) Status() (Status, error) {
	e.status_mu.RLock()
	defer e.status_mu.RUnlock()
	return e.status, e.last_error
}

// UpcomingMeetings returns a snapshot of all known meetings, sorted by start.
func (e *Engine) UpcomingMeetings() []calendar.Meeting {
	e.meetings_mu.RLock()
	defer e.meetings_mu.RUnlock()
	out := make([]calendar.Meeting, len(e.meetings))
	copy(out, e.meetings)
	return out
}

func (e *Engine) run(ctx context.Context) {
	// Run immediately on start, then on a timer.
	for {
		if e.fetch_wanted(e.Now()) {
			e.tick(ctx)
		} else {
			e.fire_from_cache(ctx)
		}

		next := calendar.NextCheckTime(e.UpcomingMeetings(), e.Now(), e.settings)
		if fetch_at, ok := e.next_fetch_at(); ok && fetch_at.Before(next) {
			next = fetch_at
		}
		if until, ok := e.next_snooze_expiry(); ok && until.Before(next) {
			next = until
		}
		if until, ok := e.pause_expiry(); ok && until.Before(next) {
			next = until
		}
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			close_all(e.take_refresh_waiters())
			return
		case <-e.wake:
			timer.Stop()
		case <-timer.C:
		}
	}
}

// check_interval is how often the feeds are fetched.
func (e *Engine) check_interval() time.Duration {
	return time.Duration(e.settings.CheckIntervalSeconds) * time.Second
}

// fetch_wanted reports whether this wake of the loop should fetch the feeds:
// on the first check of a run, when a Refresh is waiting, or once the check
// interval has passed since the last fetch began. Other wakes (a reminder's
// fire time, a snooze running out, a pause ending) are answered from the
// last good copy without touching the network (#194).
func (e *Engine) fetch_wanted(now time.Time) bool {
	if e.fetch_started.IsZero() || e.has_refresh_waiters() {
		return true
	}
	interval := e.check_interval()
	if interval <= 0 {
		return true
	}
	// A clock that went backwards (or a machine that slept) fetches too.
	if now.Before(e.fetch_started) {
		return true
	}
	return now.Sub(e.fetch_started) >= interval
}

// next_fetch_at returns when the next fetch round is due, if one has run.
func (e *Engine) next_fetch_at() (time.Time, bool) {
	if e.fetch_started.IsZero() {
		return time.Time{}, false
	}
	return e.fetch_started.Add(e.check_interval()), true
}

// fire_from_cache sends what is due from the meetings already held, without
// fetching.
func (e *Engine) fire_from_cache(ctx context.Context) {
	now := e.Now()
	e.clear_expired_pause(now)
	e.fire_due(ctx, e.UpcomingMeetings(), now)
}

func (e *Engine) tick(ctx context.Context) {
	waiters := e.take_refresh_waiters()
	defer close_all(waiters)

	// Reminders that are already due go out from the last good copy before
	// any network call, so a feed server that never answers cannot make
	// them late (#194).
	if before := e.UpcomingMeetings(); len(before) > 0 {
		now := e.Now()
		e.clear_expired_pause(now)
		e.fire_due(ctx, before, now)
	}

	e.set_status(StatusFetching, nil)
	e.fetch_started = e.Now()

	meetings, err := e.fetch_all(ctx)
	if ctx.Err() != nil {
		// Shutting down: don't act on a fetch that was cut short.
		if err != nil {
			e.set_status(StatusFetchFail, err)
		}
		return
	}

	e.meetings_mu.Lock()
	e.meetings = meetings
	e.meetings_mu.Unlock()

	if err != nil {
		// Keep going: reminders still fire from the last good copy.
		e.set_status(StatusFetchFail, err)
	} else {
		e.set_status(StatusOK, nil)
	}

	now := e.Now()
	e.clear_expired_pause(now)
	changes := e.pending_changes
	e.pending_changes = nil
	for _, c := range changes {
		e.dispatch_change(ctx, c, now)
	}
	e.fire_due(ctx, meetings, now)

	if err = e.state.Prune(now); err != nil {
		log.Printf("state prune: %v", err)
	}
}

// fire_due sends the reminders and expired snoozes due at now.
func (e *Engine) fire_due(ctx context.Context, meetings []calendar.Meeting, now time.Time) {
	reminders := calendar.PendingReminders(meetings, now, e.settings, e.state.HasSent)
	e.dispatch_all(ctx, reminders)
	e.fire_expired_snoozes(ctx, meetings, now)
}

// fetch_all refreshes every calendar. A calendar that fails keeps its
// previously fetched meetings; the first failure is returned alongside the
// merged list.
func (e *Engine) fetch_all(ctx context.Context) ([]calendar.Meeting, error) {
	if len(e.by_calendar) != len(e.settings.Calendars) {
		e.by_calendar = make([][]calendar.Meeting, len(e.settings.Calendars))
	}
	// Feeds are fetched side by side, so one slow server does not hold up
	// the others (#194). Each goroutine only reads e.parsed; the results are
	// stored afterwards on this goroutine.
	type fetched struct {
		meetings []calendar.Meeting
		entry    parsed_feed
		err      error
	}
	cals := e.settings.Calendars
	results := make([]fetched, len(cals))
	var wg sync.WaitGroup
	for i, cal := range cals {
		var auth *calendar.FetchAuth
		if cal.BearerToken != "" || cal.Username != "" {
			auth = &calendar.FetchAuth{
				BearerToken: cal.BearerToken,
				Username:    cal.Username,
				Password:    cal.Password,
			}
		}
		prev, had := e.parsed[i]
		wg.Add(1)
		go func(i int, cal config.CalendarConfig, auth *calendar.FetchAuth, prev parsed_feed, had bool) {
			defer wg.Done()
			m, entry, err := e.fetch_feed(ctx, cal, auth, i, prev, had)
			results[i] = fetched{meetings: m, entry: entry, err: err}
		}(i, cal, auth, prev, had)
	}
	wg.Wait()

	var first_err error
	for i, cal := range cals {
		r := results[i]
		if r.err != nil {
			if first_err == nil {
				first_err = fmt.Errorf("%s: %w", calendar_label(cal, i), r.err)
			}
			continue
		}
		if e.parsed == nil {
			e.parsed = map[int]parsed_feed{}
		}
		e.parsed[i] = r.entry
		e.by_calendar[i] = r.meetings
		// A reused parse reaches keep_ahead past when it was made.
		e.compare_calendar(i, cal, r.meetings, e.Now(), r.entry.parsed_at.Add(keep_ahead))
	}
	e.forget_removed_calendars()
	e.save_snapshots()

	var all []calendar.Meeting
	for _, meetings := range e.by_calendar {
		all = append(all, meetings...)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].Start.Before(all[j].Start) })
	return all, first_err
}

// parsed_feed is one calendar's parse, valid for the same body and settings.
type parsed_feed struct {
	key         string // calendar_fingerprint + body hash
	fingerprint string // calendar_fingerprint alone: validators belong to it
	validators  calendar.Validators
	// body is the feed the parse came from, kept only when the server sent
	// validators, so a 304 on a parse older than reparse_after can be
	// expanded again without downloading the feed.
	body      []byte
	parsed_at time.Time
	meetings  []calendar.Meeting
}

// reparse_after bounds how long a parse is reused: recurrences are expanded
// relative to now, so even an unchanged feed is expanded again now and then.
const reparse_after = time.Hour

// fetch_one is fetch_feed for one calendar, keeping its parse in e.parsed.
// Loop goroutine only.
func (e *Engine) fetch_one(ctx context.Context, cal config.CalendarConfig, auth *calendar.FetchAuth, idx int) ([]calendar.Meeting, error) {
	prev, had := e.parsed[idx]
	meetings, entry, err := e.fetch_feed(ctx, cal, auth, idx, prev, had)
	if err != nil {
		return nil, err
	}
	if e.parsed == nil {
		e.parsed = map[int]parsed_feed{}
	}
	e.parsed[idx] = entry
	return meetings, nil
}

// fetch_feed downloads and parses one calendar. It must not touch engine
// state that other goroutines write: prev is this calendar's cached parse.
// The feed is requested conditionally whenever its last body is kept; a 304
// answer reuses the parse, or parses the kept body again once the parse is
// older than reparse_after, without a download (#194).
func (e *Engine) fetch_feed(ctx context.Context, cal config.CalendarConfig, auth *calendar.FetchAuth, idx int, prev parsed_feed, had bool) ([]calendar.Meeting, parsed_feed, error) {
	fp := calendar_fingerprint(cal)
	now := e.Now()
	var send calendar.Validators
	if had && prev.fingerprint == fp && prev.body != nil {
		send = prev.validators
	}
	// calendar.Fetch already strips the URL from its errors.
	data, validators, not_modified, err := calendar.FetchConditional(ctx, cal.URL, auth, send)
	if err != nil {
		return nil, parsed_feed{}, err
	}
	if not_modified {
		if now.Sub(prev.parsed_at) < reparse_after {
			return prev.meetings, prev, nil
		}
		data = prev.body
		validators = prev.validators
	}
	var keep []byte
	if !validators.Empty() {
		keep = data
	}
	sum := sha256.Sum256(data)
	key := fp + hex.EncodeToString(sum[:])
	if had && prev.key == key && now.Sub(prev.parsed_at) < reparse_after {
		prev.validators = validators
		prev.body = keep
		return prev.meetings, prev, nil
	}
	// Recurrences are expanded only over the window the engine keeps (#91);
	// trim_window still drops single events outside it.
	meetings, err := calendar.ParseWindow(data, idx, e.Location(), now.Add(-keep_past), now.Add(keep_ahead))
	if err != nil {
		return nil, parsed_feed{}, fmt.Errorf("parse failed: %w", err)
	}
	meetings = trim_window(calendar.ApplyFreeBusy(meetings, cal, idx), now)
	return meetings, parsed_feed{key: key, fingerprint: fp, validators: validators, body: keep, parsed_at: now, meetings: meetings}, nil
}

// keep_past and keep_ahead bound the meetings the engine holds. Recurrences
// are expanded only over this window, so a long-running daily series costs
// about 46 occurrences per parse rather than the ~455 ParseIn's default
// window would produce, and single events outside it are dropped too, as
// nothing uses them but every reader of UpcomingMeetings (the popover, once
// a second) would copy them.
const (
	keep_past  = 24 * time.Hour
	keep_ahead = 45 * 24 * time.Hour
)

// trim_window keeps the meetings that end after now-keep_past and start
// before now+keep_ahead.
func trim_window(meetings []calendar.Meeting, now time.Time) []calendar.Meeting {
	from := now.Add(-keep_past)
	until := now.Add(keep_ahead)
	out := make([]calendar.Meeting, 0, len(meetings))
	for _, m := range meetings {
		if m.End.Before(from) || m.Start.After(until) {
			continue
		}
		out = append(out, m)
	}
	return out
}

func calendar_label(cal config.CalendarConfig, idx int) string {
	if cal.Name != "" {
		return cal.Name
	}
	return fmt.Sprintf("calendar %d", idx+1)
}

// dispatch announces one reminder; see dispatch_all.
func (e *Engine) dispatch(ctx context.Context, r calendar.Reminder) {
	e.dispatch_all(ctx, []calendar.Reminder{r})
}

// dispatch_all announces the reminders due in one check. Reminders for
// meetings that start at the same minute go out as one alert, so one
// notification cannot hide another and the clash is plain.
func (e *Engine) dispatch_all(ctx context.Context, reminders []calendar.Reminder) {
	paused := e.paused_at(e.Now())
	var loud []calendar.Reminder
	for _, r := range reminders {
		e.snoozeMu.Lock()
		_, is_snoozed := e.snoozed[r.Meeting.Key()]
		e.snoozeMu.Unlock()

		// A snoozed meeting is announced by fire_expired_snoozes instead, and
		// a paused engine or muted calendar drops the alert. Either way the
		// reminder is consumed, so unmuting or resuming does not replay it.
		if !is_snoozed && !paused && !e.is_muted(r.Meeting.CalendarIdx) {
			loud = append(loud, r)
		}
	}
	for _, a := range calendar.GroupReminders(loud) {
		e.deliver(ctx, a)
	}

	// Record once the alert has been handed to every channel: a crash before
	// that replays the reminder. For a webhook that is only a queue entry,
	// so Stop gives the queues time to finish rather than cancel a send in
	// flight, which would lose the alert for good (#193). One write covers
	// the whole check (#199).
	var sent []calendar.Sent
	for _, r := range reminders {
		key := r.Meeting.Key()
		for _, mins := range append([]int{r.MinutesBefore}, r.Superseded...) {
			sent = append(sent, calendar.Sent{Key: key, Start: r.Meeting.Start, MinutesBefore: mins})
		}
	}
	if err := e.state.MarkSentBatch(sent, e.Now()); err != nil {
		log.Printf("mark sent: %v", err)
	}
}

// deliver sends one alert to the desktop and to every matching webhook. A
// webhook sees only the alert's meetings on its calendars; chat and ntfy
// webhooks get them in one message, JSON webhooks one payload per meeting.
func (e *Engine) deliver(ctx context.Context, a calendar.Alert) {
	now := e.Now()

	if e.settings.DesktopNotifications && e.notify != nil {
		e.notify(a.Title(now), a.Body())
	}

	for _, wh := range e.settings.Webhooks {
		var mine []calendar.Reminder
		for _, r := range a.Reminders {
			if webhook_applies_to_calendar(wh, r.Meeting.CalendarIdx) {
				mine = append(mine, r)
			}
		}
		if len(mine) == 0 {
			continue
		}
		var payloads []webhook.Payload
		if len(mine) > 1 && wh.Format != config.FormatJSON {
			payloads = append(payloads, webhook.Payload{Reminder: mine[0], Group: mine, Now: now})
		} else {
			for _, r := range mine {
				payloads = append(payloads, webhook.Payload{Reminder: r, Now: now})
			}
		}
		for _, p := range payloads {
			body, err := webhook.Format(wh.Format, p)
			if err != nil {
				log.Printf("format webhook: %v", err)
				continue
			}
			e.send_webhook(ctx, wh, body)
		}
	}
}

// next_snooze_expiry returns the earliest pending snooze time, if any.
func (e *Engine) next_snooze_expiry() (time.Time, bool) {
	e.snoozeMu.Lock()
	defer e.snoozeMu.Unlock()
	// A snooze that has run out but was kept (see fire_expired_snoozes) is
	// looked at on every check; it must not wake the loop in a busy cycle.
	now := e.Now()
	var earliest time.Time
	for _, until := range e.snoozed {
		if !until.After(now) {
			continue
		}
		if earliest.IsZero() || until.Before(earliest) {
			earliest = until
		}
	}
	return earliest, !earliest.IsZero()
}

// fire_expired_snoozes re-announces every meeting whose snooze has run out.
func (e *Engine) fire_expired_snoozes(ctx context.Context, meetings []calendar.Meeting, now time.Time) {
	known := make(map[string]bool, len(meetings))
	for _, m := range meetings {
		known[m.Key()] = true
	}
	var expired []string
	dropped := false
	e.snoozeMu.Lock()
	for key, until := range e.snoozed {
		if until.After(now) {
			continue
		}
		// A meeting missing from the data, after a restart with the feed
		// unreachable, may be back at the next check: keep its snooze for
		// as long as meetings are held (#207).
		if !known[key] && now.Sub(until) < keep_past {
			continue
		}
		expired = append(expired, key)
		delete(e.snoozed, key)
		dropped = true
	}
	e.snoozeMu.Unlock()
	if !dropped {
		return
	}
	e.save_snooze()

	if e.paused_at(now) {
		return
	}
	sort.Strings(expired)
	for _, key := range expired {
		for _, m := range meetings {
			if m.Key() != key {
				continue
			}
			if e.is_muted(m.CalendarIdx) {
				break
			}
			// Not worth announcing once the meeting itself is over.
			if now.Before(m.End) || !now.After(m.Start.Add(time.Minute)) {
				mins := int(m.Start.Sub(now) / time.Minute)
				if mins < 0 {
					mins = 0
				}
				r := calendar.Reminder{Meeting: m, MinutesBefore: mins, FireAt: now}
				e.deliver(ctx, calendar.Alert{Reminders: []calendar.Reminder{r}})
			}
			break
		}
	}
}

func (e *Engine) set_status(s Status, err error) {
	e.status_mu.Lock()
	defer e.status_mu.Unlock()
	e.status = s
	e.last_error = err
	if s == StatusOK || s == StatusFetchFail {
		e.last_fetch = time.Now()
	}
}

// LastFetch returns when the last fetch finished, successfully or not, or
// the zero time before the first one.
func (e *Engine) LastFetch() time.Time {
	e.status_mu.RLock()
	defer e.status_mu.RUnlock()
	return e.last_fetch
}

// run_daily_agenda sends a morning digest of today's meetings at the
// configured time.
//
// The wait is broken into short steps and the wall clock is re-checked each
// step: one timer for the whole wait follows the monotonic clock, which does
// not advance while the machine is suspended, so after a long sleep the
// agenda would arrive late, list a day that is long gone, or never arrive.
func (e *Engine) run_daily_agenda(ctx context.Context) {
	for {
		fire_at := next_agenda_fire(e.Now(), e.settings.DailyAgendaTime)
		for {
			now := e.Now()
			if !now.Before(fire_at) {
				break
			}
			step := fire_at.Sub(now)
			if step > e.agenda_step {
				step = e.agenda_step
			}
			timer := time.NewTimer(step)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}

		// Fire for the current day, never for the stale fire_at: the machine
		// may have slept through several days since the wait was armed.
		now := e.Now()
		// Waking on a later day before that day's agenda time is not the
		// time to send it: wait for today's time instead of firing early and
		// then skipping it as already sent.
		if today := next_agenda_fire(now, e.settings.DailyAgendaTime); same_day(today, now) {
			continue
		}
		// Guard against double-fire within the same day.
		if e.agenda_sent_day == now.YearDay() {
			continue
		}
		e.agenda_sent_day = now.YearDay()

		if e.paused_at(now) || !e.settings.DesktopNotifications || e.notify == nil {
			continue
		}
		today := e.agenda_meetings(now)
		if len(today) == 0 {
			continue
		}
		e.notify("Your day at a glance", agenda_body(today))
	}
}

// agenda_meetings returns the meetings on ref's calendar day, minus the ones
// the user asked not to be reminded about and those on muted calendars.
func (e *Engine) agenda_meetings(ref time.Time) []calendar.Meeting {
	var out []calendar.Meeting
	for _, m := range meetings_for_day(e.UpcomingMeetings(), ref) {
		if m.CalendarIdx >= 0 && m.CalendarIdx < len(e.settings.Calendars) {
			cal := e.settings.Calendars[m.CalendarIdx]
			if e.is_muted(m.CalendarIdx) {
				continue
			}
			if !calendar.IsRemindable(m, cal) {
				continue
			}
		}
		out = append(out, m)
	}
	return out
}

// agenda_body builds the notification body for the daily agenda.
func agenda_body(today []calendar.Meeting) string {
	body := fmt.Sprintf("%d meeting(s) today", len(today))
	for i, m := range today {
		if i >= 5 {
			body += fmt.Sprintf("\n…and %d more", len(today)-5)
			break
		}
		when := m.Start.Format("3:04 PM")
		if m.IsAllDay {
			when = "All day"
		}
		body += fmt.Sprintf("\n%s — %s", when, m.Summary)
	}
	return body
}

// next_agenda_fire returns the next wall-clock time matching HH:MM (today or tomorrow).
func next_agenda_fire(now time.Time, hhmm string) time.Time {
	var h, m int
	if _, err := fmt.Sscanf(hhmm, "%d:%d", &h, &m); err != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		h, m = 8, 0
	}
	candidate := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, now.Location())
	if !candidate.After(now) {
		// time.Date normalises day+1 and stays on the wall clock across DST.
		candidate = time.Date(now.Year(), now.Month(), now.Day()+1, h, m, 0, 0, now.Location())
	}
	return candidate
}

// same_day reports whether a and b fall on the same calendar date in a's zone.
func same_day(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.In(a.Location()).Date()
	return ay == by && am == bm && ad == bd
}

// meetings_for_day returns meetings that start on the same calendar day as ref.
func meetings_for_day(all []calendar.Meeting, ref time.Time) []calendar.Meeting {
	var out []calendar.Meeting
	y, mo, d := ref.Date()
	for _, m := range all {
		my, mmo, md := m.Start.In(ref.Location()).Date()
		if my == y && mmo == mo && md == d {
			out = append(out, m)
		}
	}
	return out
}

// is_muted reports whether calendar cal_idx (0-indexed) is muted.
func (e *Engine) is_muted(cal_idx int) bool {
	e.mute_mu.Lock()
	defer e.mute_mu.Unlock()
	if cal_idx < 0 || cal_idx >= len(e.muted) {
		return false
	}
	return e.muted[cal_idx]
}

// load_muted copies the mute flags out of the settings. Mute state lives in
// its own slice so SetCalendarMuted can change it while the engine runs.
func (e *Engine) load_muted() {
	e.mute_mu.Lock()
	defer e.mute_mu.Unlock()
	e.muted = make([]bool, len(e.settings.Calendars))
	for i, c := range e.settings.Calendars {
		e.muted[i] = c.Muted
	}
}

// SetCalendarMuted mutes or unmutes calendar cal_idx (0-indexed) at once,
// without restarting the engine or refetching. The caller persists the
// change to the settings file. Out-of-range indexes are ignored.
func (e *Engine) SetCalendarMuted(cal_idx int, muted bool) {
	e.mute_mu.Lock()
	if cal_idx >= 0 && cal_idx < len(e.muted) {
		e.muted[cal_idx] = muted
	}
	e.mute_mu.Unlock()
}

// CalendarMuted reports whether calendar cal_idx (0-indexed) is muted.
func (e *Engine) CalendarMuted(cal_idx int) bool { return e.is_muted(cal_idx) }

// webhook_applies_to_calendar returns true when the webhook should fire for
// calendar calIdx (0-indexed). An empty Calendars list means "all".
func webhook_applies_to_calendar(wh config.WebhookConfig, cal_idx int) bool {
	if len(wh.Calendars) == 0 {
		return true
	}
	for _, c := range wh.Calendars {
		if c-1 == cal_idx { // wh.Calendars is 1-indexed
			return true
		}
	}
	return false
}
