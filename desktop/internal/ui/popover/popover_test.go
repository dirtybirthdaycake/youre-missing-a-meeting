package popover

import (
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// fake_source stands in for the engine.
type fake_source struct {
	mu         sync.Mutex
	meetings   []calendar.Meeting
	status     engine.Status
	status_err error
	until      time.Time
	snoozed    map[string]time.Duration
	muted      map[int]bool
	refreshes  int
	refresh_ch chan struct{}
}

func (f *fake_source) UpcomingMeetings() []calendar.Meeting { return f.meetings }
func (f *fake_source) Status() (engine.Status, error)       { return f.status, f.status_err }
func (f *fake_source) PausedUntil() time.Time               { return f.until }
func (f *fake_source) PauseUntil(t time.Time)               { f.until = t }
func (f *fake_source) Resume()                              { f.until = time.Time{} }
func (f *fake_source) CalendarMuted(i int) bool             { return f.muted[i] }
func (f *fake_source) Snooze(key string, d time.Duration) {
	if f.snoozed == nil {
		f.snoozed = map[string]time.Duration{}
	}
	f.snoozed[key] = d
}
func (f *fake_source) Refresh() <-chan struct{} {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refreshes++
	f.refresh_ch = make(chan struct{})
	return f.refresh_ch
}

type harness struct {
	p      *Popover
	src    *fake_source
	now    time.Time
	opened []string
	mutes  map[int]bool
	ui     chan func()
	layout int
	prefs  fyne.Preferences
	extras struct{ settings, update int }
}

func new_harness(t testing.TB, meetings []calendar.Meeting, cals []config.CalendarConfig) *harness {
	t.Helper()
	a := test.NewTempApp(t)
	a.Settings().SetTheme(theme.New())
	h := &harness{src: &fake_source{meetings: meetings, status: engine.StatusOK, muted: map[int]bool{}},
		now: base, mutes: map[int]bool{}, ui: make(chan func(), 4), prefs: a.Preferences()}
	h.p = New(Options{
		Source:        h.src,
		Calendars:     func() []config.CalendarConfig { return cals },
		OnSettings:    func() { h.extras.settings++ },
		OnOpenURL:     func(u string) { h.opened = append(h.opened, u) },
		OnMute:        func(i int, m bool) { h.mutes[i] = m },
		RunOnUI:       func(f func()) { h.ui <- f },
		UpdateVersion: func() string { return "" },
		OnUpdate:      func() { h.extras.update++ },
		Prefs:         a.Preferences(),
		Now:           func() time.Time { return h.now },
		OnLayout:      func() { h.layout++ },
	})
	win := test.NewTempWindow(t, h.p.Content())
	win.Resize(fyne.NewSize(Width, MaxHeight))
	return h
}

// objects returns every canvas object under the popover, depth first.
func (h *harness) objects() []fyne.CanvasObject {
	var out []fyne.CanvasObject
	var walk func(o fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		out = append(out, o)
		switch v := o.(type) {
		case *fyne.Container:
			for _, c := range v.Objects {
				walk(c)
			}
		case fyne.Widget:
			for _, c := range test.WidgetRenderer(v).Objects() {
				walk(c)
			}
		}
	}
	walk(h.p.Content())
	return out
}

func (h *harness) texts() string {
	var b strings.Builder
	for _, o := range h.objects() {
		switch v := o.(type) {
		case *w.Text:
			b.WriteString(v.Text + "|")
		case *w.Button:
			b.WriteString(v.Label + "|")
		case *w.Chip:
			b.WriteString(v.Label + "|")
		case *w.CalendarPill:
			b.WriteString(v.Label + "|")
		}
	}
	return b.String()
}

// chip returns the last chip with the label: the footer's pause chips come
// after the hero's snooze chips, which share "30m".
func (h *harness) chip(label string) *w.Chip {
	var found *w.Chip
	for _, o := range h.objects() {
		if c, ok := o.(*w.Chip); ok && c.Label == label {
			found = c
		}
	}
	return found
}

// snooze_chip returns the first chip with the label (the hero's).
func (h *harness) snooze_chip(label string) *w.Chip {
	for _, o := range h.objects() {
		if c, ok := o.(*w.Chip); ok && c.Label == label {
			return c
		}
	}
	return nil
}

func (h *harness) button(prefix string) *w.Button {
	for _, o := range h.objects() {
		if b, ok := o.(*w.Button); ok && strings.HasPrefix(b.Label, prefix) {
			return b
		}
	}
	return nil
}

func find[T any](h *harness) []T {
	var out []T
	for _, o := range h.objects() {
		if v, ok := o.(T); ok {
			out = append(out, v)
		}
	}
	return out
}

func sample_meetings() []calendar.Meeting {
	standup := mtg("Standup", at(10, 30), at(11, 0))
	standup.JoinURL = "https://zoom.us/j/1"
	clash := mtg("1:1 with Sam", at(10, 45), at(11, 15))
	clash.CalendarIdx = 1
	review := mtg("Review", at(14, 0), at(15, 0))
	review.JoinURL = "https://meet.google.com/abc"
	holiday := mtg("Holiday", at(0, 0), at(23, 59))
	holiday.IsAllDay = true
	tomorrow := mtg("Tomorrow", at(9, 0).AddDate(0, 0, 1), at(10, 0).AddDate(0, 0, 1))
	return []calendar.Meeting{holiday, standup, clash, review, tomorrow}
}

var two_cals = []config.CalendarConfig{{URL: "http://a", Name: "Work", ReminderMinutes: []int{5}}, {URL: "http://b"}}

func TestPopover_HeroAndAgenda(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	got := h.texts()
	for _, want := range []string{"Up next", "5:00", "until start", "Standup", "10:30 to 11:00 · Work",
		"· Overlaps 1:1 with Sam", "Join Zoom", "5m", "10m", "30m", "Later today", "3", "All day", "Holiday",
		"14:00", "Review", "Calendar 2", "Pause alerts", "Desktop and webhooks", "Work"} {
		if !strings.Contains(got, want+"|") {
			t.Errorf("popover is missing %q in %s", want, got)
		}
	}
	h.button("Join Zoom").Tapped(nil)
	if len(h.opened) != 1 || h.opened[0] != "https://zoom.us/j/1" {
		t.Errorf("join opened %v", h.opened)
	}
	if h.p.Height() <= 0 || h.p.Height() > MaxHeight {
		t.Errorf("height = %v", h.p.Height())
	}
	if h.layout == 0 {
		t.Error("OnLayout not called")
	}
}

func TestPopover_SnoozeToastExpires(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	h.snooze_chip("10m").Tapped(nil)
	if h.src.snoozed[sample_meetings()[1].Key()] != 10*time.Minute {
		t.Errorf("snoozed = %v", h.src.snoozed)
	}
	if !strings.Contains(h.texts(), "Snoozed. You'll be reminded again in 10 minutes.") {
		t.Error("snooze toast missing")
	}
	if !h.snooze_chip("10m").Selected {
		t.Error("the chosen snooze chip is selected while the toast shows")
	}
	h.now = h.now.Add(9 * time.Second)
	h.p.Tick()
	if strings.Contains(h.texts(), "Snoozed.") {
		t.Error("toast should clear after a few seconds")
	}
}

func TestPopover_ImminentStyling(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	h.now = at(10, 26) // 4 minutes out, inside the 5 minute reminder
	h.p.Tick()
	if h.p.hero_panel.Fill != theme.ColorAlertSoft || h.p.count.Token != theme.ColorAlert {
		t.Error("an imminent meeting uses the alert styling")
	}
	h.src.until = at(11, 0)
	h.p.Tick()
	if h.p.hero_panel.Fill != theme.ColorSurface2 {
		t.Error("paused suppresses the imminent styling")
	}
	// The hero changes once Standup is over: Tick rebuilds.
	h.src.until = time.Time{}
	h.now = at(11, 1)
	h.p.Tick()
	if !strings.Contains(h.texts(), "1:1 with Sam|") {
		t.Errorf("hero should move on: %s", h.texts())
	}
}

func TestPopover_RefreshShowsProgress(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	btn := h.p.refresh_btn
	btn.Tapped(nil)
	btn.Tapped(nil) // ignored while running
	if h.src.refreshes != 1 || !btn.Busy || !h.p.fetching {
		t.Fatalf("refreshes=%d busy=%v", h.src.refreshes, btn.Busy)
	}
	h.src.mu.Lock()
	close(h.src.refresh_ch)
	h.src.mu.Unlock()
	select {
	case f := <-h.ui:
		f()
	case <-time.After(2 * time.Second):
		t.Fatal("refresh completion never reached the UI")
	}
	if h.p.fetching || h.p.refresh_btn.Busy {
		t.Error("refresh icon should stop once the fetch is done")
	}

	// A scheduled fetch also shows as busy, and redraws when it ends.
	h.src.status = engine.StatusFetching
	h.p.Tick()
	if !h.p.refresh_btn.Busy {
		t.Error("engine fetch should show as busy")
	}
	h.src.status = engine.StatusOK
	h.p.Tick()
	if h.p.refresh_btn.Busy {
		t.Error("busy should clear after the engine fetch")
	}
}

func TestPopover_PauseFlow(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	sw := find[*w.Switch](h)[0]
	sw.Tapped(nil)
	if !h.src.until.Equal(base.Add(time.Hour)) {
		t.Errorf("default pause = %v, want 1h", h.src.until)
	}
	if !strings.Contains(h.texts(), "Alerts paused until 11:25|") {
		t.Errorf("banner missing: %s", h.texts())
	}
	cases := map[string]time.Time{
		"30m":           base.Add(30 * time.Minute),
		"Rest of today": engine.EndOfDay(base),
		"Until resumed": engine.PausedIndefinitely,
		"1h":            base.Add(time.Hour),
	}
	for label, want := range cases {
		h.chip(label).Tapped(nil)
		if !h.src.until.Equal(want) {
			t.Errorf("%s paused until %v, want %v", label, h.src.until, want)
		}
		if !h.chip(label).Selected {
			t.Errorf("%s chip should be selected", label)
		}
	}
	h.chip("Until resumed").Tapped(nil)
	if !strings.Contains(h.texts(), "Alerts paused until you resume|") {
		t.Error("forever banner")
	}
	find[*w.Switch](h)[0].Tapped(nil)
	if !h.src.until.IsZero() {
		t.Error("switching off resumes")
	}
	if strings.Contains(h.texts(), "Alerts paused") {
		t.Error("banner should go once resumed")
	}
}

// The pause switch survives the rebuild its own tap causes, so its knob
// slides instead of the panel swapping in a switch already in the new state.
func TestPopover_PauseSwitchKeptAcrossRebuilds(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	sw := find[*w.Switch](h)[0]
	before := h.p.rebuilds
	sw.Tapped(nil)
	if h.p.rebuilds == before {
		t.Fatal("pausing should rebuild the panel")
	}
	if got := find[*w.Switch](h)[0]; got != sw {
		t.Error("rebuild replaced the pause switch")
	}
	if !sw.On {
		t.Error("switch should stay on while paused")
	}
	h.src.until = time.Time{}
	h.p.Update()
	if sw.On {
		t.Error("a pause that ended should turn the kept switch off")
	}
}

func TestPopover_MutePills(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	h.src.muted[1] = true
	h.p.Update()
	pills := find[*w.CalendarPill](h)
	if len(pills) != 2 || !pills[0].Active || pills[1].Active {
		t.Fatalf("pills = %+v", pills)
	}
	pills[0].Tapped(nil)
	pills[1].Tapped(nil)
	if !h.mutes[0] || h.mutes[1] {
		t.Errorf("mutes = %v", h.mutes)
	}
}

func TestPopover_StatusAndUpdate(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	h.src.status = engine.StatusFetchFail
	h.src.status_err = errors.New("Work: 403 Forbidden")
	h.p.opts.UpdateVersion = func() string { return "v9.9.9" }
	h.p.Update()
	got := h.texts()
	if !strings.Contains(got, "Couldn't refresh Work: 403 Forbidden|") {
		t.Errorf("fetch error row missing: %s", got)
	}
	h.button("Update available: v9.9.9").Tapped(nil)
	if h.extras.update != 1 {
		t.Error("update link")
	}
	h.p.opts.UpdateReady = func() bool { return true }
	h.p.Update()
	h.button("Update ready to install: v9.9.9").Tapped(nil)
	if h.extras.update != 2 {
		t.Error("ready link")
	}
	updated_clicks := 0
	h.p.opts.UpdatedVersion = func() string { return "v9.9.8" }
	h.p.Update()
	h.button("Updated to v9.9.8. See what's new").Tapped(nil)
	h.p.opts.OnUpdatedNotice = func() { updated_clicks++ }
	h.button("Updated to v9.9.8. See what's new").Tapped(nil)
	if updated_clicks != 1 {
		t.Error("updated notice link")
	}
	h.p.opts.UpdatedVersion = func() string { return "" }
	h.p.Update()
	if strings.Contains(h.texts(), "Updated to") {
		t.Error("no notice once acknowledged")
	}
	settings := find[*w.IconButton](h)[1]
	settings.Tapped(nil)
	if h.extras.settings != 1 {
		t.Error("settings button")
	}
}

func TestPopover_LaterTodayToggleRemembered(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	toggle := find[*w.SectionToggle](h)[0]
	toggle.Tapped(nil)
	h.p.later_open_pref.wait()
	if h.p.later_open || h.prefs.Bool(prefs_later_open) {
		t.Error("collapsing is remembered")
	}
	toggle.Tapped(nil)
	h.p.later_open_pref.wait()
	if !h.p.later_open || !h.prefs.Bool(prefs_later_open) {
		t.Error("expanding is remembered")
	}
	h.prefs.SetBool(prefs_later_open, false)
	again := New(Options{Source: h.src, Prefs: h.prefs, Now: func() time.Time { return base }})
	if again.later_open {
		t.Error("a new popover starts with the remembered state")
	}
}

func TestPopover_AgendaRowHoverJoin(t *testing.T) {
	h := new_harness(t, sample_meetings(), two_cals)
	rows := find[*agenda_row](h)
	if len(rows) != 3 {
		t.Fatalf("rows = %d", len(rows))
	}
	var review *agenda_row
	for _, r := range rows {
		if r.title.Text == "Review" {
			review = r
		}
	}
	if review.join.Visible() {
		t.Error("join is hidden until hover")
	}
	review.MouseIn(&desktop.MouseEvent{})
	review.MouseMoved(&desktop.MouseEvent{})
	if !review.join.Visible() {
		t.Error("hover reveals join")
	}
	review.Resize(fyne.NewSize(Width, 40))
	review.join.Tapped(nil)
	review.MouseOut()
	if review.join.Visible() || len(h.opened) != 1 || h.opened[0] != "https://meet.google.com/abc" {
		t.Errorf("join row: opened=%v", h.opened)
	}
	for _, r := range rows {
		if r.join == nil {
			r.MouseIn(nil)
			r.MouseOut()
			r.Resize(fyne.NewSize(60, 40)) // too narrow for the title
		}
	}
}

func TestPopover_EmptyStates(t *testing.T) {
	tomorrow := mtg("Planning", at(9, 0).AddDate(0, 0, 1), at(10, 0).AddDate(0, 0, 1))
	h := new_harness(t, []calendar.Meeting{tomorrow}, nil)
	got := h.texts()
	if !strings.Contains(got, "No more meetings today|") || !strings.Contains(got, "Next: tomorrow 09:00 · Planning|") {
		t.Errorf("empty state: %s", got)
	}
	if len(find[*w.CalendarPill](h)) != 0 {
		t.Error("no pills without calendars")
	}
	h.p.Tick() // no hero: nothing to count down

	far := mtg("Offsite", at(9, 0).AddDate(0, 0, 5), at(10, 0).AddDate(0, 0, 5))
	h2 := new_harness(t, []calendar.Meeting{far}, nil)
	if !strings.Contains(h2.texts(), "Next: "+far.Start.Format("Mon 2 Jan")+" 09:00 · Offsite|") {
		t.Errorf("far next day: %s", h2.texts())
	}
	h3 := new_harness(t, nil, nil)
	if !strings.Contains(h3.texts(), "No more meetings today|") {
		t.Error("no meetings at all")
	}
}

func TestPopover_NoJoinLink(t *testing.T) {
	plain := mtg("Focus", at(10, 40), at(11, 0))
	h := new_harness(t, []calendar.Meeting{plain}, nil)
	if h.button("Join") != nil {
		t.Error("no join button without a link")
	}
	if !strings.Contains(h.texts(), "10:40 to 11:00 · Calendar 1|") {
		t.Errorf("meta: %s", h.texts())
	}
}

func TestPopover_NilCallbacks(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(theme.New())
	src := &fake_source{meetings: sample_meetings(), muted: map[int]bool{}}
	p := New(Options{Source: src, Now: func() time.Time { return base }})
	win := test.NewTempWindow(t, p.Content())
	win.Resize(fyne.NewSize(Width, MaxHeight))
	h := &harness{p: p, src: src}
	h.button("Join Zoom").Tapped(nil)
	find[*w.IconButton](h)[1].Tapped(nil)
	for _, r := range find[*agenda_row](h) {
		if r.join != nil {
			r.join.Tapped(nil)
		}
	}
	p.opts.Calendars = func() []config.CalendarConfig { return two_cals }
	p.Update()
	find[*w.CalendarPill](h)[0].Tapped(nil)
	p.opts.UpdateVersion = func() string { return "v2" }
	p.Update()
	h.button("Update available").Tapped(nil)
}

func TestActionsLayout_DropsCaptionWhenNarrow(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(theme.New())
	label := w.NewStyledText("Remind me in", theme.TextCaption, theme.ColorFg3)
	join := w.NewButton("Join Teams", w.ButtonPrimary, nil)
	row := new_actions_row(join, label, w.NewChip("5m", nil), w.NewChip("10m", nil))
	row.Resize(fyne.NewSize(400, 40))
	if !label.Visible() {
		t.Error("caption shows when there is room")
	}
	row.Resize(fyne.NewSize(150, 40))
	if label.Visible() {
		t.Error("caption hides when there is no room")
	}
	if row.MinSize().Width <= join.MinSize().Width {
		t.Error("min width covers the join button and chips")
	}
	solo := new_actions_row(nil, label, w.NewChip("5m", nil))
	if solo.MinSize().Height != theme.HeightChip {
		t.Error("without a join button the row is chip height")
	}
	solo.Resize(fyne.NewSize(300, 30))
}

func TestHeight_Capped(t *testing.T) {
	var many []calendar.Meeting
	for i := 0; i < 30; i++ {
		many = append(many, mtg("M"+strconv.Itoa(i), at(11, i), at(11, i+1)))
	}
	h := new_harness(t, many, nil)
	if h.p.Height() != MaxHeight {
		t.Errorf("height = %v, want capped at %v", h.p.Height(), MaxHeight)
	}
}

// The periodic refresh leaves the panel alone when nothing it shows changed,
// so hover state is not reset (#205).
func TestUpdateIfChanged(t *testing.T) {
	h := new_harness(t, []calendar.Meeting{{UID: "a", Summary: "Standup", Start: base.Add(30 * time.Minute), End: base.Add(time.Hour)}}, nil)
	objs := h.p.Content().(*fyne.Container).Objects
	first := objs[0]

	h.p.UpdateIfChanged()
	if h.p.Content().(*fyne.Container).Objects[0] != first {
		t.Error("nothing changed, but the panel was rebuilt")
	}

	h.src.until = base.Add(time.Hour) // paused
	h.p.UpdateIfChanged()
	if h.p.Content().(*fyne.Container).Objects[0] == first {
		t.Error("a change was not drawn")
	}
}
