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

Let this machine's global config name the installer command for a skill. Skillshare runs it, audits the skill it writes and copies that into the source. Flag names, the config key and wording are suggestions:

```sh
skillshare install --from-command "yaak agent install" --skill use-yaak -g
# shows the command, says it runs with your permissions, asks, audits, installs
skillshare check -g            # after a Yaak upgrade: use-yaak has an update available
skillshare update use-yaak -g  # reruns the command, audits, replaces the source copy
```

**Where it is recorded.** Only the global `config.yaml` names the command, as a list of words such as `command_skills: {use-yaak: [yaak, agent, install]}`, and `push` and `pull` never carry that file. The source's `.metadata.json` records the skill's file hashes and no command. Project mode refuses `--from-command`, and a project config cannot name one. So a cloned repository can't choose a program to run, the same rule [#1562](https://github.com/runkids/skillshare/pull/1562) proposes for hook generators.

**Other machines.** They receive the refreshed skill through Git like any other and run nothing. To refresh it there too, run the same `install` once on that machine. Restoring skills never runs a command. It skips a record that has only hashes and no folder.

**Approval.** Only `install --from-command`, `check` and `update` run a command, after you approve its exact words on that machine. Approvals are stored outside the config, because people share `config.yaml` through dotfiles. A changed command needs approval again. `--yes`, `--json` and a non-terminal never approve, and `--dry-run` runs nothing.

**Check and update.** `check` runs each approved command once, compares the result and never asks. For an unapproved command it shows the skill with the reason. `update <name>` may ask; `--all` and `--group` skip unapproved commands. If the source copy and its recorded hashes match the output, `update` says nothing changed. If the CLI is missing, the command fails, the skill is not in its output or the audit blocks it, the current copy stays and Skillshare says why.

**Local edits.** A local edit is a copy that differs from both the recorded hashes and the command's new output. `update` reports it, and `--force` replaces it. A copy that already matches the output is not a local edit, for example after rerunning the installer by hand: `update` audits it and records it as current. A collected copy has no recorded hashes, so it needs `--force` once unless it matches.

**Dashboard.** The Update page runs commands already approved in a terminal and shows the reason for others. It cannot add or approve one.

**Reading the command.** Skillshare splits the words at spaces, and single or double quotes keep words together. There is no shell and no expansion, and a backslash is an ordinary character. It refuses an unclosed quote, a control character, a leading `NAME=value`, and unquoted `|`, `&`, `;`, `<`, `>`, `$`, `(`, `)` or backquote. The first word must be a program name without a path. Skillshare looks it up on `PATH`, ignores relative `PATH` entries, and shows the path it found when it asks.

**Running it.** The command runs in a new temporary home, not the current directory, so the same approved words don't pick up a project's file. Skillshare deletes that home afterward. After three minutes it stops the command and the child processes it started. On Windows it points `USERPROFILE`, `HOMEDRIVE`, `HOMEPATH`, `APPDATA` and `LOCALAPPDATA` into the temporary home as well as `HOME`. This keeps a cooperative installer away from real agent folders. It does not confine the command, which can still write anywhere the user can.

What I measured on macOS:

- Yaak 2026.9.1 wrote `use-yaak` into a temporary home, with or without a `.claude` folder there. My `yaak` wraps `npx`, so a fresh home downloads the package again.
- roborev v0.79.0 wrote nothing without an agent folder and 13 skills with `.claude`, so the temporary home needs an empty `.claude`. I ran `roborev skills install`; it is deprecated, so use `roborev agent skills install`.
- Changing `HOME` alone is not enough. With `CLAUDE_CONFIG_DIR` set, roborev and msgvault wrote all their skills to that folder and none to the temporary home. Skillshare should therefore pass only `PATH`, the redirected folders and a few temp, locale, proxy and Windows system variables.

From help text only: roborev and msgvault also honor `CODEX_HOME`, and `ardia skills install` writes two skills. I did not run Ardia, or try Windows or version-manager shims that need the real home.

**Older versions.** An older Skillshare ignores the new config key when it reads the file, and drops it the next time it saves the file. It also removes the hashes-only record when it next cleans up records, for example after an install. The skill stays in both cases. If the command is gone, add it again. If only the hashes are gone, a copy that differs from the output needs `--force` once. Existing files need no migration.

## Alternatives Considered

- **Support project mode and shared records:** teammates would get the command from the repository. That needs approval for commands someone else chose, rules for restoring and `--frozen`, and a stored source that older versions refuse. A team that can't commit the generated skill would be the reason to bring it back.
- **Keep the workaround:** needs no code, but leaves the manual rerun and the error on other machines.
- **Only record the command:** `check` and `update` name the command to run and Skillshare runs nothing. This is the issue's smaller version. It can't tell whether the skill is stale, and a rerun still skips the audit.
- **Track the CLI's repository:** follows the default branch instead of the installed version, and Yaak's tracked skill keeps the placeholder `__YAAK_CLI_VERSION__`.
- **Rely on `--path` or `--dir`:** both worked for roborev and msgvault, but I know of no Yaak equivalent.

## Scope

- [x] Large (10+ files across install, check, update, the dashboard API, tests and documentation)

## Open Questions

1. **Is removing the manual rerun worth running commands at all?** I recommend yes, with approval, because only running the installer shows that a skill is stale. Recording the command alone is the fallback.
2. **Should `check` run the command, or only name it?** I recommend running approved ones, in the dashboard too. The missing notice is the main problem, and `check` already fetches archives to compare them.
3. **Should scripts and CI be able to approve?** I recommend no at first. A flag that approves could run a command nobody read.
4. **What if machines sharing a source have different CLI versions?** Each `update` overwrites the other's copy. I recommend configuring the command on one machine, or upgrading the CLIs together.
5. **What about CLIs with a different skill per agent?** roborev's help describes these. I recommend installing the Claude version for every target, saying so, and leaving variants to #648.
