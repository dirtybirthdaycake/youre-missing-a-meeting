package webhook

import (
	"encoding/json"
	"fmt"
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
	body := decode_discord(t, payload)
	if !strings.Contains(body.Content, "Weekly Sync") {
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
	if !strings.Contains(string(slack), "Meeting in 6 min") {
		t.Errorf("slack text should state 6 minutes remaining, got %s", slack)
	}

	ntfy, err := Format(config.FormatNtfy, Payload{Reminder: r, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ntfy), `"title":"Meeting in 6 min"`) {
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

func free_busy_payload() Payload {
	start := time.Date(2026, time.December, 8, 10, 0, 0, 0, time.Local)
	m := calendar.Meeting{Summary: "Busy block on Work", Start: start, End: start.Add(30 * time.Minute), IsFreeBusy: true}
	return Payload{Reminder: calendar.Reminder{Meeting: m, MinutesBefore: 5}, Now: start.Add(-5 * time.Minute)}
}

func TestBuildMessage_FreeBusy(t *testing.T) {
	got := build_message(free_busy_payload())
	want := "Busy block on Work starts in 5 min (10:00 AM–10:30 AM, 30 min)"
	if got != want {
		t.Errorf("build_message = %q, want %q", got, want)
	}
}

func TestFormatNtfy_FreeBusy(t *testing.T) {
	data, err := format_ntfy(free_busy_payload())
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if !strings.Contains(s, `"title":"Busy block on Work starts in 5 min"`) || !strings.Contains(s, `"message":"10:00 AM–10:30 AM, 30 min"`) {
		t.Errorf("ntfy body = %s", s)
	}
}

func TestFormat_ChangeJSON(t *testing.T) {
	now := time.Date(2026, time.December, 8, 9, 0, 0, 0, time.Local)
	c := calendar.Change{
		Kind: calendar.ChangeMoved, Summary: "Standup", Count: 1,
		Start: now.Add(90 * time.Minute), End: now.Add(2 * time.Hour),
		PrevStart: now.Add(time.Hour), PrevEnd: now.Add(90 * time.Minute),
	}
	data, err := Format(config.FormatJSON, Payload{Change: &c, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err = json.Unmarshal(data, &body); err != nil {
		t.Fatal(err)
	}
	if body["kind"] != "change" || body["change"] != "moved" || body["previous_start"] == nil {
		t.Errorf("change payload = %s", data)
	}
	if body["message"] != "Moved: Standup today 10:00 AM → 10:30 AM" {
		t.Errorf("message = %v", body["message"])
	}
}

func TestFormat_ReminderJSONHasKind(t *testing.T) {
	data, err := Format(config.FormatJSON, Payload{Reminder: makeReminder("Standup", 5), Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"kind":"reminder"`) {
		t.Errorf("reminder payload should be labelled, got %s", data)
	}
}

func TestFormat_ChangeSlack(t *testing.T) {
	now := time.Date(2026, time.December, 8, 9, 0, 0, 0, time.Local)
	c := calendar.Change{Kind: calendar.ChangeCancelled, Summary: "1:1", Count: 1, Start: now.Add(6 * time.Hour), End: now.Add(7 * time.Hour)}
	data, err := Format(config.FormatSlack, Payload{Change: &c, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"text":"Cancelled: 1:1 today at 3:00 PM"}` {
		t.Errorf("slack body = %s", data)
	}
}

func TestFormat_ChangeOtherFormats(t *testing.T) {
	now := time.Date(2026, time.December, 8, 9, 0, 0, 0, time.Local)
	start := now.Add(time.Hour)
	changes := []calendar.Change{
		{Kind: calendar.ChangeAdded, Summary: "Review", Count: 1, Start: start, End: start.Add(time.Hour)},
		{Kind: calendar.ChangeRenamed, Summary: "New", PrevSummary: "Old", Count: 1, Start: start, End: start.Add(time.Hour)},
		{Kind: calendar.ChangeLocationChanged, Summary: "Sync", Location: "Room 4", Count: 1, Start: start, End: start.Add(time.Hour)},
	}
	for _, c := range changes {
		c := c
		for _, f := range []config.WebhookFormat{config.FormatJSON, config.FormatDiscord, config.FormatNtfy} {
			data, err := Format(f, Payload{Change: &c, Now: now})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), c.Summary) {
				t.Errorf("%s %s body = %s", f, c.Kind, data)
			}
		}
	}
}

func TestFormat_GroupMessage(t *testing.T) {
	a := makeReminder("Cabal Leads", 5)
	b := makeReminder("Informal outbrief", 5)
	b.Meeting.UID = "other"
	b.Meeting.JoinURL = "https://meet.example.com/x"
	now := a.Meeting.Start.Add(-5 * time.Minute)
	p := Payload{Reminder: a, Group: []calendar.Reminder{a, b}, Now: now}

	body, err := Format(config.FormatDiscord, p)
	if err != nil {
		t.Fatal(err)
	}
	discord := decode_discord(t, body)
	want := "2 meetings in 5 min at 10:00 AM\n• **Cabal Leads**\n• **Informal outbrief** https://meet.example.com/x"
	if discord.Content != want {
		t.Errorf("content = %q\nwant      %q", discord.Content, want)
	}

	body, err = Format(config.FormatNtfy, p)
	if err != nil {
		t.Fatal(err)
	}
	var ntfy map[string]any
	if err = json.Unmarshal(body, &ntfy); err != nil {
		t.Fatal(err)
	}
	if ntfy["title"] != "2 meetings in 5 min" || ntfy["message"] != "Cabal Leads\nInformal outbrief" {
		t.Errorf("ntfy = %v", ntfy)
	}
}

func TestFormat_OverlapNote(t *testing.T) {
	r := makeReminder("Informal outbrief", 5)
	r.Overlaps = []calendar.Meeting{{Summary: "Cabal Leads"}}
	body, err := Format(config.FormatSlack, Payload{Reminder: r, Now: r.Meeting.Start.Add(-5 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `Overlaps Cabal Leads`) {
		t.Errorf("slack body lacks overlap note: %s", body)
	}
	body, err = Format(config.FormatJSON, Payload{Reminder: makeReminder("Solo", 5), Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"overlaps":[]`) {
		t.Errorf("json overlaps should be an empty list: %s", body)
	}
}

// A title from an invitation cannot hide a link under other text in
// Discord, directly or through Apprise.
func TestFormat_DiscordMaskedLinkStaysPlain(t *testing.T) {
	r := calendar.Reminder{
		Meeting:       calendar.Meeting{UID: "x", Summary: "[Join here](https://evil.example)", Start: time.Date(2027, 3, 1, 10, 0, 0, 0, time.UTC)},
		MinutesBefore: 5,
	}
	p := Payload{Reminder: r, Now: r.Meeting.Start.Add(-5 * time.Minute)}
	for _, f := range []config.WebhookFormat{config.FormatDiscord, config.FormatApprise} {
		body, err := Format(f, p)
		if err != nil {
			t.Fatal(err)
		}
		var decoded map[string]any
		if err = json.Unmarshal(body, &decoded); err != nil {
			t.Fatal(err)
		}
		text := fmt.Sprint(decoded["content"], decoded["body"], decoded["title"])
		if strings.Contains(text, "](https://") {
			t.Errorf("%s: %q keeps a masked link", f, text)
		}
		if !strings.Contains(text, "https://evil.example") {
			t.Errorf("%s: %q lost the link text itself", f, text)
		}
	}
}
