package settings

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// walk visits every object under o, descending into containers and widget
// renderers.
func walk(o fyne.CanvasObject, visit func(fyne.CanvasObject)) {
	if o == nil {
		return
	}
	visit(o)
	switch v := o.(type) {
	case *fyne.Container:
		for _, c := range v.Objects {
			walk(c, visit)
		}
	case fyne.Widget:
		for _, c := range test.WidgetRenderer(v).Objects() {
			walk(c, visit)
		}
	}
}

// roots is the window content plus any open dialogs.
func roots(win fyne.Window) []fyne.CanvasObject {
	out := []fyne.CanvasObject{win.Content()}
	return append(out, win.Canvas().Overlays().List()...)
}

func find_button(win fyne.Window, label string) *widget.Button {
	var found *widget.Button
	for _, r := range roots(win) {
		walk(r, func(o fyne.CanvasObject) {
			if b, ok := o.(*widget.Button); ok && b.Text == label {
				found = b
			}
		})
	}
	return found
}

// icon_buttons returns the icon-only buttons (edit, test, delete per row).
func icon_buttons(win fyne.Window) []*widget.Button {
	var out []*widget.Button
	walk(win.Content(), func(o fyne.CanvasObject) {
		if b, ok := o.(*widget.Button); ok && b.Text == "" && b.Icon != nil && b.Visible() {
			out = append(out, b)
		}
	})
	return out
}

// select_tab switches the settings window to the named tab.
func select_tab(t *testing.T, win fyne.Window, name string) {
	t.Helper()
	var tabs *container.AppTabs
	walk(win.Content(), func(o fyne.CanvasObject) {
		if at, ok := o.(*container.AppTabs); ok {
			tabs = at
		}
	})
	if tabs == nil {
		t.Fatal("no tabs")
	}
	for i, item := range tabs.Items {
		if item.Text == name {
			tabs.SelectIndex(i)
			return
		}
	}
	t.Fatalf("no %q tab", name)
}

func find_entry(win fyne.Window, placeholder string) *widget.Entry {
	var found *widget.Entry
	for _, r := range roots(win) {
		walk(r, func(o fyne.CanvasObject) {
			if e, ok := o.(*widget.Entry); ok && e.PlaceHolder == placeholder {
				found = e
			}
		})
	}
	return found
}

func find_check(win fyne.Window, label string) *widget.Check {
	var found *widget.Check
	for _, r := range roots(win) {
		walk(r, func(o fyne.CanvasObject) {
			if c, ok := o.(*widget.Check); ok && c.Text == label {
				found = c
			}
		})
	}
	return found
}

func tap(t *testing.T, win fyne.Window, label string) {
	t.Helper()
	b := find_button(win, label)
	if b == nil {
		t.Fatalf("no %q button", label)
	}
	test.Tap(b)
}

func open_settings(t *testing.T, cfg config.Settings, on_save OnSaveFunc) fyne.Window {
	t.Helper()
	// Run network checks inline so their dialogs appear before Tap returns.
	saved := run_async
	run_async = func(f func()) { f() }
	t.Cleanup(func() { run_async = saved })
	a := test.NewApp()
	t.Cleanup(a.Quit)
	win := Show(a, cfg, on_save)
	t.Cleanup(win.Close)
	return win
}

func TestSettings_AddCalendarAndSave(t *testing.T) {
	var saved config.Settings
	win := open_settings(t, config.DefaultSettings(), func(s config.Settings) error {
		saved = s
		return nil
	})

	tap(t, win, "Add Calendar")
	test.Type(find_entry(win, "https://…"), "https://example.com/cal.ics")
	test.Type(find_entry(win, "My Calendar"), "Work")
	test.Tap(find_check(win, "Mute alerts from this calendar"))
	test.Tap(find_check(win, "Skip all-day events"))
	tap(t, win, "Save") // dialog save
	tap(t, win, "Save") // window save

	if len(saved.Calendars) != 1 {
		t.Fatalf("saved %d calendars, want 1", len(saved.Calendars))
	}
	c := saved.Calendars[0]
	if c.URL != "https://example.com/cal.ics" || c.Name != "Work" || !c.Muted || !c.SkipAllDay {
		t.Errorf("saved calendar = %+v", c)
	}
}

func TestSettings_AddCalendarCancelledLeavesNothing(t *testing.T) {
	var saved config.Settings
	win := open_settings(t, config.DefaultSettings(), func(s config.Settings) error { saved = s; return nil })
	tap(t, win, "Add Calendar")
	tap(t, win, "Cancel")
	tap(t, win, "Save")
	if len(saved.Calendars) != 0 {
		t.Errorf("cancelled add left %d calendars", len(saved.Calendars))
	}
}

func TestSettings_SaveErrorShown(t *testing.T) {
	win := open_settings(t, config.DefaultSettings(), func(config.Settings) error { return errors.New("bad") })
	tap(t, win, "Save")
	if len(win.Canvas().Overlays().List()) == 0 {
		t.Error("a save error should open a dialog")
	}
}

func TestSettings_EditAndDeleteCalendar(t *testing.T) {
	cfg := config.DefaultSettings()
	cfg.Calendars = []config.CalendarConfig{
		{URL: "https://a.example.com/cal.ics", Name: "A", ReminderMinutes: []int{5}, BearerToken: "t"},
		{URL: "https://b.example.com/cal.ics", Name: "B", ReminderMinutes: []int{5}},
	}
	cfg.Webhooks = []config.WebhookConfig{{URL: "https://hook.example.com", Calendars: []int{2}}}
	var saved config.Settings
	win := open_settings(t, cfg, func(s config.Settings) error { saved = s; return nil })

	btns := icon_buttons(win) // calendar rows first: edit, test, delete ×2
	test.Tap(btns[0])
	name := find_entry(win, "My Calendar")
	name.SetText("Renamed")
	tap(t, win, "Save")

	test.Tap(icon_buttons(win)[2]) // delete the first calendar
	tap(t, win, "Save")

	if len(saved.Calendars) != 1 || saved.Calendars[0].Name != "B" {
		t.Errorf("saved calendars = %+v", saved.Calendars)
	}
	if got := saved.Webhooks[0].Calendars; len(got) != 1 || got[0] != 1 {
		t.Errorf("webhook scope should be reindexed to calendar 1, got %v", got)
	}
}

func TestSettings_AddAndEditWebhook(t *testing.T) {
	cfg := config.DefaultSettings()
	cfg.Calendars = []config.CalendarConfig{{URL: "https://a.example.com/cal.ics", Name: "A", ReminderMinutes: []int{5}}}
	var saved config.Settings
	win := open_settings(t, cfg, func(s config.Settings) error { saved = s; return nil })
	select_tab(t, win, "Webhooks")

	tap(t, win, "Add Webhook")
	test.Type(find_entry(win, "https://…"), "https://hooks.example.com/x")
	find_entry(win, "Authorization: Bearer token\nX-Custom: value").SetText("X-Key: 1")
	tap(t, win, "Save")
	tap(t, win, "Save")
	if len(saved.Webhooks) != 1 || saved.Webhooks[0].Headers["X-Key"] != "1" {
		t.Fatalf("saved webhooks = %+v", saved.Webhooks)
	}

	btns := icon_buttons(win)
	test.Tap(btns[0]) // edit
	tap(t, win, "Cancel")
	test.Tap(icon_buttons(win)[2]) // delete
	tap(t, win, "Save")
	if len(saved.Webhooks) != 0 {
		t.Errorf("webhook not deleted: %+v", saved.Webhooks)
	}
}

func TestSettings_AddWebhookCancelled(t *testing.T) {
	var saved config.Settings
	win := open_settings(t, config.DefaultSettings(), func(s config.Settings) error { saved = s; return nil })
	select_tab(t, win, "Webhooks")
	tap(t, win, "Add Webhook")
	tap(t, win, "Cancel")
	tap(t, win, "Save")
	if len(saved.Webhooks) != 0 {
		t.Errorf("cancelled add left %d webhooks", len(saved.Webhooks))
	}
}

func TestSettings_GeneralTab(t *testing.T) {
	var saved config.Settings
	win := open_settings(t, config.DefaultSettings(), func(s config.Settings) error { saved = s; return nil })
	select_tab(t, win, "General")

	test.Tap(find_check(win, "Start at login"))
	test.Tap(find_check(win, "Send daily meeting agenda at"))
	test.Tap(find_check(win, "Desktop notifications"))
	test.Tap(find_check(win, "Also alert on renames and location changes"))
	find_entry(win, "08:00").SetText("07:30")
	find_entry(win, "system default  (e.g. America/New_York)").SetText("Europe/Berlin")
	tap(t, win, "Send test notification")

	var entries []*widget.Entry
	walk(win.Content(), func(o fyne.CanvasObject) {
		if e, ok := o.(*widget.Entry); ok && e.PlaceHolder == "" {
			entries = append(entries, e)
		}
	})
	// Check interval, late window, change window.
	values := []string{"30", "5", "48"}
	for i, e := range entries {
		if i < len(values) {
			e.SetText(values[i])
		}
	}
	tap(t, win, "Save")

	if !saved.StartAtLogin || !saved.DailyAgendaEnabled || saved.DesktopNotifications || !saved.ChangeAlertDetails {
		t.Errorf("checks not saved: %+v", saved)
	}
	if saved.DailyAgendaTime != "07:30" || saved.Timezone != "Europe/Berlin" {
		t.Errorf("entries not saved: %+v", saved)
	}
	if saved.CheckIntervalSeconds != 30 || saved.LateWindowMinutes != 5 || saved.ChangeWindowHours != 48 {
		t.Errorf("numbers not saved: interval %d, late %d, window %d", saved.CheckIntervalSeconds, saved.LateWindowMinutes, saved.ChangeWindowHours)
	}
}

func TestSettings_ImportExportButtonsOpenDialogs(t *testing.T) {
	win := open_settings(t, config.DefaultSettings(), func(config.Settings) error { return nil })
	tap(t, win, "Import .env…")
	tap(t, win, "Export .env…")
	if len(win.Canvas().Overlays().List()) == 0 {
		t.Error("import/export should open file dialogs")
	}
}

func TestImportExportEnv(t *testing.T) {
	s := &state{}
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://a.example.com/cal.ics\nOUTLOOK_ALERTS_WEBHOOK_URL=https://hook.example.com\n"
	if err := import_env(s, strings.NewReader(src)); err != nil {
		t.Fatal(err)
	}
	if len(s.calendars) != 1 || len(s.webhooks) != 1 {
		t.Fatalf("imported %d calendars, %d webhooks", len(s.calendars), len(s.webhooks))
	}
	var out bytes.Buffer
	if err := export_env(s, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "OUTLOOK_ALERTS_CALENDAR_URL=https://a.example.com/cal.ics") {
		t.Errorf("export = %q", out.String())
	}
}

type failing_rw struct{}

func (failing_rw) Read([]byte) (int, error)  { return 0, errors.New("boom") }
func (failing_rw) Write([]byte) (int, error) { return 0, errors.New("boom") }

func TestImportExportEnv_Errors(t *testing.T) {
	s := &state{}
	if err := import_env(s, failing_rw{}); err == nil {
		t.Error("read error should be reported")
	}
	if err := export_env(s, failing_rw{}); err == nil {
		t.Error("write error should be reported")
	}
}

// wait_for_dialog waits until the background test shows its result.
func wait_for_dialog(t *testing.T, win fyne.Window, want int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for len(win.Canvas().Overlays().List()) < want {
		if time.Now().After(deadline) {
			t.Fatalf("no result dialog after test (have %d overlays)", len(win.Canvas().Overlays().List()))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestSettings_TestFetchAndWebhook(t *testing.T) {
	start := time.Now().Add(time.Hour).UTC().Format("20060102T150405Z")
	cal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:a\r\nSUMMARY:Standup\r\nDTSTART:" + start + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"))
	}))
	defer cal.Close()
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer hook.Close()

	cfg := config.DefaultSettings()
	cfg.Calendars = []config.CalendarConfig{{URL: cal.URL, ReminderMinutes: []int{5}, Username: "u", Password: "p"}}
	cfg.Webhooks = []config.WebhookConfig{{URL: hook.URL, Format: config.FormatJSON}}
	win := open_settings(t, cfg, func(config.Settings) error { return nil })

	test.Tap(icon_buttons(win)[1]) // calendar test
	wait_for_dialog(t, win, 1)
	select_tab(t, win, "Webhooks")
	test.Tap(icon_buttons(win)[1]) // webhook test
	wait_for_dialog(t, win, 2)
}

func TestSettings_TestFetchErrors(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer bad.Close()
	garbage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\n"))
	}))
	defer garbage.Close()

	cfg := config.DefaultSettings()
	cfg.Calendars = []config.CalendarConfig{
		{URL: bad.URL, ReminderMinutes: []int{5}},
		{URL: garbage.URL, ReminderMinutes: []int{5}},
	}
	cfg.Webhooks = []config.WebhookConfig{{URL: bad.URL, Format: config.FormatJSON}}
	win := open_settings(t, cfg, func(config.Settings) error { return nil })

	btns := icon_buttons(win)
	test.Tap(btns[1])
	wait_for_dialog(t, win, 1)
	test.Tap(btns[4])
	wait_for_dialog(t, win, 2)
	select_tab(t, win, "Webhooks")
	test.Tap(icon_buttons(win)[1])
	wait_for_dialog(t, win, 3)
}
