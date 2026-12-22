# Feature Proposal: Use a CLI's own skill installer as a source

## Problem

Some CLIs ship a skill that matches the installed version. `yaak agent install` writes `use-yaak` into agent folders that Yaak picks. You can bring it into Skillshare with `collect`, but after a Yaak upgrade the copy is stale and nothing says so. Issue [#1500](https://github.com/runkids/skillshare/issues/1500) reproduced this on v0.38.8 with Yaak 2026.9.1, with an edited version stamp standing in for an older copy:

| Command | Result today |
| --- | --- |
| `skillshare check -g` | `No tracked repositories or updatable skills found` |
| `skillshare update --all -g` | `Nothing to update` |
| `yaak agent install` again | Writes through Skillshare's links: the skill is current but unaudited, and also lands in the unmanaged `~/.codex/skills` |

There is a workaround: run the installer into a folder you keep, then `skillshare install <folder>/<skill>`. Existing tests show `check` and `update` following such a folder; I haven't tried it with real installer output. You must still rerun the installer yourself, and a machine without the folder gets an error.

## Proposed Solution

Let Skillshare remember the installer command for a skill. It runs the command, audits the skill it writes and copies that into the source. The flag name and wording are suggestions:

```sh
skillshare install --from-command --skill use-yaak -g -- yaak agent install
# shows the command, asks, runs it, audits, installs
skillshare check -g            # after a Yaak upgrade: use-yaak has an update available
skillshare update use-yaak -g  # reruns the command, audits, replaces the source copy
```

Everything after `--` is the command, as in `skillshare mcp add`. Skillshare runs it without a shell.

**One local record.** The command, its approval and the hashes of the installed files go in one file in Skillshare's local state folder, where the registry of local projects already lives. Git never carries it, and `config.yaml` and `.metadata.json` don't change. Only the global source can use commands. So a cloned repository can't choose a program to run, the same rule [#1562](https://github.com/runkids/skillshare/pull/1562) proposes for hook generators. If the file is lost, run the same `install` again. Other machines receive the skill through Git, as they do a collected skill today, and run nothing.

**Approval.** Skillshare shows the command's words and the program path it found on `PATH`, and says the command runs with your permissions. Approval covers both, so a change to either asks again. The program must be a plain name, and relative `PATH` entries are ignored.

**Check and update.** `check` runs each approved command, compares the output with the source and never asks. `update <name>` may ask; `update --all` skips unapproved commands and says so. If the CLI is missing, the command fails, the skill isn't in the output or the audit blocks it, the current copy stays and Skillshare says why.

**Existing copies and local edits.** `install` and `update` share one rule. A source copy that matches the output is audited and recorded. One that still matches the recorded hashes is replaced. Any other copy needs `--force`, including a stale collected one. A skill that already has another install source must be uninstalled first. `move` carries the record along, and `uninstall` deletes it.

**Running it.** The command runs in a new temporary home with an empty `.claude` folder, which Skillshare deletes afterward. Skillshare reads the skill from `.claude/skills` or `.agents/skills` there; if both have it and the copies differ, that is an error. Every target gets that one version; per-agent variants stay with #648. After three minutes it stops the command and its child processes. This keeps a cooperative installer away from real agent folders, but the command can still write anywhere you can.

**Dashboard.** The Update page runs approved commands and shows why others were skipped, but can't add or approve one.

**Tried on macOS.** Yaak 2026.9.1 wrote `use-yaak` into a temporary home. roborev v0.79.0 wrote nothing without an agent folder and 13 skills with `.claude`. Changing `HOME` alone is not enough: with `CLAUDE_CONFIG_DIR` set, roborev and msgvault wrote their skills there and none to the temporary home. So Skillshare should pass only `PATH`, the redirected home folders and a few system variables such as locale and proxy.

From help text only: roborev and msgvault also honor `CODEX_HOME`, and `ardia skills install` writes two skills. I haven't tried Ardia, Windows, or version managers that need the real home.

## Alternatives Considered

- **Only record the command:** `check` and `update` name the command, and you run it. This is the issue's smaller version. It can't tell whether the skill is stale, and a rerun still skips the audit.
- **Share the command through the repository or project config:** teammates would get it automatically, but would have to approve commands someone else chose.
- **Track the CLI's repository:** follows the default branch instead of the installed version, and Yaak's tracked skill keeps the placeholder `__YAAK_CLI_VERSION__`.

## Scope

- [x] Large (10+ files across install, check, update, move, uninstall, the dashboard, tests and documentation)

## Open Questions

1. **Is removing the manual rerun worth running commands at all?** I recommend yes, because only running the installer shows that a skill is stale. Recording the command alone is the fallback.
2. **Should `check` run the command, or only name it?** I recommend running approved ones. `check` already downloads archives to compare them.
3. **Should scripts and CI be able to approve?** Not at first. A flag that approves could run a command nobody read.
4. **What if machines sharing a source have different CLI versions?** They would overwrite each other's copy. Record the command on one machine, or upgrade the CLIs together.
