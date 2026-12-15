package config

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// envLine is one line from a .env file.
type envLine struct {
	raw   string // preserved verbatim (comments, blanks)
	key   string // non-empty only for KEY=VALUE lines
	value string
}

// EnvFile is a parsed .env file that preserves every line, including comments.
type EnvFile struct {
	lines []envLine
}

func parseEnvFile(r io.Reader) (*EnvFile, error) {
	f := &EnvFile{}
	// A UTF-8 byte order mark would become part of the first key, so a file
	// saved by PowerShell 5.1 (-Encoding UTF8) would load with no first
	// calendar. Strip it, and any more of them: a file re-saved by such a
	// tool can start with two.
	buffered := bufio.NewReader(r)
	for {
		head, _ := buffered.Peek(3)
		if string(head) != "\xEF\xBB\xBF" {
			break
		}
		_, _ = buffered.Discard(3)
	}
	scanner := bufio.NewScanner(buffered)
	// Hand-edited files can hold long lines; the limit matches what the
	// start-up error message says (1 MB).
	scanner.Buffer(make([]byte, 0, 64*1024), maxEnvLineBytes)
	for scanner.Scan() {
		raw := scanner.Text()
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			f.lines = append(f.lines, envLine{raw: raw})
			continue
		}
		idx := strings.IndexByte(raw, '=')
		if idx < 0 {
			// not a key=value line; keep as-is
			f.lines = append(f.lines, envLine{raw: raw})
			continue
		}
		key := strings.TrimSpace(raw[:idx])
		val := raw[idx+1:]
		val = unquoteEnvValue(val)
		f.lines = append(f.lines, envLine{raw: raw, key: key, value: val})
	}
	return f, scanner.Err()
}

// unquoteEnvValue strips a single or double quote pair from a value. Inside
// double quotes it undoes the escaping applied by quoteEnvValue; any other
// backslash (e.g. a hand-written Windows path) is left alone.
func unquoteEnvValue(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 {
		if v[0] == '"' && v[len(v)-1] == '"' {
			return envUnescaper.Replace(v[1 : len(v)-1])
		}
		if v[0] == '\'' && v[len(v)-1] == '\'' {
			return v[1 : len(v)-1]
		}
	}
	return v
}

var (
	envEscaper    = strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	envUnescaper  = strings.NewReplacer(`\\`, `\`, `\"`, `"`)
	envLineBreaks = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ")
)

func (f *EnvFile) get(key string) string {
	for i := len(f.lines) - 1; i >= 0; i-- {
		if f.lines[i].key == key {
			return f.lines[i].value
		}
	}
	return ""
}

// set updates an existing key or appends a new one. CR and LF are replaced
// with a single space (a \r\n pair counts as one break): a value is one
// line, and an embedded newline would write extra keys into the file
// (imported or programmatic input can hold them).
//
// A hand-edited file can set a key more than once, and get reads the last
// one, so every line with the key is updated: changing only the first left
// the stale later line to win on the next load, losing the edit.
func (f *EnvFile) set(key, value string) {
	value = envLineBreaks.Replace(value)
	found := false
	for i := range f.lines {
		if f.lines[i].key == key {
			f.lines[i].value = value
			f.lines[i].raw = key + "=" + quoteEnvValue(value)
			found = true
		}
	}
	if found {
		return
	}
	f.lines = append(f.lines, envLine{
		raw:   key + "=" + quoteEnvValue(value),
		key:   key,
		value: value,
	})
}

// delete removes all lines with the given key.
func (f *EnvFile) delete(key string) {
	out := f.lines[:0]
	for _, l := range f.lines {
		if l.key != key {
			out = append(out, l)
		}
	}
	f.lines = out
}

// quoteEnvValue writes v so that unquoteEnvValue reads it back: in double
// quotes when it holds a space, quote, backslash or #, or when it starts or
// ends with any space the reader would trim (a tab, a no-break space).
func quoteEnvValue(v string) string {
	if strings.ContainsAny(v, " \t\"'\\#") || strings.TrimSpace(v) != v {
		return `"` + envEscaper.Replace(v) + `"`
	}
	return v
}

func (f *EnvFile) writeTo(w io.Writer) error {
	for _, l := range f.lines {
		if _, err := fmt.Fprintln(w, l.raw); err != nil {
			return err
		}
	}
	return nil
}

// maxEnvLineBytes is the longest .env line the parser accepts. It matches
// what the start-up error message says (1 MB).
const maxEnvLineBytes = 1 << 20

// maxListEntries is how many calendars and webhooks the numbered .env keys
// hold; it is the ceiling the read loop and Validate agree on.
const maxListEntries = 20

// saveAtomic writes the file to a temp path in the same directory, then
// renames it over the destination so a crash mid-write cannot corrupt it.
func (f *EnvFile) saveAtomic(path string) error {
	// A .env may be a symlink into a managed location (dotfiles): replace
	// the target, not the link. A missing file leaves path alone.
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".env.tmp.*")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	tmpName := tmp.Name()
	defer func() {
		tmp.Close()
		os.Remove(tmpName) // no-op if rename succeeded
	}()
	if err = f.writeTo(tmp); err != nil {
		return fmt.Errorf("write temp: %w", err)
	}
	// Flush before the rename, or a crash right after it could leave the new
	// directory entry pointing at a block that was never written.
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("sync temp: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("close temp: %w", err)
	}
	if err = os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename: %w", err)
	}
	return nil
}

// HasSettings reports whether the file sets at least one OUTLOOK_ALERTS_*
// key, i.e. whether it looks like a settings file for this app at all.
func (f *EnvFile) HasSettings() bool {
	for _, l := range f.lines {
		if strings.HasPrefix(l.key, env_prefix) {
			return true
		}
	}
	return false
}

// NewEnvFile returns an empty EnvFile for creating a .env from scratch.
func NewEnvFile() *EnvFile {
	return &EnvFile{}
}

// LoadSettingsFromReader parses an io.Reader as a .env file and returns
// a Settings value. Useful for importing a .env without a filesystem path.
func LoadSettingsFromReader(r io.Reader) (*EnvFile, Settings, error) {
	ef, err := parseEnvFile(r)
	if err != nil {
		return nil, Settings{}, err
	}
	return ef, settingsFromEnv(ef), nil
}

// SaveSettingsToWriter writes settings to w using ef for comment preservation.
func SaveSettingsToWriter(ef *EnvFile, s Settings, w io.Writer) error {
	applySettingsToEnv(ef, s)
	return ef.writeTo(w)
}

// LoadSettings reads path and builds a Settings from its values.
// Unknown keys are preserved for round-trip writes.
func LoadSettings(path string) (*EnvFile, Settings, error) {
	fh, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &EnvFile{}, DefaultSettings(), nil
		}
		return nil, Settings{}, err
	}
	defer fh.Close()

	ef, err := parseEnvFile(fh)
	if err != nil {
		return nil, Settings{}, err
	}
	s := settingsFromEnv(ef)
	return ef, s, nil
}

// SaveSettings writes settings back to path, preserving comments and
// unrecognised lines from ef.
func SaveSettings(ef *EnvFile, s Settings, path string) error {
	applySettingsToEnv(ef, s)
	return ef.saveAtomic(path)
}

// ---- mapping between Settings and env keys ----

// calendar_env_keys names the .env keys for one calendar.
type calendar_env_keys struct {
	url, name, reminder, skip_free, skip_all_day, muted, bearer, username, password string
	free_busy, free_busy_include_away, free_busy_first_only, labels                 string
	change_alerts, only_accepted, my_email                                          string
}

// calendar_keys returns the keys for calendar n (1-indexed). The first
// calendar keeps its original unnumbered names.
func calendar_keys(n int) calendar_env_keys {
	if n == 1 {
		return calendar_env_keys{
			url:          "OUTLOOK_ALERTS_CALENDAR_URL",
			name:         "OUTLOOK_ALERTS_CALENDAR_NAME",
			reminder:     "OUTLOOK_ALERTS_REMINDER_MINUTES",
			skip_free:    "OUTLOOK_ALERTS_SKIP_FREE",
			skip_all_day: "OUTLOOK_ALERTS_SKIP_ALL_DAY",
			muted:        "OUTLOOK_ALERTS_CALENDAR_MUTED",
			bearer:       "OUTLOOK_ALERTS_CALENDAR_BEARER_TOKEN",
			username:     "OUTLOOK_ALERTS_CALENDAR_USERNAME",
			password:     "OUTLOOK_ALERTS_CALENDAR_PASSWORD",

			free_busy:              "OUTLOOK_ALERTS_CALENDAR_FREEBUSY",
			free_busy_include_away: "OUTLOOK_ALERTS_CALENDAR_FREEBUSY_INCLUDE_AWAY",
			free_busy_first_only:   "OUTLOOK_ALERTS_CALENDAR_FREEBUSY_FIRST_ONLY",
			labels:                 "OUTLOOK_ALERTS_CALENDAR_LABELS",
			change_alerts:          "OUTLOOK_ALERTS_CALENDAR_CHANGE_ALERTS",
			only_accepted:          "OUTLOOK_ALERTS_CALENDAR_ONLY_ACCEPTED",
			my_email:               "OUTLOOK_ALERTS_CALENDAR_MY_EMAIL",
		}
	}
	p := fmt.Sprintf("OUTLOOK_ALERTS_CALENDAR_%d_", n)
	return calendar_env_keys{
		url:          p + "URL",
		name:         p + "NAME",
		reminder:     p + "REMINDER_MINUTES",
		skip_free:    p + "SKIP_FREE",
		skip_all_day: p + "SKIP_ALL_DAY",
		muted:        p + "MUTED",
		bearer:       p + "BEARER_TOKEN",
		username:     p + "USERNAME",
		password:     p + "PASSWORD",

		free_busy:              p + "FREEBUSY",
		free_busy_include_away: p + "FREEBUSY_INCLUDE_AWAY",
		free_busy_first_only:   p + "FREEBUSY_FIRST_ONLY",
		labels:                 p + "LABELS",
		change_alerts:          p + "CHANGE_ALERTS",
		only_accepted:          p + "ONLY_ACCEPTED",
		my_email:               p + "MY_EMAIL",
	}
}

func (k calendar_env_keys) all() []string {
	return []string{
		k.url, k.name, k.reminder, k.skip_free, k.skip_all_day, k.muted, k.bearer, k.username, k.password,
		k.free_busy, k.free_busy_include_away, k.free_busy_first_only, k.labels, k.change_alerts,
		k.only_accepted, k.my_email,
	}
}

func settingsFromEnv(ef *EnvFile) Settings {
	s := DefaultSettings()

	// First calendar/webhook use the OUTLOOK_ALERTS_ prefix directly.
	addCalendar := func(k calendar_env_keys) {
		url := ef.get(k.url)
		if url == "" {
			return
		}
		c := CalendarConfig{
			URL:          url,
			Name:         ef.get(k.name),
			SkipFree:     parseBool(ef.get(k.skip_free)),
			SkipAllDay:   parseBool(ef.get(k.skip_all_day)),
			OnlyAccepted: parseBool(ef.get(k.only_accepted)),
			MyEmail:      strings.TrimSpace(ef.get(k.my_email)),
			Muted:        parseBool(ef.get(k.muted)),
			BearerToken:  ef.get(k.bearer),
			Username:     ef.get(k.username),
			Password:     ef.get(k.password),

			FreeBusy:          parseFreeBusyMode(ef.get(k.free_busy)),
			IncludeAway:       parseBool(ef.get(k.free_busy_include_away)),
			FirstOfBackToBack: parseBool(ef.get(k.free_busy_first_only)),
			Labels:            parseLabelRules(ef.get(k.labels)),
			// On unless explicitly turned off.
			NoChangeAlerts: ef.get(k.change_alerts) != "" && !parseBool(ef.get(k.change_alerts)),
		}
		if rem := ef.get(k.reminder); rem != "" {
			c.ReminderMinutes = parseIntList(k.reminder, rem)
		} else {
			c.ReminderMinutes = []int{5}
		}
		s.Calendars = append(s.Calendars, c)
	}

	addWebhook := func(urlKey, fmtKey, headersKey, calsKey string) {
		url := ef.get(urlKey)
		if url == "" {
			return
		}
		w := WebhookConfig{
			URL:       url,
			Format:    parseFormat(ef.get(fmtKey)),
			Headers:   parseHeaders(ef.get(headersKey)),
			Calendars: parseIntList(calsKey, ef.get(calsKey)),
		}
		s.Webhooks = append(s.Webhooks, w)
	}

	addCalendar(calendar_keys(1))
	addWebhook(
		"OUTLOOK_ALERTS_WEBHOOK_URL",
		"OUTLOOK_ALERTS_WEBHOOK_FORMAT",
		"OUTLOOK_ALERTS_WEBHOOK_HEADERS",
		"OUTLOOK_ALERTS_WEBHOOK_CALENDARS",
	)

	for n := 2; n <= maxListEntries; n++ {
		addCalendar(calendar_keys(n))
		wp := fmt.Sprintf("OUTLOOK_ALERTS_WEBHOOK_%d_", n)
		addWebhook(wp+"URL", wp+"FORMAT", wp+"HEADERS", wp+"CALENDARS")
	}

	if v := ef.get("OUTLOOK_ALERTS_TIMEZONE"); v != "" {
		s.Timezone = v
	}
	if v := ef.get("OUTLOOK_ALERTS_CHECK_INTERVAL"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			s.CheckIntervalSeconds = n
		}
	}
	if v := ef.get("OUTLOOK_ALERTS_LATE_WINDOW_MINUTES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			s.LateWindowMinutes = n
		}
	}
	if v := ef.get("OUTLOOK_ALERTS_DESKTOP_NOTIFICATIONS"); v != "" {
		s.DesktopNotifications = parseBool(v)
	}
	if v := ef.get("OUTLOOK_ALERTS_START_AT_LOGIN"); v != "" {
		s.StartAtLogin = parseBool(v)
	}
	if v := ef.get("OUTLOOK_ALERTS_DAILY_AGENDA"); v != "" {
		s.DailyAgendaEnabled = parseBool(v)
	}
	if v := ef.get("OUTLOOK_ALERTS_DAILY_AGENDA_TIME"); v != "" {
		s.DailyAgendaTime = v
	}
	if v := ef.get("OUTLOOK_ALERTS_CHANGE_WINDOW_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			s.ChangeWindowHours = n
		}
	}
	s.ChangeAlertDetails = parseBool(ef.get("OUTLOOK_ALERTS_CHANGE_ALERT_DETAILS"))
	if v := ef.get("OUTLOOK_ALERTS_UPDATE_CHECK"); v != "" {
		s.AutoCheckUpdates = parseBool(v)
	}
	s.AutoDownloadUpdates = parseBool(ef.get("OUTLOOK_ALERTS_UPDATE_AUTO_DOWNLOAD"))
	if v := ef.get("OUTLOOK_ALERTS_UPDATE_AUTO_INSTALL"); v != "" {
		s.AutoInstallUpdates = parseBool(v)
	}
	s.ReopenIfClosed = parseBool(ef.get("OUTLOOK_ALERTS_REOPEN_IF_CLOSED"))
	return s
}

func applySettingsToEnv(ef *EnvFile, s Settings) {
	setOrDelete := func(key, value string) {
		if value == "" {
			ef.delete(key)
		} else {
			ef.set(key, value)
		}
	}

	writeCalendar := func(k calendar_env_keys, c CalendarConfig) {
		setOrDelete(k.url, c.URL)
		setOrDelete(k.name, c.Name)
		setOrDelete(k.reminder, formatIntList(c.ReminderMinutes))
		setOrDelete(k.skip_free, formatBool(c.SkipFree))
		setOrDelete(k.skip_all_day, formatBool(c.SkipAllDay))
		setOrDelete(k.only_accepted, format_optional_bool(c.OnlyAccepted))
		setOrDelete(k.my_email, c.MyEmail)
		setOrDelete(k.muted, formatBool(c.Muted))
		setOrDelete(k.bearer, c.BearerToken)
		setOrDelete(k.username, c.Username)
		setOrDelete(k.password, c.Password)
		setOrDelete(k.free_busy, formatFreeBusyMode(c.FreeBusy))
		setOrDelete(k.free_busy_include_away, format_optional_bool(c.IncludeAway))
		setOrDelete(k.free_busy_first_only, format_optional_bool(c.FirstOfBackToBack))
		setOrDelete(k.labels, formatLabelRules(c.Labels))
		change_alerts := ""
		if c.NoChangeAlerts {
			change_alerts = "false"
		}
		setOrDelete(k.change_alerts, change_alerts)
	}

	writeWebhook := func(urlKey, fmtKey, headersKey, calsKey string, w WebhookConfig) {
		setOrDelete(urlKey, w.URL)
		setOrDelete(fmtKey, string(w.Format))
		setOrDelete(headersKey, formatHeaders(w.Headers))
		setOrDelete(calsKey, formatIntList(w.Calendars))
	}

	// Clear numbered entries that no longer exist before writing.
	for n := 2; n <= maxListEntries; n++ {
		wp := fmt.Sprintf("OUTLOOK_ALERTS_WEBHOOK_%d_", n)
		for _, key := range calendar_keys(n).all() {
			ef.delete(key)
		}
		for _, suffix := range []string{"URL", "FORMAT", "HEADERS", "CALENDARS"} {
			ef.delete(wp + suffix)
		}
	}

	// The first entry of each list lives in unnumbered keys that the loop above
	// skips, so clear them when the list is empty or they would load again.
	if len(s.Calendars) == 0 {
		for _, key := range calendar_keys(1).all() {
			ef.delete(key)
		}
	}
	if len(s.Webhooks) == 0 {
		for _, key := range []string{
			"OUTLOOK_ALERTS_WEBHOOK_URL",
			"OUTLOOK_ALERTS_WEBHOOK_FORMAT",
			"OUTLOOK_ALERTS_WEBHOOK_HEADERS",
			"OUTLOOK_ALERTS_WEBHOOK_CALENDARS",
		} {
			ef.delete(key)
		}
	}

	for i, c := range s.Calendars {
		writeCalendar(calendar_keys(i+1), c)
	}

	for i, w := range s.Webhooks {
		if i == 0 {
			writeWebhook(
				"OUTLOOK_ALERTS_WEBHOOK_URL",
				"OUTLOOK_ALERTS_WEBHOOK_FORMAT",
				"OUTLOOK_ALERTS_WEBHOOK_HEADERS",
				"OUTLOOK_ALERTS_WEBHOOK_CALENDARS",
				w,
			)
		} else {
			p := fmt.Sprintf("OUTLOOK_ALERTS_WEBHOOK_%d_", i+1)
			writeWebhook(p+"URL", p+"FORMAT", p+"HEADERS", p+"CALENDARS", w)
		}
	}

	setOrDelete("OUTLOOK_ALERTS_TIMEZONE", s.Timezone)
	ef.set("OUTLOOK_ALERTS_CHECK_INTERVAL", strconv.Itoa(s.CheckIntervalSeconds))
	ef.set("OUTLOOK_ALERTS_LATE_WINDOW_MINUTES", strconv.Itoa(s.LateWindowMinutes))
	ef.set("OUTLOOK_ALERTS_DESKTOP_NOTIFICATIONS", formatBool(s.DesktopNotifications))
	ef.set("OUTLOOK_ALERTS_START_AT_LOGIN", formatBool(s.StartAtLogin))
	ef.set("OUTLOOK_ALERTS_DAILY_AGENDA", formatBool(s.DailyAgendaEnabled))
	setOrDelete("OUTLOOK_ALERTS_DAILY_AGENDA_TIME", s.DailyAgendaTime)
	change_window := ""
	if s.ChangeWindowHours > 0 && s.ChangeWindowHours != DefaultChangeWindowHours {
		change_window = strconv.Itoa(s.ChangeWindowHours)
	}
	setOrDelete("OUTLOOK_ALERTS_CHANGE_WINDOW_HOURS", change_window)
	setOrDelete("OUTLOOK_ALERTS_CHANGE_ALERT_DETAILS", format_optional_bool(s.ChangeAlertDetails))
	// Update checks are on unless turned off, so only "false" is written.
	update_check := ""
	if !s.AutoCheckUpdates {
		update_check = "false"
	}
	setOrDelete("OUTLOOK_ALERTS_UPDATE_CHECK", update_check)
	setOrDelete("OUTLOOK_ALERTS_UPDATE_AUTO_DOWNLOAD", format_optional_bool(s.AutoDownloadUpdates))
	// Installing updates on its own is on unless turned off, like checks.
	auto_install := ""
	if !s.AutoInstallUpdates {
		auto_install = "false"
	}
	setOrDelete("OUTLOOK_ALERTS_UPDATE_AUTO_INSTALL", auto_install)
	setOrDelete("OUTLOOK_ALERTS_REOPEN_IF_CLOSED", format_optional_bool(s.ReopenIfClosed))
}

// ---- parse helpers ----

func parseBool(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "true" || v == "1" || v == "yes"
}

func formatBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// format_optional_bool writes only true, so options most people never touch
// do not add a line to every calendar.
func format_optional_bool(b bool) string {
	if b {
		return "true"
	}
	return ""
}

// parseIntList reads a comma-separated list of whole numbers. Entries that
// are not numbers (a typo in a hand-edited file, such as "5,1o") are dropped
// and logged with the key they came from; empty entries are skipped quietly.
func parseIntList(key, v string) []int {
	var out []int
	for _, part := range strings.Split(v, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			log.Printf("config: %s: ignoring %q, not a whole number", key, part)
			continue
		}
		out = append(out, n)
	}
	return out
}

func formatIntList(list []int) string {
	parts := make([]string, len(list))
	for i, n := range list {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ",")
}

func parseFormat(v string) WebhookFormat {
	switch WebhookFormat(strings.ToLower(strings.TrimSpace(v))) {
	case FormatDiscord:
		return FormatDiscord
	case FormatSlack:
		return FormatSlack
	case FormatNtfy:
		return FormatNtfy
	case FormatApprise:
		return FormatApprise
	default:
		return FormatJSON
	}
}

// parseHeaders parses "Header-Name: value, Header-Name2: value2".
// A comma or backslash inside a name or value is escaped as `\,` or `\\`
// (see formatHeaders). Any other backslash is kept as written, so files
// saved before the escaping was introduced load unchanged.
func parseHeaders(v string) map[string]string {
	if v == "" {
		return nil
	}
	out := map[string]string{}
	for _, part := range splitHeaders(v) {
		idx := strings.IndexByte(part, ':')
		if idx < 0 {
			continue
		}
		k := strings.TrimSpace(part[:idx])
		val := strings.TrimSpace(part[idx+1:])
		if k != "" {
			out[k] = val
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// splitHeaders splits v at unescaped commas and removes the `\,` and
// `\\` escapes from each part.
func splitHeaders(v string) []string {
	var parts []string
	var cur strings.Builder
	for i := 0; i < len(v); i++ {
		c := v[i]
		switch {
		case c == '\\' && i+1 < len(v) && (v[i+1] == ',' || v[i+1] == '\\'):
			cur.WriteByte(v[i+1])
			i++
		case c == ',':
			parts = append(parts, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	return append(parts, cur.String())
}

var headerEscaper = strings.NewReplacer(`\`, `\\`, `,`, `\,`)

// formatHeaders writes h on one line as "Name: value, Name2: value2",
// sorted by name. Commas and backslashes in names and values are escaped
// so parseHeaders reads the same map back.
func formatHeaders(h map[string]string) string {
	if len(h) == 0 {
		return ""
	}
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(h))
	for _, k := range keys {
		parts = append(parts, headerEscaper.Replace(k)+": "+headerEscaper.Replace(h[k]))
	}
	return strings.Join(parts, ", ")
}

// env_prefix starts every settings key.
const env_prefix = "OUTLOOK_ALERTS_"

// OverlayEnviron copies the OUTLOOK_ALERTS_* entries of environ ("KEY=value"
// strings, as from os.Environ) into ef, so process environment variables win
// over the file. Other variables are ignored.
func OverlayEnviron(ef *EnvFile, environ []string) {
	for _, kv := range environ {
		key, value, ok := strings.Cut(kv, "=")
		if !ok || !strings.HasPrefix(key, env_prefix) {
			continue
		}
		ef.set(key, value)
	}
}

// SettingsFromEnvFile builds Settings from the values in ef.
func SettingsFromEnvFile(ef *EnvFile) Settings {
	return settingsFromEnv(ef)
}
