#!/usr/bin/env bash
# =============================================================================
#  SoundBrake  Linux .deb + .rpm packager
#
#  Requirements:
#     Go 1.21+
#     dpkg-deb  (Debian/Ubuntu)   sudo apt install dpkg
#     rpmbuild  (Fedora/RHEL)     sudo dnf install rpm-build
#     fpm (recommended  builds both)  gem install fpm
#
#  Usage:
#    chmod +x setup/linux/package.sh
#    ./setup/linux/package.sh
#
#  Output:
#    setup/linux/soundbrake_1.0.0_amd64.deb
#    setup/linux/soundbrake-1.0.0-1.x86_64.rpm
# =============================================================================

set -euo pipefail

APP="soundbrake"
VERSION="1.0.0"
ARCH="amd64"
MAINTAINER="SoundBrake <info@soundbrake.xyz>"
DESCRIPTION="Hearing Protection monitors system volume and protects your hearing."
URL="https://github.com/eneswritescode/soundbrake"

echo "==> Compiling (linux/amd64)..."
# CGO_ENABLED=1 is required: getlantern/systray uses GTK on Linux.
# Install deps first: sudo apt install gcc libgtk-3-dev libayatana-appindicator3-dev
GOOS=linux GOARCH=amd64 CGO_ENABLED=1 \
  go build -ldflags="-s -w" -o "${APP}" .

#  Create staging directory 
mkdir -p /tmp/soundbrake-pkg/usr/bin
mkdir -p /tmp/soundbrake-pkg/usr/share/applications
mkdir -p /tmp/soundbrake-pkg/usr/share/pixmaps
mkdir -p /tmp/soundbrake-pkg/etc/xdg/autostart

cp "${APP}" /tmp/soundbrake-pkg/usr/bin/

# .desktop entry
cat > /tmp/soundbrake-pkg/usr/share/applications/soundbrake.desktop <<DESK
[Desktop Entry]
Type=Application
Name=SoundBrake
Comment=${DESCRIPTION}
Exec=/usr/bin/soundbrake
Icon=soundbrake
Terminal=false
Categories=Utility;AudioVideo;
Keywords=volume;hearing;protection;
DESK

# Autostart copy
cp /tmp/soundbrake-pkg/usr/share/applications/soundbrake.desktop \
   /tmp/soundbrake-pkg/etc/xdg/autostart/soundbrake.desktop

# Icon (PNG)
if [ -f "assets/icon.png" ]; then
    cp assets/icon.png /tmp/soundbrake-pkg/usr/share/pixmaps/soundbrake.png
fi

#  Package with fpm (DEB + RPM) 
if command -v fpm &>/dev/null; then
    echo "==> Building .deb with fpm..."
    fpm -s dir -t deb \
        -n "${APP}" \
        -v "${VERSION}" \
        -a "${ARCH}" \
        --maintainer "${MAINTAINER}" \
        --description "${DESCRIPTION}" \
        --url "${URL}" \
        --license "MIT" \
        -C /tmp/soundbrake-pkg \
        -p "setup/linux/${APP}_${VERSION}_${ARCH}.deb" \
        .

    echo "==> Building .rpm with fpm..."
    fpm -s dir -t rpm \
        -n "${APP}" \
        -v "${VERSION}" \
        -a "x86_64" \
        --maintainer "${MAINTAINER}" \
        --description "${DESCRIPTION}" \
        --url "${URL}" \
        --license "MIT" \
        -C /tmp/soundbrake-pkg \
        -p "setup/linux/${APP}-${VERSION}-1.x86_64.rpm" \
        .

    echo " .deb and .rpm created."

else
    # fpm not found  fall back to dpkg-deb
    echo "==> fpm not found, building .deb with dpkg-deb..."

    DEB_DIR="/tmp/soundbrake-deb"
    cp -r /tmp/soundbrake-pkg "${DEB_DIR}"
    mkdir -p "${DEB_DIR}/DEBIAN"

    cat > "${DEB_DIR}/DEBIAN/control" <<CTRL
Package: ${APP}
Version: ${VERSION}
Architecture: ${ARCH}
Maintainer: ${MAINTAINER}
Description: ${DESCRIPTION}
Homepage: ${URL}
Section: sound
Priority: optional
CTRL

    # Post-removal cleanup
    cat > "${DEB_DIR}/DEBIAN/postrm" <<POSTRM
#!/bin/sh
update-desktop-database /usr/share/applications || true
POSTRM
    chmod 755 "${DEB_DIR}/DEBIAN/postrm"

    dpkg-deb --build "${DEB_DIR}" \
        "setup/linux/${APP}_${VERSION}_${ARCH}.deb"

    echo " .deb created: setup/linux/${APP}_${VERSION}_${ARCH}.deb"
fi

# Clean up staging area
rm -rf /tmp/soundbrake-pkg /tmp/soundbrake-deb
