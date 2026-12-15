package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/redirect"
)

const (
	maxRetries     = 5
	requestTimeout = 15 * time.Second
)

// maxRetryDelay caps the wait between attempts, including the one a server
// asks for with Retry-After. A var so tests can shorten it.
var maxRetryDelay = 30 * time.Second

// sendDeadline bounds one Send, waits and requests included: past it the
// alert is too old to be useful and is abandoned (#198). A var so tests can
// shorten it.
var sendDeadline = 2 * time.Minute

// initRetryDelay is the starting backoff for the retry loop.
// Tests set this to a very small value to avoid slow sleeps.
var initRetryDelay = time.Second

// webhook_transport is nil, meaning Go's default. Tests substitute one that
// trusts their TLS server.
var webhook_transport http.RoundTripper

// Send posts payload to the webhook described by cfg.
// It retries on rate-limit (429), server errors (5xx) and transport failures
// (DNS, connection refused or reset, timeouts) with exponential backoff, and
// gives up immediately on shutdown or non-retryable errors. However often it
// is asked to retry, it stops at sendDeadline.
func Send(ctx context.Context, cfg config.WebhookConfig, payload []byte) error {
	parent := ctx
	ctx, cancel := context.WithTimeout(ctx, sendDeadline)
	defer cancel()
	// A redirect must not carry the custom headers to another host, nor
	// step down from https to http (#208).
	client := &http.Client{Timeout: requestTimeout, CheckRedirect: redirect.Check(len(cfg.Headers) > 0)}
	client.Transport = webhook_transport
	delay := initRetryDelay
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				// Keep the last failure so callers see why delivery was retried.
				return gave_up(parent, ctx, lastErr, ctx.Err())
			case <-time.After(delay):
			}
			delay *= 2
			if delay > maxRetryDelay {
				delay = maxRetryDelay
			}
		}

		err := doSend(ctx, client, cfg, payload)
		if err == nil {
			return nil
		}
		lastErr = err

		if ctx.Err() != nil {
			return gave_up(parent, ctx, lastErr, err)
		}

		var httpErr *httpError
		if !errors.As(err, &httpErr) {
			if isTransientNetworkError(err) {
				continue
			}
			return err // bad URL, ntfy config, etc.: retrying cannot help
		}

		if httpErr.statusCode == http.StatusTooManyRequests {
			// Respect Retry-After, but no further than the backoff allows:
			// honoured in full, an hour from one webhook held back every
			// alert queued behind it (#198).
			ra := httpErr.retryAfter
			if ra > maxRetryDelay {
				ra = maxRetryDelay
			}
			if ra > 0 {
				delay = ra
			}
			continue
		}
		if httpErr.statusCode >= 500 {
			continue
		}
		// 4xx (not 429): give up.
		return fmt.Errorf("webhook rejected: %d", httpErr.statusCode)
	}
	return fmt.Errorf("webhook: exceeded %d retries: %w", maxRetries, lastErr)
}

// gave_up reports why Send stopped without delivering. The caller's own
// cancellation or deadline is returned as it was; running out of Send's
// time says so.
func gave_up(parent, ctx context.Context, lastErr, err error) error {
	// lastErr is detail for the log, not wrapped: callers match on err alone.
	if parent.Err() == nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		//nolint:errorlint // see above
		return fmt.Errorf("webhook: abandoned after %v, too late to be useful (last attempt: %v): %w",
			sendDeadline, lastErr, err)
	}
	return fmt.Errorf("%w (last attempt: %v)", err, lastErr) //nolint:errorlint // see above
}

// isTransientNetworkError reports whether err is a transport failure that may
// succeed on retry, such as a DNS failure, a refused or reset connection or a
// timeout, which are common right after the machine wakes from sleep. Errors
// that can never succeed (an unsupported URL scheme, a cancelled context) are
// not transient.
func isTransientNetworkError(err error) bool {
	// Transport failures arrive unwrapped because doSend strips the *url.Error
	// that would carry the URL, but tolerate either shape.
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		err = urlErr.Err
	}
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		strings.Contains(err.Error(), "server closed idle connection") {
		// The server or a proxy closed the connection before responding.
		// net/http reports the latter with an unexported error value.
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr)
}

func doSend(ctx context.Context, client *http.Client, cfg config.WebhookConfig, payload []byte) error {
	if cfg.Format == config.FormatApprise {
		return send_apprise(ctx, cfg.URL, payload)
	}
	target := cfg.URL
	if cfg.Format == config.FormatNtfy {
		var err error
		if target, payload, err = ntfyRequest(cfg.URL, payload); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		// The error for an unparsable URL embeds the URL, which may carry a
		// token, so report only why it could not be parsed.
		var url_err *url.Error
		if errors.As(err, &url_err) {
			return fmt.Errorf("build request: %w", url_err.Err)
		}
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range cfg.Headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		// A *url.Error prints the full URL, which may carry a token, so
		// report only the underlying cause.
		var url_err *url.Error
		if errors.As(err, &url_err) {
			return url_err.Err
		}
		return err
	}
	// Drain what is left of the body, within reason, so the connection can
	// be reused (#208): closing an unread body throws the connection away.
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		_ = resp.Body.Close()
	}()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	return &httpError{statusCode: resp.StatusCode, retryAfter: parse_retry_after(resp.Header.Get("Retry-After"), time.Now())}
}

// parse_retry_after reads a Retry-After value, which is either a number of
// seconds or an HTTP date (RFC 9110, section 10.2.3). It returns 0 for a
// missing, malformed or past value, which leaves the backoff to decide.
func parse_retry_after(v string, now time.Time) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs < 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if at, err := http.ParseTime(v); err == nil && at.After(now) {
		return at.Sub(now)
	}
	return 0
}

type httpError struct {
	statusCode int
	retryAfter time.Duration
}

func (e *httpError) Error() string {
	return fmt.Sprintf("HTTP %d", e.statusCode)
}

// ntfyRequest adapts a JSON payload for ntfy. ntfy only interprets a JSON
// body when it is posted to the server root with the topic named inside it;
// posted to the topic URL the JSON would be shown verbatim as the message.
// Users configure the topic URL (https://ntfy.sh/my-topic), so split it here.
func ntfyRequest(topicURL string, payload []byte) (string, []byte, error) {
	u, err := url.Parse(topicURL)
	if err != nil {
		// The error embeds the URL, which may carry a token, so report only
		// the underlying cause.
		var url_err *url.Error
		if errors.As(err, &url_err) {
			return "", nil, fmt.Errorf("ntfy URL: %w", url_err.Err)
		}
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
	// JSON null decodes to a nil map without an error.
	if body == nil {
		return "", nil, errors.New("ntfy payload: not a JSON object")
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
		payload = map[string]any{"content": message, "allowed_mentions": map[string][]string{"parse": {}}}
	case config.FormatApprise:
		payload = apprise_message{Title: "You're Missing a Meeting", Body: message}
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
