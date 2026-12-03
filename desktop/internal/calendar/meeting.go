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
	// IsFreeBusy marks an anonymous block from a free/busy-only feed. Its
	// Summary is a generated display name, not the feed's placeholder.
	IsFreeBusy bool

	// is_placeholder is true when the event carried nothing but a
	// placeholder title ("Busy", "Tentative", ...) and times.
	is_placeholder bool
	// occurrence tells occurrences of one recurring event apart; see
	// occurrence_id.
	occurrence string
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
