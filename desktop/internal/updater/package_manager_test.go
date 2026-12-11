package updater

import (
	"path/filepath"
	"testing"
)

func TestDetectPackageManager(t *testing.T) {
	no_env := func(string) string { return "" }
	no_dirs := func(string) bool { return false }
	scoop := PackageManager{Name: "Scoop", Command: "scoop update youre-missing-a-meeting"}
	brew := PackageManager{Name: "Homebrew", Command: "brew upgrade --cask youre-missing-a-meeting"}

	tests := []struct {
		name   string
		goos   string
		exe    string
		env    map[string]string
		dirs   []string
		want   PackageManager
		wanted bool
	}{
		{name: "scoop default root", goos: "windows",
			exe: `C:\Users\me\scoop\apps\youre-missing-a-meeting\current\ymm.exe`, want: scoop, wanted: true},
		{name: "scoop version folder, other case", goos: "windows",
			exe: `C:\Users\me\Scoop\Apps\Youre-Missing-A-Meeting\1.2.3\ymm.exe`, want: scoop, wanted: true},
		{name: "scoop custom root", goos: "windows",
			exe: `D:\tools\apps\youre-missing-a-meeting\current\ymm.exe`,
			env: map[string]string{"SCOOP": `D:\tools\`}, want: scoop, wanted: true},
		{name: "scoop global root", goos: "windows",
			exe: `C:\ProgramData\shared\apps\youre-missing-a-meeting\current\ymm.exe`,
			env: map[string]string{"SCOOP_GLOBAL": `C:\ProgramData\shared`}, want: scoop, wanted: true},
		{name: "installer in Program Files", goos: "windows",
			exe: `C:\Program Files\YoureMissingAMeeting\ymm.exe`},
		{name: "another app in scoop", goos: "windows",
			exe: `C:\Users\me\scoop\apps\other\current\ymm.exe`},
		{name: "unzipped by hand", goos: "windows",
			exe: `C:\Users\me\Downloads\ymm_1.2.3_windows_amd64\ymm.exe`},
		{name: "homebrew on Apple silicon", goos: "darwin",
			exe:  "/Applications/YoureMissingAMeeting.app/Contents/MacOS/ymm",
			dirs: []string{"/opt/homebrew/Caskroom/youre-missing-a-meeting"}, want: brew, wanted: true},
		{name: "homebrew on Intel", goos: "darwin",
			exe:  "/Applications/YoureMissingAMeeting.app/Contents/MacOS/ymm",
			dirs: []string{"/usr/local/Caskroom/youre-missing-a-meeting"}, want: brew, wanted: true},
		{name: "homebrew custom prefix", goos: "darwin",
			exe:  "/Applications/YoureMissingAMeeting.app/Contents/MacOS/ymm",
			env:  map[string]string{"HOMEBREW_PREFIX": "/Users/me/brew"},
			dirs: []string{"/Users/me/brew/Caskroom/youre-missing-a-meeting"}, want: brew, wanted: true},
		{name: "homebrew without the cask", goos: "darwin",
			exe:  "/Applications/YoureMissingAMeeting.app/Contents/MacOS/ymm",
			dirs: []string{"/opt/homebrew/Caskroom/other"}},
		{name: "linux", goos: "linux", exe: "/usr/local/bin/ymm",
			dirs: []string{"/opt/homebrew/Caskroom/youre-missing-a-meeting"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := no_env
			if tt.env != nil {
				getenv = func(k string) string { return tt.env[k] }
			}
			is_dir := no_dirs
			if tt.dirs != nil {
				is_dir = func(p string) bool {
					for _, d := range tt.dirs {
						if filepath.Clean(p) == filepath.Clean(d) {
							return true
						}
					}
					return false
				}
			}
			got, ok := detect_package_manager(tt.goos, tt.exe, getenv, is_dir)
			if ok != tt.wanted || got != tt.want {
				t.Errorf("got %+v, %v; want %+v, %v", got, ok, tt.want, tt.wanted)
			}
		})
	}
}

func TestInstalledBy_TestBinary(t *testing.T) {
	// The test binary is not in a Scoop folder, and on Linux nothing is detected.
	if pm, ok := installed_by("linux"); ok {
		t.Errorf("installed_by(linux) = %+v", pm)
	}
	if pm, ok := installed_by("windows"); ok {
		t.Errorf("installed_by(windows) = %+v for %s", pm, "the test binary")
	}
}

func TestDirExists(t *testing.T) {
	dir := t.TempDir()
	if !dir_exists(dir) {
		t.Error("a folder should exist")
	}
	if dir_exists(filepath.Join(dir, "missing")) {
		t.Error("a missing folder should not")
	}
}
