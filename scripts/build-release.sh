#!/usr/bin/env bash
# =============================================================================
# AquaPanel release packager
# -----------------------------------------------------------------------------
# Produces in build/:
#   aquapanel-<ver>-linux-amd64.install   self-extracting FULL installer (amd64)
#   aquapanel-<ver>-linux-arm64.install   self-extracting FULL installer (arm64)
#   aquapanel-<ver>-linux-amd64.tar.gz    plain archive (source + binary + scripts)
#   aquapanel-<ver>-linux-arm64.tar.gz
#   aquapanel-linux-amd64 / aquapanel-linux-arm64   raw static binaries
#
# Running a .install file extracts the payload and IMMEDIATELY performs the
# complete installation (panel + web UI + systemd service + xray + firewall).
# No Go, Bun, git or manual "run install.sh" step needed on the target.
# =============================================================================
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

APP="aquapanel"
VERSION="${1:-}"
if [ -z "$VERSION" ]; then
    VERSION="$(git describe --tags --always 2>/dev/null | sed 's/^v//' || true)"
fi
[ -n "$VERSION" ] || VERSION="1.0.4"
COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo none)"

BIN_AMD64="build/${APP}-linux-amd64"
BIN_ARM64="build/${APP}-linux-arm64"

[ -f "$BIN_AMD64" ] || { echo "Missing $BIN_AMD64 — run the backend build first"; exit 1; }
[ -f "$BIN_ARM64" ] || { echo "Missing $BIN_ARM64 — run the backend build first"; exit 1; }
[ -f "web/dist/index.html" ] || { echo "Missing web/dist — run the frontend build first"; exit 1; }

# Self-extracting installer header (identical for both arches).
# NOTE: after extraction it runs install-full.sh automatically; the package
# ships the pre-built binary so nothing needs to be compiled on the target.
make_installer() {
    local out="$1" arch="$2" ver="$3"
    cat > "$out" <<HEADER
#!/usr/bin/env bash
# =============================================================================
# AquaPanel v${ver} — Linux ${arch} self-extracting FULL installer
# =============================================================================
# Run it (bash AquaPanel-*.install or ./AquaPanel-*.install) and it will:
#   1. extract the payload
#   2. install the pre-built panel binary (web UI embedded — no build tools)
#   3. create the config, systemd service, directories and permissions
#   4. try to install Xray-core (skippable, panel UI can do it later)
#   5. open firewall ports, start the service and health-check it
# No Go / Bun / git required on the server. Re-run as root automatically.
# =============================================================================
set -euo pipefail

C_BLUE='\033[0;34m'; C_GREEN='\033[0;32m'; C_RED='\033[0;31m'; C_NC='\033[0m'
log()     { echo -e "\${C_BLUE}[INFO]\${C_NC} \$*"; }
success() { echo -e "\${C_GREEN}[OK]\${C_NC} \$*"; }
err()     { echo -e "\${C_RED}[ERROR]\${C_NC} \$*"; }

if [ "\$(id -u)" -ne 0 ]; then
    echo -e "\${C_BLUE}[INFO]\${C_NC} Not root — re-executing with sudo…"
    exec sudo -E bash "\$0" "\$@"
fi

WORK_DIR="\$(mktemp -d /tmp/${APP}-install.XXXXXX)"
cleanup() { rm -rf "\$WORK_DIR"; }
trap cleanup EXIT

echo ""
echo -e "\${C_BLUE}[INFO]\${C_NC} ┌─────────────────────────────────────────────┐"
echo -e "\${C_BLUE}[INFO]\${C_NC} │   AquaPanel v${ver} — installer (${arch})      │"
echo -e "\${C_BLUE}[INFO]\${C_NC} └─────────────────────────────────────────────┘"
log "Extracting payload…"
PAYLOAD_LINE="\$(awk '/^__PAYLOAD_BEGINS__/ { print NR + 1; exit 0; }' "\$0")"
tail -n +"\$PAYLOAD_LINE" "\$0" | tar -xzf - -C "\$WORK_DIR"
success "Payload extracted"

log "Starting full automatic installation…"
echo ""
if bash "\$WORK_DIR/install-full.sh"; then
    echo ""
    success "AquaPanel v${ver} is installed and running. Enjoy!"
else
    echo ""
    err "Installation failed. The payload is still available at: \$WORK_DIR"
    err "(kept for debugging — this copy is not auto-deleted)"
    trap - EXIT
    exit 1
fi
exit 0
__PAYLOAD_BEGINS__
HEADER
}

package_arch() {
    local arch="$1" bin="$2"
    local stage="build/install-${arch}"
    rm -rf "$stage"
    mkdir -p "$stage"

    # Pre-built static binary — target machine needs no toolchain
    cp "$bin" "$stage/${APP}-linux-${arch}"
    chmod 755 "$stage/${APP}-linux-${arch}"

    # Built frontend (kept for reference / custom builds)
    cp -r web/dist "$stage/web-dist"

    # Full tracked source tree for rebuilds and auditing
    mkdir -p "$stage/source"
    git archive --format=tar HEAD | tar -xf - -C "$stage/source"

    # All installer scripts
    cp -r scripts/install/* "$stage/"
    chmod +x "$stage"/*.sh "$stage/${APP}-cli" 2>/dev/null || true

    # Docs
    cp README.md LICENSE "$stage/" 2>/dev/null || true

    # Plain tar.gz
    local tgz="build/${APP}-${VERSION}-linux-${arch}.tar.gz"
    tar -czf "$tgz" -C "$stage" .
    echo "  -> $tgz ($(du -h "$tgz" | cut -f1))"

    # Self-extracting installer
    local inst="build/${APP}-${VERSION}-linux-${arch}.install"
    make_installer "$inst" "$arch" "$VERSION"
    cat "$tgz" >> "$inst"
    chmod +x "$inst"
    echo "  -> $inst ($(du -h "$inst" | cut -f1))"
}

echo "Packaging AquaPanel v$VERSION (commit $COMMIT)…"
package_arch amd64 "$BIN_AMD64"
package_arch arm64 "$BIN_ARM64"
echo ""
echo "Done. Deliverables in build/:"
ls -la build/*.install build/*.tar.gz build/aquapanel-linux-* 2>/dev/null || true
