#!/bin/bash
# Production entrypoint: populate UI cache from pre-built /ui-dist and
# initialise config if missing, then exec CMD.
set -e

if [ -d /ui-dist ] && [ -r /ui-version ] && [ -n "$HOME" ]; then
  ui_ver=$(cat /ui-version)
  if [ -n "$ui_ver" ]; then
    cache_dir="${XDG_CACHE_HOME:-$HOME/.cache}/skillshare/ui/${ui_ver}"
    if [ ! -f "$cache_dir/index.html" ]; then
      mkdir -p "$cache_dir"
      cp -r /ui-dist/. "$cache_dir/"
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
