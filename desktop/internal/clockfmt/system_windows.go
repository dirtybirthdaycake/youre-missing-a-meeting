//go:build windows

package clockfmt

import (
	"os"

	"golang.org/x/sys/windows/registry"
)

// detect_system_24h reads the user's time format from Region settings. The
// short time format is what the taskbar clock uses; the long one is a
// fallback for older Windows versions that lack it.
func detect_system_24h() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\International`, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		for _, name := range []string{"sShortTime", "sTimeFormat"} {
			if v, _, err := k.GetStringValue(name); err == nil && v != "" {
				return windows_format_uses_24h(v)
			}
		}
		if v, _, err := k.GetStringValue("LocaleName"); err == nil && v != "" {
			return locale_or_default(v)
		}
	}
	return locale_or_default(env_locale(os.Getenv))
}
