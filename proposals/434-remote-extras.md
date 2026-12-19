# Feature Proposal: Install an extra from a remote source

Issue: [#434](https://github.com/runkids/skillshare/issues/434)

## Problem

Teams can publish skills and agents in a Git repository and install them in
consumer projects. Rules, commands, docs and scripts can already be synced as
extras, but their source must be a local directory. When that directory is
missing, extras sync skips it. Every consumer has to acquire the files itself.

This proposal addresses #434 alone. It adds an acquisition step and leaves
extras sync unchanged. #239 stays the broader roadmap discussion. Neither
issue currently has the `approved` label. Any implementation offered with
this proposal is an unapproved reference implementation.

## Proposed Solution

**Proposed command** (`--kind extra` is new; the other flags exist):

```sh
skillshare install example-org/ai-hub/targets/cursor/rules --kind extra --name cursor-rules -p
```

This fetches that directory into `<effective extras root>/cursor-rules`
through the existing Git installer. For a directory, the installer tries
sparse checkout, the Contents API where supported, then a full clone. An
explicit ref, a saved pin and a whole repository all use Git directly. The
config entry gets a new `remote:` field and an optional `branch:`. With
`source:` unset, existing source resolution finds the files and sync modes
stay as they are. `remote:` and `source:` are mutually exclusive. Declare
remote extras only in the top-level `extras` list.

Then the existing commands choose delivery and sync:

```sh
skillshare extras cursor-rules --add-target .cursor/rules -p
skillshare sync extras -p
```

Install fetches the files for later sync. Git submodule contents are
skipped. To use a submodule's files, install from that repository directly.

**Pins.** The fetch resolves a full commit first. When the Contents API
fallback is used, it downloads at that commit, so the pin names the bytes that
were audited. A provider whose API cannot take a ref falls through to Git.
Full 40-hex and 64-hex (SHA-256) commits are valid pins. The commit and file
hashes go in the extras root's `.metadata.json`, along with a tree hash
when available for a checked-out subdirectory. In a project the pin
also goes in a new `.skillshare/extras.lock.json`:

```json
{"version": 1, "extras": {"cursor-rules": {"source": "...", "commit": "..."}}}
```

Its reader refuses a version above 1. Global mode has no lock, as for global
skills; the commit stays in metadata. With the default project layout,
`.skillshare/.gitignore` ignores the fetched directory and
`extras/.metadata.json`. A custom extras root inside the project uses the
corresponding relative ignore paths. An extras root outside the project
gets no ignore rule.

**Restore and follow.** A plain `skillshare install -p` restores missing
remote extras at their pins, including projects that declare only extras.
A missing extra without a matching pin is fetched at the branch tip and
pinned there. The command also moves an existing, unmodified extra to a
changed pin. With
`--json`, moving an existing extra requires `--force`. Global
`skillshare install` restores missing extras at the branch tip. Following
a changed project pin over local edits or an unrecorded directory requires
`--force`. The `--frozen` check covers skills only.

**Update.** `skillshare update extras [names... | --all]` works in global and
project mode, like `update agents`. It fetches the branch tip, runs the audit,
replaces the files and records the revision. When Git reports an unchanged
subdirectory tree, the previous pin still identifies the same files. The
update skips an extra with local edits unless `--force` is given. It
supports `--dry-run`, `--skip-audit`,
`--threshold` and `--json`. With several extras, it continues past a failed
or blocked one, reports it and exits non-zero. `update <name>` that finds no
skill but names a remote extra points to `update extras <name>`. A skill
named `extras` is updated with `update skills extras`.

**Change detection.** An extra's recorded and checked hashes include files
named `.skillshare-meta.json` and `.metadata.json` inside it. For extras these
are content, and edits made through a symlinked target count as local
changes. Skills keep their current hashing.

**Audit.** Fetched files go through the existing audit gate with the same
threshold. A scan that cannot run blocks, and `--force` does not override
that. `--skip-audit` and `--force` mean what they mean for skills. The scanner
now also scans `.mdc` and `.cursorrules` files in extras and skills.

**Credentials.** A remote that carries URL credentials is refused, because
the remote is stored in config and the lock. A username-only SSH remote such
as `git@host:...` is allowed. Private sources use Git credential helpers or
the existing token variables. Skill sources keep their current behavior.

**Names and removal.** `--name` names the extra; without it the name comes
from the source. A same-named local extra blocks the install. Repeating an
install with the matching remote declaration reports it as installed. To
rename a remote extra or replace its declaration with a local extra, remove
the declaration and install or initialize it again. `extras remove -p` drops
the config entry and pin and keeps the downloaded files. Reinstalling from
the same source fetches the current commit if those files are unchanged.
Replacing edited files requires `--force`.

**Copy targets.** After an update, copy-mode targets keep their existing
conflict rule: a changed file needs `sync extras --force`, as for any local
extra whose source changed.

**Older binaries.** Released binaries never open `extras.lock.json`, so their
skill installs cannot drop extras pins. They ignore `remote:` and `branch:` on
read and drop them on their next config save. An older binary treats the
extra as local and can sync existing files. A clean checkout needs a binary
that can restore the pinned source. Upgrade every machine that writes the
config before using remote extras.

## Alternatives Considered

- Clone a repository or add it as a submodule and point `source:` at its
  directory. This works today but leaves acquisition and provenance outside
  the extras manifest.
- Put a URL in `source:`. That field already names a local directory; a
  separate `remote:` keeps its meaning.
- Use `--as`, as the #434 example does. In extras commands `--as` already
  names a single-file target's filename, and install already has `--name`.
- Store pins as an `extras` map in `skills.lock.json`. Released binaries
  rewrite that file when they install a skill and would silently drop the
  map. Current lock readers also ignore the version, so a newer format would
  be rewritten as version 1. A separate, versioned `.skillshare/extras.lock.json`
  avoids both: released binaries never open it, and its reader refuses a
  version above 1. The cost is one more file in the project.
- Fetch extras with Git only, so files and the pinned commit come from one
  checkout. #434 names the Contents API as part of the existing chain, and
  some hosts reach it more easily than Git. Resolving the commit first and
  downloading at that ref gives the same guarantee. Providers that cannot take
  a ref fall through to Git. The API marks files with a shebang executable.
  Use a Git checkout when exact file modes matter.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

This is one acquisition behavior with its config, lock, restore, update,
audit, completion, schema, documentation and translation work. See
[#892](https://github.com/runkids/skillshare/pull/892) for the reference
implementation and its verification.

Excluded: a dashboard install or update flow, a separate check command for
extras, single-file acquisition, hub catalog selection, URL credential rules
for skills, `resources:` or scalar `hub:`, bindings or profile merging,
secret templates, a server, a new transport and bidirectional sync.

## Open Questions

These are proposed choices for maintainer feedback, not claims of approval:

1. Is `remote:` the right field name while `source:` stays a local path?
2. Is reusing install's `--name` better than adding the `--as` in #434's
   example?
3. Is a separate `.skillshare/extras.lock.json` acceptable, or should pins
   live in `skills.lock.json` despite older binaries dropping them?
4. Should a bare `install` restore missing extras and move unmodified ones to
   a changed pin, as it does for skills?
5. Is `update extras [names... | --all]` the right shape, matching
   `update agents`?
6. The audit now scans `.mdc` and `.cursorrules` for skills too. Is that
   wanted in this change?
7. Should URL credentials be refused for extras only here, with skills
   following in a separate change?
8. Should `--frozen` stay skills-only, or also verify extras pins?
