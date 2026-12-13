#!/usr/bin/env bash
# AquaPanel uninstaller
set -euo pipefail
if [ "$(id -u)" -ne 0 ]; then echo "Run as root"; exit 1; fi

read -rp "This will stop AquaPanel and DELETE all data. Type YES to continue: " ans
[ "$ans" = "YES" ] || { echo "Aborted."; exit 1; }

systemctl stop aquapanel 2>/dev/null || true
systemctl disable aquapanel 2>/dev/null || true
rm -f /etc/systemd/system/aquapanel.service
systemctl daemon-reload

read -rp "Also remove /var/lib/aquapanel data and /usr/local/bin/aquapanel binary? (yes/no): " rm2
if [ "$rm2" = "yes" ]; then
  rm -rf /var/lib/aquapanel /etc/aquapanel /var/log/aquapanel
  rm -f /usr/local/bin/aquapanel /usr/local/bin/aquapanel-cli
  echo "AquaPanel fully removed."
else
  echo "Binaries and data retained."
fi

read -rp "Also remove Xray-core? (yes/no): " rmx
if [ "$rmx" = "yes" ]; then
  bash -c "$(curl -fsSL https://github.com/XTLS/Xray-install/raw/main/install-release.sh)" @ remove 2>/dev/null || true
fi

echo "Done."
