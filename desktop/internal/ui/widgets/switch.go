package widgets

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// Switch geometry. The knob sits knob_inset inside the track and travels
// knob_travel from the off end to the on end.
const (
	switch_width  float32 = 34
	switch_height float32 = 20
	knob_size     float32 = 16
	knob_inset    float32 = 2
	knob_travel           = switch_width - knob_size - 2*knob_inset
	// focus_gap is the space between the track and the keyboard focus ring.
	focus_gap float32 = 3
)

// switch_duration is how long the knob takes to cross the whole track. A
// knob turned back halfway takes only the time for the distance left.
const switch_duration = 160 * time.Millisecond

// hover_amount is how far the track color moves toward its hover tint.
const hover_amount = 0.15

// disabled_alpha is the opacity of a disabled switch.
const disabled_alpha = 0x73

// Switch is the on/off control that replaces check boxes for settings.
//
// A change slides the knob and fades the track between its off and on
// colors. Each animation frame only moves the knob and writes two colors in
// place: it allocates nothing and refreshes nothing but the two shapes.
// The switch shows a hover tint, takes keyboard focus (Space toggles it)
// and can be disabled.
type Switch struct {
	widget.BaseWidget
	hover_state
	On bool
	// Alert paints the "on" track in the alert color (used for Pause alerts).
	Alert     bool
	OnChanged func(bool)

	disabled bool
	focused  bool

	// pos is where the knob is drawn: 0 is off and 1 is on. It differs from
	// On only while the knob slides from from to to.
	pos, from, to float32
	anim          *fyne.Animation
	paint         *switch_paint
}

// switch_paint holds a drawn switch's shapes and the colors resolved from
// the theme on its last refresh, so a frame needs no theme lookups.
type switch_paint struct {
	ring  *canvas.Rectangle
	track *canvas.Rectangle
	knob  *canvas.Circle

	// origin is the track's top left corner inside the widget.
	origin fyne.Position

	off_track, on_track   color.NRGBA
	off_knob, on_knob     color.NRGBA
	off_hover, on_hover   color.NRGBA
	track_fill, knob_fill color.NRGBA // what the shapes' FillColor points at
}

// NewSwitch creates a switch.
func NewSwitch(on bool, changed func(bool)) *Switch {
	s := &Switch{On: on, OnChanged: changed}
	s.pos = s.target()
	s.on_change = s.repaint
	s.ExtendBaseWidget(s)
	return s
}

// SetOn changes the state without calling OnChanged. A switch on screen
// slides to the new state.
func (s *Switch) SetOn(on bool) {
	if s.On == on {
		return
	}
	s.On = on
	s.slide()
	if s.paint != nil {
		s.Refresh()
	}
}

// Tapped toggles the switch and reports the new state.
func (s *Switch) Tapped(*fyne.PointEvent) {
	s.toggle()
}

func (s *Switch) toggle() {
	if s.disabled {
		return
	}
	s.On = !s.On
	s.slide()
	if s.OnChanged != nil {
		s.OnChanged(s.On)
	}
}

// Disable stops the switch from responding to taps and keys and dims it.
func (s *Switch) Disable() {
	if s.disabled {
		return
	}
	s.disabled = true
	s.hovered = false
	s.Refresh()
}

// Enable lets the switch respond again.
func (s *Switch) Enable() {
	if !s.disabled {
		return
	}
	s.disabled = false
	s.Refresh()
}

// Disabled reports whether the switch is disabled.
func (s *Switch) Disabled() bool { return s.disabled }

// Cursor is a pointing hand, or the arrow when the switch is disabled.
func (s *Switch) Cursor() desktop.Cursor {
	if s.disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

// FocusGained shows the focus ring.
func (s *Switch) FocusGained() {
	s.focused = true
	s.Refresh()
}

// FocusLost hides the focus ring.
func (s *Switch) FocusLost() {
	s.focused = false
	s.Refresh()
}

// TypedRune toggles the switch on Space, as Fyne's check box does.
func (s *Switch) TypedRune(r rune) {
	if r == ' ' {
		s.toggle()
	}
}

// TypedKey is required by fyne.Focusable; Space arrives as a rune.
func (s *Switch) TypedKey(*fyne.KeyEvent) {}

// target is the knob position for the current state.
func (s *Switch) target() float32 {
	if s.On {
		return 1
	}
	return 0
}

// slide animates the knob from where it is drawn to the current state. A
// switch that is not drawn yet jumps there.
func (s *Switch) slide() {
	to := s.target()
	if s.anim != nil {
		s.anim.Stop()
	}
	if s.paint == nil || s.pos == to {
		s.pos = to
		s.repaint()
		return
	}
	s.from, s.to = s.pos, to
	dist := s.to - s.from
	if dist < 0 {
		dist = -dist
	}
	if s.anim == nil {
		s.anim = fyne.NewAnimation(switch_duration, s.step)
		s.anim.Curve = fyne.AnimationEaseOut
	}
	s.anim.Duration = time.Duration(float32(switch_duration) * dist)
	s.anim.Start()
}

// step is one animation frame; t runs from 0 to 1 along the eased curve.
func (s *Switch) step(t float32) {
	s.pos = s.from + (s.to-s.from)*t
	s.repaint()
}

// repaint draws the current frame and asks for only the knob and track to
// be painted again.
func (s *Switch) repaint() {
	if s.paint == nil {
		return
	}
	s.draw()
	canvas.Refresh(s.paint.track)
	canvas.Refresh(s.paint.knob)
}

// draw places the knob and writes the track and knob colors for pos.
func (s *Switch) draw() {
	p := s.paint
	mix_into(&p.track_fill, p.off_track, p.on_track, s.pos)
	if s.hovered && !s.disabled {
		var tint color.NRGBA
		mix_into(&tint, p.off_hover, p.on_hover, s.pos)
		mix_into(&p.track_fill, p.track_fill, tint, hover_amount)
	}
	mix_into(&p.knob_fill, p.off_knob, p.on_knob, s.pos)
	if s.disabled {
		p.track_fill.A = scale_alpha(p.track_fill.A)
		p.knob_fill.A = scale_alpha(p.knob_fill.A)
	}
	p.knob.Move(fyne.NewPos(p.origin.X+knob_inset+knob_travel*s.pos, p.origin.Y+knob_inset))
}

// resolve reads the switch's colors from the theme.
func (s *Switch) resolve() {
	p := s.paint
	p.off_track = nrgba(col(theme.ColorFg3))
	p.on_track = nrgba(col(theme.ColorInk))
	p.off_knob = nrgba(col(theme.ColorSurface))
	p.on_knob = nrgba(col(theme.ColorInkFg))
	if s.Alert {
		p.on_track = nrgba(col(theme.ColorAlert))
		p.on_knob = nrgba(color.White)
	}
	// Hover moves an off track toward the text color and an on track toward
	// the background, so it reads as a highlight in either theme.
	p.off_hover = nrgba(col(theme.ColorFg))
	p.on_hover = nrgba(col(theme.ColorSurface))
	p.ring.StrokeColor = color.Transparent
	if s.focused && !s.disabled {
		p.ring.StrokeColor = col(fynetheme.ColorNameFocus)
	}
	p.knob.Shadow.Color = col(fynetheme.ColorNameShadow)
}

func (s *Switch) CreateRenderer() fyne.WidgetRenderer {
	p := &switch_paint{
		ring:  new_rect(switch_height/2 + focus_gap),
		track: new_rect(switch_height / 2),
		knob:  canvas.NewCircle(color.Transparent),
	}
	p.ring.StrokeWidth = 2
	p.track.FillColor = &p.track_fill
	p.knob.FillColor = &p.knob_fill
	p.knob.Resize(fyne.NewSize(knob_size, knob_size))
	p.knob.Shadow = canvas.Shadow{BlurRadius: 2, Offset: fyne.NewPos(0, 1), Variant: canvas.DropShadow}
	s.paint = p
	s.pos = s.target()
	if s.anim != nil {
		s.anim.Stop()
	}

	r := &fn_renderer{objects: []fyne.CanvasObject{p.ring, p.track, p.knob}}
	r.refresh = func() {
		s.resolve()
		s.draw()
	}
	r.min = func() fyne.Size { return fyne.NewSize(switch_width, switch_height) }
	r.layout = func(size fyne.Size) {
		ts := fyne.NewSize(switch_width, switch_height)
		p.origin = fyne.NewPos(size.Width-ts.Width, (size.Height-ts.Height)/2)
		p.track.Resize(ts)
		p.track.Move(p.origin)
		p.ring.Resize(fyne.NewSize(ts.Width+2*focus_gap, ts.Height+2*focus_gap))
		p.ring.Move(fyne.NewPos(p.origin.X-focus_gap, p.origin.Y-focus_gap))
		s.draw()
	}
	r.refresh()
	return r
}

// nrgba converts a theme color to the form the switch blends in.
func nrgba(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

// mix_into writes the blend of a and b at t (0 is a, 1 is b) into dst.
func mix_into(dst *color.NRGBA, a, b color.NRGBA, t float32) {
	dst.R = mix_channel(a.R, b.R, t)
	dst.G = mix_channel(a.G, b.G, t)
	dst.B = mix_channel(a.B, b.B, t)
	dst.A = mix_channel(a.A, b.A, t)
}

func mix_channel(a, b uint8, t float32) uint8 {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return uint8(float32(a) + (float32(b)-float32(a))*t + 0.5)
}

func scale_alpha(a uint8) uint8 {
	return mix_channel(0, a, float32(disabled_alpha)/0xff)
}
