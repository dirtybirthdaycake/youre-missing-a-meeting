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
