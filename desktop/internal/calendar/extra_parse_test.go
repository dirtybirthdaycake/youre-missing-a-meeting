package calendar

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// ---- extract_conference_url ----

func TestExtractConferenceURL_Teams(t *testing.T) {
	text := "Join the meeting at https://teams.microsoft.com/l/meetup-join/abc123 or later."
	got := extract_conference_url(text)
	if got != "https://teams.microsoft.com/l/meetup-join/abc123" {
		t.Errorf("unexpected URL: %q", got)
	}
}

func TestExtractConferenceURL_Zoom(t *testing.T) {
	text := "https://zoom.us/j/12345?pwd=abc"
	got := extract_conference_url(text)
	if got != "https://zoom.us/j/12345?pwd=abc" {
		t.Errorf("unexpected URL: %q", got)
	}
}

func TestExtractConferenceURL_FallbackGeneric(t *testing.T) {
	text := "See https://example.com/meeting for details."
	got := extract_conference_url(text)
	if got != "https://example.com/meeting" {
		t.Errorf("unexpected URL: %q", got)
	}
}

func TestExtractConferenceURL_PreferConferenceOverGeneric(t *testing.T) {
	text := "https://example.com/page https://meet.google.com/abc-def-ghi"
	got := extract_conference_url(text)
	if got != "https://meet.google.com/abc-def-ghi" {
		t.Errorf("conference URL should be preferred: %q", got)
	}
}

func TestExtractConferenceURL_Empty(t *testing.T) {
	got := extract_conference_url("No link here.")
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
		got := extract_conference_url(text)
		if got == "" {
			t.Errorf("expected match for %s", host)
		}
	}
}

// ---- parse_show_as ----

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

// ---- parse_status ----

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

// ---- ics_duration ----

func TestICSDuration(t *testing.T) {
	cases := []struct {
		ical  string
		days  int
		clock time.Duration
	}{
		{"P1D", 1, 0},
		{"+P1D", 1, 0},
		{"PT1H", 0, time.Hour},
		{"PT30M", 0, 30 * time.Minute},
		{"P1DT2H30M", 1, 2*time.Hour + 30*time.Minute},
		{"PT90S", 0, 90 * time.Second},
		{"P1W", 7, 0},
		{"", 0, 0},
		{"1H", 0, 0},  // no P
		{"P5", 0, 0},  // trailing number with no unit: ignored
		{"PT", 0, 0},  // T with no following number: ignored
		{"P1M", 0, 0}, // M before T would be months, which DURATION has not
		{"-PT15M", 0, 0},
		{"P99999999999999999999D", 1_000_000, 0}, // capped, no overflow
		{"PT99999999999999999999H", 0, 1_000_000 * time.Hour},
	}
	for _, c := range cases {
		days, clock := ics_duration(c.ical)
		if days != c.days || clock != c.clock {
			t.Errorf("ics_duration(%q) = %d days %v, want %d days %v", c.ical, days, clock, c.days, c.clock)
		}
	}
}

// A day in a DURATION is a calendar day (RFC 5545 3.3.6): across the spring
// DST change an all-day event of P1D ends at midnight, not at 1 AM the next
// day, and a timed one keeps its wall-clock time.
func TestDuration_DaysAreNominalAcrossDST(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip(err)
	}
	feed := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\nUID:allday@test\r\nSUMMARY:All day\r\n" +
		"DTSTART;VALUE=DATE:20270314\r\nDURATION:P1D\r\nEND:VEVENT\r\n" +
		"BEGIN:VEVENT\r\nUID:timed@test\r\nSUMMARY:Offsite\r\n" +
		"DTSTART;TZID=America/New_York:20270313T090000\r\nDURATION:P1DT1H\r\nEND:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	from := time.Date(2027, 3, 1, 0, 0, 0, 0, loc)
	meetings, err := ParseWindow([]byte(feed), 0, loc, from, from.AddDate(0, 1, 0))
	if err != nil || len(meetings) != 2 {
		t.Fatalf("parse: %v, %d meetings", err, len(meetings))
	}
	want := map[string]time.Time{
		"allday@test": time.Date(2027, 3, 15, 0, 0, 0, 0, loc),
		"timed@test":  time.Date(2027, 3, 14, 10, 0, 0, 0, loc),
	}
	for _, m := range meetings {
		if !m.End.Equal(want[m.UID]) {
			t.Errorf("%s ends %v, want %v", m.UID, m.End, want[m.UID])
		}
	}
}

// ---- parse_dt with VALUE=DATE ----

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

// A DTEND before DTSTART reads as a meeting that ends when it starts, and
// VALUE=date is a date whatever its case.
func TestParse_MalformedEndAndDateCase(t *testing.T) {
	feed := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\nUID:back@test\r\nSUMMARY:Backwards\r\n" +
		"DTSTART:20270310T150000Z\r\nDTEND:20270310T140000Z\r\nEND:VEVENT\r\n" +
		"BEGIN:VEVENT\r\nUID:date@test\r\nSUMMARY:Lower case\r\n" +
		"DTSTART;VALUE=date:20270311\r\nEND:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	from := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	meetings, err := ParseWindow([]byte(feed), 0, time.UTC, from, from.AddDate(0, 1, 0))
	if err != nil || len(meetings) != 2 {
		t.Fatalf("parse: %v, %d meetings", err, len(meetings))
	}
	for _, m := range meetings {
		switch m.UID {
		case "back@test":
			if !m.End.Equal(m.Start) {
				t.Errorf("backwards event: start %v, end %v; want end = start", m.Start, m.End)
			}
		case "date@test":
			if !m.IsAllDay {
				t.Error("VALUE=date event is not all day")
			}
		}
	}
}

// The URL property becomes the join link only when it is an http(s) link; a
// conference host in capitals is still recognised; a quoted PARTSTAT on the
// owner's ATTENDEE line still counts.
func TestParse_JoinLinkAndQuotedPartstat(t *testing.T) {
	feed := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nX-WR-CALNAME:me@example.com\r\n" +
		"BEGIN:VEVENT\r\nUID:js@test\r\nSUMMARY:Script\r\n" +
		"DTSTART:20270310T150000Z\r\nURL:javascript:alert(1)\r\nEND:VEVENT\r\n" +
		"BEGIN:VEVENT\r\nUID:caps@test\r\nSUMMARY:Caps\r\n" +
		"DTSTART:20270311T150000Z\r\n" +
		"DESCRIPTION:Help: https://aka.ms/help Join: https://Teams.Microsoft.com/l/meetup-join/1\r\n" +
		"ATTENDEE;PARTSTAT=\"DECLINED\":mailto:me@example.com\r\nEND:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	from := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	meetings, err := ParseWindow([]byte(feed), 0, time.UTC, from, from.AddDate(0, 1, 0))
	if err != nil || len(meetings) != 2 {
		t.Fatalf("parse: %v, %d meetings", err, len(meetings))
	}
	for _, m := range meetings {
		switch m.UID {
		case "js@test":
			if m.JoinURL != "" {
				t.Errorf("join link %q from a javascript: URL, want none", m.JoinURL)
			}
		case "caps@test":
			if m.JoinURL != "https://Teams.Microsoft.com/l/meetup-join/1" {
				t.Errorf("join link %q, want the Teams link", m.JoinURL)
			}
			if m.Response != ResponseDeclined {
				t.Errorf("response %v, want declined", m.Response)
			}
		}
	}
}

// TestParse_LongTitleAndLocationAreClipped checks an invitation cannot give
// a meeting an unbounded title or location, while the join link in a long
// location is still found and the meeting keeps its identity.
func TestParse_LongTitleAndLocationAreClipped(t *testing.T) {
	long := strings.Repeat("Quarterly planning ", 10000)
	feed := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\nSUMMARY:" + long + "\r\n" +
		"DTSTART:20270310T150000Z\r\n" +
		"LOCATION:" + long + "https://zoom.us/j/123\r\nEND:VEVENT\r\n" +
		"END:VCALENDAR\r\n"
	from := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	meetings, err := ParseWindow([]byte(feed), 0, time.UTC, from, from.AddDate(0, 1, 0))
	if err != nil || len(meetings) != 1 {
		t.Fatalf("parse: %v, %d meetings", err, len(meetings))
	}
	m := meetings[0]
	for name, v := range map[string]string{"summary": m.Summary, "location": m.Location} {
		if n := utf8.RuneCountInString(v); n != max_text_runes || !strings.HasSuffix(v, "…") {
			t.Errorf("%s: %d runes, ends %q; want %d ending in …", name, n, v[len(v)-6:], max_text_runes)
		}
	}
	if m.JoinURL != "https://zoom.us/j/123" {
		t.Errorf("join link %q, want the one at the end of the long location", m.JoinURL)
	}
	if !strings.HasPrefix(m.UID, "noid-Quarterly") || len(m.UID) < len(long) {
		t.Errorf("UID should still come from the whole title, got %d bytes", len(m.UID))
	}
}

func TestClipText(t *testing.T) {
	cases := map[string]string{
		"":                                    "",
		"Standup":                             "Standup",
		strings.Repeat("é", max_text_runes):   strings.Repeat("é", max_text_runes), // 2048 bytes, 1024 runes
		strings.Repeat("a", max_text_runes+1): strings.Repeat("a", max_text_runes-1) + "…",
	}
	for in, want := range cases {
		if got := clip_text(in); got != want {
			t.Errorf("clip_text(%d runes) = %d runes, want %d", utf8.RuneCountInString(in), utf8.RuneCountInString(got), utf8.RuneCountInString(want))
		}
	}
}

// TestJoinLink_TooLongIsSkipped checks a link too long for a chat message is
// not taken as the join link (cutting it would break it), and that the
// organizer is clipped like the title.
func TestJoinLink_TooLongIsSkipped(t *testing.T) {
	huge := "https://zoom.us/j/1?pwd=" + strings.Repeat("a", max_url_bytes)
	if got := extract_url(huge + " https://example.com/ok"); got != "https://example.com/ok" {
		t.Errorf("extract_url = %q, want the short link", got)
	}
	if got := extract_conference_url(huge + " https://teams.microsoft.com/l/1"); got != "https://teams.microsoft.com/l/1" {
		t.Errorf("extract_conference_url = %q, want the Teams link", got)
	}
	at_limit := "https://zoom.us/j/" + strings.Repeat("1", max_url_bytes-18)
	if len(at_limit) != max_url_bytes || extract_url(at_limit) != at_limit {
		t.Errorf("a link of exactly %d bytes should be kept", max_url_bytes)
	}

	feed := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
		"BEGIN:VEVENT\r\nUID:o@test\r\nSUMMARY:x\r\nDTSTART:20270310T150000Z\r\n" +
		"ORGANIZER:mailto:" + strings.Repeat("o", 5000) + "@example.com\r\n" +
		"LOCATION:" + huge + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	from := time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)
	meetings, err := ParseWindow([]byte(feed), 0, time.UTC, from, from.AddDate(0, 1, 0))
	if err != nil || len(meetings) != 1 {
		t.Fatalf("parse: %v, %d meetings", err, len(meetings))
	}
	if meetings[0].JoinURL != "" {
		t.Errorf("join link of %d bytes kept", len(meetings[0].JoinURL))
	}
	if n := utf8.RuneCountInString(meetings[0].Organizer); n != max_text_runes {
		t.Errorf("organizer has %d runes, want %d", n, max_text_runes)
	}
}
