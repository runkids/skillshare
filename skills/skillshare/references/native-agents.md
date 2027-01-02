# Native Agents

Use native agents for standalone Markdown agent definitions. They are separate from
skills (directories containing `SKILL.md`) and from MCP connection settings.

## Select the resource explicitly

```bash
skillshare install org/agents --kind agent --all
skillshare install org/agents --agent reviewer,tutor
skillshare list agents --json
skillshare check agents --json
skillshare check agents --exit-code   # exit 1 when an agent is not up to date
skillshare check agents reviewer -G team  # reviewer plus every agent in team/
skillshare check --all                # skills and agents in one run
skillshare update agents reviewer
skillshare update agents reviewer --merge  # keep local edits, merge upstream changes
skillshare collect agents claude --dry-run
skillshare sync agents --dry-run
skillshare sync agents
```

Add `-p` for project resources or `-g` for global resources. Install uses `--kind agent`
or `--agent`; resource-aware commands such as list, check, update, collect, and sync
accept positional `agents`. Do not assume every command has identical selectors.

`check agents` and `update agents` take names and `-G <group>` together and select every
agent either matches. A name or group that matches no agent exits 1 and nothing is
checked or updated.

Use `skillshare update agents <name> --force --dry-run` to preview which edits
would be discarded. Without `--dry-run`, `--force` restores the agent even when
upstream has not changed. For a tracked repository, commit or stash edits outside
the selection first. Git resets the whole checkout.

## Agents of a project

`install ... -p` lists each installed agent under `agents:` in `.skillshare/config.yaml` and
pins its version in `.skillshare/agents.lock.json`. Commit both and never edit the lock by
hand. After cloning, `install -p` clones the tracked agent repos at their locked commit and
installs agent files that are missing. `update agents --all -p` moves a pin; `uninstall agents -p`
removes the entry and the pin, also when nothing is installed on this machine.

Skillshare v0.38.10 and earlier drop `agents:` whenever they save the config. When the whole
list is missing, `install -p` or `update agents --all -p` writes it again and says so; commit that
change. "Not installed: _repo" means nobody recorded its source: install it again from its
source, or run `uninstall agents _repo -p`. "Installed here but not in config.yaml" means a
teammate removed or moved it, or that it is only on this machine: ask before uninstalling it.

## Sources, targets, and filters

Read `sources.agents` and each target's `agents` configuration before choosing paths.
Only targets with an agents path receive native agents. Configure filters with
`target <name> --add-agent-include` / `--add-agent-exclude`, and agent sync mode with
`--agent-mode`; see [targets.md](targets.md).

Agent discovery uses `.agentignore`. Toggle an agent without deleting its source:

```bash
skillshare disable reviewer --kind agent --dry-run
skillshare disable reviewer --kind agent
skillshare enable reviewer --kind agent
skillshare sync agents
```

If a name is ambiguous, use the listed relative path, such as `team/reviewer.md`.
An exact path takes precedence over a flattened name.
Choose disable or enable as requested, then sync. Quote patterns such as `'draft-*'`.

OpenCode can fail to start if an agent uses text or a list for `tools`, such as `tools: Read, Grep`. Without an extension, merge and copy warn and skip that agent for OpenCode. Agents with a `tools` mapping or no `tools` field still sync. Whole-folder symlink mode leaves the folder unchanged, so switch to merge or copy and sync again if a link already exposes the incompatible file.

Use `agents.extension` for agent conversion. The `opencode-agents` extension
rejects Claude tool restrictions. Keep a separate OpenCode variant with
`permission` and `targets: [opencode]`, and scope the original to Claude.

## Removal and recovery

```bash
skillshare uninstall agents reviewer --dry-run
skillshare uninstall agents reviewer
skillshare trash agents list --no-tui
skillshare trash agents restore reviewer
skillshare sync agents
```

Uninstall and restore are alternative operations, not a single sequence. Review the
selection before confirming removal. Source recovery uses agent trash; target recovery
uses `backup agents` / `restore agents <target>`. Project agent backup/restore also
supports `-p`. See [trash.md](trash.md) and [backup.md](backup.md).

A tracked agent repo is removed and restored as a whole: `uninstall agents _org`, then
`trash agents restore _org`. One agent of it is refused; disable that agent with
`skillshare disable <name> --kind agent` instead. A repo with uncommitted changes needs `--force`.

In global mode, `install -g` without a source also installs the recorded agents and tracked
agent repos that are missing, and never replaces what is there. To stop one from coming
back, use `uninstall agents <name> -g`; it also works after the files are gone. For
projects see [Agents of a project](#agents-of-a-project).
