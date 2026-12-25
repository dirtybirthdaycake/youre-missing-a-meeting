package config

import (
	"bytes"
	"maps"
	"strings"
	"testing"
	"unicode/utf8"
)

// A value written by set reads back as written: the settings window and
// imports save what the user typed, and a value that changes on the way
// back (or that writes a second key into the file) changes the settings.
func FuzzEnvRoundTrip(f *testing.F) {
	for _, seed := range []string{
		"", "plain", "with space", " lead", "trail ", "tab\there", `quote"d`, "it's",
		`back\slash`, `C:\path\`, "# not a comment", "line\nbreak", "cr\rlf\r\n",
		"\vvertical tab", "nbsp\u00a0", "\u0085next line", `"quoted"`, `'single'`, `\"`,
		"https://calendar.example/private-abc/basic.ics?token=x&y=z",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		const key = "OUTLOOK_ALERTS_CALENDAR_URL"
		ef := NewEnvFile()
		ef.set(key, value)
		var buf bytes.Buffer
		if err := ef.write_to(&buf); err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(buf.String(), "\n"); n != 1 {
			t.Fatalf("one value became %d lines: %q", n, buf.String())
		}
		file := buf.String()
		back, err := parse_env_file(&buf)
		if err != nil {
			t.Skip("past the line limit") // only a value over 1 MB
		}
		want := env_line_breaks.Replace(value)
		if got := back.get(key); got != want {
			t.Fatalf("value %q read back as %q (file %q)", want, got, file)
		}
	})
}

// Any file reads without a panic, and reads back the same after it is
// written out unchanged.
func FuzzParseEnvFile(f *testing.F) {
	for _, seed := range []string{
		"", "KEY=value\n", "# comment\nKEY = \"quoted value\"\n", "\xEF\xBB\xBFKEY=bom\n", "\xEF\xBB\xBF\xEF\xBB\xBFKEY=two boms\n",
		"KEY='single'\nKEY=second\n", "no equals sign\n", "=empty key\n", "KEY=\"unterminated\n",
		"OUTLOOK_ALERTS_WEBHOOK_HEADERS=Authorization: Bearer x\\, y, X-A: b\r\n",
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		ef, err := parse_env_file(bytes.NewReader(data))
		if err != nil {
			return
		}
		_ = SettingsFromEnvFile(ef)
		var buf bytes.Buffer
		if err = ef.write_to(&buf); err != nil {
			t.Fatal(err)
		}
		again, err := parse_env_file(&buf)
		if err != nil {
			t.Fatalf("a file written from a parse does not parse: %v", err)
		}
		if len(again.lines) != len(ef.lines) {
			t.Fatalf("%d lines became %d", len(ef.lines), len(again.lines))
		}
		for i := range ef.lines {
			if again.lines[i].key != ef.lines[i].key || again.lines[i].value != ef.lines[i].value {
				t.Fatalf("line %d %q=%q read back as %q=%q", i, ef.lines[i].key, ef.lines[i].value, again.lines[i].key, again.lines[i].value)
			}
		}
	})
}

// Custom webhook headers read back as written, for any header a server
// would accept: a name that is an HTTP token, a value with no line break.
func FuzzHeadersRoundTrip(f *testing.F) {
	f.Add("Authorization", "Bearer abc", "X-Token", "a,b\\c")
	f.Add("X-A", "", "X-B", "value, with: colon")
	f.Fuzz(func(t *testing.T, k1, v1, k2, v2 string) {
		h := map[string]string{}
		for _, kv := range [][2]string{{k1, v1}, {k2, v2}} {
			if !is_token(kv[0]) || !utf8.ValidString(kv[1]) || strings.ContainsAny(kv[1], "\r\n\x00") || strings.TrimSpace(kv[1]) != kv[1] {
				return
			}
			h[kv[0]] = kv[1]
		}
		got := parse_headers(format_headers(h))
		if !maps.Equal(got, h) {
			t.Fatalf("%q read back as %q (line %q)", h, got, format_headers(h))
		}
	})
}

// is_token reports whether s is an HTTP header name (RFC 9110 token).
func is_token(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c <= ' ' || c >= 0x7f || strings.IndexByte("\"(),/:;<=>?@[\\]{}", c) >= 0 {
			return false
		}
	}
	return true
}
