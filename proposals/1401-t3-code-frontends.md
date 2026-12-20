# Feature Proposal: Track T3 Code custom frontends

Related issue [runkids/skillshare#1401](https://github.com/runkids/skillshare/issues/1401)

## Problem

A T3 Code update can leave a custom frontend pinned to a different desktop release. Someone sharing the same plugin list between machines needs to know about that mismatch before replacing working files. Roam Chat Context v0.11.0, for example, expects T3 Code 0.1.16 on Apple silicon and rejects 0.1.17.

## Proposed Solution

Add a global `t3-code` target to the existing plugin commands and dashboard. Track a repository and ref, save a reviewed copy of its source, and show the desktop's saved frontend selection. Check the installed desktop version against known release pins before staging an update. Explain mismatches and report unknown compatibility when either side lacks version information. Keep builds, helper setup, credentials and the decision to trust a frontend under user control.

Reuse the existing receipts, snapshots and edit checks. Refuse to remove or replace a managed folder while T3 has selected it. Show how to restore the bundled frontend. Support T3 web workspace forks and Roam Chat Context, plus an optional target and version list in existing plugin manifests. No new runtime dependencies are needed.

## Alternatives Considered

A documentation-only recipe would leave no way to check for a version mismatch during sync. Automating the entire build and activation would require running third-party scripts and taking responsibility for T3's trust and recovery workflow.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

The implementation spans plugin discovery and lifecycle, CLI output and completions, dashboard previews, tests, translations and documentation.

## Open Questions

- Should a frontend declare supported releases in an optional `t3Versions` field, or should support stay limited to pins in known source layouts?
- Should the first release report unknown compatibility on platforms where the desktop version cannot be verified locally?
