package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// grow marks a child of an HStack that takes the remaining width (and may
// shrink below its minimum, so ellipsised text fits).
type grow struct {
	fyne.CanvasObject
}

// Grow wraps obj so it absorbs the free width in an HStack.
func Grow(obj fyne.CanvasObject) fyne.CanvasObject {
	return &grow{obj}
}

// Spacer is an empty Grow, pushing what follows to the right.
func Spacer() fyne.CanvasObject {
	return Grow(canvas.NewRectangle(color.Transparent))
}

func unwrap(o fyne.CanvasObject) (fyne.CanvasObject, bool) {
	if g, ok := o.(*grow); ok {
		return g.CanvasObject, true
	}
	return o, false
}

type hstack struct {
	gap   float32
	items []fyne.CanvasObject
}

func (h *hstack) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w, ht := float32(0), float32(0)
	n := 0
	for _, o := range h.items {
		obj, is_grow := unwrap(o)
		if !obj.Visible() {
			continue
		}
		m := obj.MinSize()
		if !is_grow {
			w += m.Width
		}
		if m.Height > ht {
			ht = m.Height
		}
		n++
	}
	if n > 1 {
		w += h.gap * float32(n-1)
	}
	return fyne.NewSize(w, ht)
}

func (h *hstack) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	fixed := float32(0)
	grows := 0
	n := 0
	for _, o := range h.items {
		obj, is_grow := unwrap(o)
		if !obj.Visible() {
			continue
		}
		n++
		if is_grow {
			grows++
			continue
		}
		fixed += obj.MinSize().Width
	}
	if n > 1 {
		fixed += h.gap * float32(n-1)
	}
	extra := size.Width - fixed
	if extra < 0 {
		extra = 0
	}
	x := float32(0)
	for _, o := range h.items {
		obj, is_grow := unwrap(o)
		if !obj.Visible() {
			continue
		}
		m := obj.MinSize()
		w := m.Width
		if is_grow {
			w = extra / float32(grows)
		}
		obj.Resize(fyne.NewSize(w, m.Height))
		obj.Move(fyne.NewPos(x, (size.Height-m.Height)/2))
		x += w + h.gap
	}
}

// NewHStack lays children left to right with a fixed gap, centred
// vertically. Children wrapped with Grow share the remaining width.
func NewHStack(gap float32, items ...fyne.CanvasObject) *fyne.Container {
	l := &hstack{gap: gap, items: items}
	objs := make([]fyne.CanvasObject, len(items))
	for i, o := range items {
		objs[i], _ = unwrap(o)
	}
	return container.New(l, objs...)
}

type vstack struct{ gap float32 }

func (v vstack) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	n := 0
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		if m.Width > w {
			w = m.Width
		}
		h += m.Height
		n++
	}
	if n > 1 {
		h += v.gap * float32(n-1)
	}
	return fyne.NewSize(w, h)
}

func (v vstack) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	y := float32(0)
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		h := o.MinSize().Height
		o.Resize(fyne.NewSize(size.Width, h))
		o.Move(fyne.NewPos(0, y))
		y += h + v.gap
	}
}

// NewVStack stacks children top to bottom at full width with a fixed gap.
// Hidden children take no space.
func NewVStack(gap float32, objs ...fyne.CanvasObject) *fyne.Container {
	return container.New(vstack{gap: gap}, objs...)
}

type inset struct{ t, r, b, l float32 }

func (in inset) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 || !objs[0].Visible() {
		return fyne.NewSize(0, 0)
	}
	m := objs[0].MinSize()
	return fyne.NewSize(m.Width+in.l+in.r, m.Height+in.t+in.b)
}

func (in inset) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) == 0 {
		return
	}
	objs[0].Move(fyne.NewPos(in.l, in.t))
	objs[0].Resize(fyne.NewSize(size.Width-in.l-in.r, size.Height-in.t-in.b))
}

// Inset pads obj by top, right, bottom and left (CSS order). An inset
// around a hidden object collapses to nothing.
func Inset(obj fyne.CanvasObject, t, r, b, l float32) *fyne.Container {
	return container.New(inset{t, r, b, l}, obj)
}

// flow remembers the width it was last laid out at, because a Fyne layout is
// asked for its minimum size without being told the width it will get.
type flow struct {
	gap, width_hint float32
	width           float32
}

func (f *flow) rows(objs []fyne.CanvasObject, width float32) float32 {
	x, y, row_h := float32(0), float32(0), float32(0)
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		if x > 0 && x+m.Width > width {
			y += row_h + f.gap
			x, row_h = 0, 0
		}
		if m.Height > row_h {
			row_h = m.Height
		}
		x += m.Width + f.gap
	}
	return y + row_h
}

func (f *flow) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w := float32(0)
	for _, o := range objs {
		if o.Visible() && o.MinSize().Width > w {
			w = o.MinSize().Width
		}
	}
	// The height depends on the width: the last one laid out at, or
	// width_hint before the first layout.
	width := f.width_hint
	if f.width > 0 {
		width = f.width
	}
	return fyne.NewSize(w, f.rows(objs, width))
}

func (f *flow) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	f.width = size.Width
	x, y, row_h := float32(0), float32(0), float32(0)
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		if x > 0 && x+m.Width > size.Width {
			y += row_h + f.gap
			x, row_h = 0, 0
		}
		o.Resize(m)
		o.Move(fyne.NewPos(x, y))
		if m.Height > row_h {
			row_h = m.Height
		}
		x += m.Width + f.gap
	}
}

// NewFlow lays children left to right and wraps to new rows, like inline
// chips. Its minimum height is for the width it was last laid out at
// (width_hint until then), so after a resize its parents need a second
// layout pass to pick up the new height; see Relayout.
func NewFlow(gap, width_hint float32, objs ...fyne.CanvasObject) *fyne.Container {
	return container.New(&flow{gap: gap, width_hint: width_hint}, objs...)
}

// relayout lays out its one child at its full size, then once more if that
// pass changed the child's minimum size (a Flow inside it learning its real
// width). obj is refreshed for the second pass so containers it holds,
// such as a scroll, re-measure their content.
type relayout struct{}

func (relayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.NewSize(0, 0)
	}
	return objs[0].MinSize()
}

func (relayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		before := content_min(o)
		o.Resize(size)
		o.Move(fyne.NewPos(0, 0))
		if content_min(o) != before {
			o.Refresh()
		}
	}
}

// content_min is the minimum size of what obj shows, looking through a
// scroll container (whose own minimum ignores its content).
func content_min(obj fyne.CanvasObject) fyne.Size {
	if s, ok := obj.(*container.Scroll); ok && s.Content != nil {
		return s.Content.MinSize()
	}
	return obj.MinSize()
}

// Relayout holds a pane (typically a scroll) at full size and lays it out
// twice when a resize changes how its Flows wrap, so they never keep the
// height of a narrower or wider layout.
func Relayout(objs ...fyne.CanvasObject) *fyne.Container {
	return container.New(relayout{}, objs...)
}

// Reflow lays out the visible containers under root again, top down, after
// something inside changed (a row opened, a section was shown or hidden, an
// object was added). Nothing is refreshed. Every container is laid out,
// whether or not its own size changed; a widget is laid out when that gives
// it a new size, and this package's widgets are looked through for the
// containers they hold.
//
// Use it in place of root.Refresh() as the "measure again" signal. A refresh
// redraws every object below root, and each theme override on the way
// clears Fyne's text and icon caches.
func Reflow(root fyne.CanvasObject) {
	if root == nil {
		return
	}
	reflow(root)
	canvas.Refresh(root)
}

func reflow(obj fyne.CanvasObject) {
	if obj == nil || !obj.Visible() {
		return
	}
	switch o := obj.(type) {
	case *container.Scroll:
		if o.Content == nil {
			return
		}
		// A Flow reports its height for the width it was last laid out at,
		// so content that has just been built can change height once more
		// after its first layout.
		for pass := 0; pass < 2; pass++ {
			before := o.Content.MinSize()
			measure_scroll(o)
			reflow(o.Content)
			if o.Content.MinSize() == before {
				break
			}
		}
	case *fyne.Container:
		if o.Layout != nil {
			o.Layout.Layout(o.Objects, o.Size())
		}
		for _, child := range o.Objects {
			reflow(child)
		}
	case *container.ThemeOverride:
		reflow(o.Content)
	case parent:
		for _, child := range o.children() {
			reflow(child)
		}
	}
}

// measure_scroll makes s size its content and its bars again, keeping the
// scroll position where the content still reaches it. Scroll.Refresh does
// this too, but then refreshes the whole content. ScrollToOffset does it
// without, though only when the offset it is given differs from the current
// one, so the offset is nudged first.
func measure_scroll(s *container.Scroll) {
	at := s.Offset
	s.Offset = fyne.NewPos(at.X, at.Y+1)
	s.ScrollToOffset(at)
}

// parent is implemented by this package's widgets that hold caller-supplied
// objects, so walks can see through them.
type parent interface {
	children() []fyne.CanvasObject
}

// Walk calls visit for obj and everything it holds that can be reached
// without a renderer: containers, scrolls, theme overrides and this
// package's widgets. Where visit returns false the walk does not go into
// that object.
func Walk(obj fyne.CanvasObject, visit func(fyne.CanvasObject) bool) {
	if obj == nil || !visit(obj) {
		return
	}
	switch o := obj.(type) {
	case *fyne.Container:
		for _, child := range o.Objects {
			Walk(child, visit)
		}
	case *container.Scroll:
		Walk(o.Content, visit)
	case *container.ThemeOverride:
		Walk(o.Content, visit)
	case parent:
		for _, child := range o.children() {
			Walk(child, visit)
		}
	}
}

// released stands in for the content of a theme override that is no longer
// shown.
var released fyne.CanvasObject = canvas.NewRectangle(color.Transparent)

// ReleaseThemes lets go of what the theme overrides under objs hold. Call it
// with content that has been taken off screen for good.
//
// Fyne records the theme of every canvas object under an override in a map
// it never clears for objects that are not widgets. Each record points back
// at the override, and the override at its content, which is usually an
// entry whose callbacks reach the whole pane. Emptying the override cuts
// that chain; the small record itself stays.
func ReleaseThemes(objs ...fyne.CanvasObject) {
	var found []*container.ThemeOverride
	for _, obj := range objs {
		Walk(obj, func(o fyne.CanvasObject) bool {
			if t, ok := o.(*container.ThemeOverride); ok {
				found = append(found, t)
			}
			return true // an override can hold another
		})
	}
	for _, t := range found {
		if t.Content == released {
			continue
		}
		t.Content = released
		t.Refresh()
	}
}
