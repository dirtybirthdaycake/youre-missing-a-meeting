package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestHeaders_CommaRoundTrip(t *testing.T) {
	cases := []map[string]string{
		{"Accept": "text/html, application/json"},
		{"X-List": "a,b,,c", "X-Path": `C:\dir\,x`, "X-End": `trailing\`},
		{"X-Token": "abc", "Authorization": "Bearer tok"},
	}
	for _, h := range cases {
		enc := format_headers(h)
		if got := parse_headers(enc); !reflect.DeepEqual(got, h) {
			t.Errorf("round trip of %v via %q = %v", h, enc, got)
		}
	}
}

func TestFormatHeaders_SortedAndEscaped(t *testing.T) {
	got := format_headers(map[string]string{"B": "x, y", "A": `1\2`})
	want := `A: 1\\2, B: x\, y`
	if got != want {
		t.Errorf("format_headers = %q, want %q", got, want)
	}
}

// Files written before commas were escaped must still load the same way.
func TestParseHeaders_Legacy(t *testing.T) {
	got := parse_headers(`X-Token: abc, X-Path: C:\dir\file`)
	want := map[string]string{"X-Token": "abc", "X-Path": `C:\dir\file`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parse_headers = %v, want %v", got, want)
	}
}

func TestHeaders_CommaSurvivesSaveAndLoad(t *testing.T) {
	s := DefaultSettings()
	s.Calendars = []CalendarConfig{{URL: "https://cal.example/a.ics", ReminderMinutes: []int{5}}}
	want := map[string]string{"Accept": "text/html, application/json", "X-Team": "platform"}
	s.Webhooks = []WebhookConfig{{URL: "https://hooks.example/x", Format: FormatJSON, Headers: want}}

	var buf strings.Builder
	if err := SaveSettingsToWriter(NewEnvFile(), s, &buf); err != nil {
		t.Fatal(err)
	}
	_, loaded, err := LoadSettingsFromReader(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Webhooks) != 1 || !reflect.DeepEqual(loaded.Webhooks[0].Headers, want) {
		t.Fatalf("headers after reload = %+v, want %v\n.env:\n%s", loaded.Webhooks, want, buf.String())
	}
}
