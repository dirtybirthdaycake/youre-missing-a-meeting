package openurl

import (
	"net/url"
	"strings"
	"testing"
)

// The fuzz target in this file uses nothing from the package's other test
// files: ClusterFuzzLite builds it with the package's own code alone.

// A link handed to the operating system is always an http or https URL to
// a host, with nothing a browser or handler could read another way, and
// it reads back the same once written out.
func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		"https://example.com/a", "javascript:alert(1)", "https:\\\\host\\share", "https://a@b", "https:evil",
		"HTTPS://EXAMPLE.COM", "http://[::1]:8080/x?y#z", "https://host/%2e%2e/", "\x00", "https://host\tname/",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		u, ok := Parse(raw)
		if !ok {
			return
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			t.Fatalf("%q: scheme %q", raw, u.Scheme)
		}
		if u.Host == "" || u.Opaque != "" || u.User != nil || strings.ContainsRune(raw, '\\') {
			t.Fatalf("%q: accepted as %#v", raw, u)
		}
		written := u.String()
		if strings.ContainsAny(written, " \t\r\n\x00\"") {
			t.Fatalf("%q is written as %q, which a command line could split", raw, written)
		}
		again, err := url.Parse(written)
		if err != nil || again.Scheme != u.Scheme || again.Host != u.Host {
			t.Fatalf("%q written as %q reads back as %v, %v", raw, written, again, err)
		}
	})
}
