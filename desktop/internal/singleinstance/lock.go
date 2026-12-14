// Package singleinstance stops a second copy of ymm from running alongside
// the first (two copies would each send every reminder).
package singleinstance

import "errors"

// ErrAlreadyRunning is returned by Acquire when another instance holds the lock.
var ErrAlreadyRunning = errors.New("ymm is already running")

// Acquire takes the per-user instance lock. dir is a directory private to the
// user (the app's settings directory) that holds the lock file on Unix; it is
// deliberately not a shared location such as /tmp, where another local user
// could pre-create or hold the file. On Windows dir picks the named mutex:
// the default state directory uses the name the installer checks for, any
// other directory a name of its own. It returns ErrAlreadyRunning if
// another instance holds it; any other error means the lock itself could not
// be set up, which callers should treat as non-fatal. The returned func
// releases the lock.
//
// The lock is an OS object (a named mutex on Windows, flock elsewhere) that
// the kernel drops when the process dies. An earlier version bound a fixed
// localhost TCP port instead, which wrongly reported "already running" on
// machines where that port was reserved or taken by unrelated software.
func Acquire(dir string) (func(), error) {
	return acquire(dir)
}
