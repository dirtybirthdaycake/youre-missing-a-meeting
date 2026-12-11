//go:build unix

package updater

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// A write to a read-only file system is ErrNotWritable too: that is how
// macOS answers for an app that was translocated or run from a disk image
// (#210).
func TestNotWritable_ReadOnlyFileSystem(t *testing.T) {
	if err := not_writable(syscall.EROFS); !errors.Is(err, ErrNotWritable) {
		t.Errorf("EROFS: %v, want ErrNotWritable", err)
	}
	if err := not_writable(fs.ErrPermission); !errors.Is(err, ErrNotWritable) {
		t.Errorf("a permission error: %v, want ErrNotWritable", err)
	}
	plain := errors.New("disk on fire")
	if err := not_writable(plain); err != plain { //nolint:errorlint // the very same error must come back
		t.Errorf("another error: %v, want it unchanged", err)
	}
}

// dir_writable answers the way the install would: a staging folder can be
// created in a writable directory and not in a read-only one, and the
// probe leaves nothing behind.
func TestDirWritable(t *testing.T) {
	base := t.TempDir()
	if err := dir_writable(base); err != nil {
		t.Fatalf("a temp folder is not writable: %v", err)
	}
	if entries, _ := os.ReadDir(base); len(entries) != 0 {
		t.Errorf("the probe left %v behind", entries)
	}

	if os.Getuid() == 0 {
		t.Skip("root ignores directory permissions")
	}

	locked := filepath.Join(base, "locked")
	if err := os.Mkdir(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	if err := dir_writable(locked); !errors.Is(err, ErrNotWritable) {
		t.Errorf("a read-only directory: %v, want ErrNotWritable", err)
	}
}
