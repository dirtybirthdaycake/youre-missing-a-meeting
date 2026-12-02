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

type flow struct{ gap, width_hint float32 }

func (f flow) rows(objs []fyne.CanvasObject, width float32) float32 {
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

func (f flow) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w := float32(0)
	for _, o := range objs {
		if o.Visible() && o.MinSize().Width > w {
			w = o.MinSize().Width
		}
	}
	// The height depends on the width we end up with, which a Fyne layout
	// cannot know when asked for its minimum, so it assumes width_hint.
	return fyne.NewSize(w, f.rows(objs, f.width_hint))
}

func (f flow) Layout(objs []fyne.CanvasObject, size fyne.Size) {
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
// chips. Its minimum height is computed for a width of width_hint, the width
// it will be given in its fixed-width window.
func NewFlow(gap, width_hint float32, objs ...fyne.CanvasObject) *fyne.Container {
	return container.New(flow{gap: gap, width_hint: width_hint}, objs...)
}
