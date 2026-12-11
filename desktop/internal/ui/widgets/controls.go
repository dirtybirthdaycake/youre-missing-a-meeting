package widgets

import (
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// ---- Button --------------------------------------------------------------

// ButtonStyle selects one of the button treatments in section 6.
type ButtonStyle int

const (
	// ButtonSecondary is a surface button with a hairline border.
	ButtonSecondary ButtonStyle = iota
	// ButtonPrimary is filled with the ink color. One per view at most.
	ButtonPrimary
	// ButtonLink is underlined secondary text for low-priority actions.
	ButtonLink
	// ButtonDanger is an underlined link in the alert color ("Remove").
	ButtonDanger
	// ButtonSmall is a compact bordered button used inside list rows.
	ButtonSmall
)

// Button is a text button with an optional leading icon.
type Button struct {
	widget.BaseWidget
	hover_state
	pointer_cursor
	Label    string
	Icon     theme.IconName
	Style    ButtonStyle
	OnTapped func()
}

// NewButton creates a button.
func NewButton(label string, style ButtonStyle, tapped func()) *Button {
	b := &Button{Label: label, Style: style, OnTapped: tapped}
	b.on_change = b.Refresh
	b.ExtendBaseWidget(b)
	return b
}

// NewIconTextButton creates a button with a leading icon.
func NewIconTextButton(label string, icon theme.IconName, style ButtonStyle, tapped func()) *Button {
	b := NewButton(label, style, tapped)
	b.Icon = icon
	return b
}

func (b *Button) Tapped(*fyne.PointEvent) {
	if b.OnTapped != nil {
		b.OnTapped()
	}
}

func (b *Button) text_size() float32 {
	if b.Style == ButtonLink || b.Style == ButtonDanger || b.Style == ButtonSmall {
		if b.Style == ButtonSmall {
			return theme.TextCaption
		}
		return theme.TextSmall
	}
	return theme.TextBody
}

func (b *Button) CreateRenderer() fyne.WidgetRenderer {
	bg := new_rect(theme.RadiusControl)
	label := canvas.NewText("", nil)
	icon := canvas.NewImageFromResource(nil)
	icon.FillMode = canvas.ImageFillContain
	underline := canvas.NewLine(color.Transparent)
	underline.StrokeWidth = 1
	r := &fn_renderer{objects: []fyne.CanvasObject{bg, icon, label, underline}}

	is_link := func() bool { return b.Style == ButtonLink || b.Style == ButtonDanger }
	icon_size := float32(14)
	pad_x := func() float32 {
		if is_link() {
			return 0
		}
		if b.Style == ButtonSmall {
			return 8
		}
		return 14
	}
	height := func() float32 {
		if is_link() {
			return fyne.MeasureText("Ag", b.text_size(), fyne.TextStyle{}).Height + 4
		}
		if b.Style == ButtonSmall {
			return 24
		}
		return theme.HeightButton
	}

	r.refresh = func() {
		fg := theme.ColorFg
		bg.FillColor = transparent()
		bg.StrokeColor = transparent()
		bg.StrokeWidth = 0
		label.TextStyle = fyne.TextStyle{}
		underline.StrokeColor = transparent()
		switch b.Style {
		case ButtonPrimary:
			bg.FillColor = col(theme.ColorInk)
			fg = theme.ColorInkFg
			label.TextStyle = fyne.TextStyle{Bold: true}
		case ButtonSecondary, ButtonSmall:
			bg.FillColor = col(theme.ColorSurface)
			if b.hovered {
				bg.FillColor = col(theme.ColorSurface3)
			}
			bg.StrokeColor = col(theme.ColorLine)
			bg.StrokeWidth = 1
			if b.Style == ButtonSmall {
				bg.CornerRadius = 6
			}
		case ButtonLink:
			fg = theme.ColorFg2
			if b.hovered {
				fg = theme.ColorFg
			}
			underline.StrokeColor = col(fg)
		case ButtonDanger:
			fg = theme.ColorAlert
			underline.StrokeColor = col(fg)
		}
		label.Text = b.Label
		label.TextSize = b.text_size()
		label.Color = col(fg)
		if b.Icon != "" {
			icon.Resource = theme.Icon(b.Icon, fg)
			icon.Show()
		} else {
			icon.Hide()
		}
	}
	r.min = func() fyne.Size {
		w := fyne.MeasureText(b.Label, b.text_size(), label.TextStyle).Width + pad_x()*2
		if b.Icon != "" {
			w += icon_size + 6
		}
		return fyne.NewSize(w, height())
	}
	r.layout = func(s fyne.Size) {
		bg.Resize(s)
		ts := fyne.MeasureText(b.Label, b.text_size(), label.TextStyle)
		content_w := ts.Width
		if b.Icon != "" {
			content_w += icon_size + 6
		}
		x := (s.Width - content_w) / 2
		if is_link() {
			x = 0
		}
		if b.Icon != "" {
			icon.Resize(fyne.NewSize(icon_size, icon_size))
			icon.Move(fyne.NewPos(x, (s.Height-icon_size)/2))
			x += icon_size + 6
		}
		label.Resize(ts)
		label.Move(fyne.NewPos(x, (s.Height-ts.Height)/2))
		y := (s.Height+ts.Height)/2 + 1
		underline.Position1 = fyne.NewPos(x, y)
		underline.Position2 = fyne.NewPos(x+ts.Width, y)
	}
	r.refresh()
	return r
}

// ---- IconButton ----------------------------------------------------------

// IconButton is a transparent 30×30 button holding one icon.
type IconButton struct {
	widget.BaseWidget
	hover_state
	pointer_cursor
	Icon     theme.IconName
	Busy     bool // dims the icon while an action is running
	OnTapped func()
}

// NewIconButton creates an icon-only button.
func NewIconButton(icon theme.IconName, tapped func()) *IconButton {
	b := &IconButton{Icon: icon, OnTapped: tapped}
	b.on_change = b.Refresh
	b.ExtendBaseWidget(b)
	return b
}

func (b *IconButton) Tapped(*fyne.PointEvent) {
	if b.OnTapped != nil {
		b.OnTapped()
	}
}

// SetBusy dims or restores the icon.
// The popover calls it every second, so an unchanged value is not redrawn.
func (b *IconButton) SetBusy(busy bool) {
	if b.Busy == busy {
		return
	}
	b.Busy = busy
	b.Refresh()
}

func (b *IconButton) CreateRenderer() fyne.WidgetRenderer {
	bg := new_rect(theme.RadiusControl)
	icon := canvas.NewImageFromResource(nil)
	icon.FillMode = canvas.ImageFillContain
	r := &fn_renderer{objects: []fyne.CanvasObject{bg, icon}}
	r.refresh = func() {
		token := theme.ColorFg2
		bg.FillColor = transparent()
		if b.hovered {
			bg.FillColor = col(theme.ColorSurface2)
			token = theme.ColorFg
		}
		if b.Busy {
			token = theme.ColorFg3
		}
		icon.Resource = theme.Icon(b.Icon, token)
	}
	r.min = func() fyne.Size { return fyne.NewSize(30, 30) }
	r.layout = func(s fyne.Size) {
		bg.Resize(s)
		center_in(icon, fyne.NewSize(16, 16), fyne.NewPos(0, 0), s)
	}
	r.refresh()
	return r
}

// ---- Chip ----------------------------------------------------------------

// Chip is a pill-shaped toggle used for durations, reminder minutes and
// webhook calendar scope.
type Chip struct {
	widget.BaseWidget
	hover_state
	pointer_cursor
	Label    string
	Selected bool
	// Toggle makes a tap flip Selected and call OnChanged.
	Toggle    bool
	OnTapped  func()
	OnChanged func(bool)
}

// NewChip creates a chip that calls tapped when clicked.
func NewChip(label string, tapped func()) *Chip {
	c := &Chip{Label: label, OnTapped: tapped}
	c.on_change = c.Refresh
	c.ExtendBaseWidget(c)
	return c
}

// NewToggleChip creates a chip that toggles its selected state.
func NewToggleChip(label string, selected bool, changed func(bool)) *Chip {
	c := &Chip{Label: label, Selected: selected, Toggle: true, OnChanged: changed}
	c.on_change = c.Refresh
	c.ExtendBaseWidget(c)
	return c
}

// SetSelected changes the selected state without calling OnChanged. A group
// of chips sets every one after a tap, so an unchanged chip is not redrawn.
func (c *Chip) SetSelected(v bool) {
	if c.Selected == v {
		return
	}
	c.Selected = v
	c.Refresh()
}

func (c *Chip) Tapped(*fyne.PointEvent) {
	if c.Toggle {
		c.Selected = !c.Selected
		c.Refresh()
		if c.OnChanged != nil {
			c.OnChanged(c.Selected)
		}
	}
	if c.OnTapped != nil {
		c.OnTapped()
	}
}

func (c *Chip) CreateRenderer() fyne.WidgetRenderer {
	bg := new_rect(theme.HeightChip / 2)
	bg.StrokeWidth = 1
	label := canvas.NewText("", nil)
	label.TextSize = theme.TextSmall
	r := &fn_renderer{objects: []fyne.CanvasObject{bg, label}}
	r.refresh = func() {
		label.Text = c.Label
		if c.Selected {
			bg.FillColor = col(theme.ColorInk)
			bg.StrokeColor = col(theme.ColorInk)
			label.Color = col(theme.ColorInkFg)
			return
		}
		bg.FillColor = col(theme.ColorSurface)
		bg.StrokeColor = col(theme.ColorLine)
		label.Color = col(theme.ColorFg2)
		if c.hovered {
			bg.StrokeColor = col(theme.ColorFg3)
			label.Color = col(theme.ColorFg)
		}
	}
	r.min = func() fyne.Size {
		ts := fyne.MeasureText(c.Label, theme.TextSmall, fyne.TextStyle{})
		return fyne.NewSize(ts.Width+20, theme.HeightChip)
	}
	r.layout = func(s fyne.Size) {
		bg.Resize(s)
		ts := fyne.MeasureText(c.Label, theme.TextSmall, fyne.TextStyle{})
		center_in(label, ts, fyne.NewPos(0, 0), s)
	}
	r.refresh()
	return r
}

// ---- Switch --------------------------------------------------------------

// Switch is the on/off control that replaces check boxes for settings.
type Switch struct {
	widget.BaseWidget
	pointer_cursor
	On bool
	// Alert paints the "on" track in the alert color (used for Pause alerts).
	Alert     bool
	OnChanged func(bool)
}

// NewSwitch creates a switch.
func NewSwitch(on bool, changed func(bool)) *Switch {
	s := &Switch{On: on, OnChanged: changed}
	s.ExtendBaseWidget(s)
	return s
}

// SetOn changes the state without calling OnChanged.
func (s *Switch) SetOn(on bool) {
	if s.On == on {
		return
	}
	s.On = on
	s.Refresh()
}

func (s *Switch) Tapped(*fyne.PointEvent) {
	s.On = !s.On
	s.Refresh()
	if s.OnChanged != nil {
		s.OnChanged(s.On)
	}
}

func (s *Switch) CreateRenderer() fyne.WidgetRenderer {
	track := new_rect(10)
	knob := canvas.NewCircle(color.White)
	r := &fn_renderer{objects: []fyne.CanvasObject{track, knob}}
	r.refresh = func() {
		if s.On {
			track.FillColor = col(theme.ColorInk)
			if s.Alert {
				track.FillColor = col(theme.ColorAlert)
			}
			knob.FillColor = col(theme.ColorInkFg)
			if s.Alert {
				knob.FillColor = color.White
			}
		} else {
			track.FillColor = col(theme.ColorSurface3)
			knob.FillColor = col(theme.ColorSurface)
		}
		knob.StrokeColor = col(fynetheme.ColorNameShadow)
		knob.StrokeWidth = 0.5
	}
	r.min = func() fyne.Size { return fyne.NewSize(34, 20) }
	r.layout = func(size fyne.Size) {
		ts := fyne.NewSize(34, 20)
		pos := fyne.NewPos(size.Width-ts.Width, (size.Height-ts.Height)/2)
		track.Resize(ts)
		track.Move(pos)
		x := pos.X + 2
		if s.On {
			x = pos.X + 16
		}
		knob.Resize(fyne.NewSize(16, 16))
		knob.Move(fyne.NewPos(x, pos.Y+2))
	}
	r.refresh()
	return r
}

// ---- CalendarPill --------------------------------------------------------

// CalendarPill is a chip with a leading dot that mutes or unmutes a calendar.
type CalendarPill struct {
	widget.BaseWidget
	hover_state
	pointer_cursor
	Label     string
	Active    bool
	OnChanged func(active bool)
}

// NewCalendarPill creates a pill; active means alerts are on.
func NewCalendarPill(label string, active bool, changed func(bool)) *CalendarPill {
	p := &CalendarPill{Label: label, Active: active, OnChanged: changed}
	p.on_change = p.Refresh
	p.ExtendBaseWidget(p)
	return p
}

// MaxPillRunes is the longest calendar name a pill shows in full; a longer
// one is cut with an ellipsis so it cannot widen the popover (#205).
const MaxPillRunes = 24

// ShortName cuts s to at most max runes, ending in an ellipsis when it cut.
func ShortName(s string, max int) string {
	r := []rune(s)
	if len(r) <= max || max < 2 {
		return s
	}
	return string(r[:max-1]) + "…"
}

func (p *CalendarPill) shown() string { return ShortName(p.Label, MaxPillRunes) }

func (p *CalendarPill) Tapped(*fyne.PointEvent) {
	p.Active = !p.Active
	p.Refresh()
	if p.OnChanged != nil {
		p.OnChanged(p.Active)
	}
}

func (p *CalendarPill) CreateRenderer() fyne.WidgetRenderer {
	bg := new_rect(theme.HeightChip / 2)
	bg.StrokeWidth = 1
	dot := canvas.NewCircle(color.Transparent)
	label := canvas.NewText("", nil)
	label.TextSize = theme.TextSmall
	strike := canvas.NewLine(color.Transparent)
	strike.StrokeWidth = 1
	r := &fn_renderer{objects: []fyne.CanvasObject{bg, dot, label, strike}}
	r.refresh = func() {
		label.Text = p.shown()
		bg.FillColor = col(theme.ColorSurface)
		bg.StrokeColor = col(theme.ColorLine)
		if p.hovered {
			bg.StrokeColor = col(theme.ColorFg3)
		}
		if p.Active {
			dot.FillColor = col(theme.ColorFg)
			dot.StrokeWidth = 0
			label.Color = col(theme.ColorFg)
			strike.StrokeColor = transparent()
			return
		}
		dot.FillColor = transparent()
		dot.StrokeColor = col(theme.ColorFg3)
		dot.StrokeWidth = 1.5
		label.Color = col(theme.ColorFg3)
		strike.StrokeColor = col(theme.ColorFg3)
	}
	r.min = func() fyne.Size {
		ts := fyne.MeasureText(p.shown(), theme.TextSmall, fyne.TextStyle{})
		return fyne.NewSize(8+8+6+ts.Width+10, theme.HeightChip)
	}
	r.layout = func(s fyne.Size) {
		bg.Resize(s)
		dot.Resize(fyne.NewSize(8, 8))
		dot.Move(fyne.NewPos(8, (s.Height-8)/2))
		ts := fyne.MeasureText(p.shown(), theme.TextSmall, fyne.TextStyle{})
		label.Resize(ts)
		label.Move(fyne.NewPos(22, (s.Height-ts.Height)/2))
		y := s.Height/2 + 1
		strike.Position1 = fyne.NewPos(22, y)
		strike.Position2 = fyne.NewPos(22+ts.Width, y)
	}
	r.refresh()
	return r
}

// ---- ChipEntry -----------------------------------------------------------

// bare_entry_theme removes an Entry's own background and border so it can
// sit inside a pill or a custom field frame.
type bare_entry_theme struct {
	fyne.Theme
	text_size float32
	padding   float32
}

func (t bare_entry_theme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	switch n {
	case fynetheme.ColorNameInputBackground, fynetheme.ColorNameInputBorder:
		return color.Transparent
	case fynetheme.ColorNamePrimary:
		return color.Transparent // focus underline; the frame shows focus instead
	}
	return t.Theme.Color(n, v)
}

func (t bare_entry_theme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case fynetheme.SizeNameText:
		return t.text_size
	case fynetheme.SizeNameInnerPadding:
		return t.padding
	case fynetheme.SizeNameInputBorder:
		return 0
	}
	return t.Theme.Size(n)
}

// current_theme returns the app's theme, or the design theme when no app runs.
func current_theme() fyne.Theme {
	if a := fyne.CurrentApp(); a != nil {
		return a.Settings().Theme()
	}
	return theme.New()
}

// ChipEntryHint is the message a chip entry shows under itself when the
// typed value is not a whole number of minutes it can use.
const ChipEntryHint = "Enter minutes from 0 to 1440"

// NewChipEntry returns a small "+ min" pill input. Pressing Enter with a whole
// number of minutes from 0 to 1440 (a trailing "m" is allowed) calls added
// with it and clears the field. Anything else keeps the text for correction
// and shows ChipEntryHint under the pill until the text changes.
func NewChipEntry(placeholder string, added func(int)) fyne.CanvasObject {
	entry := widget.NewEntry()
	entry.SetPlaceHolder(placeholder)
	hint := NewCaption(theme.ColorAlert)
	frame := &framed{content: NewThemed(entry, bare_entry_theme{Theme: current_theme(), text_size: theme.TextSmall, padding: 4}),
		radius: theme.HeightChip / 2, width: 64, height: theme.HeightChip, token: theme.ColorFg3}
	frame.ExtendBaseWidget(frame)
	set_invalid := func(invalid bool) {
		token, msg := fyne.ThemeColorName(theme.ColorFg3), ""
		if invalid {
			token, msg = theme.ColorAlert, ChipEntryHint
		}
		hint.SetText(msg)
		if frame.token != token {
			frame.token = token
			frame.Refresh()
		}
	}
	entry.OnChanged = func(string) { set_invalid(false) }
	entry.OnSubmitted = func(s string) {
		n, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "m")))
		if err != nil || n < 0 || n > 24*60 {
			set_invalid(true)
			return
		}
		entry.SetText("")
		if added != nil {
			added(n)
		}
	}
	return container.NewVBox(frame, hint)
}

// framed draws a rounded border around fixed-size content.
type framed struct {
	widget.BaseWidget
	content fyne.CanvasObject
	radius  float32
	width   float32
	height  float32
	token   fyne.ThemeColorName
}

func (f *framed) CreateRenderer() fyne.WidgetRenderer {
	border := new_rect(f.radius)
	border.StrokeWidth = 1
	r := &fn_renderer{objects: []fyne.CanvasObject{border, f.content}}
	r.refresh = func() {
		border.FillColor = col(theme.ColorSurface)
		border.StrokeColor = col(f.token)
	}
	r.min = func() fyne.Size {
		w := f.width
		if w == 0 {
			w = f.content.MinSize().Width
		}
		return fyne.NewSize(w, f.height)
	}
	r.layout = func(s fyne.Size) {
		border.Resize(s)
		ch := f.content.MinSize().Height
		f.content.Resize(fyne.NewSize(s.Width-8, ch))
		f.content.Move(fyne.NewPos(4, (s.Height-ch)/2))
	}
	r.refresh()
	return r
}
