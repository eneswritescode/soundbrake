#!/usr/bin/env bash
# ─────────────────────────────────────────────────────────────────────────────
# SoundBrake — macOS .app bundle + .dmg packager
#
# Requirements:
#   • Go 1.21+
#   • create-dmg  →  brew install create-dmg
#
# Usage:
#   chmod +x setup/macos/build.sh
#   ./setup/macos/build.sh
#
# Output: setup/macos/SoundBrake-1.0.0.dmg
# ─────────────────────────────────────────────────────────────────────────────
set -euo pipefail

APP_NAME="SoundBrake"
BUNDLE_ID="com.soundbrake.xyz"
VERSION="1.0.0"
BINARY="soundbrake"
ICON="assets/icon.icns"   # see icon conversion steps at the bottom of this script

APP_DIR="setup/macos/${APP_NAME}.app"
CONTENTS="${APP_DIR}/Contents"
MACOS_DIR="${CONTENTS}/MacOS"
RESOURCES_DIR="${CONTENTS}/Resources"

echo "==> Compiling (darwin/amd64 + arm64 universal binary)…"
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "${BINARY}-amd64" .
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o "${BINARY}-arm64" .
lipo -create -output "${BINARY}" "${BINARY}-amd64" "${BINARY}-arm64"
rm -f "${BINARY}-amd64" "${BINARY}-arm64"

echo "==> Building .app bundle…"
rm -rf "${APP_DIR}"
mkdir -p "${MACOS_DIR}" "${RESOURCES_DIR}"

# Copy executable
cp "${BINARY}" "${MACOS_DIR}/${APP_NAME}"
chmod +x "${MACOS_DIR}/${APP_NAME}"

# Copy icon if available
if [ -f "${ICON}" ]; then
    cp "${ICON}" "${RESOURCES_DIR}/${APP_NAME}.icns"
fi

# Generate Info.plist
cat > "${CONTENTS}/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
  "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleIdentifier</key>      <string>${BUNDLE_ID}</string>
  <key>CFBundleName</key>            <string>${APP_NAME}</string>
  <key>CFBundleDisplayName</key>     <string>${APP_NAME}</string>
  <key>CFBundleExecutable</key>      <string>${APP_NAME}</string>
  <key>CFBundleIconFile</key>        <string>${APP_NAME}.icns</string>
  <key>CFBundleVersion</key>         <string>${VERSION}</string>
  <key>CFBundleShortVersionString</key><string>${VERSION}</string>
  <key>CFBundlePackageType</key>     <string>APPL</string>
  <key>LSUIElement</key>             <true/>   <!-- background app: hidden from Dock -->
  <key>NSHighResolutionCapable</key> <true/>
  <key>NSMicrophoneUsageDescription</key><string>Required for volume level monitoring.</string>
</dict>
</plist>
PLIST

echo "==> Code signing (requires a Developer ID certificate)…"
SIGNING_ID="${SIGNING_ID:-}"
if [ -n "${SIGNING_ID}" ]; then
    codesign --deep --force --options runtime \
             --sign "${SIGNING_ID}" \
             --entitlements setup/macos/entitlements.plist \
             "${APP_DIR}"
    echo "✅ Signed: ${SIGNING_ID}"
else
    echo "⚠️  SIGNING_ID is empty — skipping code signing. Required for distribution."
fi

echo "==> Building DMG…"
create-dmg \
  --volname "${APP_NAME}" \
  --window-pos 200 120 \
  --window-size 600 400 \
  --icon-size 100 \
  --icon "${APP_NAME}.app" 175 190 \
  --hide-extension "${APP_NAME}.app" \
  --app-drop-link 425 190 \
  --no-internet-enable \
  "setup/macos/${APP_NAME}-${VERSION}.dmg" \
  "${APP_DIR}"

echo "✅ Done: setup/macos/${APP_NAME}-${VERSION}.dmg"

# ─────────────────────────────────────────────────────────────────────────────
# ICON CONVERSION (creating assets/icon.icns)
# ─────────────────────────────────────────────────────────────────────────────
# # 1. Assuming assets/icon-1024.png is ready:
# mkdir -p assets/icon.iconset
# for size in 16 32 64 128 256 512; do
#   sips -z $size $size assets/icon-1024.png --out "assets/icon.iconset/icon_${size}x${size}.png"
#   sips -z $((size*2)) $((size*2)) assets/icon-1024.png \
#        --out "assets/icon.iconset/icon_${size}x${size}@2x.png"
# done
# iconutil -c icns assets/icon.iconset -o assets/icon.icns
