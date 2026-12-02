package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func TestFetchOne_AppliesFreeBusy(t *testing.T) {
	start := time.Now().UTC().Add(time.Hour).Truncate(time.Minute)
	const fmt_dt = "20060102T150405Z"
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\nUID:a@test\r\nSUMMARY:Busy\r\n" +
		"DTSTART:" + start.Format(fmt_dt) + "\r\nDTEND:" + start.Add(30*time.Minute).Format(fmt_dt) + "\r\n" +
		"END:VEVENT\r\nEND:VCALENDAR\r\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics))
	}))
	defer srv.Close()

	meetings, err := fetch_one(context.Background(), config.CalendarConfig{URL: srv.URL, Name: "Work"}, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(meetings) != 1 || !meetings[0].IsFreeBusy || meetings[0].Summary != "Busy block on Work" {
		t.Errorf("fetched = %+v, want one free/busy block named for the calendar", meetings)
	}
	if !strings.HasPrefix(meetings[0].UID, "freebusy-") {
		t.Errorf("UID = %q, want slot identity", meetings[0].UID)
	}
}
