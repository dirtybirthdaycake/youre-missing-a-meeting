package settings

import (
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// Undo expiry removes only the bar. It used to rebuild the pane, which lost
// focus and scrolled to the top (#205).
func TestUndoExpiry_DoesNotRebuildPane(t *testing.T) {
	timers := sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	root := shown(t, s, pane_calendars)
	// Row editors are made on first expand.
	of_type[*w.ExpandableRow](root)[0].SetOpen(true)

	button(root, "Remove").Tapped(nil)
	scroll := s.pane_scroll
	if scroll == nil || !strings.Contains(texts(s.pane_host), "Removed") {
		t.Fatalf("undo bar missing: %s", texts(s.pane_host))
	}
	for _, f := range *timers {
		f()
	}
	if s.pane_scroll != scroll || s.pane_host.Objects[0] != fyne.CanvasObject(scroll) {
		t.Error("undo expiry rebuilt the pane")
	}
	if strings.Contains(texts(s.pane_host), "Removed") {
		t.Error("the undo bar should be gone")
	}
}

func TestRebuildPane_KeepsScrollOffset(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	s.win.SetContent(s.pane_host)
	s.win.Resize(fyne.NewSize(window_width, 120))
	s.pane = pane_calendars
	s.rebuild_pane()
	s.pane_scroll.Offset = fyne.NewPos(0, 40)

	s.rebuild_pane()
	if got := s.pane_scroll.Offset.Y; got != 40 {
		t.Errorf("offset after a rebuild = %v, want 40", got)
	}

	s.show_pane(pane_alerts)
	if got := s.pane_scroll.Offset.Y; got != 0 {
		t.Errorf("a pane that is opened starts at the top, got %v", got)
	}
}

// Quit must wait for a save that is running (#205).
func TestSaver_WaitCoversSaveInFlight(t *testing.T) {
	old_async, old_ui, old_after := run_async, run_on_ui, after
	t.Cleanup(func() { run_async, run_on_ui, after = old_async, old_ui, old_after })
	run_async = func(f func()) { go f() }
	run_on_ui = func(f func()) {}
	after = func(time.Duration, func()) {}

	var mu sync.Mutex
	finished := false
	gate := make(chan struct{})
	s := new_test_state(t, sample_settings(), func(config.Settings) error {
		<-gate
		mu.Lock()
		finished = true
		mu.Unlock()
		return nil
	})
	s.changed()
	s.saver.flush()

	waited := make(chan struct{})
	go func() { s.saver.wait(); close(waited) }()
	select {
	case <-waited:
		t.Fatal("wait returned while a save was running")
	case <-time.After(50 * time.Millisecond):
	}
	close(gate)
	select {
	case <-waited:
	case <-time.After(2 * time.Second):
		t.Fatal("wait did not return after the save finished")
	}
	mu.Lock()
	defer mu.Unlock()
	if !finished {
		t.Error("the save had not finished")
	}
}
