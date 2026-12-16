// Package atomicfile replaces a file so that a crash mid-write leaves either
// the old contents or the new, never a truncated file.
package atomicfile

import (
	"fmt"
	"os"
	"path/filepath"
)

// WriteFile writes data to a temp file beside path, flushes it, and renames
// it over path. The directory must exist. When path is a symbolic link (a
// .env kept with someone's dotfiles, say), the file it points at is
// replaced and the link is kept.
func WriteFile(path string, data []byte, perm os.FileMode) error {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp.*")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	name := tmp.Name()
	defer func() {
		tmp.Close()
		os.Remove(name) // no-op once renamed
	}()
	// CreateTemp already makes the file 0600; widen it only if asked. Not
	// every platform supports chmod, so a failure here is not an error.
	if perm != 0o600 {
		_ = tmp.Chmod(perm)
	}
	if _, err = tmp.Write(data); err != nil {
		return fmt.Errorf("write temp: %w", err)
	}
	// Flush before the rename, or a crash right after it could leave the new
	// directory entry pointing at a block that was never written.
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("sync temp: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("close temp: %w", err)
	}
	if err = os.Rename(name, path); err != nil {
		return fmt.Errorf("rename: %w", err)
	}
	// The rename is a change to the directory; until the directory itself
	// reaches the disk, a power cut can bring back the old entry (or, on a
	// first write, no entry at all) even though the new data was synced.
	sync_dir(filepath.Dir(path))
	return nil
}
