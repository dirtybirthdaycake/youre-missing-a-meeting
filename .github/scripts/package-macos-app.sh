#!/usr/bin/env bash
# Packages desktop/ymm as YoureMissingAMeeting.app, signs it ad hoc and
# archives it for the release. Run from the desktop directory on a macOS
# runner, after the build has produced ./ymm.
#
# usage: package-macos-app.sh <tag> <bundle_version> <arch>
set -euo pipefail

tag="$1"
bundle_version="$2"
arch="$3"
app="YoureMissingAMeeting.app"

rm -rf "$app" AppIcon.iconset
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp ymm "$app/Contents/MacOS/ymm"

# Icon: build an .icns from the 1024 px source (#204).
mkdir AppIcon.iconset
for size in 16 32 128 256 512; do
  sips -z "$size" "$size" Icon.png --out "AppIcon.iconset/icon_${size}x${size}.png" >/dev/null
  double=$((size * 2))
  sips -z "$double" "$double" Icon.png --out "AppIcon.iconset/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns AppIcon.iconset -o "$app/Contents/Resources/AppIcon.icns"
rm -rf AppIcon.iconset

# The bundle id is the app id (app_id in cmd/ymm/startup_error.go) and the
# LaunchAgent label (internal/autostart/autostart_darwin.go) (#210).
# LSMinimumSystemVersion is the oldest macOS the Go toolchain in go.mod runs
# on (13 for Go 1.27), so older systems refuse to open it with a clear
# message instead of a crash at start.
cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleExecutable</key><string>ymm</string>
  <key>CFBundleIdentifier</key><string>com.dirtybirthdaycake.ymm</string>
  <key>CFBundleName</key><string>You're Missing a Meeting</string>
  <key>CFBundleIconFile</key><string>AppIcon</string>
  <key>CFBundleVersion</key><string>${bundle_version}</string>
  <key>CFBundleShortVersionString</key><string>${bundle_version}</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>LSMinimumSystemVersion</key><string>13.0</string>
  <key>LSUIElement</key><true/>
  <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST

# Ad hoc signature (#204). Go signs only arm64 binaries itself, so without
# this the Intel bundle has no signature at all. It is not a Developer ID
# signature and is not notarized: Gatekeeper still asks on first launch.
# Developer ID signing and notarization would remove that prompt, but they
# need an Apple Developer account ($99/yr), so they are deferred.
codesign --force --deep -s - "$app"
codesign --verify --deep --strict "$app"

archive="ymm_${tag}_darwin_${arch}.tar.gz"
tar czf "$archive" "$app"
# The in-app updater verifies the download against this.
shasum -a 256 "$archive" > "$archive.sha256"
