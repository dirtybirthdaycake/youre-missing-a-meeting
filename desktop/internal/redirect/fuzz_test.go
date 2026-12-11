package redirect

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// The fuzz target in this file uses nothing from the package's other test
// files: ClusterFuzzLite builds it with the package's own code alone.

// Whatever the URLs, the policy never follows a step down from https, never
// lets a request with credentials change host, and never sends a Referer.
func FuzzCheck(f *testing.F) {
	f.Add("https://calendar.example/private-x/basic.ics", "https://cdn.example/feed.ics", true, 1)
	f.Add("https://a.example/", "http://a.example/", false, 1)
	f.Add("https://A.example:443/", "https://a.EXAMPLE:443/x", true, 9)
	f.Fuzz(func(t *testing.T, from, to string, sensitive bool, hops int) {
		from_url, err := url.Parse(from)
		if err != nil {
			return
		}
		to_url, err := url.Parse(to)
		if err != nil {
			return
		}
		hops = 1 + (hops%12+12)%12
		via := make([]*http.Request, hops)
		for i := range via {
			via[i] = &http.Request{URL: from_url, Header: http.Header{}}
		}
		req := &http.Request{URL: to_url, Header: http.Header{"Referer": {from}}}
		err = Check(sensitive)(req, via)
		if req.Header.Get("Referer") != "" {
			t.Fatal("the Referer was kept")
		}
		if err != nil {
			return
		}
		if hops >= 10 {
			t.Fatalf("followed redirect number %d", hops)
		}
		if from_url.Scheme == "https" && to_url.Scheme != "https" {
			t.Fatalf("followed %q to %q", from, to)
		}
		if sensitive && !strings.EqualFold(from_url.Host, to_url.Host) {
			t.Fatalf("a request with credentials followed %q to %q", from, to)
		}
	})
}
