package calendar

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/redirect"
)

const fetch_timeout = 30 * time.Second
const max_body_bytes = 10 << 20 // 10 MB

// FetchAuth holds optional credentials for a calendar feed.
// At most one of BearerToken or Username/Password is applied;
// BearerToken takes priority.
type FetchAuth struct {
	BearerToken string
	Username    string
	Password    string
}

// AuthFor returns the credentials cal's feed is fetched with, or nil when
// it names none.
func AuthFor(cal config.CalendarConfig) *FetchAuth {
	if cal.BearerToken == "" && cal.Username == "" {
		return nil
	}
	return &FetchAuth{BearerToken: cal.BearerToken, Username: cal.Username, Password: cal.Password}
}

// fetch_transport is nil, meaning Go's default. Tests substitute one that
// trusts their TLS server.
var fetch_transport http.RoundTripper

// Validators are the HTTP cache validators a feed server sent with its last
// response. Sending them back lets the server answer 304 Not Modified instead
// of the whole feed.
type Validators struct {
	ETag         string
	LastModified string
}

// Empty reports whether there is nothing to send.
func (v Validators) Empty() bool { return v.ETag == "" && v.LastModified == "" }

// Fetch downloads an .ics feed from url.
// It accepts webcal:// links and rejects HTML login pages.
// URL and any error details are never logged to avoid leaking credentials.
// auth may be nil when the feed requires no authentication.
func Fetch(ctx context.Context, raw_url string, auth *FetchAuth) ([]byte, error) {
	body, _, _, err := FetchConditional(ctx, raw_url, auth, Validators{})
	return body, err
}

// FetchConditional is Fetch with cache validators (#194). When prev is not
// empty it is sent as If-None-Match and If-Modified-Since. A 304 answer
// returns not_modified true and a nil body; the caller keeps its copy. The
// returned validators are those of a fresh 200 answer, or prev again on 304.
func FetchConditional(ctx context.Context, raw_url string, auth *FetchAuth, prev Validators) (body []byte, next Validators, not_modified bool, err error) {
	normalized := normalize_url(raw_url)

	// A redirect must not carry the feed's credentials to another host, nor
	// step down from https to http (#208).
	has_auth := auth != nil && (auth.BearerToken != "" || auth.Username != "")
	c := &http.Client{Timeout: fetch_timeout, CheckRedirect: redirect.Check(has_auth)}
	c.Transport = fetch_transport

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, normalized, nil)
	if err != nil {
		// The error for an unparsable URL embeds the URL, which may carry a
		// secret token, so report only why it could not be parsed.
		var url_err *url.Error
		if errors.As(err, &url_err) {
			return nil, Validators{}, false, fmt.Errorf("build request: %w", url_err.Err)
		}
		return nil, Validators{}, false, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", "youre-missing-a-meeting/1.0")
	if prev.ETag != "" {
		req.Header.Set("If-None-Match", prev.ETag)
	}
	if prev.LastModified != "" {
		req.Header.Set("If-Modified-Since", prev.LastModified)
	}
	if auth != nil {
		if auth.BearerToken != "" {
			req.Header.Set("Authorization", "Bearer "+auth.BearerToken)
		} else if auth.Username != "" {
			req.SetBasicAuth(auth.Username, auth.Password)
		}
	}

	resp, err := c.Do(req)
	if err != nil {
		// *url.Error embeds the full URL (which may carry a secret token),
		// so report only the underlying cause.
		var url_err *url.Error
		if errors.As(err, &url_err) {
			return nil, Validators{}, false, fmt.Errorf("fetch failed: %w", url_err.Err)
		}
		return nil, Validators{}, false, fmt.Errorf("fetch failed")
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified && !prev.Empty() {
		return nil, prev, true, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, Validators{}, false, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	body, err = io.ReadAll(io.LimitReader(resp.Body, max_body_bytes+1))
	if err != nil {
		return nil, Validators{}, false, fmt.Errorf("read body: %w", err)
	}

	// One byte more than the limit was read: the feed is bigger, and events
	// past the cut would be dropped without a word (#207).
	if len(body) > max_body_bytes {
		return nil, Validators{}, false, fmt.Errorf("feed is larger than %d MB; it was not read", max_body_bytes>>20)
	}

	if is_html_page(body) {
		return nil, Validators{}, false, fmt.Errorf("server returned an HTML page (probably a login redirect)")
	}

	next = Validators{ETag: resp.Header.Get("ETag"), LastModified: resp.Header.Get("Last-Modified")}
	return body, next, false, nil
}

// normalize_url trims u and converts webcal:// to https://.
func normalize_url(u string) string {
	return config.FeedFetchURL(strings.TrimSpace(u))
}

// is_html_page returns true when body starts with an HTML doctype or <html tag.
func is_html_page(body []byte) bool {
	trimmed := bytes.TrimSpace(body)
	lower := strings.ToLower(string(trimmed[:min(512, len(trimmed))]))
	return strings.HasPrefix(lower, "<!doctype html") ||
		strings.HasPrefix(lower, "<html")
}
