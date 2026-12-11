package webhook

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	apprise "github.com/unraid/apprise-go"
)

// apprise_message is the body Format produces for the apprise format: a
// title and text that Send hands to apprise-go.
type apprise_message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func format_apprise(p Payload) ([]byte, error) {
	a := p.alert()
	msg := apprise_message{Title: a.Title(p.Now), Body: a.Body()}
	if !p.is_group() {
		m := p.Reminder.Meeting
		if m.JoinURL != "" {
			msg.Body += "\n" + m.JoinURL
		} else if m.Location != "" {
			msg.Body += "\n" + m.Location
		}
	}
	msg.Title, msg.Body = defang_mentions.Replace(msg.Title), defang_mentions.Replace(msg.Body)
	return json.Marshal(msg)
}

// send_apprise delivers a body made by format_apprise to the Apprise service
// URL. Apprise retries internally where a service supports it; a failure
// here is final, as the error cannot tell a bad URL from a service outage.
func send_apprise(ctx context.Context, service_url string, payload []byte) error {
	var msg apprise_message
	if err := json.Unmarshal(payload, &msg); err != nil {
		return fmt.Errorf("apprise payload: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	client := apprise.New()
	if err := client.Add(service_url); err != nil {
		return fmt.Errorf("apprise URL: %s", redact_error(err, service_url))
	}
	// apprise-go does not take a context, so run it aside and stop waiting
	// on shutdown; the request itself ends with its own timeouts.
	done := make(chan error, 1)
	go func() {
		done <- client.Send(msg.Body, apprise.WithTitle(msg.Title))
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		if err != nil {
			return fmt.Errorf("apprise send: %s", redact_error(err, service_url))
		}
		return nil
	}
}

// redact_error keeps the service URL, which holds tokens, out of messages
// that reach the log.
func redact_error(err error, service_url string) string {
	return strings.ReplaceAll(err.Error(), service_url, "<url>")
}
