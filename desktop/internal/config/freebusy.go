package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// FreeBusyMode says whether a calendar is treated as a free/busy-only feed.
type FreeBusyMode string

const (
	FreeBusyAuto FreeBusyMode = "auto" // detect from the feed's contents
	FreeBusyOn   FreeBusyMode = "on"
	FreeBusyOff  FreeBusyMode = "off"
)

// parseFreeBusyMode reads an env value; anything unrecognised is auto.
func parseFreeBusyMode(v string) FreeBusyMode {
	switch FreeBusyMode(strings.ToLower(strings.TrimSpace(v))) {
	case FreeBusyOn:
		return FreeBusyOn
	case FreeBusyOff:
		return FreeBusyOff
	default:
		return FreeBusyAuto
	}
}

// formatFreeBusyMode writes auto as "" so the default leaves no key behind.
func formatFreeBusyMode(m FreeBusyMode) string {
	if m == FreeBusyOn || m == FreeBusyOff {
		return string(m)
	}
	return ""
}

// LabelRule names a recurring slot on a free/busy calendar, so that for
// example a block every Tuesday at 10:00 shows as "Sprint planning".
type LabelRule struct {
	Weekday         time.Weekday
	Hour, Minute    int
	DurationMinutes int // 0 matches any length
	Label           string
}

var weekday_names = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// parseLabelRules reads "Tue 10:00=Sprint planning; Mon 09:30/15=Standup".
// Each rule is a three-letter weekday, a 24-hour start time, an optional
// "/minutes" duration, then "=" and the label. The rule is split at the
// first "=", so a label may itself contain "=". A ";" inside a label is
// written as `\;` (see formatLabelRules). Rules that do not parse are
// skipped.
func parseLabelRules(v string) []LabelRule {
	var out []LabelRule
	for _, part := range splitLabelRules(v) {
		if r, ok := parseLabelRule(part); ok {
			out = append(out, r)
		}
	}
	return out
}

func parseLabelRule(s string) (LabelRule, bool) {
	slot, label, found := strings.Cut(s, "=")
	label = strings.TrimSpace(label)
	if !found || label == "" {
		return LabelRule{}, false
	}
	fields := strings.Fields(slot)
	if len(fields) != 2 {
		return LabelRule{}, false
	}
	r := LabelRule{Label: label, Weekday: -1}
	day := strings.ToLower(fields[0])
	for i, name := range weekday_names {
		if strings.HasPrefix(day, name) {
			r.Weekday = time.Weekday(i)
		}
	}
	if r.Weekday < 0 {
		return LabelRule{}, false
	}
	clock, dur, has_dur := strings.Cut(fields[1], "/")
	if has_dur {
		n, err := strconv.Atoi(dur)
		if err != nil || n <= 0 {
			return LabelRule{}, false
		}
		r.DurationMinutes = n
	}
	if _, err := fmt.Sscanf(clock, "%d:%d", &r.Hour, &r.Minute); err != nil ||
		r.Hour < 0 || r.Hour > 23 || r.Minute < 0 || r.Minute > 59 {
		return LabelRule{}, false
	}
	return r, true
}

// splitLabelRules splits v at unescaped semicolons and removes the escapes.
// Backslashes only act as escapes in a run directly before a ";": each `\\`
// in the run stands for one backslash, and an odd backslash left over
// escapes the ";" itself. Any other backslash is kept as written, so files
// saved before the escaping was introduced load unchanged (the only
// exception is a label that ended in a backslash with another rule after
// it, which is now read as an escaped ";").
func splitLabelRules(v string) []string {
	var parts []string
	var cur strings.Builder
	for i := 0; i < len(v); i++ {
		c := v[i]
		switch c {
		case '\\':
			n := 1
			for i+n < len(v) && v[i+n] == '\\' {
				n++
			}
			if i+n < len(v) && v[i+n] == ';' {
				cur.WriteString(strings.Repeat(`\`, n/2))
				if n%2 == 1 {
					cur.WriteByte(';')
					i += n // skip the run and the escaped ";"
					continue
				}
			} else {
				cur.WriteString(strings.Repeat(`\`, n))
			}
			i += n - 1
		case ';':
			parts = append(parts, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	return append(parts, cur.String())
}

// escapeLabel escapes label for formatLabelRules: a ";" becomes `\;` and
// every backslash in a run directly before a ";" is doubled. When more
// rules follow, the label is followed by the ";" separator, so a trailing
// run of backslashes is doubled too.
func escapeLabel(label string, last bool) string {
	var b strings.Builder
	run := 0
	for i := 0; i < len(label); i++ {
		c := label[i]
		switch c {
		case '\\':
			run++
			continue
		case ';':
			b.WriteString(strings.Repeat(`\`, 2*run))
			b.WriteString(`\;`)
		default:
			b.WriteString(strings.Repeat(`\`, run))
			b.WriteByte(c)
		}
		run = 0
	}
	if last {
		b.WriteString(strings.Repeat(`\`, run))
	} else {
		b.WriteString(strings.Repeat(`\`, 2*run))
	}
	return b.String()
}

// formatLabelRules writes rules in the form parseLabelRules reads, escaping
// semicolons in labels so they round-trip.
func formatLabelRules(rules []LabelRule) string {
	parts := make([]string, 0, len(rules))
	for i, r := range rules {
		day := weekday_names[r.Weekday]
		slot := fmt.Sprintf("%s%s %02d:%02d", strings.ToUpper(day[:1]), day[1:], r.Hour, r.Minute)
		if r.DurationMinutes > 0 {
			slot += "/" + strconv.Itoa(r.DurationMinutes)
		}
		parts = append(parts, slot+"="+escapeLabel(r.Label, i == len(rules)-1))
	}
	return strings.Join(parts, "; ")
}
