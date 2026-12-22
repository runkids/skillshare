# Feature Proposal: Use a CLI's own skill installer as a source

## Problem

Some CLIs ship a skill that matches the installed version. `yaak agent install` writes `use-yaak` into agent folders that Yaak picks. `skillshare collect` and `sync` then move it into the source and link it into the targets. After a Yaak upgrade that copy is stale, and nothing says so. Issue [#1500](https://github.com/runkids/skillshare/issues/1500) reproduced this on v0.38.8 with Yaak 2026.9.1, using an edited version stamp to stand in for the older copy:

| Command | Result today |
| --- | --- |
| `skillshare check -g` | `No tracked repositories or updatable skills found` |
| `skillshare update --all -g` | `Nothing to update` |
| `yaak agent install` again | Writes through the links: the skill is current but unaudited, and also lands in unmanaged `~/.codex/skills` |

There is a workaround: run the installer into a folder you keep, then `skillshare install <folder>/<skill>`. Existing tests show `check` and `update` following such a folder; I haven't run it with real installer output. You must still remember to rerun it, and a machine without the folder gets an error.

## Proposed Solution

Record the installer command as the skill's source. Flag names and wording are suggestions:

```sh
skillshare install --from-command "yaak agent install" --skill use-yaak -g
# shows the command, says it runs with your permissions, asks, audits, installs
skillshare check -g            # after a Yaak upgrade: use-yaak has an update available
skillshare update use-yaak -g  # reruns the command, audits, replaces the source copy
```

Metadata and config record `command:yaak agent install#skill=use-yaak`.

**Approval.** Skillshare asks before the first run of each exact command on each machine, and again if the command changes. `--yes`, `--json` and a non-terminal never approve, and `--dry-run` runs nothing. Restoring from a shared or project config asks too, and `--frozen` never runs a command.

**Check and update.** `check` runs an approved command once, compares the result and never asks. For an unapproved command it shows the skill with the reason. `update <name>` may ask; `--all` and `--group` skip unapproved commands. If the CLI is missing, the command fails or the audit blocks the result, the current copy stays and Skillshare says why. Local edits are reported, and `--force` replaces them. Rerunning the installer by hand through the links counts as a local edit.

**Machines without the CLI.** Restoring from config skips the skill with one line and is not a failure. An include filter naming it no longer warns that it "matches no skill in the source".

**Dashboard.** The Update page runs commands already approved in a terminal. Others show an error with the reason. It cannot add or approve a command.

**Running the command.** Skillshare splits the command without a shell, applies a timeout, and uses a temporary home with a mostly empty environment. It then deletes that home. This points a cooperative installer away from real agent folders. It does not confine the command, which can still write anywhere the user can.

What I measured on macOS:

- Yaak 2026.9.1 wrote `use-yaak` into a temporary home, with or without a `.claude` folder there.
- roborev v0.79.0 wrote nothing without an agent folder and 13 skills with `.claude`, so the temporary home needs an empty `.claude`. I ran `roborev skills install`; it is deprecated, so use `roborev agent skills install`.
- Changing `HOME` alone is not enough. With `CLAUDE_CONFIG_DIR` set, roborev and msgvault wrote all their skills to that folder and none to the temporary home. Skillshare should therefore pass only `PATH` and a few temp, locale, proxy and Windows system variables.
- My `yaak` wraps `npx`, so a fresh home downloads the package again.

From help text only: roborev and msgvault also honor `CODEX_HOME`, and `ardia skills install` writes two skills. I did not run Ardia, or try version-manager shims that need the real home.

An already collected copy needs `--force` once to switch to the command source. Existing metadata needs no migration. Hub drafts report a command source as a problem, as they do a local one.

## Alternatives Considered

- **Keep the workaround:** needs no code, but leaves the manual rerun and the error on other machines.
- **Only record the command:** `check` and `update` name the command to run and Skillshare runs nothing. This is the issue's smaller version. It can't tell whether the skill is stale, and a rerun still skips the audit.
- **Track the CLI's repository:** follows the default branch instead of the installed version, and Yaak's tracked skill keeps the placeholder `__YAAK_CLI_VERSION__`.
- **Rely on `--path` or `--dir`:** both worked for roborev and msgvault, but I know of no Yaak equivalent.

## Scope

- [x] Large (10+ files across install, check, update, the dashboard API, tests and documentation)

## Open Questions

1. **Is removing the manual rerun worth running commands at all?** I recommend yes, with approval, because only running the installer shows that a skill is stale. Recording the command alone is the fallback.
2. **Should `check` run the command, or only name it?** I recommend running approved ones. The missing notice is the main problem, and `check` already fetches archives to compare them.
3. **Should the dashboard run approved commands?** I recommend yes, under the same approval as the CLI, so both show the same state.
4. **Should scripts and CI be able to approve?** I recommend no at first. A flag that approves could let a shared config run a command nobody read.
5. **Is approval per command, or per project too?** I recommend per command for the machine, because it runs in a temporary home, not in a project.
6. **What if machines share a source through Git but have different CLI versions?** Each `update` overwrites the other's copy. I recommend documenting that; upgrading the CLIs together avoids it.
7. **What about CLIs with a different skill per agent?** roborev's help describes these. I recommend installing the Claude version for every target, saying so, and leaving variants to #648.
