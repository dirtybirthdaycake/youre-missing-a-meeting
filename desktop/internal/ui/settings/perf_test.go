package settings

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/updater"
)

// Performance coverage for the settings window (#183). An open settings
// window has no timers or polling of its own: it does work when the user
// edits something, when an autosave or undo timer the edit started fires, and
// when the updater reports. These benchmarks measure each of those, and the
// tests below pin that a report which changes nothing, or arrives after the
// window has closed, does no UI work.
//
// Run with: go test ./internal/ui/settings -run '^$' -bench . -benchmem

func no_save(config.Settings) error { return nil }

// Building each pane: what opening the window or switching panes costs.
func BenchmarkSettings_ShowPane(b *testing.B) {
	for _, pane := range []string{pane_calendars, pane_alerts, pane_general, pane_webhooks, pane_about} {
		b.Run(pane, func(b *testing.B) {
			sync_seams(b)
			s := new_test_state(b, sample_settings(), no_save)
			s.win.SetContent(s.pane_host)
			s.win.Resize(fyne.NewSize(window_width, window_height))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				s.pane = "" // as if coming from another pane, so it is built
				s.show_pane(pane)
			}
		})
	}
}

// Clicking the sidebar item of the pane already on screen, as when the user
// clicks About over and over: it must not build the pane again.
func BenchmarkSettings_ReselectPane(b *testing.B) {
	sync_seams(b)
	a := new_themed_app()
	defer a.Quit()
	s := show_settings(a, sample_settings(), no_save, Extras{})
	defer s.win.Close()
	about_item := s.sidebar[pane_about]
	about_item.Tapped(nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		about_item.Tapped(nil)
	}
}

// Rapid clicks on About keep the pane on screen rather than rebuilding it
// each time, which piled up work and made the window lag. Another pane is
// still built when chosen.
func TestSidebar_ReselectingCurrentPaneDoesNotRebuild(t *testing.T) {
	sync_seams(t)
	a := new_themed_app()
	defer a.Quit()
	s := show_settings(a, sample_settings(), no_save, Extras{})
	defer s.win.Close()

	s.sidebar[pane_about].Tapped(nil)
	about_pane := s.pane_host.Objects[0]
	if !strings.Contains(texts(about_pane), "You're Missing a Meeting|") {
		t.Fatalf("About not shown: %s", texts(about_pane))
	}
	for i := 0; i < 50; i++ {
		s.sidebar[pane_about].Tapped(nil)
	}
	if s.pane_host.Objects[0] != about_pane {
		t.Error("clicking About again rebuilt the About pane")
	}

	s.sidebar[pane_general].Tapped(nil)
	if s.pane_host.Objects[0] == about_pane || s.pane != pane_general {
		t.Error("choosing General did not switch panes")
	}
	s.sidebar[pane_about].Tapped(nil)
	if s.pane_host.Objects[0] == about_pane {
		t.Error("coming back to About should build it again")
	}
}

// A row's detail shown or hidden: the pane is laid out again without a
// refresh of every widget in it (#202).
func BenchmarkSettings_Relayout(b *testing.B) {
	sync_seams(b)
	s := new_test_state(b, sample_settings(), no_save)
	s.win.SetContent(s.pane_host)
	s.win.Resize(fyne.NewSize(window_width, window_height))
	s.open_cals[0] = true
	s.show_pane(pane_calendars)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.relayout()
	}
}

func about_state(b testing.TB, fake *fake_updates) *state {
	s := new_test_state(b, sample_settings(), no_save)
	s.extras.Updates = fake
	s.win.SetContent(s.pane_host)
	s.win.Resize(fyne.NewSize(window_width, window_height))
	s.show_pane(pane_about)
	return s
}

// A download reporting progress: each report sets the percentage in place.
func BenchmarkSettings_UpdateProgress(b *testing.B) {
	sync_seams(b)
	fake := &fake_updates{snap: updater.Snapshot{State: updater.StateDownloading, Latest: "v9.0.0"}}
	s := about_state(b, fake)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fake.snap.Progress = float64(i%100) / 100
		s.refresh_updates()
	}
}

// Reports that pile up before the UI goroutine runs them, or that change
// nothing, all read the same snapshot.
func BenchmarkSettings_UpdateReportUnchanged(b *testing.B) {
	sync_seams(b)
	fake := &fake_updates{snap: updater.Snapshot{State: updater.StateDownloading, Latest: "v9.0.0"}}
	s := about_state(b, fake)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.refresh_updates()
	}
}

// An updater report that changes nothing must leave the Updates group alone.
// A download's progress is set in place, since it reports every percent; any
// other change still redraws the group.
func TestAboutPane_UnchangedUpdateReportDoesNotRedraw(t *testing.T) {
	sync_seams(t)
	fake := &fake_updates{snap: updater.Snapshot{State: updater.StateDownloading, Latest: "v9.0.0"}}
	s := about_state(t, fake)
	first := s.update_host.Objects[0]

	// The service reports the start of a download, then 0% again.
	fake.set(fake.snap)
	s.refresh_updates()
	s.refresh_updates()
	if s.update_host.Objects[0] != first {
		t.Error("a report that changed nothing redrew the Updates group")
	}

	snap := fake.snap
	snap.Progress = 0.42
	fake.snap = snap
	s.refresh_updates()
	if s.update_host.Objects[0] != first {
		t.Error("a progress report rebuilt the Updates group instead of setting the percentage")
	}
	if !strings.Contains(texts(s.update_host), "42%|") {
		t.Errorf("progress not shown: %s", texts(s.update_host))
	}

	snap.State = updater.StateReady
	snap.Progress = 1
	fake.snap = snap
	s.refresh_updates()
	if s.update_host.Objects[0] == first {
		t.Fatal("a finished download did not redraw the Updates group")
	}
	if !strings.Contains(texts(s.update_host), "Update ready") {
		t.Errorf("ready state not shown: %s", texts(s.update_host))
	}
	// A later download starts from a fresh row, not the old percentage text.
	if s.update_progress != nil {
		t.Error("the percentage text of the replaced row is still held")
	}
}

// Once the settings window closes, its updater subscription is stopped and a
// report queued before that does no UI work; nor does an undo timer started
// while it was open.
func TestShow_NoUIWorkAfterClose(t *testing.T) {
	timers := sync_seams(t)
	a := new_themed_app()
	defer a.Quit()
	fake := &fake_updates{snap: updater.Snapshot{State: updater.StateIdle}}
	nav := &Navigator{}
	win := ShowWithExtras(a, sample_settings(), no_save, Extras{Updates: fake, Navigator: nav})
	nav.ShowAbout()
	fake.set(updater.Snapshot{State: updater.StateChecking})
	content := win.Content()
	checking := find_text(content, "Checking for updates…")
	if checking == nil {
		t.Fatalf("About should show the live status: %s", texts(content))
	}
	listener := fake.listener

	// An edit that starts the autosave timer, and a removal that starts the
	// undo timer, both still pending at close.
	nav.show(pane_calendars)
	content = win.Content()
	// Lazy rows don't build their body until expanded (#202).
	rows := of_type[*w.ExpandableRow](content)
	if len(rows) > 0 {
		rows[0].SetOpen(true)
		rows[0].OnToggle(true)
	}
	removed := false
	for _, b := range of_type[*w.Button](content) {
		if b.Label == "Remove" {
			b.OnTapped()
			removed = true
			break
		}
	}
	if !removed || !strings.Contains(texts(content), "Removed ") {
		t.Fatalf("no removal to undo: %s", texts(content))
	}
	if len(*timers) < 2 {
		t.Fatalf("expected autosave and undo timers, got %d", len(*timers))
	}
	nav.ShowAbout()
	checking = find_text(win.Content(), "Checking for updates…")

	win.Close()
	if !fake.stopped {
		t.Fatal("closing should stop update notifications")
	}

	// A report the service sent just before the stop, and the timers.
	fake.snap = updater.Snapshot{State: updater.StateUpToDate}
	listener(fake.snap)
	for _, f := range *timers {
		f()
	}
	if find_text(win.Content(), "You're up to date") != nil {
		t.Error("a report after close redrew the closed window")
	}
	if checking != nil && find_text(win.Content(), "Checking for updates…") != checking {
		t.Error("the closed window's Updates group was rebuilt")
	}
}
