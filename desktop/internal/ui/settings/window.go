package settings

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/webhook"
)

// run_async runs slow network checks off the UI goroutine. Tests replace it
// with a synchronous call.
var run_async = func(f func()) { go f() }

// OnSaveFunc is called with new settings after the user clicks Save. A
// non-nil error means nothing was saved; it is shown to the user.
type OnSaveFunc func(config.Settings) error

// state holds the in-memory editing state for the settings window.
type state struct {
	calendars []config.CalendarConfig
	webhooks  []config.WebhookConfig
	cfg       config.Settings
}

// Show opens the settings window (or focuses it if already open).
func Show(a fyne.App, cfg config.Settings, on_save OnSaveFunc) fyne.Window {
	win := a.NewWindow("Settings")
	win.Resize(fyne.NewSize(580, 460))

	s := &state{}
	load_state(s, cfg)

	// build is re-run after an import so the same window shows the new values.
	var build func()
	build = func() { build_content(a, win, s, on_save, build) }
	build()
	win.Show()
	return win
}

func load_state(s *state, cfg config.Settings) {
	s.calendars = append([]config.CalendarConfig{}, cfg.Calendars...)
	s.webhooks = append([]config.WebhookConfig{}, cfg.Webhooks...)
	s.cfg = cfg
}

func build_content(a fyne.App, win fyne.Window, s *state, on_save OnSaveFunc, rebuild func()) {
	cal_scroll := container.NewVScroll(build_calendars_tab(win, s))
	cal_scroll.SetMinSize(fyne.NewSize(0, 300))

	wh_scroll := container.NewVScroll(build_webhooks_tab(win, s))
	wh_scroll.SetMinSize(fyne.NewSize(0, 300))

	tabs := container.NewAppTabs(
		container.NewTabItem("Calendars", cal_scroll),
		container.NewTabItem("Webhooks", wh_scroll),
		container.NewTabItemWithIcon("General", theme.SettingsIcon(), build_general_tab(a, win, s)),
	)

	save_btn := widget.NewButton("Save", func() {
		s.cfg.Calendars = s.calendars
		s.cfg.Webhooks = s.webhooks
		if err := on_save(s.cfg); err != nil {
			dialog.ShowError(err, win)
			return
		}
		dialog.ShowInformation("Saved", "Settings saved successfully.", win)
	})
	save_btn.Importance = widget.HighImportance

	import_btn := widget.NewButton("Import .env…", func() {
		show_import_dialog(win, s, rebuild)
	})

	export_btn := widget.NewButton("Export .env…", func() {
		show_export_dialog(win, s)
	})

	footer := container.NewHBox(import_btn, export_btn, widget.NewSeparator(), save_btn)
	content := container.NewBorder(nil, footer, nil, nil, tabs)
	win.SetContent(content)
}

// ---- Calendars tab -------------------------------------------------------

func build_calendars_tab(win fyne.Window, s *state) *fyne.Container {
	box := container.NewVBox()

	var refresh func()
	refresh = func() {
		objects := make([]fyne.CanvasObject, 0, len(s.calendars)+2)

		if len(s.calendars) == 0 {
			hint := widget.NewLabel("No calendars yet — click Add Calendar to get started.")
			hint.Wrapping = fyne.TextWrapWord
			objects = append(objects, hint, widget.NewSeparator())
		}

		for i := range s.calendars {
			i := i
			cal := s.calendars[i]
			display_name := cal.Name
			if display_name == "" {
				display_name = fmt.Sprintf("Calendar %d", i+1)
			}
			name_label := widget.NewLabel(display_name)
			name_label.TextStyle = fyne.TextStyle{Bold: true}
			url_label := widget.NewLabel(mask_url(cal.URL))
			url_label.Wrapping = fyne.TextWrapWord
			remind_label := widget.NewLabel(calendar_summary(cal))
			remind_label.TextStyle = fyne.TextStyle{Italic: true}
			detail := container.NewVBox(name_label, url_label, remind_label)

			edit_btn := widget.NewButtonWithIcon("", theme.DocumentCreateIcon(), func() {
				show_calendar_dialog(win, &s.calendars[i], "Edit Calendar", refresh)
			})
			test_btn := widget.NewButtonWithIcon("", theme.ConfirmIcon(), func() {
				do_test_fetch(win, s.calendars[i])
			})
			del_btn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
				s.calendars = append(s.calendars[:i], s.calendars[i+1:]...)
				for w := range s.webhooks {
					s.webhooks[w].Calendars = reindex_after_delete(s.webhooks[w].Calendars, i+1)
				}
				refresh()
			})
			btns := container.NewHBox(edit_btn, test_btn, del_btn)
			row := container.NewBorder(nil, nil, nil, btns, detail)
			objects = append(objects, row, widget.NewSeparator())
		}

		add_btn := widget.NewButtonWithIcon("Add Calendar", theme.ContentAddIcon(), func() {
			fresh := config.CalendarConfig{ReminderMinutes: []int{5}}
			s.calendars = append(s.calendars, fresh)
			last := len(s.calendars) - 1
			show_calendar_dialog(win, &s.calendars[last], "Add Calendar", func() {
				if s.calendars[last].URL == "" {
					s.calendars = s.calendars[:last]
				}
				refresh()
			})
		})
		objects = append(objects, add_btn)
		box.Objects = objects
		box.Refresh()
	}
	refresh()
	return box
}

func show_calendar_dialog(win fyne.Window, cal *config.CalendarConfig, title string, on_done func()) {
	url_entry := widget.NewEntry()
	url_entry.SetPlaceHolder("https://…")
	url_entry.SetText(cal.URL)

	name_entry := widget.NewEntry()
	name_entry.SetPlaceHolder("My Calendar")
	name_entry.SetText(cal.Name)

	// Reminder preset checkboxes — simpler than a free-text field.
	preset_mins := []int{1, 5, 10, 15, 30}
	preset_checks := make([]*widget.Check, len(preset_mins))
	for i, m := range preset_mins {
		preset_checks[i] = widget.NewCheck(fmt.Sprintf("%d min", m), nil)
		for _, set_m := range cal.ReminderMinutes {
			if set_m == m {
				preset_checks[i].SetChecked(true)
			}
		}
	}
	if len(cal.ReminderMinutes) == 0 {
		preset_checks[1].SetChecked(true) // default: 5 min
	}
	reminder_row := container.NewHBox()
	for _, c := range preset_checks {
		reminder_row.Add(c)
	}

	mute_check := widget.NewCheck("Mute alerts from this calendar", nil)
	mute_check.SetChecked(cal.Muted)

	change_check := widget.NewCheck("Alert me when meetings are added, moved or cancelled", nil)
	change_check.SetChecked(!cal.NoChangeAlerts)

	// Advanced fields
	skip_free := widget.NewCheck("Skip free / tentative meetings", nil)
	skip_free.SetChecked(cal.SkipFree)

	skip_all_day := widget.NewCheck("Skip all-day events", nil)
	skip_all_day.SetChecked(cal.SkipAllDay)

	free_busy_select := widget.NewSelect(free_busy_options, nil)
	free_busy_select.SetSelected(free_busy_label(cal.FreeBusy))
	include_away := widget.NewCheck("Remind for out-of-office and working-elsewhere blocks", nil)
	include_away.SetChecked(cal.IncludeAway)
	first_only := widget.NewCheck("Only remind for the first of back-to-back blocks", nil)
	first_only.SetChecked(cal.FirstOfBackToBack)

	bearer_entry := widget.NewPasswordEntry()
	bearer_entry.SetPlaceHolder("optional")
	bearer_entry.SetText(cal.BearerToken)

	user_entry := widget.NewEntry()
	user_entry.SetPlaceHolder("optional")
	user_entry.SetText(cal.Username)

	pass_entry := widget.NewPasswordEntry()
	pass_entry.SetPlaceHolder("optional")
	pass_entry.SetText(cal.Password)

	adv_form := widget.NewForm(
		widget.NewFormItem("Free/busy feed", free_busy_select),
		widget.NewFormItem("", include_away),
		widget.NewFormItem("", first_only),
		widget.NewFormItem("Bearer token", bearer_entry),
		widget.NewFormItem("Username", user_entry),
		widget.NewFormItem("Password", pass_entry),
	)
	adv_content := container.NewVBox(skip_free, skip_all_day, adv_form)
	accordion := widget.NewAccordion(widget.NewAccordionItem("Advanced", adv_content))

	// Pre-open advanced section when editing an entry that already uses it.
	uses_free_busy := cal.FreeBusy == config.FreeBusyOn || cal.FreeBusy == config.FreeBusyOff || cal.IncludeAway || cal.FirstOfBackToBack
	if cal.BearerToken != "" || cal.Username != "" || cal.SkipFree || cal.SkipAllDay || uses_free_busy {
		accordion.Open(0)
	}

	basic_form := widget.NewForm(
		widget.NewFormItem("URL", url_entry),
		widget.NewFormItem("Name", name_entry),
		widget.NewFormItem("Remind me", reminder_row),
		widget.NewFormItem("", mute_check),
		widget.NewFormItem("", change_check),
	)

	content := container.NewVBox(basic_form, accordion)

	dlg := dialog.NewCustomConfirm(title, "Save", "Cancel", content, func(ok bool) {
		if !ok {
			on_done()
			return
		}
		cal.URL = strings.TrimSpace(url_entry.Text)
		cal.Name = strings.TrimSpace(name_entry.Text)
		cal.ReminderMinutes = nil
		for i, c := range preset_checks {
			if c.Checked {
				cal.ReminderMinutes = append(cal.ReminderMinutes, preset_mins[i])
			}
		}
		if len(cal.ReminderMinutes) == 0 {
			cal.ReminderMinutes = []int{5}
		}
		cal.Muted = mute_check.Checked
		cal.NoChangeAlerts = !change_check.Checked
		cal.SkipFree = skip_free.Checked
		cal.SkipAllDay = skip_all_day.Checked
		cal.FreeBusy = free_busy_mode(free_busy_select.Selected)
		cal.IncludeAway = include_away.Checked
		cal.FirstOfBackToBack = first_only.Checked
		cal.BearerToken = strings.TrimSpace(bearer_entry.Text)
		cal.Username = strings.TrimSpace(user_entry.Text)
		cal.Password = pass_entry.Text
		on_done()
	}, win)
	dlg.Resize(fyne.NewSize(420, 0))
	dlg.Show()
}

// free_busy_options are the choices for the free/busy feed setting, in the
// order of auto, on and off.
var free_busy_options = []string{"Detect automatically", "Always", "Never"}

func free_busy_label(m config.FreeBusyMode) string {
	switch m {
	case config.FreeBusyOn:
		return free_busy_options[1]
	case config.FreeBusyOff:
		return free_busy_options[2]
	default:
		return free_busy_options[0]
	}
}

func free_busy_mode(label string) config.FreeBusyMode {
	switch label {
	case free_busy_options[1]:
		return config.FreeBusyOn
	case free_busy_options[2]:
		return config.FreeBusyOff
	default:
		return config.FreeBusyAuto
	}
}

// calendar_summary is the italic line under a calendar in the list.
func calendar_summary(cal config.CalendarConfig) string {
	summary := reminder_summary(cal.ReminderMinutes)
	if cal.Muted {
		summary += " (muted)"
	}
	return summary
}

// reminder_summary formats reminder minutes for display in the calendar list.
func reminder_summary(mins []int) string {
	if len(mins) == 0 {
		return "5 min reminder"
	}
	parts := make([]string, len(mins))
	for i, m := range mins {
		parts[i] = strconv.Itoa(m) + " min"
	}
	return strings.Join(parts, ", ") + " reminder"
}

// reindex_after_delete fixes up a webhook's 1-indexed calendar list after
// calendar number deleted has been removed: the reference to it is dropped
// and every later calendar moves down one. A webhook that targeted only the
// deleted calendar ends up with an empty list, which means "all calendars".
func reindex_after_delete(indices []int, deleted int) []int {
	if len(indices) == 0 {
		return indices
	}
	out := make([]int, 0, len(indices))
	for _, idx := range indices {
		switch {
		case idx < deleted:
			out = append(out, idx)
		case idx > deleted:
			out = append(out, idx-1)
		}
	}
	return out
}

func do_test_fetch(win fyne.Window, cal config.CalendarConfig) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	prog := dialog.NewCustom("Testing…", "Cancel",
		widget.NewLabel("Fetching calendar, please wait…"), win)
	prog.SetOnClosed(cancel)
	prog.Show()

	// The fetch runs off the UI thread; every widget call has to hop back.
	show_error := func(err error) {
		fyne.Do(func() {
			prog.Hide()
			dialog.ShowError(err, win)
		})
	}

	run_async(func() {
		defer cancel()

		var auth *calendar.FetchAuth
		if cal.BearerToken != "" || cal.Username != "" {
			auth = &calendar.FetchAuth{
				BearerToken: cal.BearerToken,
				Username:    cal.Username,
				Password:    cal.Password,
			}
		}
		data, err := calendar.Fetch(ctx, cal.URL, auth)
		if ctx.Err() == context.Canceled {
			return // user pressed Cancel
		}
		if err != nil {
			show_error(fmt.Errorf("fetch failed: %v", err))
			return
		}
		meetings, err := calendar.Parse(data, 0)
		if err != nil {
			show_error(fmt.Errorf("parse failed: %v", err))
			return
		}

		now := time.Now()
		var lines []string
		count := 0
		for _, m := range meetings {
			if m.Start.After(now) {
				lines = append(lines, fmt.Sprintf("%s — %s", m.Start.Format("Jan 2 3:04 PM"), m.Summary))
				count++
				if count >= 5 {
					break
				}
			}
		}
		if len(lines) == 0 {
			lines = []string{"No upcoming meetings found."}
		}

		fyne.Do(func() {
			prog.Hide()
			dialog.ShowInformation(
				fmt.Sprintf("Test fetch (%d total events)", len(meetings)),
				strings.Join(lines, "\n"),
				win,
			)
		})
	})
}

// ---- Webhooks tab --------------------------------------------------------

func build_webhooks_tab(win fyne.Window, s *state) *fyne.Container {
	box := container.NewVBox()

	var refresh func()
	refresh = func() {
		objects := make([]fyne.CanvasObject, 0, len(s.webhooks)+2)

		if len(s.webhooks) == 0 {
			hint := widget.NewLabel("No webhooks configured. Add one to get notified in Slack, Discord, ntfy, or any custom endpoint.")
			hint.Wrapping = fyne.TextWrapWord
			objects = append(objects, hint, widget.NewSeparator())
		}

		for i := range s.webhooks {
			i := i
			wh := s.webhooks[i]
			name_label := widget.NewLabel(format_display_name(wh.Format))
			name_label.TextStyle = fyne.TextStyle{Bold: true}
			url_label := widget.NewLabel(mask_url(wh.URL))
			url_label.Wrapping = fyne.TextWrapWord
			scope_label := widget.NewLabel(webhook_scope_summary(wh.Calendars, s.calendars))
			scope_label.TextStyle = fyne.TextStyle{Italic: true}
			detail := container.NewVBox(name_label, url_label, scope_label)

			edit_btn := widget.NewButtonWithIcon("", theme.DocumentCreateIcon(), func() {
				show_webhook_dialog(win, &s.webhooks[i], "Edit Webhook", s.calendars, refresh)
			})
			test_btn := widget.NewButtonWithIcon("", theme.ConfirmIcon(), func() {
				do_test_webhook(win, s.webhooks[i])
			})
			del_btn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
				s.webhooks = append(s.webhooks[:i], s.webhooks[i+1:]...)
				refresh()
			})
			btns := container.NewHBox(edit_btn, test_btn, del_btn)
			row := container.NewBorder(nil, nil, nil, btns, detail)
			objects = append(objects, row, widget.NewSeparator())
		}

		add_btn := widget.NewButtonWithIcon("Add Webhook", theme.ContentAddIcon(), func() {
			fresh := config.WebhookConfig{Format: config.FormatJSON}
			s.webhooks = append(s.webhooks, fresh)
			last := len(s.webhooks) - 1
			show_webhook_dialog(win, &s.webhooks[last], "Add Webhook", s.calendars, func() {
				if s.webhooks[last].URL == "" {
					s.webhooks = s.webhooks[:last]
				}
				refresh()
			})
		})
		objects = append(objects, add_btn)
		box.Objects = objects
		box.Refresh()
	}
	refresh()
	return box
}

// format_display_name returns a human-friendly label for a webhook format.
func format_display_name(f config.WebhookFormat) string {
	switch f {
	case config.FormatJSON:
		return "JSON"
	case config.FormatDiscord:
		return "Discord"
	case config.FormatSlack:
		return "Slack"
	case config.FormatNtfy:
		return "ntfy"
	default:
		return string(f)
	}
}

// webhook_scope_summary returns a readable string for which calendars a webhook covers.
func webhook_scope_summary(cal_indices []int, cals []config.CalendarConfig) string {
	if len(cal_indices) == 0 {
		return "All calendars"
	}
	names := make([]string, 0, len(cal_indices))
	for _, idx := range cal_indices {
		if idx >= 1 && idx <= len(cals) && cals[idx-1].Name != "" {
			names = append(names, cals[idx-1].Name)
		} else {
			names = append(names, fmt.Sprintf("Calendar %d", idx))
		}
	}
	return strings.Join(names, ", ")
}

func show_webhook_dialog(win fyne.Window, wh *config.WebhookConfig, title string, cals []config.CalendarConfig, on_done func()) {
	url_entry := widget.NewEntry()
	url_entry.SetPlaceHolder("https://…")
	url_entry.SetText(wh.URL)

	format_opts := []string{"JSON", "Discord", "Slack", "ntfy"}
	format_sel := widget.NewSelect(format_opts, nil)
	format_sel.SetSelected(format_display_name(wh.Format))

	// Calendar filter — one checkbox per configured calendar.
	cal_checks := make([]*widget.Check, len(cals))
	for i, c := range cals {
		name := c.Name
		if name == "" {
			name = fmt.Sprintf("Calendar %d", i+1)
		}
		cal_checks[i] = widget.NewCheck(name, nil)
		for _, idx := range wh.Calendars {
			if idx == i+1 {
				cal_checks[i].SetChecked(true)
			}
		}
	}

	headers_entry := widget.NewMultiLineEntry()
	headers_entry.SetPlaceHolder("Authorization: Bearer token\nX-Custom: value")
	headers_entry.SetText(format_headers_text(wh.Headers))
	headers_entry.SetMinRowsVisible(3)

	// Build advanced section content.
	adv_items := []fyne.CanvasObject{}
	if len(cals) > 0 {
		cal_scope_label := widget.NewLabel("Apply to calendars (empty = all):")
		adv_items = append(adv_items, cal_scope_label)
		for _, c := range cal_checks {
			adv_items = append(adv_items, c)
		}
		adv_items = append(adv_items, widget.NewSeparator())
	}
	adv_items = append(adv_items,
		widget.NewForm(widget.NewFormItem("Headers", headers_entry)),
	)
	adv_content := container.NewVBox(adv_items...)
	accordion := widget.NewAccordion(widget.NewAccordionItem("Advanced", adv_content))

	// Pre-open if there are already advanced settings applied.
	if len(wh.Calendars) > 0 || len(wh.Headers) > 0 {
		accordion.Open(0)
	}

	basic_form := widget.NewForm(
		widget.NewFormItem("URL", url_entry),
		widget.NewFormItem("Format", format_sel),
	)
	content := container.NewVBox(basic_form, accordion)

	dlg := dialog.NewCustomConfirm(title, "Save", "Cancel", content, func(ok bool) {
		if !ok {
			on_done()
			return
		}
		wh.URL = strings.TrimSpace(url_entry.Text)
		wh.Format = display_name_to_format(format_sel.Selected)
		wh.Headers = parse_headers_text(headers_entry.Text)
		wh.Calendars = nil
		for i, c := range cal_checks {
			if c.Checked {
				wh.Calendars = append(wh.Calendars, i+1)
			}
		}
		// All calendars selected is equivalent to none (all).
		if len(wh.Calendars) == len(cals) && len(cals) > 0 {
			wh.Calendars = nil
		}
		on_done()
	}, win)
	dlg.Resize(fyne.NewSize(400, 0))
	dlg.Show()
}

// display_name_to_format converts a Select display name back to a WebhookFormat.
func display_name_to_format(name string) config.WebhookFormat {
	switch name {
	case "Discord":
		return config.FormatDiscord
	case "Slack":
		return config.FormatSlack
	case "ntfy":
		return config.FormatNtfy
	default:
		return config.FormatJSON
	}
}

func do_test_webhook(win fyne.Window, wh config.WebhookConfig) {
	run_async(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := webhook.SendTest(ctx, wh)
		fyne.Do(func() {
			if err != nil {
				dialog.ShowError(fmt.Errorf("test webhook failed: %v", err), win)
				return
			}
			dialog.ShowInformation("Webhook test", "Test payload delivered successfully.", win)
		})
	})
}

// ---- General tab ---------------------------------------------------------

func build_general_tab(a fyne.App, win fyne.Window, s *state) *fyne.Container {
	desktop_check := widget.NewCheck("Desktop notifications", func(v bool) {
		s.cfg.DesktopNotifications = v
	})
	desktop_check.SetChecked(s.cfg.DesktopNotifications)

	login_check := widget.NewCheck("Start at login", func(v bool) {
		s.cfg.StartAtLogin = v
	})
	login_check.SetChecked(s.cfg.StartAtLogin)

	agenda_check := widget.NewCheck("Send daily meeting agenda at", func(v bool) {
		s.cfg.DailyAgendaEnabled = v
	})
	agenda_check.SetChecked(s.cfg.DailyAgendaEnabled)

	agenda_time_entry := widget.NewEntry()
	agenda_time_entry.SetPlaceHolder("08:00")
	if s.cfg.DailyAgendaTime != "" {
		agenda_time_entry.SetText(s.cfg.DailyAgendaTime)
	}
	agenda_time_entry.OnChanged = func(v string) { s.cfg.DailyAgendaTime = v }

	agenda_row := container.NewBorder(nil, nil, nil, agenda_time_entry, agenda_check)

	test_btn := widget.NewButton("Send test notification", func() {
		// Runs on the UI goroutine (button callback), so the error dialog in
		// the recover handler is safe to show from here.
		defer func() {
			if r := recover(); r != nil {
				dialog.ShowError(fmt.Errorf("notification failed: %v", r), win)
			}
		}()
		a.SendNotification(&fyne.Notification{
			Title:   "You're Missing a Meeting",
			Content: "Notifications are working correctly.",
		})
	})

	// Advanced settings — most users will never need these.
	tz_entry := widget.NewEntry()
	tz_entry.SetPlaceHolder("system default  (e.g. America/New_York)")
	tz_entry.SetText(s.cfg.Timezone)
	tz_entry.OnChanged = func(v string) { s.cfg.Timezone = v }

	interval_entry := widget.NewEntry()
	interval_entry.SetText(strconv.Itoa(s.cfg.CheckIntervalSeconds))
	interval_entry.OnChanged = func(v string) {
		if n, err := strconv.Atoi(v); err == nil && n >= 10 {
			s.cfg.CheckIntervalSeconds = n
		}
	}

	late_window_entry := widget.NewEntry()
	late_window_entry.SetText(strconv.Itoa(s.cfg.LateWindowMinutes))
	late_window_entry.OnChanged = func(v string) {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			s.cfg.LateWindowMinutes = n
		}
	}

	change_window_entry := widget.NewEntry()
	change_window_entry.SetText(strconv.Itoa(s.cfg.ChangeWindowHours))
	change_window_entry.OnChanged = func(v string) {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			s.cfg.ChangeWindowHours = n
		}
	}
	change_details_check := widget.NewCheck("Also alert on renames and location changes", func(v bool) {
		s.cfg.ChangeAlertDetails = v
	})
	change_details_check.SetChecked(s.cfg.ChangeAlertDetails)

	adv_form := widget.NewForm(
		widget.NewFormItem("Timezone", tz_entry),
		widget.NewFormItem("Check every (s)", interval_entry),
		widget.NewFormItem("Late window (min)", late_window_entry),
		widget.NewFormItem("Change alerts for next (h)", change_window_entry),
		widget.NewFormItem("", change_details_check),
	)
	accordion := widget.NewAccordion(widget.NewAccordionItem("Advanced", adv_form))

	return container.NewVBox(
		desktop_check,
		login_check,
		agenda_row,
		widget.NewSeparator(),
		test_btn,
		widget.NewSeparator(),
		accordion,
	)
}

// ---- Import / Export -----------------------------------------------------

func show_import_dialog(win fyne.Window, s *state, on_imported func()) {
	dlg := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
		if err != nil || rc == nil {
			return
		}
		defer rc.Close()
		if err = import_env(s, rc); err != nil {
			dialog.ShowError(err, win)
			return
		}
		on_imported()
	}, win)
	dlg.Show()
}

// import_env replaces the editing state with the settings in r.
func import_env(s *state, r io.Reader) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read .env: %v", err)
	}
	_, imported, err := config.LoadSettingsFromReader(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("parse .env: %v", err)
	}
	load_state(s, imported)
	return nil
}

func show_export_dialog(win fyne.Window, s *state) {
	dlg := dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
		if err != nil || wc == nil {
			return
		}
		defer wc.Close()
		if err = export_env(s, wc); err != nil {
			dialog.ShowError(err, win)
		}
	}, win)
	dlg.SetFileName(".env")
	dlg.Show()
}

// export_env writes the editing state to w as a .env file.
func export_env(s *state, w io.Writer) error {
	s.cfg.Calendars = s.calendars
	s.cfg.Webhooks = s.webhooks
	if err := config.SaveSettingsToWriter(config.NewEnvFile(), s.cfg, w); err != nil {
		return fmt.Errorf("export .env: %v", err)
	}
	return nil
}

// ---- Helpers -------------------------------------------------------------

// mask_url shows only scheme+host so URLs with tokens are not fully exposed.
func mask_url(raw string) string {
	if raw == "" {
		return "(none)"
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		if len(raw) > 40 {
			return raw[:38] + "…"
		}
		return raw
	}
	return u.Scheme + "://" + u.Host + "/…"
}

func int_slice_to_str(nums []int) string {
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ", ")
}

func str_to_int_slice(s string) []int {
	var out []int
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if n, err := strconv.Atoi(part); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// format_headers_text serialises a headers map as newline-separated "Key: Value" lines.
// Newlines (not commas) are used so that values containing commas are preserved correctly.
func format_headers_text(h map[string]string) string {
	if len(h) == 0 {
		return ""
	}
	parts := make([]string, 0, len(h))
	for k, v := range h {
		parts = append(parts, k+": "+v)
	}
	return strings.Join(parts, "\n")
}

// parse_headers_text parses newline-separated "Key: Value" lines into a map.
func parse_headers_text(s string) map[string]string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	out := map[string]string{}
	for _, line := range strings.Split(s, "\n") {
		idx := strings.IndexByte(line, ':')
		if idx < 0 {
			continue
		}
		k := strings.TrimSpace(line[:idx])
		v := strings.TrimSpace(line[idx+1:])
		if k != "" {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
