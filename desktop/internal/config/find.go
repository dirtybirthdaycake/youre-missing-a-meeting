package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const env_file_name = ".env"
const app_name = "youre-missing-a-meeting"

// FindEnvFile returns the path to the .env file.
// Search order:
//  1. The OS user-settings directory, when it already has a file
//  2. Next to the executable
//  3. Current working directory
//  4. OS user-settings directory (created if necessary)
//
// A file in 2 or 3 is only picked up when it actually looks like a settings
// file for this app (#190): starting ymm in a project directory must not
// load that project's unrelated .env, and must never write feed and webhook
// credentials into it. When the user-settings folder already has a file, it
// wins over anything found elsewhere.
//
// A file found in 2 or 3 whose folder cannot be written to (for example a
// .env next to ymm.exe in Program Files) is copied to the user-settings
// directory once, and that copy is returned so settings can be saved.
func FindEnvFile() (string, error) {
	// 1. The user settings folder wins when it already has a file.
	if dir, err := settings_dir(); err == nil {
		candidate := filepath.Join(dir, env_file_name)
		if _, err = os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}

	// 2. Next to the executable (portable installs)
	if exe, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), env_file_name)
		if looks_like_settings(candidate) {
			return writable_env_file(candidate)
		}
	}

	// 3. Current working directory
	if cwd, err := os.Getwd(); err == nil {
		candidate := filepath.Join(cwd, env_file_name)
		if looks_like_settings(candidate) {
			return writable_env_file(candidate)
		}
	}

	// 4. OS settings dir (create it if needed)
	dir, err := settings_dir()
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, env_file_name), nil
}

// looks_like_settings reports whether the file exists and sets at least one
// OUTLOOK_ALERTS_* key, i.e. whether it is a settings file for this app.
func looks_like_settings(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	ef, err := parse_env_file(f)
	if err != nil {
		return false
	}
	return ef.HasSettings()
}

// dir_writable reports whether files can be created in dir. A variable so
// tests can simulate a read-only folder even when running as root.
var dir_writable = is_dir_writable

// is_dir_writable tries to create and remove a temp file in dir. Saving needs
// exactly that, since settings are written to a temp file and renamed.
func is_dir_writable(dir string) bool {
	f, err := os.CreateTemp(dir, ".ymm-write-test.*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return true
}

// writable_env_file returns found if its folder is writable. Otherwise it
// returns the .env in the user-settings directory, copying found there first
// unless a copy already exists (which then holds the newer settings).
func writable_env_file(found string) (string, error) {
	if dir_writable(filepath.Dir(found)) {
		return found, nil
	}
	dir, err := settings_dir()
	if err != nil {
		return "", err
	}
	user_path := filepath.Join(dir, env_file_name)
	if _, err = os.Stat(user_path); err == nil {
		return user_path, nil
	}
	data, err := os.ReadFile(found)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", found, err)
	}
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	// user_path is the settings directory this program chose, not user input.
	if err = os.WriteFile(user_path, data, 0o600); err != nil { //nolint:gosec // G703: see above
		return "", fmt.Errorf("copy %s to %s: %w", found, user_path, err)
	}
	return user_path, nil
}

func settings_dir() (string, error) {
	return settings_dir_for(runtime.GOOS, os.Getenv, os.UserHomeDir)
}

// settings_dir_for is settings_dir for goos, reading the environment and the
// home directory through getenv and home, so every platform's rule can be
// tested on any platform.
func settings_dir_for(goos string, getenv func(string) string, home func() (string, error)) (string, error) {
	switch goos {
	case "windows":
		base := getenv("APPDATA")
		if base == "" {
			base, _ = home()
		}
		return filepath.Join(base, app_name), nil
	case "darwin":
		h, err := home()
		if err != nil {
			return "", err
		}
		return filepath.Join(h, "Library", "Application Support", app_name), nil
	default:
		cfg := getenv("XDG_CONFIG_HOME")
		if cfg == "" {
			h, err := home()
			if err != nil {
				return "", err
			}
			cfg = filepath.Join(h, ".config")
		}
		return filepath.Join(cfg, app_name), nil
	}
}

// StateDir returns the directory for persistent state (sent-reminder log).
// It is the same as settings_dir.
func StateDir() (string, error) {
	return settings_dir()
}
