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
	Change   *calendar.Change
	Now      time.Time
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
	}
	return json.Marshal(body)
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
	m := p.Reminder.Meeting
	if m.IsFreeBusy {
		// The block's name is already in the title.
		return fmt.Sprintf("%s (%s)", p.Reminder.Title(p.Now), calendar.TimeRange(m))
	}
	msg := fmt.Sprintf("%s: **%s**", p.Reminder.Title(p.Now), m.Summary)
	if !m.Start.IsZero() {
		msg += fmt.Sprintf(" at %s", m.Start.Format("3:04 PM"))
	}
	if m.JoinURL != "" {
		msg += fmt.Sprintf("\n%s", m.JoinURL)
	} else if m.Location != "" {
		msg += fmt.Sprintf("\n📍 %s", m.Location)
	}
	return msg
}

// formatNtfy produces a JSON body compatible with ntfy.sh topics.
// The webhook URL should be the ntfy topic URL (e.g. https://ntfy.sh/my-alerts).
func formatNtfy(p Payload) ([]byte, error) {
	body := map[string]any{
		"title":    p.Reminder.Title(p.Now),
		"message":  p.Reminder.Body(),
		"priority": 4,
		"tags":     []string{"calendar"},
	}
	return json.Marshal(body)
}

// format_change builds the body for a change alert. JSON payloads say
// "kind": "change" so receivers can tell them from reminders.
func format_change(format config.WebhookFormat, c calendar.Change, now time.Time) ([]byte, error) {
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
