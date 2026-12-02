package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// setConfigDir redirects settingsDir() to a path under dir for the duration of the test.
func setConfigDir(t *testing.T, dir string) {
	t.Helper()
	switch runtime.GOOS {
	case "windows":
		t.Setenv("APPDATA", dir)
	case "darwin":
		t.Setenv("HOME", dir)
	default:
		t.Setenv("XDG_CONFIG_HOME", dir)
	}
}

// expectedSettingsDir returns the path that settingsDir() will return when
// given dir as the platform base directory.
func expectedSettingsDir(dir string) string {
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(dir, "Library", "Application Support", appName)
	default:
		return filepath.Join(dir, appName)
	}
}

func TestFindEnvFile_UsesSettingsDir(t *testing.T) {
	dir := t.TempDir()
	setConfigDir(t, dir)

	got, err := FindEnvFile()
	if err != nil {
		t.Fatal(err)
	}
	expected_suffix := filepath.Join(appName, envFileName)
	if !hasSuffix(got, expected_suffix) {
		t.Errorf("FindEnvFile() = %q, expected suffix %q", got, expected_suffix)
	}
	app_dir := expectedSettingsDir(dir)
	if _, err = os.Stat(app_dir); err != nil {
		t.Errorf("settings dir not created: %v", err)
	}
}

func TestFindEnvFile_FindsExistingFile(t *testing.T) {
	dir := t.TempDir()
	setConfigDir(t, dir)

	app_dir := expectedSettingsDir(dir)
	if err := os.MkdirAll(app_dir, 0o700); err != nil {
		t.Fatal(err)
	}
	env_path := filepath.Join(app_dir, envFileName)
	if err := os.WriteFile(env_path, []byte("# test\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := FindEnvFile()
	if err != nil {
		t.Fatal(err)
	}
	if got != env_path {
		t.Errorf("FindEnvFile() = %q, want %q", got, env_path)
	}
}

func TestStateDir_ReturnsDir(t *testing.T) {
	dir := t.TempDir()
	setConfigDir(t, dir)

	got, err := StateDir()
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Error("StateDir() should return non-empty path")
	}
}

// When XDG_CONFIG_HOME is unset on Linux, settingsDir falls back to HOME/.config/<app>.
func TestSettingsDir_XDGFallback(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("XDG fallback only applies on Linux")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", dir)

	got, err := settingsDir()
	if err != nil {
		t.Fatalf("settingsDir() error: %v", err)
	}
	want := filepath.Join(dir, ".config", appName)
	if got != want {
		t.Errorf("settingsDir() = %q, want %q", got, want)
	}
}

// TestFindEnvFile_FindsFileinCwd tests branch 2: a .env file in the current
// working directory is found before falling back to the settings dir.
func TestFindEnvFile_FindsFileinCwd(t *testing.T) {
	dir := t.TempDir()
	setConfigDir(t, dir)

	// Place a .env file in a separate temp dir and chdir into it.
	cwd_dir := t.TempDir()
	env_path := filepath.Join(cwd_dir, envFileName)
	if err := os.WriteFile(env_path, []byte("# cwd test\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })
	if err = os.Chdir(cwd_dir); err != nil {
		t.Fatal(err)
	}

	got, err := FindEnvFile()
	if err != nil {
		t.Fatal(err)
	}
	// os.Getwd resolves symlinks in the temp dir (macOS: /var → /private/var).
	got_real, err := filepath.EvalSymlinks(got)
	if err != nil {
		t.Fatal(err)
	}
	want_real, err := filepath.EvalSymlinks(env_path)
	if err != nil {
		t.Fatal(err)
	}
	if got_real != want_real {
		t.Errorf("FindEnvFile() = %q, want %q", got, env_path)
	}
}

// hasSuffix returns true when s ends with suffix (using path separator).
func hasSuffix(s, suffix string) bool {
	if len(s) < len(suffix) {
		return false
	}
	return s[len(s)-len(suffix):] == suffix
}
