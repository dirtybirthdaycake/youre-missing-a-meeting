package webhook

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// discord_message is a Discord webhook body as Discord reads it.
type discord_message struct {
	Content         string `json:"content"`
	AllowedMentions *struct {
		Parse []string `json:"parse"`
	} `json:"allowed_mentions"`
}

// decode_discord reads a Discord body and fails the test unless it turns
// every mention off: Discord pings for an allowed_mentions it does not get,
// and for a null parse list.
func decode_discord(t *testing.T, payload []byte) discord_message {
	t.Helper()
	var body discord_message
	if err := json.Unmarshal(payload, &body); err != nil {
		t.Fatalf("not valid JSON: %v", err)
	}
	if body.AllowedMentions == nil || body.AllowedMentions.Parse == nil || len(body.AllowedMentions.Parse) != 0 {
		t.Fatalf("discord body does not turn mentions off: %s", payload)
	}
	return body
}

// whole_mention matches a Discord or Slack mention that no zero-width space
// breaks.
var whole_mention = regexp.MustCompile("@everyone|@here|<[@!#][^\u200b]")

// The fuzz targets in this file use nothing from the package's other test
// files: ClusterFuzzLite builds each one with the package's own code alone.

// Whatever an invitation holds, every format makes valid JSON, and the chat
// formats show it without pinging anyone or making it a link.
func FuzzFormat(f *testing.F) {
	f.Add("Weekly sync", "Room 4", "https://meet.example/x", "Other", false)
	f.Add("@everyone <!channel>", "R&D <lab>", "https://e.example/?a=1&b=<x|y>", "<@U1>", true)
	f.Add("\x00\xff\"\\", " ", "", "@here", false)
	f.Fuzz(func(t *testing.T, summary, location, join, overlap string, free_busy bool) {
		start := time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC)
		r := calendar.Reminder{
			Meeting:       calendar.Meeting{UID: "fuzz", Summary: summary, Start: start, End: start.Add(30 * time.Minute)},
			MinutesBefore: 5,
			FireAt:        start.Add(-5 * time.Minute),
		}
		r.Meeting.Location = location
		r.Meeting.JoinURL = join
		r.Meeting.IsFreeBusy = free_busy
		r.Overlaps = []calendar.Meeting{{Summary: overlap}}
		other := r
		other.Meeting.UID = "other"
		now := r.Meeting.Start.Add(-5 * time.Minute)
		c := calendar.Change{Kind: calendar.ChangeRenamed, Summary: summary, PrevSummary: overlap, Location: location, Count: 1, Start: r.Meeting.Start, End: r.Meeting.End}
		for name, p := range map[string]Payload{
			"reminder": {Reminder: r, Now: now},
			"group":    {Reminder: r, Group: []calendar.Reminder{r, other}, Now: now},
			"change":   {Change: &c, Now: now},
		} {
			for _, format := range []config.WebhookFormat{config.FormatJSON, config.FormatDiscord, config.FormatSlack, config.FormatNtfy, config.FormatApprise} {
				data, err := Format(format, p)
				if err != nil {
					t.Fatalf("%s %s: %v", format, name, err)
				}
				if !json.Valid(data) {
					t.Fatalf("%s %s: invalid JSON %q", format, name, data)
				}
				switch format {
				case config.FormatDiscord:
					decode_discord(t, data)
				case config.FormatSlack:
					var body map[string]string
					if err = json.Unmarshal(data, &body); err != nil {
						t.Fatal(err)
					}
					if strings.ContainsAny(body["text"], "<>") {
						t.Fatalf("%s: Slack would read a mention or link in %q", name, body["text"])
					}
				case config.FormatApprise:
					var msg apprise_message
					if err = json.Unmarshal(data, &msg); err != nil {
						t.Fatal(err)
					}
					if whole_mention.MatchString(msg.Title) || whole_mention.MatchString(msg.Body) {
						t.Fatalf("%s: a mention is left whole in %+v", name, msg)
					}
				}
			}
		}
	})
}

// ntfy_request takes the topic off any URL without a panic, and names it in
// the body's topic field, whatever topic the body named.
func FuzzNtfyRequest(f *testing.F) {
	f.Add("https://ntfy.sh/my-topic", `{"title":"t","message":"m"}`)
	f.Add("https://ntfy.example/sub/path/topic/?auth=x#frag", `{}`)
	f.Add("http://[::1]:80/%2F", `{"topic":"spoofed"}`)
	f.Add("%zz", `[]`)
	f.Add("https://ntfy.sh/t", `null`)
	f.Fuzz(func(t *testing.T, topic_url, payload string) {
		target, body, err := ntfy_request(topic_url, []byte(payload))
		if err != nil {
			return
		}
		if _, err = url.Parse(target); err != nil {
			t.Fatalf("server URL %q does not parse: %v", target, err)
		}
		var out map[string]any
		if err = json.Unmarshal(body, &out); err != nil {
			t.Fatalf("body %q: %v", body, err)
		}
		topic, ok := out["topic"].(string)
		if !ok || topic == "" || strings.Contains(topic, "/") {
			t.Fatalf("topic %q from %q", out["topic"], topic_url)
		}
	})
}
