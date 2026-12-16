#!/usr/bin/env bash
set -Eeuo pipefail

REPO_URL="https://github.com/S1rChips/AquaPanel.git"
REF="${AQUAPANEL_REF:-codex/safe-linux-installer}"
PORT="${AQUAPANEL_PORT:-5432}"
TOOLCHAIN_DIR="/opt/aquapanel/toolchains"
BUN_INSTALL="${BUN_INSTALL:-$TOOLCHAIN_DIR/bun}"
UPGRADE="${AQUAPANEL_UPGRADE:-0}"
WORK=""
trap 'if [ -n "$WORK" ]; then rm -rf "$WORK"; fi' EXIT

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

mkdir -p "$TOOLCHAIN_DIR"

go_is_usable() {
    local output major minor
    output="$("$1" version 2>/dev/null)" || return 1
    if [[ "$output" =~ go([0-9]+)\.([0-9]+) ]]; then
        major="${BASH_REMATCH[1]}"
        minor="${BASH_REMATCH[2]}"
        (( major > 1 || (major == 1 && minor >= 23) ))
    else
        return 1
    fi
}

GO_BIN=""
for candidate in "$(command -v go 2>/dev/null || true)" "$TOOLCHAIN_DIR"/go*/bin/go; do
    [ -n "$candidate" ] && [ -x "$candidate" ] || continue
    if go_is_usable "$candidate"; then
        GO_BIN="$candidate"
        break
    fi
done

BUN_BIN="$(command -v bun 2>/dev/null || true)"
if [ -z "$BUN_BIN" ]; then
    for candidate in "$BUN_INSTALL/bin/bun" "$HOME/.bun/bin/bun" /usr/local/bin/bun; do
        if [ -x "$candidate" ]; then
            BUN_BIN="$candidate"
            break
        fi
    done
fi

say "Checking system dependencies before running apt."
MISSING_PACKAGES=()
command -v curl >/dev/null 2>&1 || MISSING_PACKAGES+=(curl)
command -v git >/dev/null 2>&1 || MISSING_PACKAGES+=(git)
command -v tar >/dev/null 2>&1 || MISSING_PACKAGES+=(tar)
command -v gzip >/dev/null 2>&1 || MISSING_PACKAGES+=(gzip)
[ -s /etc/ssl/certs/ca-certificates.crt ] || MISSING_PACKAGES+=(ca-certificates)

if [ -z "$GO_BIN" ]; then
    command -v python3 >/dev/null 2>&1 || MISSING_PACKAGES+=(python3)
    command -v sha256sum >/dev/null 2>&1 || MISSING_PACKAGES+=(coreutils)
fi
if [ -z "$BUN_BIN" ]; then
    command -v unzip >/dev/null 2>&1 || MISSING_PACKAGES+=(unzip)
fi

if [ "${#MISSING_PACKAGES[@]}" -gt 0 ]; then
    UNIQUE_MISSING=()
    for package in "${MISSING_PACKAGES[@]}"; do
        found=0
        for existing in "${UNIQUE_MISSING[@]}"; do
            [ "$existing" = "$package" ] && found=1
        done
        [ "$found" -eq 1 ] || UNIQUE_MISSING+=("$package")
    done
    say "Missing packages: ${UNIQUE_MISSING[*]}. Updating apt only because dependencies are missing."
    export DEBIAN_FRONTEND=noninteractive
    apt-get update
    apt-get install -y --no-install-recommends "${UNIQUE_MISSING[@]}"
else
    say "All required system packages are already installed; skipping apt update and apt install."
fi

if [ -z "$GO_BIN" ]; then
    say "Go 1.23+ was not found. Resolving the latest stable official Go release."
    GO_METADATA="$(python3 - "$GOARCH" <<'PYGO'
import json, sys, urllib.request
arch = sys.argv[1]
url = "https://go.dev/dl/?mode=json"
request = urllib.request.Request(url, headers={"User-Agent": "AquaPanel-Installer/1.0"})
with urllib.request.urlopen(request, timeout=30) as response:
    releases = json.load(response)
for release in releases:
    if not release.get("stable"):
        continue
    for item in release.get("files", []):
        if item.get("os") == "linux" and item.get("arch") == arch and item.get("kind") == "archive":
            print(release["version"], item["filename"], item.get("sha256", ""), sep="\t")
            raise SystemExit(0)
raise SystemExit("No published stable Go archive found for linux/" + arch)
PYGO
)" || die "Could not retrieve official Go release metadata. Check outbound HTTPS access to go.dev."
    IFS=$'\t' read -r GO_VERSION GO_FILENAME GO_SHA256 <<< "$GO_METADATA"
    [[ "$GO_VERSION" =~ ^go[0-9]+\.[0-9]+(\.[0-9]+)?$ ]] || die "Invalid Go release metadata: $GO_VERSION"
    [[ "$GO_FILENAME" == "$GO_VERSION.linux-$GOARCH.tar.gz" ]] || die "Unexpected Go archive filename: $GO_FILENAME"
    [[ "$GO_SHA256" =~ ^[a-fA-F0-9]{64}$ ]] || die "Official Go metadata did not contain a valid SHA-256 checksum."

    GO_HOME="$TOOLCHAIN_DIR/$GO_VERSION"
    if [ ! -x "$GO_HOME/bin/go" ]; then
        WORK="$(mktemp -d /tmp/aquapanel-build.XXXXXX)"
        DOWNLOADED=0
        DOWNLOAD_URLS=(
            "https://dl.google.com/go/$GO_FILENAME"
            "https://go.dev/dl/$GO_FILENAME"
            "https://golang.google.cn/dl/$GO_FILENAME"
            "https://mirrors.nju.edu.cn/golang/$GO_FILENAME"
            "https://mirrors.hust.edu.cn/golang/$GO_FILENAME"
            "https://mirrors.aliyun.com/golang/$GO_FILENAME"
        )
        for url in "${DOWNLOAD_URLS[@]}"; do
            say "Trying Go archive mirror: $url"
            if curl --fail --location --retry 1 --connect-timeout 20 --max-time 900 "$url" -o "$WORK/go.tar.gz"; then
                DOWNLOADED=1
                break
            fi
            rm -f "$WORK/go.tar.gz"
            say "Download endpoint failed; trying the next mirror."
        done
        [ "$DOWNLOADED" -eq 1 ] || die "All official and mirror Go download endpoints failed for $GO_FILENAME. Check outbound HTTPS, DNS, and provider filtering."
        printf '%s  %s\n' "$GO_SHA256" "$WORK/go.tar.gz" | sha256sum -c - || die "Go archive SHA-256 verification failed."
        mkdir -p "$GO_HOME"
        tar -xzf "$WORK/go.tar.gz" -C "$GO_HOME" --strip-components=1
    fi
    GO_BIN="$GO_HOME/bin/go"
    [ -x "$GO_BIN" ] || die "Go installation failed."
    say "Using $("$GO_BIN" version)."
fi
export PATH="$(dirname "$GO_BIN"):$PATH"

if [ -z "$BUN_BIN" ]; then
    say "Bun was not found. Installing Bun only because it is missing."
    WORK="${WORK:-$(mktemp -d /tmp/aquapanel-build.XXXXXX)}"
    curl --fail --location --retry 3 https://bun.sh/install -o "$WORK/bun-install.sh" || die "Could not download the official Bun installer."
    BUN_INSTALL="$BUN_INSTALL" bash "$WORK/bun-install.sh"
    BUN_BIN="$BUN_INSTALL/bin/bun"
fi
[ -x "$BUN_BIN" ] || die "Bun installation failed."
export BUN_INSTALL
export PATH="$(dirname "$BUN_BIN"):$PATH"
say "Using Bun: $("$BUN_BIN" --version)"

WORK="${WORK:-$(mktemp -d /tmp/aquapanel-build.XXXXXX)}"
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
AQUAPANEL_PORT="${AQUAPANEL_PORT:-5432}" \
AQUAPANEL_SKIP_FIREWALL="${AQUAPANEL_SKIP_FIREWALL:-1}" \
AQUAPANEL_SKIP_XRAY="${AQUAPANEL_SKIP_XRAY:-1}" \
AQUAPANEL_INSTALL_NGINX_CONF="${AQUAPANEL_INSTALL_NGINX_CONF:-0}" \
bash "$WORK/bundle/install-full.sh"

say "Build and installation completed."
