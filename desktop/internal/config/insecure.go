package config

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// CalendarSendsCredentialsInClear reports whether fetching c would send a
// bearer token, a username and password, or credentials in the URL itself
// over plain http. webcal:// links are fetched over https and so are not.
func CalendarSendsCredentialsInClear(c CalendarConfig) bool {
	u, ok := plain_http(c.URL)
	if !ok {
		return false
	}
	return c.BearerToken != "" || c.Username != "" || c.Password != "" || u.User != nil
}

// WebhookSendsCredentialsInClear reports whether posting to w would send an
// authentication header, or credentials in the URL itself, over plain http.
func WebhookSendsCredentialsInClear(w WebhookConfig) bool {
	u, ok := plain_http(w.URL)
	if !ok {
		return false
	}
	if u.User != nil {
		return true
	}
	for name, value := range w.Headers {
		if value != "" && IsCredentialHeader(name) {
			return true
		}
	}
	return false
}

// IsCredentialHeader reports whether a request header of this name usually
// carries a secret: Authorization, Cookie, or a custom header such as
// X-Api-Key or X-Auth-Token.
func IsCredentialHeader(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	switch n {
	case "authorization", "proxy-authorization", "cookie":
		return true
	}
	for _, part := range []string{"auth", "token", "secret", "password", "passwd", "api-key", "apikey", "api_key", "signature"} {
		if strings.Contains(n, part) {
			return true
		}
	}
	return false
}

// InsecureCredentialWarnings lists each calendar and webhook in s that would
// send credentials over plain http. These are warnings, not errors: local
// test servers often have no TLS.
func InsecureCredentialWarnings(s Settings) []string {
	var out []string
	for i, c := range s.Calendars {
		if CalendarSendsCredentialsInClear(c) {
			out = append(out, fmt.Sprintf("%s: credentials are sent unencrypted over http://; use https:// unless this is a trusted local server", calendar_label(i)))
		}
	}
	for i, w := range s.Webhooks {
		if WebhookSendsCredentialsInClear(w) {
			out = append(out, fmt.Sprintf("%s: auth headers are sent unencrypted over http://; use https:// unless this is a trusted local server", webhook_label(i)))
		}
	}
	return out
}

// plain_http parses raw and reports whether it is an http:// URL with a host.
func plain_http(raw string) (*url.URL, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || !strings.EqualFold(u.Scheme, "http") || u.Host == "" {
		return nil, false
	}
	return u, true
}

// WebhookHeaderProblem describes the first custom header, in name order, that
// Go's HTTP client refuses to send ("invalid header field name"), or returns
// "". Such a header fails every reminder to that webhook, so the settings
// window shows it as soon as it is typed. It is not a Validate error: one
// webhook's header should not stop reminders from everything else.
func WebhookHeaderProblem(h map[string]string) string {
	names := make([]string, 0, len(h))
	for name := range h {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if !is_header_token(name) {
			return fmt.Sprintf("Header name %q can only use letters, digits and - (no spaces).", name)
		}
		if strings.ContainsFunc(h[name], is_header_ctl) {
			return fmt.Sprintf("The value of header %q contains a control character.", name)
		}
	}
	return ""
}

// is_header_token reports whether s is an RFC 9110 token, the only form of
// header name the HTTP client sends.
func is_header_token(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case strings.ContainsRune("!#$%&'*+-.^_`|~", r):
		default:
			return false
		}
	}
	return true
}

// is_header_ctl reports the control characters a header value cannot hold;
// a horizontal tab is allowed.
func is_header_ctl(r rune) bool {
	return (r < 0x20 && r != '\t') || r == 0x7f
}
