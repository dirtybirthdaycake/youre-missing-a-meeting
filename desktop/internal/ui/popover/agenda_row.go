package popover

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// agenda_row is one "Later today" line: a mono start time, the title and
// calendar name, and a Join button revealed while the pointer is over it.
type agenda_row struct {
	widget.BaseWidget
	when, title, cal *w.Text
	join             *w.Button
	hovered          bool
}

func new_agenda_row(when, title, cal string, on_join func()) *agenda_row {
	r := &agenda_row{
		when:  w.NewStyledText(when, theme.TextSmall, theme.ColorFg2),
		title: w.NewText(title),
		cal:   w.NewStyledText(w.ShortName(cal, agenda_cal_runes), theme.TextCaption, theme.ColorFg3),
	}
	r.when.Mono = true
	r.title.Ellipsis = true
	if on_join != nil {
		r.join = w.NewButton("Join", w.ButtonSmall, on_join)
		r.join.Hide()
	}
	r.ExtendBaseWidget(r)
	return r
}

func (r *agenda_row) MouseIn(*desktop.MouseEvent) {
	r.hovered = true
	if r.join != nil {
		r.join.Show()
	}
	r.Refresh()
}

func (r *agenda_row) MouseMoved(*desktop.MouseEvent) {}

func (r *agenda_row) MouseOut() {
	r.hovered = false
	if r.join != nil {
		r.join.Hide()
	}
	r.Refresh()
}

// agenda_cal_runes caps the calendar name beside a title, so a long name
// cannot push the Join button or squeeze the title out (#205).
const agenda_cal_runes = 18

const (
	agenda_time_col = 52
	agenda_gap      = 10
	agenda_pad      = 8
)

func (r *agenda_row) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.CornerRadius = theme.RadiusControl
	objs := []fyne.CanvasObject{bg, r.when, r.title, r.cal}
	if r.join != nil {
		objs = append(objs, r.join)
	}
	return &agenda_renderer{row: r, bg: bg, objs: objs}
}

type agenda_renderer struct {
	row  *agenda_row
	bg   *canvas.Rectangle
	objs []fyne.CanvasObject
}

func (a *agenda_renderer) Destroy()                     {}
func (a *agenda_renderer) Objects() []fyne.CanvasObject { return a.objs }

func (a *agenda_renderer) MinSize() fyne.Size {
	return fyne.NewSize(200, theme.HeightRowSmall)
}

func (a *agenda_renderer) Layout(s fyne.Size) {
	r := a.row
	a.bg.Resize(s)
	x := float32(agenda_pad)
	wm := r.when.MinSize()
	r.when.Resize(fyne.NewSize(agenda_time_col, wm.Height))
	r.when.Move(fyne.NewPos(x, (s.Height-wm.Height)/2))
	x += agenda_time_col + agenda_gap

	right := s.Width - agenda_pad
	if r.join != nil {
		jm := r.join.MinSize()
		r.join.Resize(jm)
		r.join.Move(fyne.NewPos(right-jm.Width, (s.Height-jm.Height)/2))
		right -= jm.Width + agenda_gap
	}
	cm := r.cal.MinSize()
	tm := r.title.MinSize()
	title_w := right - x - cm.Width - 6
	natural := fyne.MeasureText(r.title.Text, r.title.TextSize, fyne.TextStyle{}).Width
	if natural < title_w {
		title_w = natural
	}
	if title_w < 0 {
		title_w = 0
	}
	r.title.Resize(fyne.NewSize(title_w, tm.Height))
	r.title.Move(fyne.NewPos(x, (s.Height-tm.Height)/2))
	r.cal.Resize(cm)
	// Caption shares the title's baseline.
	r.cal.Move(fyne.NewPos(x+title_w+6, (s.Height-tm.Height)/2+(tm.Height-cm.Height)-1))
}

func (a *agenda_renderer) Refresh() {
	a.bg.FillColor = color.Transparent
	if a.row.hovered {
		a.bg.FillColor = theme.Color(theme.ColorSurface2)
	}
	a.Layout(a.row.Size())
	for _, o := range a.objs {
		o.Refresh()
	}
}
