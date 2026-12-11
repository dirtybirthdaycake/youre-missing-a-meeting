package calendar

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"
)

// observance is one STANDARD or DAYLIGHT block of a VTIMEZONE.
type observance struct {
	start  time.Time // DTSTART as written (local wall time, read as UTC)
	offset int       // TZOFFSETTO in seconds east of UTC
	rrule  string
}

// feed_timezones builds a location for every VTIMEZONE in the feed, keyed by
// its TZID. Blocks that cannot be read are left out, so their TZID falls
// back to UTC as before.
func feed_timezones(cal *ics.Calendar) map[string]*time.Location {
	out := map[string]*time.Location{}
	for _, comp := range cal.Components {
		tz, ok := comp.(*ics.VTimezone)
		if !ok || tz == nil {
			continue
		}
		p := tz.GetProperty(ics.ComponentPropertyTzid)
		if p == nil {
			continue
		}
		id := strings.Trim(strings.TrimSpace(p.Value), `"'`)
		if id == "" {
			continue
		}
		if loc := vtimezone_location(id, tz); loc != nil {
			out[id] = loc
		}
	}
	return out
}

// vtimezone_location turns a VTIMEZONE into a *time.Location. Only the
// latest STANDARD and DAYLIGHT observances count: when both repeat yearly on
// an "nth weekday of the month" rule, the location follows that rule in
// every year; otherwise it is fixed at the latest standard offset.
func vtimezone_location(id string, tz *ics.VTimezone) *time.Location {
	var std, dst *observance
	for _, sub := range tz.Components {
		var base *ics.ComponentBase
		is_dst := false
		switch c := sub.(type) {
		case *ics.Standard:
			if c != nil {
				base = &c.ComponentBase
			}
		case *ics.Daylight:
			if c != nil {
				base = &c.ComponentBase
				is_dst = true
			}
		}
		if base == nil {
			continue
		}
		o, ok := read_observance(base)
		if !ok {
			continue
		}
		latest := &std
		if is_dst {
			latest = &dst
		}
		if *latest == nil || o.start.After((*latest).start) {
			*latest = &o
		}
	}
	if std == nil {
		if dst == nil {
			return nil
		}
		// A zone given only as DAYLIGHT is still a fixed offset.
		return time.FixedZone(id, dst.offset)
	}
	fixed := time.FixedZone(id, std.offset)
	if dst == nil || std.offset == dst.offset {
		return fixed
	}
	std_rule, ok1 := posix_rule(std)
	dst_rule, ok2 := posix_rule(dst)
	if !ok1 || !ok2 {
		return fixed
	}
	std_name, dst_name := offset_name(std.offset), offset_name(dst.offset)
	tz_string := fmt.Sprintf("<%s>%s<%s>%s,%s,%s",
		std_name, posix_offset(std.offset), dst_name, posix_offset(dst.offset), dst_rule, std_rule)
	loc, err := time.LoadLocationFromTZData(id, tzif(std.offset, std_name, tz_string))
	if err != nil {
		return fixed
	}
	return loc
}

func read_observance(c *ics.ComponentBase) (observance, bool) {
	var o observance
	p := c.GetProperty(ics.ComponentPropertyDtStart)
	if p == nil {
		return o, false
	}
	start, err := time.Parse("20060102T150405", strings.TrimSpace(p.Value))
	if err != nil {
		return o, false
	}
	o.start = start
	p = c.GetProperty(ics.ComponentProperty(ics.PropertyTzoffsetto))
	if p == nil {
		return o, false
	}
	off, ok := parse_utc_offset(p.Value)
	if !ok {
		return o, false
	}
	o.offset = off
	if p := c.GetProperty(ics.ComponentPropertyRrule); p != nil {
		o.rrule = strings.TrimSpace(p.Value)
	}
	return o, true
}

// parse_utc_offset reads an iCalendar UTC-OFFSET (+HHMM or +HHMMSS) into
// seconds east of UTC.
func parse_utc_offset(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if len(s) != 5 && len(s) != 7 {
		return 0, false
	}
	sign := 1
	switch s[0] {
	case '+':
	case '-':
		sign = -1
	default:
		return 0, false
	}
	n := 0
	mult := []int{3600, 60, 1}
	for i := 1; i < len(s); i += 2 {
		v, err := strconv.Atoi(s[i : i+2])
		if err != nil {
			return 0, false
		}
		n += v * mult[(i-1)/2]
	}
	return sign * n, true
}

var weekdays = map[string]int{"SU": 0, "MO": 1, "TU": 2, "WE": 3, "TH": 4, "FR": 5, "SA": 6}

// posix_rule renders an observance's yearly RRULE as a POSIX TZ rule
// ("Mm.w.d/hh:mm:ss"). Rules that end (UNTIL, COUNT) or that POSIX cannot
// express are refused.
func posix_rule(o *observance) (string, bool) {
	if o.rrule == "" {
		return "", false
	}
	parts := map[string]string{}
	for _, kv := range strings.Split(o.rrule, ";") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		parts[strings.ToUpper(strings.TrimSpace(k))] = strings.ToUpper(strings.TrimSpace(v))
	}
	if parts["FREQ"] != "YEARLY" || parts["UNTIL"] != "" || parts["COUNT"] != "" {
		return "", false
	}
	if iv := parts["INTERVAL"]; iv != "" && iv != "1" {
		return "", false
	}
	month, err := strconv.Atoi(parts["BYMONTH"])
	if err != nil || month < 1 || month > 12 {
		return "", false
	}
	byday := parts["BYDAY"]
	if len(byday) < 2 {
		return "", false
	}
	day, ok := weekdays[byday[len(byday)-2:]]
	if !ok {
		return "", false
	}
	week := 0
	if ord := byday[:len(byday)-2]; ord != "" {
		n, err := strconv.Atoi(strings.TrimPrefix(ord, "+"))
		if err != nil {
			return "", false
		}
		switch {
		case n >= 1 && n <= 4:
			week = n
		case n == 5 || n == -1:
			week = 5 // POSIX week 5 means the last one
		default:
			return "", false
		}
	} else {
		// "BYMONTHDAY=8,9,10,11,12,13,14;BYDAY=SU" is the second Sunday.
		days := strings.Split(parts["BYMONTHDAY"], ",")
		if len(days) != 7 {
			return "", false
		}
		first, err := strconv.Atoi(days[0])
		if err != nil {
			return "", false
		}
		switch first {
		case 1, 8, 15, 22:
			week = (first-1)/7 + 1
		default:
			return "", false
		}
	}
	h, m, s := o.start.Clock()
	return fmt.Sprintf("M%d.%d.%d/%d:%02d:%02d", month, week, day, h, m, s), true
}

// offset_name is the zone abbreviation for an offset, e.g. "+0100".
func offset_name(off int) string {
	sign := '+'
	if off < 0 {
		sign = '-'
		off = -off
	}
	name := fmt.Sprintf("%c%02d%02d", sign, off/3600, off/60%60)
	if off%60 != 0 {
		name += fmt.Sprintf("%02d", off%60)
	}
	return name
}

// posix_offset writes an offset the POSIX way: hours west of UTC.
func posix_offset(off int) string {
	west := -off
	sign := ""
	if west < 0 {
		sign = "-"
		west = -west
	}
	return fmt.Sprintf("%s%d:%02d:%02d", sign, west/3600, west/60%60, west%60)
}

// tzif builds a minimal version 2 TZif file: one standard-time type, no
// transitions, and the POSIX rule as footer, which Go applies to all times.
func tzif(std_offset int, std_name, rule string) []byte {
	// std_name is a short offset name such as "+0530" and std_offset is at
	// most 99:99:99 (parse_utc_offset): neither conversion can overflow.
	name_len := uint32(len(std_name) + 1) //nolint:gosec // G115: see above
	offset := int32(std_offset)           //nolint:gosec // G115: see above
	var b bytes.Buffer
	block := func() {
		b.WriteString("TZif2")
		b.Write(make([]byte, 15))
		// isutcnt, isstdcnt, leapcnt, timecnt, typecnt, charcnt
		for _, n := range []uint32{0, 0, 0, 0, 1, name_len} {
			_ = binary.Write(&b, binary.BigEndian, n)
		}
		_ = binary.Write(&b, binary.BigEndian, offset)
		b.WriteByte(0) // isdst
		b.WriteByte(0) // abbreviation index
		b.WriteString(std_name)
		b.WriteByte(0)
	}
	block() // version 1 data, skipped by readers of version 2
	block()
	b.WriteString("\n" + rule + "\n")
	return b.Bytes()
}
