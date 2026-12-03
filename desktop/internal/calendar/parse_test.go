package calendar

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseBasic(t *testing.T) {
	data := loadTestdata(t, "basic.ics")
	meetings, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(meetings) != 1 {
		t.Fatalf("want 1 meeting, got %d", len(meetings))
	}
	m := meetings[0]
	if m.Summary != "Weekly Sync" {
		t.Errorf("summary = %q", m.Summary)
	}
	if m.IsAllDay {
		t.Error("should not be all-day")
	}
	if m.Start.IsZero() {
		t.Error("start is zero")
	}
}

func TestParseAllDay(t *testing.T) {
	data := loadTestdata(t, "allday.ics")
	meetings, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(meetings) != 1 {
		t.Fatalf("want 1 meeting, got %d", len(meetings))
	}
	if !meetings[0].IsAllDay {
		t.Error("event should be all-day")
	}
}

func TestParseWindowsTimezone(t *testing.T) {
	data := loadTestdata(t, "windows_tz.ics")
	meetings, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(meetings) == 0 {
		t.Fatal("no meetings parsed")
	}
	m := meetings[0]
	// The event is "10:00 Eastern Standard Time" = "15:00 UTC" (UTC-5 in March before DST).
	// Parse converts to local time, so compare the instant rather than the
	// wall-clock hour, which would match UTC on a machine that runs in UTC.
	want := time.Date(2024, 3, 1, 15, 0, 0, 0, time.UTC)
	if !m.Start.Equal(want) {
		t.Errorf("timezone was not applied: start %v, want %v", m.Start.UTC(), want)
	}
}

func TestParseCancelledMeeting(t *testing.T) {
	data := loadTestdata(t, "cancelled.ics")
	meetings, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	// Cancelled meetings are filtered out of the returned slice.
	for _, m := range meetings {
		if m.Status == StatusCancelled {
			t.Errorf("cancelled meeting should be excluded: %s", m.Summary)
		}
	}
}

func TestParseFreeBusy(t *testing.T) {
	data := loadTestdata(t, "freebusy.ics")
	meetings, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(meetings) == 0 {
		t.Fatal("no meetings")
	}
	if meetings[0].ShowAs != ShowAsFree {
		t.Errorf("show_as = %v, want free", meetings[0].ShowAs)
	}
}

func TestParseDurationOnly(t *testing.T) {
	data := loadTestdata(t, "duration_only.ics")
	meetings, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(meetings) == 0 {
		t.Fatal("no meetings")
	}
	m := meetings[0]
	if m.End.IsZero() || !m.End.After(m.Start) {
		t.Errorf("end time not calculated from DURATION: start=%v end=%v", m.Start, m.End)
	}
}

func TestParseMissingUID(t *testing.T) {
	data := loadTestdata(t, "no_uid.ics")
	meetings, err := Parse(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(meetings) == 0 {
		t.Fatal("no meetings")
	}
	if meetings[0].UID == "" {
		t.Error("UID should be synthesised when missing")
	}
}

// Parse returns an error for completely invalid ICS bytes.
func TestParse_InvalidICS(t *testing.T) {
	_, err := Parse([]byte("not ics content at all"), 0)
	if err == nil {
		t.Error("expected error for invalid ICS content")
	}
}

func testdataDir() string {
	return filepath.Join("..", "..", "..", "testdata")
}

func loadTestdata(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join(testdataDir(), name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("testdata %s not found: %v", name, err)
	}
	return data
}

func mustParseTime(layout, value string) time.Time {
	t, err := time.Parse(layout, value)
	if err != nil {
		panic(err)
	}
	return t
}

// A feed cut off mid-event must not crash the parser (and with it the app).
func TestParse_TruncatedEventDoesNotPanic(t *testing.T) {
	meetings, err := Parse([]byte("BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\n"), 0)
	if err == nil && len(meetings) != 0 {
		t.Errorf("truncated feed produced meetings: %+v", meetings)
	}
}
