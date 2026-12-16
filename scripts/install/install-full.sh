#!/usr/bin/env bash
# =============================================================================
# AquaPanel FULLY AUTOMATIC Installer
# -----------------------------------------------------------------------------
# Installs EVERYTHING from this bundle in one shot, no manual steps:
#   1. Panel binary (pre-built, static, frontend UI is embedded inside it)
#   2. Service user, directories, permissions
#   3. /etc/aquapanel/aquapanel.conf  (config)
#   4. systemd service (aquapanel.service)  -> enabled + started
#   5. Xray-core (best effort; can also be installed later from the panel UI)
#   6. Firewall rules (ufw / firewalld, best effort)
#   7. Health check on http://127.0.0.1:<port>/api/health
#
# The binary carries the whole web panel inside (go:embed), so the "site",
# the API and the service all come up from this single file.
#
# Usage:
#   sudo bash install-full.sh
#
# Optional environment variables:
#   AQUAPANEL_PORT=5432          panel listen port (default 5432)
#   AQUAPANEL_INSTALL_ROOT=/path install under a prefix instead of / (test mode,
#                                skips systemd; useful for CI/container checks)
#   AQUAPANEL_SKIP_XRAY=1        do not attempt Xray installation
#   AQUAPANEL_SKIP_FIREWALL=1    do not touch ufw / firewalld
#   AQUAPANEL_DOMAIN=panel.x.com issue Let's Encrypt cert + enable HTTPS
#                                (needs port 80 reachable + DNS A record)
#   AQUAPANEL_SSL_EMAIL=you@x.com  ACME account email for the certificate
# =============================================================================

set -euo pipefail

APP_NAME="aquapanel"
DEFAULT_PORT=5432
PANEL_PORT="${AQUAPANEL_PORT:-$DEFAULT_PORT}"
PANEL_DOMAIN="${AQUAPANEL_DOMAIN:-}"
SSL_EMAIL="${AQUAPANEL_SSL_EMAIL:-}"
PREFIX="${AQUAPANEL_INSTALL_ROOT:-}"
SKIP_XRAY="${AQUAPANEL_SKIP_XRAY:-1}"
SKIP_FIREWALL="${AQUAPANEL_SKIP_FIREWALL:-1}"

# ---------------------------------------------------------------------------
# Logging helpers
# ---------------------------------------------------------------------------
if [ -t 1 ] && [ "${TERM:-}" != "dumb" ]; then
    C_BLUE='\033[0;34m'; C_GREEN='\033[0;32m'; C_YELLOW='\033[1;33m'; C_RED='\033[0;31m'; C_BOLD='\033[1m'; C_NC='\033[0m'
else
    C_BLUE=''; C_GREEN=''; C_YELLOW=''; C_RED=''; C_BOLD=''; C_NC=''
fi
log()     { echo -e "${C_BLUE}[INFO]${C_NC} $*"; }
success() { echo -e "${C_GREEN}[OK]${C_NC} $*"; }
warn()    { echo -e "${C_YELLOW}[WARN]${C_NC} $*"; }
err()     { echo -e "${C_RED}[ERROR]${C_NC} $*"; }
die()     { err "$*"; exit 1; }

# ---------------------------------------------------------------------------
# Resolve install locations (prefix mode is used by tests / containers)
# ---------------------------------------------------------------------------
if [ -n "$PREFIX" ]; then
    INSTALL_DIR="$PREFIX/usr/local/bin"
    DATA_DIR="$PREFIX/var/lib/$APP_NAME"
    ETC_DIR="$PREFIX/etc/$APP_NAME"
    LOG_DIR="$PREFIX/var/log/$APP_NAME"
    USE_SYSTEMD=0
else
    INSTALL_DIR="/usr/local/bin"
    DATA_DIR="/var/lib/$APP_NAME"
    ETC_DIR="/etc/$APP_NAME"
    LOG_DIR="/var/log/$APP_NAME"
    USE_SYSTEMD=1
fi
SERVICE_FILE="$PREFIX/etc/systemd/system/$APP_NAME.service"
CONF_PATH="$ETC_DIR/$APP_NAME.conf"
CONFIG_WAS_PRESENT=0
[ -f "$CONF_PATH" ] && CONFIG_WAS_PRESENT=1
DB_PATH="$DATA_DIR/db/aquapanel.db"
DB_WAS_PRESENT=0
[ -s "$DB_PATH" ] && DB_WAS_PRESENT=1

# ---------------------------------------------------------------------------
# Root check — auto re-exec with sudo when possible
# (prefix installs skip the root requirement: they only need write access to
#  the prefix, which makes them usable for tests and containers)
# ---------------------------------------------------------------------------
if [ -n "$PREFIX" ]; then
    mkdir -p "$PREFIX" 2>/dev/null || true
    [ -w "$PREFIX" ] || die "Prefix install needs write access to $PREFIX"
elif [ "$(id -u)" -ne 0 ]; then
    if command -v sudo >/dev/null 2>&1; then
        log "Not root — re-executing with sudo…"
        exec sudo -E bash "$0" "$@"
    fi
    die "This installer must run as root (no sudo found). Try: sudo bash $0"
fi

echo -e "${C_BOLD}╔══════════════════════════════════════════════════════════╗${C_NC}"
echo -e "${C_BOLD}║   AquaPanel — fully automatic installation               ║${C_NC}"
echo -e "${C_BOLD}╚══════════════════════════════════════════════════════════╝${C_NC}"

# ---------------------------------------------------------------------------
# Locate the bundled pre-built binary
# ---------------------------------------------------------------------------
ARCH="$(uname -m)"
case "$ARCH" in
    x86_64|amd64)  GOARCH="amd64" ;;
    aarch64|arm64) GOARCH="arm64" ;;
    *) die "Unsupported architecture: $ARCH (need x86_64 or aarch64)" ;;
esac
log "Architecture: $GOARCH"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BUNDLED_BIN=""
for cand in \
    "$SCRIPT_DIR/$APP_NAME-linux-$GOARCH" \
    "$SCRIPT_DIR/$APP_NAME" \
    "$SCRIPT_DIR/../$APP_NAME-linux-$GOARCH" \
    "$SCRIPT_DIR/bin/$APP_NAME-linux-$GOARCH"; do
    if [ -f "$cand" ]; then
        BUNDLED_BIN="$cand"
        break
    fi
done
[ -n "$BUNDLED_BIN" ] || die "Bundled binary $APP_NAME-linux-$GOARCH not found next to install-full.sh"
log "Found bundled binary: $BUNDLED_BIN"

# ---------------------------------------------------------------------------
# System dependencies (minimal set; failures here are non-fatal only if the
# tools are actually already present)
# ---------------------------------------------------------------------------
if ! command -v curl >/dev/null 2>&1 || ! ls /etc/ssl/certs/ca-certificates.crt >/dev/null 2>&1; then
    log "Installing core dependencies (curl, ca-certificates, sqlite3)…"
    if command -v apt-get >/dev/null; then
        export DEBIAN_FRONTEND=noninteractive
        apt-get update -y || true
        apt-get install -y curl ca-certificates sqlite3 || die "apt-get failed to install core dependencies"
    elif command -v dnf >/dev/null; then
        dnf install -y curl ca-certificates sqlite || die "dnf failed"
    elif command -v yum >/dev/null; then
        yum install -y curl ca-certificates sqlite || die "yum failed"
    elif command -v pacman >/dev/null; then
        pacman -Sy --noconfirm curl ca-certificates sqlite || die "pacman failed"
    else
        warn "Unknown package manager; assuming curl + ca-certificates are present."
    fi
fi
command -v curl >/dev/null 2>&1 || die "curl is required but not available"

# ---------------------------------------------------------------------------
# Service user
# ---------------------------------------------------------------------------
if ! id -u "$APP_NAME" >/dev/null 2>&1; then
    log "Creating system user: $APP_NAME"
    if command -v useradd >/dev/null 2>&1; then
        useradd --system --no-create-home --shell /usr/sbin/nologin "$APP_NAME" 2>/dev/null \
            || useradd --system --no-create-home -s /sbin/nologin "$APP_NAME" 2>/dev/null \
            || warn "Could not create user $APP_NAME (will run service as root)"
    else
        warn "useradd not available; service will run as root"
    fi
else
    log "User $APP_NAME already exists"
fi

# ---------------------------------------------------------------------------
# Directories
# ---------------------------------------------------------------------------
log "Creating directories…"
for d in "$INSTALL_DIR" "$DATA_DIR" "$DATA_DIR/db" "$DATA_DIR/xray" \
         "$DATA_DIR/xray/assets" "$DATA_DIR/backups" "$ETC_DIR" "$LOG_DIR"; do
    mkdir -p "$d"
done

# ---------------------------------------------------------------------------
# Panel binary + embedded site
# ---------------------------------------------------------------------------
log "Installing panel binary to $INSTALL_DIR/$APP_NAME …"
install -m 0755 "$BUNDLED_BIN" "$INSTALL_DIR/$APP_NAME"
success "Panel + web UI installed ($($INSTALL_DIR/$APP_NAME version 2>/dev/null || echo "unknown version"))"

# ---------------------------------------------------------------------------
# Xray-core (best effort — can be installed from the panel UI later)
# ---------------------------------------------------------------------------
XRAY_BIN="/usr/local/bin/xray"
if [ "$SKIP_XRAY" != "1" ]; then
    if [ -x "$XRAY_BIN" ] || command -v xray >/dev/null 2>&1; then
        log "Xray already installed: $(command -v xray || echo "$XRAY_BIN")"
    elif command -v curl >/dev/null 2>&1; then
        log "Installing Xray-core…"
        if bash -c "$(curl -fsSL --max-time 60 https://github.com/XTLS/Xray-install/raw/main/install-release.sh)" @ install >/dev/null 2>&1; then
            success "Xray-core installed"
        else
            warn "Xray download failed (offline?). Install it later from the panel UI: Settings → Xray → Install."
        fi
    fi
fi

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------
if [ -f "$CONF_PATH" ]; then
    log "Config already exists at $CONF_PATH — keeping it."
else
    log "Writing default config to $CONF_PATH (port $PANEL_PORT)…"
    cat > "$CONF_PATH" <<EOF
{
  "listen": "0.0.0.0:${PANEL_PORT}",
  "data_dir": "${DATA_DIR}",
  "log_file": "${LOG_DIR}/${APP_NAME}.log",
  "log_level": "info",
  "xray_binary": "${XRAY_BIN}",
  "xray_config": "${DATA_DIR}/xray/config.json",
  "xray_assets": "${DATA_DIR}/xray/assets",
  "sub_path": "/s",
  "panel_domain": "",
  "tls_enabled": false
}
EOF
    chmod 600 "$CONF_PATH"
    success "Config created"
fi

# ---------------------------------------------------------------------------
# systemd service
# ---------------------------------------------------------------------------
if [ "$USE_SYSTEMD" = "1" ] && command -v systemctl >/dev/null 2>&1; then
    if [ ! -f "$SERVICE_FILE" ]; then
        log "Installing systemd service…"
        mkdir -p "$(dirname "$SERVICE_FILE")"
        cat > "$SERVICE_FILE" <<EOF
[Unit]
Description=AquaPanel - Next-generation Xray Management
After=network.target nss-lookup.target
Wants=network-online.target

[Service]
Type=simple
User=${APP_NAME}
Group=${APP_NAME}
WorkingDirectory=${DATA_DIR}
ExecStart=${INSTALL_DIR}/${APP_NAME} run -config ${CONF_PATH} -data ${DATA_DIR}
Restart=on-failure
RestartSec=5
LimitNOFILE=65535
StandardOutput=append:${LOG_DIR}/${APP_NAME}-stdout.log
StandardError=append:${LOG_DIR}/${APP_NAME}-stderr.log

NoNewPrivileges=yes
ProtectSystem=full
ProtectHome=yes
PrivateTmp=yes
ReadWritePaths=${DATA_DIR} ${LOG_DIR}

[Install]
WantedBy=multi-user.target
EOF
        chmod 644 "$SERVICE_FILE"
    else
        log "Existing systemd unit found — preserving $SERVICE_FILE."
    fi
    chown -R "$APP_NAME:$APP_NAME" "$DATA_DIR" "$LOG_DIR" 2>/dev/null || true
    chown "$APP_NAME:$APP_NAME" "$CONF_PATH" 2>/dev/null || true
    chmod 600 "$CONF_PATH" 2>/dev/null || true

    systemctl daemon-reload
    systemctl enable "$APP_NAME" >/dev/null 2>&1 || true
    systemctl restart "$APP_NAME" || warn "systemctl restart returned non-zero; checking health anyway…"
elif [ "$USE_SYSTEMD" = "1" ]; then
    warn "systemd not available (container?) — service files written but not enabled."
    chown -R "$APP_NAME:$APP_NAME" "$DATA_DIR" "$LOG_DIR" 2>/dev/null || true
else
    log "Prefix install: skipping systemd (test mode)."
fi

# ---------------------------------------------------------------------------
# Firewall (best effort)
# ---------------------------------------------------------------------------
if [ "$USE_SYSTEMD" = "1" ] && [ "$SKIP_FIREWALL" != "1" ]; then
    if command -v ufw >/dev/null 2>&1; then
        log "Opening firewall ports (ufw)…"
        ufw allow "${PANEL_PORT}/tcp" >/dev/null 2>&1 || true
        ufw allow 80,443/tcp >/dev/null 2>&1 || true
    fi
    if command -v firewall-cmd >/dev/null 2>&1 && systemctl is-active firewalld >/dev/null 2>&1; then
        log "Opening firewall ports (firewalld)…"
        firewall-cmd --permanent --add-port="${PANEL_PORT}/tcp" >/dev/null 2>&1 || true
        firewall-cmd --permanent --add-service=http >/dev/null 2>&1 || true
        firewall-cmd --permanent --add-service=https >/dev/null 2>&1 || true
        firewall-cmd --reload >/dev/null 2>&1 || true
    fi
fi

# ---------------------------------------------------------------------------
# Automatic SSL (Let's Encrypt via certbot) when AQUAPANEL_DOMAIN is set
# ---------------------------------------------------------------------------
if [ -n "$PANEL_DOMAIN" ] && [ "$USE_SYSTEMD" = "1" ]; then
    if ! echo "$PANEL_DOMAIN" | grep -Eq '^[A-Za-z0-9.-]+$'; then
        warn "Invalid AQUAPANEL_DOMAIN value '$PANEL_DOMAIN' — skipping SSL setup."
    else
        log "SSL: requesting certificate for $PANEL_DOMAIN…"
        if ! command -v certbot >/dev/null 2>&1; then
            if command -v apt-get >/dev/null; then apt-get install -y certbot || true
            elif command -v dnf >/dev/null; then dnf install -y certbot || true
            elif command -v yum >/dev/null; then yum install -y certbot || true
            elif command -v pacman >/dev/null; then pacman -Sy --noconfirm certbot || true
            fi
        fi
        if command -v certbot >/dev/null 2>&1; then
            cb_args=(certonly --standalone --agree-tos --non-interactive -d "$PANEL_DOMAIN")
            [ -n "$SSL_EMAIL" ] && cb_args+=("-m" "$SSL_EMAIL") || cb_args+=(--register-unsafely-without-email)
            if certbot "${cb_args[@]}"; then
                LIVE="/etc/letsencrypt/live/$PANEL_DOMAIN"
                if [ -f "$LIVE/fullchain.pem" ] && command -v python3 >/dev/null 2>&1; then
                    log "SSL: enabling HTTPS in $CONF_PATH…"
                    if python3 - "$CONF_PATH" "$PANEL_DOMAIN" <<'PYEOF'
import json, sys
path, domain = sys.argv[1], sys.argv[2]
cfg = json.load(open(path))
cfg["tls_enabled"] = True
cfg["tls_cert"] = f"/etc/letsencrypt/live/{domain}/fullchain.pem"
cfg["tls_key"] = f"/etc/letsencrypt/live/{domain}/privkey.pem"
cfg["panel_domain"] = "https://" + domain
json.dump(cfg, open(path, "w"), indent=2)
print("config updated")
PYEOF
                    then
                        systemctl restart "$APP_NAME" || true
                        success "SSL enabled: https://$PANEL_DOMAIN"
                    else
                        warn "SSL: could not edit config — run: sudo aquapanel ssl -domain $PANEL_DOMAIN"
                    fi
                else
                    warn "SSL: cert issued but config not updated — run: sudo aquapanel ssl -domain $PANEL_DOMAIN"
                fi
            else
                warn "SSL: certbot failed (port 80 blocked or DNS not propagated?)."
                warn "     Continue on HTTP — enable TLS later with: sudo aquapanel ssl -domain $PANEL_DOMAIN"
            fi
        else
            warn "SSL: certbot unavailable — enable TLS later with: sudo aquapanel ssl -domain $PANEL_DOMAIN"
        fi
    fi
fi

# ---------------------------------------------------------------------------
# nginx reverse proxy snippet — only if nginx is already installed
# ---------------------------------------------------------------------------
NGINX_CONF_SRC="$SCRIPT_DIR/nginx-$APP_NAME.conf"
if [ "$USE_SYSTEMD" = "1" ] && [ "${AQUAPANEL_INSTALL_NGINX_CONF:-0}" = "1" ] && command -v nginx >/dev/null 2>&1 && [ -f "$NGINX_CONF_SRC" ]; then
    if [ ! -f "/etc/nginx/conf.d/$APP_NAME.conf" ]; then
        log "nginx detected — installing reverse-proxy snippet…"
        cp "$NGINX_CONF_SRC" "/etc/nginx/conf.d/$APP_NAME.conf" || true
        nginx -t >/dev/null 2>&1 && systemctl reload nginx || true
    fi
fi

# ---------------------------------------------------------------------------
# Health check
# ---------------------------------------------------------------------------
log "Waiting for panel to come up…"
HEALTH_OK=0
CHECK_URL="http://127.0.0.1:${PANEL_PORT}/api/health"
for i in $(seq 1 15); do
    if curl -fsS --max-time 2 "$CHECK_URL" >/dev/null 2>&1; then
        HEALTH_OK=1
        break
    fi
    sleep 1
done

HOST_IP="$(hostname -I 2>/dev/null | awk '{print $1}' || true)"
[ -z "${HOST_IP:-}" ] && HOST_IP="127.0.0.1"

ADMIN_PASSWORD=""
CREDENTIAL_FILE="/root/aquapanel-credentials.txt"
if [ "$USE_SYSTEMD" = "1" ] && [ "$CONFIG_WAS_PRESENT" = "0" ] && [ "$DB_WAS_PRESENT" = "0" ] && [ "$HEALTH_OK" = "1" ]; then
    ADMIN_PASSWORD="$(od -An -N24 -tx1 /dev/urandom | tr -d ' \n')"
    if "$INSTALL_DIR/$APP_NAME" reset-password -config "$CONF_PATH" -data "$DATA_DIR" -username admin -password "$ADMIN_PASSWORD" </dev/null >/dev/null 2>&1; then
        systemctl restart "$APP_NAME" || true
        printf 'AquaPanel initial administrator\nUsername: admin\nPassword: %s\nPanel: http://%s:%s\n' "$ADMIN_PASSWORD" "$HOST_IP" "$PANEL_PORT" > "$CREDENTIAL_FILE"
        chmod 600 "$CREDENTIAL_FILE"
        success "Generated a unique initial admin password and saved it to $CREDENTIAL_FILE"
    else
        systemctl stop "$APP_NAME" || true
        die "Could not secure the initial admin account. AquaPanel was stopped; inspect the database and retry password reset."
    fi
fi

echo ""
if [ "$HEALTH_OK" = "1" ]; then
    success "Health check passed: $CHECK_URL"
else
    warn "Health check did not answer yet."
    if [ "$USE_SYSTEMD" = "1" ] && command -v systemctl >/dev/null 2>&1; then
        warn "Inspect with:  systemctl status $APP_NAME   |   journalctl -u $APP_NAME -n 50"
        warn "Logs:          $LOG_DIR/$APP_NAME-stderr.log"
    fi
fi

echo -e "${C_BOLD}╔══════════════════════════════════════════════════════════╗${C_NC}"
echo -e "${C_BOLD}║   AquaPanel installation finished                        ║${C_NC}"
echo -e "${C_BOLD}╠══════════════════════════════════════════════════════════╣${C_NC}"
echo "║  Panel:   http://${HOST_IP}:${PANEL_PORT}"
if [ -n "$ADMIN_PASSWORD" ]; then
    echo "║  Login:   admin / generated password"
    echo "║  Credentials: $CREDENTIAL_FILE"
else
    echo "║  Login:   existing administrator credentials preserved"
fi
echo "║  Config:  $CONF_PATH"
echo "║  Data:    $DATA_DIR"
echo "║  Logs:    $LOG_DIR"
if [ "$USE_SYSTEMD" = "1" ] && command -v systemctl >/dev/null 2>&1; then
    echo "║  Service: systemctl {start|stop|restart|status} $APP_NAME"
fi
echo "║  CLI:     $APP_NAME {status|reset-password|update|uninstall|help}"
echo -e "${C_BOLD}╚══════════════════════════════════════════════════════════╝${C_NC}"
echo ""
log "Next steps:"
log "  1. Open http://${HOST_IP}:${PANEL_PORT} in your browser"
log "  2. Log in with admin / admin and change the password"
log "  3. Create inbounds and clients — subscriptions are served under /s"

exit 0
