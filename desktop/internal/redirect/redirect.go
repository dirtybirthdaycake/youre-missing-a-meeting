// Package redirect decides which HTTP redirects a client may follow when
// its request carries credentials or private headers.
package redirect

import (
	"errors"
	"net/http"
	"strings"
)

// Check returns an http.Client's redirect policy for a request that carries
// credentials or private headers when sensitive is set (#208):
//
//   - A redirect may never step down from https to http. Go drops the
//     Authorization header when the host changes, but keeps it on a
//     same-host downgrade, which then sends the credentials in clear.
//   - A sensitive request may not change host: custom headers are
//     forwarded to any redirect target, whatever the host.
//   - A redirect may not change the method. Go resends a POST as a GET
//     with no body after a 301, 302 or 303, and a 200 for that GET made a
//     webhook count as delivered when nothing arrived.
//   - No redirect carries a Referer. Go sets it to the URL that redirected,
//     path and query included, and a secret calendar address or a webhook
//     URL is the secret itself.
//
// Neither message names a URL, since URLs of this kind carry tokens.
func Check(sensitive bool) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		req.Header.Del("Referer")
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		from := via[len(via)-1]
		if req.Method != from.Method {
			return errors.New("refused a redirect that would drop the message (" + from.Method + " became " + req.Method + "); use the address it redirects to")
		}
		if from.URL.Scheme == "https" && req.URL.Scheme != "https" {
			return errors.New("refused a redirect from https to " + req.URL.Scheme)
		}
		if sensitive && !strings.EqualFold(from.URL.Host, req.URL.Host) {
			return errors.New("refused a redirect to another host, which would carry this request's credentials")
		}
		return nil
	}
}
