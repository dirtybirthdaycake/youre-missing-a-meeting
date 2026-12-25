package settings

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/about"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/clockfmt"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/updater"
)

// fake_updates records what the About pane asks the updater to do.
type fake_updates struct {
	snap      updater.Snapshot
	listener  func(updater.Snapshot)
	stopped   bool
	checks    int
	downloads int
	installs  int
}

func (f *fake_updates) Snapshot() updater.Snapshot { return f.snap }
func (f *fake_updates) Subscribe(fn func(updater.Snapshot)) func() {
	f.listener = fn
	return func() { f.stopped = true }
}
func (f *fake_updates) Check()    { f.checks++ }
func (f *fake_updates) Download() { f.downloads++ }
func (f *fake_updates) Install()  { f.installs++ }

// set changes the fake's status and tells the window, as the service would.
func (f *fake_updates) set(snap updater.Snapshot) {
	f.snap = snap
	if f.listener != nil {
		f.listener(snap)
	}
}

func fixed_now(t *testing.T, at time.Time) {
	t.Helper()
	old := now
	now = func() time.Time { return at }
	t.Cleanup(func() { now = old })
}

func TestAboutPane_IdentityAuthorshipLicense(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	s.extras.Version = "1.2.3"
	root := shown(t, s, pane_about)
	got := texts(root)
	for _, want := range []string{
		"About|", "You're Missing a Meeting|", "Version 1.2.3|",
		about.AuthorshipTitle + "|", "How this was made|",
		about.LicenseName + "|", about.Copyright() + "|", "Fonts|",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("About pane is missing %q in %s", want, got)
		}
	}
	// The full license is hidden until asked for, and shown in place.
	toggle := button(root, "Show")
	if toggle == nil {
		t.Fatal("no Show button for the license")
	}
	toggle.Tapped(nil)
	if !s.license_open || toggle.Label != "Hide" {
		t.Error("Show should open the license text")
	}
	toggle.Tapped(nil)
	if s.license_open || toggle.Label != "Show" {
		t.Error("Hide should close the license text")
	}

	button(root, "Source code").Tapped(nil)
	button(root, "Report a problem").Tapped(nil)
}

func TestAboutPane_DevVersionAndNoUpdater(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	root := shown(t, s, pane_about)
	if !strings.Contains(texts(root), "Version dev|") {
		t.Errorf("dev version: %s", texts(root))
	}
	// Without an updater the row links to the releases page.
	button(root, "Check for updates").Tapped(nil)
}

func TestAboutPane_UpdateSwitchesSave(t *testing.T) {
	sync_seams(t)
	cfg := sample_settings()
	cfg.AutoCheckUpdates = true
	s := new_test_state(t, cfg, func(config.Settings) error { return nil })
	root := shown(t, s, pane_about)

	switch_after(root, "Check for updates automatically").Tapped(nil)
	if s.cfg.AutoCheckUpdates {
		t.Error("auto check switch should turn checks off")
	}
	// Installing on its own is the default, and downloads too: the
	// download switch only shows once it is off.
	if !s.cfg.AutoInstallUpdates {
		t.Fatal("automatic install should be on by default")
	}
	if strings.Contains(texts(root), "Download updates automatically|") {
		t.Error("the download switch should be hidden while automatic install is on")
	}
	if !strings.Contains(texts(root), "Downloads, installs and restarts the app|") {
		t.Error("automatic install must say it restarts the app")
	}
	switch_after(root, "Install updates automatically").Tapped(nil)
	if s.cfg.AutoInstallUpdates {
		t.Error("auto install switch should turn automatic install off")
	}
	switch_after(root, "Download updates automatically").Tapped(nil)
	if !s.cfg.AutoDownloadUpdates {
		t.Error("auto download switch should turn downloads on")
	}
	if !strings.Contains(texts(root), "Asks before installing|") {
		t.Error("auto download must say it asks before installing")
	}
}

func TestAboutPane_UpdateStates(t *testing.T) {
	sync_seams(t)
	at := time.Date(2026, 12, 3, 10, 0, 0, 0, time.Local)
	fixed_now(t, at)
	fake := &fake_updates{snap: updater.Snapshot{State: updater.StateIdle, Current: "1.0.0"}}
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	s.extras.Updates = fake
	fake.listener = func(updater.Snapshot) { s.refresh_updates() }
	root := shown(t, s, pane_about)

	if !strings.Contains(texts(root), "Not checked yet|") {
		t.Errorf("idle: %s", texts(root))
	}
	button(root, "Check now").Tapped(nil)
	if fake.checks != 1 {
		t.Error("Check now should check")
	}

	fake.set(updater.Snapshot{State: updater.StateChecking})
	if !strings.Contains(texts(root), "Checking for updates…|") {
		t.Errorf("checking: %s", texts(root))
	}

	fake.set(updater.Snapshot{State: updater.StateUpToDate, CheckedAt: at.Add(-5 * time.Minute)})
	if !strings.Contains(texts(root), "You're up to date|Checked 5 min ago|") {
		t.Errorf("up to date: %s", texts(root))
	}

	fake.set(updater.Snapshot{State: updater.StateAvailable, Current: "1.0.0", Latest: "v1.1.0",
		CanInstall: true, ReleaseURL: "https://example.com/r"})
	if !strings.Contains(texts(root), "Version 1.1.0 is available|You have 1.0.0|") {
		t.Errorf("available: %s", texts(root))
	}
	button(root, "Download").Tapped(nil)
	if fake.downloads != 1 {
		t.Error("Download should download")
	}
	button(root, "What's new in 1.1.0").Tapped(nil)

	fake.set(updater.Snapshot{State: updater.StateAvailable, Latest: "v1.1.0"})
	if !strings.Contains(texts(root), "Download it from the releases page|") {
		t.Errorf("no asset: %s", texts(root))
	}
	button(root, "Open releases").Tapped(nil)

	// Installed with a package manager: no download, the command to run.
	fake.set(updater.Snapshot{State: updater.StateAvailable, Latest: "v1.1.0", ReleaseURL: "https://example.com/r",
		ManagedBy: "Scoop", UpdateCommand: "scoop update youre-missing-a-meeting"})
	if !strings.Contains(texts(root), "Version 1.1.0 is available|Installed with Scoop: update it there|") ||
		!strings.Contains(texts(root), "To update, run: scoop update youre-missing-a-meeting") {
		t.Errorf("package manager: %s", texts(root))
	}
	if button(root, "Download") != nil || button(root, "Open releases") != nil {
		t.Errorf("package manager install offers a download: %s", texts(root))
	}

	fake.set(updater.Snapshot{State: updater.StateDownloading, Latest: "v1.1.0", Progress: 0.42})
	if !strings.Contains(texts(root), "Downloading 1.1.0|42%|") {
		t.Errorf("downloading: %s", texts(root))
	}

	fake.set(updater.Snapshot{State: updater.StateReady, Latest: "v1.1.0"})
	if !strings.Contains(texts(root), "Update ready: 1.1.0|Installing restarts the app|") {
		t.Errorf("ready: %s", texts(root))
	}
	var answer func(bool)
	old_confirm := show_confirm
	show_confirm = func(_, _ string, cb func(bool), _ fyne.Window) { answer = cb }
	t.Cleanup(func() { show_confirm = old_confirm })
	button(root, "Install").Tapped(nil)
	answer(false)
	if fake.installs != 0 {
		t.Error("declining must not install")
	}
	answer(true)
	if fake.installs != 1 {
		t.Error("confirming should install")
	}

	// A check that failed while the update was ready keeps it, and warns
	// that it may not be the newest (#210).
	fake.set(updater.Snapshot{State: updater.StateReady, Latest: "v1.1.0", CheckErr: "Couldn't check for a newer update."})
	if got := texts(root); !strings.Contains(got, "Update ready: 1.1.0|A check for a newer update failed|") ||
		!strings.Contains(got, "Couldn't check for a newer update.|") {
		t.Errorf("ready after a failed check: %s", got)
	}
	button(root, "Check again").Tapped(nil)
	if fake.checks != 2 {
		t.Errorf("Check again should check (checks %d)", fake.checks)
	}

	fake.set(updater.Snapshot{State: updater.StateReady, Latest: "v1.1.0", Err: "Couldn't install the update: nope"})
	got := texts(root)
	if !strings.Contains(got, "Couldn't install 1.1.0|Install it from the releases page|") || !strings.Contains(got, "Couldn't install the update: nope|") {
		t.Errorf("install failed: %s", got)
	}

	fake.set(updater.Snapshot{State: updater.StateFailed, Latest: "v1.1.0", CanInstall: true, Err: "bad"})
	if !strings.Contains(texts(root), "Couldn't download 1.1.0|") {
		t.Errorf("download failed: %s", texts(root))
	}
	button(root, "Try again").Tapped(nil)
	if fake.downloads != 2 {
		t.Error("Try again after a failed download should download")
	}

	fake.set(updater.Snapshot{State: updater.StateFailed, Err: "offline"})
	if !strings.Contains(texts(root), "Couldn't check for updates|") {
		t.Errorf("check failed: %s", texts(root))
	}
	button(root, "Try again").Tapped(nil)
	if fake.checks != 3 { // Check now, Check again above, and this one
		t.Error("Try again after a failed check should check")
	}

	// Progress on another pane does not touch the About pane.
	s.show_pane(pane_general)
	fake.set(updater.Snapshot{State: updater.StateChecking})
}

func TestCheckedLabel(t *testing.T) {
	at := time.Date(2026, 12, 3, 15, 30, 0, 0, time.Local)
	cases := []struct {
		when time.Time
		want string
	}{
		{time.Time{}, "Not checked yet"},
		{at.Add(-10 * time.Second), "Checked just now"},
		{at.Add(-59 * time.Minute), "Checked 59 min ago"},
		{time.Date(2026, 12, 3, 9, 5, 0, 0, time.Local), "Checked today at 9:05 AM"},
		{time.Date(2026, 11, 30, 9, 5, 0, 0, time.Local), "Checked Mon 30 Nov"},
	}
	for _, c := range cases {
		if got := checked_label(c.when, at); got != c.want {
			t.Errorf("checked_label(%v) = %q, want %q", c.when, got, c.want)
		}
	}
	use_24h(t)
	if got := checked_label(time.Date(2026, 12, 3, 9, 5, 0, 0, time.Local), at); got != "Checked today at 09:05" {
		t.Errorf("24-hour: %q", got)
	}
}

// use_24h switches to 24-hour times until the test ends.
func use_24h(t *testing.T) {
	t.Helper()
	clockfmt.Set24h(true)
	t.Cleanup(func() { clockfmt.Set24h(false) })
}

func TestShow_AboutWithUpdatesAndNavigator(t *testing.T) {
	sync_seams(t)
	a := new_themed_app()
	defer a.Quit()
	fake := &fake_updates{snap: updater.Snapshot{State: updater.StateIdle}}
	nav := &Navigator{}
	closed := false
	var saved []config.Settings
	win := ShowWithExtras(a, sample_settings(), func(c config.Settings) error {
		saved = append(saved, c)
		return nil
	}, Extras{Updates: fake, Navigator: nav, OnClosed: func() { closed = true }})

	nav.ShowAbout()
	fake.set(updater.Snapshot{State: updater.StateChecking})
	content := win.Content()
	if !strings.Contains(texts(content), "Checking for updates…|") {
		t.Errorf("navigator should show About with live status: %s", texts(content))
	}

	// A change still waiting to save is saved on close, then OnClosed runs.
	switch_after(content, "Install updates automatically").Tapped(nil)
	win.Close()
	if !closed {
		t.Error("OnClosed should run")
	}
	if !fake.stopped {
		t.Error("closing should stop update notifications")
	}
	if len(saved) == 0 || saved[len(saved)-1].AutoInstallUpdates {
		t.Error("pending change should be saved on close")
	}
	nav.ShowAbout() // no window: does nothing
	var nil_nav *Navigator
	nil_nav.ShowAbout()
}

func TestShowConfirm_Default(t *testing.T) {
	a := new_themed_app()
	defer a.Quit()
	win := a.NewWindow("t")
	win.Resize(fyne.NewSize(400, 300))
	show_confirm("Install update", "body", func(bool) {}, win)
	if win.Canvas().Overlays().Top() == nil {
		t.Error("show_confirm put no dialog on the window")
	}
}
