package openurl

import "testing"

func TestParse(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://example.com/a": true,
		"http://example.com":    true,
		"file:///etc/passwd":    false,
		"javascript:alert(1)":   false,
		"ms-msdt:/id":           false,
		"":                      false,
		"%zz://bad":             false,
	} {
		if _, ok := Parse(raw); ok != want {
			t.Errorf("Parse(%q) ok = %v, want %v", raw, ok, want)
		}
	}
}
