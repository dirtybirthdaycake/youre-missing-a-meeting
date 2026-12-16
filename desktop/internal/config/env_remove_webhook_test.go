package config

import (
	"bytes"
	"strings"
	"testing"
)

// Issue #185: removing the only webhook left its keys in the file, so it was
// loaded again on the next start with its Authorization header.
func TestSaveSettings_RemovingOnlyWebhookClearsItsKeys(t *testing.T) {
	src := "OUTLOOK_ALERTS_CALENDAR_URL=https://cal1.example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_REMINDER_MINUTES=5\n" +
		"OUTLOOK_ALERTS_WEBHOOK_URL=https://hook.example.com/x\n" +
		"OUTLOOK_ALERTS_WEBHOOK_FORMAT=json\n" +
		"OUTLOOK_ALERTS_WEBHOOK_HEADERS=Authorization=Bearer secret\n" +
		"OUTLOOK_ALERTS_WEBHOOK_CALENDARS=1\n"
	ef, s, err := LoadSettingsFromReader(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Webhooks) != 1 {
		t.Fatalf("loaded %d webhooks, want 1", len(s.Webhooks))
	}

	s.Webhooks = nil
	var buf bytes.Buffer
	if err := SaveSettingsToWriter(ef, s, &buf); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "OUTLOOK_ALERTS_WEBHOOK") {
		t.Errorf("webhook keys remain in the saved file:\n%s", buf.String())
	}

	_, reloaded, err := LoadSettingsFromReader(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Webhooks) != 0 {
		t.Errorf("reloaded %d webhooks, want 0", len(reloaded.Webhooks))
	}
}

func TestApplySettingsToEnv_NoCalendarsClearsCalendarOneKeys(t *testing.T) {
	ef := NewEnvFile()
	ef.set("OUTLOOK_ALERTS_CALENDAR_URL", "https://cal1.example.com/cal.ics")
	s := DefaultSettings()
	s.Calendars = nil
	apply_settings_to_env(ef, s)
	if ef.get("OUTLOOK_ALERTS_CALENDAR_URL") != "" {
		t.Error("calendar 1 URL should have been cleared")
	}
}
