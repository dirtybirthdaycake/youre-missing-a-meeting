package widgets

import (
	"image/color"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Themed is a theme override that is applied once, when it is made.
//
// Fyne's container.ThemeOverride applies its theme again on every Refresh,
// and applying it clears Fyne's text measurement and SVG caches once for
// every widget under it, so all text is measured and all icons drawn again.
// Themed holds a ThemeOverride but refreshes only its content, which keeps
// the theme it was given (#202).
//
// Keep the content small (one entry, one label): everything under it is
// walked when it is made.
type Themed struct {
	widget.BaseWidget
	over *container.ThemeOverride
}

// theme_walks counts the theme overrides applied, for tests.
var theme_walks atomic.Int64

// ThemeWalks reports how many theme overrides have been applied since the
// process started. Each one clears Fyne's text and icon caches once per
// widget under it, so tests use it to catch overrides applied on a refresh.
func ThemeWalks() int64 {
	return theme_walks.Load()
}

// NewThemed themes obj with th. When a ThemeScope is building, the override
// is recorded in it so it can be released with the tree.
func NewThemed(obj fyne.CanvasObject, th fyne.Theme) *Themed {
	theme_walks.Add(1)
	t := &Themed{over: container.NewThemeOverride(obj, th)}
	t.ExtendBaseWidget(t)
	if active_scope != nil {
		active_scope.themed = append(active_scope.themed, t)
	}
	return t
}

// Content returns the themed object.
func (t *Themed) Content() fyne.CanvasObject {
	return t.over.Content
}

func (t *Themed) CreateRenderer() fyne.WidgetRenderer {
	r := &fn_renderer{objects: []fyne.CanvasObject{t.over}}
	r.min = func() fyne.Size { return t.over.MinSize() }
	r.layout = func(s fyne.Size) {
		t.over.Move(fyne.NewPos(0, 0))
		t.over.Resize(s)
	}
	return &themed_renderer{fn_renderer: r, owner: t}
}

// themed_renderer refreshes the content and not the override, so a refresh
// does not apply the theme again.
type themed_renderer struct {
	*fn_renderer
	owner *Themed
}

func (r *themed_renderer) Refresh() {
	r.owner.over.Content.Refresh()
}

// ThemeScope collects the Themed objects made while a tree is built, so the
// tree can be let go of when it is replaced.
//
// Fyne records every object under a theme override in a global map. Widgets
// leave it when their renderer is destroyed, but other canvas objects (the
// rectangles and text an Entry draws) never do. Each entry holds the
// override, the override holds its content, and an Entry's callbacks reach
// the whole pane, so every pane that was ever built would stay in memory.
// Release cuts those links.
//
// TODO(#202): report upstream to Fyne that cache.OverrideTheme keeps
// non-widget objects in its overrides map for the life of the process, with
// no way to clear them, and remove Release once Fyne frees them.
type ThemeScope struct {
	themed []*Themed
}

// active_scope is the scope being built. Like all Fyne UI state it is only
// touched on the UI goroutine.
var active_scope *ThemeScope

// Build runs f with s collecting the Themed objects it makes.
func (s *ThemeScope) Build(f func()) {
	prev := active_scope
	active_scope = s
	defer func() { active_scope = prev }()
	f()
}

// released_content stands in for the content of released overrides. One
// object is shared, so Fyne's map gains a single entry for all of them.
var released_content fyne.CanvasObject = canvas.NewRectangle(color.Transparent)

// Release detaches the content of every override in s, clearing the
// callbacks of entries so nothing Fyne keeps reaches the old tree. Call it
// once the tree is off screen and will not be used again.
func (s *ThemeScope) Release() {
	for _, t := range s.themed {
		switch e := t.over.Content.(type) {
		case *widget.Entry:
			clear_entry(e)
		case *widget.SelectEntry:
			clear_entry(&e.Entry)
		}
		t.over.Content = released_content
		// Swaps the content in the override's holder. The stand-in is not a
		// widget, so this clears no cache.
		t.over.Refresh()
	}
	s.themed = nil
}

// clear_entry drops an entry's callbacks, which reach the rest of the tree.
func clear_entry(e *widget.Entry) {
	e.OnChanged = nil
	e.OnSubmitted = nil
	e.OnCursorChanged = nil
	e.Validator = nil
	e.SetOnValidationChanged(nil)
}

// CurrentThemeScope returns the scope being built, or nil. Code that makes
// more of a tree later, after its build has finished, keeps it and builds
// under it again.
func CurrentThemeScope() *ThemeScope {
	return active_scope
}

// BuildIn runs f under scope, or just runs it when scope is nil.
func BuildIn(scope *ThemeScope, f func()) {
	if scope == nil {
		f()
		return
	}
	scope.Build(f)
}
