package theme

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	fynetheme "fyne.io/fyne/v2/theme"
)

func TestColor_TokensDifferByVariant(t *testing.T) {
	th := New()
	names := []fyne.ThemeColorName{
		fynetheme.ColorNameBackground, fynetheme.ColorNameForeground, fynetheme.ColorNamePrimary,
		fynetheme.ColorNameForegroundOnPrimary, fynetheme.ColorNameHover, fynetheme.ColorNameSeparator,
		ColorSurface2, ColorSurface3, ColorFg2, ColorFg3, ColorAlert, ColorAlertSoft, ColorOk,
	}
	for _, n := range names {
		l := th.Color(n, fynetheme.VariantLight)
		d := th.Color(n, fynetheme.VariantDark)
		if l == d {
			t.Errorf("%s: light and dark are identical (%v)", n, l)
		}
	}
	if th.Color(fynetheme.ColorNameBackground, fynetheme.VariantLight) != light_palette.surface {
		t.Error("light background must be the surface token")
	}
	if th.Color(fynetheme.ColorNamePrimary, fynetheme.VariantDark) != dark_palette.ink {
		t.Error("dark primary must be the ink token")
	}
}

func TestFont_Roles(t *testing.T) {
	th := New()
	if th.Font(fyne.TextStyle{}) != font_regular {
		t.Error("regular text must use Inter Regular")
	}
	if th.Font(fyne.TextStyle{Bold: true}) != font_semibold {
		t.Error("bold text must use Inter SemiBold")
	}
	if th.Font(fyne.TextStyle{Monospace: true}) != font_mono {
		t.Error("monospace text must use JetBrains Mono")
	}
}

func TestSize_TypeScale(t *testing.T) {
	th := New()
	cases := map[fyne.ThemeSizeName]float32{
		fynetheme.SizeNameText:           14,
		fynetheme.SizeNameHeadingText:    15,
		fynetheme.SizeNameSubHeadingText: 13,
		fynetheme.SizeNameCaptionText:    12,
		fynetheme.SizeNameInputRadius:    8,
	}
	for n, want := range cases {
		if got := th.Size(n); got != want {
			t.Errorf("%s = %v, want %v", n, got, want)
		}
	}
}

func TestIcon_UsesTokenColor(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(New())
	res := Icon(IconRefresh, ColorAlert)
	if !strings.Contains(string(res.Content()), color_hex(Color(ColorAlert))) {
		t.Errorf("icon not drawn in the alert color: %s", res.Content())
	}
	if Icon(IconRefresh, ColorAlert) != res {
		t.Error("icons should be cached")
	}
	for name := range icon_bodies {
		if !strings.Contains(string(Icon(name, ColorFg).Content()), "<svg") {
			t.Errorf("icon %s is not an SVG", name)
		}
	}
}
