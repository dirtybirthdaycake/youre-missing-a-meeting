//go:build preview

// Package preview renders the UI to PNG files for visual review against the
// design mockup. Run with:
//
//	YMM_PREVIEW_DIR=/some/dir go test -tags preview ./internal/ui/preview/
package preview

import (
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"
	fynetheme "fyne.io/fyne/v2/theme"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// forced pins the theme to one variant regardless of the OS setting.
type forced struct {
	fyne.Theme
	variant fyne.ThemeVariant
}

func (f forced) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return f.Theme.Color(n, f.variant)
}

var variants = map[string]fyne.ThemeVariant{"light": fynetheme.VariantLight, "dark": fynetheme.VariantDark}

// render builds content with build (after the theme is set, so widgets read
// the right tokens), lays it out at size and writes name-<variant>.png.
func render(t *testing.T, name string, size fyne.Size, build func() fyne.CanvasObject) {
	dir := os.Getenv("YMM_PREVIEW_DIR")
	if dir == "" {
		t.Skip("YMM_PREVIEW_DIR not set")
	}
	for vname, v := range variants {
		test.NewTempApp(t)
		th := forced{Theme: theme.New(), variant: v}
		fyne.CurrentApp().Settings().SetTheme(th)
		c := software.NewCanvas()
		c.SetPadded(false)
		c.SetScale(2)
		c.SetContent(build())
		if size.Height == 0 {
			size.Height = c.Content().MinSize().Height
		}
		c.Resize(size)
		img := software.RenderCanvas(c, th)
		f, err := os.Create(filepath.Join(dir, name+"-"+vname+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}

func bg(obj fyne.CanvasObject) fyne.CanvasObject {
	return container.NewPadded(obj)
}
