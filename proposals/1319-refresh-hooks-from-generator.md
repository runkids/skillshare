# Feature Proposal: Check hooks against the tool that generates them

Tracking issue: [#1319](https://github.com/runkids/skillshare/issues/1319).

## Problem

Some tools come with hooks for Claude Code or Codex and an installer that writes them. A user who wants the same reviewed hooks on every machine copies them into `hooks.entries` in Skillshare's global config, and `skillshare hooks sync` publishes them. When a new release of the tool changes its hooks, nothing says that the copy is out of date.

This happened with [Kata](https://github.com/kenn-io/kata). Kata 0.25 gave its Codex `SessionEnd` hook a 10-second timeout, and Kata 0.26 cut it to 3. Skillshare kept publishing 10 and reported no changes, because it compares its config only with the Agents' files. To catch up after each Kata release, the user has to:

1. Run `kata agent-hook install` against a throwaway file. Running it on the live files makes the next sync report a conflict.
2. Compare that file with the saved entry by eye.
3. Edit the entry, then run `skillshare hooks sync`.

## Proposed Solution

Let a hook entry name the command that generates it. Two new commands then use it: `hooks check`, which only compares, and later `hooks refresh`, which also updates the saved entry. Each can be approved and shipped separately, and `check` is useful alone.

### What the user does

The user adds one line, `generator`, to each Agent's part of the entry (its *binding*):

```yaml
hooks:
  entries:
    kata:
      bindings:
        codex:
          generator: [kata, agent-hook, install, codex, --executable, kata, --config, "{config}"]
          events:
            SessionEnd:
              - hooks:
                  - type: command
                    command: kata agent-hook attention-native codex end
                    commandWindows: "& 'kata' 'agent-hook' 'attention-native' 'codex' 'end'"
                    timeout: 10
            # SessionStart is left out here; it did not change
```

The *generator* is the tool's own installer, written as a program and its arguments. Skillshare replaces `{config}` with the path of a temporary file for the installer to write. `--executable kata` is Kata's option for writing `kata` instead of a path that exists on one machine only.

After upgrading Kata, the user runs `skillshare hooks check kata -g` and sees (exact wording open):

```text
codex: kata agent-hook install codex --executable kata --config {config}
  SessionEnd  modified
    [
      {
        "hooks": [
          {
            "command": "kata agent-hook attention-native codex end",
            "commandWindows": "& 'kata' 'agent-hook' 'attention-native' 'codex' 'end'",
  -         "timeout": 10,
  +         "timeout": 3,
            "type": "command"
          }
        ]
      }
    ]
```

The 3 is what Kata 0.27.0 wrote to an empty file with this command. Its Claude Code hooks still use 10, so the two Agents need separate generators.

### First: `hooks check <name> [--json]`

- It runs each generator in the entry and shows the events that were added, changed or removed, with credentials hidden. Bindings without a generator are named as not checked; an entry with none is an error.
- The output reflects the tool installed on this machine, which may be older than the one that made the saved entry.
- It changes neither the config nor any Agent file.
- Finding a difference is a normal result and exits 0. A missing program, a failed or timed-out run, and a missing, invalid or empty file are errors. They are never shown as "all hooks removed".

### Later: `hooks refresh <name>`

- It runs the generators once, shows the same differences, asks, and saves that output to the config. If any generator fails, or the config file is edited while they run, nothing is saved.
- It never writes Agent files. `hooks sync` publishes the result as it does today, with the same conflict checks and backups.
- `--dry-run` saves nothing and prints a *revision*, an ID that changes if the config file, the generated hooks or the affected Agent files change. Without a terminal, `refresh` saves only when given the `--revision` of a preview someone has reviewed; a bare scheduled refresh only shows the differences.
- Skillshare does not check generated commands for portability. The options in `generator`, such as `--executable kata`, keep local paths out. If a local path appears in the differences, the user should decline and correct those options.
- The generated events replace the binding's `events` as a whole, so a binding with a `generator` must hold every event that generator writes. `hooks import` can save one entry per event; those must be merged into one entry, and the others removed, before `refresh`. Otherwise the same handlers run twice.
- A handler added by hand shows as removed lines before the question; one worth keeping belongs in its own entry. `generator`, `files`, `description`, `enabled` and other bindings stay. YAML comments inside the entry are lost, as with `hooks edit`.

### When a generator may run

- Only `check` and `refresh` run one. `list`, `sync`, `sync --all`, previews and the dashboard never do.
- Generators are read only from `hooks.entries` in the global config. In project mode both commands refuse, and `generator` is rejected in a project's config and under `hooks.projects`. Otherwise, running `check` in a cloned repository could run a program chosen by that repository.
- It runs without a shell, in a new temporary folder that is deleted afterward, and is stopped after 30 seconds, the limit extras transform extensions have.
- It is not sandboxed. It has the user's environment and permissions, and only the config path is temporary, so the user must trust the tool.

### What changes in the code

- `generator` is added to `Binding` in `internal/hooks/model.go` and to `schemas/hooks.schema.json`. It must contain `{config}`.
- The first version covers Agents that keep hooks as a map of events in one shared file: Claude Code, Codex, Gemini CLI, Cursor, Factory Droid, Qwen Code and Muse Code, and extra accounts of these. Antigravity, Copilot, Git and Agents whose hooks are code are left out.
- Existing code reads the generated file (`parseNative`), validates it (`validateEntry`), compares events (`eventChanges`) and saves only if nothing changed since the preview (`PreviewMutation`, `Mutate`). No new dependency.
- One check must be added: `PreviewMutation` reads the config again after the generators finish, so it would accept an edit made while they ran and then replace it. `refresh` must remember the config file's contents from before the generators start, and stop if the preview reads anything different.
- The dashboard's hook editor rebuilds a binding from the fields it knows (`bindingToDraft` and `draftToBinding` in `ui/src/components/hooks/hooksView.ts`). It must keep `generator` from the first version on, or saving there would delete it. `hooks import --replace`, `hooks add --replace` and `hooks edit` replace the whole entry, so they also remove `generator` unless the new entry has it.
- First tests, with a fake generator: a saved 10 against a generated 3 is reported while the config and Agent files stay byte-identical; `list`, `sync` and project mode never start the generator; without a terminal, `refresh` saves nothing on its own or with an outdated `--revision`, and saves with the reviewed one; an entry edited while the generator runs keeps that edit, and `refresh` saves nothing.

One cost for users: older Skillshare versions reject unknown keys and refuse the whole hooks section. Every machine sharing the config must be upgraded before `generator` is added.

## Alternatives Considered

- **`hooks import --from codex --file <generated file>`**: reads the file but does not compare it with the saved entry, and offers one candidate per event. With a name, `--replace --dry-run` merges the file's events and names which ones would change in the Agent file, but shows no diff (so not the timeout) and previews other Agents' bindings in the entry as removed.
- **Show value differences in `hooks import --dry-run`**, replacing only the imported binding: needs no new config key, but the user still has to run each generator by hand with the right options.
- **`hooks check <name> --from <agent> -- <generator>`**: stores no command, but the user has to remember and retype it for each Agent after every release.
- **`hooks.external`**: tells Skillshare to leave the tool's hooks alone. The tool then rewrites them on each machine, with no shared copy to review.
- **Run generators during `sync`**: a routine sync would start other programs and could publish hooks nobody reviewed. The issue rules this out.
- **Built-in support for Kata**: every other tool would need its own.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines): both commands with the schema, dashboard, shell completion, documentation and tests

## Open Questions

1. Should `hooks check` take `--exit-code`, as `skillshare check` does, so a script can act on a difference?
2. Should project configs get this later, with a confirmation before a repository's generator runs? Should the dashboard?
