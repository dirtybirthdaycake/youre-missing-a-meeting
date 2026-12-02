//go:build darwin && cgo

package placement

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

// ymm_place_near_pointer moves the window under the menu bar (or above the
// Dock) next to the pointer. Cocoa's origin is the bottom-left of the main
// screen, so "top" is the larger y.
static void ymm_place_near_pointer(void *handle) {
	NSWindow *win = (NSWindow *)handle;
	NSPoint m = [NSEvent mouseLocation];
	NSScreen *screen = [NSScreen mainScreen];
	for (NSScreen *s in [NSScreen screens]) {
		if (NSMouseInRect(m, [s frame], NO)) {
			screen = s;
			break;
		}
	}
	NSRect vis = [screen visibleFrame];
	NSRect f = [win frame];
	CGFloat margin = 8;
	CGFloat x = m.x - f.size.width / 2;
	if (x > NSMaxX(vis) - f.size.width - margin) x = NSMaxX(vis) - f.size.width - margin;
	if (x < NSMinX(vis) + margin) x = NSMinX(vis) + margin;
	CGFloat top = NSMaxY(vis) - margin;
	if (m.y < NSMidY([screen frame])) {
		top = NSMinY(vis) + margin + f.size.height;
	}
	[win setHasShadow:YES];
	[win setFrameTopLeftPoint:NSMakePoint(x, top)];
}
*/
import "C"

import (
	"unsafe"

	"fyne.io/fyne/v2/driver"
)

func place_native(ctx any) {
	mc, ok := ctx.(driver.MacWindowContext)
	if !ok || mc.NSWindow == 0 {
		return
	}
	C.ymm_place_near_pointer(unsafe.Pointer(mc.NSWindow))
}
