#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

out="dist/MCD-MLD Studio.app"
rm -rf "$out"
mkdir -p "$out/Contents/MacOS"
arch="${GOARCH:-$(go env GOARCH)}"
GOOS=darwin GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$out/Contents/MacOS/mcd-mld-studio" .
install -m 644 packaging/macos/Info.plist "$out/Contents/Info.plist"
chmod 755 "$out/Contents/MacOS/mcd-mld-studio"
if command -v codesign >/dev/null 2>&1; then
  codesign --force --sign - "$out"
fi
echo "Built $out"
