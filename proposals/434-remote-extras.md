# Feature Proposal: Install an extra from a remote source

Issue: [#434](https://github.com/runkids/skillshare/issues/434)

## Problem

Teams can publish skills and agents in a Git repository and install them in
consumer projects. Rules, commands, docs and scripts can already be synced as
extras, but their source must be a local directory. When that directory is
missing, extras sync skips it. Every consumer has to acquire the files itself.

This proposal addresses #434 alone. It adds an acquisition step and leaves
extras sync modes unchanged. #239 stays the broader roadmap discussion. #892
is a reference implementation offered for feedback.

## Proposed Solution

**Proposed command** (`--kind extra` is new; the other flags exist):

```sh
skillshare install example-org/ai-hub/targets/cursor/rules --kind extra --name cursor-rules -p
```

This fetches that directory into `<effective extras root>/cursor-rules`
through the existing Git installer: a sparse checkout, then a full clone if
that fails. A source without a subdirectory installs the whole repository. The
config entry gets a new `remote:` field and an optional `branch:`. With
`source:` unset, existing source resolution finds the files and sync modes
stay as they are. `remote:` and `source:` are mutually exclusive. In both
config schemas, `targets` becomes optional for an extra with `remote:`; local
extras still require it. Only the top-level `extras` list supports remote
extras, not `projects[].extras`.

Then the existing commands choose delivery and sync:

```sh
skillshare extras cursor-rules --add-target .cursor/rules -p
skillshare sync extras -p
```

If the files are missing, sync still skips the extra and now names the install
command that restores it. Git submodule contents are not fetched.

**Pins.** After the fetch, the full commit Git checked out and the file hashes
go in the extras root's `.metadata.json`. A directory extra also gets its Git
tree hash when one is available. Full 40-hex and 64-hex (SHA-256) commits are
valid pins. A project also saves the pin in `.skillshare/extras.lock.json`:

```json
{"version": 1, "extras": {"cursor-rules": {"source": "...", "commit": "..."}}}
```

Its reader refuses a version above 1. Global mode has no lock, as for global
skills; the commit stays in metadata. With the default project layout,
`.skillshare/.gitignore` ignores the fetched directory and
`extras/.metadata.json`. A custom extras root inside the project uses the
corresponding relative ignore paths. An extras root outside the project
gets no ignore rule, nor does global mode.

**Restore and follow.** A plain `skillshare install -p` restores missing
remote extras at their pins, including in projects that declare only extras. A
missing extra without a matching pin is fetched at the branch tip and pinned
there. The command also moves an existing, unmodified extra to a changed pin;
if it has local edits, the command warns and skips it. With `--json`, existing
extras stay as they are, as skills do. Global `skillshare install` restores
missing extras at the branch tip and leaves existing ones alone. `--force`
instead fetches every remote extra again, at its pin if it has one, and
replaces local edits. If one extra fails, the command continues with the other
extras and the skills, then exits non-zero. `--frozen` neither restores nor
checks extras.

**Update.** To update one extra, repeat its install with `--update`:

```sh
skillshare install example-org/ai-hub/targets/cursor/rules --kind extra --name cursor-rules --update -p
```

This fetches the branch tip, runs the audit, replaces the files and records
the commit. If a directory extra is unchanged upstream, the earlier commit and
pin stay. A `--branch` or source URL ref is saved as `branch:`; an extra with
neither follows the default branch. `--update` and `--force` keep a declared
extra's branch unless `--branch` names another. Without `--force`, `--update`
refuses an extra with local edits or no install record.

**Change detection.** An extra's recorded and checked hashes include files
named `.skillshare-meta.json` and `.metadata.json` inside it, and each file's
executable bits. For extras these are content, and edits made through a
symlinked target count as local changes. Skills keep their current hashing.

**Audit.** Fetched files go through the existing install audit gate with the
same threshold. A scan that cannot run blocks, and `--force` does not override
that. `--skip-audit` and `--force` mean what they mean for skills. For extras
only, the scan also reads `.mdc`, `.cursorrules` and `.skillshare-meta.json`
files, and text files in hidden directories other than `.git`.

**Credentials.** A remote with URL credentials, a query or a fragment is
refused, because the remote is stored in config and the lock. A username-only
SSH remote such as `git@host:...` is allowed. Private sources use Git's own
credentials or the existing token variables.

**Names and removal.** The name comes from `--name` or the source. It must
pass the existing extra-name rules before the fetch, so a source ending in
`cursor.rules`, `skills` or `extras` needs a valid `--name`. Even with
`--force`, an install is refused if a same-named extra is local or has another
remote, and an install or restore if another extra's source is at or inside
the destination. Single-file extras block only an undeclared remote extra. A
non-empty folder with no install record is refused unless `--force` replaces
its files. While its files exist, a repeated install keeps them; changing the
branch needs `--update` or `--force`. `extras remove` and the dashboard drop
the config entry and, in a project, the pin and the folder's ignore rule. They
keep the files and metadata. Reinstalling the same source and branch then
reuses the kept files, edits included, at their recorded commit; `--update`
fetches the current one. To rename, remove and reinstall; the dashboard
refuses renames. `extras init` refuses to make a declared remote extra local,
even with `--force`. After removal, it and the dashboard can reuse the files.

**Copy targets.** After an update, a changed file in a copy-mode target still
needs `sync extras --force`. Files deleted upstream stay in these targets,
converted files included, because sync does not prune them.

**Older binaries.** Released binaries never open `extras.lock.json`, so their
skill installs cannot drop extras pins. They ignore `remote:` and `branch:` on
read and drop them on their next config save. An older binary treats the
extra as local and can sync existing files, but cannot restore missing ones.
Upgrade every machine that writes the config before using remote extras.

## Alternatives Considered

- Clone a repository or add it as a submodule and point `source:` at its
  directory. This works today but leaves acquisition and provenance outside
  the extras manifest.
- Put a URL in `source:`. That field already names a local directory; a
  separate `remote:` keeps its meaning.
- Use `--as`, as the #434 example does. In extras commands `--as` already
  names a single-file target's filename, and install already has `--name`.
- Store pins as an `extras` map in `skills.lock.json`. Released binaries
  rewrite that file, ignore its version and would silently drop the map.
  A separate file avoids this but adds one file to the project.
- Fall back to the Contents API, as skills do and #434 suggests. On GitHub that
  looks up the commit after the files and guesses executable bits from a `#!`
  line. One Git checkout supplies files, modes and commit together, but a host
  reachable only through its API cannot serve extras.
- Add an `update extras` command. Repeating the install needs none, but the
  user must retype each extra's source and name.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

This is one acquisition behavior with its config, lock, restore, update,
audit, completion, schema, documentation and translation work. See
[#892](https://github.com/runkids/skillshare/pull/892) for its verification.

Excluded: a dashboard install or update flow, separate update and check
commands for extras, single-file acquisition, hub catalog selection, URL
credential rules for skills, `resources:` or scalar `hub:`, bindings or profile
merging, secret templates, a server, a new transport and bidirectional sync.

## Open Questions

These are proposed choices for maintainer feedback, not claims of approval:

1. Is `remote:` the right field name while `source:` stays a local path?
2. Is reusing install's `--name` better than adding #434's `--as`?
3. Is a separate `.skillshare/extras.lock.json` acceptable?
4. Should a bare project install move unmodified extras to a changed pin?
5. Is repeating the install with `--update` enough for updates?
6. Is fetching extras with Git only acceptable, without the Contents API?
7. Should the wider audit scan and URL credential refusal stay extras-only?
8. Should `--frozen` stay skills-only, or also verify extras pins?
