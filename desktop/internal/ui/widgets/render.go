// Package widgets holds the reusable components from section 6 of the design
// language. Every widget reads its colors from the theme tokens on Refresh,
// so a light/dark switch in the OS repaints it correctly.
package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// fn_renderer is a WidgetRenderer assembled from closures, which keeps each
// widget's drawing code in one place.
type fn_renderer struct {
	objects []fyne.CanvasObject
	layout  func(fyne.Size)
	min     func() fyne.Size
	refresh func()
	// drawn is what each icon image was last refreshed with; see Refresh.
	drawn map[*canvas.Image]image_drawing
}

// image_drawing is what an image's pixels depend on: its icon (in one color)
// and the scale of the screen it was drawn for.
type image_drawing struct {
	res   fyne.Resource
	scale float32
}

// canvas_scale is the scale of the canvas showing obj, or 0 when it is not
// on one.
func canvas_scale(obj fyne.CanvasObject) float32 {
	a := fyne.CurrentApp()
	if a == nil {
		return 0
	}
	if c := a.Driver().CanvasForObject(obj); c != nil {
		return c.Scale()
	}
	return 0
}

// fill_renderer draws obj alone, filling the widget at obj's minimum size.
func fill_renderer(obj fyne.CanvasObject) *fn_renderer {
	return &fn_renderer{
		objects: []fyne.CanvasObject{obj},
		min:     obj.MinSize,
		layout: func(s fyne.Size) {
			obj.Move(fyne.NewPos(0, 0))
			obj.Resize(s)
		},
	}
}

func (r *fn_renderer) Destroy() {}

func (r *fn_renderer) Layout(s fyne.Size) {
	if r.layout != nil {
		r.layout(s)
	}
}

func (r *fn_renderer) MinSize() fyne.Size {
	if r.min != nil {
		return r.min()
	}
	return fyne.NewSize(0, 0)
}

func (r *fn_renderer) Objects() []fyne.CanvasObject { return r.objects }

// Refresh updates the drawing and refreshes its objects.
//
// An image is refreshed only when its resource or its screen's scale has
// changed. Refreshing a canvas.Image parses its SVG again on the UI
// goroutine, and hovering a button, row or sidebar item refreshes it,
// usually with the same icon in the same color. A resize redraws the image
// on its own, and a theme change gives it a new resource (the color is part
// of it).
func (r *fn_renderer) Refresh() {
	if r.refresh != nil {
		r.refresh()
	}
	for _, o := range r.objects {
		if img, ok := o.(*canvas.Image); ok && img.Resource != nil {
			now := image_drawing{res: img.Resource, scale: canvas_scale(img)}
			if r.drawn[img] == now {
				continue
			}
			if r.drawn == nil {
				r.drawn = map[*canvas.Image]image_drawing{}
			}
			r.drawn[img] = now
		}
		o.Refresh()
	}
}

func col(token fyne.ThemeColorName) color.Color {
	return theme.Color(token)
}

func transparent() color.Color {
	return color.Transparent
}

// hover_state is embedded by widgets that react to the pointer.
type hover_state struct {
	hovered   bool
	on_change func()
}

func (h *hover_state) MouseIn(*desktop.MouseEvent) {
	h.hovered = true
	if h.on_change != nil {
		h.on_change()
	}
}

func (h *hover_state) MouseMoved(*desktop.MouseEvent) {}

func (h *hover_state) MouseOut() {
	h.hovered = false
	if h.on_change != nil {
		h.on_change()
	}
}

// pointer_cursor is embedded by clickable widgets to show a hand cursor.
type pointer_cursor struct{}

func (pointer_cursor) Cursor() desktop.Cursor { return desktop.PointerCursor }

func new_rect(radius float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.Transparent)
	r.CornerRadius = radius
	return r
}

func center_in(obj fyne.CanvasObject, size fyne.Size, area_pos fyne.Position, area fyne.Size) {
	obj.Resize(size)
	obj.Move(fyne.NewPos(area_pos.X+(area.Width-size.Width)/2, area_pos.Y+(area.Height-size.Height)/2))
}
