#!/usr/bin/env bash
set -Eeuo pipefail

REPO_URL="https://github.com/S1rChips/AquaPanel.git"
REF="${AQUAPANEL_REF:-main}"
PORT="${AQUAPANEL_PORT:-5432}"
WORK="$(mktemp -d /tmp/aquapanel-build.XXXXXX)"
TOOLCHAIN_DIR="/opt/aquapanel/toolchains"
UPGRADE="${AQUAPANEL_UPGRADE:-0}"
trap 'rm -rf "$WORK"' EXIT

say() { printf '[AquaPanel] %s\n' "$*"; }
die() { printf '[AquaPanel] ERROR: %s\n' "$*" >&2; exit 1; }

if [ "$(id -u)" -ne 0 ]; then
    command -v sudo >/dev/null 2>&1 || die "Run as root or install sudo."
    exec sudo -E bash "$0"
fi

[ -r /etc/os-release ] || die "Cannot identify Linux distribution."
. /etc/os-release
case "$ID" in ubuntu|debian) ;; *) die "Supported distributions: Ubuntu 22.04+ and Debian 12+." ;; esac
if [ "$ID" = "ubuntu" ]; then
    dpkg --compare-versions "$VERSION_ID" ge 22.04 || die "Ubuntu 22.04 or newer is required."
else
    dpkg --compare-versions "$VERSION_ID" ge 12 || die "Debian 12 or newer is required."
fi

case "$(uname -m)" in
    x86_64|amd64) GOARCH="amd64" ;;
    aarch64|arm64) GOARCH="arm64" ;;
    *) die "Unsupported architecture: $(uname -m)" ;;
esac
case "$PORT" in ''|*[!0-9]*) die "AQUAPANEL_PORT must be a numeric TCP port." ;; esac
[ "$PORT" -ge 1 ] && [ "$PORT" -le 65535 ] || die "Port must be between 1 and 65535."

if [ -x /usr/local/bin/aquapanel ] && [ "$UPGRADE" != "1" ]; then
    die "AquaPanel is already installed. For an in-place binary upgrade, set AQUAPANEL_UPGRADE=1. Config and database will be preserved."
fi

export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y --no-install-recommends ca-certificates curl git tar gzip build-essential python3

mkdir -p "$TOOLCHAIN_DIR"
if ! command -v go >/dev/null 2>&1 || ! python3 -c 'import re,subprocess,sys; v=subprocess.check_output(["go","env","GOVERSION"],text=True).strip(); m=re.match(r"go(\d+)\.(\d+)",v); sys.exit(0 if m and (int(m.group(1)),int(m.group(2))) >= (1,23) else 1)' 2>/dev/null; then
    say "Installing an isolated current Go toolchain."
    GO_VERSION="$(curl -fsSL https://go.dev/VERSION?m=text | sed -n '1p')"
    [[ "$GO_VERSION" =~ ^go[0-9]+\.[0-9]+(\.[0-9]+)?$ ]] || die "Could not resolve the current Go release."
    GO_HOME="$TOOLCHAIN_DIR/$GO_VERSION"
    if [ ! -x "$GO_HOME/bin/go" ]; then
        curl -fsSL "https://go.dev/dl/$GO_VERSION.linux-$GOARCH.tar.gz" -o "$WORK/go.tar.gz"
        mkdir -p "$GO_HOME"
        tar -xzf "$WORK/go.tar.gz" -C "$GO_HOME" --strip-components=1
    fi
    export PATH="$GO_HOME/bin:$PATH"
fi

BUN_INSTALL="$TOOLCHAIN_DIR/bun"
export BUN_INSTALL
if [ ! -x "$BUN_INSTALL/bin/bun" ]; then
    say "Installing Bun into $BUN_INSTALL."
    curl -fsSL https://bun.sh/install | bash
fi
export PATH="$BUN_INSTALL/bin:$PATH"
command -v go >/dev/null 2>&1 || die "Go installation failed."
command -v bun >/dev/null 2>&1 || die "Bun installation failed."

say "Fetching AquaPanel source ($REF)."
git clone --depth 1 --branch "$REF" "$REPO_URL" "$WORK/source"
cd "$WORK/source"
VERSION="$(git describe --tags --always 2>/dev/null || git rev-parse --short HEAD)"
COMMIT="$(git rev-parse --short HEAD)"
BUILD_DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

say "Building frontend."
cd web
bun install --frozen-lockfile
bun run build
cd ..

say "Building Linux/$GOARCH backend."
go mod download
mkdir -p "$WORK/bundle"
CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" go build -trimpath \
    -ldflags="-X main.version=$VERSION -X main.commit=$COMMIT -X main.date=$BUILD_DATE" \
    -o "$WORK/bundle/aquapanel-linux-$GOARCH" ./cmd/aquapanel

cp scripts/install/install-full.sh "$WORK/bundle/install-full.sh"
cp scripts/install/nginx-aquapanel.conf "$WORK/bundle/nginx-aquapanel.conf"
chmod 0755 "$WORK/bundle/aquapanel-linux-$GOARCH" "$WORK/bundle/install-full.sh"

if [ "$UPGRADE" = "1" ] && [ -x /usr/local/bin/aquapanel ]; then
    cp -a /usr/local/bin/aquapanel "/usr/local/bin/aquapanel.backup.$(date +%Y%m%d%H%M%S)"
fi

say "Installing AquaPanel. Firewall, Nginx and existing Xray services are left unchanged by default."
AQUAPANEL_PORT="$PORT" \
AQUAPANEL_SKIP_FIREWALL="${AQUAPANEL_SKIP_FIREWALL:-1}" \
AQUAPANEL_SKIP_XRAY="${AQUAPANEL_SKIP_XRAY:-1}" \
AQUAPANEL_INSTALL_NGINX_CONF="${AQUAPANEL_INSTALL_NGINX_CONF:-0}" \
bash "$WORK/bundle/install-full.sh"

say "Build and installation completed."
