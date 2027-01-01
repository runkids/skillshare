#!/bin/bash
# Production entrypoint: populate UI cache from pre-built /ui-dist and
# initialise config if missing, then exec CMD.
set -e

ui_dist="${SKILLSHARE_UI_DIST_DIR:-/ui-dist}"
ui_version_file="${SKILLSHARE_UI_VERSION_FILE:-/ui-version}"
if [ -d "$ui_dist" ] && [ -r "$ui_version_file" ] && [ -n "$HOME" ]; then
  ui_ver=$(cat "$ui_version_file")
  if [ -n "$ui_ver" ]; then
    cache_dir="${XDG_CACHE_HOME:-$HOME/.cache}/skillshare/ui/${ui_ver}"
    if [ ! -f "$cache_dir/index.html" ]; then
      if ! mkdir -p "$cache_dir" || ! cp -r "$ui_dist/." "$cache_dir/"; then
        echo "Warning: failed to populate UI cache at $cache_dir; continuing" >&2
      fi
    fi
  fi
fi

config_path=${SKILLSHARE_CONFIG:-}
if [ -z "$config_path" ]; then
  # Go's filepath.Join cleans the base path without resolving symlinks.
  config_path=$(realpath -ms "${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/config.yaml")
fi
if [ ! -f "$config_path" ]; then
  echo "First run: initialising skillshare config..."
  skillshare init -g --no-copy --no-git --skill 2>/dev/null || true
fi

exec "$@"
