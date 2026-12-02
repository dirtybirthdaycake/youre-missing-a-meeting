//go:build !windows && !(darwin && cgo) && !(linux && !wayland && cgo)

package placement

// place_native does nothing where windows cannot be positioned (Wayland).
func place_native(any) {}
