//go:build !darwin && !linux && !windows

package autostart

func set_entry(_ bool, _ string) error { return nil }
func IsEnabled() bool                  { return false }
func entry_exec_path() (string, bool)  { return "", false }
func autostart_file_path() string      { return "" }
