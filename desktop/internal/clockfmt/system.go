package clockfmt

import "strings"

// regions_12h are the regions whose usual short time format is 12-hour,
// following CLDR. A region missing here falls to 24-hour, which most of the
// world uses.
var regions_12h = map[string]bool{
	"US": true, "CA": true, "MX": true, "AU": true, "NZ": true, "IN": true,
	"PK": true, "BD": true, "PH": true, "MY": true, "KR": true, "TW": true,
	"HK": true, "EG": true, "SA": true, "AE": true, "JO": true, "KW": true,
	"QA": true, "BH": true, "OM": true, "IQ": true, "SY": true, "LB": true,
	"CO": true, "VE": true, "SV": true, "HN": true, "NI": true, "PR": true,
	"GR": true, "CY": true, "AL": true,
}

// languages_24h_in_12h_regions are languages that keep 24-hour times even in
// a region listed above, as French does in Canada.
var languages_24h_in_12h_regions = map[string]bool{
	"fr": true,
}

// locale_uses_24h reads a POSIX or BCP 47 locale such as "en_US.UTF-8",
// "fr-CA" or "en_US@euro" and reports whether its region usually writes
// times in 24-hour form. ok is false when the locale names no region (empty,
// "C", "POSIX", or a bare language), so the caller can fall back. A macOS
// region override ("en_US@rg=gbzzzz") wins over the locale's own region.
func locale_uses_24h(locale string) (uses_24h bool, ok bool) {
	override := ""
	if _, after, found := strings.Cut(locale, "@rg="); found && len(after) >= 2 {
		override = strings.ToUpper(after[:2])
	}
	if i := strings.IndexAny(locale, ".@"); i >= 0 {
		locale = locale[:i]
	}
	if override != "" {
		language, _, _ := strings.Cut(locale, "_")
		locale = language + "_" + override
	}
	parts := strings.FieldsFunc(locale, func(r rune) bool { return r == '_' || r == '-' })
	if len(parts) < 2 {
		return false, false
	}
	language := strings.ToLower(parts[0])
	// BCP 47 may put a script before the region ("zh-Hant-TW").
	region := strings.ToUpper(parts[len(parts)-1])
	if len(region) != 2 {
		return false, false
	}
	if !regions_12h[region] {
		return true, true
	}
	if languages_24h_in_12h_regions[language] {
		return true, true
	}
	return false, true
}

// windows_format_uses_24h reads a Windows sTimeFormat or sShortTime value,
// such as "h:mm:ss tt" or "HH:mm:ss": an upper-case H is a 24-hour hour.
func windows_format_uses_24h(format string) bool {
	return strings.Contains(format, "H")
}

// env_locale is the locale that decides time formats under POSIX rules:
// LC_ALL, then LC_TIME, then LANG.
func env_locale(getenv func(string) string) string {
	for _, key := range []string{"LC_ALL", "LC_TIME", "LANG"} {
		if v := getenv(key); v != "" {
			return v
		}
	}
	return ""
}

// locale_or_default reports the locale's choice, or 12-hour when it names
// no region: the app's notifications were 12-hour before the setting.
func locale_or_default(locale string) bool {
	uses_24h, ok := locale_uses_24h(locale)
	if !ok {
		return false
	}
	return uses_24h
}
