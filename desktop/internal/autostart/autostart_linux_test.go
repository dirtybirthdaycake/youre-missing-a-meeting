package autostart

import (
	"os"
	"testing"
)

// The Exec line follows both escaping layers of the Desktop Entry spec, so
// a launcher reads back the path that was written: a literal backslash is
// four backslashes, a quoting escape's backslash is two.
func TestDesktopExecEscape_BothLayers(t *testing.T) {
	path := `/a\b"c$d` + "`e%f"
	want := `/a\\\\b\\"c\\$d` + "\\\\`e%%f"
	if got := desktop_exec_escape(path); got != want {
		t.Errorf("desktop_exec_escape(%q) = %q, want %q", path, got, want)
	}
	if got := desktop_exec_unescape(`"` + want + `"`); got != path {
		t.Errorf("desktop_exec_unescape = %q, want %q", got, path)
	}
	// The string layer's other escapes are read too.
	if got := desktop_exec_unescape(`"/my\sapps/ymm"`); got != "/my apps/ymm" {
		t.Errorf(`\s read as %q, want a space`, got)
	}
}

// An entry written before the string layer was added names another path
// when the path has a backslash, so Refresh writes it again.
func TestRefresh_RewritesSingleLayerEntry(t *testing.T) {
	setConfigDir(t, t.TempDir())
	p := `/home/me/back\slash/ymm`
	if err := Set(true, p); err != nil {
		t.Fatal(err)
	}
	old := "[Desktop Entry]\nType=Application\nExec=\"/home/me/back\\\\slash/ymm\"\n"
	if err := os.WriteFile(autostart_file_path(), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	changed, err := Refresh(p)
	if err != nil || !changed {
		t.Fatalf("Refresh = (%v, %v), want (true, nil)", changed, err)
	}
	if got, _ := entry_exec_path(); got != p {
		t.Errorf("entry points at %q, want %q", got, p)
	}
}
