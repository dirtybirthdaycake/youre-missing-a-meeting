package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewEnvFile(t *testing.T) {
	ef := NewEnvFile()
	if ef == nil {
		t.Fatal("NewEnvFile should return non-nil")
	}
	if ef.get("ANY_KEY") != "" {
		t.Error("empty EnvFile should return empty string for any key")
	}
}

func TestLoadSettingsFromReader(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://example.com/cal.ics\nOUTLOOK_ALERTS_REMINDER_MINUTES=5\n"
	ef, s, err := LoadSettingsFromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if ef == nil {
		t.Fatal("expected non-nil EnvFile")
	}
	if len(s.Calendars) != 1 {
		t.Fatalf("expected 1 calendar, got %d", len(s.Calendars))
	}
	if s.Calendars[0].URL != "https://example.com/cal.ics" {
		t.Errorf("URL = %q", s.Calendars[0].URL)
	}
}

func TestSaveSettingsToWriter(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://example.com/cal.ics\nOUTLOOK_ALERTS_REMINDER_MINUTES=5\n"
	ef, s, _ := LoadSettingsFromReader(strings.NewReader(src))
	s.Timezone = "Europe/Paris"

	var buf strings.Builder
	if err := SaveSettingsToWriter(ef, s, &buf); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.Contains(got, "Europe/Paris") {
		t.Error("timezone not found in written output")
	}
}

func TestLoadSettings_NewFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nonexistent.env")

	ef, s, err := LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if ef == nil {
		t.Fatal("expected non-nil EnvFile for missing file")
	}
	// Should have default settings.
	if s.CheckIntervalSeconds <= 0 {
		t.Error("expected positive check interval in defaults")
	}
}

func TestLoadSettings_ExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "OUTLOOK_ALERTS_CALENDAR_URL=https://example.com/cal.ics\nOUTLOOK_ALERTS_REMINDER_MINUTES=5\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	_, s, err := LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Calendars) != 1 {
		t.Fatalf("expected 1 calendar, got %d", len(s.Calendars))
	}
}

func TestSaveSettings_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "OUTLOOK_ALERTS_CALENDAR_URL=https://example.com/cal.ics\nOUTLOOK_ALERTS_REMINDER_MINUTES=5\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	ef, s, _ := LoadSettings(path)
	s.Timezone = "Asia/Tokyo"
	if err := SaveSettings(ef, s, path); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "Asia/Tokyo") {
		t.Error("saved timezone not found in file")
	}
}

func TestEnvFile_Delete(t *testing.T) {
	src := "KEY1=value1\nKEY2=value2\n"
	ef, _ := parse_env_file(strings.NewReader(src))

	ef.delete("KEY1")
	if ef.get("KEY1") != "" {
		t.Error("KEY1 should have been deleted")
	}
	if ef.get("KEY2") != "value2" {
		t.Error("KEY2 should still be present")
	}
}

func TestQuoteEnvValue_NeedsQuotes(t *testing.T) {
	v := quote_env_value("value with spaces")
	if v[0] != '"' || v[len(v)-1] != '"' {
		t.Errorf("expected quoted value, got %q", v)
	}
}

func TestQuoteEnvValue_NoQuotesNeeded(t *testing.T) {
	v := quote_env_value("simple")
	if v != "simple" {
		t.Errorf("expected unquoted, got %q", v)
	}
}

func TestFormatBool(t *testing.T) {
	if format_bool(true) != "true" {
		t.Error("format_bool(true) should return 'true'")
	}
	if format_bool(false) != "false" {
		t.Error("format_bool(false) should return 'false'")
	}
}

func TestFormatIntList(t *testing.T) {
	got := format_int_list([]int{5, 10, 15})
	if got != "5,10,15" {
		t.Errorf("unexpected: %q", got)
	}
	if format_int_list(nil) != "" {
		t.Error("empty list should return empty string")
	}
}

func TestFormatHeaders(t *testing.T) {
	h := map[string]string{"X-Token": "abc", "Authorization": "Bearer tok"}
	got := format_headers(h)
	// format_headers should produce a non-empty string containing the keys.
	if got == "" && len(h) > 0 {
		t.Error("format_headers should produce output for non-empty map")
	}
}

func TestParseHeaders(t *testing.T) {
	src := "X-Token: abc,Authorization: Bearer tok"
	h := parse_headers(src)
	if h["X-Token"] != "abc" {
		t.Errorf("X-Token = %q, want abc", h["X-Token"])
	}
}

func TestApplySettingsToEnv_BasicFields(t *testing.T) {
	ef := NewEnvFile()
	s := DefaultSettings()
	s.Timezone = "Pacific/Auckland"
	s.Calendars = []CalendarConfig{
		{URL: "https://example.com/cal.ics", ReminderMinutes: []int{5}},
	}
	apply_settings_to_env(ef, s)

	if ef.get("OUTLOOK_ALERTS_TIMEZONE") != "Pacific/Auckland" {
		t.Errorf("timezone not written, got %q", ef.get("OUTLOOK_ALERTS_TIMEZONE"))
	}
	if ef.get("OUTLOOK_ALERTS_CALENDAR_URL") != "https://example.com/cal.ics" {
		t.Errorf("calendar URL not written, got %q", ef.get("OUTLOOK_ALERTS_CALENDAR_URL"))
	}
}

func TestUnquoteEnvValue_SingleQuotes(t *testing.T) {
	v := unquote_env_value("'hello world'")
	if v != "hello world" {
		t.Errorf("expected 'hello world', got %q", v)
	}
}
