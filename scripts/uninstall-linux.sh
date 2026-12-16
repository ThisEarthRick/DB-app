#!/usr/bin/env bash
set -euo pipefail

data_home="${XDG_DATA_HOME:-${HOME}/.local/share}"
config_home="${XDG_CONFIG_HOME:-${HOME}/.config}"
bin_file="${HOME}/.local/bin/mcd-mld-studio"
app_file="${data_home}/applications/mcd-mld-studio.desktop"
icon_file="${data_home}/icons/hicolor/scalable/apps/mcd-mld-studio.svg"
mime_file="${data_home}/mime/packages/mcd-mld-studio.xml"
app_dir="$(dirname "$app_file")"
mime_dir="${data_home}/mime"

clean_mimeapps() {
  local file="$1"
  [ -f "$file" ] || return 0
  local tmp="${file}.tmp.$$"
  awk '
    {
      line = $0
      if (index(line, "mcd-mld-studio.desktop") > 0) {
        eq = index(line, "=")
        if (eq > 0) {
          key = substr(line, 1, eq)
          value = substr(line, eq + 1)
          count = split(value, parts, ";")
          out = ""
          for (i = 1; i <= count; i++) {
            if (parts[i] != "" && parts[i] != "mcd-mld-studio.desktop") {
              out = out (out == "" ? "" : ";") parts[i]
            }
          }
          if (out == "") { next }
          line = key out
        }
      }
      print line
    }
  ' "$file" > "$tmp"
  if cmp -s "$file" "$tmp"; then
    rm -f "$tmp"
  else
    mv "$tmp" "$file"
    echo "Removed MCD/MLD Studio defaults from $file"
  fi
}

for file in "$bin_file" "$app_file" "$icon_file" "$mime_file"; do
  if [ -e "$file" ]; then
    rm -f "$file"
    echo "Removed $file"
  fi
done

clean_mimeapps "${config_home}/mimeapps.list"
clean_mimeapps "${data_home}/applications/mimeapps.list"

if command -v update-mime-database >/dev/null 2>&1 && [ -d "$mime_dir" ]; then
  update-mime-database "$mime_dir" >/dev/null 2>&1 || true
fi
if command -v update-desktop-database >/dev/null 2>&1 && [ -d "$app_dir" ]; then
  update-desktop-database "$app_dir" >/dev/null 2>&1 || true
fi

echo "User data was kept in ${config_home}/mcd-mld-studio"
