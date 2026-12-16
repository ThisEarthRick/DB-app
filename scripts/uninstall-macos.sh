#!/usr/bin/env bash
set -euo pipefail

app_name="MCD-MLD Studio.app"
lsregister="/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"

remove_app() {
  local path="$1"
  [ -e "$path" ] || return 0
  local parent
  parent="$(dirname "$path")"
  if [ ! -w "$parent" ]; then
    echo "Cannot remove $path without administrator rights. Remove it in Finder." >&2
    return 0
  fi
  if [ -x "$lsregister" ]; then
    "$lsregister" -u "$path" >/dev/null 2>&1 || true
  fi
  rm -rf -- "$path"
  echo "Removed $path"
}

if [ "$#" -gt 0 ]; then
  remove_app "$1"
else
  remove_app "${HOME}/Applications/${app_name}"
  remove_app "/Applications/${app_name}"
fi

echo "User data was kept in ${HOME}/Library/Application Support/mcd-mld-studio"
