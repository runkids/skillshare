# Feature Proposal: Track T3 Code custom frontends

Related issue [runkids/skillshare#1401](https://github.com/runkids/skillshare/issues/1401)

## Problem

T3 Code is a desktop app for coding agents. A custom frontend replaces its interface, and a T3 Code update can break it. On Apple silicon, Roam Chat Context v0.11.0 requires T3 Code 0.1.16 and rejects 0.1.17. Skillshare can't track custom frontends.

## Proposed Solution

Add a `t3` target to the plugin commands. It tracks and reports, and saves no frontend files. [#1402](https://github.com/runkids/skillshare/pull/1402) is a prototype awaiting approval.

- **Track** a frontend's repository, ref, and commit.
- **Report** available updates and the frontend saved in T3. That may not be the one running, because T3 opens its bundled frontend when the saved one is missing.
- **Compare** the frontend with the installed T3 version during `check` and `--dry-run`. A known mismatch is reported as incompatible. A project without compatibility metadata shows `unknown`. Skillshare links to the setup instructions.
- **Sync** skips an incompatible T3 frontend, reports it as failed with the reason, and still applies the other plugins.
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

- Where should a frontend's supported T3 versions be declared? A list in Skillshare needs a change for each new version. A field declared by the frontend avoids that but adds a format.
