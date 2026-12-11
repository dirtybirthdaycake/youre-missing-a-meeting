package settings

import (
	"runtime"
	"testing"
	"weak"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// drop_renderers has Fyne destroy the renderers of every widget under root
// when t ends, as the desktop driver does for a closed window and for
// widgets that have gone off screen. The test driver never does, so call it
// for every pane built before it is replaced.
func drop_renderers(t *testing.T, root fyne.CanvasObject) {
	for _, o := range all_objects(root) {
		if wid, ok := o.(fyne.Widget); ok {
			test.TempWidgetRenderer(t, wid)
		}
	}
}

// open_and_close opens Settings, expands every calendar and webhook row,
// visits General, and closes it. It returns a weak pointer to the window's state.
func open_and_close(t *testing.T, a fyne.App) weak.Pointer[state] {
	var ref weak.Pointer[state]
	t.Run("open", func(t *testing.T) {
		cfg := sample_settings()
		cfg.Webhooks = append(cfg.Webhooks, config.WebhookConfig{URL: "chat://tok", Format: config.FormatApprise})
		s := show_settings(a, cfg, func(config.Settings) error { return nil }, Extras{})
		ref = weak.Make(s)
		drop_renderers(t, s.win.Content())
		for i := range s.cfg.Calendars {
			s.open_cals[i] = true
		}
		s.rebuild_pane()
		drop_renderers(t, s.win.Content())
		s.show_pane(pane_webhooks)
		drop_renderers(t, s.win.Content())
		for i := range s.cfg.Webhooks {
			s.open_hooks[i] = true
		}
		s.rebuild_pane()
		drop_renderers(t, s.win.Content())
		s.show_pane(pane_general)
		drop_renderers(t, s.win.Content())
		s.win.Close()
	})
	return ref
}

// heap_mb returns the live heap after a full collection, in MiB.
func heap_mb() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc >> 20
}

// max_heap_growth_mb is how far the live heap may grow over the open and
// close cycles after the first. Fyne 2.8.3 grows it by a few MiB in all;
// Fyne 2.8.4 parsed the fonts again for every theme override and grew it by
// about 60 MiB a cycle, which ran Windows CI out of memory.
const max_heap_growth_mb = 64

// Fyne keeps every non-widget object under a theme override in a global map
// for the life of the process, and each entry reached the pane through its
// override and an Entry's callbacks. Closing Settings must let go of it, so
// opening and closing it repeatedly does not grow memory (#202).
func TestSettings_OpenClose50TimesKeepsMemoryStable(t *testing.T) {
	use_fake_catalog(t, fake_services())
	sync_seams(t)
	a := new_themed_app()
	defer a.Quit()
	var refs []weak.Pointer[state]
	refs = append(refs, open_and_close(t, a))
	base := heap_mb()
	for i := 1; i < 50; i++ {
		refs = append(refs, open_and_close(t, a))
		if i%10 != 0 {
			continue
		}
		// Stop early, before a leak exhausts the runner's memory.
		if now := heap_mb(); now > base+max_heap_growth_mb {
			t.Fatalf("the heap grew from %d to %d MiB over %d open and close cycles", base, now, i)
		}
	}
	runtime.GC()
	runtime.GC()
	alive := 0
	for _, r := range refs {
		if r.Value() != nil {
			alive++
		}
	}
	// The last window released may still be held by the one stand-in
	// object all released overrides share.
	if alive > 1 {
		t.Errorf("%d of 50 closed settings windows are still in memory", alive)
	}
}
