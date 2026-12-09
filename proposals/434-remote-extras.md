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
through the existing `internal/install` path: sparse checkout, then the
Contents API, then clone. A whole repository is also a valid source. The
config entry gets a new `remote:` field and an optional `branch:`. It has no
`source:`, so the existing source resolution finds the files and sync modes
stay as they are. `remote:` and `source:` cannot both be set, and `remote:`
is allowed only on top-level extras, not in `projects[].extras`.

Then the existing commands choose delivery and sync:

```sh
skillshare extras cursor-rules --add-target .cursor/rules -p
skillshare sync extras -p
```

Install does not sync or run the fetched files. It adds no server, transport,
bidirectional sync or Go dependency.

**Pins.** The fetch resolves a full commit first. When the Contents API
fallback is used, it downloads at that commit, so the pin names the bytes that
were audited. A provider whose API cannot take a ref falls through to Git.
Full 40-hex and 64-hex (SHA-256) commits are valid pins. The commit, tree hash
and file hashes go in the extras root's `.metadata.json`. In a project the pin
also goes in a new `.skillshare/extras.lock.json`:

```json
{"version": 1, "extras": {"cursor-rules": {"source": "...", "commit": "..."}}}
```

Its reader refuses a version above 1. Global mode has no lock, as for global
skills; the commit stays in metadata. In a project, `.skillshare/.gitignore`
ignores the fetched directory and `extras/.metadata.json`; the config and the
lock reproduce them. If the extras root is outside the project, no ignore rule
is written.

**Restore and follow.** A plain `skillshare install -p` restores missing
remote extras at their pins. It also moves an existing, unmodified extra to a
pin that changed, the same rule skills use. A project that declares only
remote extras is restored too. Global `skillshare install` restores missing
extras at the branch tip. Local edits or an unrecorded directory at the
destination need `--force`. `--frozen` checks skills only and does not
restore or verify extras.

**Update.** `skillshare update extras [names... | --all]` works in global and
project mode, like `update agents`. It fetches the branch tip, runs the audit,
replaces the files and moves the pin. It skips an extra with local edits
unless `--force` is given. It supports `--dry-run`, `--skip-audit`,
`--threshold` and `--json`. With several extras, it continues past a failed
or blocked one, reports it and exits non-zero. `update <name>` that finds no
skill but names a remote extra points to `update extras <name>`. A skill
named `extras` is updated with `update skills extras`.

**Change detection.** An extra's recorded and checked hashes include files
named `.skillshare-meta.json` and `.metadata.json` inside it. For extras these
are content, not bookkeeping: sync can deliver them and a symlinked target can
edit them. Skills keep their current hashing.

**Audit.** Fetched files go through the existing audit gate with the same
threshold. A scan that cannot run blocks, and `--force` does not override
that. `--skip-audit` and `--force` mean what they mean for skills. The scanner
now also reads `.mdc` and `.cursorrules` files, as markdown. This applies to
skills too. Passing a scan does not prove content is safe.

**Credentials.** A remote that carries URL credentials is refused, because
the remote is stored in config and the lock. A username-only SSH remote such
as `git@host:...` is allowed. Private sources use Git credential helpers or
the existing token variables. Skill sources keep their current behavior.

**Names and removal.** `--name` names the extra; without it the name comes
from the source. A same-named local extra blocks the install. Repeating an
install on a recorded directory reports it as installed and adds any missing
config entry. A remote extra cannot be renamed in place; the error says to
remove it and install again. `extras remove -p` drops the config entry and
the pin, and keeps the downloaded files, as it does for local extras.
Installing it again fetches the current commit over those kept files when
they are unchanged; edited files need `--force`.

**Copy targets.** After an update, copy-mode targets keep their existing
conflict rule: a changed file needs `sync extras --force`, as for any local
extra whose source changed.

**Older binaries.** Released binaries never open `extras.lock.json`, so their
skill installs cannot drop extras pins. They ignore `remote:` and `branch:` on
read and drop them on their next config save. The extra then looks local with
a missing source; it does not land on a wrong revision. Upgrade every machine
that writes the config before using remote extras.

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
  a ref fall through to Git. The API path still writes files as 0644; the
  lost executable bit is tracked separately.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

This is one acquisition behavior with its config, lock, restore, update,
audit, completion, schema, documentation and translation work. The reference
implementation is about 860 production lines, 1,150 test lines and 110
documentation lines. Its final diff and CI results should be stated on any
reference implementation PR.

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
