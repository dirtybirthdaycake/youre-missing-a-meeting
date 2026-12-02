//go:build preview

package preview

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/settings"
	w "github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/widgets"
)

// find walks the object tree and returns the first object matching pred.
func find(o fyne.CanvasObject, pred func(fyne.CanvasObject) bool) fyne.CanvasObject {
	if pred(o) {
		return o
	}
	var kids []fyne.CanvasObject
	switch v := o.(type) {
	case *fyne.Container:
		kids = v.Objects
	case *container.Scroll:
		kids = []fyne.CanvasObject{v.Content}
	case fyne.Widget:
		kids = test.WidgetRenderer(v).Objects()
	}
	for _, k := range kids {
		if f := find(k, pred); f != nil {
			return f
		}
	}
	return nil
}

func sample_settings() config.Settings {
	cfg := config.DefaultSettings()
	cfg.Calendars = sample_cals
	cfg.DailyAgendaEnabled = true
	cfg.StartAtLogin = true
	cfg.Webhooks = []config.WebhookConfig{{URL: "https://hooks.slack.com/services/T01/B02/xyz", Format: config.FormatSlack, Calendars: []int{1}, Headers: map[string]string{"X-Team": "platform"}}}
	return cfg
}

func settings_content(pane string) fyne.CanvasObject {
	win := settings.ShowWithExtras(fyne.CurrentApp(), sample_settings(), func(config.Settings) error { return nil },
		settings.Extras{IsMuted: func(u string) bool { return u == sample_cals[2].URL }, Version: "1.4.0"})
	content := win.Content()
	if pane != "" {
		item := find(content, func(o fyne.CanvasObject) bool {
			s, ok := o.(*w.SidebarItem)
			return ok && s.Label == pane
		})
		test.Tap(item.(fyne.Tappable))
	}
	if pane == "" || pane == "Webhooks" {
		// Open the first row, as in the mockup.
		row := find(content, func(o fyne.CanvasObject) bool { _, ok := o.(*w.ExpandableRow); return ok })
		if row != nil {
			row.(*w.ExpandableRow).SetOpen(true)
		}
	}
	win.SetContent(widget.NewLabel(""))
	return content
}

func TestSettingsCalendars(t *testing.T) {
	render(t, "settings-calendars", fyne.NewSize(480, 760), func() fyne.CanvasObject { return settings_content("") })
}

func TestSettingsAlerts(t *testing.T) {
	render(t, "settings-alerts", fyne.NewSize(480, 540), func() fyne.CanvasObject { return settings_content("Alerts") })
}

func TestSettingsGeneral(t *testing.T) {
	render(t, "settings-general", fyne.NewSize(480, 540), func() fyne.CanvasObject { return settings_content("General") })
}

func TestSettingsWebhooks(t *testing.T) {
	render(t, "settings-webhooks", fyne.NewSize(480, 540), func() fyne.CanvasObject { return settings_content("Webhooks") })
}
