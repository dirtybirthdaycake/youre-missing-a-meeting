package calendar

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"
)

// raw_event holds everything parsed from a single VEVENT block before
// recurrence expansion.
type raw_event struct {
	uid           string
	summary       string
	start         time.Time
	end           time.Time
	location      string
	join_url      string
	organizer     string
	status        MeetingStatus
	show_as       ShowAs
	is_all_day    bool
	rrule         string
	exdates       []time.Time
	rdates        []time.Time // further occurrences named by RDATE lines
	recurrence_id time.Time   // non-zero means this is an override
	// original_start identifies an occurrence of a recurring event: its
	// RECURRENCE-ID, or the start the rule gave it. Zero for single events.
	original_start time.Time
	sequence       int
	description    string
	response       Response
	// attendance maps each attendee's lowercased address to their answer.
	attendance map[string]Response
}

// Parse converts raw .ics bytes into a list of Meetings in the system zone.
// calendar_idx is passed through to each Meeting.
func Parse(data []byte, calendar_idx int) ([]Meeting, error) {
	return ParseIn(data, calendar_idx, time.Local)
}

// ParseIn is Parse with an explicit display zone: meeting times come back in
// loc, and floating and all-day events are read as wall-clock time there.
// A nil loc means the system zone. Recurring events are expanded from a year
// back to 90 days ahead; callers that only need a narrower range should use
// ParseWindow, which is much cheaper for long-running series.
func ParseIn(data []byte, calendar_idx int, loc *time.Location) ([]Meeting, error) {
	from, until := default_window(time.Now())
	return ParseWindow(data, calendar_idx, loc, from, until)
}

// ParseWindow is ParseIn with an explicit expansion window: recurring events
// yield only the occurrences that overlap [from, until] (ending after from
// and starting no later than until). Single, non-recurring events are
// returned whatever their dates; callers that want only the window still
// filter those themselves.
func ParseWindow(data []byte, calendar_idx int, loc *time.Location, from, until time.Time) (meetings []Meeting, err error) {
	// A feed is outside input, read by code this package does not own (the
	// iCalendar and RRULE parsers): a panic while reading one fails that
	// feed, not the app. The panic's text is left out, as it may quote the
	// feed.
	defer func() {
		if recover() != nil {
			meetings, err = nil, errors.New("parse ics: the feed could not be read")
		}
	}()
	if loc == nil {
		loc = time.Local
	}
	cal, err := ics.ParseCalendar(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse ics: %w", err)
	}

	// VTIMEZONE definitions from the feed, for TZIDs that are neither IANA
	// nor Windows names (e.g. Exchange's "Customized Time Zone").
	vtimezones := feed_timezones(cal)

	owner := calendar_owner(cal)
	var events []raw_event
	for _, comp := range cal.Components {
		ev, ok := comp.(*ics.VEvent)
		// A truncated feed can leave a typed nil VEvent in the list.
		if !ok || ev == nil {
			continue
		}
		re, err := parse_vevent(ev, vtimezones, loc)
		if err != nil {
			continue // skip malformed events
		}
		re.response = owner_response(ev, owner)
		events = append(events, re)
	}

	expanded, err := expand_window(events, from, until)
	if err != nil {
		return nil, err
	}

	meetings = make([]Meeting, 0, len(expanded))
	for _, re := range expanded {
		if re.status == StatusCancelled {
			continue
		}
		meetings = append(meetings, Meeting{
			UID:     re.uid,
			Summary: re.summary,
			// Recurrence expansion is done in the event's own zone (so DST is
			// handled correctly); everything downstream wants the display zone.
			Start:       re.start.In(loc),
			End:         re.end.In(loc),
			Location:    re.location,
			JoinURL:     re.join_url,
			Organizer:   re.organizer,
			Status:      re.status,
			ShowAs:      re.show_as,
			IsAllDay:    re.is_all_day,
			CalendarIdx: calendar_idx,
			Sequence:    re.sequence,
			Response:    re.response,

			is_placeholder: is_placeholder_event(re),
			occurrence:     occurrence_id(re),
			attendance:     re.attendance,
		})
	}
	sort.SliceStable(meetings, func(i, j int) bool {
		return meetings[i].Start.Before(meetings[j].Start)
	})
	return meetings, nil
}

// occurrence_id is "" for a single event and the original start of an
// occurrence otherwise, so a moved occurrence still matches its old self.
func occurrence_id(re raw_event) string {
	if re.original_start.IsZero() {
		return ""
	}
	return re.original_start.UTC().Format("20060102T150405Z")
}

func parse_vevent(ev *ics.VEvent, vtimezones map[string]*time.Location, local *time.Location) (raw_event, error) {
	re := raw_event{}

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
		re.summary = clip_text(p.Value)
	}

	var err error
	re.start, re.is_all_day, err = parse_dt(ev.GetProperty(ics.ComponentPropertyDtStart), vtimezones, local)
	if err != nil {
		return re, fmt.Errorf("DTSTART: %w", err)
	}

	prop_duration := ics.ComponentProperty(ics.PropertyDuration)
	if end := ev.GetProperty(ics.ComponentPropertyDtEnd); end != nil {
		re.end, _, err = parse_dt(end, vtimezones, local)
		if err != nil {
			re.end = re.start
		}
	} else if dur := ev.GetProperty(prop_duration); dur != nil {
		re.end = add_ics_duration(re.start, dur.Value)
	} else if re.is_all_day {
		// RFC 5545 3.6.1: an all-day event with neither DTEND nor DURATION
		// lasts one day. With no end it counted as over at midnight for the
		// next meeting, change detection and snooze (#206).
		re.end = re.start.AddDate(0, 0, 1)
	} else {
		re.end = re.start
	}

	// A DTEND before DTSTART is malformed (RFC 5545 3.8.2.2); a meeting that
	// ends before it starts would count as over before it began.
	if re.end.Before(re.start) {
		re.end = re.start
	}

	if p := ev.GetProperty(ics.ComponentPropertyLocation); p != nil {
		re.location = clip_text(p.Value)
		re.join_url = extract_url(p.Value)
	}
	if p := ev.GetProperty(ics.ComponentPropertyUrl); p != nil && re.join_url == "" {
		// Only an http(s) link: the join link goes into webhook messages
		// and onto a button.
		re.join_url = extract_url(p.Value)
	}
	if p := ev.GetProperty(ics.ComponentPropertyDescription); p != nil {
		re.description = p.Value
		if re.join_url == "" {
			re.join_url = extract_conference_url(p.Value)
		}
	}

	if p := ev.GetProperty(ics.ComponentPropertyOrganizer); p != nil {
		re.organizer = clip_text(strip_mailto(p.Value))
	}

	re.status = parse_status(ev)
	re.show_as = parse_show_as(ev)
	re.attendance = parse_attendance(ev)

	if p := ev.GetProperty(ics.ComponentPropertyRrule); p != nil {
		re.rrule = p.Value
	}

	for _, p := range ev.Properties {
		switch p.IANAToken {
		case string(ics.ComponentPropertyExdate):
			re.exdates = append(re.exdates, parse_date_list(p, vtimezones, local)...)
		case string(ics.ComponentPropertyRdate):
			re.rdates = append(re.rdates, parse_date_list(p, vtimezones, local)...)
		}
	}

	prop_recurrence_id := ics.ComponentProperty(ics.PropertyRecurrenceId)
	if p := ev.GetProperty(prop_recurrence_id); p != nil {
		re.recurrence_id, _, _ = parse_dt(p, vtimezones, local)
	}

	if p := ev.GetProperty(ics.ComponentPropertySequence); p != nil {
		_, _ = fmt.Sscanf(p.Value, "%d", &re.sequence)
	}

	return re, nil
}

// parse_date_list reads every date on one EXDATE or RDATE line. RFC 5545
// allows a comma-separated list (EXDATE:20261205T100000Z,20261206T100000Z);
// each value is parsed with the line's TZID/VALUE parameters. An RDATE of
// the PERIOD form stands for its start. Unreadable values are skipped so one
// bad date does not drop the others.
func parse_date_list(p ics.IANAProperty, vtimezones map[string]*time.Location, local *time.Location) []time.Time {
	var out []time.Time
	for _, v := range strings.Split(p.Value, ",") {
		v, _, _ = strings.Cut(strings.TrimSpace(v), "/")
		if v == "" {
			continue
		}
		one := p
		one.Value = v
		if t, _, err := parse_dt(&one, vtimezones, local); err == nil {
			out = append(out, t)
		}
	}
	return out
}

// parse_dt extracts a time from a DTSTART or DTEND property. Floating and
// all-day values are read in local (nil means the system zone).
// Returns (time, is_all_day, error).
func parse_dt(p *ics.IANAProperty, vtimezones map[string]*time.Location, local *time.Location) (time.Time, bool, error) {
	if p == nil {
		return time.Time{}, false, fmt.Errorf("property is nil")
	}
	if local == nil {
		local = time.Local
	}
	val := p.Value

	// DATE value (all-day): YYYYMMDD
	if is_date_value(p) || len(val) == 8 {
		// An all-day event starts at local midnight, not midnight UTC.
		t, err := time.ParseInLocation("20060102", val, local)
		return t, true, err
	}

	// Get TZID parameter. Strip surrounding quotes Outlook sometimes adds.
	tz_name := ""
	if vals, ok := p.ICalParameters["TZID"]; ok && len(vals) > 0 {
		tz_name = strings.Trim(vals[0], `"'`)
	}

	// UTC (Z suffix).
	if strings.HasSuffix(val, "Z") {
		t, err := time.ParseInLocation("20060102T150405Z", val, time.UTC)
		return t, false, err
	}

	// Floating time (no zone specified) is wall-clock time wherever the
	// user happens to be (RFC 5545 section 3.3.5).
	if tz_name == "" {
		t, err := time.ParseInLocation("20060102T150405", val, local)
		return t, false, err
	}

	loc := ResolveTimezone(tz_name, vtimezones)
	t, err := time.ParseInLocation("20060102T150405", val, loc)
	return t, false, err
}

func is_date_value(p *ics.IANAProperty) bool {
	if vals, ok := p.ICalParameters["VALUE"]; ok {
		for _, v := range vals {
			if strings.EqualFold(v, "DATE") { // parameter values ignore case
				return true
			}
		}
	}
	return false
}

func parse_status(ev *ics.VEvent) MeetingStatus {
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

// parse_attendance reads each ATTENDEE's PARTSTAT. An attendee without one
// has not answered (RFC 5545 defaults it to NEEDS-ACTION).
func parse_attendance(ev *ics.VEvent) map[string]Response {
	var out map[string]Response
	for _, p := range ev.Properties {
		if !strings.EqualFold(p.IANAToken, string(ics.ComponentPropertyAttendee)) {
			continue
		}
		addr := mail_address(p.Value)
		if addr == "" {
			continue
		}
		response := ResponseNeedsAction
		if vals := p.ICalParameters["PARTSTAT"]; len(vals) > 0 {
			response = parse_partstat(strings.Trim(vals[0], `"`))
		}
		if out == nil {
			out = map[string]Response{}
		}
		out[addr] = response
	}
	return out
}

// parse_show_as reads X-MICROSOFT-CDO-BUSYSTATUS, which is more precise than
// TRANSP and so wins over it: Outlook can publish an invitation not yet
// accepted as TRANSPARENT and TENTATIVE, and it must not be taken for free.
func parse_show_as(ev *ics.VEvent) ShowAs {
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
			case "BUSY":
				return ShowAsBusy
			}
		}
	}
	// TRANSP:TRANSPARENT means free.
	if p := ev.GetProperty(ics.ComponentPropertyTransp); p != nil {
		if strings.ToUpper(p.Value) == "TRANSPARENT" {
			return ShowAsFree
		}
	}
	return ShowAsBusy
}

// calendar_owner is the owner's address, in lower case, when the feed names
// it: Google titles a person's calendar (X-WR-CALNAME) with their address.
// "" when it does not.
func calendar_owner(cal *ics.Calendar) string {
	for _, p := range cal.CalendarProperties {
		if !strings.EqualFold(p.IANAToken, "X-WR-CALNAME") {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(p.Value))
		if is_address(name) {
			return name
		}
	}
	return ""
}

func is_address(s string) bool {
	at := strings.Index(s, "@")
	return at > 0 && at < len(s)-1 && !strings.ContainsAny(s, " \t")
}

// strip_mailto removes a leading "mailto:" in any case: RFC 5545 writes the
// scheme in lower case but Exchange publishes "MAILTO:".
func strip_mailto(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 7 && strings.EqualFold(v[:7], "mailto:") {
		v = v[7:]
	}
	return strings.TrimSpace(v)
}

// mail_address strips "mailto:" from an ORGANIZER or ATTENDEE value and
// lowers its case, for comparing addresses.
func mail_address(v string) string {
	return strings.ToLower(strip_mailto(v))
}

// owner_response finds the owner's ATTENDEE line and reads its PARTSTAT.
// The organizer of a meeting has accepted it.
func owner_response(ev *ics.VEvent, owner string) Response {
	if owner == "" {
		return ResponseUnknown
	}
	if p := ev.GetProperty(ics.ComponentPropertyOrganizer); p != nil && mail_address(p.Value) == owner {
		return ResponseAccepted
	}
	for _, p := range ev.Properties {
		if !strings.EqualFold(p.IANAToken, string(ics.ComponentPropertyAttendee)) || mail_address(p.Value) != owner {
			continue
		}
		vals := p.ICalParameters["PARTSTAT"]
		if len(vals) == 0 {
			return ResponseNeedsAction // RFC 5545's default
		}
		return parse_partstat(strings.Trim(vals[0], `"`))
	}
	return ResponseUnknown
}

func parse_partstat(v string) Response {
	switch strings.ToUpper(strings.TrimSpace(v)) {
	case "ACCEPTED":
		return ResponseAccepted
	case "TENTATIVE":
		return ResponseTentative
	case "NEEDS-ACTION":
		return ResponseNeedsAction
	case "DECLINED":
		return ResponseDeclined
	default:
		return ResponseUnknown
	}
}

// extract_url finds the first http(s) URL in a string.
func extract_url(s string) string {
	for _, word := range strings.Fields(s) {
		word = trim_url_word(word)
		if len(word) > max_url_bytes {
			continue
		}
		u, err := url.ParseRequestURI(word)
		if err == nil && (u.Scheme == "http" || u.Scheme == "https") {
			return word
		}
	}
	return ""
}

// max_url_bytes is the longest link taken as a join link. Real meeting
// links are a few hundred bytes; a longer one, which only an invitation
// built to do it carries, would push every reminder past chat services'
// message limits (Discord's is 2,000 characters), and cutting it would
// break it.
const max_url_bytes = 1024

// trim_url_word strips the brackets and punctuation that commonly surround a
// link in free text, e.g. Teams invites write "<https://teams...>".
func trim_url_word(word string) string {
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

// extract_conference_url scans text for a known video-conferencing URL first,
// then falls back to any https URL.
func extract_conference_url(text string) string {
	for _, word := range strings.Fields(text) {
		word = trim_url_word(word)
		if len(word) > max_url_bytes {
			continue
		}
		u, err := url.ParseRequestURI(word)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			continue
		}
		hostname := strings.ToLower(u.Hostname()) // host names ignore case
		for _, host := range conference_hosts {
			if hostname == host || strings.HasSuffix(hostname, "."+host) {
				return word
			}
		}
	}
	return extract_url(text)
}

// ics_duration reads an iCal DURATION such as P1DT2H30M or P2W into its
// days (weeks count as 7) and its clock part. Days are kept apart because
// RFC 5545 makes them nominal: an event of P1D ends at the same wall-clock
// time on the next day, which is 23 or 25 hours away across a DST change.
// A leading "+" is allowed. A negative DURATION ("-PT15M") is not supported
// and reads as zero, so the event ends when it starts: RFC 5545 only allows
// one in VALARM triggers, never on a VEVENT. Each number is capped so that
// no feed can overflow the result.
func ics_duration(s string) (days int, clock time.Duration) {
	const max_part = 1_000_000
	s = strings.TrimPrefix(s, "+")
	if !strings.HasPrefix(s, "P") {
		return 0, 0
	}
	s = s[1:]
	var hours, mins, secs int
	t_part := false
	i := 0
	for i < len(s) {
		if s[i] == 'T' {
			t_part = true
			i++
			continue
		}
		j := i
		n := 0
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			if n < max_part {
				n = n*10 + int(s[j]-'0')
			}
			j++
		}
		if j == i || j >= len(s) {
			break
		}
		n = min(n, max_part)
		switch s[j] {
		case 'D':
			days = n
		case 'H':
			hours = n
		case 'M':
			if t_part {
				mins = n
			}
		case 'S':
			secs = n
		case 'W':
			days = n * 7
		}
		i = j + 1
	}
	clock = time.Duration(hours)*time.Hour + time.Duration(mins)*time.Minute + time.Duration(secs)*time.Second
	return days, clock
}

// add_ics_duration returns start moved on by the iCal DURATION s: whole
// days on the calendar in start's zone, then the clock part.
func add_ics_duration(start time.Time, s string) time.Time {
	days, clock := ics_duration(s)
	return start.AddDate(0, 0, days).Add(clock)
}

// max_text_runes bounds a meeting's title and location. Anyone who can send
// an invitation chooses them, and the popover measures the title to fit it
// on every redraw: a 190,000-character title took a quarter of a second
// each time. Chat services refuse long messages too (Discord's limit is
// 2,000 characters), which would fail every reminder for the meeting.
// Outlook allows 255 characters in a subject.
const max_text_runes = 1024

// clip_text cuts s to max_text_runes, ending it with "…" when it was cut.
func clip_text(s string) string {
	if len(s) <= max_text_runes {
		return s // no more bytes than the limit, so no more runes
	}
	r := []rune(s)
	if len(r) <= max_text_runes {
		return s
	}
	return string(r[:max_text_runes-1]) + "…"
}
