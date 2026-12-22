# Feature Proposal: Track T3 Code custom frontends

Related issue [runkids/skillshare#1401](https://github.com/runkids/skillshare/issues/1401)

## Problem

T3 Code is a desktop app for coding agents. A custom frontend replaces its interface, and a T3 Code update can break it. On Apple silicon, Roam Chat Context v0.11.0 requires T3 Code 0.1.16 and rejects 0.1.17. Skillshare can't track custom frontends.

## Proposed Solution

Add a global `t3` target to the plugin commands and dashboard. [#1402](https://github.com/runkids/skillshare/pull/1402) is a prototype awaiting approval.

- **Track** a repository and ref, and save a reviewed copy.
- **Check** the tracked ref for changes. Tracking a tag such as `v0.11.0` does not report newer tags. Also show the T3 Code version and the frontend saved in its settings, which may not be the one running.
- **Compare** versions during `check` and `--dry-run`. A known mismatch is `incompatible` and blocks installs and updates. Today only the Roam Chat Context v0.11.0 commit on Apple silicon gets a verdict, so an update to any other commit shows `unknown` and goes ahead. Both link to setup instructions.
- **Leave builds and trust to the user.** Skillshare never runs build scripts or installs helpers. Users choose **Trust and Use** in T3.
- **Undo** with **View → Restore Bundled Frontend** in T3, then `plugin remove`. This deletes only the managed copy, never helpers or credentials.

Skillshare won't delete the `index.html` of a selected build in the managed copy. Files added or edited there block updates and removal, even after restoring the bundled frontend. Roam's helper service runs from the checkout that installed it, so removing that checkout breaks it. The docs should say to build and install helpers from a separate copy.

## Alternatives Considered

- **Roam's own check.** On a Mac, `./install.sh --check` already checks the T3 version, but only when run by hand. The target adds this to plugin checks.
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
