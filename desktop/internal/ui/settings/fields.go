package settings

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// field is a labelled input with a validation caption under it.
type field struct {
	box   fyne.CanvasObject
	error *w.Text
}

// set_error shows msg under the field, or hides the caption when msg is "".
func (f *field) set_error(msg string) {
	f.error.SetText(msg)
}

func new_field(label string, input fyne.CanvasObject) *field {
	l := w.NewStyledText(label, theme.TextCaption, theme.ColorFg2)
	l.Bold = true
	e := w.NewCaption(theme.ColorAlert)
	e.Ellipsis = true
	if entry, ok := input.(*widget.Entry); ok {
		input = quiet_scroll(entry)
	}
	return &field{box: w.NewVStack(5, l, input, e), error: e}
}

func new_entry(text, placeholder string, mono bool, changed func(string)) *widget.Entry {
	e := widget.NewEntry()
	e.SetPlaceHolder(placeholder)
	e.SetText(text)
	if mono {
		e.TextStyle = fyne.TextStyle{Monospace: true}
	}
	e.OnChanged = changed
	return e
}

// small_text_theme sets mono inputs at 13 px, as in the design, and hides
// the entry's inner scroller (see quiet_theme).
type small_text_theme struct{ quiet_theme }

func (t small_text_theme) Size(n fyne.ThemeSizeName) float32 {
	if n == fynetheme.SizeNameText {
		return theme.TextSmall
	}
	return t.quiet_theme.Size(n)
}

// mono places a monospace entry at the smaller mono size.
//
// Each entry gets its own small override rather than one for the pane: an
// override is applied to everything under it when it is made, and a pane's
// rows are made one at a time as they open. w.Themed applies it only then,
// never on a refresh (#202).
func mono(e *widget.Entry) fyne.CanvasObject {
	return w.NewThemed(e, small_text_theme{quiet_theme{fyne.CurrentApp().Settings().Theme()}})
}

// quiet_theme hides the scroll bar and edge shadow a single-line entry draws
// when its text is longer than the box. They are square and spill over the
// rounded border; clipped text already shows there is more.
type quiet_theme struct{ fyne.Theme }

func (t quiet_theme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case fynetheme.SizeNameScrollBar, fynetheme.SizeNameScrollBarSmall:
		return 0
	}
	return t.Theme.Size(n)
}

func (t quiet_theme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	if n == fynetheme.ColorNameShadow || n == fynetheme.ColorNameScrollBar {
		return color.Transparent
	}
	return t.Theme.Color(n, v)
}

// quiet_scroll applies quiet_theme to one entry.
func quiet_scroll(e *widget.Entry) fyne.CanvasObject {
	return w.NewThemed(e, quiet_theme{fyne.CurrentApp().Settings().Theme()})
}

func new_password(text, placeholder string, changed func(string)) *widget.Entry {
	e := widget.NewPasswordEntry()
	e.SetPlaceHolder(placeholder)
	e.SetText(text)
	e.OnChanged = changed
	return e
}

// switch_row is "Label ............ [switch]" inside an edit area. The label
// ends in an ellipsis rather than running under the switch.
func switch_row(label string, on bool, changed func(bool)) fyne.CanvasObject {
	return captioned_switch_row(label, "", on, changed)
}

// captioned_switch_row is a switch_row with a caption line under the label,
// like the popover's "Pause alerts" row. An empty caption leaves it out.
func captioned_switch_row(label, caption string, on bool, changed func(bool)) fyne.CanvasObject {
	title := w.NewText(label)
	title.Ellipsis = true
	var text fyne.CanvasObject = title
	if caption != "" {
		sub := w.NewStyledText(caption, theme.TextCaption, theme.ColorFg3)
		sub.Ellipsis = true
		text = w.NewVStack(0, title, sub)
	}
	return w.NewHStack(10, w.Grow(text), w.NewSwitch(on, changed))
}

// set_bool returns a switch handler that stores the switch's state in field
// and marks the settings changed.
func (s *state) set_bool(field *bool) func(bool) {
	return func(v bool) {
		*field = v
		s.changed()
	}
}

// set_inverse is set_bool for a setting stored as the switch's opposite,
// such as OnlyAccepted under "Remind me about invitations I haven't accepted".
func (s *state) set_inverse(field *bool) func(bool) {
	return func(v bool) {
		*field = !v
		s.changed()
	}
}

func pane_header(title string, action fyne.CanvasObject) fyne.CanvasObject {
	t := w.NewStyledText(title, theme.TextTitle, theme.ColorFg)
	t.Bold = true
	if action == nil {
		return t
	}
	return w.NewHStack(8, w.Grow(t), action)
}

// sized gives obj a fixed width.
func sized(obj fyne.CanvasObject, width float32) fyne.CanvasObject {
	return container.New(&fixed_width{width: width}, obj)
}

// run_async, run_on_ui and after are the window's only ways to leave the
// UI goroutine and come back, so tests can run them synchronously.
var (
	run_async = func(f func()) { go f() }
	run_on_ui = func(f func()) { fyne.Do(f) }
	after     = func(d time.Duration, f func()) { time.AfterFunc(d, f) }
)

// ---- undo ------------------------------------------------------------------

// undo_entry is a change (a removal or an import) that can still be
// reversed.
type undo_entry struct {
	label   string // what was removed, or the whole message when text is set
	text    string // shown in the bar; "" means "Removed <label>"
	restore func()
	expires time.Time
}

const undo_window = 6 * time.Second

// offer_undo shows "Removed <label> · Undo" for a few seconds.
func (s *state) offer_undo(label string, restore func()) {
	s.offer_undo_entry(&undo_entry{label: label, restore: restore})
}

// offer_undo_text shows "<text> · Undo" for a few seconds.
func (s *state) offer_undo_text(text string, restore func()) {
	s.offer_undo_entry(&undo_entry{label: text, text: text, restore: restore})
}

func (s *state) offer_undo_entry(entry *undo_entry) {
	entry.expires = time.Now().Add(undo_window)
	s.undo = entry
	// Read the seams here, on the UI goroutine; the timer must not touch
	// the package variables later.
	on_ui := run_on_ui
	after(undo_window, func() {
		on_ui(func() {
			if s.closed {
				return
			}
			if s.undo == entry {
				s.undo = nil
				// Only the bar goes: rebuilding the pane would drop focus,
				// scroll to the top and revert a half-typed value (#205).
				if bar := s.undo_obj; bar != nil {
					bar.Objects = nil
					bar.Hide()
					s.undo_obj = nil
					s.relayout()
				}
			}
		})
	})
}

// undo_bar returns the undo row for the current pane, or nil.
func (s *state) undo_bar() fyne.CanvasObject {
	if s.undo == nil {
		return nil
	}
	entry := s.undo
	msg := entry.text
	if msg == "" {
		msg = "Removed " + entry.label
	}
	text := w.NewStyledText(msg, theme.TextSmall, theme.ColorFg2)
	text.Ellipsis = true
	undo := w.NewButton("Undo", w.ButtonLink, func() {
		s.undo = nil
		entry.restore()
		s.changed()
		s.rebuild_pane()
	})
	bar := container.NewStack(w.NewPanel(w.NewHStack(8, w.Grow(text), undo), theme.ColorSurface3, theme.RadiusControl, 12, 8))
	s.undo_obj = bar
	return bar
}
