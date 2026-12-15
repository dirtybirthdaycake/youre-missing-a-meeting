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

func TestWebhookHeaderProblem(t *testing.T) {
	cases := []struct {
		name    string
		headers map[string]string
		want    string // substring; "" means no problem
	}{
		{"none", nil, ""},
		{"ordinary", map[string]string{"X-Team": "platform", "Authorization": "Bearer a\tb", "X-Name": "Zoë"}, ""},
		{"token punctuation", map[string]string{"X_Odd.Name!~": "v"}, ""},
		{"space in name", map[string]string{"X Team": "platform"}, `"X Team"`},
		{"colon in name", map[string]string{"X:Team": "v"}, `"X:Team"`},
		{"non-ASCII name", map[string]string{"X-Équipe": "v"}, `"X-Équipe"`},
		{"empty name", map[string]string{"": "v"}, `""`},
		{"control in value", map[string]string{"X-Team": "a\x01b"}, "control character"},
		{"newline in value", map[string]string{"X-Team": "a\nInjected: 1"}, "control character"},
		{"DEL in value", map[string]string{"X-Team": "a\x7f"}, "control character"},
		{"first in name order", map[string]string{"Z bad": "v", "A bad": "v"}, `"A bad"`},
	}
	for _, tc := range cases {
		got := WebhookHeaderProblem(tc.headers)
		switch {
		case tc.want == "" && got != "":
			t.Errorf("%s: got %q, want no problem", tc.name, got)
		case tc.want != "" && !strings.Contains(got, tc.want):
			t.Errorf("%s: got %q, want it to mention %s", tc.name, got, tc.want)
		}
	}
}
