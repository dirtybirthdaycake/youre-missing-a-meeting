package widgets

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// RefreshGate holds a pane's content and lets a caller lay it out again
// without refreshing every widget in it.
//
// A Fyne refresh walks the whole tree below it, and each theme override
// under it clears Fyne's text and icon caches as it goes, so every text is
// measured and every icon drawn again. A refresh is only needed to repaint
// what changed; when a pane only needs to be laid out again (a row's detail
// shown or hidden), Light does that and leaves the rest alone (#202).
// Any other Refresh, such as Fyne's own on a theme change, still reaches
// everything.
type RefreshGate struct {
	widget.BaseWidget
	Content fyne.CanvasObject
	light   bool
}

// NewRefreshGate wraps content.
func NewRefreshGate(content fyne.CanvasObject) *RefreshGate {
	g := &RefreshGate{Content: content}
	g.ExtendBaseWidget(g)
	return g
}

// Light runs f, typically a Refresh of a scroll that holds the gate, with
// refreshes of the content held back: the content is laid out again but its
// widgets are not refreshed. Whoever changed something has already refreshed
// that.
func (g *RefreshGate) Light(f func()) {
	g.light = true
	defer func() { g.light = false }()
	f()
}

func (g *RefreshGate) children() []fyne.CanvasObject { return []fyne.CanvasObject{g.Content} }

func (g *RefreshGate) CreateRenderer() fyne.WidgetRenderer {
	r := &fn_renderer{objects: []fyne.CanvasObject{g.Content}}
	r.min = func() fyne.Size { return g.Content.MinSize() }
	r.layout = func(s fyne.Size) {
		g.Content.Move(fyne.NewPos(0, 0))
		g.Content.Resize(s)
	}
	return &gate_renderer{fn_renderer: r, gate: g}
}

// gate_renderer is a fn_renderer that skips refreshing the content during a
// light relayout.
type gate_renderer struct {
	*fn_renderer
	gate *RefreshGate
}

func (r *gate_renderer) Refresh() {
	if !r.gate.light {
		r.fn_renderer.Refresh()
	}
	r.fn_renderer.Layout(r.gate.Size())
}
