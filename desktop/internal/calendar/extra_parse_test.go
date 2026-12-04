package calendar

import (
	"testing"
	"time"
)

// ---- extractConferenceURL ----

func TestExtractConferenceURL_Teams(t *testing.T) {
	text := "Join the meeting at https://teams.microsoft.com/l/meetup-join/abc123 or later."
	got := extractConferenceURL(text)
	if got != "https://teams.microsoft.com/l/meetup-join/abc123" {
		t.Errorf("unexpected URL: %q", got)
	}
}

func TestExtractConferenceURL_Zoom(t *testing.T) {
	text := "https://zoom.us/j/12345?pwd=abc"
	got := extractConferenceURL(text)
	if got != "https://zoom.us/j/12345?pwd=abc" {
		t.Errorf("unexpected URL: %q", got)
	}
}

func TestExtractConferenceURL_FallbackGeneric(t *testing.T) {
	text := "See https://example.com/meeting for details."
	got := extractConferenceURL(text)
	if got != "https://example.com/meeting" {
		t.Errorf("unexpected URL: %q", got)
	}
}

func TestExtractConferenceURL_PreferConferenceOverGeneric(t *testing.T) {
	text := "https://example.com/page https://meet.google.com/abc-def-ghi"
	got := extractConferenceURL(text)
	if got != "https://meet.google.com/abc-def-ghi" {
		t.Errorf("conference URL should be preferred: %q", got)
	}
}

func TestExtractConferenceURL_Empty(t *testing.T) {
	got := extractConferenceURL("No link here.")
	if got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestExtractConferenceURL_AllConferenceHosts(t *testing.T) {
	hosts := []string{
		"webex.com", "gotomeeting.com", "bluejeans.com", "whereby.com",
	}
	for _, host := range hosts {
		text := "join at https://" + host + "/room/123"
		got := extractConferenceURL(text)
		if got == "" {
			t.Errorf("expected match for %s", host)
		}
	}
}

// ---- parseShowAs ----

func TestParseShowAs_XMicrosoftBusyStatus(t *testing.T) {
	cases := []struct {
		ics  string
		want ShowAs
	}{
		{busyStatusICS("FREE"), ShowAsFree},
		{busyStatusICS("TENTATIVE"), ShowAsTentative},
		{busyStatusICS("OOF"), ShowAsOOF},
		{busyStatusICS("WORKINGELSEWHERE"), ShowAsWorkingElsewhere},
		{busyStatusICS("BUSY"), ShowAsBusy},
	}
	for _, c := range cases {
		meetings, err := Parse([]byte(c.ics), 0)
		if err != nil || len(meetings) == 0 {
			t.Fatalf("parse failed for %q: %v", c.ics, err)
		}
		if meetings[0].ShowAs != c.want {
			t.Errorf("ShowAs = %v, want %v for X-MICROSOFT-CDO-BUSYSTATUS", meetings[0].ShowAs, c.want)
		}
	}
}

func busyStatusICS(status string) string {
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:test@test\r\n" +
		"SUMMARY:Meeting\r\n" +
		"DTSTART:20260101T100000Z\r\n" +
		"DTEND:20260101T110000Z\r\n" +
		"X-MICROSOFT-CDO-BUSYSTATUS:" + status + "\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
}

// ---- parseStatus ----

func TestParseStatus_Tentative(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:uid@test\r\n" +
		"SUMMARY:Tentative\r\n" +
		"DTSTART:20260101T100000Z\r\n" +
		"DTEND:20260101T110000Z\r\n" +
		"STATUS:TENTATIVE\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	meetings, err := Parse([]byte(ics), 0)
	if err != nil || len(meetings) == 0 {
		t.Fatal("parse failed")
	}
	if meetings[0].Status != StatusTentative {
		t.Errorf("expected StatusTentative, got %v", meetings[0].Status)
	}
}

// ---- durationToGo ----

func TestDurationToGo(t *testing.T) {
	cases := []struct {
		ical string
		want time.Duration
	}{
		{"P1D", 24 * time.Hour},
		{"PT1H", time.Hour},
		{"PT30M", 30 * time.Minute},
		{"P1DT2H30M", 24*time.Hour + 2*time.Hour + 30*time.Minute},
		{"PT90S", 90 * time.Second},
		{"P1W", 7 * 24 * time.Hour},
		{"", 0},
		{"P5", 0},     // trailing number with no unit → ignored
		{"PT", 0},     // T with no following number → ignored
		{"-PT15M", 0}, // negative durations are unsupported and read as zero
	}
	for _, c := range cases {
		got_str := durationToGo(c.ical)
		var got time.Duration
		if got_str != "" {
			var err error
			got, err = time.ParseDuration(got_str)
			if err != nil {
				t.Errorf("durationToGo(%q) = %q: not parseable: %v", c.ical, got_str, err)
				continue
			}
		}
		if got != c.want {
			t.Errorf("durationToGo(%q) = %v, want %v", c.ical, got, c.want)
		}
	}
}

// ---- parseDT with VALUE=DATE ----

func TestParseDT_AllDay(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:ad@test\r\n" +
		"SUMMARY:All Day\r\n" +
		"DTSTART;VALUE=DATE:20260601\r\n" +
		"DTEND;VALUE=DATE:20260602\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	meetings, err := Parse([]byte(ics), 0)
	if err != nil || len(meetings) == 0 {
		t.Fatal("parse failed")
	}
	if !meetings[0].IsAllDay {
		t.Error("expected IsAllDay = true")
	}
}

// ---- meeting with no DTEND and no DURATION ----

func TestParse_NoDtendNoDuration(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:nd@test\r\n" +
		"SUMMARY:No End\r\n" +
		"DTSTART:20260601T100000Z\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	meetings, err := Parse([]byte(ics), 0)
	if err != nil || len(meetings) == 0 {
		t.Fatal("parse failed")
	}
	// End defaults to Start when neither DTEND nor DURATION is present.
	if !meetings[0].End.Equal(meetings[0].Start) {
		t.Errorf("expected end == start, got start=%v end=%v", meetings[0].Start, meetings[0].End)
	}
}

// ---- CalendarIdx pass-through ----

func TestParse_CalendarIdx(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:ci@test\r\n" +
		"SUMMARY:Test\r\n" +
		"DTSTART:20260601T100000Z\r\n" +
		"DTEND:20260601T110000Z\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	meetings, err := Parse([]byte(ics), 3)
	if err != nil || len(meetings) == 0 {
		t.Fatal("parse failed")
	}
	if meetings[0].CalendarIdx != 3 {
		t.Errorf("CalendarIdx = %d, want 3", meetings[0].CalendarIdx)
	}
}

// ---- Organizer ----

func TestParse_Organizer(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:org@test\r\n" +
		"SUMMARY:Org Test\r\n" +
		"DTSTART:20260601T100000Z\r\n" +
		"DTEND:20260601T110000Z\r\n" +
		"ORGANIZER:mailto:boss@example.com\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	meetings, err := Parse([]byte(ics), 0)
	if err != nil || len(meetings) == 0 {
		t.Fatal("parse failed")
	}
	if meetings[0].Organizer != "boss@example.com" {
		t.Errorf("Organizer = %q, want boss@example.com", meetings[0].Organizer)
	}
}

// ---- Location → JoinURL extraction ----

func TestParse_LocationURL(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:loc@test\r\n" +
		"SUMMARY:Location Meeting\r\n" +
		"DTSTART:20260601T100000Z\r\n" +
		"DTEND:20260601T110000Z\r\n" +
		"LOCATION:https://zoom.us/j/999\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	meetings, err := Parse([]byte(ics), 0)
	if err != nil || len(meetings) == 0 {
		t.Fatal("parse failed")
	}
	if meetings[0].JoinURL != "https://zoom.us/j/999" {
		t.Errorf("JoinURL = %q", meetings[0].JoinURL)
	}
}

// ---- URL property → JoinURL ----

func TestParse_URLProperty(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:urlp@test\r\n" +
		"SUMMARY:URL Property\r\n" +
		"DTSTART:20260601T100000Z\r\n" +
		"DTEND:20260601T110000Z\r\n" +
		"URL:https://meet.google.com/xyz\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	meetings, err := Parse([]byte(ics), 0)
	if err != nil || len(meetings) == 0 {
		t.Fatal("parse failed")
	}
	if meetings[0].JoinURL != "https://meet.google.com/xyz" {
		t.Errorf("JoinURL = %q", meetings[0].JoinURL)
	}
}

// ---- Description → JoinURL extraction ----

func TestParse_DescriptionURL(t *testing.T) {
	ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\n" +
		"UID:desc@test\r\n" +
		"SUMMARY:Desc URL\r\n" +
		"DTSTART:20260601T100000Z\r\n" +
		"DTEND:20260601T110000Z\r\n" +
		"DESCRIPTION:Join here https://teams.microsoft.com/l/meeting/abc\r\n" +
		"END:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	meetings, err := Parse([]byte(ics), 0)
	if err != nil || len(meetings) == 0 {
		t.Fatal("parse failed")
	}
	if meetings[0].JoinURL == "" {
		t.Error("expected JoinURL from description")
	}
}
