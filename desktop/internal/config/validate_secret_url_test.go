package config

import (
	"strings"
	"testing"
)

// Validation errors are logged (ymmd prints them on start-up), and a feed
// URL carries a secret token: a URL that does not parse must be reported
// without being repeated.
func TestValidate_UnparsableCalendarURLIsNotEchoed(t *testing.T) {
	const secret = "s3cr3t-token"
	for _, raw := range []string{
		"https://calendar.example.com/" + secret + "/feed.ics\x7f",
		"https://calendar.example.com/%zz/" + secret,
		"webcal://calendar.example.com/%zz/" + secret,
	} {
		s := DefaultSettings()
		s.Calendars = []CalendarConfig{{URL: raw, ReminderMinutes: []int{5}}}
		errs := Validate(s)
		if len(errs) == 0 {
			t.Errorf("%q: expected a validation error", raw)
			continue
		}
		for _, err := range errs {
			if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "calendar.example.com") {
				t.Errorf("validation error repeats the feed URL: %v", err)
			}
			if !strings.Contains(err.Error(), "not a valid URL") {
				t.Errorf("validation error does not say what is wrong: %v", err)
			}
		}
	}
}
