package webhook

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/clockfmt"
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
		return format_discord(p)
	case config.FormatSlack:
		return format_slack(p)
	case config.FormatNtfy:
		return format_ntfy(p)
	case config.FormatApprise:
		return format_apprise(p)
	default:
		return format_generic_json(p)
	}
}

func format_generic_json(p Payload) ([]byte, error) {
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

func format_discord(p Payload) ([]byte, error) {
	return discord_body(build_message(p))
}

func format_slack(p Payload) ([]byte, error) {
	return slack_body(build_message(p))
}

// The summary, location and join link of a meeting are written by whoever
// sent the invitation, so a chat message must not let them ping the
// channel: "@everyone" in a title would notify every member of a Discord
// server, "<!channel>" every member of a Slack channel.

// discord_body is a Discord webhook body that shows text and pings no one:
// allowed_mentions with nothing to parse turns off @everyone, @here and
// <@id> mentions.
//
// Discord also renders [text](url) as a link that shows only its text, so a
// title such as "[Join here](https://evil.example)" would put a disguised
// link in the alert. A zero-width space between "]" and "(" keeps it plain
// text; a bare URL still shows what it points at.
func discord_body(text string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"content":          unmask_links.Replace(text),
		"allowed_mentions": map[string][]string{"parse": {}},
	})
}

// slack_body is a Slack webhook body that shows text as written. Slack reads
// <...> as a link or a mention (<!channel>, <@U123>, or
// <https://evil.example|Join>, a link that shows other text) and & as the
// start of an escape, so those three are escaped as Slack asks.
func slack_body(text string) ([]byte, error) {
	return json.Marshal(map[string]string{"text": slack_escaper.Replace(text)})
}

// unmask_links keeps a Discord masked link ([text](url)) as plain text.
var unmask_links = strings.NewReplacer("](", "]\u200b(")

var slack_escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// defang_mentions breaks Discord's and Slack's mention syntax with a
// zero-width space, for apprise, which passes text on to those services as
// it is and offers no way to turn mentions off.
var defang_mentions = strings.NewReplacer(
	"@everyone", "@\u200beveryone",
	"@here", "@\u200bhere",
	"<@", "<@\u200b",
	"<!", "<!\u200b",
	"<#", "<#\u200b",
	"](", "]\u200b(", // a Discord masked link, as in discord_body
)

func build_message(p Payload) string {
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
		msg += fmt.Sprintf(" at %s", clockfmt.Clock(m.Start))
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
		msg += fmt.Sprintf(" at %s", clockfmt.Clock(start))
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

// format_ntfy produces a JSON body compatible with ntfy.sh topics.
// The webhook URL should be the ntfy topic URL (e.g. https://ntfy.sh/my-alerts).
func format_ntfy(p Payload) ([]byte, error) {
	a := p.alert()
	return ntfy_body(a.Title(p.Now), a.Body())
}

// ntfy_body is an ntfy publish body at high priority with a calendar tag.
func ntfy_body(title, message string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"title":    title,
		"message":  message,
		"priority": 4,
		"tags":     []string{"calendar"},
	})
}

// format_change builds the body for a change alert. JSON payloads say
// "kind": "change" so receivers can tell them from reminders.
func format_change(format config.WebhookFormat, c calendar.Change, now time.Time) ([]byte, error) {
	c = c.In(now.Location())
	text := c.Text(now)
	switch format {
	case config.FormatDiscord:
		return discord_body(text)
	case config.FormatSlack:
		return slack_body(text)
	case config.FormatApprise:
		return json.Marshal(apprise_message{Title: change_title, Body: defang_mentions.Replace(text)})
	case config.FormatNtfy:
		return ntfy_body(change_title, text)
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
