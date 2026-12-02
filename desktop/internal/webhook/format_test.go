package webhook

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

func makeReminder(summary string, minutesBefore int) calendar.Reminder {
	start := time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC)
	return calendar.Reminder{
		Meeting: calendar.Meeting{
			UID:     "test-uid",
			Summary: summary,
			Start:   start,
			End:     start.Add(30 * time.Minute),
		},
		MinutesBefore: minutesBefore,
		FireAt:        start.Add(-time.Duration(minutesBefore) * time.Minute),
	}
}

func TestFormatDiscord(t *testing.T) {
	payload, err := Format(config.FormatDiscord, Payload{
		Reminder: makeReminder("Weekly Sync", 5),
		Now:      time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]string
	if err = json.Unmarshal(payload, &body); err != nil {
		t.Fatalf("not valid JSON: %v", err)
	}
	if _, ok := body["content"]; !ok {
		t.Error("discord payload must have 'content' key")
	}
	if !strings.Contains(body["content"], "Weekly Sync") {
		t.Error("content should include meeting summary")
	}
}

func TestFormatSlack(t *testing.T) {
	payload, err := Format(config.FormatSlack, Payload{
		Reminder: makeReminder("Standup", 1),
		Now:      time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]string
	if err = json.Unmarshal(payload, &body); err != nil {
		t.Fatalf("not valid JSON: %v", err)
	}
	if _, ok := body["text"]; !ok {
		t.Error("slack payload must have 'text' key")
	}
}

func TestFormatGenericJSON(t *testing.T) {
	payload, err := Format(config.FormatJSON, Payload{
		Reminder: makeReminder("All Hands", 15),
		Now:      time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err = json.Unmarshal(payload, &body); err != nil {
		t.Fatalf("not valid JSON: %v", err)
	}
	if body["summary"] != "All Hands" {
		t.Errorf("summary = %v", body["summary"])
	}
	if body["minutes_before"].(float64) != 15 {
		t.Errorf("minutes_before = %v", body["minutes_before"])
	}
}

func TestFormatNtfy(t *testing.T) {
	payload, err := Format(config.FormatNtfy, Payload{
		Reminder: makeReminder("Design Review", 5),
		Now:      time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err = json.Unmarshal(payload, &body); err != nil {
		t.Fatalf("not valid JSON: %v", err)
	}
	if body["message"] != "Design Review" {
		t.Errorf("message = %v, want Design Review", body["message"])
	}
	if body["title"] == "" {
		t.Error("title must not be empty")
	}
	if body["priority"].(float64) != 4 {
		t.Errorf("priority = %v, want 4", body["priority"])
	}
	tags, ok := body["tags"].([]any)
	if !ok || len(tags) == 0 {
		t.Error("tags must be a non-empty array")
	}
}

func TestFormatNtfy_StartingNow(t *testing.T) {
	r := makeReminder("All Hands", 0)
	payload, err := Format(config.FormatNtfy, Payload{
		Reminder: r,
		Now:      r.Meeting.Start,
	})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err = json.Unmarshal(payload, &body); err != nil {
		t.Fatalf("not valid JSON: %v", err)
	}
	if body["title"] != "Meeting starting now" {
		t.Errorf("title = %v, want 'Meeting starting now'", body["title"])
	}
}

func TestFormat_LateReminderStatesTimeRemaining(t *testing.T) {
	r := makeReminder("Design Review", 15)
	now := r.Meeting.Start.Add(-6 * time.Minute)

	slack, err := Format(config.FormatSlack, Payload{Reminder: r, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(slack), "Meeting in 6 minutes") {
		t.Errorf("slack text should state 6 minutes remaining, got %s", slack)
	}

	ntfy, err := Format(config.FormatNtfy, Payload{Reminder: r, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ntfy), `"title":"Meeting in 6 minutes"`) {
		t.Errorf("ntfy title should state 6 minutes remaining, got %s", ntfy)
	}

	generic, err := Format(config.FormatJSON, Payload{Reminder: r, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err = json.Unmarshal(generic, &body); err != nil {
		t.Fatal(err)
	}
	if body["minutes_before"].(float64) != 15 || body["minutes_until_start"].(float64) != 6 {
		t.Errorf("minutes_before = %v, minutes_until_start = %v, want 15 and 6",
			body["minutes_before"], body["minutes_until_start"])
	}
}

func TestMinutesLabel(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, "now"},
		{1, "1 minute"},
		{5, "5 minutes"},
		{60, "1 hour"},
		{90, "1h30m"},
		{120, "2 hours"},
	}
	for _, c := range cases {
		got := minutesLabel(c.n)
		if got != c.want {
			t.Errorf("minutesLabel(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}
