// Package openurl is the one place that decides whether a link may be handed
// to the operating system.
package openurl

import "net/url"

// Parse returns raw as a URL only when it is http or https. Anything else
// (file:, javascript:, custom schemes, unparseable text) is refused so a link
// supplied by a calendar feed can never launch an arbitrary handler.
func Parse(raw string) (*url.URL, bool) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, false
	}
	return u, true
}
