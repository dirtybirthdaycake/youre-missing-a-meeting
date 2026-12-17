package clockfmt

import "testing"

func TestLocaleUses24h(t *testing.T) {
	cases := []struct {
		locale   string
		uses_24h bool
		ok       bool
	}{
		{"en_US.UTF-8", false, true},
		{"en-US", false, true},
		{"en_CA", false, true},
		{"fr_CA.UTF-8", true, true},
		{"fr-CA", true, true},
		{"en_GB.UTF-8", true, true},
		{"de_DE@euro", true, true},
		{"ja_JP", true, true},
		{"ko_KR.UTF-8", false, true},
		{"zh-Hant-TW", false, true},
		{"zh-Hans-CN", true, true},
		{"en_AU", false, true},
		{"en_IN", false, true},
		{"es_MX", false, true},
		{"es_ES", true, true},
		// A macOS region override wins over the locale's region.
		{"en_US@rg=gbzzzz", true, true},
		{"en_GB@rg=uszzzz", false, true},
		{"fr_FR@rg=cazzzz", true, true},
		{"", false, false},
		{"C", false, false},
		{"C.UTF-8", false, false},
		{"POSIX", false, false},
		{"en", false, false},
		{"en_419", false, false},
	}
	for _, c := range cases {
		got, ok := locale_uses_24h(c.locale)
		if got != c.uses_24h || ok != c.ok {
			t.Errorf("locale_uses_24h(%q) = %v, %v; want %v, %v", c.locale, got, ok, c.uses_24h, c.ok)
		}
	}
}

func TestLocaleOrDefault(t *testing.T) {
	if locale_or_default("C") {
		t.Error("a locale with no region falls back to 12-hour")
	}
	if !locale_or_default("de_DE.UTF-8") {
		t.Error("de_DE is 24-hour")
	}
	if locale_or_default("en_US.UTF-8") {
		t.Error("en_US is 12-hour")
	}
}

func TestWindowsFormatUses24h(t *testing.T) {
	cases := map[string]bool{
		"h:mm:ss tt": false,
		"h:mm tt":    false,
		"HH:mm:ss":   true,
		"H:mm":       true,
		"tt hh:mm":   false,
	}
	for format, want := range cases {
		if got := windows_format_uses_24h(format); got != want {
			t.Errorf("windows_format_uses_24h(%q) = %v, want %v", format, got, want)
		}
	}
}

func TestEnvLocale(t *testing.T) {
	env := func(vars map[string]string) func(string) string {
		return func(k string) string { return vars[k] }
	}
	cases := []struct {
		vars map[string]string
		want string
	}{
		{map[string]string{"LC_ALL": "de_DE", "LC_TIME": "en_US", "LANG": "fr_FR"}, "de_DE"},
		{map[string]string{"LC_TIME": "en_US", "LANG": "fr_FR"}, "en_US"},
		{map[string]string{"LANG": "fr_FR"}, "fr_FR"},
		{map[string]string{}, ""},
	}
	for _, c := range cases {
		if got := env_locale(env(c.vars)); got != c.want {
			t.Errorf("env_locale(%v) = %q, want %q", c.vars, got, c.want)
		}
	}
}
