// Package logfile provides a size-capped log file for the tray app, which can
// run for weeks between launches.
package logfile

import (
	"os"
	"sync"
)

// Writer appends to a log file and, once the file would pass a size limit,
// moves it to path+".old" (replacing any previous one) and starts a fresh
// file. At most two files exist: path and path+".old".
//
// Write never reports an error: a log sink that fails would make an
// io.MultiWriter skip the writers after it. When the file cannot be
// written, the bytes are dropped and the file is reopened on a later write.
type Writer struct {
	path string
	max  int64

	mu   sync.Mutex
	f    *os.File
	size int64

	// rename is os.Rename; tests replace it to simulate a failed rotation.
	rename func(oldpath, newpath string) error
}

// Open opens (or creates) the log file at path, rotating it once a write
// would take it past max_bytes.
func Open(path string, max_bytes int64) (*Writer, error) {
	w := &Writer{path: path, max: max_bytes, rename: os.Rename}
	if err := w.open(os.O_APPEND); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *Writer) open(mode int) error {
	f, err := os.OpenFile(w.path, os.O_CREATE|os.O_WRONLY|mode, 0o600)
	if err != nil {
		return err
	}
	size := int64(0)
	if info, err := f.Stat(); err == nil {
		size = info.Size()
	}
	w.f, w.size = f, size
	return nil
}

// Write appends p to the log, rotating first if p would take the file past
// the limit. A single write larger than the limit still goes into one file.
func (w *Writer) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f != nil && w.size > 0 && w.size+int64(len(p)) > w.max {
		w.rotate()
	}
	if w.f == nil {
		if err := w.open(os.O_APPEND); err != nil {
			return len(p), nil
		}
	}
	n, err := w.f.Write(p)
	w.size += int64(n)
	if err != nil {
		_ = w.f.Close()
		w.f = nil
	}
	return len(p), nil
}

// rotate moves the current file to path+".old" and opens a new one. If the
// rename fails (for example another process holds the .old file open on
// Windows), the current file is truncated instead so the log stays bounded.
func (w *Writer) rotate() {
	_ = w.f.Close()
	w.f = nil
	mode := os.O_TRUNC
	if err := w.rename(w.path, w.path+".old"); err == nil {
		mode = os.O_APPEND
	}
	_ = w.open(mode)
}

// Close closes the underlying file.
func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil {
		return nil
	}
	err := w.f.Close()
	w.f = nil
	return err
}
