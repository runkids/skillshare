# CLI Development

Use when adding or changing Go CLI commands, flags, handlers, interactive TUIs, domain packages, or any mutating behavior.

## Before Starting

- Search for the closest existing command pattern instead of guessing APIs from memory or documentation.
- List affected command, domain, test, schema, documentation, and Web API files.
- Define acceptance criteria before changing public behavior. Ask only when ambiguity would materially change scope or interfaces.
- Use TDD: create a reproducible failing test, then write the smallest implementation that passes it.

## Command Layering

`cmd/skillshare/<command>.go` should contain only flag parsing, validation, and mode dispatch. When a handler approaches roughly 300 lines or mixes concerns, split it using existing suffixes:

| Suffix | Responsibility |
|---|---|
| `_handlers.go` | Core orchestration |
| `_project.go` | Project-mode behavior |
| `_render.go` / `_format.go` | Output rendering and formatting |
| `_prompt.go` / `_prompt_tui.go` | Decisions and prompts |
| `_tui.go` | Full-screen Bubble Tea UI |
| `_batch.go` | Batch orchestration |
| `_resolve.go` | Target/resource resolution |
| `_context.go` | Mode-specific context |

Put testable core logic in `internal/<domain>/`. Do not let the CLI, Web API, and UI implement separate versions of the same business logic.

## Global and Project Mode

Most commands route through `parseModeArgs()` for global (`-g`) or project (`-p`) mode. Pass the command's value-taking option names and aliases as additional arguments (for example, `parseModeArgs(args, "--name")`) so their values cannot become mode flags. Do not include optional-value flags that reject a following flag, such as `search --hub`. The parser preserves `--` and everything after it for the command parser. Before changing behavior, verify:

- whether the modes use different configuration, registry, source, or target paths;
- whether project mode needs a separate handler;
- whether their flag sets are actually the same;
- whether tests cover mode precedence, working directory, and missing configuration.

## Output and Interaction

- Ask inline questions with `internal/ui/prompt.go` (`Select`, `MultiSelect`, `Confirm`, `Input`, built on `huh` with theme colors); keep full-screen Bubble Tea components for browsing lists. Do not add another prompt framework.
- Full-screen TUIs share the frame in `cmd/skillshare/tui_frame.go`: a title line (`skillshare <cmd> · scope · counts`, tabs on the right), the list and its details side by side without divider lines, and one key line with the position on the right. Show only the common keys there and the rest under `?`; ask confirmations and take filter input on the key line, not on a separate screen. `esc` clears the filter, then goes back, then quits. Action keys are lowercase with one meaning per letter: `d` remove, `u` update, `s` sync, `e` edit settings, `n` new, `i` import, `c` collect, `r` restore, `t` enable/disable, `m` manual only, `o` sort, `!` audit. Uppercase is only for whole-set actions such as `D` empty trash, always with a confirmation. Screenshot every changed TUI with `scripts/screenshots/record-tui.sh`.
- A question asked without a terminal takes its default. Print each decision with the flag that changes it instead of failing or silently doing less.
- Confirm a single action (remove, delete, apply anyway) with `ui.ConfirmAction`: esc answers no, and a decline prints `ui.Cancelled("removed")`. Without a terminal `ui.Confirm` reads one line from stdin (`y`/`yes`, `n`/`no`, anything else is the default), so `echo y | skillshare …` keeps working.
- Print results with `internal/ui/rows.go`: `ui.Row(mark, label, value, ui.RowWidth(labels...))` per item (`✓`/`!`/`✗`, or `ui.MarkNone` for plain information), `ui.Section` for a bold block name, `ui.Done` for the closing line with its duration, `ui.Note` for dim detail and `ui.Next` for up to three follow-up commands. Leave zero counts out. Integration tests match a row with `AssertRowContains(t, label, value)`.
- Preserve dispatch order: structured JSON → TUI when interactive and allowed → empty state → plain text.
- Structured-output stdout must remain machine-readable; progress, spinners, and diagnostics must not contaminate JSON.
- When adding or changing a flag, inspect `--help`, completions, website command documentation, and tests.
- Completions are five hand-written scripts (`cmd/skillshare/completion_{bash,zsh,fish,powershell,nushell}.go`) that do not read the CLI's dispatch, so they drift silently. Any new or renamed command, subcommand, or flag must be added to all five in the same change; the literal-content check in `tests/integration/completion_test.go` should name it. Installed completions are a copy, so users only see changes after rerunning `skillshare completion <shell> --install`.
- Expand a pattern in a skill name with `exactOrGlob` (`cmd/skillshare/helpers.go`): an item called exactly that wins over what it matches.
- Noninteractive automation should use explicit flags. Never treat `--force` as a universal prompt bypass.

## Mutating Behavior

Operations that change configuration, sources, targets, or managed files must:

- follow existing dry-run, backup, rollback, and conflict-handling patterns;
- in project mode, take `lockProjectChange` (dashboard: `changesProject` or `lockProject`) before the first read when they change install records, so parallel commands do not overwrite each other. The lock is not reentrant: only the outermost command takes it, once, and previews skip it;
- in project mode, open `config.OpenProjectAgents` before changing agents, then `Reconcile` or `Forget`: `config.yaml` and `agents.lock.json` follow;
- write an oplog entry to `operations.log` with the operation, status, duration, and necessary arguments;
- send security scan events to the audit log rather than the regular operation log;
- preserve path validation, scope checks, and ownership checks;
- use domain uninstall/remove flows for managed state rather than replacing them with filesystem deletion. Skills, tracked repos and agents go through `internal/uninstall` (`Preflight`, `Run`, `Agents`): it owns the move-out check, the dirty check for tracked repos, the move to trash, `.gitignore` cleanup and the metadata prune (`MetadataStore.RemoveByNames`), keeping a copy of the pruned metadata beside the trash entry. Restore goes through `uninstall.Restore` / `RestoreAgent`, which put that copy back, and permanent deletion through `trash.Delete`; never call `trash.Restore` or `os.RemoveAll` on a trash entry directly. The CLI and the dashboard handlers use `uninstall.ResolveName` for exact declaration → disk → declaration shorthand selection, then report its per-item results;
- write the skills source through `internal/sourcefs`, which refuses paths with a link component unless the operation's `*sourcewalk.Follow` policy (built by `config.SkillsWalk` when `follow_source_links` is on) resolves a first-level link; such paths are rebased onto the link target with the same escape checks. The ratchet in `internal/sourcefs/ratchet_test.go` fails on any new raw `os` write call until it gets a truthful reason in `testdata/raw_writes.tsv`;
- create first-level source links through `internal/sourcelink` (`Create` prechecks with `sourcewalk.Follow.Allow`; `Discard` rolls back a link whose follow-up step failed). Unlink goes through `internal/uninstall.Unlink`: it moves only the link to trash via `sourcelink.Remove`, then in both modes reloads metadata, saves its undo copy beside the trash entry before pruning, and reloads the cache after cleanup failure. Project unlink leaves `config.yaml` entries and `skills.lock.json` pins in place. Callers report completed removal with a partial warning if metadata cleanup fails. `uninstall <link>` is refused when the linked folder itself is a skill;
- read the skills source through `internal/sourcewalk` and pass the same `sourcewalk.Options` the operation's discovery used, so CLI, dashboard, and reconcile agree on which first-level links are followed. A walk that looks for skills or tracked repos also skips `sourcewalk.SkipStagingDir`: the time-stamped `.skillshare-*` folders an interrupted write leaves behind are not skills, and may hold the user's only previous copy, so never delete them (keep new staging names in the format `IsStagingName` matches); `Walk` itself does not skip them, because checks of downloaded content must see every folder, and neither does audit, because a symlink-mode target still reads them. `sourcewalk.StagingDirs` lists them for doctor. A `git status` or `git add` of the source repo passes `git.SourcePathspec`, so a leftover is neither a change nor committed, and Discard keeps it; status checks of a tracked repo do not. The ratchet in `internal/sourcewalk/guard_test.go` fails on any new raw walk until it is listed in `allowlist.json`;
- run git through `internal/gitenv` (`Command`, `CommandContext`, `Environ`), which drops `GIT_DIR` and the other repository variables a git hook exports, so skillshare started from a hook never works on the hook's repository (#852). `TestNoRawGitCommands` in `internal/gitenv` fails on any new `exec.Command("git", ...)` outside `internal/gitenv`, `internal/hooks` (its own sanitized environment) and `internal/testutil`.

## Tests

Integration tests use `internal/testutil.NewSandbox(t)` and `RunCLI` or `RunCLIInDir`:

```go
func TestFeature_BasicCase(t *testing.T) {
    sb := testutil.NewSandbox(t)
    defer sb.Cleanup()

    sb.CreateSkill("test-skill", map[string]string{
        "SKILL.md": "---\nname: test-skill\n---\n# Content",
    })

    result := sb.RunCLI("command", "args...")
    result.AssertSuccess(t)
    result.AssertOutputContains(t, "expected output")
}
```

For a bug fix, prove that the test fails before the fix. Add an E2E runbook in `ai_docs/tests/<slug>_runbook.md` for new commands, install/uninstall/sync flows, security behavior, multi-step workflows, or OS/network/permission cases that integration tests cannot cover.

All command execution and isolation rules live in `testing`. Never run the CLI or tests on the host.

The Nix flake also runs the unit tests, inside the Nix sandbox, which has `/bin/sh` but no `/bin/bash` or `/usr/bin/env`. A change to `go.sum` also needs a new `vendorHash`; see `release`.

## Web API

When a dashboard endpoint is needed:

1. Use existing `writeJSON` and `writeError` helpers in `internal/server/handler_<name>.go`. Decode request bodies with `decodeJSON` or `decodeJSONWith` (`internal/server/json_body.go`), which cap the body size and return 413 when it is too large; do not call `json.NewDecoder(r.Body)` directly.
2. Register the method and route in `internal/server/server.go`.
3. Handle scope explicitly through `s.IsProjectMode()` or the existing guards.
4. Add handler tests and verify UI client types and query invalidation.
5. Share an `internal/` package when the CLI and API expose the same operation; do not shell out between them.

Sync is the main example: the CLI and the server both run per-target sync through `internal/sync` (`SyncSkillTarget`, `RunAgentSync`, `RunExtraTargets`). Both follow CLI semantics: every target runs, and a failed target is reported as a partial failure instead of stopping the loop. Change sync behavior in these runners, not in a command or handler loop.

Updating one tracked repo is another: both call `update.TrackedRepo` (`internal/update`), which skips a checkout off the branch its metadata records (`install.OffTrackedBranch`, also before `--force` and dry runs, and shared with `install --track --update` and `check`; a pull there would merge upstream into the checked-out branch, #1172), checks for uncommitted changes, pulls into an isolated candidate (`install.StageGitUpdate`), audits it, publishes its exact approved commit, and refreshes metadata. Rejection never resets or changes the active checkout. An unforced update of a dirty checkout compares it with upstream in the candidate (`git.AdoptUpstream`): when every file in the sparse checkout matches, nothing is staged and there are no unpushed commits, the commit is audited and published with `GitUpdateCandidate.PublishInPlace`, which moves only the branch and index and never writes a file; anything else, a failed fetch included, stays `StatusDirty` (#1350). It, `install --track --update`, and the in-place pull of a git-installed skill (`install.handleUpdate`) hold `install.LockCheckout`, so concurrent skillshare processes take turns on one checkout. `install --track --update` and the in-place pull of a git-installed skill (`install.handleUpdate`) share this candidate mechanism, so a rejected, unanswered or interrupted update leaves the checkout and its local edits untouched; a forced update discards those edits only when publishing. It keeps the user's own commits and merges upstream into them; without any it resets to upstream, also after upstream rewrote its history. `install.HasOwnCommits` tells the two apart by the reflog of origin's branch and by `install.LockedCommitRefs`, where a locked install records a commit it had to fetch by SHA (#1498). `install -p` asks it too before it moves a tracked repo to the locked commit (#1512). Candidates preserve sparse-checkout selection, audit metadata and the checkout's own remote-tracking refs (not its local branches, which `pull --rebase` would treat as upstream and drop unpushed commits); symlinks that escape the candidate, or cannot be resolved for a reason other than a missing target inside it, fail closed. A link left dangling by sparse checkout is accepted (#1030). Before the audit, in `update.TrackedRepo`, `install --track --update` (`auditTrackedRepoUpdate`) and `install.handleUpdate`, a candidate with new commits must keep every committed link inside it and out of `.git` (`GitUpdateCandidate.LinksWithin`, also run by `Publish`); a refusal wraps `install.ErrLinkOutside` (`update.StageLinks` in `TrackedRepo`), which neither `--force` nor `--skip-audit` overrides, so callers must not suggest them for it. `relockGitRepo`, `installFromGit` and tracked installs apply the same check (`checkoutLinksWithin`) and roll back or remove the clone; bounded copies check every link in a dry walk first, so a refusal writes nothing. `install.GitCheckoutRecovery` shares partial-checkout cleanup between ordinary pulls and candidate publication, preserving pre-existing dirty paths. Candidate diffs are captured before publication so CLI confirmation does not depend on unpublished objects being available in the active checkout. The gate is fail-closed: a scan that cannot run is never overridden by force. Findings an earlier override accepted are always honored, and an override records the ones it lets through. Callers only choose inputs (`Confirm`, or `InstallOptions.AuditConfirm` for a regular skill, which `auditInstalledResource` and `auditGateFailClosed` ask once per resource and `interactiveAuditConfirm` supplies on a terminal; the prompt runs inside `ui.WithLivePaused`) and word the result; change the sequence in the operation, not in a command or handler.

Skills added upstream are a third: `check`, the dashboard check stream, and `update --discover` share one rule. `install.SkillPathsInTree` lists a repository's skill folders from `git ls-tree` (parity-tested against `discoverSkillsIn`), every install or update records that list as the source's baseline in `.metadata.json` (`source_baselines`, `RecordUpstream`), and a skill is new when it is in the repository now, not installed, and not in the baseline. A source with no baseline reports nothing. Install and batch update record the baseline once per source; the inner install of an update uses `noBaseline`. Do not add a second discovery rule or move the baseline anywhere else, or `check` and `update` will disagree about what is new.

## Completion Criteria

- The failing test and its neighbors pass.
- Handler split, dual-mode behavior, structured output, oplog, Web API, and all five shell completions were reviewed.
- Public behavior changes were synchronized after loading `documentation`.
- A new feature has its film if due (`feature-guide`).
- Commands were verified inside the devcontainer using `testing` guidance.
