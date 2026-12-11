// Package openurl is the one place that decides whether a link may be handed
// to the operating system.
package openurl

import (
	"net"
	"net/url"
	"strings"
	"unicode"
)

// Parse returns raw as a URL only when it is an http or https link to a
// host. Anything else (file:, javascript:, custom schemes, unparseable text)
// is refused so a link supplied by a calendar feed can never launch an
// arbitrary handler. So are the forms a browser and the operating system
// may read differently from Go:
//   - no host ("https:evil.exe"), or a host that is not a name or an IP
//     address: Go accepts quotes, & and < > in a host name;
//   - backslashes ("https:\\host\share", a Windows network path to some
//     handlers);
//   - a user name before the host ("https://meet.example@evil.example",
//     which reads as one site and opens another);
//   - a space or a quote anywhere once written out: on Windows the link
//     reaches url.dll as raw command line text, which they would split.
func Parse(raw string) (*url.URL, bool) {
	if strings.ContainsRune(raw, '\\') {
		return nil, false
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Opaque != "" || u.User != nil || !plain_host(u.Hostname()) {
		return nil, false
	}
	if strings.ContainsFunc(u.String(), func(r rune) bool { return r == '"' || unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return nil, false
	}
	return u, true
}

// plain_host reports whether host is an IP address or a name made of
// letters, digits, dots, hyphens and underscores (any script's letters, for
// internationalised names).
func plain_host(host string) bool {
	if host == "" {
		return false
	}
	if net.ParseIP(host) != nil {
		return true
	}
	for _, r := range host {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' && r != '-' && r != '_' {
			return false
		}
	}
	return true
}
