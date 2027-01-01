#!/usr/bin/env bash
# Build a throwaway HOME whose Agents hold hooks from several writers, for looking at the
# dashboard's Hooks page. Run only inside the devcontainer.
#
#   demo-home.sh <dir> [full|new|broken]     build <dir>, which must not exist yet
#
# full:   Skillshare hooks (in place, waiting, disabled, in conflict, in a project), hooks
#         other programs wrote, scripts that are gone, and session logs with runs.
# new:    no hooks anywhere.
# broken: full, with one hook in a shape its Agent ignores, which holds every sync.
#
# Then: HOME=<dir> $HOOKS_BINARY ui -g --no-open --port 19420
set -euo pipefail

test -f /workspace/go.mod
H=${1:?usage: demo-home.sh <dir> [full|new|broken]}
KIND=${2:-full}
BIN=${HOOKS_BINARY:-/workspace/bin/skillshare}
test ! -e "$H"
unset CLAUDE_CONFIG_DIR CODEX_HOME COPILOT_HOME PI_CODING_AGENT_DIR SKILLSHARE_CONFIG XDG_CONFIG_HOME XDG_DATA_HOME XDG_STATE_HOME

C=$H/.config/skillshare
mkdir -p "$C/skills" "$H"/.claude/projects/demo "$H"/.codex "$H"/.copilot/hooks "$H"/.gemini "$H"/.pi/agent/extensions "$H"/.config/opencode/plugins
export HOME=$H
git config --global user.name demo
git config --global user.email demo@example.com
git config --global init.defaultBranch main
base() {
  printf 'source: %s/skills\ntargets:\n' "$C"
  printf '  %s: {}\n' claude codex copilot gemini pi opencode
}
if [ "$KIND" = new ]; then
  base > "$C/config.yaml"
  exit 0
fi

mkdir -p "$H/.claude/hooks" "$H/tools" "$H/work/shop-api"
git -C "$H/work/shop-api" init -q
cat > "$H/.claude/hooks/stop-check.sh" <<'SH'
#!/bin/sh
# Run the tests before the reply ends; ask for a fix when they fail.
git diff --quiet && exit 0
npm test --silent >/tmp/stop-check.log 2>&1 && exit 0
tail -n 20 /tmp/stop-check.log >&2
exit 2
SH
cat > "$H/.claude/settings.json" <<JSON
{
  "model": "opus",
  "hooks": {
    "SessionStart": [{ "hooks": [{ "type": "command", "command": "$H/tools/pane-status.sh start" }] }],
    "UserPromptSubmit": [{ "hooks": [{ "type": "command", "command": "indexer prompt-hook" }] }],
    "PostToolUse": [{ "hooks": [{ "type": "command", "command": "$H/tools/pane-status.sh tool" }] }],
    "Stop": [
      { "hooks": [{ "type": "command", "command": "$H/.claude/hooks/stop-check.sh" }] },
      { "hooks": [{ "type": "command", "command": "$H/tools/pane-status.sh stop" }] }
    ]
  }
}
JSON
printf '#!/bin/sh\n# Tell the terminal which state this pane is in.\ncat >/dev/null\nprintf "pane: %%s" "$1" >/dev/tty\n' > "$H/tools/pane-status.sh"
cat > "$H/.copilot/hooks/pane-status.json" <<JSON
{
  "version": 1,
  "hooks": {
    "sessionStart": [{ "type": "command", "bash": "$H/gone/pane-status.sh start" }],
    "preToolUse": [{ "type": "command", "bash": "$H/gone/pane-status.sh tool" }],
    "postToolUseFailure": [{ "type": "command", "bash": "$H/gone/pane-status.sh failed" }],
    "agentStop": [{ "type": "command", "bash": "$H/gone/pane-status.sh stop" }],
    "notification": [{ "type": "command", "bash": "$H/gone/pane-status.sh note" }]
  }
}
JSON
cat > "$H/.pi/agent/extensions/pane-spinner.ts" <<'TS'
import type { ExtensionAPI } from '@earendil-works/pi-coding-agent';

export default function (pi: ExtensionAPI) {
  pi.on('agent_start', (_event, ctx) => ctx.ui.setTitle('working'));
}
TS
cat > "$H/.config/opencode/plugins/pane-status.js" <<'JS'
export const PaneStatus = async () => ({ event: async () => {} });
JS
git config --global hook.lint.command 'make lint'
git config --global --add hook.lint.event pre-push

{
  base
  cat <<YAML
hooks:
  entries:
    format-on-edit:
      description: Format after every edit
      bindings:
        claude:
          events:
            PostToolUse:
              - matcher: Edit|Write
                hooks: [{ type: command, command: 'sh {files}/format.sh', timeout: 30 }]
          files:
            format.sh: |
              #!/bin/sh
              npx prettier --write . >/dev/null
        codex:
          events:
            Stop:
              - hooks: [{ type: command, command: make fmt }]
    guard-push:
      description: Stop a force push
      bindings:
        claude:
          events:
            PreToolUse:
              - matcher: Bash
                hooks: [{ type: command, command: guard-push }]
    no-wip:
      description: Refuse a WIP commit
      bindings:
        git:
          commands:
            no-wip: { command: check-wip, events: [pre-commit] }
    notify:
      description: Notify when the reply ends
      enabled: false
      bindings:
        claude:
          events:
            Stop:
              - hooks: [{ type: command, command: notify-send done }]
YAML
} > "$C/config.yaml"
"$BIN" sync hooks -g >/dev/null

# What changed after that sync: one waits, one was edited in the Agent's file.
cat >> "$C/config.yaml" <<YAML
    log-prompt:
      description: Keep a copy of what I send
      bindings:
        codex:
          events:
            UserPromptSubmit:
              - hooks: [{ type: command, command: log-prompt }]
        gemini:
          events:
            BeforeAgent:
              - hooks: [{ type: command, command: log-prompt }]
YAML
if [ "$KIND" = broken ]; then
  cat >> "$C/config.yaml" <<YAML
    session-note:
      description: Write a note when a conversation starts
      bindings:
        claude:
          events:
            SessionStart: [{ type: command, command: session-note }]
YAML
fi
cat >> "$C/config.yaml" <<YAML
  projects:
    $H/work/shop-api:
      entries:
        lint-api:
          description: Lint after every edit
          bindings:
            claude:
              events:
                PostToolUse:
                  - matcher: Edit|Write
                    hooks: [{ type: command, command: make lint }]
YAML
[ "${DEMO_CONFLICT:-1}" = 0 ] || sed -i 's/"command": "guard-push"/"command": "guard-push --allow-lease"/' "$H/.claude/settings.json"

# Seven days of runs, as Claude Code logs them.
python3 - "$H" <<'PY'
import datetime, json, random, sys
home = sys.argv[1]
random.seed(7)
now = datetime.datetime.now(datetime.timezone.utc)
stop = [f"{home}/.claude/hooks/stop-check.sh", f"{home}/tools/pane-status.sh stop"]
with open(f"{home}/.claude/projects/demo/s.jsonl", "w") as f:
    for day in range(7):
        for i in range(random.randint(4, 60)):
            at = (now - datetime.timedelta(days=day, minutes=i)).isoformat().replace("+00:00", "Z")
            f.write(json.dumps({"type": "system", "subtype": "stop_hook_summary", "uuid": f"{day}-{i}", "timestamp": at, "cwd": home,
                "hookInfos": [{"command": c, "durationMs": random.randint(8, 400)} for c in stop]}) + "\n")
PY
