#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

out="dist/linux"
rm -rf "$out"
mkdir -p "$out"
arch="${GOARCH:-$(go env GOARCH)}"
GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$out/mcd-mld-studio" .
chmod 755 "$out/mcd-mld-studio"
install -m 644 packaging/linux/mcd-mld-studio.desktop "$out/mcd-mld-studio.desktop"
install -m 644 packaging/linux/mcd-mld-studio.svg "$out/mcd-mld-studio.svg"
install -m 644 packaging/linux/mcd-mld-studio.xml "$out/mcd-mld-studio.xml"
echo "Built $out/mcd-mld-studio"
