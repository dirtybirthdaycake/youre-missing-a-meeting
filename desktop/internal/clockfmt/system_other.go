//go:build !windows && !darwin

package clockfmt

import "os"

func detect_system_24h() bool {
	return locale_or_default(env_locale(os.Getenv))
}
