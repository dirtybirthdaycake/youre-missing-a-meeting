// Package theme is the app's visual design language as a Fyne theme: the
// color tokens, type scale and sizes from docs/design/ui-design-language.md.
package theme

import (
	_ "embed"
	"image/color"

	"fyne.io/fyne/v2"
	fynetheme "fyne.io/fyne/v2/theme"
)

// Custom color names for tokens Fyne has no name for. Read them with Color.
const (
	ColorSurface   fyne.ThemeColorName = "ymm.surface"
	ColorSurface2  fyne.ThemeColorName = "ymm.surface2"
	ColorSurface3  fyne.ThemeColorName = "ymm.surface3"
	ColorLine      fyne.ThemeColorName = "ymm.line"
	ColorFg        fyne.ThemeColorName = "ymm.fg"
	ColorFg2       fyne.ThemeColorName = "ymm.fg2"
	ColorFg3       fyne.ThemeColorName = "ymm.fg3"
	ColorInk       fyne.ThemeColorName = "ymm.ink"
	ColorInkFg     fyne.ThemeColorName = "ymm.inkfg"
	ColorAlert     fyne.ThemeColorName = "ymm.alert"
	ColorAlertSoft fyne.ThemeColorName = "ymm.alertsoft"
	ColorOk        fyne.ThemeColorName = "ymm.ok"
)

// Sizes from section 4 of the design language that Fyne has no name for.
const (
	RadiusWindow  float32 = 12
	RadiusCard    float32 = 10
	RadiusControl float32 = 8

	HeightButton   float32 = 32
	HeightInput    float32 = 34
	HeightChip     float32 = 28
	HeightRowSmall float32 = 40
	HeightRow      float32 = 48

	TextTitle   float32 = 15
	TextBody    float32 = 14
	TextSmall   float32 = 13
	TextCaption float32 = 12
	TextCount   float32 = 22
)

type palette struct {
	surface, surface_2, surface_3, line                color.NRGBA
	fg, fg_2, fg_3, ink, ink_fg, alert, alert_soft, ok color.NRGBA
	shadow                                             color.NRGBA
}

func hex(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16 & 0xff), G: uint8(v >> 8 & 0xff), B: uint8(v & 0xff), A: 0xff}
}

func with_alpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

var light_palette = palette{
	surface:    hex(0xffffff),
	surface_2:  hex(0xf4f4f5),
	surface_3:  hex(0xebebed),
	line:       hex(0xe2e2e5),
	fg:         hex(0x18181b),
	fg_2:       hex(0x52525b),
	fg_3:       hex(0x8a8a93),
	ink:        hex(0x18181b),
	ink_fg:     hex(0xffffff),
	alert:      hex(0xe5484d),
	alert_soft: hex(0xfdecec),
	ok:         hex(0x2f9e6a),
	shadow:     color.NRGBA{A: 0x1a},
}

var dark_palette = palette{
	surface:    hex(0x1c1c1f),
	surface_2:  hex(0x252528),
	surface_3:  hex(0x2e2e32),
	line:       hex(0x313135),
	fg:         hex(0xededef),
	fg_2:       hex(0xa1a1aa),
	fg_3:       hex(0x71717a),
	ink:        hex(0xededef),
	ink_fg:     hex(0x18181b),
	alert:      hex(0xff6369),
	alert_soft: hex(0x3a1d1f),
	ok:         hex(0x4cc38a),
	shadow:     color.NRGBA{A: 0x80},
}

//go:embed fonts/Inter-Regular.ttf
var inter_regular []byte

//go:embed fonts/Inter-SemiBold.ttf
var inter_semibold []byte

//go:embed fonts/JetBrainsMono-Medium.ttf
var mono_medium []byte

var (
	font_regular  = fyne.NewStaticResource("Inter-Regular.ttf", inter_regular)
	font_semibold = fyne.NewStaticResource("Inter-SemiBold.ttf", inter_semibold)
	font_mono     = fyne.NewStaticResource("JetBrainsMono-Medium.ttf", mono_medium)
)

// ymm_theme implements fyne.Theme. The variant passed in by Fyne follows the
// OS light/dark setting; there is deliberately no manual override.
type ymm_theme struct{}

// New returns the app theme.
func New() fyne.Theme {
	return ymm_theme{}
}

func palette_for(v fyne.ThemeVariant) palette {
	if v == fynetheme.VariantDark {
		return dark_palette
	}
	return light_palette
}

func (ymm_theme) Color(name fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	p := palette_for(v)
	switch name {
	case ColorSurface, fynetheme.ColorNameBackground, fynetheme.ColorNameInputBackground,
		fynetheme.ColorNameMenuBackground, fynetheme.ColorNameOverlayBackground,
		fynetheme.ColorNameButton, fynetheme.ColorNameHeaderBackground:
		return p.surface
	case ColorSurface2, fynetheme.ColorNameHover:
		return p.surface_2
	case ColorSurface3, fynetheme.ColorNamePressed, fynetheme.ColorNameDisabledButton:
		return p.surface_3
	case ColorLine, fynetheme.ColorNameSeparator, fynetheme.ColorNameInputBorder,
		fynetheme.ColorNameScrollBarBackground:
		return p.line
	case ColorFg, fynetheme.ColorNameForeground, fynetheme.ColorNameHyperlink:
		return p.fg
	case ColorFg2:
		return p.fg_2
	case ColorFg3, fynetheme.ColorNamePlaceHolder, fynetheme.ColorNameDisabled:
		return p.fg_3
	case ColorInk, fynetheme.ColorNamePrimary:
		return p.ink
	case ColorInkFg, fynetheme.ColorNameForegroundOnPrimary,
		fynetheme.ColorNameForegroundOnError, fynetheme.ColorNameForegroundOnSuccess:
		return p.ink_fg
	case ColorAlert, fynetheme.ColorNameError:
		return p.alert
	case ColorAlertSoft:
		return p.alert_soft
	case ColorOk, fynetheme.ColorNameSuccess:
		return p.ok
	case fynetheme.ColorNameWarning:
		return p.alert
	case fynetheme.ColorNameFocus:
		return with_alpha(p.fg_2, 0x66)
	case fynetheme.ColorNameSelection:
		return with_alpha(p.fg, 0x1f)
	case fynetheme.ColorNameScrollBar:
		return with_alpha(p.fg_3, 0x99)
	case fynetheme.ColorNameShadow:
		return p.shadow
	case fynetheme.ColorNameInnerWindowBorder, fynetheme.ColorNameInnerWindowBorderInactive:
		return p.line
	}
	return fynetheme.DefaultTheme().Color(name, v)
}

func (ymm_theme) Font(style fyne.TextStyle) fyne.Resource {
	if style.Symbol {
		return fynetheme.DefaultTheme().Font(style)
	}
	if style.Monospace {
		return font_mono
	}
	if style.Bold {
		return font_semibold
	}
	return font_regular
}

func (ymm_theme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return fynetheme.DefaultTheme().Icon(name)
}

func (ymm_theme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case fynetheme.SizeNameText:
		return TextBody
	case fynetheme.SizeNameHeadingText:
		return TextTitle
	case fynetheme.SizeNameSubHeadingText:
		return TextSmall
	case fynetheme.SizeNameCaptionText:
		return TextCaption
	case fynetheme.SizeNamePadding:
		return 4
	case fynetheme.SizeNameInnerPadding:
		return 8
	case fynetheme.SizeNameLineSpacing:
		return 4
	case fynetheme.SizeNameInlineIcon:
		return 16
	case fynetheme.SizeNameInputBorder, fynetheme.SizeNameSeparatorThickness:
		return 1
	case fynetheme.SizeNameInputRadius, fynetheme.SizeNameSelectionRadius,
		fynetheme.SizeNameButtonRadius, fynetheme.SizeNameMenuRadius:
		return RadiusControl
	case fynetheme.SizeNameCardRadius, fynetheme.SizeNamePopupRadius, fynetheme.SizeNameDialogRadius:
		return RadiusCard
	case fynetheme.SizeNameScrollBar:
		return 8
	case fynetheme.SizeNameScrollBarSmall:
		return 3
	case fynetheme.SizeNameScrollBarRadius:
		return 4
	}
	return fynetheme.DefaultTheme().Size(name)
}

// Color returns a token for the current app theme and variant.
func Color(name fyne.ThemeColorName) color.Color {
	return fynetheme.Color(name)
}
