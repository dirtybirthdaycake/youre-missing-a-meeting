package calendar

import (
	"context"
	"strings"
	"testing"
)

// A feed URL carries a secret token. When the URL cannot be parsed, the
// error (shown in the tray, logged, and served by ymmd's /healthz) must say
// why without repeating the URL.
func TestFetch_UnparsableURLIsNotEchoed(t *testing.T) {
	const secret = "s3cr3t-token"
	for _, raw := range []string{
		"https://calendar.example.com/" + secret + "/feed.ics\x7f",
		"https://calendar.example.com/%zz/" + secret,
		"https://user:" + secret + "@[::1/feed.ics",
	} {
		_, err := Fetch(context.Background(), raw, nil)
		if err == nil {
			t.Errorf("%q: expected an error", raw)
			continue
		}
		if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "calendar.example.com") {
			t.Errorf("error repeats the feed URL: %v", err)
		}
		if !strings.Contains(err.Error(), "build request") {
			t.Errorf("error does not say what failed: %v", err)
		}
	}
}
