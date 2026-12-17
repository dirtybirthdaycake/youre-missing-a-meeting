// Package popover is the small panel that opens from the tray icon (design
// language section 7): the next meeting, the rest of today, pause and
// per-calendar mute.
package popover

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image/color"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// Width is the popover's fixed width in device-independent pixels.
const Width float32 = 360

// MaxHeight caps the popover; the agenda scrolls beyond it.
const MaxHeight float32 = 560

// inner_width is the width inside the 16 px side gutters.
const inner_width = Width - 28

const prefs_later_open = "popover.later_open"

// Source is the part of the engine the popover reads and controls.
type Source interface {
	UpcomingMeetings() []calendar.Meeting
	Status() (engine.Status, error)
	// PausedUntil is the zero time when alerts are on, or
	// engine.PausedIndefinitely when paused until resumed.
	PausedUntil() time.Time
	PauseUntil(t time.Time)
	Resume()
	Snooze(key string, d time.Duration)
	Refresh() <-chan struct{}
	CalendarMuted(cal_idx int) bool
}

// Options wires the popover to the rest of the app.
type Options struct {
	Source     Source
	Calendars  func() []config.CalendarConfig
	OnSettings func()
	OnOpenURL  func(url string)
	// OnMute mutes or unmutes a calendar (0-indexed) and persists it.
	OnMute func(cal_idx int, muted bool)
	// RunOnUI runs f on the Fyne goroutine; nil means fyne.Do.
	RunOnUI func(f func())
	// UpdateVersion returns a newer release tag, or "" when up to date.
	UpdateVersion func() string
	// UpdateReady reports whether that release is downloaded and waiting
	// to be installed; nil means it is not.
	UpdateReady func() bool
	OnUpdate    func()
	// UpdatedVersion returns the version the app was just updated to, while
	// the user has not yet acknowledged it, or "". nil means none.
	UpdatedVersion func() string
	// OnUpdatedNotice handles a click on the "Updated to" notice.
	OnUpdatedNotice func()
	Prefs           fyne.Preferences // may be nil
	Now             func() time.Time // nil means time.Now
	// OnLayout is called after the content changes height, so the window
	// can be resized to Height.
	OnLayout func()
}

// pause_choice is the duration chip last picked while paused.
type pause_choice int

const (
	pause_30m pause_choice = iota
	pause_1h
	pause_today
	pause_forever
)

// Popover owns the panel's widgets. All methods must run on the Fyne
// goroutine.
type Popover struct {
	opts Options
	root *fyne.Container

	refresh_btn *w.IconButton
	count       *w.Text
	count_sub   *w.Text
	hero_panel  *w.Panel

	toast       string
	toast_until time.Time
	choice      pause_choice
	later_open  bool
	snooze_mins int
	hero_key    string
	// fetching is set while a Refresh the user asked for is running;
	// engine_fetching follows the engine's own scheduled fetches.
	fetching        bool
	engine_fetching bool
	// paused_drawn is whether the panel was last built as paused, so Tick
	// notices a timed pause running out.
	paused_drawn bool
	// pause_switch is kept across rebuilds, so a tap on it slides the knob
	// instead of swapping in a new switch already in the new state.
	pause_switch *w.Switch
	// last_sig is the signature of what the panel last showed; see
	// UpdateIfChanged.
	last_sig string
	// rebuilds counts full rebuilds, for the redraw regression tests.
	rebuilds int
	// later_open_pref stores later_open; nil when there are no Prefs.
	later_open_pref *prefs_writer
}

// New builds the popover.
func New(opts Options) *Popover {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.RunOnUI == nil {
		opts.RunOnUI = fyne.Do
	}
	p := &Popover{opts: opts, choice: pause_1h, later_open: true}
	if opts.Prefs != nil {
		p.later_open = opts.Prefs.BoolWithFallback(prefs_later_open, true)
		p.later_open_pref = &prefs_writer{prefs: opts.Prefs, key: prefs_later_open}
	}
	p.root = w.NewVStack(0)
	p.Update()
	return p
}

// Content is the popover's root object, to set as the window content.
func (p *Popover) Content() fyne.CanvasObject {
	return p.root
}

// Height is the window height the current content needs.
func (p *Popover) Height() float32 {
	h := p.root.MinSize().Height
	if h > MaxHeight {
		return MaxHeight
	}
	return h
}

// Tick updates the countdown and the busy refresh icon. Call it every second
// while the popover is visible.
func (p *Popover) Tick() {
	now := p.opts.Now()
	all := p.opts.Source.UpcomingMeetings()
	a := build_agenda(all, now)
	key := ""
	if a.hero != nil {
		key = a.hero.Key()
	}
	st, _ := p.opts.Source.Status()
	engine_fetching := st == engine.StatusFetching
	done_fetching := p.engine_fetching && !engine_fetching
	p.engine_fetching = engine_fetching
	if key != p.hero_key || p.paused() != p.paused_drawn || (p.toast != "" && now.After(p.toast_until)) {
		p.Update()
		return
	}
	if done_fetching {
		// Most fetches bring nothing new; rebuilding after each one would
		// redraw an open panel every check interval for nothing.
		p.UpdateIfChanged()
	}
	if a.hero != nil && p.count != nil {
		big, sub := countdown(*a.hero, now)
		p.count.SetText(big)
		p.count_sub.SetText(sub)
		p.style_hero(*a.hero, now)
	}
	if p.refresh_btn != nil {
		p.refresh_btn.SetBusy(p.fetching || engine_fetching)
	}
}

func (p *Popover) layout_changed() {
	if p.opts.OnLayout != nil {
		p.opts.OnLayout()
	}
}

func (p *Popover) calendars() []config.CalendarConfig {
	if p.opts.Calendars == nil {
		return nil
	}
	return p.opts.Calendars()
}

func (p *Popover) paused() bool {
	return !p.opts.Source.PausedUntil().IsZero()
}

func (p *Popover) style_hero(m calendar.Meeting, now time.Time) {
	urgent := imminent(m, p.calendars(), now) && !p.paused()
	if urgent {
		p.hero_panel.SetFill(theme.ColorAlertSoft)
		p.count.SetToken(theme.ColorAlert)
		return
	}
	p.hero_panel.SetFill(theme.ColorSurface2)
	p.count.SetToken(theme.ColorFg)
}

// signature is a digest of everything Update draws, other than the countdown
// and hero styling that Tick keeps current.
//
// The clock enters only through what it changes on screen: which meetings
// are shown (one that ends drops out of the agenda) and the day ("tomorrow",
// "for the rest of today"). Hashing the clock itself, even by the minute,
// rebuilt the whole panel once a minute while nothing visible had changed,
// which costs a full layout and resets hover state (#183, #205).
func (p *Popover) signature() string {
	now := p.opts.Now()
	all := p.opts.Source.UpcomingMeetings()
	h := sha256.New()
	y, mo, d := now.Date()
	fmt.Fprintf(h, "%d-%d-%d|", y, mo, d)
	a := build_agenda(all, now)
	if a.hero != nil {
		fmt.Fprintf(h, "hero:%s|", a.hero.Key())
	}
	for _, m := range a.later {
		fmt.Fprintf(h, "later:%s|", m.Key())
	}
	if a.next_day != nil {
		fmt.Fprintf(h, "next:%s|", a.next_day.Key())
	}
	for _, m := range all {
		fmt.Fprintf(h, "%+v|", m)
	}
	// A fetch starting or ending draws nothing but the refresh icon, which
	// SetBusy keeps current; only a failure's message is part of the panel.
	fmt.Fprintf(h, "%s|%v|", p.fetch_failure(), p.opts.Source.PausedUntil().UnixNano())
	if p.opts.UpdateVersion != nil {
		fmt.Fprintf(h, "%s|", p.opts.UpdateVersion())
	}
	if p.opts.UpdateReady != nil {
		fmt.Fprintf(h, "%v|", p.opts.UpdateReady())
	}
	if p.opts.UpdatedVersion != nil {
		fmt.Fprintf(h, "updated:%s|", p.opts.UpdatedVersion())
	}
	for i, c := range p.calendars() {
		fmt.Fprintf(h, "%s|%v|", c.Name, p.opts.Source.CalendarMuted(i))
	}
	fmt.Fprintf(h, "%s|%v|%d|%d", p.toast, p.later_open, p.choice, p.snooze_mins)
	return hex.EncodeToString(h.Sum(nil))
}

// fetch_failure is the message shown when the last fetch failed, or "".
func (p *Popover) fetch_failure() string {
	st, err := p.opts.Source.Status()
	if st == engine.StatusFetchFail && err != nil {
		return "Couldn't refresh " + err.Error()
	}
	return ""
}

// UpdateIfChanged is Update for the periodic refresh: it leaves the panel
// alone when nothing it shows has changed, so hover state is not reset and a
// click at that instant is not dropped (#205).
func (p *Popover) UpdateIfChanged() {
	if p.signature() == p.last_sig {
		return
	}
	p.Update()
}

// drawn_in_place runs change, which alters the panel without a rebuild (a
// section folded, a calendar muted), and takes the new state as drawn.
// Without this the next UpdateIfChanged would see a changed signature and
// rebuild a panel that already shows it, resetting hover state. Anything
// that was already waiting to be drawn stays waiting.
func (p *Popover) drawn_in_place(change func()) {
	up_to_date := p.signature() == p.last_sig
	change()
	if up_to_date {
		p.last_sig = p.signature()
	}
}

// Update rebuilds the whole panel from the engine's current state.
func (p *Popover) Update() {
	p.rebuilds++
	p.last_sig = p.signature()
	now := p.opts.Now()
	all := p.opts.Source.UpcomingMeetings()
	a := build_agenda(all, now)
	cals := p.calendars()

	if p.toast != "" && now.After(p.toast_until) {
		p.toast = ""
	}
	p.hero_key = ""
	if a.hero != nil {
		p.hero_key = a.hero.Key()
	}
	p.paused_drawn = p.paused()
	// A fetch may have started or ended while the panel was hidden.
	st, _ := p.opts.Source.Status()
	p.engine_fetching = st == engine.StatusFetching

	parts := []fyne.CanvasObject{
		w.Inset(p.build_header(), 12, 12, 8, 16),
	}
	if banner := p.build_paused_banner(now); banner != nil {
		parts = append(parts, w.Inset(banner, 0, 12, 8, 12))
	}
	parts = append(parts, w.Inset(p.build_hero(a, all, cals, now), 0, 12, 0, 12))
	if len(a.later) > 0 {
		parts = append(parts, p.build_later(a.later, cals))
	} else {
		parts = append(parts, w.Inset(canvas.NewRectangle(color.Transparent), 6, 0, 0, 0))
	}
	if status := p.build_status(); status != nil {
		parts = append(parts, w.Inset(status, 2, 16, 4, 16))
	}
	parts = append(parts, w.NewDivider(), w.Inset(p.build_footer(cals), 10, 12, 12, 16))

	p.root.Objects = parts
	p.root.Refresh()
	p.layout_changed()
}

func (p *Popover) build_header() fyne.CanvasObject {
	title := w.NewStyledText("Up next", theme.TextTitle, theme.ColorFg)
	title.Bold = true
	p.refresh_btn = w.NewIconButton(theme.IconRefresh, nil)
	p.refresh_btn.SetBusy(p.fetching || p.engine_fetching)
	p.refresh_btn.OnTapped = p.refresh
	gear := w.NewIconButton(theme.IconGear, func() {
		if p.opts.OnSettings != nil {
			p.opts.OnSettings()
		}
	})
	return w.NewHStack(8, w.Grow(title), p.refresh_btn, gear)
}

// refresh fetches every calendar now and redraws once the fetch is done.
func (p *Popover) refresh() {
	if p.fetching {
		return
	}
	p.fetching = true
	p.refresh_btn.SetBusy(true)
	done := p.opts.Source.Refresh()
	go func() {
		<-done
		p.opts.RunOnUI(func() {
			p.fetching = false
			p.UpdateIfChanged()
			p.refresh_btn.SetBusy(p.engine_fetching)
		})
	}()
}

func (p *Popover) build_paused_banner(now time.Time) fyne.CanvasObject {
	until := p.opts.Source.PausedUntil()
	if until.IsZero() {
		return nil
	}
	forever := until.Equal(engine.PausedIndefinitely)
	bell := canvas.NewImageFromResource(theme.Icon(theme.IconBell, theme.ColorFg2))
	bell.SetMinSize(fyne.NewSize(14, 14))
	text := w.NewStyledText(pause_text(until, forever, now), theme.TextSmall, theme.ColorFg2)
	text.Ellipsis = true
	row := w.NewHStack(8, bell, w.Grow(text))
	return w.NewPanel(row, theme.ColorSurface3, theme.RadiusControl, 12, 8)
}

func (p *Popover) build_hero(a agenda, all []calendar.Meeting, cals []config.CalendarConfig, now time.Time) fyne.CanvasObject {
	if a.hero == nil {
		p.count = nil
		title := w.NewStyledText("No more meetings today", theme.TextTitle, theme.ColorFg)
		title.Bold = true
		rows := []fyne.CanvasObject{title}
		if a.next_day != nil {
			next := w.NewStyledText("Next: "+next_day_label(*a.next_day, now)+" · "+a.next_day.Summary, theme.TextSmall, theme.ColorFg2)
			next.Ellipsis = true
			rows = append(rows, next)
		}
		p.hero_panel = w.NewPanel(w.NewVStack(6, rows...), theme.ColorSurface2, theme.RadiusCard, 14, 14)
		return p.hero_panel
	}
	m := *a.hero

	big, sub := countdown(m, now)
	p.count = w.NewStyledText(big, theme.TextCount, theme.ColorFg)
	p.count.Mono = true
	p.count_sub = w.NewStyledText(sub, theme.TextSmall, theme.ColorFg3)
	top := w.NewHStack(8, p.count, p.count_sub)

	title := w.NewStyledText(m.Summary, theme.TextTitle, theme.ColorFg)
	title.Bold = true
	title.Ellipsis = true

	meta, conflict := meta_line(m, all, cals)
	meta_text := w.NewStyledText(meta, theme.TextSmall, theme.ColorFg2)
	meta_items := []fyne.CanvasObject{meta_text}
	if conflict != "" {
		c := w.NewStyledText("· "+conflict, theme.TextSmall, theme.ColorAlert)
		c.Ellipsis = true
		meta_items = append(meta_items, w.Grow(c))
	} else {
		meta_text.Ellipsis = true
		meta_items[0] = w.Grow(meta_text)
	}
	meta_row := w.NewHStack(4, meta_items...)

	var join fyne.CanvasObject
	if m.JoinURL != "" {
		join_url := m.JoinURL
		join = w.NewIconTextButton(join_label(join_url), theme.IconVideo, w.ButtonPrimary, func() {
			if p.opts.OnOpenURL != nil {
				p.opts.OnOpenURL(join_url)
			}
		})
	}
	key := m.Key()
	chip_for := func(mins int) *w.Chip {
		c := w.NewChip(strconv.Itoa(mins)+"m", nil)
		c.Selected = p.snooze_mins == mins && p.toast != ""
		c.OnTapped = func() {
			p.opts.Source.Snooze(key, time.Duration(mins)*time.Minute)
			p.snooze_mins = mins
			p.toast = snooze_text(mins)
			p.toast_until = p.opts.Now().Add(8 * time.Second)
			p.Update()
		}
		return c
	}
	label := w.NewStyledText("Remind me in", theme.TextCaption, theme.ColorFg3)
	actions := new_actions_row(join, label, chip_for(5), chip_for(10), chip_for(30))

	rows := []fyne.CanvasObject{top, title, meta_row, actions}
	if p.toast != "" {
		toast := w.NewStyledText(p.toast, theme.TextCaption, theme.ColorFg2)
		toast.Ellipsis = true
		rows = append(rows, toast)
	}
	p.hero_panel = w.NewPanel(w.NewVStack(10, rows...), theme.ColorSurface2, theme.RadiusCard, 14, 14)
	p.style_hero(m, now)
	return p.hero_panel
}

func next_day_label(m calendar.Meeting, now time.Time) string {
	tomorrow := engine.EndOfDay(now)
	if m.Start.Before(engine.EndOfDay(tomorrow)) {
		return "tomorrow " + clock(m.Start)
	}
	return m.Start.Format("Mon 2 Jan") + " " + clock(m.Start)
}

func (p *Popover) build_later(later []calendar.Meeting, cals []config.CalendarConfig) fyne.CanvasObject {
	list := w.NewVStack(0)
	for _, m := range later {
		list.Add(p.agenda_row(m, cals))
	}
	toggle := w.NewSectionToggle("Later today", p.later_open, nil)
	toggle.SetCount(strconv.Itoa(len(later)))
	inset_list := w.Inset(list, 0, 8, 4, 8)
	if !p.later_open {
		inset_list.Hide()
	}
	toggle.OnToggle = func(open bool) {
		p.drawn_in_place(func() { p.later_open = open })
		if p.later_open_pref != nil {
			p.later_open_pref.set(open)
		}
		if open {
			inset_list.Show()
		} else {
			inset_list.Hide()
		}
		p.root.Refresh()
		p.layout_changed()
	}
	return w.NewVStack(0, w.Inset(toggle, 12, 16, 6, 16), inset_list)
}

func (p *Popover) agenda_row(m calendar.Meeting, cals []config.CalendarConfig) fyne.CanvasObject {
	when := clock(m.Start)
	if m.IsAllDay {
		when = "All day"
	}
	var on_join func()
	if m.JoinURL != "" {
		u := m.JoinURL
		on_join = func() {
			if p.opts.OnOpenURL != nil {
				p.opts.OnOpenURL(u)
			}
		}
	}
	return new_agenda_row(when, m.Summary, calendar_name(cals, m.CalendarIdx), on_join)
}

func (p *Popover) build_status() fyne.CanvasObject {
	var items []fyne.CanvasObject
	if msg := p.fetch_failure(); msg != "" {
		t := w.NewStyledText(msg, theme.TextCaption, theme.ColorAlert)
		t.Ellipsis = true
		items = append(items, t)
	}
	if p.opts.UpdatedVersion != nil {
		if v := p.opts.UpdatedVersion(); v != "" {
			items = append(items, w.NewButton("Updated to "+v+". See what's new", w.ButtonLink, func() {
				if p.opts.OnUpdatedNotice != nil {
					p.opts.OnUpdatedNotice()
				}
			}))
		}
	}
	if p.opts.UpdateVersion != nil {
		if v := p.opts.UpdateVersion(); v != "" {
			label := "Update available: " + v
			if p.opts.UpdateReady != nil && p.opts.UpdateReady() {
				label = "Update ready to install: " + v
			}
			items = append(items, w.NewButton(label, w.ButtonLink, func() {
				if p.opts.OnUpdate != nil {
					p.opts.OnUpdate()
				}
			}))
		}
	}
	if len(items) == 0 {
		return nil
	}
	return w.NewVStack(4, items...)
}

func (p *Popover) build_footer(cals []config.CalendarConfig) fyne.CanvasObject {
	paused := p.paused()
	if p.pause_switch == nil {
		p.pause_switch = w.NewSwitch(paused, func(on bool) {
			if on {
				p.apply_pause(p.choice)
			} else {
				p.opts.Source.Resume()
			}
			p.Update()
		})
		p.pause_switch.Alert = true
	}
	sw := p.pause_switch
	sw.SetOn(paused)
	title := w.NewText("Pause alerts")
	sub := w.NewStyledText("Desktop and webhooks", theme.TextCaption, theme.ColorFg3)
	pause_row := w.NewHStack(10, w.Grow(w.NewVStack(0, title, sub)), sw)

	rows := []fyne.CanvasObject{pause_row}
	if paused {
		labels := []struct {
			c     pause_choice
			label string
		}{{pause_30m, "30m"}, {pause_1h, "1h"}, {pause_today, "Rest of today"}, {pause_forever, "Until resumed"}}
		var chips []fyne.CanvasObject
		for _, l := range labels {
			choice := l.c
			chip := w.NewChip(l.label, func() {
				p.choice = choice
				p.apply_pause(choice)
				p.Update()
			})
			chip.Selected = p.choice == choice
			chips = append(chips, chip)
		}
		rows = append(rows, w.NewFlow(6, inner_width, chips...))
	}
	if len(cals) > 0 {
		var pills []fyne.CanvasObject
		for i := range cals {
			idx := i
			pills = append(pills, w.NewCalendarPill(calendar_name(cals, i), !p.opts.Source.CalendarMuted(i), func(active bool) {
				if p.opts.OnMute != nil {
					p.drawn_in_place(func() { p.opts.OnMute(idx, !active) })
				}
			}))
		}
		rows = append(rows, w.NewFlow(6, inner_width, pills...))
	}
	return w.NewVStack(10, rows...)
}

func (p *Popover) apply_pause(c pause_choice) {
	now := p.opts.Now()
	switch c {
	case pause_30m:
		p.opts.Source.PauseUntil(now.Add(30 * time.Minute))
	case pause_1h:
		p.opts.Source.PauseUntil(now.Add(time.Hour))
	case pause_today:
		p.opts.Source.PauseUntil(engine.EndOfDay(now))
	default:
		p.opts.Source.PauseUntil(engine.PausedIndefinitely)
	}
}

// ---- actions row ---------------------------------------------------------

// actions_layout puts the join button on the left and the snooze chips on
// the right, dropping the "Remind me in" caption when it does not fit.
type actions_layout struct {
	join  fyne.CanvasObject // may be nil
	label fyne.CanvasObject
	chips []fyne.CanvasObject
}

const actions_gap = 6

func (l *actions_layout) chips_width() float32 {
	cw := float32(0)
	for _, c := range l.chips {
		cw += c.MinSize().Width
	}
	return cw + actions_gap*float32(len(l.chips)-1)
}

func (l *actions_layout) MinSize([]fyne.CanvasObject) fyne.Size {
	width := l.chips_width()
	height := float32(theme.HeightChip)
	if l.join != nil {
		width += l.join.MinSize().Width + actions_gap
		height = l.join.MinSize().Height
	}
	return fyne.NewSize(width, height)
}

func (l *actions_layout) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	x := size.Width
	for i := len(l.chips) - 1; i >= 0; i-- {
		m := l.chips[i].MinSize()
		x -= m.Width
		l.chips[i].Resize(m)
		l.chips[i].Move(fyne.NewPos(x, (size.Height-m.Height)/2))
		x -= actions_gap
	}
	left := float32(0)
	if l.join != nil {
		m := l.join.MinSize()
		l.join.Resize(m)
		l.join.Move(fyne.NewPos(0, (size.Height-m.Height)/2))
		left = m.Width + actions_gap
	}
	lm := l.label.MinSize()
	if x-lm.Width >= left+4 {
		l.label.Show()
		l.label.Resize(lm)
		l.label.Move(fyne.NewPos(x-lm.Width-2, (size.Height-lm.Height)/2))
	} else {
		l.label.Hide()
	}
}

func new_actions_row(join, label fyne.CanvasObject, chips ...fyne.CanvasObject) fyne.CanvasObject {
	l := &actions_layout{join: join, label: label, chips: chips}
	objs := append([]fyne.CanvasObject{label}, chips...)
	if join != nil {
		objs = append(objs, join)
	}
	return &fyne.Container{Layout: l, Objects: objs}
}
