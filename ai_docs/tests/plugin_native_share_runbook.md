# CLI E2E Runbook: Shared native plugin IDs

Validate that a Claude or Codex plugin installed from the Agent's own marketplace
can be shared as a native ID, and that another machine installs it only when approved.

**Origin**: #1190 — a new machine installed a marketplace plugin from source, because
shared config could only name a source or a local import.

## Scope

- `plugin import --share` writes `native:` and `marketplace:` in place of the source.
- A local or ref-pinned marketplace is refused (Claude and Codex).
- Without a terminal, `sync` skips a declared native ID until `--accept-native`.
- `--accept-native` adds a missing marketplace from `marketplace:`, then installs.
- A missing marketplace with no `marketplace:` blocks and names it.
- `list` and `check` show the native ID a machine still has to install.

## Environment

Run in the devcontainer. Install the real CLIs locally, not globally:

```bash
mkdir -p /tmp/skillshare-plugin-native-tools && cd /tmp/skillshare-plugin-native-tools
npm init -y >/dev/null && npm install --no-fund --no-audit @anthropic-ai/claude-code @openai/codex
cd /workspace && go build -o bin/skillshare ./cmd/skillshare
export PATH=/workspace/bin:/tmp/skillshare-plugin-native-tools/node_modules/.bin:$PATH
```

Each "machine" is its own HOME under `/tmp/n1190`. `machine` empties and sets up one,
`plugindecl` writes a fresh config whose only plugin is the given binding, and
`codexmarket` builds a local Codex marketplace `mk` with plugin `demo`:

```bash
machine() {
  rm -rf /tmp/n1190/$1
  export HOME=/tmp/n1190/$1 CODEX_HOME=/tmp/n1190/$1/.codex XDG_CONFIG_HOME=/tmp/n1190/$1/.config XDG_STATE_HOME=/tmp/n1190/$1/.local/state XDG_DATA_HOME=/tmp/n1190/$1/.local/share
  mkdir -p $CODEX_HOME $XDG_CONFIG_HOME && cd $HOME
  skillshare init --no-copy --all-targets --no-git --no-skill >/dev/null
}
plugindecl() { # plugindecl PACKAGE TARGET 'native: ID[, marketplace: SRC]'
  cfg=$XDG_CONFIG_HOME/skillshare/config.yaml
  sed -i '/^plugins:/,$d' $cfg
  printf 'plugins:\n  version: 2\n  packages:\n    %s:\n      bindings:\n        %s: {%s}\n' "$1" "$2" "$3" >> $cfg
}
codexmarket() { # codexmarket DIR
  mkdir -p $1/.agents/plugins $1/plugins/demo/.codex-plugin $1/plugins/demo/skills/hi
  echo '{"name":"mk","plugins":[{"name":"demo","source":{"source":"local","path":"./plugins/demo"}}]}' > $1/.agents/plugins/marketplace.json
  echo '{"name":"demo","version":"1.0.0","skills":"./skills"}' > $1/plugins/demo/.codex-plugin/plugin.json
  printf -- '---\nname: hi\ndescription: hi\n---\nhi\n' > $1/plugins/demo/skills/hi/SKILL.md
}
```

`plugindecl` first deletes any `plugins:` block, so running it twice leaves one.
Steps 1 and 2 need network access to GitHub. Every step can run on its own.

## Steps

### 1. Claude, machine A: share an installed plugin

```bash
machine a
claude plugin marketplace add anthropics/claude-plugins-official --scope user
claude plugin install code-review@claude-plugins-official --scope user
skillshare plugin import code-review@claude-plugins-official --from claude --name code-review --share --no-tui -g
grep -A9 '^plugins:' $XDG_CONFIG_HOME/skillshare/config.yaml
skillshare plugin sync --json -g
```

**Expected**:
- The config contains `native: code-review@claude-plugins-official` and `marketplace: anthropics/claude-plugins-official`, and no `source:` under `code-review`.
- jq: `.results[] | select(.name=="code-review") | .status` is `"unchanged"`.

### 2. Claude, machine B: approve the native install

```bash
machine b
plugindecl code-review claude 'native: code-review@claude-plugins-official, marketplace: anthropics/claude-plugins-official'
skillshare plugin sync --dry-run --json -g
skillshare plugin sync --accept-native --dry-run --json -g
skillshare plugin sync --accept-native --json -g
claude plugin list --json | jq -r '.[].id'
skillshare plugin sync --json -g
```

**Expected**:
- jq (first): `.changes[] | select(.name=="code-review") | [.action, .messageKey]` is `["skip","plugins.note.nativeApproval"]`.
- jq (second): `.changes[] | select(.name=="code-review") | [.action, .messageArgs.source]` is `["install","anthropics/claude-plugins-official"]`.
- jq (third): `.results[] | select(.name=="code-review") | .status` is `"installed"`.
- `claude plugin list` prints `code-review@claude-plugins-official`.
- jq (last): `.results[] | select(.name=="code-review") | .status` is `"unchanged"`.

### 3. Claude: missing marketplace without `marketplace:`

```bash
machine f
plugindecl code-review claude 'native: code-review@claude-plugins-official'
skillshare plugin list --no-tui -g | grep code-review
skillshare plugin check --json -g
skillshare plugin sync --accept-native --no-tui -g; echo "exit=$?"
```

**Expected**:
- `list` output contains `native install required; run skillshare plugin sync`.
- jq (check): `.changes[] | select(.name=="code-review") | [.action, .messageKey]` is `["native-check","plugins.note.nativeInstallRequired"]`.
- Sync output contains `Marketplace claude-plugins-official is not registered here` and `plugin changes are blocked`, and ends with `exit=1`.

### 4. Codex: local, Git and pinned marketplaces

```bash
machine d && codexmarket $HOME/m
codex plugin marketplace add $HOME/m --json && codex plugin add demo@mk --json
skillshare plugin import demo@mk --from codex --name demo --share --dry-run --no-tui -g; echo "exit=$?"
# Make Codex see the marketplace as a Git source without network access.
printf '[marketplaces.mk]\nsource_type = "git"\nsource = "https://github.com/acme/mk.git"\n\n[plugins."demo@mk"]\nenabled = true\n' > $CODEX_HOME/config.toml
mkdir -p $CODEX_HOME/.tmp/marketplaces/mk && cp -r $HOME/m/.agents $HOME/m/plugins $CODEX_HOME/.tmp/marketplaces/mk/
skillshare plugin import demo@mk --from codex --name demo --share --dry-run --json -g
printf '[marketplaces.mk]\nsource_type = "git"\nsource = "https://github.com/acme/mk.git"\nref = "v1"\n\n[plugins."demo@mk"]\nenabled = true\n' > $CODEX_HOME/config.toml
skillshare plugin import demo@mk --from codex --name demo --share --dry-run --no-tui -g; echo "exit=$?"
```

**Expected**:
- The first import output contains `marketplace mk is a local folder or pinned to a ref` and ends with `exit=1`.
- jq (Git): `.changes[] | select(.name=="demo") | .action` is `"import"`.
- The pinned import prints the same refusal and `exit=1`: Codex's list omits the ref, so Skillshare reads it from `config.toml`.

### 5. Codex, machine E: install from a registered marketplace

```bash
machine e && codexmarket $HOME/m
codex plugin marketplace add $HOME/m --json
plugindecl demo codex 'native: demo@mk'
skillshare plugin sync --dry-run --json -g
skillshare plugin sync --accept-native --json -g
codex plugin list --json | grep -c '"demo@mk"'
skillshare plugin sync --json -g
```

**Expected**:
- jq (first): `.changes[] | select(.name=="demo") | .messageKey` is `"plugins.note.nativeApproval"`.
- jq (second): `.results[] | select(.name=="demo") | .status` is `"installed"`.
- The count is at least 1.
- jq (last): `.results[] | select(.name=="demo") | .status` is `"unchanged"`.

### 6. Automated coverage

```bash
cd /workspace
go test ./internal/plugin -run 'Native|ImportShare' -count=1
go test ./tests/integration -run 'TestPluginSyncInstallsADeclaredNativeID|TestCompletion_PluginShare' -count=1
cd ui && pnpm exec vitest run src/api/plugins.test.ts src/components/plugins/pluginsFlow.test.ts
```

**Expected**: exit code 0 for each.

## Pass Criteria

- All steps marked PASS.
- No Claude or Codex command changes anything before an approved sync.
- `rm -rf /tmp/n1190` removes everything the runbook created.
