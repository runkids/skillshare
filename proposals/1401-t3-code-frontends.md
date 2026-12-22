# Feature Proposal: Track T3 Code custom frontends

Related issue [runkids/skillshare#1401](https://github.com/runkids/skillshare/issues/1401)

## Problem

T3 Code is a desktop app for coding agents. A custom frontend replaces its interface with one built separately. A T3 Code update can leave a custom frontend incompatible. Roam Chat Context v0.11.0, for example, requires T3 Code 0.1.16 on Apple silicon and rejects 0.1.17. Skillshare can't track custom frontends, so someone sharing a plugin list between machines gets no warning from it.

## Proposed Solution

Add a global `t3` target to the existing plugin commands and dashboard, as implemented in [#1402](https://github.com/runkids/skillshare/pull/1402).

- **Track** a repository and ref, and save a reviewed copy of its files. No manifest is needed.
- **Check** for source updates, and show the installed T3 Code version and the frontend saved in T3's settings. That choice may differ from what is running.
- **Compare** versions during `check` and `--dry-run`. A known mismatch is `incompatible` and blocks installs and updates, leaving existing files alone. Anything unverified is `unknown` and doesn't block. Both point to the project's setup instructions.
- **Leave builds and trust to the user.** Skillshare never runs build scripts or installs helpers. The user chooses **Trust and Use** in T3.
- **Undo** with **View → Restore Bundled Frontend** in T3, then `plugin remove`. Only managed files are deleted, never helpers or credentials.

If T3's saved choice is a build inside the managed copy, Skillshare refuses to remove it, or to apply an update that would delete its `index.html`. No new runtime dependencies are needed.

## Alternatives Considered

A documentation-only recipe would leave Skillshare unable to report a version mismatch. Automating the build and activation would mean running third-party scripts and taking over T3's trust step.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

The implementation spans plugin discovery and lifecycle, CLI output and completions, dashboard previews, tests, translations and documentation.

## Open Questions

- Where should version requirements live? The implementation has one built in, for Roam Chat Context v0.11.0 on Apple silicon. Each new one needs a Skillshare change. A field declared by the frontend would avoid that but add a format to support.
- Should `unknown` need confirmation before installing? The implementation only reports it. It reads the desktop version on macOS only, so other platforms always show `unknown`.
- Should every update to a selected build be refused? The implementation allows one that keeps `index.html`. T3 may then load the new code without asking for trust again.
