#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

out="dist/windows"
rm -rf "$out"
mkdir -p "$out"
arch="${GOARCH:-amd64}"
GOOS=windows GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o "$out/mcd-mld-studio.exe" .
echo "Built $out/mcd-mld-studio.exe"
