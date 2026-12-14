#!/usr/bin/env bash
# AquaPanel One-Line Installer
# Usage: curl -fsSL https://raw.githubusercontent.com/S1rChips/AquaPanel/main/scripts/install/auto-install.sh | sudo bash

set -euo pipefail

# If not root, re-execute with sudo
if [ "$(id -u)" -ne 0 ]; then
    echo "Re-running with sudo..."
    exec sudo -E bash "$0" "$@"
fi

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

log() { echo -e "${BLUE}[INFO]${NC} $*"; }
success() { echo -e "${GREEN}[SUCCESS]${NC} $*"; }
warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*"; exit 1; }

REPO_URL="https://github.com/S1rChips/AquaPanel"
REPO_OWNER="S1rChips"
REPO_NAME="AquaPanel"
APP_NAME="aquapanel"
INSTALL_DIR="/usr/local/bin"
DATA_DIR="/var/lib/aquapanel"
ETC_DIR="/etc/aquapanel"
LOG_DIR="/var/log/aquapanel"
SERVICE_USER="aquapanel"
SERVICE_FILE="/etc/systemd/system/aquapanel.service"
TEMP_DIR="$(mktemp -d)"
VERSION="${AQUAPANEL_VERSION:-latest}"

cleanup() { rm -rf "$TEMP_DIR"; }
trap cleanup EXIT

log "╔══════════════════════════════════════════════════════════════╗"
log "║     AquaPanel Fully Automated Installation                   ║"
log "╚══════════════════════════════════════════════════════════════╝"

ARCH="$(uname -m)"
case "$ARCH" in x86_64|amd64) GOARCH="amd64" ;; aarch64|arm64) GOARCH="arm64" ;; *) error "Unsupported arch: $ARCH" ;; esac
log "Architecture: $GOARCH"

# Install system deps
log "▶ Installing system dependencies..."
if command -v apt-get >/dev/null; then
    apt-get update -y && DEBIAN_FRONTEND=noninteractive apt-get install -y curl ca-certificates git sqlite3 nginx certbot build-essential pkg-config
elif command -v dnf >/dev/null; then
    dnf install -y curl ca-certificates git sqlite nginx certbot gcc pkg-config
elif command -v yum >/dev/null; then
    yum install -y curl ca-certificates git sqlite nginx certbot gcc pkg-config
elif command -v pacman >/dev/null; then
    pacman -Sy --noconfirm curl ca-certificates git sqlite nginx certbot base-devel pkg-config
else error "Unsupported package manager"; fi

# Install Go
if ! command -v go >/dev/null 2>&1; then
    log "▶ Installing Go..."
    GO_VERSION="1.23.4"
    curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-${GOARCH}.tar.gz" -o "/tmp/go.tar.gz"
    tar -C /usr/local -xzf "/tmp/go.tar.gz" && rm "/tmp/go.tar.gz"
    export PATH=$PATH:/usr/local/go/bin
fi

export PATH=$PATH:/usr/local/go/bin

# Install Bun
if ! command -v bun >/dev/null 2>&1; then
    log "▶ Installing Bun..."
    curl -fsSL https://bun.sh/install | bash
    export PATH="$HOME/.bun/bin:$PATH"
fi

export PATH="$HOME/.bun/bin:$PATH"

# Create user & dirs
log "▶ Setting up user and directories..."
id -u "$SERVICE_USER" >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin "$SERVICE_USER"
for d in "$DATA_DIR" "$DATA_DIR/db" "$DATA_DIR/xray" "$DATA_DIR/xray/assets" "$DATA_DIR/backups" "$ETC_DIR" "$LOG_DIR"; do mkdir -p "$d"; done

# Clone source
log "▶ Downloading source from GitHub..."
cd "$TEMP_DIR"
if [ "$VERSION" = "latest" ]; then
    TAG=$(curl -fsSL "https://api.github.com/repos/${REPO_OWNER}/${REPO_NAME}/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/' || echo "")
    [ -n "$TAG" ] && VERSION="$TAG"
fi
if [ -n "${VERSION:-}" ] && [ "$VERSION" != "latest" ]; then
    git clone --depth 1 --branch "$VERSION" "$REPO_URL" "$APP_NAME" 2>/dev/null || git clone --depth 1 "$REPO_URL" "$APP_NAME"
else
    git clone --depth 1 "$REPO_URL" "$APP_NAME"
fi

cd "$APP_NAME"
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS="-X main.version=${VERSION#v} -X main.commit=${COMMIT} -X main.date=${DATE}"

# Build frontend
log "▶ Building frontend..."
cd web && bun install && bun run build && cd ..

# Build backend
log "▶ Building backend..."
CGO_ENABLED=0 GOOS=linux GOARCH=$GOARCH go build -trimpath -ldflags="${LDFLAGS}" -o "$TEMP_DIR/$APP_NAME" ./cmd/aquapanel
[ -f "$TEMP_DIR/$APP_NAME" ] || error "Build failed"

# Install binary
log "▶ Installing binary..."
cp "$TEMP_DIR/$APP_NAME" "$INSTALL_DIR/$APP_NAME" && chmod +x "$INSTALL_DIR/$APP_NAME"

# Install Xray
log "▶ Installing Xray..."
command -v xray >/dev/null 2>&1 || [ -x /usr/local/bin/xray ] || bash -c "$(curl -fsSL https://github.com/XTLS/Xray-install/raw/main/install-release.sh)" @ install

# Config
CONF_PATH="$ETC_DIR/aquapanel.conf"
[ -f "$CONF_PATH" ] || cat > "$CONF_PATH" <<EOF
{
  "listen": "0.0.0.0:5432",
  "data_dir": "$DATA_DIR",
  "log_file": "$LOG_DIR/aquapanel.log",
  "log_level": "info",
  "xray_binary": "/usr/local/bin/xray",
  "xray_config": "$DATA_DIR/xray/config.json",
  "xray_assets": "$DATA_DIR/xray/assets",
  "sub_path": "/s",
  "panel_domain": "",
  "tls_enabled": false
}
EOF

# systemd
log "▶ Installing systemd service..."
cat > "$SERVICE_FILE" <<EOF
[Unit]
Description=AquaPanel - Next-generation Xray Management
After=network.target nss-lookup.target
Wants=network-online.target

[Service]
Type=simple
User=$SERVICE_USER
Group=$SERVICE_USER
WorkingDirectory=$DATA_DIR
ExecStart=$INSTALL_DIR/$APP_NAME -config $CONF_PATH -data $DATA_DIR
Restart=on-failure
RestartSec=5
LimitNOFILE=65535
StandardOutput=append:$LOG_DIR/aquapanel-stdout.log
StandardError=append:$LOG_DIR/aquapanel-stderr.log
NoNewPrivileges=yes
ProtectSystem=full
ProtectHome=yes
PrivateTmp=yes
ReadWritePaths=$DATA_DIR $LOG_DIR

[Install]
WantedBy=multi-user.target
EOF

# Permissions
chown -R "$SERVICE_USER:$SERVICE_USER" "$DATA_DIR" "$LOG_DIR"
chmod 600 "$CONF_PATH"
chmod 644 "$SERVICE_FILE"

# Firewall
command -v ufw >/dev/null && ufw allow 5432/tcp && ufw allow 80,443/tcp 2>/dev/null || true
command -v firewall-cmd >/dev/null && firewall-cmd --permanent --add-port=5432/tcp --add-service=http --add-service=https && firewall-cmd --reload 2>/dev/null || true

# Start
systemctl daemon-reload && systemctl enable "$APP_NAME" && systemctl restart "$APP_NAME" || true
sleep 3

HOST_IP=$(hostname -I 2>/dev/null | awk '{print $1}' || echo "localhost")

if systemctl is-active --quiet "$APP_NAME"; then
    success "AquaPanel is running!"
else
    warn "Check status: systemctl status $APP_NAME"
fi

echo ""
log "╔══════════════════════════════════════════════════════════════╗"
log "║  Panel:      http://$HOST_IP:5432"
log "║  Login:      admin / admin (CHANGE IMMEDIATELY!)              ║"
log "║  Config:     $CONF_PATH"
log "║  Data:       $DATA_DIR"
log "║  Logs:       $LOG_DIR"
log "║  Version:    $VERSION ($COMMIT)"
log "╚══════════════════════════════════════════════════════════════╝"
echo ""
log "Next: Open http://$HOST_IP:5432 and change the default password!"