# Feature Proposal: Track T3 Code custom frontends

Related issue [runkids/skillshare#1401](https://github.com/runkids/skillshare/issues/1401)

## Problem

T3 Code is a desktop app for coding agents. A custom frontend replaces its interface, and a T3 Code update can break it. On Apple silicon, Roam Chat Context v0.11.0 requires T3 Code 0.1.16 and rejects 0.1.17. Skillshare can't track custom frontends.

## Proposed Solution

Add a `t3` target to the plugin commands and dashboard, in global mode only. [#1402](https://github.com/runkids/skillshare/pull/1402) is a prototype.

- **Track** a frontend with `plugin add SOURCE --target t3 [--source-ref REF] -g`. The shared config holds the source and ref. For a Git source, each machine records its own commit, so machines following a branch can differ. That commit isn't proof of what the user built or T3 runs. Skillshare doesn't check that the source is a T3 frontend.
- **Report** new commits on the tracked ref once synced, and the frontend saved in T3. A tag such as `v0.11.0` won't report newer tags, and a local directory never reports updates.
- **Compare** the frontend with the installed T3 version during `--dry-run`, and during `check` once the machine syncs it. `check` judges the new commit if there's an update. Only the Roam v0.11.0 commit on Apple silicon can show `version-matched` or `incompatible`. Everything else shows `unknown`, including newer Roam commits on the right T3 version. Each comparison shows the source for setup. The dashboard's Check shows this only when something needs review.
- **Never block.** A mismatch is only a report. `add`, `update`, and `sync` still track the frontend and show the mismatch, and `sync` doesn't fail.
- **Remove** with `plugin remove NAME --target t3 -g`, which stops tracking but keeps the source in the shared config. Without `--target`, a terminal asks which targets; `--no-tui` and the dashboard remove the whole entry, including other agents' installs. Skillshare saves no frontend files. The frontend's own instructions cover its files, helper, and credentials, as [Roam's do](https://github.com/harpreetchima/roam-chat-context/blob/v0.11.0/SETUP.md#data-and-removal).

Users build and install frontends themselves, and choose **Trust and Use** in T3. **View → Restore Bundled Frontend** goes back. Skillshare never touches helpers or graph credentials.

## Alternatives Considered

- **Save and install a copy.** Skillshare would keep and update each frontend. T3 reloads when a selected build changes, so replacing a build in use would need rules.
- **Roam's own check.** Its installer checks the T3 version, and its build checks again on loading and falls back to the bundled frontend. Skillshare would show the mismatch before the user switches, across the shared setup.
- **Documentation only.** Skillshare couldn't report updates or mismatches.
- **Automatic builds.** These would run third-party scripts.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

## Open Questions

- Where should a frontend's supported T3 versions be declared? The prototype has Roam's in its code, so each new version needs a Skillshare change. A field in the frontend avoids that but adds a format.
