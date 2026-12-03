package calendar

import (
	"bytes"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"
)

// rawEvent holds everything parsed from a single VEVENT block before
// recurrence expansion.
type rawEvent struct {
	uid          string
	summary      string
	start        time.Time
	end          time.Time
	location     string
	joinURL      string
	organizer    string
	status       MeetingStatus
	showAs       ShowAs
	isAllDay     bool
	rrule        string
	exdates      []time.Time
	recurrenceID time.Time // non-zero means this is an override
	// original_start identifies an occurrence of a recurring event: its
	// RECURRENCE-ID, or the start the rule gave it. Zero for single events.
	original_start time.Time
	sequence       int
	description    string
}

// Parse converts raw .ics bytes into a list of Meetings.
// calendarIdx is passed through to each Meeting.
func Parse(data []byte, calendarIdx int) ([]Meeting, error) {
	cal, err := ics.ParseCalendar(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse ics: %w", err)
	}

	// Collect VTIMEZONE definitions from the feed.
	vtimezones := map[string]*time.Location{}
	// golang-ical doesn't expose VTIMEZONE components directly; we fall back
	// to the Windows mapping and standard IANA names.

	var events []rawEvent
	for _, comp := range cal.Components {
		ev, ok := comp.(*ics.VEvent)
		// A truncated feed can leave a typed nil VEvent in the list.
		if !ok || ev == nil {
			continue
		}
		re, err := parseVEvent(ev, vtimezones)
		if err != nil {
			continue // skip malformed events
		}
		events = append(events, re)
	}

	expanded := expandRecurrences(events)

	meetings := make([]Meeting, 0, len(expanded))
	for _, re := range expanded {
		if re.status == StatusCancelled {
			continue
		}
		meetings = append(meetings, Meeting{
			UID:     re.uid,
			Summary: re.summary,
			// Recurrence expansion is done in the event's own zone (so DST is
			// handled correctly); everything downstream wants local time.
			Start:       re.start.In(time.Local),
			End:         re.end.In(time.Local),
			Location:    re.location,
			JoinURL:     re.joinURL,
			Organizer:   re.organizer,
			Status:      re.status,
			ShowAs:      re.showAs,
			IsAllDay:    re.isAllDay,
			CalendarIdx: calendarIdx,
			Sequence:    re.sequence,

			is_placeholder: is_placeholder_event(re),
			occurrence:     occurrence_id(re),
		})
	}
	sort.SliceStable(meetings, func(i, j int) bool {
		return meetings[i].Start.Before(meetings[j].Start)
	})
	return meetings, nil
}

// occurrence_id is "" for a single event and the original start of an
// occurrence otherwise, so a moved occurrence still matches its old self.
func occurrence_id(re rawEvent) string {
	if re.original_start.IsZero() {
		return ""
	}
	return re.original_start.UTC().Format("20060102T150405Z")
}

func parseVEvent(ev *ics.VEvent, vtimezones map[string]*time.Location) (rawEvent, error) {
	re := rawEvent{}

	if p := ev.GetProperty(ics.ComponentPropertyUniqueId); p != nil {
		re.uid = p.Value
	}
	// Synthetic UID when missing so we can still track reminders.
	if re.uid == "" {
		if p := ev.GetProperty(ics.ComponentPropertySummary); p != nil {
			re.uid = "noid-" + p.Value
		} else {
			re.uid = "noid-unknown"
		}
	}

	if p := ev.GetProperty(ics.ComponentPropertySummary); p != nil {
		re.summary = p.Value
	}

	var err error
	re.start, re.isAllDay, err = parseDT(ev.GetProperty(ics.ComponentPropertyDtStart), vtimezones)
	if err != nil {
		return re, fmt.Errorf("DTSTART: %w", err)
	}

	propDuration := ics.ComponentProperty(ics.PropertyDuration)
	if end := ev.GetProperty(ics.ComponentPropertyDtEnd); end != nil {
		re.end, _, err = parseDT(end, vtimezones)
		if err != nil {
			re.end = re.start
		}
	} else if dur := ev.GetProperty(propDuration); dur != nil {
		d, err2 := time.ParseDuration(durationToGo(dur.Value))
		if err2 == nil {
			re.end = re.start.Add(d)
		} else {
			re.end = re.start
		}
	} else {
		re.end = re.start
	}

	if p := ev.GetProperty(ics.ComponentPropertyLocation); p != nil {
		re.location = p.Value
		re.joinURL = extractURL(p.Value)
	}
	if p := ev.GetProperty(ics.ComponentPropertyUrl); p != nil && re.joinURL == "" {
		re.joinURL = p.Value
	}
	if p := ev.GetProperty(ics.ComponentPropertyDescription); p != nil {
		re.description = p.Value
		if re.joinURL == "" {
			re.joinURL = extractConferenceURL(p.Value)
		}
	}

	if p := ev.GetProperty(ics.ComponentPropertyOrganizer); p != nil {
		re.organizer = strings.TrimPrefix(p.Value, "mailto:")
	}

	re.status = parseStatus(ev)
	re.showAs = parseShowAs(ev)

	if p := ev.GetProperty(ics.ComponentPropertyRrule); p != nil {
		re.rrule = p.Value
	}

	for _, p := range ev.Properties {
		if p.IANAToken == string(ics.ComponentPropertyExdate) {
			t, _, err := parseDT(&p, vtimezones)
			if err == nil {
				re.exdates = append(re.exdates, t)
			}
		}
	}

	propRecurrenceID := ics.ComponentProperty(ics.PropertyRecurrenceId)
	if p := ev.GetProperty(propRecurrenceID); p != nil {
		re.recurrenceID, _, _ = parseDT(p, vtimezones)
	}

	if p := ev.GetProperty(ics.ComponentPropertySequence); p != nil {
		_, _ = fmt.Sscanf(p.Value, "%d", &re.sequence)
	}

	return re, nil
}

// parseDT extracts a time from a DTSTART or DTEND property.
// Returns (time, isAllDay, error).
func parseDT(p *ics.IANAProperty, vtimezones map[string]*time.Location) (time.Time, bool, error) {
	if p == nil {
		return time.Time{}, false, fmt.Errorf("property is nil")
	}
	val := p.Value

	// DATE value (all-day): YYYYMMDD
	if isDateValue(p) || len(val) == 8 {
		// An all-day event starts at local midnight, not midnight UTC.
		t, err := time.ParseInLocation("20060102", val, time.Local)
		return t, true, err
	}

	// Get TZID parameter. Strip surrounding quotes Outlook sometimes adds.
	tzName := ""
	if vals, ok := p.ICalParameters["TZID"]; ok && len(vals) > 0 {
		tzName = strings.Trim(vals[0], `"'`)
	}

	// UTC (Z suffix).
	if strings.HasSuffix(val, "Z") {
		t, err := time.ParseInLocation("20060102T150405Z", val, time.UTC)
		return t, false, err
	}

	// Floating time (no zone specified) is wall-clock time wherever the
	// user happens to be (RFC 5545 section 3.3.5).
	if tzName == "" {
		t, err := time.ParseInLocation("20060102T150405", val, time.Local)
		return t, false, err
	}

	loc := ResolveTimezone(tzName, vtimezones)
	t, err := time.ParseInLocation("20060102T150405", val, loc)
	return t, false, err
}

func isDateValue(p *ics.IANAProperty) bool {
	if vals, ok := p.ICalParameters["VALUE"]; ok {
		for _, v := range vals {
			if v == "DATE" {
				return true
			}
		}
	}
	return false
}

func parseStatus(ev *ics.VEvent) MeetingStatus {
	p := ev.GetProperty(ics.ComponentPropertyStatus)
	if p == nil {
		return StatusConfirmed
	}
	switch strings.ToUpper(p.Value) {
	case "TENTATIVE":
		return StatusTentative
	case "CANCELLED":
		return StatusCancelled
	default:
		return StatusConfirmed
	}
}

func parseShowAs(ev *ics.VEvent) ShowAs {
	// TRANSP:TRANSPARENT means free.
	if p := ev.GetProperty(ics.ComponentPropertyTransp); p != nil {
		if strings.ToUpper(p.Value) == "TRANSPARENT" {
			return ShowAsFree
		}
	}
	// X-MICROSOFT-CDO-BUSYSTATUS overrides.
	for _, p := range ev.Properties {
		if strings.EqualFold(p.IANAToken, "X-MICROSOFT-CDO-BUSYSTATUS") {
			switch strings.ToUpper(p.Value) {
			case "FREE":
				return ShowAsFree
			case "TENTATIVE":
				return ShowAsTentative
			case "OOF":
				return ShowAsOOF
			case "WORKINGELSEWHERE":
				return ShowAsWorkingElsewhere
			}
		}
	}
	return ShowAsBusy
}

// extractURL finds the first http(s) URL in a string.
func extractURL(s string) string {
	for _, word := range strings.Fields(s) {
		word = trimURLWord(word)
		u, err := url.ParseRequestURI(word)
		if err == nil && (u.Scheme == "http" || u.Scheme == "https") {
			return word
		}
	}
	return ""
}

// trimURLWord strips the brackets and punctuation that commonly surround a
// link in free text, e.g. Teams invites write "<https://teams...>".
func trimURLWord(word string) string {
	return strings.Trim(word, "<>()[]\"',;")
}

// conference_hosts is a priority list of known video-conferencing domains.
// URLs matching these are preferred over generic https:// links.
var conference_hosts = []string{
	"teams.microsoft.com",
	"meet.google.com",
	"zoom.us",
	"webex.com",
	"gotomeeting.com",
	"bluejeans.com",
	"whereby.com",
}

// extractConferenceURL scans text for a known video-conferencing URL first,
// then falls back to any https URL.
func extractConferenceURL(text string) string {
	for _, word := range strings.Fields(text) {
		word = trimURLWord(word)
		u, err := url.ParseRequestURI(word)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			continue
		}
		for _, host := range conference_hosts {
			if u.Hostname() == host || strings.HasSuffix(u.Hostname(), "."+host) {
				return word
			}
		}
	}
	return extractURL(text)
}

// durationToGo converts an iCal DURATION string like P1DT2H30M to a Go
// duration string.  It is intentionally simple — it handles the common cases
// Outlook produces.
func durationToGo(s string) string {
	// iCal: P[n]DT[n]H[n]M[n]S → Go: [n*24]h[n]h[n]m[n]s
	s = strings.TrimPrefix(s, "P")
	var days, hours, mins, secs int
	tPart := false
	i := 0
	for i < len(s) {
		if s[i] == 'T' {
			tPart = true
			i++
			continue
		}
		j := i
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j == i || j >= len(s) {
			break
		}
		n := 0
		_, _ = fmt.Sscanf(s[i:j], "%d", &n)
		switch s[j] {
		case 'D':
			days = n
		case 'H':
			hours = n
		case 'M':
			if tPart {
				mins = n
			}
		case 'S':
			secs = n
		case 'W':
			days = n * 7
		}
		i = j + 1
	}
	total := time.Duration(days)*24*time.Hour +
		time.Duration(hours)*time.Hour +
		time.Duration(mins)*time.Minute +
		time.Duration(secs)*time.Second
	return total.String()
}
