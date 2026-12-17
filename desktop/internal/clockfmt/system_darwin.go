//go:build darwin

package clockfmt

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

// read_default reads a global macOS default, or "" when it is not set.
func read_default(key string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/usr/bin/defaults", "read", "-g", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// detect_system_24h follows the "24-hour time" switch in System Settings,
// which macOS stores as AppleICUForce24HourTime (or its 12-hour twin), and
// otherwise the region.
func detect_system_24h() bool {
	// Newer macOS writes the switch both ways, as 1 or 0.
	switch read_default("AppleICUForce24HourTime") {
	case "1":
		return true
	case "0":
		return false
	}
	if read_default("AppleICUForce12HourTime") == "1" {
		return false
	}
	if locale := read_default("AppleLocale"); locale != "" {
		return locale_or_default(locale)
	}
	return locale_or_default(env_locale(os.Getenv))
}
