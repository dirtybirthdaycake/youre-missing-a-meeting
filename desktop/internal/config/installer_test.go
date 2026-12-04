package config

import (
	"os"
	"strings"
	"testing"
)

// The Windows installer runs elevated, possibly as another account, so it
// must not put settings in $APPDATA (that may be the admin's profile). It
// leaves a migrated .env next to ymm.exe instead, and writableEnvFile copies
// it to the settings folder of the user who runs the app.
func TestInstallerLeavesSettingsCopyToApp(t *testing.T) {
	script, err := os.ReadFile("../../cmd/ymm/installer.nsi")
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range strings.Split(string(script), "\n") {
		code, _, _ := strings.Cut(strings.TrimSpace(line), ";")
		if strings.Contains(strings.ToUpper(code), "$APPDATA") {
			t.Errorf("installer.nsi line %d uses $APPDATA: %s", i+1, line)
		}
	}
	if !strings.Contains(string(script), `CopyFiles /SILENT "$0\.env" "$INSTDIR"`) {
		t.Error(`installer.nsi should copy a legacy .env next to the new ymm.exe`)
	}
}

// The uninstaller removes the .env in the install folder (a migrated copy may
// hold credentials) and then the folder, but only if it is empty: it must not
// delete the folder recursively or touch the per-user settings folder.
func TestUninstallerRemovesInstallFolderEnv(t *testing.T) {
	script, err := os.ReadFile("../../cmd/ymm/installer.nsi")
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(script), `Section "Uninstall"`)
	if !found {
		t.Fatal(`installer.nsi has no Section "Uninstall"`)
	}
	section, _, _ = strings.Cut(section, "SectionEnd")
	var lines []string
	for _, line := range strings.Split(section, "\n") {
		code, _, _ := strings.Cut(strings.TrimSpace(line), ";")
		if code = strings.TrimSpace(code); code != "" {
			lines = append(lines, code)
		}
	}
	index := func(want string) int {
		for i, line := range lines {
			if line == want {
				return i
			}
		}
		t.Errorf("uninstall section is missing %s", want)
		return -1
	}
	env := index(`Delete "$INSTDIR\.env"`)
	dir := index(`RMDir "$INSTDIR"`)
	if env >= 0 && dir >= 0 && env > dir {
		t.Error(`uninstall section should delete the .env before removing $INSTDIR`)
	}
	for _, line := range lines {
		upper := strings.ToUpper(line)
		if strings.HasPrefix(upper, "RMDIR") && strings.Contains(upper, "/R") {
			t.Errorf("uninstall section removes a folder recursively: %s", line)
		}
		if strings.HasPrefix(upper, "DELETE") && strings.Contains(line, "*") {
			t.Errorf("uninstall section deletes by wildcard: %s", line)
		}
	}
}
