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

// RelaunchFunc finishes an install once the app has quit and released its
// single-instance lock: it starts the new version or its installer.
type RelaunchFunc func() error

// max_extract_bytes caps the unpacked size of an update archive.
const max_extract_bytes = 1 << 30

// extract_tar_gz unpacks archive into dest, refusing any entry that would
// land outside it.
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
		target, err := inside(root, hdr.Name)
		if err != nil {
			return err
		}
		// inside is lexical: a symlink the archive made earlier could still
		// carry a write out of root, so never write beneath one.
		if err = no_link_between(root, target); err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err = os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err = os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			mode := fs.FileMode(0o644)
			if hdr.FileInfo().Mode()&0o111 != 0 {
				mode = 0o755
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
			if err != nil {
				return err
			}
			n, copy_err := io.Copy(out, io.LimitReader(tr, max_extract_bytes-written+1))
			close_err := out.Close()
			written += n
			if copy_err != nil {
				return copy_err
			}
			if close_err != nil {
				return close_err
			}
			if written > max_extract_bytes {
				return errors.New("update archive is too large")
			}
		case tar.TypeSymlink:
			// Only relative links that stay inside the archive. A leading
			// slash is checked too: Windows does not treat "/etc" as absolute.
			if filepath.IsAbs(hdr.Linkname) || strings.HasPrefix(hdr.Linkname, "/") || strings.HasPrefix(hdr.Linkname, `\`) {
				return fmt.Errorf("update archive has an absolute link %q", hdr.Name)
			}
			if _, err = inside(root, filepath.Join(filepath.Dir(hdr.Name), hdr.Linkname)); err != nil {
				return err
			}
			if err = os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err = os.Symlink(hdr.Linkname, target); err != nil {
				return err
			}
		default:
			// Other entry types (devices, hard links) never appear in a
			// release and are skipped.
		}
	}
}

// inside joins name onto root and fails if the result escapes root.
func inside(root, name string) (string, error) {
	target := filepath.Join(root, filepath.FromSlash(name))
	if target != root && !strings.HasPrefix(target, root+string(filepath.Separator)) {
		return "", fmt.Errorf("update archive entry %q is outside the archive", name)
	}
	return target, nil
}

// no_link_between fails when a directory between root and target's parent
// is a symlink. Missing directories are fine: they are about to be made.
func no_link_between(root, target string) error {
	rel, err := filepath.Rel(root, filepath.Dir(target))
	if err != nil || rel == "." {
		return err
	}
	dir := root
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		dir = filepath.Join(dir, part)
		info, stat_err := os.Lstat(dir)
		if errors.Is(stat_err, fs.ErrNotExist) {
			return nil
		}
		if stat_err != nil {
			return stat_err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("update archive writes through the link %q", part)
		}
	}
	return nil
}

// replace_binary installs the "ymm" binary from archive over exe. The new
// file is written next to exe and renamed over it, which is atomic and works
// while exe is running.
func replace_binary(archive, exe string) error {
	dir := filepath.Dir(exe)
	stage, err := os.MkdirTemp(dir, ".ymm-update-")
	if err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return ErrNotWritable
		}
		return err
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
	if err = os.Chmod(fresh, 0o755); err != nil {
		return err
	}
	if err = os.Rename(fresh, exe); err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return ErrNotWritable
		}
		return err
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
		if errors.Is(err, fs.ErrPermission) {
			return ErrNotWritable
		}
		return err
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
		if errors.Is(err, fs.ErrPermission) {
			return ErrNotWritable
		}
		return err
	}
	if err = os.Rename(fresh, bundle); err != nil {
		if restore_err := os.Rename(old, bundle); restore_err != nil {
			return fmt.Errorf("install failed (%v) and the previous app could not be restored: %w", err, restore_err)
		}
		return err
	}
	return nil
}
