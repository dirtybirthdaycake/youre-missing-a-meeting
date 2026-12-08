package settings

import (
	"fmt"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// theme_probe sits between a theme override and its content and counts the
// refreshes that reach the content. Fyne's ThemeOverride.Refresh clears the
// text and icon caches once per widget under it and then refreshes its
// content, so every count here is at least one cache reset.
type theme_probe struct {
	widget.BaseWidget
	obj   fyne.CanvasObject
	count *int
}

func (p *theme_probe) Refresh() {
	*p.count++
	p.BaseWidget.Refresh()
}

func (p *theme_probe) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(p.obj)
}

// count_theme_refreshes makes every themed field built from now on count the
// refreshes that reach it, until the test ends.
func count_theme_refreshes(t *testing.T) *int {
	t.Helper()
	count := new(int)
	old := under_theme
	under_theme = func(obj fyne.CanvasObject) fyne.CanvasObject {
		p := &theme_probe{obj: obj, count: count}
		p.ExtendBaseWidget(p)
		return p
	}
	t.Cleanup(func() { under_theme = old })
	return count
}

// cost is what an action did: refreshes that reached a themed field (each
// clears Fyne's caches) and redraws of the app's own widgets.
type cost struct{ themed, widgets int }

func measure(themed *int, action func()) cost {
	t0, w0 := *themed, w.Refreshes()
	action()
	return cost{*themed - t0, int(w.Refreshes() - w0)}
}

// busy_settings has enough rows that a whole-pane redraw stands out.
func busy_settings() config.Settings {
	cfg := sample_settings()
	for i := 0; i < 4; i++ {
		cfg.Calendars = append(cfg.Calendars, config.CalendarConfig{
			URL: "https://c.example.com/c.ics", Name: "Extra", ReminderMinutes: []int{5},
		})
	}
	cfg.Webhooks = append(cfg.Webhooks,
		config.WebhookConfig{URL: "tgram://123456789:AAExampleTokenExampleTokenExampleTok/12345", Format: config.FormatApprise},
		config.WebhookConfig{URL: "https://hooks.example.com/y", Format: config.FormatJSON},
	)
	return cfg
}

func open_busy_settings(t *testing.T) (*state, *int) {
	t.Helper()
	sync_seams(t) // no autosave timer left running into the next test
	themed := count_theme_refreshes(t)
	s := new_test_state(t, busy_settings(), func(config.Settings) error { return nil })
	s.win.SetContent(s.pane_host)
	s.win.Resize(fyne.NewSize(window_width-sidebar_width, window_height))
	return s, themed
}

func TestCost_ExpandingARow(t *testing.T) {
	s, themed := open_busy_settings(t)
	s.open_cals[0] = true
	s.show_pane(pane_calendars)
	rows := of_type[*w.ExpandableRow](s.pane_host)
	if len(rows) != 6 {
		t.Fatalf("rows = %d", len(rows))
	}
	headers := tappable_headers(t, rows)

	// The first time, the row's editor is built: each of its themed fields
	// is refreshed once as it is made, and none of the other rows' are.
	first := measure(themed, func() { test.Tap(headers[1]) })
	t.Logf("first expand (builds the editor): %+v", first)
	if !rows[1].Open {
		t.Fatal("the row did not open")
	}
	// The pane makes room for the editor, which is laid out below its header.
	if body := rows[1].Body; body == nil || body.Size().Height < 100 || rows[1].Size().Height < body.Size().Height {
		t.Errorf("the opened row was not laid out: row %v, body %v", rows[1].Size(), rows[1].Body)
	}
	if rows[2].Position().Y < rows[1].Position().Y+rows[1].Size().Height {
		t.Error("the next row was not moved below the opened one")
	}
	fields := len(of_type[*theme_probe](rows[1]))
	if fields == 0 || first.themed > fields {
		t.Errorf("building one editor refreshed %d themed fields; it has %d", first.themed, fields)
	}

	// After that, opening and closing redraw the row's header and nothing
	// else: no field, in this row or another.
	for _, step := range []string{"collapse", "expand"} {
		got := measure(themed, func() { test.Tap(headers[1]) })
		t.Logf("%s: %+v", step, got)
		if got.themed != 0 {
			t.Errorf("%s refreshed %d themed fields; it should refresh none", step, got.themed)
		}
		if got.widgets > 8 {
			t.Errorf("%s redrew %d widgets; only the row's header should be redrawn", step, got.widgets)
		}
	}
}

func TestCost_ClosedRowsAreNotBuilt(t *testing.T) {
	s, _ := open_busy_settings(t)
	s.show_pane(pane_calendars)
	if n := len(of_type[*widget.Entry](s.pane_host)); n != 0 {
		t.Errorf("a pane of closed rows built %d entries; editors should be built when a row is opened", n)
	}
	s.open_cals[2] = true
	s.rebuild_pane()
	if of_type[*widget.Entry](s.pane_host) == nil {
		t.Error("an open row has its editor")
	}
}

func tappable_headers(t *testing.T, rows []*w.ExpandableRow) []fyne.Tappable {
	t.Helper()
	var out []fyne.Tappable
	for _, row := range rows {
		for _, o := range test.WidgetRenderer(row).Objects() {
			if tap, ok := o.(fyne.Tappable); ok {
				out = append(out, tap)
			}
		}
	}
	if len(out) != len(rows) {
		t.Fatalf("found %d headers for %d rows", len(out), len(rows))
	}
	return out
}

// Adding a custom reminder puts its chip in place and keeps the "+ min" box,
// so several can be typed one after another (#205).
func TestCustomReminder_AddsChipInPlace(t *testing.T) {
	sync_seams(t)
	s := new_test_state(t, sample_settings(), func(config.Settings) error { return nil })
	s.open_cals[0] = true
	s.win.SetContent(s.pane_host)
	s.win.Resize(fyne.NewSize(window_width-sidebar_width, window_height))
	s.show_pane(pane_calendars)
	root := fyne.CanvasObject(s.pane_host)
	scroll := s.pane_scroll
	add := entry_placeholder(root, "+ min")
	if add == nil {
		t.Fatal("no + min box")
	}
	for _, typed := range []string{"45", "7", "45", "10"} {
		add.SetText(typed)
		add.OnSubmitted(typed)
	}
	if got := s.cfg.Calendars[0].ReminderMinutes; fmt.Sprint(got) != "[45 10 7 5]" {
		t.Errorf("reminders = %v", got)
	}
	if s.pane_scroll != scroll || entry_placeholder(s.pane_host, "+ min") != add {
		t.Error("the pane was rebuilt for a custom reminder")
	}
	var labels []string
	for _, o := range visible_objects(s.pane_host) {
		if c, ok := o.(*w.Chip); ok && strings.HasSuffix(c.Label, "m") && c.Toggle {
			state := "off"
			if c.Selected {
				state = "on"
			}
			labels = append(labels, c.Label+":"+state)
		}
	}
	want := "0m:off 1m:off 5m:on 7m:on 10m:on 15m:off 30m:off 45m:on"
	if got := strings.Join(labels, " "); got != want {
		t.Errorf("chips = %s, want %s", got, want)
	}
	// The new chips are laid out, not left at the origin on top of the
	// first. (45m fits on the row 30m is on, so the row of chips keeps its
	// height and nothing above it changes size.)
	first := chip(s.pane_host, "0m")
	for _, label := range []string{"7m", "45m"} {
		c := chip(s.pane_host, label)
		if c == nil || c.Size().Width == 0 || c.Position() == first.Position() {
			t.Errorf("the new %s chip was not laid out", label)
		}
	}
}
