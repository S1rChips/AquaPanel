#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERSION="${1:-}"
cd "$ROOT"

command -v go >/dev/null 2>&1 || { echo "Go 1.23+ is required"; exit 1; }
command -v bun >/dev/null 2>&1 || { echo "Bun is required"; exit 1; }
go version

if [ -z "$VERSION" ]; then
    VERSION="$(git describe --tags --always 2>/dev/null || git rev-parse --short HEAD)"
fi
COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo local)"
BUILD_DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

echo "Building AquaPanel web UI..."
cd "$ROOT/web"
bun install --frozen-lockfile
bun run build
cd "$ROOT"

go mod download
mkdir -p build
for ARCH in amd64 arm64; do
    echo "Building Linux/$ARCH..."
    CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" go build -trimpath \
        -ldflags="-X main.version=$VERSION -X main.commit=$COMMIT -X main.date=$BUILD_DATE" \
        -o "build/aquapanel-linux-$ARCH" ./cmd/aquapanel
done

bash scripts/build-release.sh "$VERSION"
echo "Installer artifacts are available under: $ROOT/build/"
ls -lh build/*.install build/*.tar.gz
