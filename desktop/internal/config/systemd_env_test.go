package config

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

// parseSystemdEnvironmentFile parses data the way systemd's
// EnvironmentFile= does (parse_env_file_internal in src/basic/env-file.c)
// and returns "KEY=value" entries. The headless systemd unit hands the .env
// to ymmd this way, so a file the desktop app writes must mean the same
// thing to systemd as it does to parse_env_file.
func parseSystemdEnvironmentFile(data string) []string {
	const (
		preKey = iota
		key
		preValue
		value
		valueEscape
		singleQuote
		doubleQuote
		doubleQuoteEscape
		comment
		commentEscape
	)
	var out []string
	var k, v strings.Builder
	trimmed_v := 0 // length of v without trailing whitespace (unquoted values)
	state := preKey
	push := func() {
		// Trailing whitespace of unquoted text is dropped; quoted is kept.
		out = append(out, strings.TrimRight(k.String(), " \t")+"="+v.String()[:trimmed_v])
		k.Reset()
		v.Reset()
		trimmed_v = 0
	}
	appendV := func(c byte, quoted bool) {
		v.WriteByte(c)
		if quoted || (c != ' ' && c != '\t') {
			trimmed_v = v.Len()
		}
	}
	data += "\n"
	for i := 0; i < len(data); i++ {
		c := data[i]
		switch state {
		case preKey:
			if c == '#' || c == ';' {
				state = comment
			} else if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
				state = key
				k.WriteByte(c)
			}
		case key:
			switch c {
			case '\n':
				state = preKey
				k.Reset()
			case '=':
				state = preValue
			default:
				k.WriteByte(c)
			}
		case preValue:
			switch {
			case c == '\n':
				push()
				state = preKey
			case c == '\'':
				state = singleQuote
			case c == '"':
				state = doubleQuote
			case c == '\\':
				state = valueEscape
			case c != ' ' && c != '\t':
				state = value
				appendV(c, false)
			}
		case value:
			switch c {
			case '\n':
				push()
				state = preKey
			case '\\':
				state = valueEscape
			default:
				appendV(c, false)
			}
		case valueEscape:
			state = value
			if c != '\n' {
				appendV(c, true)
			}
		case singleQuote:
			if c == '\'' {
				state = preValue
			} else {
				appendV(c, true)
			}
		case doubleQuote:
			switch c {
			case '"':
				state = preValue
			case '\\':
				state = doubleQuoteEscape
			default:
				appendV(c, true)
			}
		case doubleQuoteEscape:
			state = doubleQuote
			if strings.IndexByte("\"\\`$", c) >= 0 {
				appendV(c, true)
			} else if c != '\n' {
				appendV('\\', true)
				appendV(c, true)
			}
		case comment:
			switch c {
			case '\\':
				state = commentEscape
			case '\n':
				state = preKey
			}
		case commentEscape:
			state = comment
		}
	}
	return out
}

func TestParseSystemdEnvironmentFile(t *testing.T) {
	got := parseSystemdEnvironmentFile("# c\n; c\nA=plain\nB = \"x \\\"y\\\" \\\\ \\$z \\q\"\nC='it''s'\nD=  trim me  \nE=\n")
	want := []string{`A=plain`, `B=x "y" \ $z \q`, `C=its`, `D=trim me`, `E=`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestSavedEnvLoadsUnderSystemd checks that a .env written by the desktop app
// gives the same settings when systemd loads it with EnvironmentFile= and
// ymmd overlays the resulting environment, as when ymmd reads it directly.
func TestSavedEnvLoadsUnderSystemd(t *testing.T) {
	s := DefaultSettings()
	s.Timezone = "Europe/London"
	s.Calendars = []CalendarConfig{{
		URL:             "https://cal.example/feed.ics?a=1&b=$HOME#frag",
		Name:            `Team "Core" calendar`,
		ReminderMinutes: []int{15, 5, 0},
		Username:        "dom ain\\user",
		Password:        `p a$$ 'w"o\rd # x` + "`id`",
		MyEmail:         "me@example.com",
	}, {
		URL:         "https://cal.example/two.ics",
		Name:        "  padded  ",
		BearerToken: "tok;en=with=equals",
	}}
	s.Webhooks = []WebhookConfig{{
		URL:     "https://hooks.example/T0/B0/xyz",
		Format:  FormatSlack,
		Headers: map[string]string{"X-Token": `a "quoted" value`, "Accept": `text/plain, a\,b \ c`},
	}}

	var buf bytes.Buffer
	if err := SaveSettingsToWriter(NewEnvFile(), s, &buf); err != nil {
		t.Fatal(err)
	}
	_, direct, err := LoadSettingsFromReader(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}

	ef := NewEnvFile()
	OverlayEnviron(ef, parseSystemdEnvironmentFile(buf.String()))
	via_systemd := SettingsFromEnvFile(ef)

	if !reflect.DeepEqual(direct, via_systemd) {
		t.Fatalf("settings differ\nfile:    %+v\nsystemd: %+v\n.env:\n%s", direct, via_systemd, buf.String())
	}
	if got := via_systemd.Calendars[0].Password; got != s.Calendars[0].Password {
		t.Fatalf("password = %q, want %q", got, s.Calendars[0].Password)
	}
	if got := via_systemd.Calendars[0].Name; got != s.Calendars[0].Name {
		t.Fatalf("name = %q, want %q", got, s.Calendars[0].Name)
	}
}
