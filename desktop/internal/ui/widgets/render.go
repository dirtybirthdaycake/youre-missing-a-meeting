// Package widgets holds the reusable components from section 6 of the design
// language. Every widget reads its colors from the theme tokens on Refresh,
// so a light/dark switch in the OS repaints it correctly.
package widgets

import (
	"image/color"
	"sync/atomic"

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
	// own_only stops Refresh passing on to the objects: refresh redraws
	// what needs it. A theme change still reaches them, because Fyne walks
	// every renderer's objects itself.
	own_only bool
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

func (r *fn_renderer) Refresh() {
	refreshes.Add(1)
	if r.refresh != nil {
		r.refresh()
	}
	if r.own_only {
		return
	}
	for _, o := range r.objects {
		o.Refresh()
	}
}

// refreshes counts the redraws of this package's widgets.
var refreshes atomic.Int64

// Refreshes is how many times a widget of this package has been redrawn
// since the process started. Tests take the difference across an action to
// catch one that redraws more than it should.
func Refreshes() int64 { return refreshes.Load() }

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
