# Feature Proposal: Follow stable releases for a Git plugin

[Issue #1396](https://github.com/runkids/skillshare/issues/1396)

## Problem

An hourly `skillshare plugin update --all` can install a change to a hook
between releases. For example, [Kata changed its Codex hook](https://github.com/Dangerboi/kata-plugin/pull/473)
while the plugin still reported 0.7.0. The installed revision was
[two commits ahead of the published tag](https://github.com/Dangerboi/kata-plugin/compare/codex-v0.7.0...be8830164df1a3cc6b87d64fd5e87c0370156917).
Codex required fresh approval for nine hooks. Pinning `codex-v0.7.0` avoids
intervening commits but makes every future upgrade manual.

Kata publishes several plugins from one repository. A release of its Claude
Code plugin should have no effect on someone following Codex releases.

## Proposed Solution

Keep today's default branch behavior and existing `--source-ref` pins.
Offer an opt-in release policy per GitHub plugin binding. For example, given
an existing managed plugin named `kata-codex`, preview the switch with this
proposed command.

```sh
skillshare plugin update kata-codex --target codex --track release --tag-prefix codex-v --dry-run
```

- Let `plugin add` and named `plugin update` save the policy and literal tag
  prefix as new fields in the shared plugin config. A Skillshare version
  without this feature rejects unknown plugin fields, so it can't load that
  config: every machine sharing it upgrades first. Default the prefix to `v`,
  allow an empty prefix for bare versions, and refuse `--source-ref` and the
  release options in the same command. `--track release` clears a saved
  `source_ref`. Setting an explicit `--source-ref` clears the release policy
  and restores normal ref tracking. For example, use `--source-ref main` to
  follow main. In the dashboard, offer the same choice and prefix field when
  adding or editing a plugin. Preserve the policy on unrelated edits. A
  package added without choosing agents keeps the policy, and agents chosen
  later use it.
- Resolve published GitHub releases for that repository, across pages. Exclude
  drafts and prereleases. Strip the exact prefix and choose the highest stable
  SemVer, ignoring unrelated tags. For example, given `codex-v0.7.1`,
  `codex-v0.8.0-rc.1` and `claude-code-v3.12.0`, select `codex-v0.7.1`.
  When tags differ only in build metadata, take the first one in GitHub's
  release list.
- Since [#1407](https://github.com/runkids/skillshare/pull/1407), a Claude
  marketplace `git-subdir` entry can name its own ref, which Skillshare saves
  and follows. A release policy takes precedence over that ref: read the
  plugin folder at the selected release tag.
- On a new machine, `plugin sync` resolves the saved release policy before
  installing. Sync also reconciles a changed policy. Routine sync of an
  installed binding with unchanged policy does not advance the release.
  The same rules apply to `sync plugins` and `sync --all --plugins`.
- Share resolution across check, preview, install and update. Show the policy,
  selected tag and commit in the CLI, JSON and dashboard. Save the applied tag
  alongside the local commit and digest. Reuse the existing source review and
  install checks. Apply only the commit reviewed for that operation.
- Skip reinstallation when the applied tag and commit still match.
  A new matching release advances the saved tag and commit even when the
  plugin's files are identical. While the tag prefix is unchanged, refuse
  a changed commit for the same tag or a lower release version. A user who
  wants that exact commit can pin its SHA separately. Changing the prefix
  counts as switching to releases.
- When switching an existing install to releases would replace a commit
  outside the release history (not an ancestor of the selected release's
  commit), show both commits and leave the switch pending in sync and
  `update --all`. Require a named update with the reviewed `--revision` token
  to apply it. Reject a stale preview. This also covers a branch ahead of the
  release with the same manifest version. Plugin checkouts are shallow
  (`--depth 1`), so this check fetches history; when it can't, the switch
  waits for review.
- On a failed lookup or no matching release, report the affected binding,
  leave it untouched and continue other updates. Never fall back to HEAD.
  A release can still require native hook approval.

Start with GitHub-hosted Git sources that Skillshare resolves itself. Reuse
existing HTTP and version handling where possible. Local directories, npm,
native marketplace imports and other Git hosts keep their current behavior.
Reject unsupported release policies before writing configuration.

## Alternatives Considered

- A fixed tag or commit works when all machines need one exact revision.
  It requires changing the pin for each upgrade.
- Comparing manifest versions still installs whatever is on the branch when
  the updater runs, including later commits.
- Git tags alone are portable, but a maintainer may tag a build before
  publishing it or mark the release as a prerelease.
- Following the ref a Claude marketplace entry declares (#1407) covers only
  Claude, and the publisher picks the ref.
- A release branch followed with `--source-ref` works today, but the publisher
  must keep one per plugin. Kata has one for Claude Code
  (`release/claude-code`), but its Codex entry points at a folder on the
  default branch.
- A script that picks a tag from `gh release list` and runs
  `plugin update NAME --source-ref TAG` works today, but each user rebuilds
  prefix filtering and version ordering. It runs once per plugin because
  `--source-ref` can't be combined with `--all`.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

Cover the resolver with fixture releases and the update path with a local
Git fixture. Verify that an intervening commit and another plugin's release
both leave the installed tree untouched, a matching release updates once,
and a failed lookup or moved tag preserves the previous installation.
Test first sync on a second machine with a newer default branch and verify
it installs the selected release or reports a lookup error. Check that a
branch ahead of the release stays installed until a named update applies
the previewed revision. Cover a saved pin switching to releases, a prefix
change, and a `git-subdir` entry installing from the release tag.

## Open Questions

Would maintainers prefer a portable Git tag policy in addition to published
GitHub releases? A tag policy would also work on self-hosted repositories,
with different guarantees about publication.
