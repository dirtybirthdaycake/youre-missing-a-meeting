package popover

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/engine"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/ui/theme"
)

// TestPopover_TimezoneChangeWhileRunning changes the Timezone setting the way
// the app does (Stop, UpdateSettings, Start) while the engine fetches and a
// UI goroutine keeps redrawing the popover from it. Run under -race it shows
// nothing shares the zone unsafely; the popover follows each change without
// a restart and the process zone is never touched.
func TestPopover_TimezoneChangeWhileRunning(t *testing.T) {
	// Three days out, so the popover shows it as "Next: <day> <time>".
	start := time.Now().UTC().Add(72 * time.Hour).Truncate(time.Minute)
	feed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const dt = "20060102T150405Z"
		_, _ = w.Write([]byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\n" +
			"UID:tz@test\r\nSUMMARY:Zone Meeting\r\n" +
			"DTSTART:" + start.Format(dt) + "\r\n" +
			"DTEND:" + start.Add(30*time.Minute).Format(dt) + "\r\n" +
			"END:VEVENT\r\nEND:VCALENDAR\r\n"))
	}))
	defer feed.Close()

	state, err := calendar.LoadState(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Settings{
		CheckIntervalSeconds: 60,
		Calendars:            []config.CalendarConfig{{URL: feed.URL, ReminderMinutes: []int{5}}},
		Timezone:             "UTC",
	}
	eng := engine.New(cfg, state, nil, "")
	eng.Start()
	defer eng.Stop()
	<-eng.Refresh()

	a := test.NewTempApp(t)
	a.Settings().SetTheme(theme.New())
	local_before := time.Local

	// The UI goroutine owns the popover: it redraws as the tray's ticker
	// does and runs whatever the test hands it.
	ui := make(chan func())
	stop := make(chan struct{})
	ui_done := make(chan struct{})
	var h *harness
	go func() {
		defer close(ui_done)
		h = &harness{}
		h.p = New(Options{
			Source:    eng,
			Calendars: func() []config.CalendarConfig { return cfg.Calendars },
			RunOnUI:   func(f func()) { f() },
			Now:       eng.Now,
		})
		win := test.NewTempWindow(t, h.p.Content())
		win.Resize(fyne.NewSize(Width, MaxHeight))
		for {
			select {
			case <-stop:
				return
			case f := <-ui:
				f()
			default:
				h.p.Tick()
				h.p.Update()
				time.Sleep(time.Millisecond)
			}
		}
	}()
	on_ui := func(f func()) {
		done := make(chan struct{})
		ui <- func() { f(); close(done) }
		<-done
	}

	for _, zone := range []string{"Pacific/Kiritimati", "UTC", "America/St_Johns"} {
		eng.Stop()
		cfg.Timezone = zone
		eng.UpdateSettings(cfg)
		eng.Start()
		<-eng.Refresh()

		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		in := start.In(loc)
		want := "Next: " + in.Format("Mon 2 Jan") + " " + in.Format("15:04") + " · Zone Meeting"
		var got string
		on_ui(func() {
			h.p.Update()
			got = h.texts()
		})
		if !strings.Contains(got, want) {
			t.Errorf("%s: popover = %q, want %q", zone, got, want)
		}
		if eng.Now().Location().String() != zone {
			t.Errorf("%s: engine Now in %v", zone, eng.Now().Location())
		}
	}
	close(stop)
	<-ui_done
	if time.Local != local_before {
		t.Error("time.Local was changed")
	}
}
