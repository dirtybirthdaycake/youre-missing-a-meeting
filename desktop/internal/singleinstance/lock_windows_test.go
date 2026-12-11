//go:build windows

package singleinstance

import (
	"os"
	"strings"
	"testing"
)

// The installer looks for a running copy by this mutex, so the names must
// stay in step.
func TestInstallerUsesInstanceMutex(t *testing.T) {
	script, err := os.ReadFile("../../cmd/ymm/installer.nsi")
	if err != nil {
		t.Fatal(err)
	}
	want := `!define INSTANCE_MUTEX "` + instance_mutex_name + `"`
	if !strings.Contains(string(script), want) {
		t.Errorf("installer.nsi should contain %s", want)
	}
}
