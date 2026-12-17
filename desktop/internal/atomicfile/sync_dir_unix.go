//go:build !windows

package atomicfile

import "os"

// sync_dir flushes the directory entry that a rename changed. The new
// contents are already in place, so a failure is not reported: the write
// happened, it is only less certain to survive a power cut.
func sync_dir(dir string) {
	d, err := os.Open(dir)
	if err != nil {
		return
	}
	_ = d.Sync()
	_ = d.Close()
}
