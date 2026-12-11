package calendar

import "testing"

// Exchange publishes ORGANIZER as "MAILTO:" in capitals. The scheme must not
// end up in Meeting.Organizer, which the JSON webhook payload sends out.
func TestParse_OrganizerMailtoAnyCase(t *testing.T) {
	for _, value := range []string{"mailto:Boss@Example.com", "MAILTO:Boss@Example.com", "Mailto:Boss@Example.com"} {
		ics := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:org-1\r\n" +
			"DTSTART:20300102T100000Z\r\nDTEND:20300102T103000Z\r\nSUMMARY:Review\r\n" +
			"ORGANIZER;CN=Boss:" + value + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
		meetings, err := Parse([]byte(ics), 0)
		if err != nil {
			t.Fatalf("%s: %v", value, err)
		}
		if len(meetings) != 1 {
			t.Fatalf("%s: got %d meetings, want 1", value, len(meetings))
		}
		if got := meetings[0].Organizer; got != "Boss@Example.com" {
			t.Errorf("%s: organizer = %q, want the bare address", value, got)
		}
	}
}
