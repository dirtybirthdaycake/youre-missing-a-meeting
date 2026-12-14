package settings

import (
	"strings"
	"testing"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// TestCalendarEditor_WarnsCredentialsOverHTTP checks the warning under the
// feed URL follows both the URL and the sign-in fields, and does not stop
// the settings saving.
func TestCalendarEditor_WarnsCredentialsOverHTTP(t *testing.T) {
	sync_seams(t)
	saved := false
	s := new_test_state(t, sample_settings(), func(config.Settings) error {
		saved = true
		return nil
	})
	root := open_calendar(t, s, 0)

	entry_placeholder(root, "Bearer token").SetText("tok")
	if strings.Contains(texts(root), insecure_calendar_warning) {
		t.Error("https feed with a token warned")
	}
	entry_with(root, "https://a.example.com/a.ics").SetText("http://localhost:8080/a.ics")
	if !strings.Contains(texts(root), insecure_calendar_warning+"|") {
		t.Errorf("http feed with a token: no warning: %s", texts(root))
	}
	entry_placeholder(root, "Bearer token").SetText("")
	if strings.Contains(texts(root), insecure_calendar_warning) {
		t.Error("warning stays after the token is cleared")
	}
	entry_placeholder(root, "Password").SetText("pw")
	if !strings.Contains(texts(root), insecure_calendar_warning+"|") {
		t.Error("http feed with a password: no warning")
	}

	s.saver.save_now()
	if !saved {
		t.Error("the warning blocked saving")
	}
}

func TestCalendarEditor_WarnsOnOpen(t *testing.T) {
	sync_seams(t)
	cfg := sample_settings()
	cfg.Calendars[0].URL = "http://cal.local/a.ics"
	cfg.Calendars[0].Username = "me"
	s := new_test_state(t, cfg, func(config.Settings) error { return nil })
	root := open_calendar(t, s, 0)
	if !strings.Contains(texts(root), insecure_calendar_warning+"|") {
		t.Errorf("no warning for saved settings: %s", texts(root))
	}
}

// TestWebhookEditor_WarnsCredentialsOverHTTP checks the warning under the
// webhook URL follows both the URL and the custom headers, and does not
// stop the settings saving.
func TestWebhookEditor_WarnsCredentialsOverHTTP(t *testing.T) {
	sync_seams(t)
	saved := false
	cfg := sample_settings()
	cfg.Webhooks[0].Headers = map[string]string{"X-Team": "core"}
	s := new_test_state(t, cfg, func(config.Settings) error {
		saved = true
		return nil
	})
	s.open_hooks[0] = true
	root := shown(t, s, pane_webhooks)

	entry_with(root, "https://hooks.example.com/x").SetText("http://hooks.local/x")
	if strings.Contains(texts(root), insecure_webhook_warning) {
		t.Error("http webhook without auth headers warned")
	}
	headers := entry_placeholder(root, "X-Team: platform")
	headers.SetText("X-Team: core\nAuthorization: Bearer t")
	if !strings.Contains(texts(root), insecure_webhook_warning+"|") {
		t.Errorf("http webhook with auth header: no warning: %s", texts(root))
	}
	entry_with(root, "http://hooks.local/x").SetText("https://hooks.example.com/x")
	if strings.Contains(texts(root), insecure_webhook_warning) {
		t.Error("https webhook warned")
	}

	s.cfg.Webhooks[0].URL = "http://hooks.local/x"
	s.saver.pending = true
	s.saver.save_now()
	if !saved {
		t.Error("the warning blocked saving")
	}
}

// TestWebhookEditor_ShowsBadHeader checks a header the HTTP client would
// refuse is named under the URL as it is typed, and cleared once fixed.
func TestWebhookEditor_ShowsBadHeader(t *testing.T) {
	sync_seams(t)
	cfg := sample_settings()
	cfg.Webhooks[0].Headers = map[string]string{"X-Team": "core"}
	s := new_test_state(t, cfg, func(config.Settings) error { return nil })
	s.open_hooks[0] = true
	root := shown(t, s, pane_webhooks)

	headers := entry_placeholder(root, "X-Team: platform")
	headers.SetText("X Team: core")
	if !strings.Contains(texts(root), `Header name "X Team"`) {
		t.Errorf("bad header name not shown: %s", texts(root))
	}
	headers.SetText("X-Team: core")
	if strings.Contains(texts(root), "Header name") {
		t.Errorf("fixed header still flagged: %s", texts(root))
	}
}
