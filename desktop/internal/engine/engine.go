package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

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
	settings   config.Settings
	state      *calendar.State
	notify     NotifyFunc
	statusMu   sync.RWMutex
	status     Status
	lastError  error
	last_fetch time.Time // see LastFetch
	meetings   []calendar.Meeting
	meetingsMu sync.RWMutex
	// by_calendar is the last successful fetch of each calendar, so one feed
	// being down does not blank out the others (or itself). Loop goroutine only.
	by_calendar [][]calendar.Meeting

	runMu  sync.Mutex // guards cancel and the Start/Stop lifecycle
	cancel context.CancelFunc
	wg     sync.WaitGroup
	wake   chan struct{} // nudges the loop to re-evaluate its sleep

	mute_mu sync.Mutex
	muted   []bool // per calendar; see SetCalendarMuted

	refresh_mu      sync.Mutex
	refresh_waiters []chan struct{} // closed when the next fetch finishes; see Refresh

	pause_mu      sync.Mutex
	pause_until   time.Time // zero = not paused; PausedIndefinitely = until resumed
	pause_file    string    // path for persistent pause state; "" = no persistence
	snoozeMu      sync.Mutex
	snoozed       map[string]time.Time // Meeting.Key() → remind again at
	snooze_file   string               // path for persistent snooze state; "" = no persistence
	agendaSentDay int                  // day-of-year when daily agenda was last sent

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
		snapshots:   make(map[string]calendar.Snapshot),
	}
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
	e.runMu.Lock()
	defer e.runMu.Unlock()
	if e.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.cancel = cancel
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
// an engine that was never started, and to call more than once.
func (e *Engine) Stop() {
	e.runMu.Lock()
	defer e.runMu.Unlock()
	if e.cancel == nil {
		return
	}
	e.cancel()
	e.wg.Wait()
	e.cancel = nil
}

// UpdateSettings replaces the configuration. The engine must be stopped.
func (e *Engine) UpdateSettings(s config.Settings) {
	e.runMu.Lock()
	defer e.runMu.Unlock()
	if e.cancel != nil {
		log.Printf("engine: UpdateSettings called while running; ignored")
		return
	}
	e.settings = s
	e.load_muted()
	// Calendar indices may have changed, so cached meetings are stale.
	e.by_calendar = nil
	e.meetingsMu.Lock()
	e.meetings = nil
	e.meetingsMu.Unlock()
	e.setStatus(StatusIdle, nil)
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
	e.save_snooze()
	e.poke()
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
	e.snoozeMu.Lock()
	data, err := json.Marshal(e.snoozed)
	e.snoozeMu.Unlock()
	if err != nil {
		log.Printf("snooze marshal: %v", err)
		return
	}
	if err = os.WriteFile(e.snooze_file, data, 0o600); err != nil {
		log.Printf("snooze save: %v", err)
	}
}

// Status returns the current engine status.
func (e *Engine) Status() (Status, error) {
	e.statusMu.RLock()
	defer e.statusMu.RUnlock()
	return e.status, e.lastError
}

// UpcomingMeetings returns a snapshot of all known meetings, sorted by start.
func (e *Engine) UpcomingMeetings() []calendar.Meeting {
	e.meetingsMu.RLock()
	defer e.meetingsMu.RUnlock()
	out := make([]calendar.Meeting, len(e.meetings))
	copy(out, e.meetings)
	return out
}

func (e *Engine) run(ctx context.Context) {
	// Run immediately on start, then on a timer.
	for {
		e.tick(ctx)

		next := calendar.NextCheckTime(e.UpcomingMeetings(), time.Now(), e.settings)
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

func (e *Engine) tick(ctx context.Context) {
	waiters := e.take_refresh_waiters()
	defer close_all(waiters)
	e.setStatus(StatusFetching, nil)

	meetings, err := e.fetchAll(ctx)
	if ctx.Err() != nil {
		// Shutting down: don't act on a fetch that was cut short.
		if err != nil {
			e.setStatus(StatusFetchFail, err)
		}
		return
	}

	e.meetingsMu.Lock()
	e.meetings = meetings
	e.meetingsMu.Unlock()

	if err != nil {
		// Keep going: reminders still fire from the last good copy.
		e.setStatus(StatusFetchFail, err)
	} else {
		e.setStatus(StatusOK, nil)
	}

	now := time.Now()
	e.clear_expired_pause(now)
	changes := e.pending_changes
	e.pending_changes = nil
	for _, c := range changes {
		e.dispatch_change(ctx, c, now)
	}
	reminders := calendar.PendingReminders(meetings, now, e.settings, e.state.HasSent)
	for _, r := range reminders {
		e.dispatch(ctx, r)
	}
	e.fire_expired_snoozes(ctx, meetings, now)

	if err = e.state.Prune(); err != nil {
		log.Printf("state prune: %v", err)
	}
}

// fetchAll refreshes every calendar. A calendar that fails keeps its
// previously fetched meetings; the first failure is returned alongside the
// merged list.
func (e *Engine) fetchAll(ctx context.Context) ([]calendar.Meeting, error) {
	if len(e.by_calendar) != len(e.settings.Calendars) {
		e.by_calendar = make([][]calendar.Meeting, len(e.settings.Calendars))
	}
	var first_err error
	for i, cal := range e.settings.Calendars {
		var auth *calendar.FetchAuth
		if cal.BearerToken != "" || cal.Username != "" {
			auth = &calendar.FetchAuth{
				BearerToken: cal.BearerToken,
				Username:    cal.Username,
				Password:    cal.Password,
			}
		}
		meetings, err := fetch_one(ctx, cal, auth, i)
		if err != nil {
			if first_err == nil {
				first_err = fmt.Errorf("%s: %w", calendar_label(cal, i), err)
			}
			continue
		}
		e.by_calendar[i] = meetings
		e.compare_calendar(i, cal, meetings, time.Now())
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

func fetch_one(ctx context.Context, cal config.CalendarConfig, auth *calendar.FetchAuth, idx int) ([]calendar.Meeting, error) {
	// calendar.Fetch already strips the URL from its errors.
	data, err := calendar.Fetch(ctx, cal.URL, auth)
	if err != nil {
		return nil, err
	}
	meetings, err := calendar.Parse(data, idx)
	if err != nil {
		return nil, fmt.Errorf("parse failed: %w", err)
	}
	return calendar.ApplyFreeBusy(meetings, cal, idx), nil
}

func calendar_label(cal config.CalendarConfig, idx int) string {
	if cal.Name != "" {
		return cal.Name
	}
	return fmt.Sprintf("calendar %d", idx+1)
}

func (e *Engine) dispatch(ctx context.Context, r calendar.Reminder) {
	key := r.Meeting.Key()

	e.snoozeMu.Lock()
	_, is_snoozed := e.snoozed[key]
	e.snoozeMu.Unlock()

	// A snoozed meeting is announced by fire_expired_snoozes instead, and a
	// paused engine or muted calendar drops the alert. Either way the
	// reminder is consumed, so unmuting or resuming does not replay it.
	if !is_snoozed && !e.paused_at(time.Now()) && !e.is_muted(r.Meeting.CalendarIdx) {
		e.deliver(ctx, r)
	}

	// Record after sending so a crash mid-send doesn't suppress the reminder.
	for _, mins := range append([]int{r.MinutesBefore}, r.Superseded...) {
		if err := e.state.MarkSent(key, mins); err != nil {
			log.Printf("mark sent: %v", err)
		}
	}
}

// deliver sends one reminder to the desktop and to every matching webhook.
func (e *Engine) deliver(ctx context.Context, r calendar.Reminder) {
	now := time.Now()

	if e.settings.DesktopNotifications && e.notify != nil {
		e.notify(r.Title(now), r.Body())
	}

	for _, wh := range e.settings.Webhooks {
		if !webhookAppliesToCalendar(wh, r.Meeting.CalendarIdx) {
			continue
		}
		payload, err := webhook.Format(wh.Format, webhook.Payload{
			Reminder: r,
			Now:      now,
		})
		if err != nil {
			log.Printf("format webhook: %v", err)
			continue
		}
		if err = webhook.Send(ctx, wh, payload); err != nil {
			log.Printf("send webhook: %v", err)
		}
	}
}

// next_snooze_expiry returns the earliest pending snooze time, if any.
func (e *Engine) next_snooze_expiry() (time.Time, bool) {
	e.snoozeMu.Lock()
	defer e.snoozeMu.Unlock()
	var earliest time.Time
	for _, until := range e.snoozed {
		if earliest.IsZero() || until.Before(earliest) {
			earliest = until
		}
	}
	return earliest, !earliest.IsZero()
}

// fire_expired_snoozes re-announces every meeting whose snooze has run out.
func (e *Engine) fire_expired_snoozes(ctx context.Context, meetings []calendar.Meeting, now time.Time) {
	var expired []string
	e.snoozeMu.Lock()
	for key, until := range e.snoozed {
		if !until.After(now) {
			expired = append(expired, key)
			delete(e.snoozed, key)
		}
	}
	e.snoozeMu.Unlock()
	if len(expired) == 0 {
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
				e.deliver(ctx, calendar.Reminder{Meeting: m, MinutesBefore: mins, FireAt: now})
			}
			break
		}
	}
}

func (e *Engine) setStatus(s Status, err error) {
	e.statusMu.Lock()
	defer e.statusMu.Unlock()
	e.status = s
	e.lastError = err
	if s == StatusOK || s == StatusFetchFail {
		e.last_fetch = time.Now()
	}
}

// LastFetch returns when the last fetch finished, successfully or not, or
// the zero time before the first one.
func (e *Engine) LastFetch() time.Time {
	e.statusMu.RLock()
	defer e.statusMu.RUnlock()
	return e.last_fetch
}

// run_daily_agenda sends a morning digest of today's meetings at the configured time.
func (e *Engine) run_daily_agenda(ctx context.Context) {
	for {
		fire_at := next_agenda_fire(time.Now(), e.settings.DailyAgendaTime)
		timer := time.NewTimer(time.Until(fire_at))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}

		// Guard against double-fire within the same day.
		if e.agendaSentDay == fire_at.YearDay() {
			continue
		}
		e.agendaSentDay = fire_at.YearDay()

		if e.paused_at(time.Now()) || !e.settings.DesktopNotifications || e.notify == nil {
			continue
		}
		today := e.agenda_meetings(fire_at)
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
			if (cal.SkipFree && m.ShowAs == calendar.ShowAsFree) || (cal.SkipAllDay && m.IsAllDay) {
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

// webhookAppliesToCalendar returns true when the webhook should fire for
// calendar calIdx (0-indexed). An empty Calendars list means "all".
func webhookAppliesToCalendar(wh config.WebhookConfig, calIdx int) bool {
	if len(wh.Calendars) == 0 {
		return true
	}
	for _, c := range wh.Calendars {
		if c-1 == calIdx { // wh.Calendars is 1-indexed
			return true
		}
	}
	return false
}
