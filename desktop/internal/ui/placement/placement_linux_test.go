//go:build linux && !wayland && cgo

package placement

import (
	"testing"

	"fyne.io/fyne/v2/driver"
)

func TestLinuxWorkArea(t *testing.T) {
	cases := []struct {
		name string
		py   int
		want rect
	}{
		{"bottom panel", 1070, rect{0, 0, 1920, 1080 - linux_panel}},
		{"top panel", 5, rect{0, linux_panel, 1920, 1080}},
		{"middle of the screen", 500, rect{0, 0, 1920, 1080}},
	}
	for _, c := range cases {
		if got := linux_work_area(c.py, 1920, 1080); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

// Contexts that are not an X11 window, or have no window yet, are ignored
// rather than handed to Xlib.
func TestPlaceNative_IgnoresUnusableContext(t *testing.T) {
	place_native(nil)
	place_native("not a window context")
	place_native(driver.X11WindowContext{})
}
