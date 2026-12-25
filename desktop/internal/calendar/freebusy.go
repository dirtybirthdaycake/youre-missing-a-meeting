package calendar

import (
	"fmt"
	"strings"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/clockfmt"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// placeholder_summaries are the titles free/busy feeds put on every block.
// Outlook writes the busy status, Google writes "Busy", and some feeds leave
// SUMMARY out entirely.
var placeholder_summaries = map[string]bool{
	"":                  true,
	"busy":              true,
	"free":              true,
	"tentative":         true,
	"away":              true,
	"oof":               true,
	"out of office":     true,
	"working elsewhere": true,
}

// is_placeholder_event reports whether an event carries nothing beyond a
// placeholder title and its times.
func is_placeholder_event(re raw_event) bool {
	if !placeholder_summaries[strings.ToLower(strings.TrimSpace(re.summary))] {
		return false
	}
	return re.location == "" && re.join_url == "" && re.organizer == "" && strings.TrimSpace(re.description) == ""
}

// IsFreeBusyOnly reports whether every meeting in a calendar is an anonymous
// placeholder block. An empty calendar is not free/busy-only: there is
// nothing to go on.
func IsFreeBusyOnly(meetings []Meeting) bool {
	if len(meetings) == 0 {
		return false
	}
	for _, m := range meetings {
		if !m.is_placeholder {
			return false
		}
	}
	return true
}

// ApplyFreeBusy turns the meetings of one calendar into free/busy blocks when
// the calendar is configured as, or detected to be, free/busy-only. Blocks get
// a readable Summary ("Busy block on Work", or a matching label rule), an
// identity built from calendar + start + end, and out-of-office and
// working-elsewhere blocks are dropped unless cal.IncludeAway is set.
// Other calendars are returned unchanged.
func ApplyFreeBusy(meetings []Meeting, cal config.CalendarConfig, cal_idx int) []Meeting {
	switch cal.FreeBusy {
	case config.FreeBusyOff:
		return meetings
	case config.FreeBusyOn:
		// forced
	default:
		if !IsFreeBusyOnly(meetings) {
			return meetings
		}
	}

	cal_name := cal.Name
	if cal_name == "" {
		cal_name = fmt.Sprintf("Calendar %d", cal_idx+1)
	}

	out := make([]Meeting, 0, len(meetings))
	for _, m := range meetings {
		if is_away(m.ShowAs) && !cal.IncludeAway {
			continue
		}
		m.IsFreeBusy = true
		// Free/busy feeds may leave UIDs out or regenerate them on every
		// publish. A block has no content beyond its slot, so the slot is its
		// identity; that keeps sent-reminder state and snoozes stable.
		m.UID = fmt.Sprintf("freebusy-%d-%d-%d", cal_idx, m.Start.Unix(), m.End.Unix())
		m.occurrence = "" // the slot is the whole identity
		m.Summary = block_name(m, cal, cal_name)
		out = append(out, m)
	}
	return out
}

func is_away(s ShowAs) bool {
	return s == ShowAsOOF || s == ShowAsWorkingElsewhere
}

// block_name is a label rule's label when one matches, otherwise e.g.
// "Busy block on Work".
func block_name(m Meeting, cal config.CalendarConfig, cal_name string) string {
	for _, r := range cal.Labels {
		if label_matches(r, m) {
			return r.Label
		}
	}
	return show_as_name(m.ShowAs) + " block on " + cal_name
}

// label_matches compares on the wall clock the user sees: the zone the
// meeting's times are in (Parse puts them in the display zone).
func label_matches(r config.LabelRule, m Meeting) bool {
	start := m.Start
	if start.Weekday() != r.Weekday || start.Hour() != r.Hour || start.Minute() != r.Minute {
		return false
	}
	return r.DurationMinutes == 0 || int(m.Duration()/time.Minute) == r.DurationMinutes
}

func show_as_name(s ShowAs) string {
	switch s {
	case ShowAsFree:
		return "Free"
	case ShowAsTentative:
		return "Tentative"
	case ShowAsOOF:
		return "Out of office"
	case ShowAsWorkingElsewhere:
		return "Working elsewhere"
	default:
		return "Busy"
	}
}

// TimeRange formats a block as "10:00 AM–10:30 AM, 30 min" (or 24-hour, as set).
func TimeRange(m Meeting) string {
	return fmt.Sprintf("%s–%s, %s", clockfmt.Clock(m.Start), clockfmt.Clock(m.End), format_length(m.Duration()))
}

func format_length(d time.Duration) string {
	mins := int(d / time.Minute)
	if mins < 60 {
		return fmt.Sprintf("%d min", mins)
	}
	if mins%60 == 0 {
		return fmt.Sprintf("%d h", mins/60)
	}
	return fmt.Sprintf("%d h %d min", mins/60, mins%60)
}

// follows_back_to_back reports whether m starts exactly when another
// remindable free/busy block on the same calendar ends.
func follows_back_to_back(m Meeting, all []Meeting, cal config.CalendarConfig) bool {
	for _, o := range all {
		if o.CalendarIdx != m.CalendarIdx || !o.IsFreeBusy || o.Key() == m.Key() {
			continue
		}
		if o.End.Equal(m.Start) && IsRemindable(o, cal) {
			return true
		}
	}
	return false
}
