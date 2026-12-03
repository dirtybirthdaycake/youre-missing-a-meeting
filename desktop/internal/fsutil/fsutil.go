// Package fsutil holds small file helpers shared by the packages that keep
// state on disk.
package fsutil

import (
	"os"
	"path/filepath"
)

// WritePrivateFile writes data to path, readable by the owner only, so that
// readers, and a crash part way through, only ever see the old contents or
// the new ones: it writes a temporary file in the same directory (which
// os.CreateTemp makes 0600), syncs it, and renames it over path. Concurrent
// writers to one path must be serialised by the caller, or the last rename
// wins.
func WritePrivateFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	tmp_name := tmp.Name()
	// Removing after a successful rename fails harmlessly.
	defer os.Remove(tmp_name)
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if close_err := tmp.Close(); err == nil {
		err = close_err
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp_name, path)
}
