package widgets

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// Setting a value a widget already has must leave it alone; the popover sets
// the same values every second.
func TestSettersIgnoreUnchangedValues(t *testing.T) {
	test.NewTempApp(t)
	b := NewIconButton(theme.IconRefresh, func() {})
	b.SetBusy(false)
	b.SetBusy(true)
	b.SetBusy(true)
	if !b.Busy {
		t.Error("SetBusy")
	}
	txt := NewText("x")
	txt.SetToken(txt.Token)
	p := NewPanel(txt, theme.ColorAlertSoft, 4, 4, 4)
	p.SetFill(p.Fill)
	s := NewSidebarItem("Calendars", theme.IconCalendar, func() {})
	s.SetCurrent(false)
	si := NewSavedIndicator()
	si.SetState(si.State, si.Reason)
	si.SetState(SaveFailed, "disk full")
	si.SetState(SaveFailed, "disk full")
	if si.State != SaveFailed || si.Reason != "disk full" {
		t.Error("SetState")
	}
}

// Setters called for a whole group after one tap must not redraw the
// controls whose value did not change.
func TestSetters_UnchangedValueIsNotRedrawn(t *testing.T) {
	test.NewTempApp(t)
	chip := NewChip("5m", nil)
	sw := NewSwitch(true, nil)
	toggle := NewSectionToggle("Later today", true, nil)
	toggle.SetCount("3")
	refreshes := 0
	count := func(o fyne.Widget) {
		r := test.TempWidgetRenderer(t, o).(*fn_renderer)
		inner := r.refresh
		r.refresh = func() { refreshes++; inner() }
	}
	count(chip)
	count(sw)
	count(toggle)

	chip.SetSelected(false)
	sw.SetOn(true)
	toggle.SetCount("3")
	if refreshes != 0 {
		t.Errorf("unchanged values caused %d redraws, want 0", refreshes)
	}
	chip.SetSelected(true)
	sw.SetOn(false)
	toggle.SetCount("4")
	if refreshes != 3 {
		t.Errorf("changed values caused %d redraws, want 3", refreshes)
	}
}
