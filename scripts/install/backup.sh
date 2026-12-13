#!/usr/bin/env bash
# AquaPanel backup script
set -euo pipefail
DATA_DIR="${AQUAPANEL_DATA:-/var/lib/aquapanel}"
OUT="${1:-/var/lib/aquapanel/backups/manual-$(date +%Y%m%d-%H%M%S).tar.gz}"
mkdir -p "$(dirname "$OUT")"
echo "Backing up $DATA_DIR → $OUT"
tar -czf "$OUT" \
  -C "$(dirname "$DATA_DIR")" "$(basename "$DATA_DIR")" \
  --exclude='*/xray/assets' 2>/dev/null || true
echo "Backup: $OUT ($(du -h "$OUT" | cut -f1))"
echo "SHA256: $(sha256sum "$OUT" | awk '{print $1}')"
