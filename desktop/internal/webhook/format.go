package webhook

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// Payload is the structured data passed to format functions.
type Payload struct {
	Reminder calendar.Reminder
	Now      time.Time
}

// Format builds a JSON body for the given webhook format.
func Format(format config.WebhookFormat, p Payload) ([]byte, error) {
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
