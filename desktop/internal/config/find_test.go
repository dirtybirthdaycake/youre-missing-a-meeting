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

// readOnlyDir makes dirWritable report dir as read-only for the test.
func readOnlyDir(t *testing.T, dir string) {
	t.Helper()
	orig := dirWritable
	t.Cleanup(func() { dirWritable = orig })
	dirWritable = func(d string) bool {
		if d == dir {
			return false
		}
		return orig(d)
	}
}

func TestWritableEnvFile_WritableDirKeepsFile(t *testing.T) {
	setConfigDir(t, t.TempDir())
	found := filepath.Join(t.TempDir(), envFileName)
	if err := os.WriteFile(found, []byte("A=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := writableEnvFile(found)
	if err != nil {
		t.Fatal(err)
	}
	if got != found {
		t.Errorf("writableEnvFile() = %q, want %q", got, found)
	}
}

func TestWritableEnvFile_ReadOnlyDirCopiesToSettingsDir(t *testing.T) {
	cfg_dir := t.TempDir()
	setConfigDir(t, cfg_dir)
	install_dir := t.TempDir()
	readOnlyDir(t, install_dir)
	found := filepath.Join(install_dir, envFileName)
	if err := os.WriteFile(found, []byte("OUTLOOK_ALERTS_X=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := writableEnvFile(found)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(expectedSettingsDir(cfg_dir), envFileName)
	if got != want {
		t.Fatalf("writableEnvFile() = %q, want %q", got, want)
	}
	data, err := os.ReadFile(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "OUTLOOK_ALERTS_X=1\n" {
		t.Errorf("copy holds %q, want the original contents", data)
	}

	// The copy is usable for saving settings.
	ef, s, err := LoadSettings(got)
	if err != nil {
		t.Fatal(err)
	}
	if err = SaveSettings(ef, s, got); err != nil {
		t.Errorf("SaveSettings on the copy: %v", err)
	}
}

func TestWritableEnvFile_ExistingCopyIsNotOverwritten(t *testing.T) {
	cfg_dir := t.TempDir()
	setConfigDir(t, cfg_dir)
	user_dir := expectedSettingsDir(cfg_dir)
	if err := os.MkdirAll(user_dir, 0o700); err != nil {
		t.Fatal(err)
	}
	user_path := filepath.Join(user_dir, envFileName)
	if err := os.WriteFile(user_path, []byte("A=new\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	install_dir := t.TempDir()
	readOnlyDir(t, install_dir)
	found := filepath.Join(install_dir, envFileName)
	if err := os.WriteFile(found, []byte("A=old\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := writableEnvFile(found)
	if err != nil {
		t.Fatal(err)
	}
	if got != user_path {
		t.Fatalf("writableEnvFile() = %q, want %q", got, user_path)
	}
	data, err := os.ReadFile(user_path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "A=new\n" {
		t.Errorf("existing copy was overwritten: %q", data)
	}
}

func TestIsDirWritable(t *testing.T) {
	dir := t.TempDir()
	if !isDirWritable(dir) {
		t.Errorf("isDirWritable(%q) = false for a temp dir", dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("isDirWritable left %d file(s) behind", len(entries))
	}
	if isDirWritable(filepath.Join(dir, "missing")) {
		t.Error("isDirWritable reported a missing dir as writable")
	}
}

// hasSuffix returns true when s ends with suffix (using path separator).
func hasSuffix(s, suffix string) bool {
	if len(s) < len(suffix) {
		return false
	}
	return s[len(s)-len(suffix):] == suffix
}
