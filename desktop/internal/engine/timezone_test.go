package engine

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// TestTimezoneSetting checks that the engine keeps meetings in the Timezone
// setting's zone, and that changing the setting moves the meetings it holds
// at once, before the next fetch, without touching time.Local.
func TestTimezoneSetting(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_with_meeting_in(2 * time.Hour)))
	}))
	defer srv.Close()
	local_before := time.Local

	settings := config.Settings{
		CheckIntervalSeconds: 60,
		Calendars:            []config.CalendarConfig{{URL: srv.URL, ReminderMinutes: []int{5}}},
		Timezone:             "Asia/Tokyo",
	}
	e := New(settings, test_state(t), nil, "")
	if got := e.Now().Location().String(); got != "Asia/Tokyo" {
		t.Fatalf("Now in %s", got)
	}
	e.Start()
	<-e.Refresh()
	e.Stop()

	in_zone := func(want string) {
		t.Helper()
		ms := e.UpcomingMeetings()
		if len(ms) != 1 {
			t.Fatalf("meetings = %d", len(ms))
		}
		if got := ms[0].Start.Location().String(); got != want {
			t.Errorf("start in %s, want %s", got, want)
		}
		if got := ms[0].End.Location().String(); got != want {
			t.Errorf("end in %s, want %s", got, want)
		}
	}
	in_zone("Asia/Tokyo")

	settings.Timezone = "Europe/Berlin"
	e.UpdateSettings(settings)
	in_zone("Europe/Berlin")
	if e.parsed != nil {
		t.Error("parse cache kept across a zone change")
	}

	// Clearing the setting falls back to the system zone.
	settings.Timezone = ""
	e.UpdateSettings(settings)
	if e.Location() != time.Local {
		t.Errorf("empty setting: %v", e.Location())
	}
	in_zone(time.Local.String())

	if time.Local != local_before {
		t.Error("time.Local was changed")
	}
}
