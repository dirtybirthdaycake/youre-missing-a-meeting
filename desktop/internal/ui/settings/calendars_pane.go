package settings

import (
	"context"
	"fmt"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// change_alerts_label and change_alerts_caption name the per-calendar change
// alerts switch, matching "Change alerts" in the Alerts pane. They are kept
// short enough to fit left of the switch at the default window width.
const (
	change_alerts_label   = "Change alerts"
	change_alerts_caption = "Added, moved or cancelled meetings"
)

// preset_reminders are the reminder chips every calendar shows.
var preset_reminders = []int{0, 1, 5, 10, 15, 30}

func (s *state) build_calendars_pane() fyne.CanvasObject {
	add := w.NewButton("+ Add", w.ButtonSecondary, func() {
		s.cfg.Calendars = append(s.cfg.Calendars, config.CalendarConfig{ReminderMinutes: []int{5}})
		s.open_cals[len(s.cfg.Calendars)-1] = true
		s.rebuild_pane()
	})
	parts := []fyne.CanvasObject{pane_header("Calendars", add)}
	if bar := s.undo_bar(); bar != nil {
		parts = append(parts, bar)
	}
	if len(s.cfg.Calendars) == 0 {
		parts = append(parts, w.NewParagraph("Add an iCal or WebCal link to start getting reminders."))
		return w.NewVStack(14, parts...)
	}
	var rows []fyne.CanvasObject
	for i := range s.cfg.Calendars {
		rows = append(rows, s.calendar_row(i))
	}
	parts = append(parts, w.NewListGroup(rows...))
	return w.NewVStack(14, parts...)
}

func (s *state) calendar_title(i int) string {
	if s.cfg.Calendars[i].Name != "" {
		return s.cfg.Calendars[i].Name
	}
	if s.cfg.Calendars[i].URL == "" {
		return "New calendar"
	}
	return fmt.Sprintf("Calendar %d", i+1)
}

func (s *state) calendar_muted(i int) bool {
	return s.extras.IsMuted != nil && s.cfg.Calendars[i].URL != "" && s.extras.IsMuted(s.cfg.Calendars[i].URL)
}

func (s *state) calendar_subtitle(i int) string {
	c := s.cfg.Calendars[i]
	if c.URL == "" {
		return "Paste a feed link to finish"
	}
	if s.calendar_muted(i) {
		return "Muted · " + short_url(c.URL)
	}
	return short_url(c.URL) + " · " + reminder_summary(c.ReminderMinutes)
}

func (s *state) calendar_row(i int) fyne.CanvasObject {
	dot := w.NewDot(!s.calendar_muted(i), 10)
	// The editor is built when the row is first opened: most rows stay
	// closed, and an editor is a dozen fields (#202).
	row := w.NewLazyExpandableRow(s.calendar_title(i), s.calendar_subtitle(i), dot, func() fyne.CanvasObject {
		return s.calendar_editor(i)
	})
	row.Open = s.open_cals[i]
	row.OnToggle = func(open bool) {
		s.open_cals[i] = open
		s.relayout()
	}
	// The header follows edits without rebuilding the pane.
	refresh_header := func() {
		row.Title.SetText(s.calendar_title(i))
		row.Subtitle.SetText(s.calendar_subtitle(i))
	}
	s.cal_header_hooks(i, refresh_header)
	return row
}

// cal_hooks lets editors refresh their row header; keyed by calendar index.
func (s *state) cal_header_hooks(i int, f func()) {
	if s.cal_hooks == nil {
		s.cal_hooks = map[int]func(){}
	}
	s.cal_hooks[i] = f
}

func (s *state) cal_changed(i int) {
	if f := s.cal_hooks[i]; f != nil {
		f()
	}
	s.changed()
}

func (s *state) calendar_editor(i int) fyne.CanvasObject {
	cal := &s.cfg.Calendars[i]

	url_entry := new_entry(cal.URL, "https://… or webcal://…", true, nil)
	url_field := new_field("Feed URL", mono(url_entry))
	check_url := func() { url_field.set_error(calendar_url_message(*cal)) }
	url_entry.OnChanged = func(v string) {
		cal.URL = strings.TrimSpace(v)
		check_url()
		s.cal_changed(i)
	}
	if cal.URL != "" {
		check_url()
	}

	name_entry := new_entry(cal.Name, "Work", false, func(v string) {
		cal.Name = strings.TrimSpace(v)
		s.cal_changed(i)
	})
	name_field := new_field("Name", name_entry)

	reminders := new_field("Remind me before", s.reminder_chips(i))

	skip_free := switch_row("Skip meetings marked Free", cal.SkipFree, func(v bool) {
		cal.SkipFree = v
		s.changed()
	})
	skip_all_day := switch_row("Skip all-day events", cal.SkipAllDay, func(v bool) {
		cal.SkipAllDay = v
		s.changed()
	})
	unaccepted := switch_row("Remind me about invitations I haven't accepted", !cal.OnlyAccepted, func(v bool) {
		cal.OnlyAccepted = !v
		s.changed()
	})
	my_email := s.my_email_field(i)
	change_alerts := captioned_switch_row(change_alerts_label, change_alerts_caption, !cal.NoChangeAlerts, func(v bool) {
		cal.NoChangeAlerts = !v
		s.changed()
	})
	free_busy := s.free_busy_section(i)

	bearer := new_password(cal.BearerToken, "Bearer token", func(v string) {
		cal.BearerToken = strings.TrimSpace(v)
		check_url()
		s.changed()
	})
	user := new_entry(cal.Username, "Username", false, func(v string) {
		cal.Username = strings.TrimSpace(v)
		check_url()
		s.changed()
	})
	pass := new_password(cal.Password, "Password", func(v string) {
		cal.Password = v
		check_url()
		s.changed()
	})
	signin := new_field("Sign-in (optional)", w.NewVStack(8, bearer, w.NewHStack(10, w.Grow(user), w.Grow(pass))))

	result := w.NewStyledText("", theme.TextCaption, theme.ColorOk)
	result.Ellipsis = true
	test_btn := w.NewButton("Test feed", w.ButtonSecondary, nil)
	test_btn.OnTapped = func() { test_feed(*cal, config.ResolveLocation(s.cfg.Timezone), result) }
	remove := w.NewButton("Remove", w.ButtonDanger, func() { s.remove_calendar(i) })
	footer := w.NewHStack(8, test_btn, w.Grow(result), remove)

	return w.Inset(w.NewVStack(12,
		url_field.box, name_field.box, reminders.box,
		skip_free, skip_all_day, unaccepted, my_email, change_alerts, free_busy, signin.box, footer,
	), 4, 12, 14, 12)
}

// my_email_field is the address whose answers to invitations count. Left
// blank, the feed's own address is used, which Google's primary calendar
// feeds carry.
func (s *state) my_email_field(i int) fyne.CanvasObject {
	cal := &s.cfg.Calendars[i]
	email := new_entry(cal.MyEmail, "you@example.com", false, func(v string) {
		cal.MyEmail = strings.TrimSpace(v)
		s.changed()
	})
	hint := w.NewStyledText("Whose replies count. Blank uses the address the feed is named after", theme.TextCaption, theme.ColorFg3)
	hint.Ellipsis = true
	return new_field("My email", w.NewVStack(5, email, hint)).box
}

// reminder_chips shows the preset minutes plus any custom ones, and a chip
// input for adding more. The last selected chip cannot be turned off, since
// a calendar needs at least one reminder.
func (s *state) reminder_chips(i int) fyne.CanvasObject {
	cal := &s.cfg.Calendars[i]
	values := append([]int(nil), preset_reminders...)
	for _, m := range cal.ReminderMinutes {
		if !contains(values, m) {
			values = append(values, m)
		}
	}
	sort.Ints(values)

	flow := w.NewFlow(6, 270)
	new_chip := func(m int) *w.Chip {
		var chip *w.Chip
		chip = w.NewToggleChip(fmt.Sprintf("%dm", m), contains(cal.ReminderMinutes, m), func(on bool) {
			if on {
				cal.ReminderMinutes = sorted_desc(append(cal.ReminderMinutes, m))
			} else if len(cal.ReminderMinutes) > 1 {
				cal.ReminderMinutes = without(cal.ReminderMinutes, m)
			} else {
				chip.SetSelected(true)
				return
			}
			s.cal_changed(i)
		})
		return chip
	}
	for _, m := range values {
		flow.Add(new_chip(m))
	}
	// A custom value gets its chip put into the row in place. The pane is
	// not rebuilt for it, so the "+ min" box keeps the focus for the next
	// value (#205).
	flow.Add(w.NewChipEntry("+ min", func(m int) {
		at := sort.SearchInts(values, m)
		if at == len(values) || values[at] != m {
			values = append(values[:at], append([]int{m}, values[at:]...)...)
			objs := append([]fyne.CanvasObject(nil), flow.Objects[:at]...)
			objs = append(objs, new_chip(m))
			flow.Objects = append(objs, flow.Objects[at:]...)
		}
		chip := flow.Objects[at].(*w.Chip)
		if !chip.Selected {
			chip.SetSelected(true)
			cal.ReminderMinutes = sorted_desc(append(cal.ReminderMinutes, m))
			s.cal_changed(i)
		}
		// The row of chips is laid out here: when the new chip fits on a
		// row that is already there, nothing above changes size, and the
		// pane's relayout would leave the chip where it was made.
		w.Reflow(flow)
		s.relayout()
	}))
	return flow
}

// remove_calendar deletes calendar i and renumbers every webhook's calendar
// list. A webhook that targeted only this calendar is removed with it: left
// with an empty list it would mean "all calendars" and start sending alerts
// from every other calendar. Undo restores the calendar and those webhooks.
func (s *state) remove_calendar(i int) {
	removed := s.cfg.Calendars[i]
	num := i + 1 // webhooks refer to calendars by 1-based number
	// For each original webhook: whether it was dropped, and whether it
	// referred to the removed calendar. Undo replays this against the
	// webhooks as they are then, so edits made in between survive.
	var (
		was_dropped []bool
		had_cal     []bool
		dropped     []config.WebhookConfig
	)
	kept := make([]config.WebhookConfig, 0, len(s.cfg.Webhooks))
	for _, hook := range s.cfg.Webhooks {
		had := contains(hook.Calendars, num)
		scoped := len(hook.Calendars) > 0
		next := hook
		next.Calendars = reindex_after_delete(hook.Calendars, num)
		if scoped && len(next.Calendars) == 0 {
			hook.Calendars = append([]int(nil), hook.Calendars...)
			dropped = append(dropped, hook)
			was_dropped = append(was_dropped, true)
			had_cal = append(had_cal, had)
			continue
		}
		kept = append(kept, next)
		was_dropped = append(was_dropped, false)
		had_cal = append(had_cal, had)
	}
	s.cfg.Webhooks = kept
	s.cfg.Calendars = append(s.cfg.Calendars[:i:i], s.cfg.Calendars[i+1:]...)
	s.open_cals = map[int]bool{}
	if len(dropped) > 0 {
		s.open_hooks = map[int]bool{}
	}
	label := removed.Name
	if label == "" {
		label = "calendar"
	}
	switch len(dropped) {
	case 0:
	case 1:
		label += " and its " + format_display_name(dropped[0].Format) + " webhook"
	default:
		label += fmt.Sprintf(" and its %d webhooks", len(dropped))
	}
	s.offer_undo(label, func() {
		cals := append([]config.CalendarConfig(nil), s.cfg.Calendars[:i]...)
		cals = append(cals, removed)
		s.cfg.Calendars = append(cals, s.cfg.Calendars[i:]...)
		s.cfg.Webhooks = restore_calendar_refs(s.cfg.Webhooks, num, was_dropped, had_cal, dropped)
		s.open_hooks = map[int]bool{}
	})
	s.changed()
	s.rebuild_pane()
}

// restore_calendar_refs undoes remove_calendar's changes to the webhooks
// after calendar number num has been put back. current is the webhook list
// as it is now: the webhooks remove_calendar kept, in order, possibly edited
// since, followed by any added since. Every current reference to calendar
// num or later moves up one; the kept webhooks that referred to num get it
// back, and the dropped ones return at their old positions. A webhook whose
// list has since been emptied already covers all calendars and is left so.
func restore_calendar_refs(current []config.WebhookConfig, num int, was_dropped, had_cal []bool, dropped []config.WebhookConfig) []config.WebhookConfig {
	out := make([]config.WebhookConfig, 0, len(current)+len(dropped))
	next := 0
	for k, gone := range was_dropped {
		if gone {
			out = append(out, dropped[0])
			dropped = dropped[1:]
			continue
		}
		if next >= len(current) {
			continue
		}
		hook := current[next]
		next++
		hook.Calendars = reindex_after_insert(hook.Calendars, num)
		if had_cal[k] && len(hook.Calendars) > 0 && !contains(hook.Calendars, num) {
			hook.Calendars = append(hook.Calendars, num)
			sort.Ints(hook.Calendars)
		}
		out = append(out, hook)
	}
	for _, hook := range current[next:] {
		hook.Calendars = reindex_after_insert(hook.Calendars, num)
		out = append(out, hook)
	}
	return out
}

// calendar_url_problem returns a message for a feed URL that cannot work,
// or "" when it looks fine.
func calendar_url_problem(raw string) string {
	if raw == "" {
		return "Paste the calendar's iCal or WebCal link."
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "This doesn't look like a link. It should start with https:// or webcal://."
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "webcal", "webcals":
		return ""
	}
	return "Use an https:// or webcal:// link."
}

// insecure_calendar_warning is shown under the feed URL when sign-in
// details would go over plain http. It does not stop the settings saving:
// local test servers often have no TLS.
const insecure_calendar_warning = "Sign-in is sent unencrypted over http://. Prefer https://."

// calendar_url_message is the caption under a calendar's feed URL: a
// problem that stops the feed working, else a warning when its sign-in
// would be sent in clear, else "".
func calendar_url_message(cal config.CalendarConfig) string {
	if msg := calendar_url_problem(cal.URL); msg != "" {
		return msg
	}
	if config.CalendarSendsCredentialsInClear(cal) {
		return insecure_calendar_warning
	}
	return ""
}

// short_url shows a feed URL as host/…/last-part, hiding the middle where
// private calendar links keep their secret token.
func short_url(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return mask_url(raw)
	}
	last := path.Base(u.Path)
	if last == "." || last == "/" || last == "" {
		return u.Host
	}
	return u.Host + "/…/" + last
}

// test_feed fetches cal once and reports the result next to the button,
// with times in loc.
func test_feed(cal config.CalendarConfig, loc *time.Location, out *w.Text) {
	out.SetToken(theme.ColorFg3)
	out.SetText("Fetching…")
	on_ui := run_on_ui // read on the UI goroutine, not from the fetch goroutine
	run_async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		var auth *calendar.FetchAuth
		if cal.BearerToken != "" || cal.Username != "" {
			auth = &calendar.FetchAuth{BearerToken: cal.BearerToken, Username: cal.Username, Password: cal.Password}
		}
		data, err := calendar.Fetch(ctx, cal.URL, auth)
		var meetings []calendar.Meeting
		if err == nil {
			meetings, err = calendar.ParseIn(data, 0, loc)
		}
		msg, token := test_result(meetings, err, time.Now().In(loc))
		on_ui(func() {
			out.SetToken(token)
			out.SetText(msg)
		})
	})
}

func test_result(meetings []calendar.Meeting, err error, now time.Time) (string, fyne.ThemeColorName) {
	if err != nil {
		return "Couldn't read the feed: " + err.Error(), theme.ColorAlert
	}
	msg := fmt.Sprintf("OK · %d events", len(meetings))
	var next *calendar.Meeting
	for i := range meetings {
		m := &meetings[i]
		if m.Start.After(now) && (next == nil || m.Start.Before(next.Start)) {
			next = m
		}
	}
	if next != nil {
		d := next.Start.Sub(now)
		if d < time.Hour {
			msg += fmt.Sprintf(", next in %d min", int(d.Minutes())+1)
		} else {
			msg += ", next " + next.Start.Format("Mon 15:04")
		}
	}
	return msg, theme.ColorOk
}

func contains(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func without(list []int, v int) []int {
	var out []int
	for _, x := range list {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}

func sorted_desc(list []int) []int {
	out := append([]int(nil), list...)
	sort.Sort(sort.Reverse(sort.IntSlice(out)))
	return out
}

// free_busy_modes are the chip labels for the free/busy setting, in the
// order auto, on, off.
var free_busy_modes = []struct {
	label string
	mode  config.FreeBusyMode
}{
	{"Detect", config.FreeBusyAuto},
	{"Always", config.FreeBusyOn},
	{"Never", config.FreeBusyOff},
}

// free_busy_section is the "Free/busy feed" choice and its two options.
// The options only apply to free/busy feeds, so they hide under "Never".
func (s *state) free_busy_section(i int) fyne.CanvasObject {
	cal := &s.cfg.Calendars[i]
	away := switch_row("Remind for out-of-office blocks", cal.IncludeAway, func(v bool) {
		cal.IncludeAway = v
		s.changed()
	})
	first := switch_row("Only the first of back-to-back blocks", cal.FirstOfBackToBack, func(v bool) {
		cal.FirstOfBackToBack = v
		s.changed()
	})
	options := w.NewVStack(12, away, first)
	show_options := func() {
		if cal.FreeBusy == config.FreeBusyOff {
			options.Hide()
		} else {
			options.Show()
		}
	}
	show_options()

	flow := w.NewFlow(6, 270)
	var chips []*w.Chip
	for _, m := range free_busy_modes {
		m := m
		chip := w.NewChip(m.label, nil)
		chip.Selected = free_busy_or_auto(cal.FreeBusy) == m.mode
		chip.OnTapped = func() {
			cal.FreeBusy = m.mode
			for _, c := range chips {
				c.SetSelected(c.Label == m.label)
			}
			show_options()
			s.relayout()
			s.changed()
		}
		chips = append(chips, chip)
		flow.Add(chip)
	}
	hint := w.NewStyledText("For feeds that only share busy times, not titles", theme.TextCaption, theme.ColorFg3)
	hint.Ellipsis = true
	return w.NewVStack(12, new_field("Free/busy feed", w.NewVStack(5, flow, hint)).box, options)
}

func free_busy_or_auto(m config.FreeBusyMode) config.FreeBusyMode {
	if m == config.FreeBusyOn || m == config.FreeBusyOff {
		return m
	}
	return config.FreeBusyAuto
}
