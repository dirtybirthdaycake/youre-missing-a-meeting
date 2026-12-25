package engine

import (
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/clockfmt"
)

func TestAgendaBody_FollowsTimeFormat(t *testing.T) {
	t.Cleanup(func() { clockfmt.Set24h(false) })
	start := time.Date(2026, 12, 16, 14, 30, 0, 0, time.UTC)
	meetings := []calendar.Meeting{{Summary: "Review", Start: start}}

	clockfmt.Set24h(false)
	if body := agenda_body(meetings); !strings.Contains(body, "2:30 PM — Review") {
		t.Errorf("12-hour agenda: %q", body)
	}
	clockfmt.Set24h(true)
	if body := agenda_body(meetings); !strings.Contains(body, "14:30 — Review") {
		t.Errorf("24-hour agenda: %q", body)
	}
}
