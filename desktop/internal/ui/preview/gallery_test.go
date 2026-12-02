//go:build preview

package preview

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

func TestGallery(t *testing.T) {
	render(t, "gallery", fyne.NewSize(420, 0), func() fyne.CanvasObject {
		chips := container.NewHBox(w.NewChip("5m", nil), w.NewToggleChip("10m", true, nil), w.NewChip("30m", nil), w.NewChipEntry("+ min", nil))
		pills := container.NewHBox(w.NewCalendarPill("Work", true, nil), w.NewCalendarPill("Holidays", false, nil))
		btns := container.NewHBox(
			w.NewIconTextButton("Join Zoom", theme.IconVideo, w.ButtonPrimary, nil),
			w.NewButton("Test feed", w.ButtonSecondary, nil),
			w.NewButton("Remove", w.ButtonDanger, nil),
			w.NewIconButton(theme.IconRefresh, nil),
		)
		sw := w.NewSwitch(true, nil)
		sw_alert := w.NewSwitch(true, nil)
		sw_alert.Alert = true
		group := w.NewListGroup(
			w.NewListRow("Desktop notifications", "Native OS notification for each reminder", w.NewSwitch(true, nil)),
			w.NewListRow("Start at login", "", w.NewSwitch(false, nil)),
			w.NewExpandableRow("Personal", "calendar.google.com/…/basic.ics · 10 min", w.NewDot(true, 10), w.NewText("body")),
		)
		side := container.NewVBox(w.NewSidebarItem("Calendars", theme.IconCalendar, nil), w.NewSidebarItem("Alerts", theme.IconBell, nil))
		side.Objects[0].(*w.SidebarItem).SetCurrent(true)
		return bg(container.NewVBox(
			w.NewSectionToggle("Later today", true, nil),
			chips, pills, btns,
			container.NewHBox(sw, sw_alert, w.NewSwitch(false, nil)),
			group,
			side,
			w.NewSavedIndicator(),
		))
	})
}
