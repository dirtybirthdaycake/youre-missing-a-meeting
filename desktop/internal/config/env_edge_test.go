package config

import (
	"os"
	"strings"
	"testing"
)

// A UTF-8 byte order mark, as PowerShell 5.1 writes with -Encoding UTF8,
// must not turn the first key unreadable (#209): a saved settings file would
// otherwise load with no first calendar.
func TestParseEnvFile_StripsByteOrderMark(t *testing.T) {
	// Two marks: a file re-saved by such a tool (found by fuzzing, where the
	// first key kept one mark and lost it on the next save).
	for _, bom := range []string{"\xEF\xBB\xBF", "\xEF\xBB\xBF\xEF\xBB\xBF"} {
		body := bom + "OUTLOOK_ALERTS_CALENDAR_URL=https://example.com/cal.ics\n"
		ef, s, err := LoadSettingsFromReader(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if len(s.Calendars) != 1 || s.Calendars[0].URL != "https://example.com/cal.ics" {
			t.Errorf("calendars = %+v, want the first key readable past %d byte(s) of marks", s.Calendars, len(bom))
		}
		if ef.get("OUTLOOK_ALERTS_CALENDAR_URL") != "https://example.com/cal.ics" {
			t.Errorf("get = %q", ef.get("OUTLOOK_ALERTS_CALENDAR_URL"))
		}
	}
}

// A value with an embedded newline used to write extra keys into the file;
// CR and LF are now replaced with spaces so the file stays one key per line
// (#209). This is reachable from imported or programmatic input.
func TestSet_StripsNewlinesFromValues(t *testing.T) {
	ef := NewEnvFile()
	ef.set("OUTLOOK_ALERTS_CALENDAR_NAME", "Board\nmeeting\r\nnotes")
	ef.set("OUTLOOK_ALERTS_CALENDAR_URL", "https://example.com/cal.ics")

	var b strings.Builder
	if err := ef.write_to(&b); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("two values produced %d lines: %q", len(lines), b.String())
	}
	ef2, s, err := LoadSettingsFromReader(strings.NewReader(b.String()))
	if err != nil {
		t.Fatalf("re-parse: %v", err)
	}
	if got := ef2.get("OUTLOOK_ALERTS_CALENDAR_NAME"); got != "Board meeting notes" {
		t.Errorf("value = %q, want the line breaks replaced with one space", got)
	}
	if s.Calendars[0].Name != "Board meeting notes" {
		t.Errorf("settings name = %q", s.Calendars[0].Name)
	}
}

// The parser takes lines up to 1 MB, which is what the start-up error
// message has always claimed (#209).
func TestParseEnvFile_AcceptsLineUpToTheStatedLimit(t *testing.T) {
	value := strings.Repeat("x", 64*1024+1) // just over the old 64 KiB limit
	body := "OUTLOOK_ALERTS_CALENDAR_NAME=" + value + "\n"
	ef, _, err := LoadSettingsFromReader(strings.NewReader(body))
	if err != nil {
		t.Fatalf("a %d-byte line must parse: %v", len(value), err)
	}
	if got := ef.get("OUTLOOK_ALERTS_CALENDAR_NAME"); len(got) != len(value) {
		t.Errorf("value length = %d, want %d", len(got), len(value))
	}
}

// Saving replaces the .env atomically and leaves no temp file behind.
func TestSaveSettings_NoTempFilesLeftBehind(t *testing.T) {
	dir := t.TempDir()
	path := dir + string(os.PathSeparator) + env_file_name
	ef, s, err := LoadSettings(path) // missing file: defaults
	if err != nil {
		t.Fatal(err)
	}
	if err = SaveSettings(ef, s, path); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var leftovers []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".env.tmp.") {
			leftovers = append(leftovers, entry.Name())
		}
	}
	if len(leftovers) != 0 {
		t.Errorf("temp files left behind: %v", leftovers)
	}
	if _, err = os.Stat(path); err != nil {
		t.Errorf("settings file missing after save: %v", err)
	}
}

// A .env that is a symlink is saved through the link: the target file is
// replaced and the link itself stays in place (dotfiles-managed settings,
// #209).
func TestSaveSettings_ThroughSymlinkReplacesTarget(t *testing.T) {
	dir := t.TempDir()
	target := dir + string(os.PathSeparator) + "managed-env"
	if err := os.WriteFile(target, []byte("OUTLOOK_ALERTS_CALENDAR_URL=https://old.example/cal.ics\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := dir + string(os.PathSeparator) + env_file_name
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks are not available here: %v", err)
	}

	ef, s, err := LoadSettings(link)
	if err != nil {
		t.Fatal(err)
	}
	s.CheckIntervalSeconds = 90
	if err = SaveSettings(ef, s, link); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("the symlink was replaced by a regular file")
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "OUTLOOK_ALERTS_CHECK_INTERVAL=90") {
		t.Errorf("the symlink target was not updated: %q", data)
	}
}

// A hand-edited .env that sets a key twice loads the last line. Saving used
// to update only the first, so the stale last line won again on the next
// load and the edit made in Settings was lost.
func TestSaveSettings_DuplicateKeyKeepsTheEdit(t *testing.T) {
	path := t.TempDir() + string(os.PathSeparator) + env_file_name
	body := "OUTLOOK_ALERTS_CALENDAR_URL=https://example.com/cal.ics\n" +
		"OUTLOOK_ALERTS_CHECK_INTERVAL=60\n" +
		"# added later by hand\n" +
		"OUTLOOK_ALERTS_CHECK_INTERVAL=120\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	ef, s, err := LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.CheckIntervalSeconds != 120 {
		t.Fatalf("loaded interval = %d, want the last line's 120", s.CheckIntervalSeconds)
	}
	s.CheckIntervalSeconds = 300
	if err = SaveSettings(ef, s, path); err != nil {
		t.Fatal(err)
	}
	_, reloaded, err := LoadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.CheckIntervalSeconds != 300 {
		t.Errorf("interval after save and reload = %d, want 300", reloaded.CheckIntervalSeconds)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# added later by hand") {
		t.Errorf("the comment between the duplicates was lost:\n%s", data)
	}
}
