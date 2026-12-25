package webhook

import (
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/clockfmt"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// Webhook message text follows the 12h/24h setting; the machine-readable
// start and end stay RFC 3339.
func TestFormat_Follows24HourSetting(t *testing.T) {
	clockfmt.Set24h(true)
	t.Cleanup(func() { clockfmt.Set24h(false) })

	now := time.Date(2026, time.December, 8, 9, 0, 0, 0, time.Local)
	c := calendar.Change{Kind: calendar.ChangeCancelled, Summary: "1:1", Count: 1, Start: now.Add(6 * time.Hour), End: now.Add(7 * time.Hour)}
	data, err := Format(config.FormatSlack, Payload{Change: &c, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"text":"Cancelled: 1:1 today at 15:00"}` {
		t.Errorf("slack body = %s", data)
	}

	r := makeReminder("Standup", 5)
	data, err = Format(config.FormatDiscord, Payload{Reminder: r, Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if want := " at " + r.Meeting.Start.Format("15:04"); !strings.Contains(string(data), want) {
		t.Errorf("discord body %s should contain %q", data, want)
	}
}
