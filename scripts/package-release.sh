#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if ! command -v zip >/dev/null 2>&1; then
  echo "Need the zip command to build release archives." >&2
  exit 1
fi

out="dist/release"
rm -rf "$out"
mkdir -p "$out"

./scripts/package-linux.sh
./scripts/package-linux-deb.sh
./scripts/package-macos.sh
./scripts/package-windows.sh

install -m 755 scripts/install-linux.sh scripts/uninstall-linux.sh dist/linux/
tar -czf "$out/mcd-mld-studio-linux.tar.gz" \
  -C dist/linux \
  mcd-mld-studio mcd-mld-studio.desktop mcd-mld-studio.svg mcd-mld-studio.xml \
  install-linux.sh uninstall-linux.sh
(cd dist && zip -qr "release/mcd-mld-studio-macos.zip" "MCD-MLD Studio.app")
zip -qj "$out/mcd-mld-studio-windows.zip" \
  dist/windows/mcd-mld-studio.exe \
  scripts/install-windows.ps1 scripts/uninstall-windows.ps1 \
  scripts/install-windows.bat scripts/uninstall-windows.bat

echo "Built release archives in $out:"
for file in "$out"/*; do
  echo "  $file"
done
