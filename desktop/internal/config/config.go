package config

// WebhookFormat describes the payload shape sent to a webhook.
type WebhookFormat string

const (
	FormatJSON    WebhookFormat = "json"
	FormatDiscord WebhookFormat = "discord"
	FormatSlack   WebhookFormat = "slack"
	FormatNtfy    WebhookFormat = "ntfy"
)

// CalendarConfig holds settings for one calendar subscription.
type CalendarConfig struct {
	URL             string
	Name            string
	ReminderMinutes []int // e.g. [15, 5, 1]; fires this many minutes before start
	SkipFree        bool  // skip TRANSP:TRANSPARENT events
	SkipAllDay      bool  // skip all-day events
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
type Settings struct {
	Calendars            []CalendarConfig
	Webhooks             []WebhookConfig
	Timezone             string // IANA name; "" means system default
	CheckIntervalSeconds int    // how often the engine polls; default 60
	LateWindowMinutes    int    // fire a missed reminder if within this window; default 10
	DesktopNotifications bool
	StartAtLogin         bool
	DailyAgendaEnabled   bool
	DailyAgendaTime      string // "HH:MM" 24-hour local time; default "08:00"
	// ChangeWindowHours limits change alerts (added, moved, cancelled) to
	// meetings starting within this many hours; default 24.
	ChangeWindowHours int
	// ChangeAlertDetails also alerts on renames and location changes.
	ChangeAlertDetails bool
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
	}
}
