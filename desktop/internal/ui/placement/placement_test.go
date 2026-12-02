package placement

import "testing"

func TestAnchor(t *testing.T) {
	screen := rect{0, 0, 1920, 1040} // work area above a 40 px bottom taskbar
	cases := []struct {
		name           string
		px, py         int
		work           rect
		want_x, want_y int
	}{
		{"bottom taskbar, tray at right", 1800, 1060, screen, 1920 - 360 - 8, 1040 - 500 - 8},
		{"bottom taskbar, centered on pointer", 1000, 1060, screen, 1000 - 180, 1040 - 500 - 8},
		{"top menu bar (macOS)", 1700, 10, rect{0, 25, 1440, 900}, 1440 - 360 - 8, 25 + 8},
		{"left taskbar", 20, 600, rect{48, 0, 1920, 1080}, 48 + 8, 600 - 250},
		{"right taskbar", 1900, 300, rect{0, 0, 1872, 1080}, 1872 - 360 - 8, 300 - 250},
		{"pointer inside work area, lower half", 1500, 1000, rect{0, 0, 1920, 1080}, 1500 - 180, 1000 - 500 - 8},
		{"pointer inside work area, upper half", 1500, 12, rect{0, 0, 1920, 1080}, 1500 - 180, 12 + 8},
	}
	for _, c := range cases {
		x, y := anchor(c.px, c.py, 360, 500, c.work)
		if x != c.want_x || y != c.want_y {
			t.Errorf("%s: got (%d,%d), want (%d,%d)", c.name, x, y, c.want_x, c.want_y)
		}
	}
}
