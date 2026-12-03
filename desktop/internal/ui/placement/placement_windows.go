//go:build windows

package placement

import (
	"syscall"
	"unsafe"

	"fyne.io/fyne/v2/driver"
)

var (
	user32                = syscall.NewLazyDLL("user32.dll")
	dwmapi                = syscall.NewLazyDLL("dwmapi.dll")
	proc_get_cursor_pos   = user32.NewProc("GetCursorPos")
	proc_monitor_from_pt  = user32.NewProc("MonitorFromPoint")
	proc_get_monitor_info = user32.NewProc("GetMonitorInfoW")
	proc_get_window_rect  = user32.NewProc("GetWindowRect")
	proc_set_window_pos   = user32.NewProc("SetWindowPos")
	proc_dwm_set_attr     = dwmapi.NewProc("DwmSetWindowAttribute")
)

type win_point struct{ x, y int32 }

type win_rect struct{ left, top, right, bottom int32 }

type monitor_info struct {
	size    uint32
	monitor win_rect
	work    win_rect
	flags   uint32
}

const (
	monitor_default_to_nearest = 2
	swp_no_size                = 0x0001
	swp_no_z_order             = 0x0004
	swp_no_activate            = 0x0010
	dwmwa_corner_preference    = 33
	dwmwcp_round               = 2
)

func place_native(ctx any) {
	wc, ok := ctx.(driver.WindowsWindowContext)
	if !ok || wc.HWND == 0 {
		return
	}
	// Windows 11 rounds the corners of this borderless window; older
	// versions reject the attribute, which is harmless.
	if proc_dwm_set_attr.Find() == nil {
		pref := uint32(dwmwcp_round)
		proc_dwm_set_attr.Call(wc.HWND, dwmwa_corner_preference, uintptr(unsafe.Pointer(&pref)), 4)
	}

	var pt win_point
	if r, _, _ := proc_get_cursor_pos.Call(uintptr(unsafe.Pointer(&pt))); r == 0 {
		return
	}
	// MonitorFromPoint takes the POINT by value, packed into one argument.
	packed := uintptr(uint32(pt.x)) | uintptr(uint32(pt.y))<<32
	mon, _, _ := proc_monitor_from_pt.Call(packed, monitor_default_to_nearest)
	if mon == 0 {
		return
	}
	info := monitor_info{size: uint32(unsafe.Sizeof(monitor_info{}))}
	if r, _, _ := proc_get_monitor_info.Call(mon, uintptr(unsafe.Pointer(&info))); r == 0 {
		return
	}
	var wr win_rect
	if r, _, _ := proc_get_window_rect.Call(wc.HWND, uintptr(unsafe.Pointer(&wr))); r == 0 {
		return
	}
	work := rect{int(info.work.left), int(info.work.top), int(info.work.right), int(info.work.bottom)}
	x, y := anchor(int(pt.x), int(pt.y), int(wr.right-wr.left), int(wr.bottom-wr.top), work)
	proc_set_window_pos.Call(wc.HWND, 0, uintptr(x), uintptr(y), 0, 0, swp_no_size|swp_no_z_order|swp_no_activate)
}
