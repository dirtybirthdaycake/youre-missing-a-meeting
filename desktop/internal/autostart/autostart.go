// Package autostart registers the app to start at login on each desktop OS.
package autostart

import (
	"errors"
	"strings"
)

// ErrTranslocated is returned instead of writing a macOS App Translocation
// path: that random read-only copy is gone after a reboot, so a login entry
// pointing at it would never start the app.
var ErrTranslocated = errors.New("app is running from a translocated path; move it to Applications to start it at login")

// Set registers (enabled) or removes the app's start-at-login entry.
// exec_path is the program the entry starts.
func Set(enabled bool, exec_path string) error {
	if enabled && is_translocated(exec_path) {
		return ErrTranslocated
	}
	return set_entry(enabled, exec_path)
}

// Refresh repoints an existing start-at-login entry at exec_path when it
// names another program, for example after the app was moved to another
// folder. It does nothing when there is no entry. It reports whether it
// rewrote the entry.
func Refresh(exec_path string) (bool, error) {
	return refresh(exec_path, entry_exec_path, func(p string) error { return Set(true, p) })
}

func refresh(exec_path string, read func() (string, bool), write func(string) error) (bool, error) {
	current, ok := read()
	if !ok || current == exec_path {
		return false, nil
	}
	if is_translocated(exec_path) {
		return false, ErrTranslocated
	}
	if err := write(exec_path); err != nil {
		return false, err
	}
	return true, nil
}

// is_translocated reports whether path lies under a macOS App Translocation
// mount, such as /private/var/folders/xx/yyyy/T/AppTranslocation/<uuid>/d/ymm.app.
func is_translocated(path string) bool {
	return strings.Contains(path, "/AppTranslocation/")
}
