//go:build linux && !wayland && cgo

package placement

/*
#cgo pkg-config: x11
#include <X11/Xlib.h>

// ymm_pointer_and_screen reports the pointer position and the size of the
// screen it is on. Returns 0 on failure.
static int ymm_pointer_and_screen(int *px, int *py, int *sw, int *sh) {
	Display *d = XOpenDisplay(NULL);
	if (!d) return 0;
	Window root = DefaultRootWindow(d), child;
	int wx, wy;
	unsigned int mask;
	int ok = XQueryPointer(d, root, &root, &child, px, py, &wx, &wy, &mask);
	*sw = DisplayWidth(d, DefaultScreen(d));
	*sh = DisplayHeight(d, DefaultScreen(d));
	XCloseDisplay(d);
	return ok;
}

static void ymm_move(unsigned long win, int x, int y) {
	Display *d = XOpenDisplay(NULL);
	if (!d) return;
	XMoveWindow(d, (Window)win, x, y);
	XFlush(d);
	XCloseDisplay(d);
}

static void ymm_size(unsigned long win, int *w, int *h) {
	Display *d = XOpenDisplay(NULL);
	if (!d) return;
	XWindowAttributes attrs;
	if (XGetWindowAttributes(d, (Window)win, &attrs)) {
		*w = attrs.width;
		*h = attrs.height;
	}
	XCloseDisplay(d);
}
*/
import "C"

import "fyne.io/fyne/v2/driver"

// linux_panel is the height assumed for a desktop panel that the work area
// does not report (X11 has no portable per-monitor work area).
const linux_panel = 32

func place_native(ctx any) {
	xc, ok := ctx.(driver.X11WindowContext)
	if !ok || xc.WindowHandle == 0 {
		return
	}
	var px, py, sw, sh C.int
	if C.ymm_pointer_and_screen(&px, &py, &sw, &sh) == 0 {
		return
	}
	var w, h C.int
	C.ymm_size(C.ulong(xc.WindowHandle), &w, &h)
	if w == 0 || h == 0 {
		return
	}
	x, y := anchor(int(px), int(py), int(w), int(h), linux_work_area(int(py), int(sw), int(sh)))
	C.ymm_move(C.ulong(xc.WindowHandle), C.int(x), C.int(y))
}

// linux_work_area guesses the work area of a sw x sh screen from the pointer
// row: a pointer within a panel's height of the top or bottom edge is taken
// to be on a panel there, so the popover sits beside it rather than over it.
func linux_work_area(py, sw, sh int) rect {
	work := rect{0, 0, sw, sh}
	if py >= sh-linux_panel {
		work.bottom = sh - linux_panel
	} else if py < linux_panel {
		work.top = linux_panel
	}
	return work
}
