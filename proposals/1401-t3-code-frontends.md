# Feature Proposal: Track T3 Code custom frontends

Related issue [runkids/skillshare#1401](https://github.com/runkids/skillshare/issues/1401)

## Problem

T3 Code is a desktop app for coding agents. A custom frontend replaces its interface, and a T3 Code update can break it. On Apple silicon, Roam Chat Context v0.11.0 requires T3 Code 0.1.16 and rejects 0.1.17. Skillshare can't track custom frontends.

## Proposed Solution

Add a global `t3` target to the plugin commands and dashboard. [#1402](https://github.com/runkids/skillshare/pull/1402) is a prototype awaiting approval.

- **Track** a repository and ref, and save a reviewed copy.
- **Check** the tracked ref for changes. A tag such as `v0.11.0` won't report newer tags. Also show the T3 version and its saved frontend, which may not be the one running.
- **Compare** versions during `check` and `--dry-run`. A known mismatch is `incompatible` and blocks installs and updates, leaving the managed copy and T3's saved selection as they were. It doesn't control builds made elsewhere, such as by Roam's installer. Today only the Roam v0.11.0 commit on Apple silicon gets a verdict. Others show `unknown` and go ahead. Both link to setup instructions.
- **Share** the repository and ref through the config. Each machine saves its own copy. In the prototype, a known mismatch that sync would install or update blocks that machine's whole plugin sync, other plugins included, until it opts out with `plugin disable NAME --target t3 --machine-local`.
- **Leave builds and trust to the user.** Skillshare never runs build scripts or installs helpers. Users choose **Trust and Use** in T3.
- **Undo** with **View → Restore Bundled Frontend** in T3, then `plugin remove`. This deletes only the managed copy, never helpers or credentials.

Skillshare won't delete the `index.html` of a selected build in the managed copy. Files added or edited in that copy block updates and removal. To recover, move added files out and undo edits. Roam's helper runs from the checkout that installed it, so the docs should say to build and install from a separate copy.

## Alternatives Considered

- **Report only, as a first version.** Track the repository and show versions, compatibility and updates, but save no copy and install nothing. The issue calls tracking, showing updates and reporting incompatible builds a useful first step. It is smaller and avoids the selected-build questions. Install, update and removal would come later.
- **Roam's own check.** `./install.sh --check` checks the T3 version on a Mac, but only by hand.
- **Documentation only.** Skillshare couldn't report updates or mismatches.
- **Automatic builds.** These would run third-party scripts.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

## Open Questions

- Where should version requirements live? Each now needs a Skillshare change. A field declared by the frontend avoids that but adds a format.
- Should `unknown` need confirmation? The T3 version is also unknown off macOS, or with more than one T3 app installed.
- Should every update to a selected build be refused? The prototype allows one that keeps `index.html`. T3 may then load new code without asking again.
