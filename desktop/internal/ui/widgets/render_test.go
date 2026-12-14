package widgets

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// reads_counter counts how often an image reads its resource, which it does
// each time it is refreshed, to parse the SVG again.
type reads_counter struct {
	fyne.Resource
	reads *int
}

func (r *reads_counter) Content() []byte {
	*r.reads++
	return r.Resource.Content()
}

// A refresh that leaves an icon's resource as it was does not draw the icon
// again: hovering a button refreshes it with the same icon.
func TestFnRenderer_RefreshSkipsUnchangedImages(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(theme.New())
	reads := 0
	gear := &reads_counter{Resource: theme.Icon(theme.IconGear, theme.ColorFg), reads: &reads}
	img := canvas.NewImageFromResource(gear)
	r := &fn_renderer{objects: []fyne.CanvasObject{img}}
	win := test.NewTempWindow(t, img)
	win.Resize(fyne.NewSize(32, 32))
	img.Resize(fyne.NewSize(16, 16))

	r.Refresh()
	after_first := reads
	if after_first == 0 {
		t.Fatal("the first refresh did not draw the image")
	}
	for i := 0; i < 5; i++ {
		r.Refresh()
	}
	if reads != after_first {
		t.Errorf("unchanged refreshes read the icon %d more times, want 0", reads-after_first)
	}

	bell := &reads_counter{Resource: theme.Icon(theme.IconBell, theme.ColorFg), reads: &reads}
	img.Resource = bell
	r.Refresh()
	if reads == after_first {
		t.Error("a new icon was not drawn")
	}
}

// Hovering still switches an icon button to its hover color, and back.
func TestIconButton_HoverChangesIconColor(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(theme.New())
	b := NewIconButton(theme.IconGear, nil)
	test.NewTempWindow(t, b)
	icon := test.WidgetRenderer(b).Objects()[1].(*canvas.Image)
	rest := icon.Resource
	b.MouseIn(nil)
	if icon.Resource == rest {
		t.Fatal("hover did not change the icon color")
	}
	b.MouseOut()
	if icon.Resource != rest {
		t.Error("the icon did not go back to its resting color")
	}
}
