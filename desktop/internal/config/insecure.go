package config

import (
	"fmt"
	"net/url"
	"strings"
)

// CalendarSendsCredentialsInClear reports whether fetching c would send a
// bearer token, a username and password, or credentials in the URL itself
// over plain http. webcal:// links are fetched over https and so are not.
func CalendarSendsCredentialsInClear(c CalendarConfig) bool {
	u, ok := plainHTTP(c.URL)
	if !ok {
		return false
	}
	return c.BearerToken != "" || c.Username != "" || c.Password != "" || u.User != nil
}

// WebhookSendsCredentialsInClear reports whether posting to w would send an
// authentication header, or credentials in the URL itself, over plain http.
func WebhookSendsCredentialsInClear(w WebhookConfig) bool {
	u, ok := plainHTTP(w.URL)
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
			out = append(out, fmt.Sprintf("%s: credentials are sent unencrypted over http://; use https:// unless this is a trusted local server", calendarLabel(i)))
		}
	}
	for i, w := range s.Webhooks {
		if WebhookSendsCredentialsInClear(w) {
			out = append(out, fmt.Sprintf("%s: auth headers are sent unencrypted over http://; use https:// unless this is a trusted local server", webhookLabel(i)))
		}
	}
	return out
}

// plainHTTP parses raw and reports whether it is an http:// URL with a host.
func plainHTTP(raw string) (*url.URL, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || !strings.EqualFold(u.Scheme, "http") || u.Host == "" {
		return nil, false
	}
	return u, true
}
