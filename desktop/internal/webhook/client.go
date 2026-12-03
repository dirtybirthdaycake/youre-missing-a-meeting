package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

const (
	maxRetries     = 5
	requestTimeout = 15 * time.Second
)

// maxRetryDelay caps the backoff and any Retry-After a server asks for, so a
// misbehaving endpoint cannot hold a reminder back for an hour. A var so
// tests can shrink it.
var maxRetryDelay = 30 * time.Second

// send_client is shared so repeated posts to one endpoint reuse connections.
var send_client = &http.Client{Timeout: requestTimeout}

// initRetryDelay is the starting backoff for the retry loop.
// Tests set this to a very small value to avoid slow sleeps.
var initRetryDelay = time.Second

// Send posts payload to the webhook described by cfg.
// It retries on rate-limit (429) and server errors (5xx) with exponential
// backoff, and gives up immediately on shutdown or non-retryable errors.
func Send(ctx context.Context, cfg config.WebhookConfig, payload []byte) error {
	delay := initRetryDelay

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
			delay *= 2
			if delay > maxRetryDelay {
				delay = maxRetryDelay
			}
		}

		err := doSend(ctx, send_client, cfg, payload)
		if err == nil {
			return nil
		}

		var httpErr *httpError
		if !asHTTPError(err, &httpErr) {
			return err // non-HTTP error (network, bad URL): not retried
		}

		if httpErr.statusCode == http.StatusTooManyRequests {
			// Respect Retry-After if present.
			if ra := httpErr.retryAfter; ra > 0 {
				delay = min(ra, maxRetryDelay)
			}
			continue
		}
		if httpErr.statusCode >= 500 {
			continue
		}
		// 4xx (not 429): give up.
		return fmt.Errorf("webhook rejected: %d", httpErr.statusCode)
	}
	return fmt.Errorf("webhook: exceeded %d retries", maxRetries)
}

func doSend(ctx context.Context, client *http.Client, cfg config.WebhookConfig, payload []byte) error {
	target := cfg.URL
	if cfg.Format == config.FormatNtfy {
		var err error
		if target, payload, err = ntfyRequest(cfg.URL, payload); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range cfg.Headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	retryAfter := time.Duration(0)
	if ra := resp.Header.Get("Retry-After"); ra != "" {
		if secs, err2 := strconv.Atoi(ra); err2 == nil {
			retryAfter = time.Duration(secs) * time.Second
		}
	}

	return &httpError{statusCode: resp.StatusCode, retryAfter: retryAfter}
}

type httpError struct {
	statusCode int
	retryAfter time.Duration
}

func (e *httpError) Error() string {
	return fmt.Sprintf("HTTP %d", e.statusCode)
}

func asHTTPError(err error, out **httpError) bool {
	if e, ok := err.(*httpError); ok {
		*out = e
		return true
	}
	return false
}

// ntfyRequest adapts a JSON payload for ntfy. ntfy only interprets a JSON
// body when it is posted to the server root with the topic named inside it;
// posted to the topic URL the JSON would be shown verbatim as the message.
// Users configure the topic URL (https://ntfy.sh/my-topic), so split it here.
func ntfyRequest(topicURL string, payload []byte) (string, []byte, error) {
	u, err := url.Parse(topicURL)
	if err != nil {
		return "", nil, fmt.Errorf("ntfy URL: %w", err)
	}
	path := strings.TrimRight(u.Path, "/")
	cut := strings.LastIndexByte(path, '/')
	topic := path[cut+1:]
	if topic == "" {
		return "", nil, fmt.Errorf("ntfy URL must end with the topic name, e.g. https://ntfy.sh/my-topic")
	}
	var body map[string]any
	if err = json.Unmarshal(payload, &body); err != nil {
		return "", nil, fmt.Errorf("ntfy payload: %w", err)
	}
	body["topic"] = topic
	out, err := json.Marshal(body)
	if err != nil {
		return "", nil, err
	}
	u.Path = path[:cut+1]
	u.RawPath = ""
	return u.String(), out, nil
}

// SendTest sends a test payload to verify the webhook configuration, shaped
// for the configured format so services that validate the body accept it.
func SendTest(ctx context.Context, cfg config.WebhookConfig) error {
	const message = "Test from You're Missing a Meeting"
	var payload any
	switch cfg.Format {
	case config.FormatSlack:
		payload = map[string]string{"text": message}
	case config.FormatDiscord:
		payload = map[string]string{"content": message}
	case config.FormatNtfy:
		payload = map[string]any{"title": "You're Missing a Meeting", "message": message, "tags": []string{"calendar"}}
	default:
		payload = map[string]any{"test": true, "message": message}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return Send(ctx, cfg, data)
}
