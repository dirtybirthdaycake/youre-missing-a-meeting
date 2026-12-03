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

func TestColor_EveryNameResolves(t *testing.T) {
	th := New()
	names := []fyne.ThemeColorName{
		ColorSurface, ColorSurface2, ColorSurface3, ColorLine, ColorFg, ColorFg2, ColorFg3,
		ColorInk, ColorInkFg, ColorAlert, ColorAlertSoft, ColorOk,
		fynetheme.ColorNameBackground, fynetheme.ColorNameButton, fynetheme.ColorNameDisabledButton,
		fynetheme.ColorNameDisabled, fynetheme.ColorNameError, fynetheme.ColorNameFocus,
		fynetheme.ColorNameForeground, fynetheme.ColorNameForegroundOnError, fynetheme.ColorNameForegroundOnPrimary,
		fynetheme.ColorNameForegroundOnSuccess, fynetheme.ColorNameHeaderBackground, fynetheme.ColorNameHover,
		fynetheme.ColorNameHyperlink, fynetheme.ColorNameInputBackground, fynetheme.ColorNameInputBorder,
		fynetheme.ColorNameMenuBackground, fynetheme.ColorNameOverlayBackground, fynetheme.ColorNamePlaceHolder,
		fynetheme.ColorNamePressed, fynetheme.ColorNamePrimary, fynetheme.ColorNameScrollBar,
		fynetheme.ColorNameScrollBarBackground, fynetheme.ColorNameSelection, fynetheme.ColorNameSeparator,
		fynetheme.ColorNameShadow, fynetheme.ColorNameSuccess, fynetheme.ColorNameWarning,
		fynetheme.ColorNameInnerWindowBorder, fynetheme.ColorNameInnerWindowBorderInactive,
		fynetheme.ColorNameForegroundOnWarning, // falls through to the Fyne default
	}
	for _, v := range []fyne.ThemeVariant{fynetheme.VariantLight, fynetheme.VariantDark} {
		for _, n := range names {
			if th.Color(n, v) == nil {
				t.Errorf("%s has no color", n)
			}
		}
	}
	if th.Color(fynetheme.ColorNameWarning, fynetheme.VariantLight) != light_palette.alert {
		t.Error("warnings use the alert token")
	}
}

func TestSize_EveryNameResolves(t *testing.T) {
	th := New()
	names := map[fyne.ThemeSizeName]float32{
		fynetheme.SizeNamePadding:            4,
		fynetheme.SizeNameInnerPadding:       8,
		fynetheme.SizeNameLineSpacing:        4,
		fynetheme.SizeNameInlineIcon:         16,
		fynetheme.SizeNameInputBorder:        1,
		fynetheme.SizeNameSeparatorThickness: 1,
		fynetheme.SizeNameSelectionRadius:    RadiusControl,
		fynetheme.SizeNameButtonRadius:       RadiusControl,
		fynetheme.SizeNameMenuRadius:         RadiusControl,
		fynetheme.SizeNameCardRadius:         RadiusCard,
		fynetheme.SizeNamePopupRadius:        RadiusCard,
		fynetheme.SizeNameDialogRadius:       RadiusCard,
		fynetheme.SizeNameScrollBar:          8,
		fynetheme.SizeNameScrollBarSmall:     3,
		fynetheme.SizeNameScrollBarRadius:    4,
	}
	for n, want := range names {
		if got := th.Size(n); got != want {
			t.Errorf("%s = %v, want %v", n, got, want)
		}
	}
	if th.Size(fynetheme.SizeNameWindowTitleBarHeight) != fynetheme.DefaultTheme().Size(fynetheme.SizeNameWindowTitleBarHeight) {
		t.Error("unknown sizes fall back to the Fyne default")
	}
}

func TestFont_SymbolAndIconsFallBack(t *testing.T) {
	th := New()
	if th.Font(fyne.TextStyle{Symbol: true}) != fynetheme.DefaultTheme().Font(fyne.TextStyle{Symbol: true}) {
		t.Error("symbol text uses the Fyne symbol font")
	}
	if th.Icon(fynetheme.IconNameCancel) == nil {
		t.Error("stock icons fall back to Fyne")
	}
}
