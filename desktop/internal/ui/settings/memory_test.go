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
	for range 50 {
		refs = append(refs, open_and_close(t, a))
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
