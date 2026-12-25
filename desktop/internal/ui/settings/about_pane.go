package settings

import (
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/about"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/assets"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/clockfmt"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/openurl"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/updater"
)

// UpdateController is the app's updater as the About pane sees it. Check,
// Download and Install return at once and report through Subscribe.
type UpdateController interface {
	Snapshot() updater.Snapshot
	// Subscribe calls f on every change, from any goroutine; the returned
	// func stops the calls.
	Subscribe(f func(updater.Snapshot)) func()
	Check()
	Download()
	// Install quits the app and starts the new version.
	Install()
}

// Navigator lets the app switch the open settings window to a pane, such as
// About when the user clicks "Update ready" in the tray. Its methods must be
// called on the Fyne goroutine and do nothing while no window is open.
type Navigator struct {
	show func(pane string)
}

// ShowAbout switches the open settings window to the About pane.
func (n *Navigator) ShowAbout() {
	if n != nil && n.show != nil {
		n.show(pane_about)
	}
}

// now is the clock for "Checked 5 min ago"; tests replace it.
var now = time.Now

func display_version(v string) string {
	if v == "" {
		return "dev"
	}
	return v
}

// plain_version drops a tag's "v": "v1.2.0" reads as "1.2.0".
func plain_version(tag string) string {
	return strings.TrimPrefix(tag, "v")
}

func (s *state) open_link(raw string) {
	if u, ok := openurl.Parse(raw); ok {
		// On Windows OpenURL runs rundll32 and waits for it, which would
		// freeze the window (#205).
		app := s.app
		go func() { _ = app.OpenURL(u) }()
	}
}

func (s *state) build_about_pane() fyne.CanvasObject {
	s.update_host = container.NewStack(s.build_updates())
	return w.NewVStack(14,
		pane_header("About", nil),
		s.build_identity(),
		build_authorship(),
		section_label("Updates"),
		s.update_host,
		section_label("License"),
		s.build_license(),
		w.NewHStack(14,
			w.NewButton("Source code", w.ButtonLink, func() { s.open_link(about.SourceURL) }),
			w.NewButton("Report a problem", w.ButtonLink, func() { s.open_link(about.IssuesURL) }),
		),
	)
}

func section_label(text string) fyne.CanvasObject {
	t := w.NewStyledText(text, 11, theme.ColorFg3)
	t.Upper = true
	t.Bold = true
	return w.Inset(t, 4, 0, 0, 2)
}

func (s *state) build_identity() fyne.CanvasObject {
	name := w.NewStyledText("You're Missing a Meeting", theme.TextBody, theme.ColorFg)
	name.Bold = true
	version := w.NewStyledText("Version "+display_version(s.extras.Version), theme.TextCaption, theme.ColorFg3)
	version.Mono = true
	text := w.NewVStack(3, name, version)
	img := canvas.NewImageFromResource(assets.IconNormal())
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(40, 40))
	return w.NewHStack(12, img, w.Grow(text))
}

// build_authorship is the "Human software, written by AI" card.
func build_authorship() fyne.CanvasObject {
	kicker := w.NewStyledText("How this was made", 11, theme.ColorFg3)
	kicker.Upper = true
	kicker.Bold = true
	title := w.NewStyledText(about.AuthorshipTitle, theme.TextTitle, theme.ColorFg)
	title.Bold = true
	rows := []fyne.CanvasObject{kicker, title}
	for i, para := range about.Authorship {
		if i == 0 {
			rows = append(rows, w.NewLeadParagraph(para))
			continue
		}
		rows = append(rows, w.NewParagraph(para))
	}
	return w.NewPanel(w.NewVStack(4, rows...), theme.ColorSurface2, theme.RadiusCard, 14, 12)
}

// ---- updates ---------------------------------------------------------------

// refresh_updates redraws only the Updates group, so a download's progress
// does not reset the pane's scroll position.
//
// Reports are queued to the UI goroutine and each one reads the latest
// snapshot, so reports that pile up during a download, or one that changes
// nothing, would redraw the same group again; only a changed snapshot does
// (#183). Nothing is drawn once the window has closed.
func (s *state) refresh_updates() {
	if s.closed || s.pane != pane_about || s.update_host == nil {
		return
	}
	if s.extras.Updates != nil {
		snap := s.extras.Updates.Snapshot()
		if snap == s.update_drawn {
			return
		}
		// A download reports each percent. Only the percentage changes, so
		// set it in place instead of building the group a hundred times.
		if s.update_progress != nil && snap.State == updater.StateDownloading {
			same := snap
			same.Progress = s.update_drawn.Progress
			if same == s.update_drawn {
				s.update_drawn = snap
				s.update_progress.SetText(progress_label(snap.Progress))
				return
			}
		}
	}
	s.redraw_updates()
}

// redraw_updates builds the Updates group again, for a change the
// snapshot does not show (a switch that adds or removes a row).
func (s *state) redraw_updates() {
	if s.closed || s.update_host == nil {
		return
	}
	s.update_host.Objects = []fyne.CanvasObject{s.build_updates()}
	s.update_host.Refresh()
}

func (s *state) build_updates() fyne.CanvasObject {
	if s.extras.Updates != nil {
		s.update_drawn = s.extras.Updates.Snapshot()
	}
	s.update_progress = nil
	status := s.build_update_status()
	auto_check := w.NewListRow("Check for updates automatically", "Once a day",
		w.NewSwitch(s.cfg.AutoCheckUpdates, s.set_bool(&s.cfg.AutoCheckUpdates)))
	auto_install := w.NewListRow("Install updates automatically", "Downloads, installs and restarts the app",
		w.NewSwitch(s.cfg.AutoInstallUpdates, func(v bool) {
			s.cfg.AutoInstallUpdates = v
			s.changed()
			s.redraw_updates()
		}))
	rows := []fyne.CanvasObject{status, auto_check, auto_install}
	// Installing on its own downloads too, so the download switch only
	// matters while automatic install is off.
	if !s.cfg.AutoInstallUpdates {
		rows = append(rows, w.NewListRow("Download updates automatically", "Asks before installing",
			w.NewSwitch(s.cfg.AutoDownloadUpdates, s.set_bool(&s.cfg.AutoDownloadUpdates))))
	}

	items := []fyne.CanvasObject{w.NewListGroup(rows...)}
	if s.extras.Updates != nil {
		snap := s.extras.Updates.Snapshot()
		if snap.Err != "" {
			msg := w.NewStyledText(snap.Err, theme.TextCaption, theme.ColorAlert)
			msg.Ellipsis = true
			items = append(items, msg)
		}
		if snap.CheckErr != "" {
			msg := w.NewStyledText(snap.CheckErr, theme.TextCaption, theme.ColorAlert)
			msg.Ellipsis = true
			items = append(items, msg)
		}
		if snap.State == updater.StateAvailable && snap.UpdateCommand != "" {
			items = append(items, w.NewStyledText("To update, run: "+snap.UpdateCommand, theme.TextCaption, theme.ColorFg3))
		}
		if snap.Latest != "" && snap.ReleaseURL != "" {
			release_url := snap.ReleaseURL
			items = append(items, w.NewButton("What's new in "+plain_version(snap.Latest), w.ButtonLink, func() { s.open_link(release_url) }))
		}
	}
	return w.NewVStack(6, items...)
}

// build_update_status is the first row of the Updates group: what the
// updater is doing and the one action that makes sense next.
func (s *state) build_update_status() fyne.CanvasObject {
	ctl := s.extras.Updates
	if ctl == nil {
		// No updater (tests, or a build without one): the releases page.
		return w.NewListRow("Updates", "See the latest release on GitHub",
			w.NewButton("Check for updates", w.ButtonSmall, func() { s.open_link(updater.ReleasesPage) }))
	}
	snap := ctl.Snapshot()
	releases := func() { s.open_link(updater.ReleasesPage) }
	switch snap.State {
	case updater.StateChecking:
		return w.NewListRow("Checking for updates…", "")
	case updater.StateUpToDate:
		return w.NewListRow("You're up to date", checked_label(snap.CheckedAt, now()),
			w.NewButton("Check now", w.ButtonSmall, ctl.Check))
	case updater.StateAvailable:
		title := "Version " + plain_version(snap.Latest) + " is available"
		if snap.ManagedBy != "" {
			// A package manager's install is updated by the package
			// manager; the command is shown below the group.
			return w.NewListRow(title, "Installed with "+snap.ManagedBy+": update it there")
		}
		if !snap.CanInstall {
			return w.NewListRow(title, "Download it from the releases page",
				w.NewButton("Open releases", w.ButtonSmall, releases))
		}
		return w.NewListRow(title, "You have "+display_version(snap.Current),
			w.NewButton("Download", w.ButtonPrimary, ctl.Download))
	case updater.StateDownloading:
		row := w.NewListRow("Downloading "+plain_version(snap.Latest), progress_label(snap.Progress))
		s.update_progress = row.Subtitle
		return row
	case updater.StateReady:
		if snap.Err != "" {
			return w.NewListRow("Couldn't install "+plain_version(snap.Latest), "Install it from the releases page",
				w.NewButton("Open releases", w.ButtonSmall, releases))
		}
		if snap.CheckErr != "" {
			// The download is kept and can be installed; it may not be the
			// newest (#210).
			return w.NewListRow("Update ready: "+plain_version(snap.Latest), "A check for a newer update failed",
				w.NewButton("Install", w.ButtonPrimary, func() { s.confirm_install(ctl) }),
				w.NewButton("Check again", w.ButtonSmall, ctl.Check))
		}
		return w.NewListRow("Update ready: "+plain_version(snap.Latest), "Installing restarts the app",
			w.NewButton("Install", w.ButtonPrimary, func() { s.confirm_install(ctl) }))
	case updater.StateFailed:
		retry := ctl.Check
		title := "Couldn't check for updates"
		if snap.Latest != "" && snap.CanInstall {
			retry = ctl.Download
			title = "Couldn't download " + plain_version(snap.Latest)
		}
		return w.NewListRow(title, "See the message below", w.NewButton("Try again", w.ButtonSmall, retry))
	}
	return w.NewListRow("Updates", "Not checked yet", w.NewButton("Check now", w.ButtonSmall, ctl.Check))
}

// progress_label is a download's progress (0..1) as a percentage.
func progress_label(progress float64) string {
	return fmt.Sprintf("%d%%", int(progress*100+0.5))
}

// confirm_install asks once more, since installing quits the app.
func (s *state) confirm_install(ctl UpdateController) {
	s.saver.flush()
	show_confirm("Install update",
		"You're Missing a Meeting will quit, install the update and start again. Reminders pause for a few seconds.",
		func(ok bool) {
			if ok {
				ctl.Install()
			}
		}, s.win)
}

// show_confirm asks a yes/no question with update wording; tests replace it.
var show_confirm = func(title, message string, answered func(bool), parent fyne.Window) {
	d := dialog.NewConfirm(title, message, answered, parent)
	d.SetConfirmText("Restart and install")
	d.SetDismissText("Not now")
	d.Show()
}

// checked_label says when the last check happened.
func checked_label(at, current time.Time) string {
	if at.IsZero() {
		return "Not checked yet"
	}
	ago := current.Sub(at)
	switch {
	case ago < time.Minute:
		return "Checked just now"
	case ago < time.Hour:
		return fmt.Sprintf("Checked %d min ago", int(ago/time.Minute))
	}
	y1, m1, d1 := at.Date()
	y2, m2, d2 := current.Date()
	if y1 == y2 && m1 == m2 && d1 == d2 {
		return "Checked today at " + clockfmt.Clock(at)
	}
	return "Checked " + at.Format("Mon 2 Jan")
}

// ---- license ---------------------------------------------------------------

func (s *state) build_license() fyne.CanvasObject {
	text := widget.NewLabel(about.License)
	text.Wrapping = fyne.TextWrapWord
	text.TextStyle = fyne.TextStyle{Monospace: true}
	text.SizeName = fynetheme.SizeNameCaptionText
	full := w.NewPanel(text, theme.ColorSurface2, theme.RadiusControl, 10, 8)
	toggle := w.NewButton("Show", w.ButtonLink, nil)
	// Shown and hidden in place, so the pane keeps its scroll position.
	apply := func() {
		if s.license_open {
			toggle.Label = "Hide"
			full.Show()
		} else {
			toggle.Label = "Show"
			full.Hide()
		}
		toggle.Refresh()
	}
	toggle.OnTapped = func() {
		s.license_open = !s.license_open
		apply()
	}
	apply()
	license := w.NewListRow(about.LicenseName, about.Copyright(), toggle)
	fonts := w.NewListRow("Fonts", about.FontCredits)
	return w.NewVStack(8, w.NewListGroup(license, fonts), full)
}
