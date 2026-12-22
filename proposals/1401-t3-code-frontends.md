# Feature Proposal: Track T3 Code custom frontends

Related issue [runkids/skillshare#1401](https://github.com/runkids/skillshare/issues/1401)

## Problem

T3 Code is a desktop app for coding agents. A custom frontend replaces its interface, and a T3 Code update can break it. On Apple silicon, Roam Chat Context v0.11.0 requires T3 Code 0.1.16 and rejects 0.1.17. Skillshare can't track custom frontends.

## Proposed Solution

Add a `t3` target to the plugin commands and dashboard, in global mode only. It tracks and reports, and saves no frontend files. [#1402](https://github.com/runkids/skillshare/pull/1402) is a prototype awaiting approval.

- **Track** a frontend with `plugin add SOURCE --target t3 --source-ref REF -g`. The shared config holds the source and ref. Each machine records its own commit, so machines that follow a branch can be on different commits.
- **Report** updates to the tracked ref, and the frontend saved in T3. A tag such as `v0.11.0` won't report newer tags. The saved frontend may not be the one running, because T3 opens its bundled frontend when the saved one is missing.
- **Compare** the frontend with the installed T3 version during `check` and `--dry-run`. For now, only the Roam v0.11.0 commit on Apple silicon can show `version-matched` or `incompatible`. Everything else shows `unknown` and can be tracked. Every result links to the frontend's source for setup instructions.
- **Refuse** to add an incompatible frontend or update to one. `sync` skips it, reports it as failed with the reason, and still applies the other plugins. If T3 is upgraded after a frontend is tracked, `check` shows it as incompatible and tracking continues.
- **Remove** with `plugin remove`, which only stops tracking.

Users install, update, and remove builds and helpers themselves, and choose **Trust and Use** in T3. To go back to the bundled frontend, they choose **View → Restore Bundled Frontend** in T3. Skillshare never touches helpers or graph credentials.

## Alternatives Considered

- **Save and install a copy.** Skillshare would keep its own copy of each frontend and update it. T3 reloads when a selected build changes, so Skillshare would need rules for replacing a build in use. Tracking and reporting are useful without that.
- **Roam's own check.** `./install.sh --check` checks the T3 version on a Mac, but only by hand.
- **Documentation only.** Skillshare couldn't report updates or mismatches.
- **Automatic builds.** These would run third-party scripts.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

## Open Questions

- Where should a frontend's supported T3 versions be declared? The prototype has Roam's in its code, so each new version needs a Skillshare change. A field declared by the frontend avoids that but adds a format.
