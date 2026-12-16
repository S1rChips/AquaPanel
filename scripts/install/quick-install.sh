#!/usr/bin/env bash
set -Eeuo pipefail

REPO="https://github.com/S1rChips/AquaPanel.git"
APP="/usr/local/bin/aquapanel"
CONFIG="/etc/aquapanel/aquapanel.conf"
DATA="/var/lib/aquapanel"
LOGS="/var/log/aquapanel"
SERVICE="/etc/systemd/system/aquapanel.service"
SERVICE_USER="aquapanel"
WORK="$(mktemp -d /tmp/aquapanel-install.XXXXXX)"
BACKUP=""
WAS_ACTIVE=0

log(){ printf '\n\033[1;36m[AquaPanel]\033[0m %s\n' "$*"; }
die(){ printf '\n\033[1;31m[ERROR]\033[0m %s\n' "$*" >&2; exit 1; }
cleanup(){ rm -rf "$WORK"; }
trap cleanup EXIT

[ "$(id -u)" -eq 0 ] || die "Run as root: curl ... | sudo bash"
command -v apt-get >/dev/null 2>&1 || die "This quick installer currently supports Ubuntu/Debian only."

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) GOARCH="amd64" ;;
  aarch64|arm64) GOARCH="arm64" ;;
  *) die "Unsupported architecture: $ARCH" ;;
esac

log "Installing only build prerequisites (no Nginx, firewall, ports, or Xray changes)..."
export DEBIAN_FRONTEND=noninteractive
apt-get update -y
apt-get install -y --no-install-recommends ca-certificates curl git build-essential

if ! command -v go >/dev/null 2>&1 || ! go version | grep -Eq 'go1\.(2[3-9]|[3-9][0-9])'; then
  log "Installing Go 1.23.4..."
  GO_TARBALL="go1.23.4.linux-${GOARCH}.tar.gz"
  curl -fsSL "https://go.dev/dl/${GO_TARBALL}" -o "$WORK/$GO_TARBALL"
  rm -rf /usr/local/go
  tar -C /usr/local -xzf "$WORK/$GO_TARBALL"
  export PATH="/usr/local/go/bin:$PATH"
fi

if ! command -v bun >/dev/null 2>&1; then
  log "Installing Bun..."
  export BUN_INSTALL="/usr/local"
  curl -fsSL https://bun.sh/install | bash
  export PATH="/usr/local/bin:$PATH"
fi

command -v go >/dev/null 2>&1 || die "Go installation failed."
command -v bun >/dev/null 2>&1 || die "Bun installation failed."

log "Cloning latest main branch..."
git clone --depth 1 --branch main "$REPO" "$WORK/source"
cd "$WORK/source"
COMMIT="$(git rev-parse --short HEAD)"
VERSION="$(sed -nE 's/^[[:space:]]*version = "([^"]+)".*/\1/p' cmd/aquapanel/main.go | head -n1)"
[ -n "$VERSION" ] || VERSION="1.0.5"
BUILD_DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

log "Building frontend..."
cd web
bun install --frozen-lockfile
bun run build
cd ..

log "Building backend..."
GOMAXPROCS=2 GOFLAGS="-p=2" GOGC=50 \
  go build -trimpath \
  -ldflags="-X main.version=$VERSION -X main.commit=$COMMIT -X main.date=$BUILD_DATE" \
  -o "$WORK/aquapanel" ./cmd/aquapanel
[ -s "$WORK/aquapanel" ] || die "Backend build failed."
chmod 755 "$WORK/aquapanel"

log "Preparing AquaPanel service..."
if ! id "$SERVICE_USER" >/dev/null 2>&1; then
  useradd --system --no-create-home --shell /usr/sbin/nologin "$SERVICE_USER"
fi
DATA_EXISTED=0
[ -d "$DATA" ] && DATA_EXISTED=1
mkdir -p "$(dirname "$APP")" "$DATA/db" "$DATA/xray" "$DATA/xray/assets" "$DATA/backups" "$(dirname "$CONFIG")" "$LOGS"
if [ "$DATA_EXISTED" -eq 0 ]; then
  chown -R "$SERVICE_USER:$SERVICE_USER" "$DATA" "$LOGS"
fi

if [ ! -f "$CONFIG" ]; then
  cat > "$CONFIG" <<EOF
{
  "listen": "0.0.0.0:5432",
  "data_dir": "$DATA",
  "log_file": "$LOGS/aquapanel.log",
  "log_level": "info",
  "xray_binary": "/usr/local/bin/xray",
  "xray_config": "$DATA/xray/config.json",
  "xray_assets": "$DATA/xray/assets",
  "sub_path": "/s",
  "panel_domain": "",
  "tls_enabled": false
}
EOF
  chown root:"$SERVICE_USER" "$CONFIG"
  chmod 640 "$CONFIG"
else
  log "Existing config found — keeping it unchanged."
fi

if systemctl is-active --quiet aquapanel 2>/dev/null; then WAS_ACTIVE=1; fi
if [ -x "$APP" ]; then
  BACKUP="$APP.backup.$(date +%Y%m%d_%H%M%S)"
  cp -a "$APP" "$BACKUP"
fi

if [ ! -f "$SERVICE" ]; then
  cat > "$SERVICE" <<EOF
[Unit]
Description=AquaPanel - Xray Management Panel
After=network.target

[Service]
Type=simple
User=$SERVICE_USER
Group=$SERVICE_USER
WorkingDirectory=$DATA
ExecStart=$APP run -config $CONFIG -data $DATA
Restart=on-failure
RestartSec=5
LimitNOFILE=65535
ReadWritePaths=$DATA $LOGS

[Install]
WantedBy=multi-user.target
EOF
  chmod 644 "$SERVICE"
else
  log "Existing systemd unit found — preserving it."
fi

log "Installing binary..."
systemctl stop aquapanel 2>/dev/null || true
install -o root -g root -m 755 "$WORK/aquapanel" "$APP"
systemctl daemon-reload
systemctl enable aquapanel >/dev/null

log "Starting and checking AquaPanel..."
if systemctl restart aquapanel && systemctl is-active --quiet aquapanel; then
  log "AquaPanel installed successfully. Commit: $COMMIT"
  echo "Panel: http://$(hostname -I | awk '{print $1}'):5432"
  echo "Logs: journalctl -u aquapanel -n 50 --no-pager"
  [ -n "$BACKUP" ] && echo "Previous binary backup: $BACKUP"
else
  log "New version failed to start; restoring previous binary..."
  systemctl stop aquapanel 2>/dev/null || true
  if [ -n "$BACKUP" ] && [ -f "$BACKUP" ]; then
    cp -a "$BACKUP" "$APP"
    systemctl daemon-reload
    [ "$WAS_ACTIVE" -eq 1 ] && systemctl start aquapanel || true
  fi
  journalctl -u aquapanel -n 60 --no-pager || true
  die "Installation failed. Previous binary restored when available."
fi
