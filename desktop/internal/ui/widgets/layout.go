package widgets

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// ---- Panel ---------------------------------------------------------------

// Panel is a rounded, filled box with inner padding (the hero card, the
// paused banner, the sidebar background).
type Panel struct {
	widget.BaseWidget
	Content fyne.CanvasObject
	Fill    fyne.ThemeColorName
	Stroke  fyne.ThemeColorName // "" for no border
	Radius  float32
	PadX    float32
	PadY    float32
}

// NewPanel creates a panel.
func NewPanel(content fyne.CanvasObject, fill fyne.ThemeColorName, radius, pad_x, pad_y float32) *Panel {
	p := &Panel{Content: content, Fill: fill, Radius: radius, PadX: pad_x, PadY: pad_y}
	p.ExtendBaseWidget(p)
	return p
}

// SetFill changes the fill token and redraws.
// An unchanged fill is not redrawn: a Panel refresh repaints its whole
// content, and the popover sets the hero's fill every second.
func (p *Panel) SetFill(fill fyne.ThemeColorName) {
	if p.Fill == fill {
		return
	}
	p.Fill = fill
	p.Refresh()
}

func (p *Panel) children() []fyne.CanvasObject { return []fyne.CanvasObject{p.Content} }

func (p *Panel) CreateRenderer() fyne.WidgetRenderer {
	bg := new_rect(p.Radius)
	r := &fn_renderer{objects: []fyne.CanvasObject{bg, p.Content}}
	r.refresh = func() {
		bg.CornerRadius = p.Radius
		bg.FillColor = transparent()
		if p.Fill != "" {
			bg.FillColor = col(p.Fill)
		}
		bg.StrokeWidth = 0
		if p.Stroke != "" {
			bg.StrokeColor = col(p.Stroke)
			bg.StrokeWidth = 1
		}
	}
	r.min = func() fyne.Size {
		m := p.Content.MinSize()
		return fyne.NewSize(m.Width+p.PadX*2, m.Height+p.PadY*2)
	}
	r.layout = func(s fyne.Size) {
		bg.Resize(s)
		p.Content.Move(fyne.NewPos(p.PadX, p.PadY))
		p.Content.Resize(fyne.NewSize(s.Width-p.PadX*2, s.Height-p.PadY*2))
	}
	r.refresh()
	return r
}

// ---- Divider -------------------------------------------------------------

// Divider is a 1 px horizontal hairline in the line token.
type Divider struct {
	widget.BaseWidget
}

// NewDivider creates a divider.
func NewDivider() *Divider {
	d := &Divider{}
	d.ExtendBaseWidget(d)
	return d
}

func (d *Divider) CreateRenderer() fyne.WidgetRenderer {
	line := canvas.NewRectangle(color.Transparent)
	r := &fn_renderer{objects: []fyne.CanvasObject{line}}
	r.refresh = func() { line.FillColor = col(theme.ColorLine) }
	r.min = func() fyne.Size { return fyne.NewSize(0, 1) }
	r.layout = func(s fyne.Size) { line.Resize(fyne.NewSize(s.Width, 1)) }
	r.refresh()
	return r
}

// ---- Dot -----------------------------------------------------------------

// Dot is a small circle: filled when Active, an outline when not.
type Dot struct {
	widget.BaseWidget
	Active   bool
	Diameter float32
}

// NewDot creates a dot.
func NewDot(active bool, diameter float32) *Dot {
	d := &Dot{Active: active, Diameter: diameter}
	d.ExtendBaseWidget(d)
	return d
}

func (d *Dot) CreateRenderer() fyne.WidgetRenderer {
	c := canvas.NewCircle(color.Transparent)
	r := &fn_renderer{objects: []fyne.CanvasObject{c}}
	r.refresh = func() {
		if d.Active {
			c.FillColor = col(theme.ColorFg)
			c.StrokeWidth = 0
			return
		}
		c.FillColor = transparent()
		c.StrokeColor = col(theme.ColorFg3)
		c.StrokeWidth = 1.5
	}
	r.min = func() fyne.Size { return fyne.NewSize(d.Diameter, d.Diameter) }
	r.layout = func(s fyne.Size) {
		center_in(c, fyne.NewSize(d.Diameter, d.Diameter), fyne.NewPos(0, 0), s)
	}
	r.refresh()
	return r
}

// ---- ListGroup -----------------------------------------------------------

// ListGroup stacks rows inside a rounded hairline border with dividers
// between them.
type ListGroup struct {
	widget.BaseWidget
	rows []fyne.CanvasObject
}

// NewListGroup creates a group from rows.
func NewListGroup(rows ...fyne.CanvasObject) *ListGroup {
	g := &ListGroup{rows: rows}
	g.ExtendBaseWidget(g)
	return g
}

// SetRows replaces the rows.
func (g *ListGroup) SetRows(rows ...fyne.CanvasObject) {
	g.rows = rows
	g.Refresh()
}

func (g *ListGroup) children() []fyne.CanvasObject { return g.rows }

func (g *ListGroup) CreateRenderer() fyne.WidgetRenderer {
	border := new_rect(theme.RadiusCard)
	border.StrokeWidth = 1
	r := &fn_renderer{}
	var lines []*canvas.Rectangle
	var built_for []fyne.CanvasObject
	same_rows := func() bool {
		if len(built_for) != len(g.rows) {
			return false
		}
		for i := range built_for {
			if built_for[i] != g.rows[i] {
				return false
			}
		}
		return true
	}
	rebuild := func() {
		lines = nil
		objs := []fyne.CanvasObject{}
		for i, row := range g.rows {
			if i > 0 {
				l := canvas.NewRectangle(col(theme.ColorLine))
				lines = append(lines, l)
				objs = append(objs, l)
			}
			objs = append(objs, row)
		}
		// The border is drawn last so row hover fills stay inside the outline.
		objs = append(objs, border)
		r.objects = objs
		built_for = append([]fyne.CanvasObject(nil), g.rows...)
	}
	r.refresh = func() {
		if !same_rows() {
			rebuild()
		}
		for _, l := range lines {
			l.FillColor = col(theme.ColorLine)
		}
		border.FillColor = transparent()
		border.StrokeColor = col(theme.ColorLine)
		r.Layout(g.Size())
	}
	visible := func() []fyne.CanvasObject {
		var out []fyne.CanvasObject
		for _, row := range g.rows {
			if row.Visible() {
				out = append(out, row)
			}
		}
		return out
	}
	r.min = func() fyne.Size {
		w, h := float32(0), float32(0)
		rows := visible()
		for i, row := range rows {
			m := row.MinSize()
			if m.Width > w {
				w = m.Width
			}
			h += m.Height
			if i > 0 {
				h++
			}
		}
		return fyne.NewSize(w+2, h+2)
	}
	r.layout = func(s fyne.Size) {
		border.Resize(s)
		for _, l := range lines {
			l.Hide()
		}
		y := float32(1)
		shown := 0
		for _, row := range g.rows {
			if !row.Visible() {
				continue
			}
			if shown > 0 && shown-1 < len(lines) {
				l := lines[shown-1]
				l.Show()
				l.Resize(fyne.NewSize(s.Width-2, 1))
				l.Move(fyne.NewPos(1, y))
				y++
			}
			shown++
			h := row.MinSize().Height
			row.Resize(fyne.NewSize(s.Width-2, h))
			row.Move(fyne.NewPos(1, y))
			y += h
		}
	}
	rebuild()
	r.refresh()
	return r
}

// ---- ListRow -------------------------------------------------------------

// ListRow is a settings row: title and optional subtitle on the left and
// trailing controls on the right.
type ListRow struct {
	widget.BaseWidget
	Title    *Text
	Subtitle *Text
	Trailing []fyne.CanvasObject
	MinH     float32
}

// NewListRow creates a row. subtitle may be "".
func NewListRow(title, subtitle string, trailing ...fyne.CanvasObject) *ListRow {
	r := &ListRow{Title: NewText(title), Trailing: trailing, MinH: theme.HeightRow}
	if subtitle != "" {
		r.Subtitle = NewStyledText(subtitle, theme.TextCaption, theme.ColorFg3)
		r.Subtitle.Ellipsis = true
	}
	r.Title.Ellipsis = true
	r.ExtendBaseWidget(r)
	return r
}

func (lr *ListRow) children() []fyne.CanvasObject { return lr.Trailing }

func (lr *ListRow) CreateRenderer() fyne.WidgetRenderer {
	objs := []fyne.CanvasObject{lr.Title}
	if lr.Subtitle != nil {
		objs = append(objs, lr.Subtitle)
	}
	objs = append(objs, lr.Trailing...)
	r := &fn_renderer{objects: objs}
	const pad_x, gap = 12, 10
	text_h := func() float32 {
		h := lr.Title.MinSize().Height
		if lr.Subtitle != nil {
			h += lr.Subtitle.MinSize().Height
		}
		return h
	}
	trailing_w := func() float32 {
		w := float32(0)
		for _, t := range lr.Trailing {
			w += t.MinSize().Width + gap
		}
		return w
	}
	r.min = func() fyne.Size {
		h := text_h() + 16
		for _, t := range lr.Trailing {
			if t.MinSize().Height+16 > h {
				h = t.MinSize().Height + 16
			}
		}
		if h < lr.MinH {
			h = lr.MinH
		}
		return fyne.NewSize(pad_x*2+lr.Title.MinSize().Width+trailing_w(), h)
	}
	r.layout = func(s fyne.Size) {
		x := s.Width - pad_x
		for i := len(lr.Trailing) - 1; i >= 0; i-- {
			t := lr.Trailing[i]
			m := t.MinSize()
			x -= m.Width
			t.Resize(m)
			t.Move(fyne.NewPos(x, (s.Height-m.Height)/2))
			x -= gap
		}
		text_w := x - pad_x
		y := (s.Height - text_h()) / 2
		th := lr.Title.MinSize().Height
		lr.Title.Resize(fyne.NewSize(text_w, th))
		lr.Title.Move(fyne.NewPos(pad_x, y))
		if lr.Subtitle != nil {
			sh := lr.Subtitle.MinSize().Height
			lr.Subtitle.Resize(fyne.NewSize(text_w, sh))
			lr.Subtitle.Move(fyne.NewPos(pad_x, y+th))
		}
	}
	return r
}

// ---- ExpandableRow -------------------------------------------------------

// ExpandableRow is a list row with a leading dot, title, subtitle and a
// chevron. Tapping the header shows or hides Body below it, inside the same
// list group.
//
// Opening or closing redraws the header only. The row's height changes with
// it, so whoever owns the layout around the row lays it out again from
// OnToggle (see Reflow).
type ExpandableRow struct {
	widget.BaseWidget
	hover_state
	Title    *Text
	Subtitle *Text
	Lead     fyne.CanvasObject // optional, e.g. a Dot
	// Body is what the open row shows. A row made by NewLazyExpandableRow
	// has none until it is first opened.
	Body     fyne.CanvasObject
	Open     bool
	OnToggle func(open bool)
	header   *row_header
	build    func() fyne.CanvasObject
	host     *fyne.Container
}

// NewExpandableRow creates a collapsed row.
func NewExpandableRow(title, subtitle string, lead, body fyne.CanvasObject) *ExpandableRow {
	e := &ExpandableRow{Title: NewText(title), Subtitle: NewStyledText(subtitle, theme.TextCaption, theme.ColorFg3), Lead: lead, Body: body}
	e.Title.Ellipsis = true
	e.Subtitle.Ellipsis = true
	e.header = &row_header{owner: e}
	e.header.on_change = e.header.Refresh
	e.header.ExtendBaseWidget(e.header)
	e.host = container.NewStack()
	e.ExtendBaseWidget(e)
	return e
}

// NewLazyExpandableRow creates a collapsed row whose body is built by build
// the first time the row is open, so a list of rows does not pay for the
// editors nobody looks at.
func NewLazyExpandableRow(title, subtitle string, lead fyne.CanvasObject, build func() fyne.CanvasObject) *ExpandableRow {
	e := NewExpandableRow(title, subtitle, lead, nil)
	e.build = build
	return e
}

// SetOpen expands or collapses the row without calling OnToggle.
func (e *ExpandableRow) SetOpen(open bool) {
	e.Open = open
	e.Refresh()
}

// sync builds the body if the row is open and has none yet, and shows or
// hides it to match Open.
func (e *ExpandableRow) sync() {
	if e.Open && e.Body == nil && e.build != nil {
		// build is cleared first: it may measure the row it is being
		// built for, which comes back here.
		build := e.build
		e.build = nil
		e.Body = build()
	}
	if e.Body != nil && (len(e.host.Objects) != 1 || e.host.Objects[0] != e.Body) {
		e.host.Objects = []fyne.CanvasObject{e.Body}
		e.host.Layout.Layout(e.host.Objects, e.host.Size())
	}
	// The body is hidden as well as its holder, so Body.Visible() says
	// whether the row is open.
	if e.Open {
		e.host.Show()
	} else {
		e.host.Hide()
	}
	if e.Body == nil {
		return
	}
	if e.Open {
		e.Body.Show()
	} else {
		e.Body.Hide()
	}
}

func (e *ExpandableRow) children() []fyne.CanvasObject {
	if e.Body == nil {
		return nil
	}
	return []fyne.CanvasObject{e.Body}
}

func (e *ExpandableRow) CreateRenderer() fyne.WidgetRenderer {
	// The body is not refreshed with the row: opening a row changes nothing
	// inside it, and a refresh there redraws every field of the editor.
	r := &fn_renderer{objects: []fyne.CanvasObject{e.header, e.host}, own_only: true}
	r.refresh = func() {
		e.sync()
		e.header.Refresh()
	}
	r.min = func() fyne.Size {
		m := e.header.MinSize()
		if e.Open && e.Body != nil {
			b := e.Body.MinSize()
			m.Height += b.Height
			if b.Width > m.Width {
				m.Width = b.Width
			}
		}
		return m
	}
	r.layout = func(s fyne.Size) {
		hh := e.header.MinSize().Height
		e.header.Resize(fyne.NewSize(s.Width, hh))
		e.header.Move(fyne.NewPos(0, 0))
		e.host.Resize(fyne.NewSize(s.Width, s.Height-hh))
		e.host.Move(fyne.NewPos(0, hh))
	}
	r.refresh()
	return r
}

type row_header struct {
	widget.BaseWidget
	hover_state
	pointer_cursor
	owner *ExpandableRow
}

func (h *row_header) Tapped(*fyne.PointEvent) {
	e := h.owner
	e.Open = !e.Open
	e.Refresh()
	canvas.Refresh(e)
	if e.OnToggle != nil {
		e.OnToggle(e.Open)
	}
}

func (h *row_header) CreateRenderer() fyne.WidgetRenderer {
	e := h.owner
	bg := canvas.NewRectangle(color.Transparent)
	chev := canvas.NewImageFromResource(nil)
	objs := []fyne.CanvasObject{bg}
	if e.Lead != nil {
		objs = append(objs, e.Lead)
	}
	objs = append(objs, e.Title, e.Subtitle, chev)
	r := &fn_renderer{objects: objs}
	r.refresh = func() {
		bg.FillColor = transparent()
		if h.hovered {
			bg.FillColor = col(theme.ColorSurface2)
		}
		name := theme.IconChevron
		if e.Open {
			name = theme.IconChevDown
		}
		chev.Resource = theme.Icon(name, theme.ColorFg3)
	}
	r.min = func() fyne.Size {
		h := e.Title.MinSize().Height + e.Subtitle.MinSize().Height + 16
		if h < theme.HeightRow {
			h = theme.HeightRow
		}
		return fyne.NewSize(120, h)
	}
	r.layout = func(s fyne.Size) {
		bg.Resize(s)
		x := float32(12)
		if e.Lead != nil {
			m := e.Lead.MinSize()
			e.Lead.Resize(m)
			e.Lead.Move(fyne.NewPos(x, (s.Height-m.Height)/2))
			x += m.Width + 10
		}
		chev.Resize(fyne.NewSize(14, 14))
		chev.Move(fyne.NewPos(s.Width-12-14, (s.Height-14)/2))
		text_w := s.Width - 12 - 14 - 10 - x
		th := e.Title.MinSize().Height
		sh := e.Subtitle.MinSize().Height
		y := (s.Height - th - sh) / 2
		e.Title.Resize(fyne.NewSize(text_w, th))
		e.Title.Move(fyne.NewPos(x, y))
		e.Subtitle.Resize(fyne.NewSize(text_w, sh))
		e.Subtitle.Move(fyne.NewPos(x, y+th))
	}
	r.refresh()
	return r
}

// ---- SectionToggle -------------------------------------------------------

// SectionToggle is an uppercase caption header with a chevron and a count
// that collapses the list beneath it.
type SectionToggle struct {
	widget.BaseWidget
	pointer_cursor
	Label    string
	Count    string
	Open     bool
	OnToggle func(open bool)
}

// NewSectionToggle creates a section header.
func NewSectionToggle(label string, open bool, toggled func(bool)) *SectionToggle {
	s := &SectionToggle{Label: label, Open: open, OnToggle: toggled}
	s.ExtendBaseWidget(s)
	return s
}

// SetCount changes the right-aligned count.
func (s *SectionToggle) SetCount(c string) {
	s.Count = c
	s.Refresh()
}

func (s *SectionToggle) Tapped(*fyne.PointEvent) {
	s.Open = !s.Open
	s.Refresh()
	if s.OnToggle != nil {
		s.OnToggle(s.Open)
	}
}

func (s *SectionToggle) CreateRenderer() fyne.WidgetRenderer {
	chev := canvas.NewImageFromResource(nil)
	label := NewStyledText(s.Label, theme.TextCaption, theme.ColorFg3)
	label.Bold = true
	label.Upper = true
	count := NewStyledText("", theme.TextCaption, theme.ColorFg3)
	r := &fn_renderer{objects: []fyne.CanvasObject{chev, label, count}}
	r.refresh = func() {
		name := theme.IconChevron
		if s.Open {
			name = theme.IconChevDown
		}
		chev.Resource = theme.Icon(name, theme.ColorFg3)
		label.Text = s.Label
		count.Text = s.Count
	}
	r.min = func() fyne.Size {
		return fyne.NewSize(18+label.MinSize().Width+count.MinSize().Width+8, label.MinSize().Height+4)
	}
	r.layout = func(sz fyne.Size) {
		chev.Resize(fyne.NewSize(12, 12))
		chev.Move(fyne.NewPos(0, (sz.Height-12)/2))
		lm := label.MinSize()
		label.Resize(lm)
		label.Move(fyne.NewPos(18, (sz.Height-lm.Height)/2))
		cm := count.MinSize()
		count.Resize(cm)
		count.Move(fyne.NewPos(sz.Width-cm.Width, (sz.Height-cm.Height)/2))
	}
	r.refresh()
	return r
}

// ---- SidebarItem ---------------------------------------------------------

// SidebarItem is one entry in the settings sidebar.
type SidebarItem struct {
	widget.BaseWidget
	hover_state
	pointer_cursor
	Label    string
	Icon     theme.IconName
	Current  bool
	OnTapped func()
}

// NewSidebarItem creates a sidebar entry.
func NewSidebarItem(label string, icon theme.IconName, tapped func()) *SidebarItem {
	s := &SidebarItem{Label: label, Icon: icon, OnTapped: tapped}
	s.on_change = s.Refresh
	s.ExtendBaseWidget(s)
	return s
}

// SetCurrent marks this item as the shown pane.
func (s *SidebarItem) SetCurrent(v bool) {
	if s.Current == v {
		return
	}
	s.Current = v
	s.Refresh()
}

func (s *SidebarItem) Tapped(*fyne.PointEvent) {
	if s.OnTapped != nil {
		s.OnTapped()
	}
}

func (s *SidebarItem) CreateRenderer() fyne.WidgetRenderer {
	bg := new_rect(theme.RadiusControl)
	icon := canvas.NewImageFromResource(nil)
	label := canvas.NewText("", nil)
	label.TextSize = theme.TextSmall
	r := &fn_renderer{objects: []fyne.CanvasObject{bg, icon, label}}
	r.refresh = func() {
		label.Text = s.Label
		token := theme.ColorFg2
		bg.FillColor = transparent()
		bg.StrokeWidth = 0
		label.TextStyle = fyne.TextStyle{}
		if s.hovered {
			bg.FillColor = col(theme.ColorSurface3)
			token = theme.ColorFg
		}
		if s.Current {
			bg.FillColor = col(theme.ColorSurface)
			bg.StrokeColor = col(theme.ColorLine)
			bg.StrokeWidth = 1
			token = theme.ColorFg
			label.TextStyle = fyne.TextStyle{Bold: true}
		}
		label.Color = col(token)
		icon.Resource = theme.Icon(s.Icon, token)
	}
	r.min = func() fyne.Size {
		ts := fyne.MeasureText(s.Label, theme.TextSmall, fyne.TextStyle{Bold: true})
		return fyne.NewSize(10+15+8+ts.Width+10, 32)
	}
	r.layout = func(sz fyne.Size) {
		bg.Resize(sz)
		icon.Resize(fyne.NewSize(15, 15))
		icon.Move(fyne.NewPos(10, (sz.Height-15)/2))
		ts := fyne.MeasureText(s.Label, theme.TextSmall, label.TextStyle)
		label.Resize(ts)
		label.Move(fyne.NewPos(33, (sz.Height-ts.Height)/2))
	}
	r.refresh()
	return r
}

// ---- SavedIndicator ------------------------------------------------------

// SaveState is what the saved indicator shows.
type SaveState int

const (
	Saved SaveState = iota
	Saving
	SaveFailed
)

// SavedIndicator shows "Saving…", "✓ Saved" or "Couldn't save".
type SavedIndicator struct {
	widget.BaseWidget
	State  SaveState
	Reason string
}

// NewSavedIndicator creates an indicator in the Saved state.
func NewSavedIndicator() *SavedIndicator {
	s := &SavedIndicator{}
	s.ExtendBaseWidget(s)
	return s
}

// SetState changes what is shown. reason is used only for SaveFailed.
// Every keystroke in the settings window sets Saving, so an unchanged state is
// not redrawn.
func (s *SavedIndicator) SetState(state SaveState, reason string) {
	if s.State == state && s.Reason == reason {
		return
	}
	s.State = state
	s.Reason = reason
	s.Refresh()
}

func (s *SavedIndicator) CreateRenderer() fyne.WidgetRenderer {
	tick := canvas.NewImageFromResource(nil)
	label := NewStyledText("", theme.TextCaption, theme.ColorFg3)
	label.Ellipsis = true
	r := &fn_renderer{objects: []fyne.CanvasObject{tick, label}}
	r.refresh = func() {
		switch s.State {
		case Saving:
			tick.Hide()
			label.Text = "Saving…"
			label.Token = theme.ColorFg3
		case SaveFailed:
			tick.Hide()
			label.Text = "Couldn't save"
			if s.Reason != "" {
				label.Text = s.Reason
			}
			label.Token = theme.ColorAlert
		default:
			tick.Show()
			tick.Resource = theme.Icon(theme.IconCheck, theme.ColorOk)
			label.Text = "Saved"
			label.Token = theme.ColorFg3
		}
	}
	r.min = func() fyne.Size { return fyne.NewSize(80, 24) }
	r.layout = func(sz fyne.Size) {
		x := float32(10)
		if tick.Visible() {
			tick.Resize(fyne.NewSize(12, 12))
			tick.Move(fyne.NewPos(x, (sz.Height-12)/2))
			x += 18
		}
		lm := label.MinSize()
		label.Resize(fyne.NewSize(sz.Width-x, lm.Height))
		label.Move(fyne.NewPos(x, (sz.Height-lm.Height)/2))
	}
	r.refresh()
	return r
}
