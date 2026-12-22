# Feature Proposal: Read-only fleet inventory of skill deployments

## Problem

Issue: [#934](https://github.com/runkids/skillshare/issues/934).

The web UI shows targets on the machine it runs on. Someone who runs Skillshare
on several machines cannot see in one place which skills reached which targets,
because a project target can exist on only one of those machines.

Selecting a skill is also not proof that it was delivered. The sync matrix
(`internal/server/handler_sync_matrix.go`) reports `synced` when the selection
rules choose a skill, without looking in the target.

What a target can show depends on its sync mode:

| Mode | Evidence on disk |
|---|---|
| merge | A link per skill, recorded as `symlink` in the target's `.skillshare-manifest.json` |
| copy | A folder per skill, recorded with a SHA-256 checksum in the same file |
| symlink | The target folder is itself a link to the skill source; there is no manifest |

A manifest record says what a sync did, not what is there now. If someone
deletes a skill's link or copy, its record stays at least until the next sync.
In merge mode it stays even after that if the skill has also left the source.

## Proposed Solution

A standalone, read-only companion outside Skillshare core, in line with the
companion direction discussed in #239. It changes no Skillshare command, server
endpoint, package or configuration field.

- The **exporter** runs on each machine and writes a small, versioned JSON
  snapshot of the targets its owner lists.
- The **consumer** runs anywhere, reads the snapshots given to it and prints
  one report.

### Exporter

The exporter does nothing until the machine's owner writes a setup file with:

- an alias for the machine;
- each target to export: its folder, its skill source folder, and aliases for
  its project and its tool;
- the skills wanted in that target: each one's folder in the source, its entry
  name in the target (which depends on the target's naming setting) and its
  alias.

It reads only those targets, checks them on disk during the export, and does
not read Skillshare's configuration. Each listed skill gets the first state
that fits:

| Order | State | Rule |
|---|---|---|
| 1 | `unknown` | The check could not be made: the target folder or skill source folder is absent or unreadable; or the entry exists but cannot be read; or the target folder is not a link to the source, the entry is a real folder, and the manifest is absent or unreadable |
| 2 | `applied` | The target folder links to the source and the skill is there; or the entry links to that skill in the source; or the entry is a real folder with a checksum in the manifest |
| 3 | `configured` | The check was made and found neither: no such entry, a link that is broken or leads elsewhere, or a folder the manifest does not record as a copy |

A manifest record alone never gives `applied`. For a copy, `applied` means the
folder is present, not that its content is current or unedited.

Every published name comes from the setup file. A target, project, tool or
skill without an alias is left out and never stops the export. Snapshots have
no field for paths, usernames, hostnames, repository names or skill contents. Aliases
must match `[A-Za-z][A-Za-z0-9_-]{0,63}`, which rules out paths, URLs and email
addresses. An alias can still be a real name, so the owner decides what to show.

### Consumer

The operator passes the snapshot files and the expected machine aliases as
arguments. An expected machine without a snapshot is `missing`. A machine with
a snapshot but no entry for the skill shows `no matching deployment`.

The consumer never changes a recorded state; it shows age separately. A
snapshot's time is when its export started. By the reader's
clock it is `stale` when more than 24 hours old, or more than the limit the
operator passes instead, and `fresh` otherwise. A time more than five minutes in the future is shown as
`clock error`.

The consumer refuses a snapshot version it does not know, a machine that is not
expected, and two snapshots for one machine. Both programs refuse malformed
input, unknown fields and duplicate entries, and then write no output.

Snapshots are plain files, moved by copying, Git or Syncthing. There is no
network listener, enrollment, credentials or new sync protocol.

### Example report

All names are invented. The `garden` target exists only on `laptop`, and
`kiosk` only on `desktop`.

```text
skill: review-notes

MACHINE   PROJECT  TOOL    STATE                   SNAPSHOT
laptop    garden   claude  applied                 fresh (2 hours)
desktop   kiosk    codex   configured              fresh (1 hour)
workshop  atlas    claude  applied                 stale (9 days)
attic     -        -       -                       missing
studio    -        -       no matching deployment  fresh (3 hours)
```

## Alternatives Considered

- **Running `skillshare diff` on each machine**: needs no new tool, but gives
  one report per machine to compare by hand. Its `--json` output lists
  differences only and can leave out a skill that was skipped for an invalid
  name, so a skill it does not list is not proven present.
- **[Livery](https://github.com/bowd/livery)**, linked in a comment on #934:
  shows items across machines, but reads each one live over SSH. This proposal
  needs no remote access and can report a machine that is offline.
- **Federation in core, or a web UI for remote hosts**: needs a listener, trust
  between machines and a protocol Skillshare would have to maintain.
- **Sharing configuration through Git or Syncthing only**: shows what each
  machine wants, not what it received.

## Scope

- [ ] Small (1-3 files, < 200 lines)
- [ ] Medium (3-10 files, 200-500 lines)
- [x] Large (10+ files, 500+ lines)

The estimate covers the companion and its tests, not Skillshare core. Tests
would use invented fixtures; the design has not been tried on real machines.

## Open Questions

1. **Where should the companion live?** A separate repository, or a `contrib/`
   directory that Skillshare does not build, import or run?
2. **Are unsigned snapshots acceptable for a first version?** Anyone who can
   write a snapshot file can claim any state for an expected machine.
