package widgets

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// new_test_app starts a test app with the design theme.
func new_test_app(t *testing.T) fyne.App {
	t.Helper()
	a := test.NewTempApp(t)
	a.Settings().SetTheme(theme.New())
	return a
}

// show places obj in a window of the given size so it is laid out and drawn.
func show(t *testing.T, obj fyne.CanvasObject, w, h float32) fyne.Window {
	t.Helper()
	win := test.NewTempWindow(t, obj)
	win.Resize(fyne.NewSize(w, h))
	return win
}

// hover drives the pointer in and out of a widget.
func hover(obj interface {
	MouseIn(*desktop.MouseEvent)
	MouseMoved(*desktop.MouseEvent)
	MouseOut()
}) {
	obj.MouseIn(&desktop.MouseEvent{})
	obj.MouseMoved(&desktop.MouseEvent{})
	obj.MouseOut()
	obj.MouseIn(&desktop.MouseEvent{})
}

func texts(r fyne.WidgetRenderer) []string {
	var out []string
	for _, o := range r.Objects() {
		if txt, ok := o.(*canvas.Text); ok {
			out = append(out, txt.Text)
		}
	}
	return out
}

// each_variant runs f in light then dark mode.
func each_variant(t *testing.T, f func()) {
	t.Helper()
	for _, v := range []fyne.ThemeVariant{fynetheme.VariantLight, fynetheme.VariantDark} {
		test.ApplyTheme(t, variant_theme{theme.New(), v})
		f()
	}
}

type variant_theme struct {
	fyne.Theme
	v fyne.ThemeVariant
}

func (t variant_theme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return t.Theme.Color(n, t.v)
}

func TestButton_StylesAndTaps(t *testing.T) {
	new_test_app(t)
	taps := 0
	styles := []ButtonStyle{ButtonSecondary, ButtonPrimary, ButtonLink, ButtonDanger, ButtonSmall}
	var buttons []fyne.CanvasObject
	for _, s := range styles {
		b := NewIconTextButton("Join Zoom", theme.IconVideo, s, func() { taps++ })
		buttons = append(buttons, b)
	}
	plain := NewButton("Plain", ButtonPrimary, nil)
	buttons = append(buttons, plain)
	show(t, NewVStack(4, buttons...), 300, 400)

	each_variant(t, func() {
		for _, o := range buttons {
			b := o.(*Button)
			hover(b)
			test.Tap(b)
			b.MouseOut()
			if b.MinSize().Height <= 0 || b.MinSize().Width <= 0 {
				t.Errorf("style %d has no size", b.Style)
			}
		}
	})
	if taps != 2*len(styles) {
		t.Errorf("taps = %d, want %d", taps, 2*len(styles))
	}
	if got := buttons[0].(*Button).MinSize().Height; got != theme.HeightButton {
		t.Errorf("secondary height = %v, want %v", got, theme.HeightButton)
	}
	if got := buttons[4].(*Button).MinSize().Height; got != 24 {
		t.Errorf("small height = %v, want 24", got)
	}
	if NewButton("A", ButtonLink, nil).MinSize().Height >= theme.HeightButton {
		t.Error("a link should be shorter than a button")
	}
	if !strings.Contains(strings.Join(texts(test.WidgetRenderer(plain)), ""), "Plain") {
		t.Error("button label not drawn")
	}
	if (pointer_cursor{}).Cursor() != desktop.PointerCursor {
		t.Error("clickable widgets should show a hand cursor")
	}
}

func TestIconButton_BusyAndHover(t *testing.T) {
	new_test_app(t)
	tapped := false
	b := NewIconButton(theme.IconRefresh, func() { tapped = true })
	show(t, b, 60, 60)
	each_variant(t, func() {
		hover(b)
		b.SetBusy(true)
		b.SetBusy(false)
		b.MouseOut()
	})
	test.Tap(b)
	if !tapped {
		t.Error("icon button tap not delivered")
	}
	test.Tap(NewIconButton(theme.IconGear, nil)) // nil callback is fine
	if b.MinSize() != fyne.NewSize(30, 30) {
		t.Errorf("icon button size = %v", b.MinSize())
	}
}

func TestChip_ToggleAndPlain(t *testing.T) {
	new_test_app(t)
	var changes []bool
	toggle := NewToggleChip("10m", false, func(v bool) { changes = append(changes, v) })
	plain_taps := 0
	plain := NewChip("5m", func() { plain_taps++ })
	show(t, NewHStack(4, toggle, plain), 200, 40)

	each_variant(t, func() {
		hover(toggle)
		hover(plain)
	})
	test.Tap(toggle)
	test.Tap(toggle)
	if len(changes) != 2 || !changes[0] || changes[1] {
		t.Errorf("toggle changes = %v", changes)
	}
	test.Tap(plain)
	if plain_taps != 1 || plain.Selected {
		t.Error("a plain chip taps but does not toggle")
	}
	toggle.SetSelected(true)
	if !toggle.Selected || len(changes) != 2 {
		t.Error("SetSelected must not call OnChanged")
	}
	if toggle.MinSize().Height != theme.HeightChip {
		t.Errorf("chip height = %v", toggle.MinSize().Height)
	}
}

func TestSwitch(t *testing.T) {
	new_test_app(t)
	var got []bool
	s := NewSwitch(false, func(v bool) { got = append(got, v) })
	alert := NewSwitch(true, nil)
	alert.Alert = true
	show(t, NewVStack(4, s, alert), 100, 60)
	each_variant(t, func() {
		test.Tap(s)
		alert.Refresh()
	})
	if len(got) != 2 || !got[0] || got[1] {
		t.Errorf("switch changes = %v", got)
	}
	s.SetOn(true)
	if !s.On || len(got) != 2 {
		t.Error("SetOn must not call OnChanged")
	}
	test.Tap(alert)
	if alert.On {
		t.Error("a switch without a callback still toggles")
	}
	if s.MinSize() != fyne.NewSize(34, 20) {
		t.Errorf("switch size = %v", s.MinSize())
	}
}

func TestCalendarPill(t *testing.T) {
	new_test_app(t)
	var got []bool
	p := NewCalendarPill("Work", true, func(v bool) { got = append(got, v) })
	show(t, p, 200, 40)
	each_variant(t, func() {
		hover(p)
		test.Tap(p)
	})
	if len(got) != 2 || got[0] || !got[1] {
		t.Errorf("pill changes = %v", got)
	}
	silent := NewCalendarPill("Home", false, nil)
	test.Tap(silent)
	if !silent.Active {
		t.Error("pill without a callback still toggles")
	}
	if p.MinSize().Height != theme.HeightChip {
		t.Errorf("pill height = %v", p.MinSize().Height)
	}
}

func TestChipEntry_AcceptsOnlyMinutes(t *testing.T) {
	new_test_app(t)
	var added []int
	obj := NewChipEntry("+ min", 1440, func(n int) { added = append(added, n) })
	show(t, obj, 200, 80)
	entry := find_entry(t, obj)
	hint := find_text(t, obj)
	frame := find_framed(t, obj)

	for _, in := range []string{"abc", "-5", "99999", "1441"} {
		entry.SetText(in)
		entry.OnSubmitted(entry.Text)
		if entry.Text != in {
			t.Errorf("rejected %q: text = %q, want it kept for correction", in, entry.Text)
		}
		if !hint.Visible() || hint.Text != ChipEntryHint(1440) {
			t.Errorf("rejected %q: hint = %q (visible %v)", in, hint.Text, hint.Visible())
		}
		if frame.token != theme.ColorAlert {
			t.Errorf("rejected %q: frame not marked invalid", in)
		}
	}
	entry.SetText("2") // typing clears the message
	if hint.Visible() || frame.token != theme.ColorFg3 {
		t.Error("editing the text should clear the error")
	}
	for _, in := range []string{" 20m ", "7", "0", "1440"} {
		entry.SetText(in)
		entry.OnSubmitted(entry.Text)
	}
	if len(added) != 4 || added[0] != 20 || added[1] != 7 || added[2] != 0 || added[3] != 1440 {
		t.Errorf("added = %v, want [20 7 0 1440]", added)
	}
	if entry.Text != "" {
		t.Error("an accepted value clears the field")
	}
	if hint.Visible() {
		t.Error("no message after an accepted value")
	}
	if frame.MinSize().Width != 64 {
		t.Errorf("chip entry width = %v", frame.MinSize().Width)
	}

	silent := NewChipEntry("+", 1440, nil)
	e2 := find_entry(t, silent)
	e2.SetText("3")
	e2.OnSubmitted("3") // nil callback must not panic
}

func find_text(t *testing.T, root fyne.CanvasObject) *Text {
	t.Helper()
	if c, ok := root.(*fyne.Container); ok {
		for _, o := range c.Objects {
			if txt, ok := o.(*Text); ok {
				return txt
			}
		}
	}
	t.Fatal("no text found")
	return nil
}

func find_framed(t *testing.T, root fyne.CanvasObject) *framed {
	t.Helper()
	if c, ok := root.(*fyne.Container); ok {
		for _, o := range c.Objects {
			if f, ok := o.(*framed); ok {
				return f
			}
		}
	}
	t.Fatal("no frame found")
	return nil
}

func TestChipEntry_ThemeOverride(t *testing.T) {
	th := bare_entry_theme{Theme: theme.New(), text_size: 13, padding: 4}
	if th.Color(fynetheme.ColorNameInputBackground, fynetheme.VariantLight) != color.Transparent {
		t.Error("entry background must be transparent")
	}
	if th.Color(fynetheme.ColorNamePrimary, fynetheme.VariantLight) != color.Transparent {
		t.Error("focus underline must be hidden")
	}
	if th.Color(fynetheme.ColorNameForeground, fynetheme.VariantLight) == color.Transparent {
		t.Error("other colors come from the base theme")
	}
	if th.Size(fynetheme.SizeNameText) != 13 || th.Size(fynetheme.SizeNameInnerPadding) != 4 || th.Size(fynetheme.SizeNameInputBorder) != 0 {
		t.Error("size overrides not applied")
	}
	if th.Size(fynetheme.SizeNamePadding) != 4 {
		t.Error("other sizes come from the base theme")
	}
}

func TestFramed_DefaultsToContentWidth(t *testing.T) {
	new_test_app(t)
	content := canvas.NewRectangle(color.Black)
	content.SetMinSize(fyne.NewSize(50, 10))
	f := &framed{content: content, radius: 4, height: 20, token: theme.ColorLine}
	f.ExtendBaseWidget(f)
	if f.MinSize() != fyne.NewSize(50, 20) {
		t.Errorf("framed min = %v", f.MinSize())
	}
}

func find_entry(t *testing.T, root fyne.CanvasObject) *widget.Entry {
	t.Helper()
	var found *widget.Entry
	var walk func(o fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		if found != nil {
			return
		}
		if e, ok := o.(*widget.Entry); ok {
			found = e
			return
		}
		switch v := o.(type) {
		case *fyne.Container:
			for _, c := range v.Objects {
				walk(c)
			}
		case fyne.Widget:
			for _, c := range test.WidgetRenderer(v).Objects() {
				walk(c)
			}
		}
	}
	walk(root)
	if found == nil {
		t.Fatal("no entry found")
	}
	return found
}

func TestPanelDividerDot(t *testing.T) {
	new_test_app(t)
	content := NewText("Hero")
	p := NewPanel(content, theme.ColorSurface2, theme.RadiusCard, 14, 10)
	bordered := NewPanel(NewText("x"), "", 4, 0, 0)
	bordered.Stroke = theme.ColorLine
	d := NewDivider()
	on, off := NewDot(true, 8), NewDot(false, 8)
	show(t, NewVStack(4, p, bordered, d, NewHStack(4, on, off)), 300, 200)

	each_variant(t, func() {
		p.SetFill(theme.ColorAlertSoft)
		bordered.Refresh()
		d.Refresh()
		on.Refresh()
		off.Refresh()
	})
	m := content.MinSize()
	if p.MinSize() != fyne.NewSize(m.Width+28, m.Height+20) {
		t.Errorf("panel min = %v", p.MinSize())
	}
	if content.Position() != fyne.NewPos(14, 10) {
		t.Errorf("panel content at %v", content.Position())
	}
	if d.MinSize().Height != 1 {
		t.Error("divider is a hairline")
	}
	if on.MinSize() != fyne.NewSize(8, 8) {
		t.Errorf("dot size = %v", on.MinSize())
	}
}

func TestListGroup_RowsAndDividers(t *testing.T) {
	new_test_app(t)
	a := NewListRow("Desktop notifications", "", NewSwitch(true, nil))
	b := NewListRow("Morning agenda", "At 08:30", NewSwitch(false, nil), NewChip("x", nil))
	c := NewListRow("Hidden", "")
	c.Hide()
	g := NewListGroup(a, b, c)
	show(t, g, 360, 200)

	if a.Position().Y != 1 {
		t.Errorf("first row at %v", a.Position())
	}
	if b.Position().Y != 1+a.MinSize().Height+1 {
		t.Errorf("second row at %v, want after a divider", b.Position())
	}
	want_h := a.MinSize().Height + b.MinSize().Height + 1 + 2
	if g.MinSize().Height != want_h {
		t.Errorf("group height = %v, want %v (hidden rows take no space)", g.MinSize().Height, want_h)
	}
	if a.MinSize().Height != theme.HeightRow {
		t.Errorf("row height = %v", a.MinSize().Height)
	}

	each_variant(t, func() { g.Refresh() })

	d := NewListRow("New", "")
	one := NewListGroup(d)
	if one.MinSize().Height != d.MinSize().Height+2 {
		t.Errorf("one-row group height = %v", one.MinSize().Height)
	}
	one.Resize(fyne.NewSize(360, 100))

	tall := NewListRow("Tall", "", NewPanel(NewText("x"), "", 0, 0, 40))
	if tall.MinSize().Height <= theme.HeightRow {
		t.Error("a row grows to fit a tall trailing control")
	}
}

func TestExpandableRow(t *testing.T) {
	new_test_app(t)
	body := NewText("Edit area")
	var toggles []bool
	r := NewExpandableRow("Work", "https://… · 5 min", NewDot(true, 8), body)
	r.OnToggle = func(open bool) { toggles = append(toggles, open) }
	no_lead := NewExpandableRow("Home", "", nil, NewText("b"))
	show(t, NewListGroup(r, no_lead), 360, 300)

	closed := r.MinSize().Height
	if body.Visible() {
		t.Error("a new row starts collapsed")
	}
	test.Tap(r.header)
	if !r.Open || !body.Visible() || r.MinSize().Height <= closed {
		t.Error("tapping the header opens the row")
	}
	each_variant(t, func() {
		hover(r.header)
		r.header.MouseOut()
	})
	test.Tap(r.header)
	if r.Open || len(toggles) != 2 || !toggles[0] || toggles[1] {
		t.Errorf("toggles = %v", toggles)
	}
	r.SetOpen(true)
	if !r.Open || len(toggles) != 2 {
		t.Error("SetOpen must not call OnToggle")
	}
	test.Tap(no_lead.header)
	if !no_lead.Open {
		t.Error("a row without a callback still opens")
	}
}

func TestSectionToggle(t *testing.T) {
	new_test_app(t)
	var got []bool
	s := NewSectionToggle("Later today", true, func(v bool) { got = append(got, v) })
	show(t, s, 300, 30)
	s.SetCount("3")
	each_variant(t, func() { test.Tap(s) })
	if len(got) != 2 || got[0] || !got[1] {
		t.Errorf("section toggles = %v", got)
	}
	r := test.WidgetRenderer(s)
	var label, count *Text
	for _, o := range r.Objects() {
		if txt, ok := o.(*Text); ok {
			if label == nil {
				label = txt
			} else {
				count = txt
			}
		}
	}
	if label == nil || label.shown() != "LATER TODAY" {
		t.Error("section header is uppercase")
	}
	if count == nil || count.Text != "3" {
		t.Error("count not shown")
	}
	test.Tap(NewSectionToggle("x", false, nil))
}

func TestSidebarItem(t *testing.T) {
	new_test_app(t)
	tapped := false
	s := NewSidebarItem("Calendars", theme.IconCalendar, func() { tapped = true })
	show(t, s, 140, 40)
	each_variant(t, func() {
		hover(s)
		s.SetCurrent(true)
		s.SetCurrent(false)
		s.MouseOut()
	})
	test.Tap(s)
	if !tapped {
		t.Error("sidebar tap not delivered")
	}
	test.Tap(NewSidebarItem("x", theme.IconGear, nil))
	if s.MinSize().Height != 32 {
		t.Errorf("sidebar item height = %v", s.MinSize().Height)
	}
}

func TestSavedIndicator(t *testing.T) {
	new_test_app(t)
	s := NewSavedIndicator()
	show(t, s, 140, 30)
	label := func() *Text {
		for _, o := range test.WidgetRenderer(s).Objects() {
			if txt, ok := o.(*Text); ok {
				return txt
			}
		}
		return nil
	}
	cases := []struct {
		state  SaveState
		reason string
		want   string
		token  fyne.ThemeColorName
	}{
		{Saving, "", "Saving…", theme.ColorFg3},
		{SaveFailed, "", "Couldn't save", theme.ColorAlert},
		{SaveFailed, "Couldn't save: disk full", "Couldn't save: disk full", theme.ColorAlert},
		{Saved, "", "Saved", theme.ColorFg3},
	}
	each_variant(t, func() {
		for _, c := range cases {
			s.SetState(c.state, c.reason)
			s.Resize(fyne.NewSize(140, 30))
			if l := label(); l.Text != c.want || l.Token != c.token {
				t.Errorf("state %d: %q/%s, want %q/%s", c.state, l.Text, l.Token, c.want, c.token)
			}
		}
	})
}

func TestText(t *testing.T) {
	new_test_app(t)
	txt := NewText("A very long meeting title that will not fit")
	txt.Ellipsis = true
	show(t, NewHStack(0, Grow(txt)), 80, 30)
	r := test.WidgetRenderer(txt)
	shown := r.Objects()[0].(*canvas.Text).Text
	if !strings.HasSuffix(shown, "…") || len(shown) >= len(txt.Text) {
		t.Errorf("ellipsis text = %q", shown)
	}
	if txt.MinSize().Width >= fyne.MeasureText(txt.Text, txt.TextSize, fyne.TextStyle{}).Width {
		t.Error("ellipsised text must not demand its full width")
	}

	txt.SetText(txt.Text) // unchanged: no refresh
	txt.SetToken(theme.ColorAlert)
	if txt.Token != theme.ColorAlert {
		t.Error("SetToken")
	}
	mono := NewStyledText("10:30", theme.TextSmall, theme.ColorFg2)
	mono.Mono = true
	mono.Bold = true
	if mono.style() != (fyne.TextStyle{Monospace: true, Bold: true}) {
		t.Error("style flags")
	}

	cap := NewCaption(theme.ColorAlert)
	if cap.Visible() {
		t.Error("an empty caption is hidden")
	}
	cap.SetText("Invalid URL")
	if !cap.Visible() || cap.Text != "Invalid URL" {
		t.Error("a caption with text is shown")
	}
	cap.SetText("")
	if cap.Visible() {
		t.Error("clearing a caption hides it")
	}

	if NewParagraph("Explanation text") == nil {
		t.Error("paragraph")
	}
	if (no_pad_theme{theme.New()}).Size(fynetheme.SizeNameInnerPadding) != 2 {
		t.Error("no_pad_theme inner padding")
	}
	if (no_pad_theme{theme.New()}).Size(fynetheme.SizeNameText) != theme.TextBody {
		t.Error("no_pad_theme passes other sizes through")
	}
}

func TestFitText(t *testing.T) {
	style := fyne.TextStyle{}
	if fit_text("abc", 14, style, 0, true) != "abc" {
		t.Error("zero width leaves text alone")
	}
	if fit_text("abc", 14, style, 1000, true) != "abc" {
		t.Error("text that fits is unchanged")
	}
	if fit_text("abcdef", 14, style, 10, false) != "abcdef" {
		t.Error("ellipsis off leaves text alone")
	}
	if got := fit_text("abcdef", 14, style, 1, true); got != "…" {
		t.Errorf("no room = %q", got)
	}
}

func container_with_layout(l fyne.Layout) *fyne.Container {
	return &fyne.Container{Layout: l}
}

func TestCurrentTheme_WithoutApp(t *testing.T) {
	if current_theme() == nil {
		t.Error("current_theme must never be nil")
	}
}

func TestStacks(t *testing.T) {
	new_test_app(t)
	fixed := canvas.NewRectangle(color.Black)
	fixed.SetMinSize(fyne.NewSize(40, 20))
	fixed2 := canvas.NewRectangle(color.Black)
	fixed2.SetMinSize(fyne.NewSize(30, 10))
	text := NewText("grows")
	text.Ellipsis = true
	hidden := canvas.NewRectangle(color.Black)
	hidden.SetMinSize(fyne.NewSize(500, 500))
	hidden.Hide()

	h := NewHStack(8, fixed, Grow(text), Spacer(), hidden, fixed2)
	h.Resize(fyne.NewSize(300, 40))
	if fixed2.Position().X != 300-30 {
		t.Errorf("trailing item at %v, want right aligned", fixed2.Position())
	}
	if text.Position().X != 48 {
		t.Errorf("grow item at %v", text.Position())
	}
	if h.MinSize().Height != 20 {
		t.Errorf("hstack height = %v (hidden items take no space)", h.MinSize().Height)
	}
	// Too narrow: grow items shrink instead of overflowing.
	h.Resize(fyne.NewSize(50, 40))

	v := NewVStack(6, fixed, hidden, fixed2)
	if v.MinSize() != fyne.NewSize(40, 36) {
		t.Errorf("vstack min = %v", v.MinSize())
	}
	v.Resize(fyne.NewSize(100, 100))
	if fixed2.Position().Y != 26 {
		t.Errorf("vstack second item at %v", fixed2.Position())
	}

	in := Inset(fixed, 1, 2, 3, 4)
	if in.MinSize() != fyne.NewSize(46, 24) {
		t.Errorf("inset min = %v", in.MinSize())
	}
	in.Resize(fyne.NewSize(100, 50))
	if fixed.Position() != fyne.NewPos(4, 1) || fixed.Size() != fyne.NewSize(94, 46) {
		t.Errorf("inset placed child at %v size %v", fixed.Position(), fixed.Size())
	}

	var chips []fyne.CanvasObject
	for i := 0; i < 6; i++ {
		c := canvas.NewRectangle(color.Black)
		c.SetMinSize(fyne.NewSize(40, 20))
		chips = append(chips, c)
	}
	chips = append(chips, hidden)
	f := NewFlow(4, 100, chips...)
	if f.MinSize().Width != 40 {
		t.Errorf("flow min width = %v, want the widest chip", f.MinSize().Width)
	}
	if f.MinSize().Height != 20+4+20+4+20 {
		t.Errorf("flow min height = %v, want three rows at the width hint", f.MinSize().Height)
	}
	f.Resize(fyne.NewSize(100, 200))
	if chips[2].Position().Y == chips[0].Position().Y {
		t.Error("flow wraps chips that do not fit on the line")
	}
	f.Resize(fyne.NewSize(1000, 200))
	if chips[5].Position().Y != chips[0].Position().Y {
		t.Error("flow keeps chips on one line when they fit")
	}
	if f.MinSize().Height != 20 {
		t.Errorf("flow min height = %v, want one row at the width it was laid out at", f.MinSize().Height)
	}
	if Inset(hidden, 1, 1, 1, 1).MinSize() != fyne.NewSize(0, 0) {
		t.Error("an inset around a hidden object collapses")
	}
	empty := container_with_layout(inset{})
	empty.Resize(fyne.NewSize(10, 10))
	if NewFlow(4, 0).MinSize().Height != 0 {
		t.Error("an empty flow has no height")
	}
}

func TestRelayout_SecondPassPicksUpFlowHeight(t *testing.T) {
	new_test_app(t)
	var chips []fyne.CanvasObject
	for i := 0; i < 6; i++ {
		c := canvas.NewRectangle(color.Black)
		c.SetMinSize(fyne.NewSize(40, 20))
		chips = append(chips, c)
	}
	f := NewFlow(4, 100, chips...)
	below := canvas.NewRectangle(color.Black)
	below.SetMinSize(fyne.NewSize(10, 10))
	scroll := container.NewVScroll(NewVStack(0, f, below))
	host := Relayout(scroll)
	if host.MinSize() != scroll.MinSize() {
		t.Error("relayout takes its child's min size")
	}
	host.Resize(fyne.NewSize(1000, 300))
	if f.Size().Height != 20 || below.Position().Y != 20 {
		t.Errorf("after widening the flow is %v tall and the next row at %v, want 20 and 20", f.Size().Height, below.Position().Y)
	}
	host.Resize(fyne.NewSize(100, 300))
	if f.Size().Height != 68 || below.Position().Y != 68 {
		t.Errorf("after narrowing the flow is %v tall and the next row at %v, want 68 and 68", f.Size().Height, below.Position().Y)
	}

	plain := canvas.NewRectangle(color.Black)
	plain.SetMinSize(fyne.NewSize(5, 5))
	other := Relayout(plain)
	other.Resize(fyne.NewSize(30, 30))
	if plain.Size() != fyne.NewSize(30, 30) {
		t.Errorf("relayout sizes a plain child to fill: %v", plain.Size())
	}
	if Relayout().MinSize() != fyne.NewSize(0, 0) {
		t.Error("an empty relayout has no size")
	}
}
