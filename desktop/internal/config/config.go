package config

// WebhookFormat describes the payload shape sent to a webhook.
type WebhookFormat string

const (
	FormatJSON    WebhookFormat = "json"
	FormatDiscord WebhookFormat = "discord"
	FormatSlack   WebhookFormat = "slack"
	FormatNtfy    WebhookFormat = "ntfy"
	// FormatApprise sends through apprise-go: the webhook URL is an Apprise
	// service URL (for example tgram://token/chat_id) instead of an http(s)
	// endpoint.
	FormatApprise WebhookFormat = "apprise"
)

// TimeFormat says how times of day are shown: in the popover, notifications,
// webhook messages and change alerts.
type TimeFormat string

const (
	// TimeFormatSystem follows the operating system's regional settings.
	TimeFormatSystem TimeFormat = ""
	// TimeFormat12h shows "3:04 PM".
	TimeFormat12h TimeFormat = "12h"
	// TimeFormat24h shows "15:04".
	TimeFormat24h TimeFormat = "24h"
)

// CalendarConfig holds settings for one calendar subscription.
type CalendarConfig struct {
	URL             string
	Name            string
	ReminderMinutes []int // e.g. [15, 5, 1]; fires this many minutes before start
	SkipFree        bool  // skip TRANSP:TRANSPARENT events
	SkipAllDay      bool  // skip all-day events
	// OnlyAccepted reminds only for meetings the owner has accepted. Off by
	// default: invitations not yet answered are reminded too.
	OnlyAccepted bool
	// MyEmail is the address whose answers to invitations count, for
	// OnlyAccepted and for skipping declined meetings. Empty uses the address
	// the feed is named after, as Google's primary calendar feeds are.
	MyEmail string
	// Muted calendars send no desktop or webhook alerts; their meetings
	// still show in the tray.
	Muted bool
	// Free/busy-only feeds publish anonymous blocks ("Busy", no location or
	// description). FreeBusy says whether to treat the feed that way.
	FreeBusy FreeBusyMode
	// IncludeAway keeps out-of-office and working-elsewhere blocks of a
	// free/busy feed; by default they are dropped as they are not meetings.
	IncludeAway bool
	// FirstOfBackToBack reminds only for the first of adjacent busy blocks.
	FirstOfBackToBack bool
	// Labels name recurring free/busy slots.
	Labels []LabelRule
	// NoChangeAlerts turns off added/moved/cancelled alerts for this
	// calendar; they are on by default.
	NoChangeAlerts bool
	// Auth credentials — at most one of BearerToken or Username/Password is used.
	BearerToken string // sent as Authorization: Bearer <token>
	Username    string // HTTP Basic Auth username
	Password    string // HTTP Basic Auth password
}

// WebhookConfig holds settings for one outbound webhook.
type WebhookConfig struct {
	URL       string
	Format    WebhookFormat
	Headers   map[string]string // extra request headers
	Calendars []int             // 1-indexed calendar indices; empty means all
}

// Settings holds the full application configuration.
// MaxCheckIntervalSeconds is the largest check interval Validate accepts. A
// longer wait follows the monotonic clock, which does not advance while the
// machine is suspended, so reminders would wait out the sleep.
const MaxCheckIntervalSeconds = 3600

// Settings holds what the engine needs. It comes from the .env file and
// OUTLOOK_ALERTS_* variables.
type Settings struct {
	Calendars []CalendarConfig
	Webhooks  []WebhookConfig
	Timezone  string // IANA name; "" means system default
	// TimeFormat picks 12-hour or 24-hour times; "" follows the system.
	TimeFormat           TimeFormat
	CheckIntervalSeconds int // how often the engine polls; default 60
	LateWindowMinutes    int // fire a missed reminder if within this window; default 10
	DesktopNotifications bool
	StartAtLogin         bool
	DailyAgendaEnabled   bool
	DailyAgendaTime      string // "HH:MM" 24-hour local time; default "08:00"
	// ChangeWindowHours limits change alerts (added, moved, cancelled) to
	// meetings starting within this many hours; default 24.
	ChangeWindowHours int
	// ChangeAlertDetails also alerts on renames and location changes.
	ChangeAlertDetails bool
	// AutoCheckUpdates checks for a newer release once a day; default on.
	AutoCheckUpdates bool
	// AutoDownloadUpdates downloads a found update in the background and
	// then asks before installing it; default off.
	AutoDownloadUpdates bool
	// AutoInstallUpdates downloads a found update, installs it and restarts
	// the app without asking, then tells the user it was updated; default
	// on. It implies AutoDownloadUpdates.
	AutoInstallUpdates bool
	// ReopenIfClosed starts the app again when it crashes or is ended from
	// outside (Task Manager, Activity Monitor, kill). Quit from the tray is
	// respected. Applied by the app at start-up, not the engine.
	ReopenIfClosed bool
}

// DefaultChangeWindowHours is used when ChangeWindowHours is not set.
const DefaultChangeWindowHours = 24

// DefaultSettings returns a Settings with safe defaults.
func DefaultSettings() Settings {
	return Settings{
		CheckIntervalSeconds: 60,
		LateWindowMinutes:    10,
		DesktopNotifications: true,
		DailyAgendaTime:      "08:00",
		ChangeWindowHours:    DefaultChangeWindowHours,
		AutoCheckUpdates:     true,
		AutoInstallUpdates:   true,
	}
}
