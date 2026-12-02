// Package placement moves the borderless tray popover next to the tray icon.
//
// Fyne has no API to position a window, and no tray icon coordinates, so each
// platform reads the pointer position at the moment of the tray click (which
// is over the icon) and moves the native window there, kept inside the
// monitor's work area. Where that is impossible (Wayland) the window stays
// where the window manager put it.
package placement

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

// margin keeps the popover off the screen edge and the taskbar.
const margin = 8

// rect is a screen rectangle in physical pixels.
type rect struct{ left, top, right, bottom int }

// anchor works out the popover's top-left corner from the pointer position
// and the work area (the monitor minus taskbars and menu bars). The tray is
// on whichever side of the work area the pointer is outside of; when the
// pointer is inside it (a tray tucked into a panel the OS does not reserve),
// the half of the screen it is in decides.
func anchor(px, py, w, h int, work rect) (x, y int) {
	clamp := func(v, lo, hi int) int {
		if hi < lo {
			return lo
		}
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return v
	}
	x = clamp(px-w/2, work.left+margin, work.right-w-margin)
	switch {
	case py >= work.bottom:
		y = work.bottom - h - margin
	case py < work.top:
		y = work.top + margin
	case px < work.left:
		x = work.left + margin
		y = clamp(py-h/2, work.top+margin, work.bottom-h-margin)
	case px >= work.right:
		x = work.right - w - margin
		y = clamp(py-h/2, work.top+margin, work.bottom-h-margin)
	case py > (work.top+work.bottom)/2:
		y = clamp(py-h-margin, work.top+margin, work.bottom-h-margin)
	default:
		y = clamp(py+margin, work.top+margin, work.bottom-h-margin)
	}
	return x, y
}

// NearPointer moves win next to the pointer. Call it on the Fyne goroutine
// after the window has been shown, so its native handle exists.
func NearPointer(win fyne.Window) {
	nw, ok := win.(driver.NativeWindow)
	if !ok {
		return
	}
	nw.RunNative(func(ctx any) {
		place_native(ctx)
	})
}
