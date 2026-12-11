package openurl

import "testing"

func TestParse(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://example.com/a":                    true,
		"http://example.com":                       true,
		"https://zoom.example/j/1?pwd=a&b=c#x":     true,
		"https://[2001:db8::1]:8443/x":             true,
		"file:///etc/passwd":                       false,
		"javascript:alert(1)":                      false,
		"ms-msdt:/id":                              false,
		"":                                         false,
		"%zz://bad":                                false,
		"https:evil.exe":                           false,
		"https:/evil.exe":                          false,
		"https:\\\\host\\share\\evil.exe":          false,
		"https://host\\..\\..\\evil.exe":           false,
		"https://meet.example@evil.example/j/1":    false,
		"https://user:pass@evil.example/":          false,
		"https:///path-without-host":               false,
		"HTTPS://EXAMPLE.COM/upper-case-is-normal": true,
		"https://bücher.example/":                  true,
		"https://teams.microsoft.com/l/meetup-join/19%3ameeting%40thread.v2/0?context=%7b%22Tid%22%3a%22x%22%7d": true,
		"http://0\"0000":             false,
		"https://evil.example&calc/": false,
		"https://evil.example<x>/":   false,
		"https://a.example/?q=\"x\"": false,
		"https://a.example/?q=a b":   false,
		"https://[fe80::1%25en0]/":   false,
	} {
		if _, ok := Parse(raw); ok != want {
			t.Errorf("Parse(%q) ok = %v, want %v", raw, ok, want)
		}
	}
}
