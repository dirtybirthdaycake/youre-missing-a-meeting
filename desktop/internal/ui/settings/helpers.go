package settings

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// reminder_summary lists reminder minutes for a calendar row subtitle,
// largest first: "15, 5, 0 min".
func reminder_summary(mins []int) string {
	if len(mins) == 0 {
		return "5 min"
	}
	return int_slice_to_str(sorted_desc(mins)) + " min"
}

// webhook_formats lists every webhook format with its label, in the order
// the format chips show them.
var webhook_formats = []struct {
	format config.WebhookFormat
	label  string
}{
	{config.FormatSlack, "Slack"},
	{config.FormatDiscord, "Discord"},
	{config.FormatNtfy, "ntfy"},
	{config.FormatApprise, "Apprise"},
	{config.FormatJSON, "JSON"},
}

// format_display_name returns a human-friendly label for a webhook format.
func format_display_name(f config.WebhookFormat) string {
	for _, opt := range webhook_formats {
		if opt.format == f {
			return opt.label
		}
	}
	return string(f)
}

// webhook_scope_summary returns a readable string for which calendars a webhook covers.
func webhook_scope_summary(cal_indices []int, cals []config.CalendarConfig) string {
	if len(cal_indices) == 0 {
		return "All calendars"
	}
	names := make([]string, 0, len(cal_indices))
	for _, idx := range cal_indices {
		if idx >= 1 && idx <= len(cals) && cals[idx-1].Name != "" {
			names = append(names, cals[idx-1].Name)
		} else {
			names = append(names, fmt.Sprintf("Calendar %d", idx))
		}
	}
	return strings.Join(names, ", ")
}

// reindex_after_delete fixes up a webhook's 1-indexed calendar list after
// calendar number deleted has been removed: the reference to it is dropped
// and every later calendar moves down one. A webhook that targeted only the
// deleted calendar ends up with an empty list, which means "all calendars";
// remove_calendar removes such a webhook rather than widen it.
func reindex_after_delete(indices []int, deleted int) []int {
	if len(indices) == 0 {
		return indices
	}
	out := make([]int, 0, len(indices))
	for _, idx := range indices {
		switch {
		case idx < deleted:
			out = append(out, idx)
		case idx > deleted:
			out = append(out, idx-1)
		}
	}
	return out
}

// reindex_after_insert is the inverse of reindex_after_delete's renumbering:
// a calendar has been inserted as number inserted, so every reference to it
// or a later calendar moves up one. It returns a new slice.
func reindex_after_insert(indices []int, inserted int) []int {
	if len(indices) == 0 {
		return indices
	}
	out := make([]int, len(indices))
	for k, idx := range indices {
		if idx >= inserted {
			idx++
		}
		out[k] = idx
	}
	return out
}

// mask_url shows only scheme+host so URLs with tokens are not fully exposed.
func mask_url(raw string) string {
	if raw == "" {
		return "(none)"
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		if len(raw) > 40 {
			// Cut on a rune boundary so a multi-byte character is not split.
			cut := 38
			for cut > 0 && !utf8.RuneStart(raw[cut]) {
				cut--
			}
			return raw[:cut] + "…"
		}
		return raw
	}
	return u.Scheme + "://" + u.Host + "/…"
}

// without returns list minus every v, leaving list itself alone.
func without(list []int, v int) []int {
	var out []int
	for _, x := range list {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}

// sorted_desc returns a copy of list, largest first.
func sorted_desc(list []int) []int {
	out := slices.Clone(list)
	slices.SortFunc(out, func(a, b int) int { return cmp.Compare(b, a) })
	return out
}

// int_slice_to_str joins nums as "15, 5, 0".
func int_slice_to_str(nums []int) string {
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ", ")
}

// format_headers_text serialises a headers map as newline-separated "Key: Value" lines
// for the Headers field. Values may contain commas: the settings file escapes them
// when it stores the headers on one line (see format_headers in internal/config).
// The lines are sorted by key: a map has no order, and the lines would
// otherwise change places each time the editor is built.
func format_headers_text(h map[string]string) string {
	if len(h) == 0 {
		return ""
	}
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(h))
	for _, k := range keys {
		parts = append(parts, k+": "+h[k])
	}
	return strings.Join(parts, "\n")
}

// parse_headers_text parses newline-separated "Key: Value" lines into a map.
func parse_headers_text(s string) map[string]string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	out := map[string]string{}
	for _, line := range strings.Split(s, "\n") {
		idx := strings.IndexByte(line, ':')
		if idx < 0 {
			continue
		}
		k := strings.TrimSpace(line[:idx])
		v := strings.TrimSpace(line[idx+1:])
		if k != "" {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
