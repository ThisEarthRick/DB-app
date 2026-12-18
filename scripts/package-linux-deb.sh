#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

if [ ! -x dist/linux/mcd-mld-studio ]; then
  ./scripts/package-linux.sh
fi

if ! command -v dpkg-deb >/dev/null 2>&1; then
  echo "Need the dpkg-deb command to build the Linux package." >&2
  exit 1
fi

version="${VERSION:-$(awk '/CFBundleShortVersionString/{getline; gsub(/.*<string>|<\/string>.*/, ""); print; exit}' packaging/macos/Info.plist)}"
version="${version#v}"
version="${version:-1.0.0}"

arch="${GOARCH:-$(go env GOARCH)}"
case "$arch" in
  amd64) deb_arch="amd64" ;;
  arm64) deb_arch="arm64" ;;
  386) deb_arch="i386" ;;
  arm) deb_arch="armhf" ;;
  *) deb_arch="$arch" ;;
esac

pkg="dist/deb/mcd-mld-studio"
rm -rf dist/deb
mkdir -p "$pkg/DEBIAN" \
  "$pkg/usr/bin" \
  "$pkg/usr/share/applications" \
  "$pkg/usr/share/icons/hicolor/scalable/apps" \
  "$pkg/usr/share/mime/packages"
install -m 755 dist/linux/mcd-mld-studio "$pkg/usr/bin/mcd-mld-studio"
install -m 644 packaging/linux/mcd-mld-studio.desktop "$pkg/usr/share/applications/mcd-mld-studio.desktop"
install -m 644 packaging/linux/mcd-mld-studio.svg "$pkg/usr/share/icons/hicolor/scalable/apps/mcd-mld-studio.svg"
install -m 644 packaging/linux/mcd-mld-studio.xml "$pkg/usr/share/mime/packages/mcd-mld-studio.xml"

cat > "$pkg/DEBIAN/control" <<EOF
Package: mcd-mld-studio
Version: ${version}
Section: devel
Priority: optional
Architecture: ${deb_arch}
Maintainer: MCD/MLD Studio <leandro092005@gmail.com>
Installed-Size: $(du -sk "$pkg/usr" | cut -f1)
Description: MCD/MLD Studio
 Desktop app for data models. Draw MCD and MLD models, import and export
 schemas and SQL scripts.
EOF

cat > "$pkg/DEBIAN/postinst" <<'EOF'
#!/bin/sh
set -e
if command -v update-mime-database >/dev/null 2>&1; then
  update-mime-database /usr/share/mime >/dev/null 2>&1 || true
fi
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database /usr/share/applications >/dev/null 2>&1 || true
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -q /usr/share/icons/hicolor >/dev/null 2>&1 || true
fi
exit 0
EOF

cat > "$pkg/DEBIAN/postrm" <<'EOF'
#!/bin/sh
set -e
if command -v update-mime-database >/dev/null 2>&1; then
  update-mime-database /usr/share/mime >/dev/null 2>&1 || true
fi
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database /usr/share/applications >/dev/null 2>&1 || true
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -q /usr/share/icons/hicolor >/dev/null 2>&1 || true
fi
exit 0
EOF
chmod 755 "$pkg/DEBIAN/postinst" "$pkg/DEBIAN/postrm"

mkdir -p dist/release
dpkg-deb --build --root-owner-group "$pkg" "dist/release/mcd-mld-studio-linux.deb"
echo "Built dist/release/mcd-mld-studio-linux.deb"
