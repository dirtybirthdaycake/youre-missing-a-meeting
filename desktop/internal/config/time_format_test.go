package config

import (
	"bytes"
	"strings"
	"testing"
)

func TestTimeFormat_Parses(t *testing.T) {
	cases := map[string]TimeFormat{
		"":         TimeFormatSystem,
		"system":   TimeFormatSystem,
		" System ": TimeFormatSystem,
		"12":       TimeFormat12h,
		"12h":      TimeFormat12h,
		"12-Hour":  TimeFormat12h,
		"24":       TimeFormat24h,
		"24H":      TimeFormat24h,
		"24-hour":  TimeFormat24h,
		"military": TimeFormat("military"),
	}
	for in, want := range cases {
		_, s, err := LoadSettingsFromReader(strings.NewReader("OUTLOOK_ALERTS_TIME_FORMAT=" + in + "\n"))
		if err != nil {
			t.Fatal(err)
		}
		if s.TimeFormat != want {
			t.Errorf("%q parsed as %q, want %q", in, s.TimeFormat, want)
		}
	}
}

func TestTimeFormat_RoundTrips(t *testing.T) {
	for _, f := range []TimeFormat{TimeFormat12h, TimeFormat24h, TimeFormatSystem} {
		s := DefaultSettings()
		s.TimeFormat = f
		var buf bytes.Buffer
		if err := SaveSettingsToWriter(NewEnvFile(), s, &buf); err != nil {
			t.Fatal(err)
		}
		written := buf.String()
		if f == TimeFormatSystem && strings.Contains(written, "OUTLOOK_ALERTS_TIME_FORMAT") {
			t.Errorf("following the system should write no key:\n%s", written)
		}
		_, back, err := LoadSettingsFromReader(strings.NewReader(written))
		if err != nil {
			t.Fatal(err)
		}
		if back.TimeFormat != f {
			t.Errorf("%q came back as %q", f, back.TimeFormat)
		}
	}
}

func TestTimeFormat_Validates(t *testing.T) {
	for _, f := range []TimeFormat{TimeFormatSystem, TimeFormat12h, TimeFormat24h} {
		s := DefaultSettings()
		s.TimeFormat = f
		for _, err := range Validate(s) {
			if strings.Contains(err.Error(), "time format") {
				t.Errorf("%q rejected: %v", f, err)
			}
		}
	}
	s := DefaultSettings()
	s.TimeFormat = "military"
	found := false
	for _, err := range Validate(s) {
		if strings.Contains(err.Error(), `time format "military"`) {
			found = true
		}
	}
	if !found {
		t.Error("an unknown time format should be reported")
	}
}
