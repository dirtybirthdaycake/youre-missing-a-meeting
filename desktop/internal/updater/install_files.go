package updater

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ErrNotWritable means the installed app cannot be replaced by the user
// running it (for example a package install under /usr/local/bin).
var ErrNotWritable = errors.New("the installed app can't be replaced from here; install the update from the releases page")

// ErrUnsupported means in-app install is not available for this build.
var ErrUnsupported = errors.New("in-app install isn't available for this build")

// err_unsupported_entry means the archive holds an entry that is neither a
// plain file nor a folder.
var err_unsupported_entry = errors.New("update archive holds a link or special file")

// RelaunchFunc finishes an install once the app has quit and released its
// single-instance lock: it starts the new version or its installer.
type RelaunchFunc func() error

// max_extract_bytes caps the unpacked size of an update archive.
const max_extract_bytes = 1 << 30

// extract_tar_gz unpacks archive into dest, refusing any entry that is not
// a plain file or folder and any entry that would land outside dest.
func extract_tar_gz(archive, dest string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()

	root, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	var written int64
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		// Release archives never name a parent folder, so any ".." is
		// refused outright, before inside checks where the entry lands.
		if strings.Contains(hdr.Name, "..") {
			return fmt.Errorf("update archive entry %q names a parent folder", hdr.Name)
		}
		target, err := inside(root, hdr.Name)
		if err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err = os.MkdirAll(target, 0o755); err != nil { //nolint:gosec // G301: an app bundle is world-readable like any installed app
				return err
			}
		case tar.TypeReg:
			if err = os.MkdirAll(filepath.Dir(target), 0o755); err != nil { //nolint:gosec // G301: as above
				return err
			}
			n, err := write_entry(tr, target, hdr.FileInfo().Mode(), max_extract_bytes-written+1)
			written += n
			if err != nil {
				return err
			}
			if written > max_extract_bytes {
				return errors.New("update archive is too large")
			}
		case tar.TypeXGlobalHeader:
			// tar's own metadata (a PAX global header); it extracts nothing.
		default:
			// Release archives hold only files and folders. A link or a
			// special file is refused, not skipped: checking where a link
			// points as text is not enough, because an entry that follows
			// is written through the link, wherever it leads.
			return fmt.Errorf("%w: %q", err_unsupported_entry, hdr.Name)
		}
	}
}

// write_entry writes the current tar entry, at most limit bytes of it, to
// target: executable when the archive marks it so, else read-write for the
// owner and readable by all. It returns how many bytes it wrote.
func write_entry(r io.Reader, target string, archived fs.FileMode, limit int64) (int64, error) {
	mode := fs.FileMode(0o644)
	if archived&0o111 != 0 {
		mode = 0o755
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return 0, err
	}
	n, copy_err := io.Copy(out, io.LimitReader(r, limit))
	close_err := out.Close()
	if copy_err != nil {
		return n, copy_err
	}
	return n, close_err
}

// inside joins name onto root and fails if the result escapes root.
func inside(root, name string) (string, error) {
	target := filepath.Join(root, filepath.FromSlash(name))
	if target != root && !strings.HasPrefix(target, root+string(filepath.Separator)) {
		return "", fmt.Errorf("update archive entry %q is outside the archive", name)
	}
	return target, nil
}

// replace_binary installs the "ymm" binary from archive over exe. The new
// file is written next to exe and renamed over it, which is atomic and works
// while exe is running.
func replace_binary(archive, exe string) error {
	dir := filepath.Dir(exe)
	stage, err := os.MkdirTemp(dir, ".ymm-update-")
	if err != nil {
		return not_writable(err)
	}
	defer os.RemoveAll(stage)

	if err = extract_tar_gz(archive, stage); err != nil {
		return err
	}
	fresh := filepath.Join(stage, "ymm")
	info, err := os.Stat(fresh)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("update archive has no ymm binary")
	}
	if err = os.Chmod(fresh, 0o755); err != nil { //nolint:gosec // G302: the program must be executable
		return err
	}
	if err = os.Rename(fresh, exe); err != nil {
		return not_writable(err)
	}
	return nil
}

// bundle_of returns the .app bundle that contains exe
// (".../Name.app/Contents/MacOS/ymm"), or "" when exe is not in one.
func bundle_of(exe string) string {
	dir := filepath.Dir(exe)
	for {
		if strings.HasSuffix(dir, ".app") {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// replace_bundle installs the .app bundle from archive in place of bundle.
// The old bundle is moved aside first and put back if the swap fails.
func replace_bundle(archive, bundle string) error {
	parent := filepath.Dir(bundle)
	stage, err := os.MkdirTemp(parent, ".ymm-update-")
	if err != nil {
		return not_writable(err)
	}
	defer os.RemoveAll(stage)

	if err = extract_tar_gz(archive, stage); err != nil {
		return err
	}
	entries, err := os.ReadDir(stage)
	if err != nil {
		return err
	}
	fresh := ""
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), ".app") {
			fresh = filepath.Join(stage, e.Name())
			break
		}
	}
	if fresh == "" {
		return errors.New("update archive has no .app bundle")
	}

	old := filepath.Join(stage, "previous.app")
	if err = os.Rename(bundle, old); err != nil {
		return not_writable(err)
	}
	if err = os.Rename(fresh, bundle); err != nil {
		if restore_err := os.Rename(old, bundle); restore_err != nil {
			return fmt.Errorf("install failed (%w) and the previous app could not be restored: %w", err, restore_err)
		}
		return err
	}
	return nil
}

// not_writable turns the errors a read-only install location produces into
// ErrNotWritable, so the user is told that the app cannot update itself
// here instead of seeing a raw system error (#210).
func not_writable(err error) error {
	if errors.Is(err, fs.ErrPermission) || is_read_only_fs(err) {
		return ErrNotWritable
	}
	return err
}
