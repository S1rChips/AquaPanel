#!/usr/bin/env bash
# AquaPanel Fully Automated Installation Script
# Downloads source, installs dependencies, builds, and configures everything
# Usage: curl -fsSL https://raw.githubusercontent.com/S1rChips/AquaPanel/main/scripts/install/auto-install.sh | bash

set -euo pipefail

# Configuration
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

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

log() { echo -e "${BLUE}[INFO]${NC} $*"; }
success() { echo -e "${GREEN}[SUCCESS]${NC} $*"; }
warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*"; exit 1; }

cleanup() {
    log "Cleaning up temporary files..."
    rm -rf "$TEMP_DIR"
}
trap cleanup EXIT

# Check if running as root
if [ "$(id -u)" -ne 0 ]; then
    error "This script must be run as root (use sudo)."
fi

log "╔══════════════════════════════════════════════════════════════╗"
log "║     AquaPanel Fully Automated Installation                   ║"
log "║     Repository: $REPO_URL                      ║"
log "╚══════════════════════════════════════════════════════════════╝"

# Detect architecture
ARCH="$(uname -m)"
case "$ARCH" in
    x86_64|amd64) GOARCH="amd64" ;;
    aarch64|arm64) GOARCH="arm64" ;;
    *) error "Unsupported architecture: $ARCH" ;;
esac
log "Detected architecture: $GOARCH"

# Detect OS
if [ -f /etc/os-release ]; then
    . /etc/os-release
    OS="$ID"
    OS_VERSION="$VERSION_ID"
    log "Detected OS: $PRETTY_NAME"
else
    error "Cannot detect OS distribution"
fi

# Install system dependencies
log "▶ Installing system dependencies..."
if command -v apt-get >/dev/null; then
    apt-get update -y
    DEBIAN_FRONTEND=noninteractive apt-get install -y \
        curl ca-certificates git sqlite3 nginx certbot \
        build-essential pkg-config
elif command -v dnf >/dev/null; then
    dnf install -y curl ca-certificates git sqlite nginx certbot \
        gcc pkg-config
elif command -v yum >/dev/null; then
    yum install -y curl ca-certificates git sqlite nginx certbot \
        gcc pkg-config
elif command -v pacman >/dev/null; then
    pacman -Sy --noconfirm curl ca-certificates git sqlite nginx certbot \
        base-devel pkg-config
else
    error "Unsupported package manager"
fi

# Install Go if not present
if ! command -v go >/dev/null 2>&1; then
    log "▶ Installing Go..."
    GO_VERSION="1.23.4"
    GO_TARBALL="go${GO_VERSION}.linux-${GOARCH}.tar.gz"
    curl -fsSL "https://go.dev/dl/${GO_TARBALL}" -o "/tmp/${GO_TARBALL}"
    tar -C /usr/local -xzf "/tmp/${GO_TARBALL}"
    export PATH=$PATH:/usr/local/go/bin
    echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile.d/go.sh
    rm "/tmp/${GO_TARBALL}"
    success "Go ${GO_VERSION} installed"
else
    GO_VERSION=$(go version | awk '{print $3}')
    log "Go already installed: $GO_VERSION"
fi

export PATH=$PATH:/usr/local/go/bin

# Install Bun for frontend building
if ! command -v bun >/dev/null 2>&1; then
    log "▶ Installing Bun..."
    curl -fsSL https://bun.sh/install | bash
    export PATH="$HOME/.bun/bin:$PATH"
    echo 'export PATH="$HOME/.bun/bin:$PATH"' >> /etc/profile.d/bun.sh
    success "Bun installed"
else
    log "Bun already installed"
fi

export PATH="$HOME/.bun/bin:$PATH"

# Create service user
log "▶ Creating service user: $SERVICE_USER"
if ! id -u "$SERVICE_USER" >/dev/null 2>&1; then
    useradd --system --no-create-home --shell /usr/sbin/nologin "$SERVICE_USER"
fi

# Create directories
log "▶ Creating directories..."
for d in "$DATA_DIR" "$DATA_DIR/db" "$DATA_DIR/xray" "$DATA_DIR/xray/assets" "$DATA_DIR/backups" "$ETC_DIR" "$LOG_DIR"; do
    mkdir -p "$d"
done

# Download/clone source code
log "▶ Downloading source code from GitHub..."
cd "$TEMP_DIR"

if [ "$VERSION" = "latest" ]; then
    log "Fetching latest release tag..."
    LATEST_TAG=$(curl -fsSL "https://api.github.com/repos/${REPO_OWNER}/${REPO_NAME}/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/' || echo "")
    if [ -n "$LATEST_TAG" ]; then
        VERSION="$LATEST_TAG"
        log "Latest version: $VERSION"
    else
        log "Could not fetch latest tag, using main branch"
        git clone --depth 1 "$REPO_URL" "$APP_NAME"
    fi
fi

if [ -n "${VERSION:-}" ] && [ "$VERSION" != "latest" ]; then
    git clone --depth 1 --branch "$VERSION" "$REPO_URL" "$APP_NAME" 2>/dev/null || \
    git clone --depth 1 "$REPO_URL" "$APP_NAME"
fi

cd "$APP_NAME"

# Get commit hash for build info
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS="-X main.version=${VERSION#v} -X main.commit=${COMMIT} -X main.date=${DATE}"

# Build frontend
log "▶ Building frontend..."
cd web
bun install
bun run build
cd ..

# Build backend
log "▶ Building backend..."
CGO_ENABLED=0 GOOS=linux GOARCH=$GOARCH go build -trimpath -ldflags="${LDFLAGS}" -o "$TEMP_DIR/$APP_NAME" ./cmd/aquapanel

if [ ! -f "$TEMP_DIR/$APP_NAME" ]; then
    error "Backend build failed"
fi
success "Backend built successfully"

# Install binary
log "▶ Installing binary to $INSTALL_DIR/$APP_NAME"
cp "$TEMP_DIR/$APP_NAME" "$INSTALL_DIR/$APP_NAME"
chmod +x "$INSTALL_DIR/$APP_NAME"

# Install Xray
log "▶ Installing Xray-core..."
if ! command -v xray >/dev/null 2>&1 && [ ! -x /usr/local/bin/xray ]; then
    bash -c "$(curl -fsSL https://github.com/XTLS/Xray-install/raw/main/install-release.sh)" @ install
else
    log "Xray already installed"
fi

# Generate default config
log "▶ Generating default configuration..."
CONF_PATH="$ETC_DIR/aquapanel.conf"
if [ ! -f "$CONF_PATH" ]; then
    cat > "$CONF_PATH" <<EOF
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
    success "Default config created at $CONF_PATH"
else
    log "Config already exists, keeping it"
fi

# Install systemd service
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

# Hardening
NoNewPrivileges=yes
ProtectSystem=full
ProtectHome=yes
PrivateTmp=yes
ReadWritePaths=$DATA_DIR $LOG_DIR

[Install]
WantedBy=multi-user.target
EOF

# Set permissions
log "▶ Setting permissions..."
chown -R "$SERVICE_USER:$SERVICE_USER" "$DATA_DIR" "$LOG_DIR"
chmod 600 "$CONF_PATH"
chmod 644 "$SERVICE_FILE"

# Configure firewall (UFW)
if command -v ufw >/dev/null 2>&1; then
    log "▶ Configuring UFW firewall..."
    ufw allow 5432/tcp comment "AquaPanel panel" 2>/dev/null || true
    ufw allow 80,443/tcp comment "HTTP/HTTPS" 2>/dev/null || true
fi

# Configure firewalld
if command -v firewall-cmd >/dev/null 2>&1; then
    log "▶ Configuring firewalld..."
    firewall-cmd --permanent --add-port=5432/tcp 2>/dev/null || true
    firewall-cmd --permanent --add-service=http 2>/dev/null || true
    firewall-cmd --permanent --add-service=https 2>/dev/null || true
    firewall-cmd --reload 2>/dev/null || true
fi

# Enable and start service
log "▶ Starting AquaPanel service..."
systemctl daemon-reload
systemctl enable "$APP_NAME"
systemctl restart "$APP_NAME" || true

# Wait for service to start
sleep 3

# Verify installation
if systemctl is-active --quiet "$APP_NAME"; then
    success "AquaPanel service is running!"
else
    warn "Service may not be running. Check with: systemctl status $APP_NAME"
    systemctl status "$APP_NAME" --no-pager || true
fi

# Get server IP
HOST_IP=$(hostname -I 2>/dev/null | awk '{print $1}' || echo "localhost")

echo ""
log "╔══════════════════════════════════════════════════════════════╗"
log "║              Installation Complete!                          ║"
log "╠══════════════════════════════════════════════════════════════╣"
log "║  Panel URL:     http://$HOST_IP:5432"
log "║  Default login: admin / admin (CHANGE IMMEDIATELY!)          ║"
log "║                                                              ║"
log "║  Service:       systemctl {start|stop|restart|status} $APP_NAME"
log "║  Config file:   $CONF_PATH"
log "║  Data directory: $DATA_DIR"
log "║  Logs:          $LOG_DIR"
log "║  Version:       $VERSION ($COMMIT)"
log "╚══════════════════════════════════════════════════════════════╝"
echo ""
log "Next steps:"
log "  1. Open http://$HOST_IP:5432 in your browser"
log "  2. Login with admin/admin and change the password"
log "  3. Configure your inbounds, clients, and subscriptions"
log "  4. For SSL: Set panel_domain in config and enable TLS"
echo ""