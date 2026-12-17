package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// setConfigDir redirects settings_dir() to a path under dir for the duration of the test.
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

// expectedSettingsDir returns the path that settings_dir() will return when
// given dir as the platform base directory.
func expectedSettingsDir(dir string) string {
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(dir, "Library", "Application Support", app_name)
	default:
		return filepath.Join(dir, app_name)
	}
}

func TestFindEnvFile_UsesSettingsDir(t *testing.T) {
	dir := t.TempDir()
	setConfigDir(t, dir)

	got, err := FindEnvFile()
	if err != nil {
		t.Fatal(err)
	}
	expected_suffix := filepath.Join(app_name, env_file_name)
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
	env_path := filepath.Join(app_dir, env_file_name)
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

// When XDG_CONFIG_HOME is unset on Linux, settings_dir falls back to HOME/.config/<app>.
func TestSettingsDir_XDGFallback(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("XDG fallback only applies on Linux")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", dir)

	got, err := settings_dir()
	if err != nil {
		t.Fatalf("settings_dir() error: %v", err)
	}
	want := filepath.Join(dir, ".config", app_name)
	if got != want {
		t.Errorf("settings_dir() = %q, want %q", got, want)
	}
}

// TestFindEnvFile_FindsSettingsFileinCwd tests branch 3: a .env in the
// current working directory that looks like a settings file for this app is
// found before falling back to the settings dir.
func TestFindEnvFile_FindsSettingsFileinCwd(t *testing.T) {
	dir := t.TempDir()
	setConfigDir(t, dir)

	// Place a .env file in a separate temp dir and chdir into it.
	cwd_dir := t.TempDir()
	env_path := filepath.Join(cwd_dir, env_file_name)
	if err := os.WriteFile(env_path, []byte("OUTLOOK_ALERTS_CALENDAR_URL=https://example.com/cal.ics\n"), 0o600); err != nil {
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

// A .env in the working directory that is not a settings file for this app
// (a project's own .env) is ignored: the settings dir is used instead, so
// starting ymm in any project directory neither loads foreign settings nor
// writes credentials into the project's file (#190).
func TestFindEnvFile_CwdEnvWithoutSettingsIsIgnored(t *testing.T) {
	dir := t.TempDir()
	setConfigDir(t, dir)

	cwd_dir := t.TempDir()
	foreign := filepath.Join(cwd_dir, env_file_name)
	if err := os.WriteFile(foreign, []byte("# my project\nAPI_KEY=hunter2\n"), 0o600); err != nil {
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
	want := filepath.Join(expectedSettingsDir(dir), env_file_name)
	if got != want {
		t.Errorf("FindEnvFile() = %q, want the settings folder's %q", got, want)
	}
	if data, read_err := os.ReadFile(foreign); read_err != nil || string(data) != "# my project\nAPI_KEY=hunter2\n" {
		t.Errorf("the project .env was touched: %q (%v)", data, read_err)
	}
}

// When the user settings folder already holds a file, it wins over a
// settings-looking .env in the working directory, and saving goes to the
// user folder only (#190's done-when).
func TestFindEnvFile_UserFolderWinsOverCwdEnv(t *testing.T) {
	dir := t.TempDir()
	setConfigDir(t, dir)
	user_dir := expectedSettingsDir(dir)
	if err := os.MkdirAll(user_dir, 0o700); err != nil {
		t.Fatal(err)
	}
	user_path := filepath.Join(user_dir, env_file_name)
	if err := os.WriteFile(user_path, []byte("OUTLOOK_ALERTS_CALENDAR_URL=https://user.example/me.ics\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cwd_dir := t.TempDir()
	foreign := filepath.Join(cwd_dir, env_file_name)
	foreign_content := "OUTLOOK_ALERTS_CALENDAR_URL=https://project.example/cal.ics\n"
	if err := os.WriteFile(foreign, []byte(foreign_content), 0o600); err != nil {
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
	if got != user_path {
		t.Fatalf("FindEnvFile() = %q, want the user folder's %q", got, user_path)
	}

	// Saving writes to the user folder's file and never to the other one.
	ef, s, load_err := LoadSettings(got)
	if load_err != nil {
		t.Fatal(load_err)
	}
	if s.Calendars[0].URL != "https://user.example/me.ics" {
		t.Fatalf("loaded %q, want the user folder's settings", s.Calendars[0].URL)
	}
	if err = SaveSettings(ef, s, got); err != nil {
		t.Fatal(err)
	}
	if data, read_err := os.ReadFile(foreign); read_err != nil || string(data) != foreign_content {
		t.Errorf("the working directory's .env was written to: %q (%v)", data, read_err)
	}
}

// readOnlyDir makes dir_writable report dir as read-only for the test.
func readOnlyDir(t *testing.T, dir string) {
	t.Helper()
	orig := dir_writable
	t.Cleanup(func() { dir_writable = orig })
	dir_writable = func(d string) bool {
		if d == dir {
			return false
		}
		return orig(d)
	}
}

func TestWritableEnvFile_WritableDirKeepsFile(t *testing.T) {
	setConfigDir(t, t.TempDir())
	found := filepath.Join(t.TempDir(), env_file_name)
	if err := os.WriteFile(found, []byte("A=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := writable_env_file(found)
	if err != nil {
		t.Fatal(err)
	}
	if got != found {
		t.Errorf("writable_env_file() = %q, want %q", got, found)
	}
}

func TestWritableEnvFile_ReadOnlyDirCopiesToSettingsDir(t *testing.T) {
	cfg_dir := t.TempDir()
	setConfigDir(t, cfg_dir)
	install_dir := t.TempDir()
	readOnlyDir(t, install_dir)
	found := filepath.Join(install_dir, env_file_name)
	if err := os.WriteFile(found, []byte("OUTLOOK_ALERTS_X=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := writable_env_file(found)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(expectedSettingsDir(cfg_dir), env_file_name)
	if got != want {
		t.Fatalf("writable_env_file() = %q, want %q", got, want)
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
	user_path := filepath.Join(user_dir, env_file_name)
	if err := os.WriteFile(user_path, []byte("A=new\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	install_dir := t.TempDir()
	readOnlyDir(t, install_dir)
	found := filepath.Join(install_dir, env_file_name)
	if err := os.WriteFile(found, []byte("A=old\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := writable_env_file(found)
	if err != nil {
		t.Fatal(err)
	}
	if got != user_path {
		t.Fatalf("writable_env_file() = %q, want %q", got, user_path)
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
	if !is_dir_writable(dir) {
		t.Errorf("is_dir_writable(%q) = false for a temp dir", dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("is_dir_writable left %d file(s) behind", len(entries))
	}
	if is_dir_writable(filepath.Join(dir, "missing")) {
		t.Error("is_dir_writable reported a missing dir as writable")
	}
}

// hasSuffix returns true when s ends with suffix (using path separator).
func hasSuffix(s, suffix string) bool {
	if len(s) < len(suffix) {
		return false
	}
	return s[len(s)-len(suffix):] == suffix
}

// Each platform keeps its settings where its conventions put them, and a
// missing home directory is an error rather than a folder in the working
// directory.
func TestSettingsDirFor(t *testing.T) {
	env := func(vars map[string]string) func(string) string {
		return func(k string) string { return vars[k] }
	}
	home := func() (string, error) { return filepath.Join("h", "me"), nil }
	no_home := func() (string, error) { return "", errors.New("no home") }

	cases := []struct {
		name   string
		goos   string
		vars   map[string]string
		home   func() (string, error)
		want   string
		failed bool
	}{
		{"windows appdata", "windows", map[string]string{"APPDATA": "ad"}, home, filepath.Join("ad", app_name), false},
		{"windows no appdata", "windows", nil, home, filepath.Join("h", "me", app_name), false},
		{"darwin", "darwin", nil, home, filepath.Join("h", "me", "Library", "Application Support", app_name), false},
		{"darwin no home", "darwin", nil, no_home, "", true},
		{"linux xdg", "linux", map[string]string{"XDG_CONFIG_HOME": "x"}, no_home, filepath.Join("x", app_name), false},
		{"linux home", "linux", nil, home, filepath.Join("h", "me", ".config", app_name), false},
		{"linux no home", "freebsd", nil, no_home, "", true},
	}
	for _, c := range cases {
		got, err := settings_dir_for(c.goos, env(c.vars), c.home)
		if c.failed {
			if err == nil {
				t.Errorf("%s: got %q, want an error", c.name, got)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}
