package settings

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// system_zone_label is the first time zone option; it maps to "".
const system_zone_label = "System default"

// time_format_labels are the Time format choices, in the order shown.
var time_format_labels = []string{"System default", "12-hour (3:04 PM)", "24-hour (15:04)"}

// time_format_label is the choice shown for a TimeFormat setting.
func time_format_label(f config.TimeFormat) string {
	switch f {
	case config.TimeFormat12h:
		return time_format_labels[1]
	case config.TimeFormat24h:
		return time_format_labels[2]
	default:
		return time_format_labels[0]
	}
}

// time_format_from_label is the TimeFormat setting for a choice.
func time_format_from_label(label string) config.TimeFormat {
	switch label {
	case time_format_labels[1]:
		return config.TimeFormat12h
	case time_format_labels[2]:
		return config.TimeFormat24h
	default:
		return config.TimeFormatSystem
	}
}

// common_zones are offered in the time zone list. Any IANA name can also be
// typed in.
var common_zones = []string{
	"UTC",
	"America/Los_Angeles", "America/Denver", "America/Chicago", "America/New_York",
	"America/Toronto", "America/Sao_Paulo", "America/Mexico_City",
	"Europe/London", "Europe/Dublin", "Europe/Lisbon", "Europe/Paris", "Europe/Berlin",
	"Europe/Amsterdam", "Europe/Madrid", "Europe/Rome", "Europe/Stockholm", "Europe/Warsaw",
	"Europe/Athens", "Europe/Istanbul", "Europe/Moscow",
	"Africa/Johannesburg", "Asia/Dubai", "Asia/Kolkata", "Asia/Singapore",
	"Asia/Shanghai", "Asia/Tokyo", "Asia/Seoul", "Australia/Sydney", "Pacific/Auckland",
}

// leading_int reads the number at the start of "60 s" or "10 min".
func leading_int(s string) (int, bool) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return 0, false
	}
	n, err := strconv.Atoi(fields[0])
	return n, err == nil
}

// number_entry is a small mono input showing a value with its unit.
func number_entry(value int, unit string, changed func(int, bool)) *widget.Entry {
	e := new_entry(fmt.Sprintf("%d %s", value, unit), "", true, nil)
	e.OnChanged = func(v string) {
		n, ok := leading_int(v)
		changed(n, ok)
	}
	return e
}

// ---- Alerts ----------------------------------------------------------------

func (s *state) build_alerts_pane() fyne.CanvasObject {
	desktop := w.NewListRow("Desktop notifications", "Native OS notification for each reminder",
		w.NewSwitch(s.cfg.DesktopNotifications, s.set_bool(&s.cfg.DesktopNotifications)))

	agenda_error := w.NewCaption(theme.ColorAlert)
	agenda_time := new_entry(s.cfg.DailyAgendaTime, "08:00", true, func(v string) {
		v = strings.TrimSpace(v)
		s.cfg.DailyAgendaTime = v
		if _, err := time.Parse("15:04", v); err != nil {
			agenda_error.SetText("Use 24-hour time, like 08:00")
		} else {
			agenda_error.SetText("")
		}
		s.changed()
	})
	agenda := w.NewListRow("Morning agenda", "Summary of today's meetings",
		sized(mono(agenda_time), 84),
		w.NewSwitch(s.cfg.DailyAgendaEnabled, s.set_bool(&s.cfg.DailyAgendaEnabled)))

	late_error := w.NewCaption(theme.ColorAlert)
	late := w.NewListRow("Late reminders", "Still alert if the app was asleep, up to",
		sized(mono(number_entry(s.cfg.LateWindowMinutes, "min", func(n int, ok bool) {
			if !ok || n < 0 {
				late_error.SetText("Enter a number of minutes, 0 or more")
				return
			}
			late_error.SetText("")
			s.cfg.LateWindowMinutes = n
			s.changed()
		})), 84))

	change_error := w.NewCaption(theme.ColorAlert)
	change_window := w.NewListRow("Change alerts", "Report added, moved and cancelled meetings in the next",
		sized(mono(number_entry(s.cfg.ChangeWindowHours, "h", func(n int, ok bool) {
			if !ok || n < 1 {
				change_error.SetText("Enter a number of hours, 1 or more")
				return
			}
			change_error.SetText("")
			s.cfg.ChangeWindowHours = n
			s.changed()
		})), 84))
	change_details := w.NewListRow("Renames and location changes", "Also alert when only these change",
		w.NewSwitch(s.cfg.ChangeAlertDetails, s.set_bool(&s.cfg.ChangeAlertDetails)))

	test := w.NewButton("Send a test notification", w.ButtonLink, func() {
		s.app.SendNotification(&fyne.Notification{
			Title:   "You're Missing a Meeting",
			Content: "Notifications are working.",
		})
	})
	return w.NewVStack(14,
		pane_header("Alerts", nil),
		w.NewListGroup(desktop, agenda, late),
		agenda_error, late_error,
		w.NewListGroup(change_window, change_details),
		change_error,
		test,
	)
}

// ---- General ---------------------------------------------------------------

func (s *state) build_general_pane() fyne.CanvasObject {
	login := w.NewListRow("Start at login", "", w.NewSwitch(s.cfg.StartAtLogin, s.set_bool(&s.cfg.StartAtLogin)))
	// The app reads this once, as it starts, to decide whether to run under
	// a supervisor; the subtitle says so.
	reopen := w.NewListRow("Reopen if closed", "If it crashes or is ended from outside. Applies on next start",
		w.NewSwitch(s.cfg.ReopenIfClosed, s.set_bool(&s.cfg.ReopenIfClosed)))

	tz_error := w.NewCaption(theme.ColorAlert)
	tz := widget.NewSelectEntry(append([]string{system_zone_label}, common_zones...))
	if s.cfg.Timezone == "" {
		tz.SetText(system_zone_label)
	} else {
		tz.SetText(s.cfg.Timezone)
	}
	tz.OnChanged = func(v string) {
		v = strings.TrimSpace(v)
		if v == system_zone_label || v == "" {
			s.cfg.Timezone = ""
			tz_error.SetText("")
			s.changed()
			return
		}
		if _, err := time.LoadLocation(v); err != nil {
			tz_error.SetText("Unknown time zone. Use a name like Europe/Berlin.")
			return
		}
		tz_error.SetText("")
		s.cfg.Timezone = v
		s.changed()
	}
	zone := w.NewListRow("Time zone", "Used to read floating times", sized(w.NewThemed(tz, quiet_theme{fyne.CurrentApp().Settings().Theme()}), 170))

	time_format := widget.NewSelect(time_format_labels, nil)
	time_format.SetSelected(time_format_label(s.cfg.TimeFormat))
	time_format.OnChanged = func(v string) {
		s.cfg.TimeFormat = time_format_from_label(v)
		s.changed()
	}
	clock := w.NewListRow("Time format", "For the tray, notifications and webhooks",
		sized(w.NewThemed(time_format, quiet_theme{fyne.CurrentApp().Settings().Theme()}), 170))

	interval_error := w.NewCaption(theme.ColorAlert)
	interval := w.NewListRow("Check every", "How often reminders are evaluated",
		sized(mono(number_entry(s.cfg.CheckIntervalSeconds, "s", func(n int, ok bool) {
			if !ok || n < 10 {
				interval_error.SetText("Check at least every 10 seconds")
				return
			}
			interval_error.SetText("")
			s.cfg.CheckIntervalSeconds = n
			s.changed()
		})), 84))

	file := w.NewListRow("Settings file", "Move your setup between machines. Exports include passwords and tokens",
		w.NewButton("Import", w.ButtonSecondary, s.import_settings),
		w.NewButton("Export", w.ButtonSecondary, s.export_settings))

	parts := []fyne.CanvasObject{pane_header("General", nil)}
	if bar := s.undo_bar(); bar != nil {
		parts = append(parts, bar)
	}
	parts = append(parts,
		w.NewListGroup(login, reopen, zone, clock, interval),
		tz_error, interval_error,
		w.NewListGroup(file),
	)
	return w.NewVStack(14, parts...)
}

func (s *state) import_settings() {
	dlg := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
		if err != nil || rc == nil {
			return
		}
		defer rc.Close()
		if err := s.import_from(rc); err != nil {
			dialog.ShowError(err, s.win)
		}
	}, s.win)
	dlg.Show()
}

func (s *state) export_settings() {
	dlg := dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
		if err != nil || wc == nil {
			return
		}
		defer wc.Close()
		if err := restrict_to_owner(wc.URI()); err != nil {
			dialog.ShowError(err, s.win)
			return
		}
		if err := s.export_to(wc); err != nil {
			dialog.ShowError(err, s.win)
		}
	}, s.win)
	dlg.SetFileName(".env")
	dlg.Show()
}

// max_import_size caps how much of a picked file Import reads.
const max_import_size = 1 << 20

// import_from replaces the settings being edited with those in r (a .env
// file) and saves them. A file with no settings for this app is refused
// and changes nothing; a successful import can be undone.
func (s *state) import_from(r io.Reader) error {
	data, err := io.ReadAll(io.LimitReader(r, max_import_size+1))
	if err != nil {
		return fmt.Errorf("couldn't read the file: %w", err)
	}
	if len(data) > max_import_size {
		return errors.New("that file is too large to be a settings file (over 1 MB)")
	}
	ef, imported, err := config.LoadSettingsFromReader(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("couldn't read the settings in that file: %w", err)
	}
	if !ef.HasSettings() {
		return errors.New("that file has no settings for this app (no OUTLOOK_ALERTS_ lines); nothing was changed")
	}
	previous := clone_settings(s.cfg)
	s.cfg = clone_settings(imported)
	s.open_cals = map[int]bool{}
	s.open_hooks = map[int]bool{}
	s.offer_undo_text("Imported settings", func() {
		s.cfg = previous
		s.open_cals = map[int]bool{}
		s.open_hooks = map[int]bool{}
	})
	s.changed()
	s.rebuild_pane()
	return nil
}

// restrict_to_owner makes a local exported file readable and writable only
// by its owner (0600), like the app's own settings file, because an export
// holds feed tokens, passwords and webhook URLs. It runs before anything is
// written so the credentials never sit in a world-readable file. Non-file
// URIs are left alone, and so is Windows, where the permission bits do not
// control who can read a file (its ACLs do).
func restrict_to_owner(u fyne.URI) error {
	if u == nil || u.Scheme() != "file" || runtime.GOOS == "windows" {
		return nil
	}
	if err := os.Chmod(u.Path(), 0o600); err != nil {
		return fmt.Errorf("couldn't make the exported file private, so nothing was written: %w", err)
	}
	return nil
}

// export_to writes the complete settings to out as a .env file.
func (s *state) export_to(out io.Writer) error {
	if err := config.SaveSettingsToWriter(config.NewEnvFile(), s.snapshot(), out); err != nil {
		return fmt.Errorf("couldn't write the file: %w", err)
	}
	return nil
}
