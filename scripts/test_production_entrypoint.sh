#!/usr/bin/env bash
# Check the production entrypoint without building an image.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'chmod -R u+w "$tmp" 2>/dev/null || true; rm -rf "$tmp"' EXIT
mkdir -p "$tmp/bin" "$tmp/home" "$tmp/xdg/skillshare" "$tmp/custom" "$tmp/ui-dist" "$tmp/ro-home"
printf '<html>ok</html>\n' > "$tmp/ui-dist/index.html"
printf '1.2.3\n' > "$tmp/ui-version"
cat > "$tmp/bin/skillshare" <<'EOF'
#!/usr/bin/env bash
if [[ "${1:-}" == "version" ]]; then
  printf 'skillshare 1.2.3\n'
  exit 0
fi
printf '%s\n' "$*" > "$INIT_LOG"
printf '%s\n' "${SKILLSHARE_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/skillshare/config.yaml}" >> "$INIT_LOG"
EOF
chmod +x "$tmp/bin/skillshare"

run_case() {
  local expected=$1 path=$2
  shift 2
  rm -f "$tmp/init.log"
  env -u SKILLSHARE_CONFIG -u XDG_CONFIG_HOME -u XDG_CACHE_HOME HOME="$tmp/home" PATH="$tmp/bin:$PATH" \
    INIT_LOG="$tmp/init.log" "$@" bash "$root/docker/production/entrypoint.sh" true
  if [[ "$expected" == init ]]; then
    [[ -f "$tmp/init.log" ]] && [[ $(sed -n '1p' "$tmp/init.log") == 'init -g --no-copy --no-git --skill' ]] && \
      [[ $(sed -n '2p' "$tmp/init.log") == "$path" ]] || { echo "Expected init at $path" >&2; exit 1; }
  else
    [[ ! -e "$tmp/init.log" ]] || { echo "Unexpected init for $path" >&2; exit 1; }
  fi
}

run_case init "$tmp/home/.config/skillshare/config.yaml"
touch "$tmp/custom/config.yaml"
run_case skip "$tmp/custom/config.yaml" SKILLSHARE_CONFIG="$tmp/custom/config.yaml"
run_case init "$tmp/custom/missing.yaml" SKILLSHARE_CONFIG="$tmp/custom/missing.yaml"
touch "$tmp/xdg/skillshare/config.yaml"
run_case skip "$tmp/xdg/skillshare/config.yaml" XDG_CONFIG_HOME="$tmp/xdg"
run_case init "$tmp/custom/missing.yaml" SKILLSHARE_CONFIG="$tmp/custom/missing.yaml" XDG_CONFIG_HOME="$tmp/xdg"
run_case init "$tmp/missing-xdg/skillshare/config.yaml" XDG_CONFIG_HOME="$tmp/missing-xdg"
mkdir -p "$tmp/home/.config/skillshare" "$tmp/other/child"
touch "$tmp/home/.config/skillshare/config.yaml"
run_case init "$tmp/missing-xdg/skillshare/config.yaml" XDG_CONFIG_HOME="$tmp/missing-xdg"
run_case skip "$tmp/custom/config.yaml" SKILLSHARE_CONFIG="$tmp/custom/config.yaml" XDG_CONFIG_HOME="$tmp/missing-xdg"
ln -s "$tmp/other/child" "$tmp/xdg/link"
run_case skip "$tmp/xdg/link/../skillshare/config.yaml" XDG_CONFIG_HOME="$tmp/xdg/link/.."

# Writable home populates the UI cache from bundled dist.
env -u SKILLSHARE_CONFIG -u XDG_CONFIG_HOME -u XDG_CACHE_HOME \
  HOME="$tmp/home" PATH="$tmp/bin:$PATH" INIT_LOG="$tmp/init.log" \
  SKILLSHARE_UI_DIST_DIR="$tmp/ui-dist" SKILLSHARE_UI_VERSION_FILE="$tmp/ui-version" \
  bash "$root/docker/production/entrypoint.sh" true
[[ -f "$tmp/home/.cache/skillshare/ui/1.2.3/index.html" ]] || { echo "Expected UI cache to be populated" >&2; exit 1; }

# Read-only / non-writable home warns to stderr and still runs the target command.
if [[ $(id -u) -eq 0 ]]; then
  touch "$tmp/ro-home/.cache"
fi
chmod 555 "$tmp/ro-home"
out=$(env -u SKILLSHARE_CONFIG -u XDG_CONFIG_HOME -u XDG_CACHE_HOME \
  HOME="$tmp/ro-home" PATH="$tmp/bin:$PATH" INIT_LOG="$tmp/init.log" \
  SKILLSHARE_CONFIG="$tmp/custom/config.yaml" \
  SKILLSHARE_UI_DIST_DIR="$tmp/ui-dist" SKILLSHARE_UI_VERSION_FILE="$tmp/ui-version" \
  bash "$root/docker/production/entrypoint.sh" skillshare version 2>"$tmp/ro.err")
[[ "$out" == "skillshare 1.2.3" ]] || { echo "Expected skillshare version output on read-only home, got: $out" >&2; exit 1; }
grep -qi "warning" "$tmp/ro.err" || { echo "Expected warning on stderr for read-only home" >&2; exit 1; }
[[ ! -f "$tmp/ro-home/.cache/skillshare/ui/1.2.3/index.html" ]] || { echo "Unexpected UI cache in read-only home" >&2; exit 1; }

echo "Production entrypoint config checks passed"
