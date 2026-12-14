package widgets

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// shown_switch draws a switch in a window and returns it with its shapes.
func shown_switch(t *testing.T, on bool, changed func(bool)) (*Switch, *switch_paint) {
	t.Helper()
	new_test_app(t)
	s := NewSwitch(on, changed)
	show(t, s, 60, 30)
	if s.paint == nil {
		t.Fatal("switch was not drawn")
	}
	return s, s.paint
}

func knob_x(p *switch_paint) float32 { return p.knob.Position().X - p.origin.X }

func TestSwitch_KnobRestsAtEachEnd(t *testing.T) {
	s, p := shown_switch(t, false, nil)
	if got := knob_x(p); got != knob_inset {
		t.Errorf("off knob at %v, want %v", got, knob_inset)
	}
	if p.track_fill != p.off_track {
		t.Errorf("off track = %v, want %v", p.track_fill, p.off_track)
	}
	test.Tap(s)
	if got := knob_x(p); got != knob_inset+knob_travel {
		t.Errorf("on knob at %v, want %v", got, knob_inset+knob_travel)
	}
	if p.track_fill != p.on_track || p.knob_fill != p.on_knob {
		t.Errorf("on colors = %v/%v, want %v/%v", p.track_fill, p.knob_fill, p.on_track, p.on_knob)
	}
	if p.track.FillColor != color.Color(&p.track_fill) || p.knob.FillColor != color.Color(&p.knob_fill) {
		t.Error("shapes must paint from the switch's reused colors")
	}
}

func TestSwitch_StepsSlideKnobAndBlendTrack(t *testing.T) {
	s, p := shown_switch(t, false, nil)
	s.from, s.to = 0, 1
	s.step(0.5)
	if got, want := knob_x(p), knob_inset+knob_travel/2; got != want {
		t.Errorf("half-way knob at %v, want %v", got, want)
	}
	if p.track_fill == p.off_track || p.track_fill == p.on_track {
		t.Errorf("half-way track %v should be between %v and %v", p.track_fill, p.off_track, p.on_track)
	}
	var want color.NRGBA
	mix_into(&want, p.off_track, p.on_track, 0.5)
	if p.track_fill != want {
		t.Errorf("half-way track = %v, want %v", p.track_fill, want)
	}
}

// A tap while the knob is still moving turns it back from where it is,
// for only the distance it has covered.
func TestSwitch_TurnsBackFromWhereKnobIs(t *testing.T) {
	s, _ := shown_switch(t, false, nil)
	s.On = true
	s.pos = 0.25
	test.Tap(s)
	if s.On {
		t.Fatal("tap should turn the switch off")
	}
	if s.from != 0.25 || s.to != 0 {
		t.Errorf("slide from %v to %v, want 0.25 to 0", s.from, s.to)
	}
	if want := switch_duration / 4; s.anim.Duration != want {
		t.Errorf("duration = %v, want %v", s.anim.Duration, want)
	}
	if s.anim.Curve == nil {
		t.Error("the slide should be eased")
	}
	if s.pos != 0 {
		t.Errorf("knob ended at %v, want 0", s.pos)
	}
}

// Animation frames must not allocate; they run every frame on the UI
// goroutine.
func TestSwitch_FramesDoNotAllocate(t *testing.T) {
	s, _ := shown_switch(t, false, nil)
	s.from, s.to = 0, 1
	s.hovered = true
	allocs := testing.AllocsPerRun(200, func() { s.step(0.4) })
	if allocs != 0 {
		t.Errorf("a frame allocated %v times, want 0", allocs)
	}
}

func TestSwitch_ReusesOneAnimation(t *testing.T) {
	s, _ := shown_switch(t, false, nil)
	test.Tap(s)
	first := s.anim
	test.Tap(s)
	s.SetOn(true)
	if s.anim != first {
		t.Error("each change should reuse the switch's animation")
	}
}

func TestSwitch_UndrawnSwitchJumps(t *testing.T) {
	test.NewTempApp(t)
	s := NewSwitch(false, nil)
	s.SetOn(true)
	s.Tapped(nil)
	s.SetOn(true)
	if s.anim != nil {
		t.Error("a switch that is not drawn needs no animation")
	}
	if s.pos != 1 {
		t.Errorf("pos = %v, want 1", s.pos)
	}
}

func TestSwitch_HoverTintsTrack(t *testing.T) {
	for _, on := range []bool{false, true} {
		s, p := shown_switch(t, on, nil)
		rest := p.track_fill
		s.MouseIn(&desktop.MouseEvent{})
		if p.track_fill == rest {
			t.Errorf("on=%v: hover should tint the track", on)
		}
		s.MouseOut()
		if p.track_fill != rest {
			t.Errorf("on=%v: track = %v after hover, want %v", on, p.track_fill, rest)
		}
	}
}

func TestSwitch_Disabled(t *testing.T) {
	var got []bool
	s, p := shown_switch(t, true, func(v bool) { got = append(got, v) })
	if s.Disabled() {
		t.Fatal("new switch is disabled")
	}
	s.Disable()
	s.Disable()
	if !s.Disabled() || s.Cursor() != desktop.DefaultCursor {
		t.Error("disabled switch should show the arrow cursor")
	}
	if p.track_fill.A == 0xff || p.knob_fill.A == 0xff {
		t.Errorf("disabled switch should be dimmed, alpha %d/%d", p.track_fill.A, p.knob_fill.A)
	}
	test.Tap(s)
	s.TypedRune(' ')
	if !s.On || len(got) != 0 {
		t.Error("disabled switch must ignore taps and keys")
	}
	rest := p.track_fill
	s.MouseIn(&desktop.MouseEvent{})
	if p.track_fill != rest {
		t.Error("disabled switch must not show hover")
	}
	s.Enable()
	s.Enable()
	if s.Disabled() || s.Cursor() != desktop.PointerCursor || p.track_fill.A != 0xff {
		t.Error("enabled switch should be opaque with a pointer cursor")
	}
	// SetOn still works while disabled: the app may change the value.
	s.Disable()
	s.SetOn(false)
	if s.On {
		t.Error("SetOn on a disabled switch")
	}
}

func TestSwitch_KeyboardFocus(t *testing.T) {
	var got []bool
	new_test_app(t)
	s := NewSwitch(false, func(v bool) { got = append(got, v) })
	win := show(t, s, 60, 30)
	p := s.paint
	if p.ring.StrokeColor != color.Transparent {
		t.Error("ring should be hidden without focus")
	}
	win.Canvas().Focus(s)
	if p.ring.StrokeColor == color.Transparent {
		t.Error("focus should show the ring")
	}
	test.Type(s, "x")
	s.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if len(got) != 0 {
		t.Error("only Space toggles")
	}
	test.Type(s, " ")
	if !s.On || len(got) != 1 || !got[0] {
		t.Errorf("Space should toggle on, got %v", got)
	}
	win.Canvas().Unfocus()
	if p.ring.StrokeColor != color.Transparent {
		t.Error("ring should hide when focus leaves")
	}
}

func TestSwitch_AlertColors(t *testing.T) {
	new_test_app(t)
	s := NewSwitch(true, nil)
	s.Alert = true
	show(t, s, 60, 30)
	each_variant(t, func() {
		s.Refresh()
		if s.paint.track_fill != nrgba(theme.Color(theme.ColorAlert)) {
			t.Errorf("alert track = %v", s.paint.track_fill)
		}
		if s.paint.knob_fill != nrgba(color.White) {
			t.Errorf("alert knob = %v", s.paint.knob_fill)
		}
	})
}

// The off track must stand apart from the surface it sits on, so off never
// looks like a faded or disabled on.
func TestSwitch_OffTrackIsVisible(t *testing.T) {
	_, p := shown_switch(t, false, nil)
	each_variant(t, func() {
		p.track.Refresh()
		bg := nrgba(theme.Color(theme.ColorSurface))
		if d := lum_gap(p.off_track, bg); d < 0.15 {
			t.Errorf("off track %v too close to surface %v (gap %.2f)", p.off_track, bg, d)
		}
	})
}

func lum_gap(a, b color.NRGBA) float64 {
	l := func(c color.NRGBA) float64 {
		return (0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)) / 255
	}
	d := l(a) - l(b)
	if d < 0 {
		d = -d
	}
	return d
}

func TestMixChannel(t *testing.T) {
	cases := []struct {
		a, b uint8
		t    float32
		want uint8
	}{{10, 200, -1, 10}, {10, 200, 0, 10}, {10, 200, 2, 200}, {0, 255, 0.5, 128}, {255, 0, 0.5, 128}}
	for _, c := range cases {
		if got := mix_channel(c.a, c.b, c.t); got != c.want {
			t.Errorf("mix_channel(%d, %d, %v) = %d, want %d", c.a, c.b, c.t, got, c.want)
		}
	}
	if scale_alpha(0xff) != disabled_alpha || scale_alpha(0) != 0 {
		t.Error("scale_alpha")
	}
}

// A renderer made again, as Fyne does after evicting one, stops any slide
// and draws the knob at rest for the current state.
func TestSwitch_NewRendererRestsKnob(t *testing.T) {
	s, _ := shown_switch(t, false, nil)
	test.Tap(s)
	s.pos = 0.5
	r := s.CreateRenderer()
	if s.pos != 1 {
		t.Errorf("pos = %v after a new renderer, want 1", s.pos)
	}
	if r.MinSize() != fyne.NewSize(switch_width, switch_height) {
		t.Errorf("min size = %v", r.MinSize())
	}
}

func TestNRGBA_NilIsTransparent(t *testing.T) {
	if nrgba(nil) != (color.NRGBA{}) {
		t.Error("nil color should be transparent")
	}
	if nrgba(color.White) != (color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}) {
		t.Error("white")
	}
}
