package calendar

import (
	"fmt"
	"time"
)

// MeetingStatus reflects the VEVENT STATUS property.
type MeetingStatus int

const (
	StatusConfirmed MeetingStatus = iota
	StatusTentative
	StatusCancelled
)

// ShowAs reflects TRANSP (and X-MICROSOFT-CDO-BUSYSTATUS when present).
type ShowAs int

const (
	ShowAsBusy ShowAs = iota
	ShowAsFree        // TRANSP:TRANSPARENT
	ShowAsTentative
	ShowAsOOF
	ShowAsWorkingElsewhere
)

// Response is the calendar owner's answer to an invitation: the PARTSTAT of
// their ATTENDEE line.
type Response int

const (
	// ResponseUnknown means the feed does not say: no attendee lines, or the
	// owner could not be identified.
	ResponseUnknown Response = iota
	ResponseAccepted
	ResponseTentative
	ResponseNeedsAction
	ResponseDeclined
)

// Meeting is one (possibly expanded) occurrence of a calendar event.
type Meeting struct {
	UID         string
	Summary     string
	Start       time.Time
	End         time.Time
	Location    string
	JoinURL     string // first URL found in LOCATION or URL property
	Organizer   string
	Status      MeetingStatus
	ShowAs      ShowAs
	IsAllDay    bool
	CalendarIdx int // 0-indexed calendar this was fetched from
	Sequence    int // SEQUENCE value; higher wins on duplicates
	// Response is the owner's answer to the invitation, when the feed says.
	Response Response
	// IsFreeBusy marks an anonymous block from a free/busy-only feed. Its
	// Summary is a generated display name, not the feed's placeholder.
	IsFreeBusy bool

	// is_placeholder is true when the event carried nothing but a
	// placeholder title ("Busy", "Tentative", ...) and times.
	is_placeholder bool
	// occurrence tells occurrences of one recurring event apart; see
	// occurrence_id.
	occurrence string
	// attendance is each attendee's answer, keyed by lowercased address.
	attendance map[string]Response
}

// ResponseFor is the answer email gave to the invitation. With email "" it is
// Response, the answer of the owner the feed is named after (Google names a
// primary calendar's feed after its address). The organizer has accepted,
// and an address the meeting does not list gave no answer.
func (m Meeting) ResponseFor(email string) Response {
	addr := mail_address(email)
	if addr == "" {
		return m.Response
	}
	if mail_address(m.Organizer) == addr {
		return ResponseAccepted
	}
	response, ok := m.attendance[addr]
	if !ok {
		return ResponseUnknown
	}
	return response
}

// Declined reports whether email declined the meeting; see ResponseFor.
func (m Meeting) Declined(email string) bool {
	return m.ResponseFor(email) == ResponseDeclined
}

// MatchID identifies a meeting across fetches: UID plus RECURRENCE-ID (or the
// occurrence's original start). Unlike Key it does not change when the
// meeting moves.
func (m Meeting) MatchID() string {
	if m.occurrence == "" {
		return m.UID
	}
	return m.UID + "|" + m.occurrence
}

// accepted reports whether response means the owner accepted m. A feed that
// names no response counts as accepted unless Outlook marks the meeting
// tentative, which is how it publishes an invitation not yet accepted.
func (m Meeting) accepted(response Response) bool {
	switch response {
	case ResponseAccepted:
		return true
	case ResponseUnknown:
		return m.ShowAs != ShowAsTentative
	default:
		return false
	}
}

// Key identifies one occurrence of a meeting. Every occurrence of a recurring
// event shares the same UID, so the start time has to be part of the identity;
// otherwise a reminder sent for Monday's standup would suppress Tuesday's.
func (m Meeting) Key() string {
	return fmt.Sprintf("%s@%d", m.UID, m.Start.Unix())
}

// Duration returns the meeting length.
func (m Meeting) Duration() time.Duration {
	return m.End.Sub(m.Start)
}

// Overlapping returns the meetings in all that overlap m in time, excluding m
// itself and all-day events (which overlap everything and are not conflicts).
func Overlapping(m Meeting, all []Meeting) []Meeting {
	var out []Meeting
	if m.IsAllDay {
		return out
	}
	for _, other := range all {
		if other.Key() == m.Key() || other.IsAllDay {
			continue
		}
		if m.Start.Before(other.End) && other.Start.Before(m.End) {
			out = append(out, other)
		}
	}
	return out
}
