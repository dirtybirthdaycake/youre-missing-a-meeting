//go:build windows

package updater

import "golang.org/x/sys/windows"

// hold_file opens path so that, until release is called, other processes
// can read and run it but not write, rename or delete it, nor rename a
// folder above it: the installer that runs is the file that was checked.
func hold_file(path string) (release func(), err error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return func() { _ = windows.CloseHandle(h) }, nil
}
