package webhook

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// hostile is what an invitation can put in a meeting's title, location and
// link: pings for a whole Discord server or Slack channel, and a Slack link
// that shows other text than where it goes.
func hostile() calendar.Reminder {
	r := makeReminder("@everyone <@&123> <!channel> standup", 5)
	r.Meeting.Location = "R&D <lab>"
	r.Meeting.JoinURL = "https://zoom.example/j/1?pwd=a&b=<https://evil.example|Join>"
	r.Overlaps = []calendar.Meeting{{Summary: "<!here> overlap"}}
	return r
}

// payloads is a reminder, a group alert and a change alert, all hostile.
func payloads() map[string]Payload {
	r := hostile()
	other := hostile()
	other.Meeting.UID = "other"
	now := r.Meeting.Start.Add(-5 * time.Minute)
	c := calendar.Change{Kind: calendar.ChangeRenamed, Summary: "@here <!channel>", PrevSummary: "<@U1>", Count: 1, Start: r.Meeting.Start, End: r.Meeting.End}
	return map[string]Payload{
		"reminder": {Reminder: r, Now: now},
		"group":    {Reminder: r, Group: []calendar.Reminder{r, other}, Now: now},
		"change":   {Change: &c, Now: now},
	}
}

func TestFormat_DiscordPingsNoOne(t *testing.T) {
	for name, p := range payloads() {
		data, err := Format(config.FormatDiscord, p)
		if err != nil {
			t.Fatal(err)
		}
		body := decode_discord(t, data)
		// The text itself is kept: it shows, but pings no one.
		if !strings.Contains(body.Content, "<!channel>") {
			t.Errorf("%s: content lost its text: %q", name, body.Content)
		}
	}
}

func TestFormat_SlackShowsControlSequencesAsText(t *testing.T) {
	for name, p := range payloads() {
		data, err := Format(config.FormatSlack, p)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]string
		if err = json.Unmarshal(data, &body); err != nil {
			t.Fatal(err)
		}
		text := body["text"]
		if strings.ContainsAny(text, "<>") {
			t.Errorf("%s: Slack would read a mention or link in %q", name, text)
		}
		if !strings.Contains(text, "&lt;!") {
			t.Errorf("%s: the mention text was dropped rather than escaped: %q", name, text)
		}
		if strings.Contains(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(text, "&amp;", ""), "&lt;", ""), "&gt;", ""), "&") {
			t.Errorf("%s: a bare & would start a Slack escape: %q", name, text)
		}
	}
}

func TestFormat_AppriseBreaksMentions(t *testing.T) {
	for name, p := range payloads() {
		data, err := Format(config.FormatApprise, p)
		if err != nil {
			t.Fatal(err)
		}
		var msg apprise_message
		if err = json.Unmarshal(data, &msg); err != nil {
			t.Fatal(err)
		}
		if whole_mention.MatchString(msg.Title) || whole_mention.MatchString(msg.Body) {
			t.Errorf("%s: a mention is left whole in %+v", name, msg)
		}
	}
}

func TestSendTest_DiscordPingsNoOne(t *testing.T) {
	got := make(chan []byte, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		got <- data
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	if err := SendTest(context.Background(), config.WebhookConfig{URL: srv.URL, Format: config.FormatDiscord}); err != nil {
		t.Fatal(err)
	}
	decode_discord(t, <-got)
}
