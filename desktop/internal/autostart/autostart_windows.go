//go:build windows

package autostart

import (
	"errors"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const reg_run_key = `Software\Microsoft\Windows\CurrentVersion\Run`
const reg_app_name = "YoureMissingAMeeting"

// reg_legacy_name is the misspelt value name written by releases up to 0.1.0.
const reg_legacy_name = "YoureM issingAMeeting"

// set_entry adds or removes the app from the Windows Run registry key.
func set_entry(enabled bool, exec_path string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, reg_run_key, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	_ = k.DeleteValue(reg_legacy_name)
	if !enabled {
		err = k.DeleteValue(reg_app_name)
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	// The Run key holds a command line, so a path with spaces must be quoted.
	return k.SetStringValue(reg_app_name, `"`+exec_path+`"`)
}

// IsEnabled reports whether the app is registered under the Run key.
func IsEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, reg_run_key, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(reg_app_name)
	return err == nil
}

// entry_exec_path returns the program named under the Run key, and false
// when the app is not registered.
func entry_exec_path() (string, bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, reg_run_key, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(reg_app_name)
	if err != nil {
		return "", false
	}
	return strings.Trim(v, `"`), true
}
