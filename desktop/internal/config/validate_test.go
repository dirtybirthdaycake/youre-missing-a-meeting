package config

import (
	"strings"
	"testing"
	"time"
)

func valid_settings() Settings {
	return Settings{
		CheckIntervalSeconds: 60,
		LateWindowMinutes:    2,
		Calendars: []CalendarConfig{
			{URL: "https://example.com/cal.ics", ReminderMinutes: []int{5}},
		},
	}
}

func TestValidate_OK(t *testing.T) {
	errs := Validate(valid_settings())
	if len(errs) != 0 {
		t.Errorf("expected no errors, got: %v", errs)
	}
}

func TestValidate_NoCalendars(t *testing.T) {
	s := valid_settings()
	s.Calendars = nil
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for no calendars")
	}
}

func TestValidate_MissingCalendarURL(t *testing.T) {
	s := valid_settings()
	s.Calendars[0].URL = ""
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for empty calendar URL")
	}
}

func TestValidate_InvalidCalendarURL(t *testing.T) {
	s := valid_settings()
	s.Calendars[0].URL = "not-a-url"
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for invalid calendar URL")
	}
}

func TestValidate_WebcalURL_OK(t *testing.T) {
	s := valid_settings()
	s.Calendars[0].URL = "webcal://example.com/cal.ics"
	errs := Validate(s)
	if len(errs) != 0 {
		t.Errorf("webcal:// should be valid, got: %v", errs)
	}
}

func TestValidate_NoReminderMinutes(t *testing.T) {
	s := valid_settings()
	s.Calendars[0].ReminderMinutes = nil
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for no reminder minutes")
	}
}

func TestValidate_NegativeReminderMinutes(t *testing.T) {
	s := valid_settings()
	s.Calendars[0].ReminderMinutes = []int{-1}
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for negative reminder minutes")
	}
}

func TestValidate_CheckIntervalTooLow(t *testing.T) {
	s := valid_settings()
	s.CheckIntervalSeconds = 5
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for check interval < 10")
	}
}

func TestValidate_NegativeLateWindow(t *testing.T) {
	s := valid_settings()
	s.LateWindowMinutes = -1
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for negative late window")
	}
}

func TestValidate_WebhookMissingURL(t *testing.T) {
	s := valid_settings()
	s.Webhooks = []WebhookConfig{{URL: "", Format: FormatJSON}}
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for webhook with no URL")
	}
}

func TestValidate_WebhookBadURL(t *testing.T) {
	s := valid_settings()
	s.Webhooks = []WebhookConfig{{URL: "ftp://bad.example.com", Format: FormatJSON}}
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for webhook with non-http URL")
	}
}

func TestValidate_WebhookNoHost(t *testing.T) {
	for _, raw := range []string{"https://", "https:///path", "http:///hook"} {
		s := valid_settings()
		s.Webhooks = []WebhookConfig{{URL: raw, Format: FormatJSON}}
		errs := Validate(s)
		found := false
		for _, e := range errs {
			if strings.Contains(e.Error(), "no host") {
				found = true
			}
		}
		if !found {
			t.Errorf("%q: expected a no-host error, got %v", raw, errs)
		}
	}
}

func TestValidate_WebhookUnknownFormat(t *testing.T) {
	s := valid_settings()
	s.Webhooks = []WebhookConfig{{URL: "https://example.com/hook", Format: "xml"}}
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for unknown webhook format")
	}
}

func TestValidate_WebhookAllKnownFormats(t *testing.T) {
	for _, f := range []WebhookFormat{FormatJSON, FormatDiscord, FormatSlack, FormatNtfy} {
		s := valid_settings()
		s.Webhooks = []WebhookConfig{{URL: "https://example.com/hook", Format: f}}
		if errs := Validate(s); len(errs) != 0 {
			t.Errorf("format %q: unexpected errors %v", f, errs)
		}
	}
}

func TestValidate_WebhookCalendarIdxOutOfRange(t *testing.T) {
	s := valid_settings()
	s.Webhooks = []WebhookConfig{
		{URL: "https://example.com/hook", Format: FormatJSON, Calendars: []int{5}},
	}
	errs := Validate(s)
	if len(errs) == 0 {
		t.Error("expected error for out-of-range calendar index in webhook")
	}
}

func TestValidateCalendarURL_NoHost(t *testing.T) {
	err := validateCalendarURL("https:///path")
	if err == nil {
		t.Error("expected error for URL with no host")
	}
}

func TestValidateCalendarURL_Valid(t *testing.T) {
	if err := validateCalendarURL("https://example.com/cal.ics"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := validateCalendarURL("webcal://example.com/cal.ics"); err != nil {
		t.Errorf("unexpected error for webcal: %v", err)
	}
}

func TestResolveLocation(t *testing.T) {
	if ResolveLocation("") != time.Local {
		t.Error("empty name should be the system zone")
	}
	if ResolveLocation("Not/AZone") != time.Local {
		t.Error("unknown name should be the system zone")
	}
	if got := ResolveLocation("Asia/Tokyo").String(); got != "Asia/Tokyo" {
		t.Errorf("Asia/Tokyo = %s", got)
	}
}
