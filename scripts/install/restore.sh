#!/usr/bin/env bash
# AquaPanel restore script
set -euo pipefail
ARCHIVE="${1:?usage: restore.sh <backup.tar.gz>}"
DATA_DIR="${AQUAPANEL_DATA:-/var/lib/aquapanel}"

if [ ! -f "$ARCHIVE" ]; then echo "File not found: $ARCHIVE"; exit 1; fi
if [ "$(id -u)" -ne 0 ]; then echo "Run as root"; exit 1; fi

echo "Stopping AquaPanel…"
systemctl stop aquapanel 2>/dev/null || true

echo "Backing up current data to ${DATA_DIR}.pre-restore…"
[ -d "$DATA_DIR" ] && mv "$DATA_DIR" "${DATA_DIR}.pre-restore"

echo "Restoring $ARCHIVE → $DATA_DIR"
tar -xzf "$ARCHIVE" -C "$(dirname "$DATA_DIR")"

echo "Setting permissions…"
chown -R aquapanel:aquapanel "$DATA_DIR" 2>/dev/null || true

echo "Starting AquaPanel…"
systemctl start aquapanel
echo "Restore complete."
