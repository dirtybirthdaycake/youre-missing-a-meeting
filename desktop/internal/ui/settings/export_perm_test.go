package settings

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"fyne.io/fyne/v2/storage"
)

func TestRestrictToOwner(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits do not control access on Windows")
	}
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil { // undo any umask
		t.Fatal(err)
	}
	if err := restrict_to_owner(storage.NewFileURI(path)); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("exported file mode = %o, want 600", got)
	}

	missing := storage.NewFileURI(filepath.Join(t.TempDir(), "gone", ".env"))
	if err := restrict_to_owner(missing); err == nil {
		t.Error("a chmod failure is reported so nothing is written")
	}
}

func TestRestrictToOwner_NonFileURI(t *testing.T) {
	u, err := storage.ParseURI("content://provider/doc/1")
	if err != nil {
		t.Fatal(err)
	}
	if err := restrict_to_owner(u); err != nil {
		t.Errorf("non-file URIs are left alone: %v", err)
	}
	if err := restrict_to_owner(nil); err != nil {
		t.Errorf("nil URI: %v", err)
	}
}
