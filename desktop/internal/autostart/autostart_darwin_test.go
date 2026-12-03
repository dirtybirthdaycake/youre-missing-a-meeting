//go:build darwin

package autostart

import (
	"encoding/xml"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestSet_PlistEscapesSpecialChars(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	exec_path := `/Users/me/Apps/R&D/<ymm> "it's".app/Contents/MacOS/ymm`
	if err := Set(true, exec_path); err != nil {
		t.Fatalf("Set(true) failed: %v", err)
	}
	path := autostart_file_path()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("could not read plist: %v", err)
	}

	// The plist must be well-formed XML and round-trip the exact path.
	var doc struct {
		Strings []string `xml:"dict>array>string"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("plist is not valid XML: %v\n%s", err, data)
	}
	if len(doc.Strings) != 1 || doc.Strings[0] != exec_path {
		t.Errorf("ProgramArguments = %q, want [%q]", doc.Strings, exec_path)
	}

	plutil, err := exec.LookPath("plutil")
	if err != nil {
		t.Skip("plutil not available")
	}
	out, err := exec.Command(plutil, "-lint", path).CombinedOutput()
	if err != nil || !strings.Contains(string(out), "OK") {
		t.Errorf("plutil -lint failed: %v\n%s", err, out)
	}
}
