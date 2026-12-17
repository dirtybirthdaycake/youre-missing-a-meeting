//go:build windows

package atomicfile

// sync_dir does nothing on Windows: a directory cannot be opened for
// flushing there, and NTFS journals the rename itself.
func sync_dir(string) {}
