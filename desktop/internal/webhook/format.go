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
		"minutes_until_start": p.Reminder.MinutesLeft(p.Now),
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
	msg := fmt.Sprintf("%s: **%s**", headline(p), m.Summary)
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
	m := p.Reminder.Meeting
	body := map[string]any{
		"title":    headline(p),
		"message":  m.Summary,
		"priority": 4,
		"tags":     []string{"calendar"},
	}
	return json.Marshal(body)
}

// headline states how far away the meeting really is at p.Now, so a reminder
// delivered late does not repeat the configured lead time.
func headline(p Payload) string {
	minutes_left := p.Reminder.MinutesLeft(p.Now)
	if minutes_left > 0 {
		return "Meeting in " + minutesLabel(minutes_left)
	}
	// Started or starting: "Meeting starting now" / "Meeting started 5 min ago".
	return p.Reminder.Title(p.Now)
}

func minutesLabel(n int) string {
	if n == 0 {
		return "now"
	}
	if n == 1 {
		return "1 minute"
	}
	if n < 60 {
		return fmt.Sprintf("%d minutes", n)
	}
	h := n / 60
	m := n % 60
	if m == 0 {
		if h == 1 {
			return "1 hour"
		}
		return fmt.Sprintf("%d hours", h)
	}
	return fmt.Sprintf("%dh%dm", h, m)
}
