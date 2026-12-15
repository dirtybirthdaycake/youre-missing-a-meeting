package updater

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNotice_SaveLoadClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), NoticeFileName)
	if _, ok, err := LoadNotice(path); ok || err != nil {
		t.Fatalf("missing file: ok=%v err=%v", ok, err)
	}
	want := Notice{From: "0.4.0", To: "v0.5.0", Failed: true}
	if err := SaveNotice(path, want); err != nil {
		t.Fatal(err)
	}
	got, ok, err := LoadNotice(path)
	if err != nil || !ok || got != want {
		t.Fatalf("LoadNotice = %+v, %v, %v; want %+v", got, ok, err, want)
	}
	if err = ClearNotice(path); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("notice still there: %v", err)
	}
	// Clearing twice is fine.
	if err = ClearNotice(path); err != nil {
		t.Errorf("second clear: %v", err)
	}
}

func TestNotice_LoadRejectsBadFiles(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"not json":   "{",
		"no version": `{"from":"0.4.0"}`,
		"too large":  `{"to":"v1.0.0","from":"` + strings.Repeat("x", max_notice_bytes) + `"}`,
	}
	for name, body := range cases {
		path := filepath.Join(dir, strings.ReplaceAll(name, " ", "_"))
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, ok, err := LoadNotice(path); ok || err == nil {
			t.Errorf("%s: ok=%v err=%v, want an error", name, ok, err)
		}
	}
	// A folder in its place cannot be read as a file.
	if _, _, err := LoadNotice(dir); err == nil {
		t.Error("a folder should not load as a notice")
	}
}

func TestNotice_SaveFailsWithoutFolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", NoticeFileName)
	if err := SaveNotice(path, Notice{To: "v1.0.0"}); err == nil {
		t.Error("save into a missing folder should fail")
	}
}

func TestNotice_ClearReportsOtherErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, NoticeFileName)
	// A folder that is not empty cannot be removed like a file.
	if err := os.MkdirAll(filepath.Join(path, "inside"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := ClearNotice(path); err == nil {
		t.Error("ClearNotice should report a removal that failed")
	}
}

func TestNotice_InstalledAndReleaseURL(t *testing.T) {
	n := Notice{From: "0.4.0", To: "v0.5.0"}
	for _, current := range []string{"0.5.0", "v0.5.0", " 0.5.0 "} {
		if !n.Installed(current) {
			t.Errorf("Installed(%q) = false", current)
		}
	}
	for _, current := range []string{"0.4.0", "", "dev"} {
		if n.Installed(current) {
			t.Errorf("Installed(%q) = true", current)
		}
	}
	if (Notice{}).Installed("") {
		t.Error("an empty notice installed nothing")
	}
	want := "https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/tag/v0.5.0"
	if got := n.ReleaseURL(); got != want {
		t.Errorf("ReleaseURL = %q, want %q", got, want)
	}
	if got := (Notice{To: "0.5.0"}).ReleaseURL(); got != want {
		t.Errorf("ReleaseURL without v = %q, want %q", got, want)
	}
}
