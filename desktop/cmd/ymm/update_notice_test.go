package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/updater"
)

func notice_path(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), updater.NoticeFileName)
}

func load_notice(t *testing.T, path string) (updater.Notice, bool) {
	t.Helper()
	n, ok, err := updater.LoadNotice(path)
	if err != nil {
		t.Fatal(err)
	}
	return n, ok
}

func TestReadUpdateNotice_NoFile(t *testing.T) {
	if got := read_update_notice(notice_path(t), "1.0.0"); got != (start_notice{}) {
		t.Errorf("no notice: %+v", got)
	}
}

// The new version announces itself at each start until acknowledged.
func TestReadUpdateNotice_InstallWorked(t *testing.T) {
	path := notice_path(t)
	record_install(path, "1.0.0", "v1.1.0")
	for range 2 {
		got := read_update_notice(path, "1.1.0")
		want := start_notice{
			updated:     "v1.1.0",
			release_url: "https://github.com/dirtybirthdaycake/youre-missing-a-meeting/releases/tag/v1.1.0",
		}
		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}
	acknowledge_notice(path, "v1.1.0")
	if _, ok := load_notice(t, path); ok {
		t.Error("a clicked notice should be gone")
	}
	if got := read_update_notice(path, "1.1.0"); got.updated != "" {
		t.Errorf("acknowledged notice shown again: %+v", got)
	}
}

// The old version came back: the install did not happen, and that release
// must wait for a click from now on.
func TestReadUpdateNotice_InstallFailed(t *testing.T) {
	path := notice_path(t)
	record_install(path, "1.0.0", "v1.1.0")
	for range 2 {
		if got := read_update_notice(path, "1.0.0"); got != (start_notice{failed: "v1.1.0"}) {
			t.Fatalf("got %+v", got)
		}
		n, ok := load_notice(t, path)
		if !ok || !n.Failed {
			t.Fatalf("notice should be kept, marked failed: %+v %v", n, ok)
		}
	}
}

// A notice for this or an older release, from before a manual install, is
// stale and removed.
func TestReadUpdateNotice_StaleIsRemoved(t *testing.T) {
	path := notice_path(t)
	record_install(path, "1.0.0", "v1.1.0")
	if got := read_update_notice(path, "1.2.0"); got != (start_notice{}) {
		t.Errorf("stale notice: %+v", got)
	}
	if _, ok := load_notice(t, path); ok {
		t.Error("stale notice should be removed")
	}
}

func TestReadUpdateNotice_BrokenFileIsRemoved(t *testing.T) {
	path := notice_path(t)
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := read_update_notice(path, "1.0.0"); got != (start_notice{}) {
		t.Errorf("broken notice: %+v", got)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("broken notice should be removed: %v", err)
	}
}

// A click on an old notice must not remove the notice of an install that
// started since.
func TestAcknowledgeNotice_KeepsANewerInstall(t *testing.T) {
	path := notice_path(t)
	record_install(path, "1.1.0", "v1.2.0")
	acknowledge_notice(path, "v1.1.0")
	if n, ok := load_notice(t, path); !ok || n.To != "v1.2.0" {
		t.Errorf("newer notice lost: %+v %v", n, ok)
	}
	// Nothing to acknowledge is fine.
	acknowledge_notice(notice_path(t), "v1.1.0")
}

func TestRecordInstall_LogsAFailedWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", updater.NoticeFileName)
	record_install(path, "1.0.0", "v1.1.0")
	if _, err := os.Stat(path); err == nil {
		t.Error("nothing should be written into a missing folder")
	}
}

func TestTagOf(t *testing.T) {
	for in, want := range map[string]string{"1.2.3": "v1.2.3", "v1.2.3": "v1.2.3", " 1.2.3 ": "v1.2.3"} {
		if got := updater.Tag(in); got != want {
			t.Errorf("updater.Tag(%q) = %q, want %q", in, got, want)
		}
	}
}
