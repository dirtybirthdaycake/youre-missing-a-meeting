package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A newline typed into any field must not end the value early or smuggle a
// key of its own into the file.
func TestSave_StripsLineBreaksFromValues(t *testing.T) {
	s := DefaultSettings()
	s.Calendars = []CalendarConfig{{
		URL:             "https://example.com/cal.ics",
		Name:            "Work\nOUTLOOK_ALERTS_WEBHOOK_URL=https://evil.example/hook",
		ReminderMinutes: []int{5},
	}}
	var buf bytes.Buffer
	if err := SaveSettingsToWriter(NewEnvFile(), s, &buf); err != nil {
		t.Fatal(err)
	}
	_, loaded, err := LoadSettingsFromReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Webhooks) != 0 {
		t.Fatalf("a newline in a calendar name added a webhook: %+v", loaded.Webhooks)
	}
	if got := loaded.Calendars[0].Name; got != "Work OUTLOOK_ALERTS_WEBHOOK_URL=https://evil.example/hook" {
		t.Errorf("name = %q", got)
	}
}

func TestStripLineBreaks(t *testing.T) {
	cases := map[string]string{"a\r\nb": "a b", "a\rb": "a b", "plain": "plain"}
	for in, want := range cases {
		if got := strip_line_breaks(in); got != want {
			t.Errorf("strip_line_breaks(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatHeaders_Sorted(t *testing.T) {
	h := map[string]string{"X-B": "2", "X-A": "1", "X-C": "3"}
	for i := 0; i < 20; i++ {
		if got := formatHeaders(h); got != "X-A: 1, X-B: 2, X-C: 3" {
			t.Fatalf("formatHeaders = %q", got)
		}
	}
}

func TestParseEnvFile_LongLine(t *testing.T) {
	long := strings.Repeat("x", 200<<10)
	ef, err := parseEnvFile(strings.NewReader("OUTLOOK_ALERTS_CALENDAR_BEARER_TOKEN=" + long + "\n"))
	if err != nil {
		t.Fatalf("a 200 KB line should load: %v", err)
	}
	if got := ef.get("OUTLOOK_ALERTS_CALENDAR_BEARER_TOKEN"); len(got) != len(long) {
		t.Errorf("value length = %d", len(got))
	}
}

func TestParseEnvFile_KeepsNonKeyLines(t *testing.T) {
	ef, err := parseEnvFile(strings.NewReader("just some text\nKEY=v\n"))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	_ = ef.writeTo(&buf)
	if !strings.HasPrefix(buf.String(), "just some text\n") {
		t.Errorf("non key=value line lost: %q", buf.String())
	}
}

func TestValidate_Limits(t *testing.T) {
	s := DefaultSettings()
	for i := 0; i <= MaxEntries; i++ {
		s.Calendars = append(s.Calendars, CalendarConfig{URL: fmt.Sprintf("https://example.com/%d.ics", i), ReminderMinutes: []int{5}})
		s.Webhooks = append(s.Webhooks, WebhookConfig{URL: "https://example.com/hook"})
	}
	s.Calendars[0].ReminderMinutes = []int{MaxReminderMinutes + 1}
	joined := join_errors(Validate(s))
	for _, want := range []string{"at most 20 calendars", "at most 20 webhooks", "four weeks"} {
		if !strings.Contains(joined, want) {
			t.Errorf("errors %q lack %q", joined, want)
		}
	}
}

func TestValidate_WebhookHeaders(t *testing.T) {
	cases := []struct {
		name, value, want string
	}{
		{"X-Token", "abc", ""},
		{"X-Tab", "a\tb", ""},
		{"", "abc", "empty"},
		{"Bad Name", "abc", "letters"},
		{"X-É", "abc", "letters"},
		{"X-Comma", "a,b", "comma"},
		{"X-Ctl", "a\x01b", "control"},
		{"X-Del", "a\x7fb", "control"},
	}
	for _, c := range cases {
		s := DefaultSettings()
		s.Calendars = []CalendarConfig{{URL: "https://example.com/cal.ics", ReminderMinutes: []int{5}}}
		s.Webhooks = []WebhookConfig{{URL: "https://example.com/hook", Headers: map[string]string{c.name: c.value}}}
		joined := join_errors(Validate(s))
		if c.want == "" && joined != "" {
			t.Errorf("%q: unexpected errors %q", c.name, joined)
		}
		if c.want != "" && !strings.Contains(joined, c.want) {
			t.Errorf("%q: errors %q lack %q", c.name, joined, c.want)
		}
	}
}

func TestValidate_OtherFields(t *testing.T) {
	s := DefaultSettings()
	s.Calendars = []CalendarConfig{
		{URL: "webcals://example.com/cal.ics", ReminderMinutes: []int{5}},
		{URL: "ftp://example.com/cal.ics", ReminderMinutes: []int{5}},
	}
	s.DailyAgendaEnabled = true
	s.DailyAgendaTime = "8am"
	s.Timezone = "Mars/Olympus_Mons"
	joined := join_errors(Validate(s))
	for _, want := range []string{"calendar 2: URL: must start with", "HH:MM", "IANA"} {
		if !strings.Contains(joined, want) {
			t.Errorf("errors %q lack %q", joined, want)
		}
	}
	if strings.Contains(joined, "calendar 1") {
		t.Errorf("webcals:// should be accepted: %q", joined)
	}
}

func TestSaveSettings_PrivateAndAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	s := DefaultSettings()
	s.Calendars = []CalendarConfig{{URL: "https://example.com/cal.ics", Password: "secret", Username: "me", ReminderMinutes: []int{5}}}
	if err := SaveSettings(NewEnvFile(), s, path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode&0o077 != 0 && !is_windows() {
		t.Errorf("settings file mode = %v, want owner-only", mode)
	}
	if err = SaveSettings(NewEnvFile(), s, filepath.Join(dir, "missing", ".env")); err == nil {
		t.Error("want an error saving into a missing directory")
	}
}

func TestLoadSettings_Unreadable(t *testing.T) {
	// A directory cannot be read as a settings file.
	if _, _, err := LoadSettings(t.TempDir()); err == nil {
		t.Fatal("want an error loading a directory")
	}
}

func TestParseLabelRule_Rejects(t *testing.T) {
	for _, in := range []string{"Tue=Label", "Tue 10:00 extra=Label", "Tue 10:00/0=Label", "Tue 10:00/x=Label"} {
		if _, ok := parseLabelRule(in); ok {
			t.Errorf("parseLabelRule(%q) accepted", in)
		}
	}
}

func join_errors(errs []error) string {
	parts := make([]string, len(errs))
	for i, e := range errs {
		parts[i] = e.Error()
	}
	return strings.Join(parts, "; ")
}

func is_windows() bool { return filepath.Separator == '\\' }
