// Package clockfmt formats times of day the way the user chose: 12-hour
// ("3:04 PM") or 24-hour ("15:04"). The choice is process-wide, so the
// popover, notifications, webhook text and change alerts all agree; the app
// sets it from the TimeFormat setting with Apply.
package clockfmt

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

const (
	layout_12h = "3:04 PM"
	layout_24h = "15:04"
)

// use_24h is read from any goroutine (the engine formats notification text
// off the UI goroutine), so it is atomic. The zero value is 12-hour, what
// notifications used before the setting existed.
var use_24h atomic.Bool

// Set24h picks 24-hour times when on is true and 12-hour times otherwise.
func Set24h(on bool) {
	use_24h.Store(on)
}

// Uses24h reports whether times are shown in 24-hour form.
func Uses24h() bool {
	return use_24h.Load()
}

// Layout is the time.Format layout for a time of day.
func Layout() string {
	if Uses24h() {
		return layout_24h
	}
	return layout_12h
}

// Clock formats the time of day of t.
func Clock(t time.Time) string {
	return t.Format(Layout())
}

// Range formats a start and end time, such as "10:00 AM–10:30 AM".
func Range(start, end time.Time) string {
	return Clock(start) + "–" + Clock(end)
}

// system_24h is what the operating system's regional settings say. It is
// read once: on Windows and macOS that is a registry read or a command.
var system_24h = sync.OnceValue(func() bool { return detect_system_24h() })

// Resolve turns a TimeFormat setting into whether to use 24-hour times.
// TimeFormatSystem, and any value Validate would reject, follow the system.
func Resolve(f config.TimeFormat, system func() bool) bool {
	switch f {
	case config.TimeFormat12h:
		return false
	case config.TimeFormat24h:
		return true
	default:
		return system()
	}
}

// Apply sets the process-wide format from a TimeFormat setting.
func Apply(f config.TimeFormat) {
	Set24h(Resolve(f, system_24h))
}
