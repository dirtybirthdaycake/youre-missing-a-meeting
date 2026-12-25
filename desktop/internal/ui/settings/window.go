// Package settings is the settings window (design language section 8): a
// slim sidebar, panes whose rows expand in place, and autosave.
package settings

import (
	"errors"
	"image/color"
	"maps"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/updater"
)

// OnSaveFunc applies new settings. A non-nil error means nothing was saved;
// it is shown in the sidebar. It is called off the UI goroutine.
type OnSaveFunc func(config.Settings) error

// Extras are optional hooks into the rest of the app.
type Extras struct {
	// IsMuted reports whether a calendar (by feed URL) is muted from the tray.
	IsMuted func(url string) bool
	// Version is shown on the About pane.
	Version string
	// Updates drives the About pane's update controls; nil shows a link to
	// the releases page instead.
	Updates UpdateController
	// Navigator, when set, is connected to the window so the app can switch
	// panes (for example to About from the tray).
	Navigator *Navigator
	// OnClosed runs after the window closes and its pending changes are
	// saved. Use it instead of SetOnClosed, which would skip that save.
	OnClosed func()
}

const (
	window_width  float32 = 480
	window_height float32 = 540
	sidebar_width float32 = 132
	// autosave_delay is the debounce after the last change before saving.
	autosave_delay = 500 * time.Millisecond
)

// pane names, also used for the sidebar.
const (
	pane_calendars = "calendars"
	pane_alerts    = "alerts"
	pane_general   = "general"
	pane_webhooks  = "webhooks"
	pane_about     = "about"
)

// state holds the settings being edited. It is only touched on the Fyne
// goroutine.
type state struct {
	cfg    config.Settings
	extras Extras
	win    fyne.Window
	app    fyne.App
	saver  *saver

	pane      string
	pane_host *fyne.Container
	// pane_scroll is the current pane's scroll container; rebuild_pane
	// copies its offset to the new one.
	pane_scroll *container.Scroll
	pane_gate   *w.RefreshGate
	// pane_scope holds the theme overrides of the current pane; they are
	// released when the pane is replaced or the window closes (#202).
	pane_scope *w.ThemeScope
	sidebar    map[string]*w.SidebarItem
	builders   map[string]func() fyne.CanvasObject

	// open_cals and open_hooks remember which rows are expanded.
	open_cals  map[int]bool
	open_hooks map[int]bool
	undo       *undo_entry
	undo_obj   *fyne.Container // the bar showing undo, while it is on screen
	// cal_hooks and hook_hooks refresh a row header after an edit.
	cal_hooks  map[int]func()
	hook_hooks map[int]func()

	// update_host holds the About pane's Updates group, redrawn on its own
	// as the updater reports progress. update_drawn is the snapshot it
	// shows, so a report that changes nothing does not redraw it.
	update_host  *fyne.Container
	update_drawn updater.Snapshot
	// update_progress is the percentage text while a download is shown.
	update_progress *w.Text
	license_open    bool

	// closed is set once the window has closed. Callbacks queued before
	// then (an updater report, an undo timer) find it and do nothing.
	closed bool
}

// Show opens the settings window.
func Show(a fyne.App, cfg config.Settings, on_save OnSaveFunc) fyne.Window {
	return ShowWithExtras(a, cfg, on_save, Extras{})
}

// ShowWithExtras opens the settings window with optional hooks.
func ShowWithExtras(a fyne.App, cfg config.Settings, on_save OnSaveFunc, extras Extras) fyne.Window {
	return show_settings(a, cfg, on_save, extras).win
}

// show_settings opens the settings window and returns its state.
func show_settings(a fyne.App, cfg config.Settings, on_save OnSaveFunc, extras Extras) *state {
	win := a.NewWindow("Settings")
	win.Resize(fyne.NewSize(window_width, window_height))
	win.SetPadded(false)

	s := &state{
		cfg:        clone_settings(cfg),
		extras:     extras,
		win:        win,
		app:        a,
		open_cals:  map[int]bool{},
		open_hooks: map[int]bool{},
	}
	// A first run with nothing configured opens straight into a new
	// calendar. It has no URL yet, so it is left out of saves until it does.
	if len(s.cfg.Calendars) == 0 {
		s.cfg.Calendars = []config.CalendarConfig{{ReminderMinutes: []int{5}}}
		s.open_cals[0] = true
	}
	indicator := w.NewSavedIndicator()
	s.saver = new_saver(on_save, indicator, s.snapshot)
	// The window opens with the saved settings.
	opened := s.snapshot()
	s.saver.last = &opened
	stop_updates := func() {}
	if extras.Updates != nil {
		on_ui := run_on_ui
		stop_updates = extras.Updates.Subscribe(func(updater.Snapshot) {
			on_ui(s.refresh_updates)
		})
	}
	if extras.Navigator != nil {
		extras.Navigator.show = s.show_pane
	}
	win.SetCloseIntercept(s.request_close)
	// Fyne's Quit (the tray's Quit item) stops the app without closing its
	// windows, so SetOnClosed never runs. Save what is pending here, and wait
	// for a save already running, before the process ends (#205).
	a.Lifecycle().SetOnStopped(func() {
		s.saver.flush()
		s.saver.wait()
	})
	win.SetOnClosed(func() {
		s.closed = true
		s.saver.flush()
		s.release_pane()
		a.Lifecycle().SetOnStopped(nil)
		stop_updates()
		if extras.Navigator != nil {
			extras.Navigator.show = nil
		}
		if extras.OnClosed != nil {
			extras.OnClosed()
		}
	})

	s.builders = map[string]func() fyne.CanvasObject{
		pane_calendars: s.build_calendars_pane,
		pane_alerts:    s.build_alerts_pane,
		pane_general:   s.build_general_pane,
		pane_webhooks:  s.build_webhooks_pane,
		pane_about:     s.build_about_pane,
	}
	s.pane_host = w.Relayout()
	win.SetContent(container.NewBorder(nil, nil, s.build_sidebar(indicator), nil, s.pane_host))
	s.show_pane(pane_calendars)
	win.Show()
	return s
}

// request_close runs when the user closes the window. Pending changes are
// saved first; if they cannot be saved because they are invalid, the window
// stays open and asks before throwing them away.
func (s *state) request_close() {
	s.saver.flush()
	if s.saver.blocked == "" {
		s.win.Close()
		return
	}
	show_discard(s.saver.blocked, func(discard bool) {
		if discard {
			s.win.Close()
		}
	}, s.win)
}

// show_discard asks whether to throw away changes that cannot be saved;
// tests replace it. Dismissing it (Escape) keeps editing.
var show_discard = func(problem string, answered func(discard bool), parent fyne.Window) {
	d := dialog.NewConfirm("Unsaved changes",
		problem+"\n\nYour latest changes can't be saved until this is fixed.",
		answered, parent)
	d.SetConfirmText("Discard changes")
	d.SetConfirmImportance(widget.DangerImportance)
	d.SetDismissText("Keep editing")
	d.Show()
}

// changed marks the settings dirty; they save after a short pause.
func (s *state) changed() {
	s.saver.changed()
}

// show_pane switches to the named pane. Choosing the pane already on screen
// does nothing: rebuilding it on every click made rapid clicks on a sidebar
// item, such as About, pile up work and lag the window.
func (s *state) show_pane(name string) {
	if name == s.pane && s.pane_scroll != nil {
		return
	}
	s.pane = name
	for n, item := range s.sidebar {
		item.SetCurrent(n == name)
	}
	s.pane_scroll = nil // a pane that is opened starts at the top
	s.rebuild_pane()
}

// rebuild_pane redraws the current pane after a structural change (an item
// added, removed or restored). Typing never rebuilds, so focus is kept.
// The scroll position is kept, so the pane does not jump to the top (#205).
func (s *state) rebuild_pane() {
	old_scope := s.pane_scope
	s.pane_scope = &w.ThemeScope{}
	// The header hooks reach the rows of the pane being replaced; the
	// builder registers those of the new one.
	s.cal_hooks = nil
	s.hook_hooks = nil
	content := s.build_in_pane(s.builders[s.pane])
	gate := w.NewRefreshGate(w.Inset(content, 16, 18, 20, 18))
	scroll := container.NewVScroll(gate)
	s.pane_gate = gate
	if old := s.pane_scroll; old != nil {
		offset := old.Offset
		scroll.Resize(old.Size())
		scroll.Offset = offset
	}
	s.pane_scroll = scroll
	s.pane_host.Objects = []fyne.CanvasObject{scroll}
	s.pane_host.Refresh()
	if old_scope != nil {
		old_scope.Release()
	}
}

// build_in_pane runs build with the current pane's theme scope collecting
// what it makes, for parts made after the pane, such as a row's editor on
// its first expand.
func (s *state) build_in_pane(build func() fyne.CanvasObject) fyne.CanvasObject {
	var out fyne.CanvasObject
	w.BuildIn(s.pane_scope, func() { out = build() })
	return out
}

// release_pane lets go of the current pane once the window has closed.
func (s *state) release_pane() {
	if s.pane_scope != nil {
		s.pane_scope.Release()
		s.pane_scope = nil
	}
}

// relayout lays the current pane out again after a child was hidden or shown,
// without building it anew.
func (s *state) relayout() {
	if s.pane_gate == nil || s.pane_scroll == nil {
		return
	}
	// The scroll's Refresh updates its bars and then refreshes its content,
	// which the gate keeps from reaching every widget.
	s.pane_gate.Light(s.pane_scroll.Refresh)
}

func (s *state) build_sidebar(indicator *w.SavedIndicator) fyne.CanvasObject {
	s.sidebar = map[string]*w.SidebarItem{}
	item := func(name, label string, icon theme.IconName) *w.SidebarItem {
		it := w.NewSidebarItem(label, icon, func() { s.show_pane(name) })
		s.sidebar[name] = it
		return it
	}
	adv := w.NewStyledText("Advanced", 11, theme.ColorFg3)
	adv.Upper = true
	adv.Bold = true
	top := w.NewVStack(2,
		item(pane_calendars, "Calendars", theme.IconCalendar),
		item(pane_alerts, "Alerts", theme.IconBell),
		item(pane_general, "General", theme.IconSliders),
		w.Inset(adv, 12, 10, 4, 10),
		item(pane_webhooks, "Webhooks", theme.IconWebhook),
	)
	bottom := w.NewVStack(6,
		w.Inset(item(pane_about, "About", theme.IconInfo), 0, 8, 0, 8),
		w.Inset(indicator, 0, 0, 8, 0),
	)
	body := container.NewBorder(w.Inset(top, 12, 8, 0, 8), bottom, nil, nil)
	panel := w.NewPanel(body, theme.ColorSurface2, 0, 0, 0)
	edge := &edge_line{}
	edge.ExtendBaseWidget(edge)
	return container.New(&fixed_width{width: sidebar_width}, container.NewStack(panel, edge))
}

// snapshot returns the settings to save: incomplete items (no URL yet) are
// left out so a half-typed calendar never blocks saving the rest.
func (s *state) snapshot() config.Settings {
	return complete_settings(s.cfg)
}

// complete_settings drops calendars and webhooks without a URL, fixing up
// webhook calendar references to match. A webhook scoped only to calendars
// that are left out is left out with them: saved with an empty list it
// would mean "all calendars" and send alerts from every other calendar
// while its own is still being typed in.
func complete_settings(in config.Settings) config.Settings {
	out := clone_settings(in)
	out.Calendars = nil
	new_index := map[int]int{} // 1-based old → 1-based new
	for i, c := range in.Calendars {
		if c.URL == "" {
			continue
		}
		out.Calendars = append(out.Calendars, c)
		new_index[i+1] = len(out.Calendars)
	}
	out.Webhooks = nil
	for _, wh := range in.Webhooks {
		if wh.URL == "" {
			continue
		}
		var cals []int
		for _, idx := range wh.Calendars {
			if n, ok := new_index[idx]; ok {
				cals = append(cals, n)
			}
		}
		if len(wh.Calendars) > 0 && len(cals) == 0 {
			continue
		}
		wh.Calendars = cals
		out.Webhooks = append(out.Webhooks, wh)
	}
	return out
}

// clone_settings deep-copies the parts of in that the settings window edits
// in place.
func clone_settings(in config.Settings) config.Settings {
	out := in
	out.Calendars = nil
	for _, c := range in.Calendars {
		c.ReminderMinutes = append([]int(nil), c.ReminderMinutes...)
		out.Calendars = append(out.Calendars, c)
	}
	out.Webhooks = nil
	for _, wh := range in.Webhooks {
		wh.Calendars = append([]int(nil), wh.Calendars...)
		wh.Headers = maps.Clone(wh.Headers)
		out.Webhooks = append(out.Webhooks, wh)
	}
	return out
}

// ---- autosave --------------------------------------------------------------

// saver debounces changes and runs on_save off the UI goroutine, one save at
// a time, reporting the outcome on the indicator.
type saver struct {
	on_save   OnSaveFunc
	indicator *w.SavedIndicator
	snapshot  func() config.Settings

	// gen is bumped on every change; a debounce only saves if still current.
	// The debounce timer reads it off the Fyne goroutine, so that a timer
	// overtaken by a later keystroke does not wake the UI for nothing.
	gen     atomic.Int64
	pending bool
	// blocked is the problem that stopped the latest changes being saved
	// because they are invalid; empty when they were valid.
	blocked string
	seq     int // numbers each save in the order it was made (Fyne goroutine)
	// last is the newest settings handed to on_save, or what the window
	// opened with; nil when unknown or when that save failed. A change that
	// leaves the settings as they are (a chip tapped twice, text typed and
	// deleted, an edit to an item not yet complete) is not written again.
	last *config.Settings
	// reporting counts saves handed out that have not yet reported back on
	// the Fyne goroutine.
	reporting int

	inflight sync.WaitGroup // saves handed to run_async whose on_save has not returned
	save_mu  sync.Mutex     // serialises on_save calls
	written  int            // seq of the newest save handed to on_save; guarded by save_mu
}

func new_saver(on_save OnSaveFunc, indicator *w.SavedIndicator, snapshot func() config.Settings) *saver {
	return &saver{on_save: on_save, indicator: indicator, snapshot: snapshot}
}

// changed must be called on the Fyne goroutine.
func (sv *saver) changed() {
	sv.pending = true
	gen := sv.gen.Add(1)
	sv.indicator.SetState(w.Saving, "")
	on_ui := run_on_ui // read on the UI goroutine, not from the timer
	after(autosave_delay, func() {
		if gen != sv.gen.Load() {
			return // a later change has its own timer
		}
		on_ui(func() {
			if gen == sv.gen.Load() {
				sv.save_now()
			}
		})
	})
}

// save_now must be called on the Fyne goroutine.
func (sv *saver) save_now() {
	if !sv.pending {
		return
	}
	sv.pending = false
	cfg := sv.snapshot()
	if errs := config.Validate(cfg); len(errs) > 0 {
		sv.blocked = friendly_error(errs[0])
		sv.indicator.SetState(w.SaveFailed, sv.blocked)
		return
	}
	sv.blocked = ""
	if sv.last != nil && reflect.DeepEqual(cfg, *sv.last) {
		// Nothing to write. A save still running reports its own outcome.
		if sv.reporting == 0 {
			sv.indicator.SetState(w.Saved, "")
		}
		return
	}
	sv.last = &cfg
	sv.seq++
	seq := sv.seq
	on_ui := run_on_ui // read on the UI goroutine, not from the save goroutine
	sv.inflight.Add(1)
	sv.reporting++
	run_async(func() {
		// Go mutexes are not FIFO: when saves queue behind a slow one they
		// can take the lock in any order, so drop any save older than the
		// one already written rather than overwrite newer settings.
		sv.save_mu.Lock()
		if seq < sv.written {
			sv.save_mu.Unlock()
			sv.inflight.Done()
			on_ui(func() { sv.reporting-- })
			return // the newer save reports the outcome
		}
		sv.written = seq
		err := sv.on_save(cfg)
		sv.save_mu.Unlock()
		sv.inflight.Done()
		on_ui(func() {
			sv.reporting--
			if err != nil && seq == sv.seq {
				sv.last = nil // not written: the next change tries again
			}
			if sv.pending {
				return // a newer change is on its way
			}
			if sv.blocked != "" {
				// Changes made since this save started cannot be saved;
				// "Saved" would hide the message that says why.
				return
			}
			if err != nil {
				sv.indicator.SetState(w.SaveFailed, friendly_error(err))
				return
			}
			sv.indicator.SetState(w.Saved, "")
		})
	})
}

// flush saves straight away if anything is waiting (on window close).
func (sv *saver) flush() {
	sv.gen.Add(1) // a debounce still in flight has nothing left to do
	sv.save_now()
}

// wait blocks until every save handed out so far has returned from on_save.
func (sv *saver) wait() {
	sv.inflight.Wait()
}

// friendly_error shortens an error for the sidebar.
func friendly_error(err error) string {
	var joined interface{ Unwrap() []error }
	if errors.As(err, &joined) {
		if list := joined.Unwrap(); len(list) > 0 {
			err = list[0]
		}
	}
	msg := err.Error()
	if msg == "at least one calendar URL is required" {
		return "Add a calendar to save"
	}
	return "Couldn't save: " + msg
}

// ---- layout bits -----------------------------------------------------------

type fixed_width struct{ width float32 }

func (f *fixed_width) MinSize(objs []fyne.CanvasObject) fyne.Size {
	h := float32(0)
	for _, o := range objs {
		if o.MinSize().Height > h {
			h = o.MinSize().Height
		}
	}
	return fyne.NewSize(f.width, h)
}

func (f *fixed_width) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(fyne.NewSize(f.width, size.Height))
	}
}

// edge_line draws the sidebar's right border.
type edge_line struct {
	w.Divider
}

func (e *edge_line) CreateRenderer() fyne.WidgetRenderer {
	line := canvas.NewRectangle(color.Transparent)
	return &edge_renderer{line: line, owner: e}
}

type edge_renderer struct {
	line  *canvas.Rectangle
	owner *edge_line
}

func (r *edge_renderer) Destroy()                     {}
func (r *edge_renderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.line} }
func (r *edge_renderer) MinSize() fyne.Size           { return fyne.NewSize(1, 0) }
func (r *edge_renderer) Layout(s fyne.Size) {
	r.line.Move(fyne.NewPos(s.Width-1, 0))
	r.line.Resize(fyne.NewSize(1, s.Height))
}
func (r *edge_renderer) Refresh() {
	r.line.FillColor = theme.Color(theme.ColorLine)
	r.line.Refresh()
}
