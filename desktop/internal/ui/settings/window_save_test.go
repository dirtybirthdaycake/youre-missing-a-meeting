package settings

import (
	"errors"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func find_button(t *testing.T, win fyne.Window, label string) *widget.Button {
	t.Helper()
	for _, o := range test.LaidOutObjects(win.Content()) {
		if b, ok := o.(*widget.Button); ok && b.Text == label {
			return b
		}
	}
	t.Fatalf("button %q not found", label)
	return nil
}

// overlay_has_text reports whether the topmost overlay (an open dialog)
// shows a label with the given text.
func overlay_has_text(win fyne.Window, text string) bool {
	top := win.Canvas().Overlays().Top()
	if top == nil {
		return false
	}
	for _, o := range test.LaidOutObjects(top) {
		if l, ok := o.(*widget.Label); ok && strings.Contains(l.Text, text) {
			return true
		}
	}
	return false
}

func TestSave_RejectedSettingsShowError(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	// The app's on_save validates and rejects settings with no calendar.
	on_save := func(cfg config.Settings) error {
		return errors.Join(config.Validate(cfg)...)
	}
	win := Show(a, config.DefaultSettings(), on_save)
	test.Tap(find_button(t, win, "Save"))

	if overlay_has_text(win, "Settings saved successfully.") {
		t.Error("rejected settings must not be reported as saved")
	}
	if !overlay_has_text(win, "calendar") {
		t.Error("the validation error should be shown")
	}
}

func TestSave_ValidSettingsSaved(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	cfg := config.DefaultSettings()
	cfg.Calendars = []config.CalendarConfig{{URL: "https://example.com/cal.ics", ReminderMinutes: []int{5}}}
	saved := false
	win := Show(a, cfg, func(new_cfg config.Settings) error {
		saved = true
		return errors.Join(config.Validate(new_cfg)...)
	})
	test.Tap(find_button(t, win, "Save"))

	if !saved {
		t.Error("valid settings were not saved")
	}
	if !overlay_has_text(win, "Settings saved successfully.") {
		t.Error("a successful save should be confirmed")
	}
}
