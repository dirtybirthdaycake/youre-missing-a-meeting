package widgets

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// Text is a single line of text in one of the type-scale roles, colored by a
// theme token. With Ellipsis set it shrinks to fit its width and ends in "…"
// instead of pushing the layout wider (design language section 3).
type Text struct {
	widget.BaseWidget
	Text     string
	TextSize float32
	Token    fyne.ThemeColorName
	Bold     bool
	Mono     bool
	Ellipsis bool
	Upper    bool
	Align    fyne.TextAlign
	// HideEmpty hides the widget (taking no space) while Text is "".
	HideEmpty bool
}

// NewText returns body-size text in the primary foreground color.
func NewText(text string) *Text {
	t := &Text{Text: text, TextSize: theme.TextBody, Token: theme.ColorFg}
	t.ExtendBaseWidget(t)
	return t
}

// NewStyledText returns text with an explicit size and color token.
func NewStyledText(text string, size float32, token fyne.ThemeColorName) *Text {
	t := &Text{Text: text, TextSize: size, Token: token}
	t.ExtendBaseWidget(t)
	return t
}

// SetText changes the text and redraws.
func (t *Text) SetText(s string) {
	if t.HideEmpty {
		if s == "" {
			t.Hide()
		} else {
			t.Show()
		}
	}
	if t.Text == s {
		return
	}
	t.Text = s
	t.Refresh()
}

// NewCaption returns caption-size text in the given color that takes no
// space until it has something to say (validation and status messages).
func NewCaption(token fyne.ThemeColorName) *Text {
	t := NewStyledText("", theme.TextCaption, token)
	t.HideEmpty = true
	t.Hide()
	return t
}

// NewParagraph returns small wrapping text in the hint color.
func NewParagraph(text string) fyne.CanvasObject {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	l.SizeName = fynetheme.SizeNameSubHeadingText
	l.Importance = widget.LowImportance
	return w_inset_label(l)
}

// NewLeadParagraph returns wrapping body text in the primary color, for the
// sentence a card leads with.
func NewLeadParagraph(text string) fyne.CanvasObject {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return w_inset_label(l)
}

// SetToken changes the color and redraws.
func (t *Text) SetToken(token fyne.ThemeColorName) {
	if t.Token == token {
		return
	}
	t.Token = token
	t.Refresh()
}

func (t *Text) shown() string {
	if t.Upper {
		return strings.ToUpper(t.Text)
	}
	return t.Text
}

func (t *Text) style() fyne.TextStyle {
	return fyne.TextStyle{Bold: t.Bold, Monospace: t.Mono}
}

func (t *Text) CreateRenderer() fyne.WidgetRenderer {
	label := canvas.NewText("", nil)
	r := &fn_renderer{objects: []fyne.CanvasObject{label}}
	apply := func(width float32) {
		label.TextSize = t.TextSize
		label.TextStyle = t.style()
		label.Color = col(t.Token)
		label.Alignment = t.Align
		label.Text = fit_text(t.shown(), t.TextSize, t.style(), width, t.Ellipsis)
	}
	r.refresh = func() { apply(t.Size().Width) }
	r.layout = func(s fyne.Size) {
		apply(s.Width)
		label.Resize(s)
		label.Move(fyne.NewPos(0, 0))
		label.Refresh()
	}
	r.min = func() fyne.Size {
		full := fyne.MeasureText(t.shown(), t.TextSize, t.style())
		if t.Ellipsis {
			return fyne.NewSize(fyne.MeasureText("…", t.TextSize, t.style()).Width*3, full.Height)
		}
		return full
	}
	return r
}

// fit_text shortens s with a trailing ellipsis until it fits in width.
func fit_text(s string, size float32, style fyne.TextStyle, width float32, ellipsis bool) string {
	if !ellipsis || width <= 0 {
		return s
	}
	if fyne.MeasureText(s, size, style).Width <= width {
		return s
	}
	runes := []rune(s)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		candidate := strings.TrimRight(string(runes[:mid]), " ") + "…"
		if fyne.MeasureText(candidate, size, style).Width <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	if lo == 0 {
		return "…"
	}
	return strings.TrimRight(string(runes[:lo]), " ") + "…"
}

// no_pad_theme removes a widget's inner padding so wrapped labels line up
// with the other text in a pane.
type no_pad_theme struct{ fyne.Theme }

func (t no_pad_theme) Size(n fyne.ThemeSizeName) float32 {
	if n == fynetheme.SizeNameInnerPadding || n == fynetheme.SizeNameLineSpacing {
		return 2
	}
	return t.Theme.Size(n)
}

func w_inset_label(l *widget.Label) fyne.CanvasObject {
	return NewThemed(l, no_pad_theme{current_theme()})
}
