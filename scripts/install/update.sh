#!/usr/bin/env bash
# AquaPanel updater — downloads new binary, preserves config & data
set -euo pipefail
VERSION="${1:-latest}"
APP="aquapanel"
INSTALL_DIR="/usr/local/bin"
ARCH="$(uname -m)"
case "$ARCH" in x86_64|amd64) ARCH="amd64";; aarch64|arm64) ARCH="arm64";; *) echo "Unsupported arch"; exit 1;; esac

if [ "$(id -u)" -ne 0 ]; then echo "Run as root"; exit 1; fi

echo "Updating AquaPanel to $VERSION…"
systemctl stop aquapanel 2>/dev/null || true
cp "$INSTALL_DIR/$APP" "$INSTALL_DIR/$APP.bak" 2>/dev/null || true

if [ "$VERSION" = "latest" ]; then
  URL="https://github.com/aquapanel/aquapanel/releases/latest/download/${APP}-linux-${ARCH}"
else
  URL="https://github.com/aquapanel/aquapanel/releases/download/v${VERSION}/${APP}-linux-${ARCH}"
fi
curl -fsSL -o "$INSTALL_DIR/$APP" "$URL" || { echo "Download failed, restoring backup"; mv "$INSTALL_DIR/$APP.bak" "$INSTALL_DIR/$APP"; exit 1; }
chmod +x "$INSTALL_DIR/$APP"
rm -f "$INSTALL_DIR/$APP.bak"
systemctl start aquapanel
sleep 2
systemctl status aquapanel --no-pager | head -5 || true
echo "Update complete."
