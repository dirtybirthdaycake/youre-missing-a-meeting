# Tray left-click and icon position spike

This note covers Fyne `v2.8.3` and the pinned `fyne.io/systray` revision for the tray-popover work.

## Summary

Fyne's desktop tray API supports:

- assigning a native tray menu;
- assigning a splash/decorated window to the tray;
- opening that window from a tray left-tap;
- native right-tap or menu behavior.

It does **not** expose tray-icon screen coordinates. `fyne.io/systray` reports left and right tap callbacks, but it does not provide an icon rectangle or screen position.

Fyne also cannot **move a window or read the pointer**. `fyne.Window` in `v2.8.3` has `CenterOnScreen()` and nothing else for placement. Any pointer-anchored popover therefore needs small native code per OS, reached through `driver.NativeWindow.RunNative` (see [Window positioning](#window-positioning)).

For a custom popover, the safe implementation is:

1. register our own `systray.SetOnTapped` callback before the tray starts, and do not use `SetSystemTrayWindow` (see [Tap wiring](#tap-wiring));
2. on tap, position a borderless Fyne window near the current pointer, clamped to the active monitor/work area, using native code per OS;
3. retain the native menu as the right-tap fallback, never register `SetOnSecondaryTapped`, and add an explicit `Open` item;
4. do not assume exact icon coordinates, especially on Linux shells and Wayland.

The findings below were derived from reading the pinned Fyne and systray sources. They have not yet been confirmed on real tray hosts; see [Verification status](#verification-status).

## Fyne and systray behavior

The repository pins:

- Fyne: `v2.8.3`
- systray: `v1.12.3-0.20260810170012-af4e8e793ec4`

The relevant Fyne API is `desktop.App.SetSystemTrayWindow(fyne.Window)`. It wires left-tap tray behavior to show or toggle a window. Fyne also requires a tray menu for native menu behavior and may leave menu support platform-dependent.

Systray exposes `SetOnTapped(func())` and `SetOnSecondaryTapped(func())` for left and right tap callbacks. It also exposes `TrayOpenedCh` on Linux for menu-open events, but no icon-position API.

### Tap wiring

- `SetSystemTrayWindow` calls `systray.SetOnTapped` internally. An undecorated (splash) window is toggled and a decorated one is shown. There is no hook to reposition the window before it appears, so the popover cannot use it.
- `systray.SetOnTapped` keeps a single callback, so whichever of `SetSystemTrayWindow` and our own call runs last wins. Use only our own call.
- `fyne.io/systray` is currently an indirect dependency. Calling it directly makes it a direct dependency; keep the same pinned revision Fyne uses.
- On every OS, a registered tap callback replaces the native menu for that button. If `SetOnSecondaryTapped` is registered, right-click stops opening the native menu, so the fallback menu disappears. Do not register it.
- On Linux, the StatusNotifierItem `ItemIsMenu` property is computed once, when systray starts, as "no tap callbacks registered". If `SetOnTapped` is registered after Fyne first starts the tray (the first `SetSystemTrayMenu` or `SetSystemTrayIcon` call), `ItemIsMenu` stays `true` and many hosts will open the menu instead of calling `Activate`. Register the callback before the first tray call in `tray.New`.

### Window positioning

Fyne `v2.8.3` gives no portable way to place a window or read the global pointer. The available escape hatch is `driver.NativeWindow.RunNative(func(ctx any))`, which hands over the native handle on the window's thread:

| OS | Context type | Pointer | Work area | Move |
|---|---|---|---|---|
| Windows | `driver.WindowsWindowContext.HWND` | `GetCursorPos` | `MonitorFromPoint` + `GetMonitorInfoW` (`rcWork`) | `SetWindowPos` |
| macOS | `driver.MacWindowContext.NSWindow` | `[NSEvent mouseLocation]` | `NSScreen.visibleFrame` of the screen containing the pointer | `setFrameTopLeftPoint:` |
| Linux X11 | `driver.X11WindowContext.WindowHandle` | `XQueryPointer` | `_NET_WORKAREA` | `XMoveWindow` |
| Linux Wayland | `driver.WaylandWindowContext` | not available | not available | not allowed |

Windows can be done with `golang.org/x/sys/windows` syscalls and no cgo. macOS and X11 need a small cgo file each, behind build tags. The window should be shown first, then moved, because the native handle only exists once the window has been created. Showing it off-screen or with zero opacity until it has been moved avoids a visible jump.

This native code is the bulk of the platform work in the popover task (#27) and should be sized as such.

## Windows

### What works

- A left-tap callback is delivered by the tray window's `WM_LBUTTONUP` handling.
- A right-tap callback is delivered by `WM_RBUTTONUP`.
- The pointer position is available through `GetCursorPos`; the systray implementation already uses the cursor for native menu placement.
- The active monitor work area is available through `MonitorFromPoint` and `GetMonitorInfoW`, excluding the taskbar.
- Fyne can assign a splash window to the tray and left-tap can show or toggle it.

### Icon position

There is no tray-icon coordinate API. At click time, the pointer can be assumed to be over or beside the icon, but it is not an exact icon center or rectangle.

A popover can be anchored by:

- clamping a window beside the cursor to the active monitor work area;
- choosing the bottom edge first for a bottom taskbar;
- choosing top, left, or right when the taskbar occupies another edge;
- preserving a small margin.

### Recommended approach

Use `SetOnTapped` for the custom popover. Use the native cursor and active work area for placement. Keep `Open`, `Settings`, `Pause/Resume`, and `Quit` in a native right-click menu fallback.

## macOS

### What works

- Left-tap is handled on the status-item button.
- Right-tap is handled through the status-item right-click detector.
- AppKit can position an attached menu natively relative to the status item.
- Fyne's `SetSystemTrayWindow` can show a window on left-tap.

### Icon position

Systray exposes no `NSStatusItem` frame or icon coordinates. The status-item button's internal frame is available to native code, but this is behind a private implementation detail and is not exposed through Fyne or systray. The pointer position and menu-bar/Dock geometry can be used for a fallback.

### Recommended approach

Use Fyne/systray left-tap callbacks for opening the popover. Anchor using the pointer and the visible frame of the screen containing it, with preference for the top-right near the menu bar. Include a native `Open` menu item because macOS tray conventions can vary.

## Linux

### What works

- DBus StatusNotifier activates left and right/secondary activation differently depending on the desktop host.
- The host exposes a DBus menu, and menu opening/click events are handled separately.
- Tray left-click support is host-dependent. Some hosts send `Activate`, while others only open the menu or require an explicit menu item.
- `TrayOpenedCh` reports when the root DBus menu is opened.
- X11 applications can query the pointer and move a window, but Wayland generally does not allow independent positioning.

### Icon position

No portable tray-icon coordinate API exists in StatusNotifierItem. A D-Bus client cannot reliably obtain the icon rectangle. On X11, pointer position is usable as a best-effort anchor. On Wayland, leave placement to the window manager or use the default corner.

The StatusNotifierItem spec does pass coordinates to `Activate(x, y)`, and hosts such as KDE Plasma fill them with the click position. The pinned systray discards them (`leftRightNotifierItem.Activate(_, _ int32)`). Using them would need an upstream systray change, for example a `SetOnTappedAt(func(x, y int))` variant. It is not required for the popover, because `XQueryPointer` gives the same information on X11, and on Wayland the window cannot be moved anyway.

### Recommended approach

Use left-tap callbacks where the desktop host sends them. Always add an explicit `Open` item to the native menu. On X11, anchor near the pointer within the work area and respect the panel edge when detectable. On Wayland, use a fixed taskbar-edge/corner fallback and do not promise exact icon alignment.

## Popover recommendation

The popover should use platform fallbacks as follows:

- **Windows:** pointer plus active monitor work area, with taskbar-edge awareness.
- **macOS:** pointer plus the containing screen's visible frame, primarily top-right/menu-bar aware.
- **Linux X11:** pointer plus best-effort panel-edge/work-area handling.
- **Linux Wayland or unknown host:** screen corner nearest the taskbar/panel, or the window-manager default position.

Do not block popover implementation on retrieving an exact tray-icon rectangle. The native `Open` item is required as the fallback and should remain in the menu on every platform.

## Implementation checklist

- Add `fyne.io/systray` as a direct dependency at the revision Fyne pins.
- Register `systray.SetOnTapped` in `tray.New` before the first `SetSystemTrayMenu` or `SetSystemTrayIcon` call.
- Do not call `SetSystemTrayWindow`, and do not register `SetOnSecondaryTapped`.
- Keep `SetSystemTrayMenu` with `Open`, `Settings`, `Pause/Resume`, and `Quit`.
- Create a borderless splash/popover window.
- Hide on focus loss and Escape.
- Position beside the pointer and clamp to the active work area through `RunNative`, with one file per OS behind build tags; fall back to `CenterOnScreen` where positioning is unavailable (Wayland, unknown context).
- Keep the placement maths (pick edge, clamp rectangle to work area) in a pure, OS-independent function so it can be unit tested.
- Avoid any API or interaction that requires tray-icon coordinates.
- Add integration/build coverage for Windows, macOS, and Linux where native APIs differ.

## Verification status

These results come from reading the pinned sources. Each row should be filled in from a manual run before the popover task closes.

| Host | Left-click reaches `SetOnTapped` | Right-click opens native menu | Pointer read | Window moved |
|---|---|---|---|---|
| Windows 11 | expected yes | expected yes | expected yes | expected yes |
| macOS 14/15 | expected yes | expected yes | expected yes | expected yes |
| GNOME + AppIndicator extension (X11) | host-dependent | expected yes | expected yes | expected yes |
| GNOME (Wayland) | host-dependent | expected yes | no | no |
| KDE Plasma (X11) | expected yes | expected yes | expected yes | expected yes |
| KDE Plasma (Wayland) | expected yes | expected yes | no | no |

## References

- Fyne `desktop.App`: `SetSystemTrayWindow` documents left-tap support and right-tap menu behavior.
- Fyne tray implementation (`internal/driver/glfw/driver_desktop.go`): routes left-tap to `systray.SetOnTapped`.
- Fyne `fyne.Window` (`window.go`): only `CenterOnScreen` for placement.
- Fyne `driver.NativeWindow` and window contexts (`driver/native.go`): `RunNative`, `HWND`, `NSWindow`, X11 `WindowHandle`.
- systray Linux (`systray_unix.go`, `systray_notifier_unix.go`): `ItemIsMenu` computed at start; `Activate` coordinates discarded.
- systray: `SetOnTapped`, `SetOnSecondaryTapped`, and `TrayOpenedCh`.
- Windows systray: `WM_LBUTTONUP`, `WM_RBUTTONUP`, `GetCursorPos`, and popup-menu positioning.
- macOS systray: status-item button left/right handlers and native `NSMenu` attachment.
- Linux systray: StatusNotifierItem `Activate`/`ContextMenu`/`SecondaryActivate` and dbusmenu events.
