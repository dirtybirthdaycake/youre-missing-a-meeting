package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Validate checks s and returns every problem found.
// It never panics or returns early on first error.
func Validate(s Settings) []error {
	var errs []error

	add := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf(format, args...))
	}

	if len(s.Calendars) == 0 {
		add("at least one calendar URL is required")
	}

	for i, c := range s.Calendars {
		label := calendarLabel(i)
		if c.URL == "" {
			add("%s: URL is required", label)
		} else if err := validateCalendarURL(c.URL); err != nil {
			add("%s: URL: %w", label, err)
		}
		if len(c.ReminderMinutes) == 0 {
			add("%s: at least one reminder time is required", label)
		}
		for _, m := range c.ReminderMinutes {
			if m < 0 {
				add("%s: reminder minute %d must not be negative", label, m)
			}
		}
	}

	for i, w := range s.Webhooks {
		label := webhookLabel(i)
		if w.URL == "" {
			add("%s: URL is required", label)
		} else {
			u, err := url.ParseRequestURI(w.URL)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
				add("%s: URL must be http or https", label)
			} else if u.Host == "" {
				add("%s: URL has no host", label)
			}
		}
		switch w.Format {
		case FormatJSON, FormatDiscord, FormatSlack, FormatNtfy:
			// valid
		case "":
			// allowed; defaults to json
		default:
			add("%s: unknown format %q (use json, discord, slack, or ntfy)", label, w.Format)
		}
		for _, idx := range w.Calendars {
			if idx < 1 || idx > len(s.Calendars) {
				add("%s: calendar index %d is out of range (1–%d)", label, idx, len(s.Calendars))
			}
		}
	}

	if s.CheckIntervalSeconds < 10 {
		add("check_interval must be at least 10 seconds")
	}
	if s.LateWindowMinutes < 0 {
		add("late_window_minutes must not be negative")
	}

	if s.DailyAgendaEnabled {
		if _, err := time.Parse("15:04", s.DailyAgendaTime); err != nil {
			add("daily agenda time %q must be HH:MM in 24-hour form, e.g. 08:00", s.DailyAgendaTime)
		}
	}
	if s.Timezone != "" {
		if _, err := time.LoadLocation(s.Timezone); err != nil {
			add("timezone %q is not a known IANA zone name (e.g. America/New_York)", s.Timezone)
		}
	}

	return errs
}

func validateCalendarURL(raw string) error {
	// Accept webcal:// by normalising to https:// for parsing.
	normalised := raw
	lower := strings.ToLower(normalised)
	if strings.HasPrefix(lower, "webcal://") {
		normalised = "https://" + normalised[len("webcal://"):]
	} else if strings.HasPrefix(lower, "webcals://") {
		normalised = "https://" + normalised[len("webcals://"):]
	}
	u, err := url.ParseRequestURI(normalised)
	if err != nil {
		return fmt.Errorf("not a valid URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("must start with https://, http:// or webcal://")
	}
	if u.Host == "" {
		return fmt.Errorf("URL has no host")
	}
	return nil
}

func calendarLabel(i int) string {
	if i == 0 {
		return "calendar 1"
	}
	return fmt.Sprintf("calendar %d", i+1)
}

func webhookLabel(i int) string {
	if i == 0 {
		return "webhook 1"
	}
	return fmt.Sprintf("webhook %d", i+1)
}

// ResolveLocation turns a Timezone setting into a zone: the named IANA zone,
// or the system zone for "" or a name that does not resolve (Validate
// reports those).
func ResolveLocation(name string) *time.Location {
	if name == "" {
		return time.Local
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.Local
	}
	return loc
}
