#!/usr/bin/env bash
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
if [ -x "$here/mcd-mld-studio" ] && [ -f "$here/mcd-mld-studio.desktop" ]; then
  src="$here"
else
  cd "$here/.."
  ./scripts/package-linux.sh
  src="$(pwd)/dist/linux"
fi

data_home="${XDG_DATA_HOME:-${HOME}/.local/share}"
bin_dir="${HOME}/.local/bin"
app_dir="${data_home}/applications"
icon_dir="${data_home}/icons/hicolor/scalable/apps"
mime_dir="${data_home}/mime"
mime_packages="${mime_dir}/packages"
mkdir -p "$bin_dir" "$app_dir" "$icon_dir" "$mime_packages"
install -m 755 "$src/mcd-mld-studio" "$bin_dir/mcd-mld-studio"
install -m 644 "$src/mcd-mld-studio.svg" "$icon_dir/mcd-mld-studio.svg"
install -m 644 "$src/mcd-mld-studio.xml" "$mime_packages/mcd-mld-studio.xml"
exec_path="${bin_dir}/mcd-mld-studio"
sed "s|^Exec=.*|Exec=\"${exec_path}\" %f|" \
  "$src/mcd-mld-studio.desktop" > "$app_dir/mcd-mld-studio.desktop"
chmod 644 "$app_dir/mcd-mld-studio.desktop"
if command -v update-mime-database >/dev/null 2>&1; then
  update-mime-database "$mime_dir" >/dev/null 2>&1 || true
fi
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$app_dir" >/dev/null 2>&1 || true
fi
if command -v xdg-mime >/dev/null 2>&1; then
  xdg-mime default mcd-mld-studio.desktop application/x-mcd-mld-loo >/dev/null 2>&1 || true
  xdg-mime default mcd-mld-studio.desktop application/sql >/dev/null 2>&1 || true
fi
echo "Installed MCD/MLD Studio in $bin_dir"
echo "Open MCD/MLD Studio from your app menu."
