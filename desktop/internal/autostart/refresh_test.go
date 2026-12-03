package autostart

import (
	"errors"
	"testing"
)

const translocated_path = "/private/var/folders/ab/cd1234/T/AppTranslocation/0A1B2C3D-0000-0000-0000-000000000000/d/You're Missing a Meeting.app/Contents/MacOS/ymm"

// fake_entry is an in-memory login entry for refresh.
type fake_entry struct {
	path    string
	present bool
	writes  []string
	err     error
}

func (f *fake_entry) read() (string, bool) { return f.path, f.present }

func (f *fake_entry) write(p string) error {
	f.writes = append(f.writes, p)
	if f.err != nil {
		return f.err
	}
	f.path, f.present = p, true
	return nil
}

func TestRefresh_RewritesMovedPath(t *testing.T) {
	e := &fake_entry{path: "/old/place/ymm", present: true}
	changed, err := refresh("/new/place/ymm", e.read, e.write)
	if err != nil || !changed {
		t.Fatalf("refresh = (%v, %v), want (true, nil)", changed, err)
	}
	if e.path != "/new/place/ymm" || len(e.writes) != 1 {
		t.Errorf("entry = %q after %d writes, want /new/place/ymm after 1", e.path, len(e.writes))
	}
}

func TestRefresh_SamePathDoesNotWrite(t *testing.T) {
	e := &fake_entry{path: "/opt/ymm", present: true}
	changed, err := refresh("/opt/ymm", e.read, e.write)
	if err != nil || changed || len(e.writes) != 0 {
		t.Errorf("refresh = (%v, %v) with %d writes, want (false, nil) and none", changed, err, len(e.writes))
	}
}

func TestRefresh_NoEntryDoesNotCreateOne(t *testing.T) {
	e := &fake_entry{}
	changed, err := refresh("/opt/ymm", e.read, e.write)
	if err != nil || changed || len(e.writes) != 0 {
		t.Errorf("refresh = (%v, %v) with %d writes, want (false, nil) and none", changed, err, len(e.writes))
	}
}

func TestRefresh_SkipsTranslocatedPath(t *testing.T) {
	e := &fake_entry{path: "/Applications/ymm.app/Contents/MacOS/ymm", present: true}
	changed, err := refresh(translocated_path, e.read, e.write)
	if !errors.Is(err, ErrTranslocated) || changed {
		t.Errorf("refresh = (%v, %v), want (false, ErrTranslocated)", changed, err)
	}
	if len(e.writes) != 0 {
		t.Errorf("translocated path was written: %q", e.writes)
	}
}

func TestRefresh_WriteErrorIsReturned(t *testing.T) {
	boom := errors.New("boom")
	e := &fake_entry{path: "/old/ymm", present: true, err: boom}
	changed, err := refresh("/new/ymm", e.read, e.write)
	if !errors.Is(err, boom) || changed {
		t.Errorf("refresh = (%v, %v), want (false, boom)", changed, err)
	}
}

func TestSet_RefusesTranslocatedPath(t *testing.T) {
	if err := Set(true, translocated_path); !errors.Is(err, ErrTranslocated) {
		t.Errorf("Set(true, translocated) = %v, want ErrTranslocated", err)
	}
}

func TestIsTranslocated(t *testing.T) {
	cases := map[string]bool{
		translocated_path: true,
		"/Applications/You're Missing a Meeting.app/Contents/MacOS/ymm": false,
		"/Users/me/Downloads/ymm.app/Contents/MacOS/ymm":                false,
		`C:\Users\me\ymm\ymm.exe`:                                       false,
		"/usr/local/bin/ymm":                                            false,
	}
	for path, want := range cases {
		if got := is_translocated(path); got != want {
			t.Errorf("is_translocated(%q) = %v, want %v", path, got, want)
		}
	}
}
