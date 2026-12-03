package config

import "testing"

func TestOverlayEnviron(t *testing.T) {
	ef := NewEnvFile()
	ef.set("OUTLOOK_ALERTS_CALENDAR_URL", "https://file.example/cal.ics")
	OverlayEnviron(ef, []string{
		"OUTLOOK_ALERTS_CALENDAR_URL=https://env.example/cal.ics",
		"OUTLOOK_ALERTS_WEBHOOK_URL=https://env.example/hook",
		"HOME=/root",
		"BROKEN",
	})
	if got := ef.get("OUTLOOK_ALERTS_CALENDAR_URL"); got != "https://env.example/cal.ics" {
		t.Fatalf("calendar url = %q", got)
	}
	if ef.get("HOME") != "" {
		t.Fatal("non-prefixed variable was copied")
	}
	s := SettingsFromEnvFile(ef)
	if len(s.Webhooks) != 1 || s.Webhooks[0].URL != "https://env.example/hook" {
		t.Fatalf("webhooks = %+v", s.Webhooks)
	}
}
