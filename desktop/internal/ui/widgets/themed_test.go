package widgets

import (
	"runtime"
	"testing"
	"weak"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// tree_payload stands for the rest of a pane that an entry's callback
// reaches.
type tree_payload struct{ data [1 << 16]byte }

// A Themed object applies its theme when made and not on each refresh: a
// refresh would clear Fyne's caches once per widget under it (#202).
func TestThemed_RefreshDoesNotApplyTheThemeAgain(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	e := widget.NewEntry()
	th := NewThemed(e, a.Settings().Theme())
	w := test.NewWindow(th)
	defer w.Close()
	walks := ThemeWalks()
	th.Refresh()
	e.SetText("typed")
	if got := ThemeWalks() - walks; got != 0 {
		t.Errorf("a refresh applied the theme %d times", got)
	}
	if th.Content() != e {
		t.Error("content")
	}
}

// Fyne never frees the non-widget objects it records under an override.
// Each reached the override, its entry and the entry's callbacks, so a
// dropped tree stayed in memory. Release cuts that link (#202).
func TestThemeScope_ReleaseLetsGoOfTheTree(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	var refs []weak.Pointer[tree_payload]
	for range 50 {
		t.Run("build", func(t *testing.T) {
			payload := &tree_payload{}
			refs = append(refs, weak.Make(payload))
			scope := &ThemeScope{}
			scope.Build(func() {
				e := widget.NewEntry()
				e.OnChanged = func(string) { payload.data[0]++ }
				NewThemed(e, a.Settings().Theme())
				// Fyne destroys the renderers of widgets that leave the
				// screen; that frees their own entries in its map.
				test.TempWidgetRenderer(t, e)
				for _, o := range test.TempWidgetRenderer(t, e).Objects() {
					if wid, ok := o.(fyne.Widget); ok {
						test.TempWidgetRenderer(t, wid)
					}
				}
			})
			scope.Release()
		})
	}
	runtime.GC()
	runtime.GC()
	alive := 0
	for _, r := range refs {
		if r.Value() != nil {
			alive++
		}
	}
	if alive > 1 {
		t.Errorf("%d of 50 released trees are still in memory", alive)
	}
}
