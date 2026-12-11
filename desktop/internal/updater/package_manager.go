package updater

import (
	"os"
	"path/filepath"
	"strings"
)

// PackageManager is the package manager that installed this copy of the
// app. Such a copy is updated by that package manager, not in the app:
// replacing its files would leave the package manager's record of what is
// installed wrong, and on Windows the in-app update would install a second
// copy next to Scoop's.
type PackageManager struct {
	Name    string // "Homebrew", "Scoop"
	Command string // what the user runs to update
}

// package_name is the name of the Homebrew cask and the Scoop manifest
// (.github/scripts/package-manifests.sh).
const package_name = "youre-missing-a-meeting"

// installed_by reports which package manager installed the running app, if
// any.
//
// winget is not detected on purpose: it runs the same NSIS installer as a
// download from the releases page, and the in-app update runs that installer
// too, which updates the version winget reads from Windows' list of
// installed programs. So the in-app update keeps winget in step.
func installed_by(goos string) (PackageManager, bool) {
	exe, err := os.Executable()
	if err != nil {
		return PackageManager{}, false
	}
	if resolved, resolve_err := filepath.EvalSymlinks(exe); resolve_err == nil {
		exe = resolved
	}
	return detect_package_manager(goos, exe, os.Getenv, dir_exists)
}

func dir_exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// detect_package_manager is installed_by with the executable path, the
// environment and the file system passed in, for tests.
func detect_package_manager(goos, exe string, getenv func(string) string, is_dir func(string) bool) (PackageManager, bool) {
	switch goos {
	case "windows":
		// Scoop runs apps from <root>\apps\<name>\current (a junction) or
		// <root>\apps\<name>\<version>. The root is %SCOOP%,
		// %SCOOP_GLOBAL% or, by default, a folder named scoop.
		path := strings.ToLower(strings.ReplaceAll(exe, `\`, "/"))
		app_dir := "/apps/" + package_name + "/"
		roots := []string{"/scoop"}
		for _, v := range []string{"SCOOP", "SCOOP_GLOBAL"} {
			if root := getenv(v); root != "" {
				roots = append(roots, strings.TrimSuffix(strings.ToLower(strings.ReplaceAll(root, `\`, "/")), "/"))
			}
		}
		for _, root := range roots {
			if strings.Contains(path, root+app_dir) {
				return PackageManager{Name: "Scoop", Command: "scoop update " + package_name}, true
			}
		}
	case "darwin":
		// A cask moves the app to /Applications and keeps its record in
		// <prefix>/Caskroom/<cask>. A GUI app does not inherit the shell's
		// HOMEBREW_PREFIX, so the default prefixes are checked as well.
		prefixes := []string{"/opt/homebrew", "/usr/local"}
		if p := getenv("HOMEBREW_PREFIX"); p != "" {
			prefixes = append([]string{p}, prefixes...)
		}
		for _, p := range prefixes {
			if is_dir(filepath.Join(p, "Caskroom", package_name)) {
				return PackageManager{Name: "Homebrew", Command: "brew upgrade --cask " + package_name}, true
			}
		}
	}
	return PackageManager{}, false
}
