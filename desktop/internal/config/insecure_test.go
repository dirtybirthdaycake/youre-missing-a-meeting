package config

import (
	"strings"
	"testing"
)

func TestCalendarSendsCredentialsInClear(t *testing.T) {
	cases := []struct {
		name string
		cal  CalendarConfig
		want bool
	}{
		{"http bearer", CalendarConfig{URL: "http://cal.local/a.ics", BearerToken: "t"}, true},
		{"http basic", CalendarConfig{URL: "http://cal.local/a.ics", Username: "u", Password: "p"}, true},
		{"HTTP upper case", CalendarConfig{URL: "HTTP://cal.local/a.ics", Password: "p"}, true},
		{"http userinfo", CalendarConfig{URL: "http://u:p@cal.local/a.ics"}, true},
		{"http no credentials", CalendarConfig{URL: "http://cal.local/a.ics"}, false},
		{"https bearer", CalendarConfig{URL: "https://cal.example.com/a.ics", BearerToken: "t"}, false},
		{"webcal bearer", CalendarConfig{URL: "webcal://cal.example.com/a.ics", BearerToken: "t"}, false},
		{"empty", CalendarConfig{BearerToken: "t"}, false},
	}
	for _, c := range cases {
		if got := CalendarSendsCredentialsInClear(c.cal); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestWebhookSendsCredentialsInClear(t *testing.T) {
	cases := []struct {
		name string
		hook WebhookConfig
		want bool
	}{
		{"http authorization", WebhookConfig{URL: "http://h.local/x", Headers: map[string]string{"Authorization": "Bearer t"}}, true},
		{"http api key", WebhookConfig{URL: "http://h.local/x", Headers: map[string]string{"X-Api-Key": "k"}}, true},
		{"http auth token", WebhookConfig{URL: "http://h.local/x", Headers: map[string]string{"x-auth-token": "k"}}, true},
		{"http userinfo", WebhookConfig{URL: "http://u:p@h.local/x"}, true},
		{"http plain headers", WebhookConfig{URL: "http://h.local/x", Headers: map[string]string{"Title": "Hi", "X-Team": "a"}}, false},
		{"http empty auth value", WebhookConfig{URL: "http://h.local/x", Headers: map[string]string{"Authorization": ""}}, false},
		{"https authorization", WebhookConfig{URL: "https://h.example.com/x", Headers: map[string]string{"Authorization": "Bearer t"}}, false},
	}
	for _, c := range cases {
		if got := WebhookSendsCredentialsInClear(c.hook); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestInsecureCredentialWarnings(t *testing.T) {
	s := valid_settings()
	s.Calendars = append(s.Calendars, CalendarConfig{URL: "http://cal.local/a.ics", BearerToken: "t", ReminderMinutes: []int{5}})
	s.Webhooks = []WebhookConfig{
		{URL: "https://h.example.com/x", Headers: map[string]string{"Authorization": "t"}},
		{URL: "http://h.local/x", Headers: map[string]string{"Authorization": "t"}},
	}
	got := InsecureCredentialWarnings(s)
	if len(got) != 2 || !strings.HasPrefix(got[0], "calendar 2:") || !strings.HasPrefix(got[1], "webhook 2:") {
		t.Fatalf("warnings = %q", got)
	}
	// Warnings never turn into validation errors.
	if errs := Validate(s); len(errs) != 0 {
		t.Fatalf("Validate = %v", errs)
	}
}
