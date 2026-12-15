package config

import (
	"bytes"
	"strings"
	"testing"
)

func TestUpdateSettings_DefaultsAndRoundTrip(t *testing.T) {
	_, s, err := LoadSettingsFromReader(strings.NewReader("OUTLOOK_ALERTS_CALENDAR_URL=https://x/cal.ics\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !s.AutoCheckUpdates || s.AutoDownloadUpdates || !s.AutoInstallUpdates {
		t.Errorf("defaults: check=%v download=%v install=%v", s.AutoCheckUpdates, s.AutoDownloadUpdates, s.AutoInstallUpdates)
	}

	// Defaults write nothing.
	var buf bytes.Buffer
	if err = SaveSettingsToWriter(NewEnvFile(), s, &buf); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "UPDATE") {
		t.Errorf("defaults should not be written:\n%s", buf.String())
	}

	s.AutoCheckUpdates = false
	s.AutoDownloadUpdates = true
	s.AutoInstallUpdates = false
	buf.Reset()
	if err = SaveSettingsToWriter(NewEnvFile(), s, &buf); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"OUTLOOK_ALERTS_UPDATE_CHECK=false", "OUTLOOK_ALERTS_UPDATE_AUTO_DOWNLOAD=true", "OUTLOOK_ALERTS_UPDATE_AUTO_INSTALL=false"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("missing %s in:\n%s", want, buf.String())
		}
	}
	_, back, err := LoadSettingsFromReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if back.AutoCheckUpdates || !back.AutoDownloadUpdates || back.AutoInstallUpdates {
		t.Errorf("round trip: check=%v download=%v install=%v", back.AutoCheckUpdates, back.AutoDownloadUpdates, back.AutoInstallUpdates)
	}
}

func TestReopenIfClosed_DefaultAndRoundTrip(t *testing.T) {
	_, s, err := LoadSettingsFromReader(strings.NewReader("OUTLOOK_ALERTS_CALENDAR_URL=https://x/cal.ics\n"))
	if err != nil {
		t.Fatal(err)
	}
	if s.ReopenIfClosed {
		t.Error("ReopenIfClosed should default to off")
	}
	var buf bytes.Buffer
	if err = SaveSettingsToWriter(NewEnvFile(), s, &buf); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "REOPEN") {
		t.Errorf("the default should not be written:\n%s", buf.String())
	}

	s.ReopenIfClosed = true
	buf.Reset()
	if err = SaveSettingsToWriter(NewEnvFile(), s, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "OUTLOOK_ALERTS_REOPEN_IF_CLOSED=true") {
		t.Errorf("missing the key in:\n%s", buf.String())
	}
	_, back, err := LoadSettingsFromReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if !back.ReopenIfClosed {
		t.Error("round trip lost ReopenIfClosed")
	}
}
