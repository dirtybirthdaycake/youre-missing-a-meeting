package tray

import (
	"runtime"
	"testing"
	"time"

	"fyne.io/fyne/v2"
)

// Performance coverage for the tray while the popover is hidden or open
// (#183). Run with: go test ./internal/tray -run '^$' -bench . -benchmem

// The 30-second periodic refresh with the popover hidden: only the icon is
// checked, and the native menu is left alone.
func BenchmarkManager_RefreshIdleHidden(b *testing.B) {
	f := new_fake(b)
	m := New(f, idle_engine(b), Options{})
	menus := f.menus
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.rebuild()
	}
	b.StopTimer()
	if f.menus != menus {
		b.Fatalf("an idle refresh rebuilt the native menu %d times", f.menus-menus)
	}
}

// The same refresh with the popover open, which also checks whether the
// popover needs a rebuild.
func BenchmarkManager_RefreshIdleOpen(b *testing.B) {
	f := new_fake(b)
	m := New(f, idle_engine(b), Options{})
	m.show_popover()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.rebuild()
		m.pop.UpdateIfChanged()
	}
	b.StopTimer()
	m.hide_popover()
}

// Opening and closing the popover: the interactive cost of a tray click.
func BenchmarkManager_ShowHidePopover(b *testing.B) {
	f := new_fake(b)
	m := New(f, idle_engine(b), Options{})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.show_popover()
		m.hide_popover()
	}
}

// The popover's one-second ticker must stop as soon as the popover hides,
// however it hides, and opening and closing it must not leave goroutines
// behind.
func TestManager_PopoverTickerStopsWhenHidden(t *testing.T) {
	f := new_fake(t)
	m := New(f, idle_engine(t), Options{})

	hides := map[string]func(){
		"tray click": m.toggle_popover,
		"escape": func() {
			m.pop_win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyEscape})
		},
		"focus loss": func() {
			// What SetOnExitedForeground runs.
			m.hide_popover()
			m.pop_hid_at = time.Now()
		},
	}
	for name, hide := range hides {
		m.pop_hid_at = time.Time{}
		m.show_popover()
		stop := m.pop_stop
		if stop == nil {
			t.Fatalf("%s: an open popover has no ticker", name)
		}
		hide()
		if m.pop_visible {
			t.Fatalf("%s: the popover is still visible", name)
		}
		select {
		case <-stop:
		default:
			t.Errorf("%s: the ticker was not stopped", name)
		}
		if m.pop_stop != nil {
			t.Errorf("%s: a stale ticker is still recorded", name)
		}
	}

	before := runtime.NumGoroutine()
	for i := 0; i < 50; i++ {
		m.show_popover()
		m.hide_popover()
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before+2 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before+2 {
		t.Errorf("50 open/close cycles left %d goroutines running", n-before)
	}
}
