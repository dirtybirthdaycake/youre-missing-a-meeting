package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	apprise "github.com/unraid/apprise-go"
)

// MaxLateWindowMinutes is the largest late window Validate accepts. The
// sent-reminder log forgets a reminder two days after its meeting starts,
// and a window reaching that far would make a forgotten reminder due again.
const MaxLateWindowMinutes = 24 * 60

// MaxReminderMinutes is the earliest reminder allowed, four weeks before a
// meeting. The engine holds 45 days of meetings, so an earlier reminder
// could not go out on time, and a much larger number would overflow the
// reminder's time.
const MaxReminderMinutes = 4 * 7 * 24 * 60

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
		label := calendar_label(i)
		if c.URL == "" {
			add("%s: URL is required", label)
		} else if err := validate_calendar_url(c.URL); err != nil {
			add("%s: URL: %w", label, err)
		}
		if len(c.ReminderMinutes) == 0 {
			add("%s: at least one reminder time is required", label)
		}
		for _, m := range c.ReminderMinutes {
			if m < 0 {
				add("%s: reminder minute %d must not be negative", label, m)
			} else if m > MaxReminderMinutes {
				add("%s: reminder minute %d must be at most %d (four weeks)", label, m, MaxReminderMinutes)
			}
		}
	}

	for i, w := range s.Webhooks {
		label := webhook_label(i)
		if w.URL == "" {
			add("%s: URL is required", label)
		} else if w.Format == FormatApprise {
			if err := validate_apprise_url(w.URL); err != nil {
				add("%s: %v", label, err)
			}
		} else {
			u, err := url.ParseRequestURI(w.URL)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
				add("%s: URL must be http or https", label)
			} else if u.Host == "" {
				add("%s: URL has no host", label)
			}
		}
		switch w.Format {
		case FormatJSON, FormatDiscord, FormatSlack, FormatNtfy, FormatApprise:
			// valid
		case "":
			// allowed; defaults to json
		default:
			add("%s: unknown format %q (use json, discord, slack, ntfy, or apprise)", label, w.Format)
		}
		for _, idx := range w.Calendars {
			if idx < 1 || idx > len(s.Calendars) {
				add("%s: calendar index %d is out of range (1–%d)", label, idx, len(s.Calendars))
			}
		}
	}

	if len(s.Calendars) > max_list_entries {
		add("at most %d calendars are supported (numbered keys go up to %d)", max_list_entries, max_list_entries)
	}
	if len(s.Webhooks) > max_list_entries {
		add("at most %d webhooks are supported (numbered keys go up to %d)", max_list_entries, max_list_entries)
	}
	if s.CheckIntervalSeconds < 10 {
		add("check_interval must be at least 10 seconds")
	}
	if s.CheckIntervalSeconds > MaxCheckIntervalSeconds {
		add("check_interval must be at most %d seconds: a longer wait follows the monotonic clock and would sit out a suspend, delaying every reminder by the sleep", MaxCheckIntervalSeconds)
	}
	if s.LateWindowMinutes < 0 {
		add("late_window_minutes must not be negative")
	}
	if s.LateWindowMinutes > MaxLateWindowMinutes {
		add("late_window_minutes must be at most %d: a sent reminder is forgotten two days after its meeting starts, and a wider window would repeat it", MaxLateWindowMinutes)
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

func validate_calendar_url(raw string) error {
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
		// A *url.Error prints the whole URL. Feed URLs carry a secret token
		// and this message is logged (ymmd prints it on start-up), so report
		// only why the URL could not be parsed.
		var url_err *url.Error
		if errors.As(err, &url_err) {
			err = url_err.Err
		}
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

func calendar_label(i int) string {
	if i == 0 {
		return "calendar 1"
	}
	return fmt.Sprintf("calendar %d", i+1)
}

func webhook_label(i int) string {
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

// validate_apprise_url checks that raw is an Apprise service URL whose
// scheme apprise-go supports. The URL is not echoed: it holds tokens.
func validate_apprise_url(raw string) error {
	scheme, _, found := strings.Cut(raw, "://")
	if !found || scheme == "" {
		return fmt.Errorf("URL must be an Apprise URL such as tgram://token/chat_id")
	}
	if !apprise.SupportsSchema(strings.ToLower(scheme)) {
		return fmt.Errorf("the %q scheme is not supported by Apprise", scheme)
	}
	return nil
}

// ValidateAppriseURL reports why raw cannot be an Apprise webhook URL, for
// callers (the settings window) that need the same check as saving.
func ValidateAppriseURL(raw string) error {
	return validate_apprise_url(strings.TrimSpace(raw))
}
