#!/usr/bin/env bash
# AquaPanel installer for Debian/Ubuntu Linux
# Usage: bash install.sh [version]
set -euo pipefail

APP_VERSION="${1:-1.0.3}"
APP="aquapanel"
INSTALL_DIR="/usr/local/bin"
DATA_DIR="/var/lib/aquapanel"
ETC_DIR="/etc/aquapanel"
LOG_DIR="/var/log/aquapanel"
SERVICE_USER="aquapanel"
SERVICE_FILE="/etc/systemd/system/aquapanel.service"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

# Resolve script directory so we can find the bundled binary
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "╔══════════════════════════════════════════╗"
echo "║   AquaPanel $APP_VERSION installer ($ARCH)        ║"
echo "╚══════════════════════════════════════════╝"

# Detect distro (NOTE: source os-release in a subshell so its VERSION
# variable does NOT clobber our APP_VERSION above).
if [ -f /etc/os-release ]; then
  OS_PRETTY="$(sh -c '. /etc/os-release; echo "$PRETTY_NAME"' 2>/dev/null || true)"
  if [ -n "$OS_PRETTY" ]; then
    echo "Detected: $OS_PRETTY"
  else
    echo "Detected: Linux (unknown distribution)"
  fi
else
  echo "Cannot detect distribution (/etc/os-release missing)"
fi

# Root check
if [ "$(id -u)" -ne 0 ]; then
  echo "Please run as root (use sudo)."
  exit 1
fi

# 1. Install dependencies
echo "▶ Installing dependencies…"
if command -v apt-get >/dev/null; then
  apt-get update -y
  apt-get install -y curl ca-certificates uuid-runtime sqlite3 nginx certbot
elif command -v dnf >/dev/null; then
  dnf install -y curl ca-certificates util-linux sqlite nginx certbot
elif command -v yum >/dev/null; then
  yum install -y curl ca-certificates util-linux sqlite nginx certbot
else
  echo "Unsupported package manager"; exit 1
fi

# 2. Create service user
echo "▶ Creating service user: $SERVICE_USER"
if ! id -u "$SERVICE_USER" >/dev/null 2>&1; then
  useradd --system --no-create-home --shell /usr/sbin/nologin "$SERVICE_USER"
fi

# 3. Create directories
echo "▶ Creating directories…"
for d in "$DATA_DIR" "$DATA_DIR/db" "$DATA_DIR/xray" "$DATA_DIR/xray/assets" "$DATA_DIR/backups" "$ETC_DIR" "$LOG_DIR"; do
  mkdir -p "$d"
done

# 4. Locate or build the binary
BIN_PATH="$INSTALL_DIR/$APP"
LOCAL_BIN=""

# First check for pre-existing binary in common locations
for cand in \
  "$SCRIPT_DIR/$APP-linux-$ARCH" \
  "$SCRIPT_DIR/$APP" \
  "$SCRIPT_DIR/../$APP-linux-$ARCH" \
  "$SCRIPT_DIR/../$APP" \
  "$PWD/$APP-linux-$ARCH" \
  "$PWD/$APP"; do
  if [ -f "$cand" ]; then
    LOCAL_BIN="$cand"
    break
  fi
done

# If not found, try to build from source
if [ -z "$LOCAL_BIN" ]; then
  echo "▶ AquaPanel binary not found locally. Attempting to build…"
  
  # Check if Go is available
  if command -v go >/dev/null 2>&1; then
    echo "▶ Go found, building AquaPanel…"
    BUILD_DIR="$(mktemp -d)"
    trap 'rm -rf "$BUILD_DIR"' EXIT
    
    # Clone or copy source
    if [ -d "$SCRIPT_DIR/../cmd/aquapanel" ]; then
      # Source is available in the extracted package
      cp -r "$SCRIPT_DIR/.." "$BUILD_DIR/aquapanel-source"
    else
      # Try to download source from GitHub
      echo "▶ Downloading source from GitHub…"
      git clone --depth 1 --branch "v$APP_VERSION" https://github.com/aquapanel/aquapanel.git "$BUILD_DIR/aquapanel-source" 2>/dev/null || \
      git clone --depth 1 https://github.com/aquapanel/aquapanel.git "$BUILD_DIR/aquapanel-source"
    fi
    
    cd "$BUILD_DIR/aquapanel-source"
    
    # Build
    LDFLAGS="-X main.version=$APP_VERSION -X main.commit=$(git rev-parse --short HEAD 2>/dev/null || echo "none") -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    CGO_ENABLED=0 GOOS=linux GOARCH=$ARCH go build -trimpath -ldflags="$LDFLAGS" -o "$BUILD_DIR/$APP" ./cmd/aquapanel
    
    if [ -f "$BUILD_DIR/$APP" ]; then
      LOCAL_BIN="$BUILD_DIR/$APP"
      echo "▶ Build successful: $LOCAL_BIN"
    else
      echo "✖ Build failed"
    fi
  else
    echo "▶ Go not installed. Attempting to download pre-built binary…"
    DOWNLOAD_URL="https://github.com/aquapanel/aquapanel/releases/download/v$APP_VERSION/aquapanel-linux-$ARCH"
    if curl -fsSL "$DOWNLOAD_URL" -o "/tmp/$APP" 2>/dev/null; then
      chmod +x "/tmp/$APP"
      LOCAL_BIN="/tmp/$APP"
      echo "▶ Downloaded pre-built binary"
    fi
  fi
fi

if [ -n "$LOCAL_BIN" ]; then
  echo "▶ Installing binary from: $LOCAL_BIN"
  cp "$LOCAL_BIN" "$BIN_PATH"
else
  echo "✖ AquaPanel binary not found and could not be built/downloaded."
  echo "  Please ensure Go 1.21+ is installed, or run from the extracted release folder with the binary."
  exit 1
fi
chmod +x "$BIN_PATH"

# 5. Install Xray if missing
if ! command -v xray >/dev/null 2>&1 && [ ! -x /usr/local/bin/xray ]; then
  echo "▶ Installing Xray-core…"
  bash -c "$(curl -fsSL https://github.com/XTLS/Xray-install/raw/main/install-release.sh)" @ install
else
  echo "▶ Xray already installed."
fi

# 6. Configuration
CONF_PATH="$ETC_DIR/aquapanel.conf"
if [ ! -f "$CONF_PATH" ]; then
  echo "▶ Writing default config…"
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
else
  echo "▶ Config already exists, keeping it."
fi

# 7. systemd service
echo "▶ Installing systemd service…"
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
ExecStart=$BIN_PATH -config $CONF_PATH -data $DATA_DIR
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

# 8. Permissions
echo "▶ Setting permissions…"
chown -R "$SERVICE_USER:$SERVICE_USER" "$DATA_DIR" "$LOG_DIR"
chmod 600 "$CONF_PATH"
chmod 644 "$SERVICE_FILE"

# 9. Firewall recommendations
echo "▶ Firewall recommendations:"
echo "   sudo ufw allow 5432/tcp   # panel"
echo "   sudo ufw allow 80,443/tcp # http/s"
echo "   (Open inbound ports as needed)"

# 10. Enable & start
systemctl daemon-reload
systemctl enable "$APP"
systemctl restart "$APP" || true

sleep 2
echo ""
echo "╔══════════════════════════════════════════════╗"
echo "║  AquaPanel installation complete             ║"
echo "╠══════════════════════════════════════════════╣"
HOST_IP="$(hostname -I 2>/dev/null | awk '{print $1}')"
[ -z "$HOST_IP" ] && HOST_IP="localhost"
echo "║  Panel:  http://$HOST_IP:5432"
echo "║  Default login: admin / admin (change immediately)"
echo "║"
echo "║  Service:  systemctl {start|stop|restart|status} aquapanel"
echo "║  CLI:      aquapanel-cli {status|restart|logs|...}"
echo "║  Config:   $CONF_PATH"
echo "║  Data:     $DATA_DIR"
echo "║  Logs:     $LOG_DIR"
echo "╚══════════════════════════════════════════════╝"
