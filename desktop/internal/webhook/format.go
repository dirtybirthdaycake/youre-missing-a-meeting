package webhook

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// Payload is the structured data passed to format functions. It carries a
// reminder, or a calendar change when Change is set.
type Payload struct {
	Reminder calendar.Reminder
	// Group, when it holds two or more reminders, announces meetings that
	// start together in one chat or ntfy message instead of Reminder. The
	// JSON format ignores it: send one JSON payload per reminder.
	Group  []calendar.Reminder
	Change *calendar.Change
	Now    time.Time
}

func (p Payload) is_group() bool {
	return len(p.Group) > 1
}

func (p Payload) alert() calendar.Alert {
	if p.is_group() {
		return calendar.Alert{Reminders: p.Group}
	}
	return calendar.Alert{Reminders: []calendar.Reminder{p.Reminder}}
}

// change_title is the headline of a change alert.
const change_title = "Calendar change"

// Format builds a JSON body for the given webhook format.
func Format(format config.WebhookFormat, p Payload) ([]byte, error) {
	if p.Change != nil {
		return format_change(format, *p.Change, p.Now)
	}
	switch format {
	case config.FormatDiscord:
		return formatDiscord(p)
	case config.FormatSlack:
		return formatSlack(p)
	case config.FormatNtfy:
		return formatNtfy(p)
	default:
		return formatGenericJSON(p)
	}
}

func formatGenericJSON(p Payload) ([]byte, error) {
	m := p.Reminder.Meeting
	body := map[string]any{
		"kind":                "reminder",
		"summary":             m.Summary,
		"start":               m.Start.Format(time.RFC3339),
		"end":                 m.End.Format(time.RFC3339),
		"location":            m.Location,
		"join_url":            m.JoinURL,
		"organizer":           m.Organizer,
		"minutes_before":      p.Reminder.MinutesBefore,
		"minutes_until_start": int(m.Start.Sub(p.Now).Round(time.Minute) / time.Minute),
		"free_busy":           m.IsFreeBusy,
		"overlaps":            overlap_names(p.Reminder.Overlaps),
	}
	return json.Marshal(body)
}

// overlap_names lists the titles of the overlapping meetings; never null.
func overlap_names(overlaps []calendar.Meeting) []string {
	out := make([]string, 0, len(overlaps))
	for _, o := range overlaps {
		out = append(out, o.Summary)
	}
	return out
}

func formatDiscord(p Payload) ([]byte, error) {
	body := map[string]string{
		"content": buildMessage(p),
	}
	return json.Marshal(body)
}

func formatSlack(p Payload) ([]byte, error) {
	body := map[string]string{
		"text": buildMessage(p),
	}
	return json.Marshal(body)
}

func buildMessage(p Payload) string {
	if p.is_group() {
		return build_group_message(p)
	}
	m := p.Reminder.Meeting
	if m.IsFreeBusy {
		// The block's name is already in the title.
		msg := fmt.Sprintf("%s (%s)", p.Reminder.Title(p.Now), calendar.TimeRange(m))
		if note := p.Reminder.OverlapNote(); note != "" {
			msg += "\n" + note
		}
		return msg
	}
	msg := fmt.Sprintf("%s: **%s**", p.Reminder.Title(p.Now), m.Summary)
	if !m.Start.IsZero() {
		msg += fmt.Sprintf(" at %s", m.Start.Format("3:04 PM"))
	}
	if note := p.Reminder.OverlapNote(); note != "" {
		msg += "\n" + note
	}
	if m.JoinURL != "" {
		msg += fmt.Sprintf("\n%s", m.JoinURL)
	} else if m.Location != "" {
		msg += fmt.Sprintf("\n📍 %s", m.Location)
	}
	return msg
}

// build_group_message announces meetings that start together: the shared
// headline, then one line per meeting with its join link when it has one.
func build_group_message(p Payload) string {
	a := p.alert()
	msg := a.Title(p.Now)
	if start := p.Group[0].Meeting.Start; !start.IsZero() {
		msg += fmt.Sprintf(" at %s", start.Format("3:04 PM"))
	}
	for _, r := range p.Group {
		line := fmt.Sprintf("\n• **%s**", r.Meeting.Summary)
		if r.Meeting.JoinURL != "" {
			line += " " + r.Meeting.JoinURL
		}
		msg += line
	}
	return msg
}

// formatNtfy produces a JSON body compatible with ntfy.sh topics.
// The webhook URL should be the ntfy topic URL (e.g. https://ntfy.sh/my-alerts).
func formatNtfy(p Payload) ([]byte, error) {
	a := p.alert()
	body := map[string]any{
		"title":    a.Title(p.Now),
		"message":  a.Body(),
		"priority": 4,
		"tags":     []string{"calendar"},
	}
	return json.Marshal(body)
}

// format_change builds the body for a change alert. JSON payloads say
// "kind": "change" so receivers can tell them from reminders.
func format_change(format config.WebhookFormat, c calendar.Change, now time.Time) ([]byte, error) {
	c = c.In(now.Location())
	text := c.Text(now)
	switch format {
	case config.FormatDiscord:
		return json.Marshal(map[string]string{"content": text})
	case config.FormatSlack:
		return json.Marshal(map[string]string{"text": text})
	case config.FormatNtfy:
		return json.Marshal(map[string]any{
			"title":    change_title,
			"message":  text,
			"priority": 4,
			"tags":     []string{"calendar"},
		})
	}
	body := map[string]any{
		"kind":        "change",
		"change":      string(c.Kind),
		"message":     text,
		"summary":     c.Summary,
		"start":       c.Start.Format(time.RFC3339),
		"end":         c.End.Format(time.RFC3339),
		"occurrences": c.Count,
		"free_busy":   c.IsFreeBusy,
	}
	if c.Kind == calendar.ChangeMoved {
		body["previous_start"] = c.PrevStart.Format(time.RFC3339)
		body["previous_end"] = c.PrevEnd.Format(time.RFC3339)
	}
	if c.Kind == calendar.ChangeRenamed {
		body["previous_summary"] = c.PrevSummary
	}
	if c.Kind == calendar.ChangeLocationChanged {
		body["location"] = c.Location
	}
	return json.Marshal(body)
}
