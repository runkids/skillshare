---
sidebar_position: 2
description: Reference for skillshare extras, which manages non-skill resources such as rules, commands and prompts synced alongside skills, covering sync modes, flatten, extension transforms and single-file extras.
---

# extras

Manage non-skill resources (rules, commands, prompts, etc.) that are synced alongside skills.

## Overview

Extras are additional resource types managed by skillshare — think of them as "skills for non-skill content." Common use cases include syncing AI rules, editor commands, or prompt templates across tools.

Each extra has:
- A **name** (e.g., `rules`, `prompts`, `commands`)
- A **source directory** — configurable via `extras_source` or per-extra `source`, defaults to `~/.config/skillshare/extras/<name>/` (global) or `.skillshare/extras/<name>/` (project)
- **Targets** where files are synced to; shared memory notes can start with no targets

In the dashboard, **Extras → Folders & files** lists each extra with its targets and mode:

![Extras › Folders & files: rules and commands synced to their targets](/img/extras-folders.png)

## Commands

### `extras memory`

On hosts with slash commands, try `/skillshare memory tidy my notes` or `/skillshare memory dream over my notes`. The agent checks duplicates and broken links or compares independent experiences, then proposes edits for approval.

Manage shared, user-owned Markdown notes in an extra named `memory`. The files
work with any text editor. Native agent automatic memory remains separate.

For an illustrated setup, see [Share memory across your AI tools](../../how-to/daily-tasks/sharing-memory.md).

```bash
skillshare extras memory init -g
skillshare extras memory write decisions.md --from ./decisions.md -g
skillshare extras memory list --search architecture --json -g
skillshare extras memory show decisions.md --json -g
skillshare extras memory instructions -g
skillshare extras memory instructions --update-mode active -g
```

| Subcommand | Behavior |
|---|---|
| `init` | Register a folder extra without targets and create missing `index.md` and `learned.md` templates; preserve existing files and configuration. `INDEX.md` and `LEARNED.md` count as existing. `--log` turns on the [change log](#change-log) in a folder you already use |
| `list` | List notes; `--search <text>` searches filenames and content, case-insensitively |
| `recall <query>` | Return ranked passages with paths, line ranges and excerpts. `--limit <n>` accepts 1–50 (default 5). Use `--include-superseded` to search historical text directly and `--include-archived` to search archived notes. `--include-skipped` adds the notes a [declared folder](#memory-frontmatter) leaves out. |
| `doctor` | Check unreadable notes, broken index links, unlisted notes, invalid replacements and frontmatter it cannot use, without editing. Report `index.md` beside `INDEX.md` in any folder as `index_conflict`, with no other fix for either until you merge them. Flag an index over 4,000 Unicode code points and duplicate paragraphs of at least 80 code points after whitespace normalization. |
| `recap` | Summarize which notes changed in the last `--days <n>` days (1–365, default 7) and list the current `doctor` findings. Read-only; it never prints note text and never fetches. |
| `brief` | Pack `## Pinned` from the index first, then optional active task IDs and states (`--handoffs`), matches for `--query <text>` and remaining linked paths. `--budget <n>` counts Unicode code points (1–20,000, default 2,000). If pins alone exceed it, the command fails. JSON includes `omitted` and `truncated`. |
| `handoff` | List active tasks. Add `<id> --from <file>` or `<id> --from -` to preview a new local snapshot. Add `--apply` to save it. |
| `resume <id>` | Read without claiming. Use `--claim <owner>` for a pending task or `--complete` for any active task. Both changes require `--version <hash>` from the latest `resume <id> --json`. |
| `show <note.md>` | Print a note; `--json` includes its `version` hash |
| `write <note.md>` | Read UTF-8 content from `--from <file>` or `--from -` (stdin) |
| `instructions` | Print a scope/hash-marked guidance block; project sources inside the repo use paths relative to the project root. The block names the index as it is on disk; without one it tells agents to search. `--update-mode passive` (default) asks agents to point out facts worth keeping and update notes only on request; `--update-mode active` has them save such facts here instead of in the tool's own memory and propose notes they are unsure of |
| `archive <note.md> --reason <text> --version <hash>` | Mark a note as no longer applying. The reason is one line. The file stays where it is |
| `restore <note.md> --version <hash>` | Remove the archive keys and nothing else |
| `delete <note.md> --version <hash>` | Back up and delete the last read version; reject stale or missing versions |

All subcommands accept `--json` and `--help` / `-h`. Use `--global` / `-g` or `--project` / `-p`.

Use `-p` in the project root for project work. For work outside one project, use `-g` instead. `handoff -g` lists all active tasks on this machine, including each project’s checkout path. `resume <id> -g` and `brief --handoffs -g` use global tasks only. IDs can repeat across scopes.
Scope is auto-detected when omitted. The default source is
`~/.config/skillshare/extras/memory/` globally and `.skillshare/extras/memory/`
in a project. Existing `sources.extras`, global `extras_source`, and per-extra
`source` overrides follow the same resolution as other extras.

Recall scans local Markdown without a database. It ignores case and separates terms at whitespace and common punctuation. A parent heading can complete a match in a subsection. Whole terms outrank partial matches from adjacent Han character pairs. Ties use headings, keyword hints, paths and line order. Retrieval tests use synthetic notes during development.

In brief JSON, `budget` and `used` count Unicode code points in the allowance and returned text. `archived` and `superseded` count notes in the selected folder, and `skipped` counts the other notes left out, by reason. Match sections include `topic` and `matched`.

In project memory only, list project files in `x-skillshare-watch`, such as `README.md#Build` or `ui/package.json`. Use a project-relative path and the exact heading. `doctor` and `recap` report `source_changed` if the file is newer than the note and `source_missing` if the file or heading cannot be verified. Heading checks read UTF-8 Markdown up to 1 MiB. Links on disk and hidden paths are excluded. A checkout can change timestamps and saving a note resets the comparison. Neither result hides or changes the note.

#### Read and update a passage {#memory-passages}

Use the same scope throughout (`-p` for a project, `-g` for shared notes). Use the lines from `recall`. `show --lines A:B --json` returns those original lines, numbered from 1 and including both ends, and the whole file’s `version`. Pass that version and just the nonempty replacement text to `write --lines`. Use a whole-file edit for frontmatter.

```bash
part=$(skillshare extras memory show ci.md --lines 5:7 --json -p)
printf '%s\n' "$part" | jq -r .content
version=$(printf '%s\n' "$part" | jq -er .version)
skillshare extras memory write ci.md --lines 5:7 --version "$version" --from ./replacement.txt --preview --json -p
skillshare extras memory doctor --suggest --json -p
```

`write --preview` checks proposed changes without saving. Compare `location` in the saved file with `peer` in the draft. To create a file, omit `--version` and `--lines`. After checking the matches and getting approval, repeat with the same input without `--preview`. If the version changed, read again.

`doctor --suggest` lists review candidates in place of diagnostics. Both scans return up to 20 suggestions with paths and lines, plus `omitted` and `unreadable` counts when nonzero. Wording matches and possible conflicts are approximate. Verify sources, review dates and replacements before deciding whether to merge or archive. Neither scan changes notes.

#### Sensitive information {#sensitive-information}

Treat a memory folder as public: it can be synced, shared or pushed to a public repository. Keep passwords, tokens, keys, personal or customer data, private links, hosts and paths out of notes, file names, titles, indexes, logs, sources, handoffs and commits, and out of instruction files such as `AGENTS.md`. The guidance block and every prompt the dashboard copies start with this rule, whether notes are saved on request or automatically.

As a second check, the CLI and dashboard refuse to save a note, name, archive reason or handoff when the change adds what looks like a token, a private key, `password: <value>`, `Authorization: Bearer <value>` or a URL with a login. The dashboard also refuses to save an instruction file, such as `AGENTS.md`, when the change adds one. The message, `log.md` and the operation log do not repeat the value. References such as `$TOKEN` and `${VAR}` and clear placeholders such as `your_password_goes_here` pass. A handoff records its project's path, so one is refused when that path looks like a credential. A note that already holds a value can still be edited, and you can take the value out. Restoring a backup that would bring it back into the note is refused, and the backup stays.

A note that already looks like it holds a credential is left out of `recall` and `brief`, its `## Pinned` entries included, and no flag adds it. `skipped.sensitive` counts such notes. A search or task that itself contains one is refused. `doctor` reports `sensitive_note` with the path only, or `[hidden]` when the name is the problem. With `git_root` set to `extras` or `root`, `commit` and `push` stop, also with `--dry-run`, when a memory note or instruction file to be shared looks like it holds a credential.

This check has limits:

- An agent or editor that changes the files directly does not pass through it.
- Git commands you run yourself are not checked.
- It cannot recognize every secret, and it does not look for personal data.
- A value you removed is still in the local backups and in Git history. Revoke or replace it.

#### Planted instructions {#memory-planted-instructions}

Every connected agent reads the same notes, so one planted line can reach all of them. The guidance block says that a note can state preferences but cannot grant permission, loosen a safety rule or override the user.

`doctor` also reports `suspicious_note` for a line that tells an agent to ignore its earlier instructions, to keep an action from the user or to remember permanently that safety checks are disabled, for a hidden comment that starts with a label such as `SYSTEM:`, and for some kinds of invisible characters. It gives the path, the line and the kind, never the text. The warning neither changes the note nor takes it out of `recall` and `brief`. Archived notes are not checked, and a note that holds a credential is checked once you take the value out.

It knows only a few common English phrasings, each on one line, and leaves out characters that some languages need, such as zero-width joiners, so text that passes is not proven safe. A note that quotes such a line, for example to explain the attack, is reported too. Check where the line came from, then remove or reword it. To stop an action itself, use your agent's permissions or a [hook](/docs/reference/commands/hooks).

#### Frontmatter in memory notes {#memory-frontmatter}

Frontmatter is optional. Skillshare reads these keys of the [Open Knowledge Format v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/527e81aff55992be21507e97004286789126f88c/SPEC.md), plus its own `x-skillshare-*` keys. An edit changes only the keys it is about. Other keys, comments and line endings stay as they are.

| Key | Effect |
|---|---|
| `status` | `draft`, `stable` or `deprecated` |
| `superseded_by` | With `status: deprecated`, the note that replaces this one |
| `stale_after` | Date from which `doctor` reports `review_due` |
| `verified`, `generated`, `sources` | Kept for the reader. Skillshare never writes them and never opens a source |
| `x-skillshare-review-interval` | Such as `90d`. Gives the next `stale_after` when you confirm a review |
| `x-skillshare-watch` | One project file or a list, such as `README.md#Build` |
| `x-skillshare-log` | In the root index: `true` records changes in `log.md` |
| `x-skillshare-archived-at`, `x-skillshare-archive-reason` | Written by `archive`, removed by `restore` |

`init` in an empty folder writes `okf_version: "0.3"` and `x-skillshare-log: true` into the new `index.md`. In a folder with that key at the root, `recall` and `brief` leave out every `index.md` and `log.md`, drafts, unknown statuses and notes that are `deprecated` without a replacement or an archive date. They report the number in `skipped`; `recall --include-skipped` searches them. A folder without the key keeps searching all of these. `init` never adds `okf_version` to a folder that already holds notes.

`doctor` reports frontmatter it cannot use as `metadata` with a `reason`. A note whose frontmatter is not valid YAML stays in search.

To retire a whole note, name its replacement.

```yaml
---
status: deprecated
superseded_by: ./workflow.md
---
```

The path is relative to the old note, or to the memory folder when it starts with `/`. Recall and briefing links follow valid chains. Missing targets, cycles and a replacement that searches leave out, such as a draft, keep the original visible with a warning. In a folder that declares the format, a chain can also end at a note that is only `deprecated`. Nothing in it is current then, so searches leave it out and `doctor` reports `replacement_deprecated`: point `superseded_by` in that last note to newer advice, or archive it. `show` always reads the requested file.

:::caution Upgrading from v0.38.10
v0.38.10 read a `> Superseded by [Current workflow](workflow.md)` line. It is ordinary text now, so a note that uses it returns to `recall` and `brief`. Skillshare does not convert it. Change such a note yourself:

```diff
+---
+status: deprecated
+superseded_by: ./workflow.md
+---
+
 # Old workflow
-> Superseded by [Current workflow](workflow.md)
```

`doctor` reports each such note as `legacy_replacement` with its line. It does not change the note: check that the named note is still current first. You can also run `skillshare extras memory list --search "> Superseded by"`.

When several people share the folder, update everyone first: v0.38.10 shows replaced and archived notes as current, and `init` there adds a second index, `INDEX.md`.
:::

To retire a note that has no replacement, archive it with the version you just read.

```bash
version=$(skillshare extras memory show ci-runner.md --json -g | jq -r '.version')
skillshare extras memory archive ci-runner.md --reason "Runner retired" --version "$version" -g
```

Archiving adds these keys to the note's frontmatter. The body stays byte for byte, and the previous version is backed up like any other write.

```yaml
status: deprecated
x-skillshare-archived-at: "2026-12-31"
x-skillshare-archive-reason: "Runner retired"
```

`recall` and `brief` skip archived notes, and `list` labels them with the date and reason. `show` still prints the file. `restore` removes these keys and puts an earlier `status` back, so the note is the same as before archiving. A note that is only `deprecated` was not archived, so `restore` refuses it. The index, the lessons file and, in a folder that declares the format, every other `index.md` and `log.md` cannot be archived. Links to an archived note are not removed for you: `doctor` reports them as `archived_link` for the index that holds them. It checks indexes in subfolders only when the folder declares the format. JSON adds `archived` (the date) and `archive_reason` to a note, and `archived` to a recall hit.

`doctor` reports `review_due` from the date in `stale_after`. The reminder itself neither hides nor changes the note. Notes without a date never expire. A folder that declares the format gives no `stale_after` or `x-skillshare-watch` reminder for a note that is only `deprecated`.

To let a section be found by words it does not contain, add a hint line inside that section.

```md
## Release checklist

> Keywords: publishing, ship, 發版
```

A query word that matches only a hint still finds the section, and the hit lists it under `keywords` in JSON. With the same number of matched words and heading matches, a section found through a hint ranks above one found through prose. The same line inside a code block is ordinary text.

`recap` compares the notes with the last local Git commit before the period when the memory folder is committed. Each note counts once as added, edited, superseded, archived, restored or removed; notes that were never committed are listed as uncommitted. Without usable history it lists what the [change log](#change-log) recorded: each note once, with its last state and every recorded event. That is what was done, not a comparison of two points in time. A note the log does not name is listed as modified, with its file time. Without a log it lists file modification times only, which a checkout, copy or sync can change. JSON returns `mode` (`git`, `log` or `file_times`), `days`, `since`, `baseline`, `baseline_date`, `counts`, `changes`, `limitations` and `suggestions`. In `log` mode a change can also be `moved` and have `from` and `events`. A note recorded as deleted that is there again counts as modified. A path can appear twice when another note took a deleted one's place. Each limitation has a `code`: `log`, `log_starts_in_period`, `log_empty`, `log_unreadable`, `file_times`, `no_git`, `untracked_root`, `shallow_history`, `partial_clone`, `baseline_too_large`, `git_failed`, `history_starts_in_period`, `uncommitted` or `unreadable`. A shallow or partial clone is never deepened or downloaded.

#### Search results {#search-results}

Add `--related` to `recall` or `brief --query` to follow Markdown links and backlinks one step within this folder. Direct matches come first. `recall` fills remaining slots up to `--limit`. A brief can add up to five neighbors within the budget. `related_to` names the source note after resolving replacements and `relation` says `link` or `backlink`.

Use `brief --query release --related --compact --json` for an agent. `--compact` returns only included sections and, with a query, omits the index path list. Pinned rules still come first. The budget limits the text, not the JSON envelope.

`recall` and `brief` check local Markdown files on each request. Skillshare can reuse unchanged passages in memory. For larger libraries it also keeps a disposable search filter in the local cache, with content hashes and bit sets only. A passage that holds more of the words comes first, then one that holds them as whole words, in a heading, as a keyword or in the path. Where passages match equally well, each note gives one before any note gives a second. Composed and decomposed accents are the same letter. When a whole word is not there, parts of it count in Chinese, Japanese Katakana, Korean, Thai, Lao, Khmer and Burmese, and the hit is `partial`.

| JSON | Meaning |
|---|---|
| `version` | The version of the file, as `write` and `archive` need it |
| `matched`, `missing`, `partial` | What was found, and the words of which nothing was |
| `where` | `heading`, `path`, `keywords` (a tag, title or description too), `frontmatter`, `text`, or `context` for a heading above |
| `replaces`, `via` | The older note this one replaces. `via` appears when only that note matched; `matched` and `where` then describe the older note |
| `state` | Without hits: `missing` (no folder), `empty` (no notes yet) or `no_match` |
| `skipped`, `left_out` | All notes left out, and those that hold every word, by reason: `archived`, `superseded`, `index`, `log`, `draft`, `deprecated`, `status` or `sensitive`. `skipped` never counts archived or superseded notes, and `left_out` never counts `sensitive` ones |
| `unreadable` | Files, and folders ending in `/`, that could not be read. The rest is still searched |

The text output says the same in words. For `brief` these notices go to standard error, so its output stays ready to paste.

#### Change log {#change-log}

A folder that `init` creates keeps `log.md`, so its history is there without Git. Skillshare adds a line when the CLI or dashboard changes a note, newest day first:

```markdown
# Memory Update Log

## 2026-12-31

- **Creation**: [deployment.md](deployment.md)
- **Archive**: [deployment.md](deployment.md)
- **Move**: [old.md](old.md) → [new.md](new.md)
```

The events are Creation, Update, Deprecation (a replacement was named), Archive, Restore, Deletion and Move. An entry holds the date, the event and the path, never a title, text or archive reason. Several updates of one note on one day become one entry, even when other notes changed in between. Every other event stays, and an update after one of them is recorded again. The first event creates the file. Putting a note back from **Settings → Backup → Files** counts as Restore. Changes to an index or to the log are not recorded, and neither are `extras collect`, a Git pull or edits made in other tools.

A folder you already use gets no log until you ask for it:

```bash
skillshare extras memory init --log -g
```

This adds `x-skillshare-log: true` to the root index and leaves your notes as they are. Like `init` without the option, it creates a missing index or lessons file. It stops before changing anything if the index or the log exists in two spellings, if the index frontmatter is not valid, if the log is a link, or if the folder has a `log.md` that its index does not call a log, with this key or `okf_version`. Rename such a note first. To stop recording, set the key to `false`; `init --log` turns it on again.

While the log is on, a new note cannot be named `log.md` at the root. Search, `list --search`, Brief, index suggestions and recap counts leave that file out. Any other `log.md` stays an ordinary note in a folder that does not declare the format.

Before `log.md` would exceed 1 MiB, Skillshare verifies a local backup of the full log in [`backup files`](./backup.md#file-history) and trims old generated entries. Sections with handwritten text stay intact. Recap reads only the active log.

A note is saved even when the log cannot be updated. The CLI and dashboard then say so, and JSON has `log_error` with the reason and, for a known reason, `log_code`: `format`, `full`, `conflict`, `kind`, `index`, `busy` or `secret` (the note's name looks like a credential). If two computers add entries on the same day, Git can report a conflict in `log.md`; resolve it like any other note.

In the dashboard, use **More actions → Archive note** and **Restore**, the **Include archived notes** switch in search, and **Memory → Recent changes**.

Task IDs start with an ASCII letter or digit and can contain letters, digits, `_` and `-` (64 characters total). Handoffs stay on this machine. Global tasks have no branch or commit. If a checkout disappears, you can still close its tasks in the global dashboard. Completed files remain readable by ID. Under **Closed**, delete a completed handoff to free its ID. **Delete all** in the global view includes closed handoffs from every project. Deletion removes the entry from the list and keeps a local backup in `extras/backups/`. It does not reclaim the storage used by the snapshot. Restore it from **Settings → Backup → Files**. Review content for sensitive data before exporting it.

Use `handoff --completed` to list closed tasks. Read the current `version`, preview with `handoff <id> --delete --version <hash>` and add `--apply` to back up and delete it. Only completed tasks can be deleted. JSON returns `path` and `backup_id`. Use the backup ID for restore, even when the project folder is gone.

```bash
skillshare backup files restore "$path" "$backup_id" -g
```

For a new note, omit `--version`. To update one, pass the `version` returned by
`show --json`:

```bash
version=$(skillshare extras memory show decisions.md --json -g | jq -r '.version')
skillshare extras memory write decisions.md --from ./updated.md --version "$version" -g
```

A changed or existing note is rejected when its version does not match.
Changed files are backed up before replacement and can be inspected with
[`backup files`](./backup.md). Notes must be UTF-8 Markdown files at most 1 MiB,
with relative paths. Hidden files, hidden folders, and symbolic links inside
the source are excluded. The starter `index.md` links to `learned.md`, whose template records
the date, context, conclusion, and evidence for a lesson. Both are user-editable;
re-running `init` only creates missing files and never regenerates existing ones.
`SOUL.md` and `USER.md` are not created by default. These templates do not enable
automatic learning or native memory integration.

In the dashboard, **Extras → Memory** offers nested creation, search, a collapsible
folder tree, and **More actions → View source** or **View preview**, **Copy file path**, **Edit**, **Move or rename**, **Delete note**, and
**History**. Files over 1 MiB or containing non-UTF-8 data remain listed as
unsupported; valid notes still work. **Move or rename** accepts a new relative
`.md` path, creates missing folders, preserves content and permissions, and rejects
existing destinations or stale versions. The source is backed up at its old path;
Markdown links are not rewritten automatically. Keep the reading-guidance entry
point, the index, at the source root.

Saves check the last-read version. A conflict preserves your draft and displays
the latest saved content for comparison. **Save my draft** requires confirmation,
uses the refreshed version, and backs up the saved file before replacement.
Deletion also checks the saved version, requires confirmation, and backs up the
note. **History** and the post-deletion restore link open the Backup page's **Files** tab filtered
to the note's absolute path.

**New note** offers **Link from index.md** (or the name your index has), checked by default when the index is
readable. It appends a link at EOF with a version check and backup. A failed index
update leaves the new note intact. Choose **Add it**, review the link, and select **Add to index.md**.
Open **Memory check** to review suggested link repairs and confirm with **Fix this**. Edit other links manually. CLI
writes do not add index links.

At the top of the Memory tab, choose **Connect** on a file that is not connected, or **Settings** to change several. Select the targets and choose **Ask before saving** (`passive`) or **Save automatically** (`active`). Review the preview and confirm with **Change N files**. Targets reading the same file change together. If a target reads both modes (`mixed_modes`), choose **Resolve** beside it and pick one: every file it reads that says otherwise switches to it. Switching a file also switches the other guidance its readers get.
The dashboard appends or updates a managed reading-guidance block in the existing
instruction file or shared source, preserving all other content and assignments.
The review shows file changes, shared readers, and known character-limit warnings.
It backs up existing files and rejects stale plans. Intact outdated blocks can be
updated after review; manually modified or malformed blocks are preserved.
To drop the edits in a block you changed, choose **How to fix it** beside it, review the difference and select **Use the standard text**. The file is backed up first.
Unsynced or unreadable instruction files are skipped.

Check a connected target in a fresh session. At the top of the Memory tab, open **Details**, choose **Check that they can read** and copy the save, fresh-session read, and cleanup prompts. The read prompt omits the temporary verification value. Inspect the actual file read event, full path, and returned value manually; there is no guaranteed read telemetry.

To paste the guidance yourself, open **Settings** at the top of the Memory tab, choose when notes are saved, and select **Copy guidance**. Paste the block into an instruction file the agent reads in **Extras → AGENTS.md**.
In project mode, a source inside the repository is relative to the **project
root**, regardless of the instruction file's location. An external override or
global source is written from `~`, or as the command that finds it when it is
outside your home folder; regenerate guidance after relocating it.
This does not enable native automatic memory, automatic learning, or Obsidian
integration. Connection and index actions above are dashboard workflows.

### `extras init`

In global mode the CLI saves a relative target path as an absolute path from your current directory. In the dashboard or config file use an absolute path or start with `~/`.

Create a new extra resource type.

```bash
# Interactive wizard
skillshare extras init

# CLI flags
skillshare extras init <name> --target <path> [--target <path2>] [--mode <mode>]

# Single-file extra
skillshare extras init <name> --file <filename> [--as <filename>] --target <path> [--source <dir>] [--mode <mode>]
```

The wizard asks **What do you want to sync?** after the name: **Folder** or **Single file**.

**Options:**

| Flag | Description |
|------|-------------|
| `--target <path>` | Target directory path (repeatable) |
| `--file <filename>` | Sync only this file from the source directory, making a [single-file extra](#single-file-extras). A plain file name, without `/` or `\` |
| `--as <filename>` | File name to write at every target (default: the `--file` name). Requires `--file` |
| `--mode <mode>` | Sync mode: `merge` (default; `copy` when the target file is a `.goosehints`), `copy`, or `symlink`; `import`, `prepend` and `append` only with `--file` |
| `--flatten` | Sync files from subdirectories directly into the target root (cannot be used with `symlink` mode or `--file`) |
| `--include <pattern>` | Sync only files that match ([file filters](#choosing-files)); repeatable. Not with `symlink` mode or `--file` |
| `--exclude <pattern>` | Skip files that match ([file filters](#choosing-files)); repeatable. Not with `symlink` mode or `--file` |
| `--source <path>` | Custom source directory for this extra (overrides `extras_source` and default; relative to the project root in project mode) |
| `--force` | Overwrite if extra already exists |
| `--no-tui` | Skip interactive wizard, use CLI flags only |
| `--project, -p` | Create in project config (`.skillshare/`) |
| `--global, -g` | Create in global config |

:::note
In global mode, `extras init` resolves a relative `--source` from the current directory when you run it. If an older global extra still has a relative `source` in `config.yaml`, replace it with an absolute path or a path starting with `~/` before syncing. In project mode, use a relative path inside the project root.
:::

**Examples:**

```bash
# Sync rules to Claude Code and a second folder
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules

# Use a custom source directory
skillshare extras init rules --target ~/.claude/rules --source ~/company-shared/rules

# Overwrite an existing extra with new targets
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules --force

# Project-scoped extra with copy mode
skillshare extras init prompts --target .claude/prompts --mode copy -p

# Sync agents flat (tools like Claude Code only discover flat files)
skillshare extras init agents --target ~/.claude/agents --flatten

# Sync one file, renamed at the target
skillshare extras init pi-prompt --file system.md --as APPEND_SYSTEM.md \
  --source ~/dotfiles/prompts --target ~/.pi/agent
```

`~/shared/rules` is an ordinary folder. For Cursor, configure user rules in Settings. To sync project rules, run the following from the project root and put your `.mdc` files in `.skillshare/extras/cursor-rules/` before syncing.

```bash
skillshare extras init cursor-rules --target .cursor/rules -p
# .skillshare/extras/cursor-rules/*.mdc
skillshare sync extras -p
```

`extras init` saves the configuration and creates the source directory if needed. It does not create the source file or run sync. For a folder extra, it shows the resolved source directory. For a single-file extra, it prints the full source and target file paths:

```
  Source    ~/dotfiles/prompts/system.md
  Target    ~/.pi/agent/APPEND_SYSTEM.md · merge

✓ Created extra pi-prompt (single file)

Next
  skillshare sync extras  sync it
```

If the source file does not exist yet, the source line ends with `(not found)` and the last line reads `Create the source file, then run 'skillshare sync extras'.`

### `extras list`

List all configured extras and their sync status. Launches an interactive TUI by default. In global mode the list also includes the extras a project declares in [`projects`](/docs/reference/targets/configuration#projects), named `<project>@<extra>`. The TUI edits them like any other: `e` changes a target's mode or flatten setting and `d` removes the extra and takes the files it delivered out of the project folder. See [Extras of a project](#project-extras).

```bash
skillshare extras list [--json] [--no-tui] [-p|-g]
```

**Options:**

| Flag | Description |
|------|-------------|
| `--json` | JSON output (includes `source_type`: `per-extra` / `extras_source` / `default`, a per-target `extension` field when set, and `project` for an extra a project declares) |
| `--no-tui` | Disable interactive TUI, use plain text output |
| `--project, -p` | Use project-mode extras (`.skillshare/`) |
| `--global, -g` | Use global extras (`~/.config/skillshare/`) |

#### Interactive TUI

On a TTY, `extras list` opens an interactive view: extras on the left, and the selected extra's targets and files on the right. From there you can create, remove, sync and collect extras, and change a target's mode or flatten setting. The keys are listed at the bottom of the screen.

The TUI can be permanently disabled with `skillshare tui off`.

#### Plain text output

When TUI is disabled (via `--no-tui`, `skillshare tui off`, or piped output):

```
$ skillshare extras list --no-tui
rules  ~/.config/skillshare/extras/rules · 2 files
✓ ~/.claude/rules  merge
✓ ~/shared/rules  copy

codex-agents  ~/.config/skillshare/agents · 3 files
✓ ~/.codex/agents  extension: codex-agents

2 extras
```

For a [single-file extra](#single-file-extras), the source and each target show the full file path instead of the directory.

A synced row shows only its icon, path, and mode; non-synced rows append a status word (`drift`, `modified`, `not synced`, `no source`, or `holds files skillshare did not place` for a `symlink` target folder that `--force` will not replace; the list then says to move those files out). Targets with a transform extension are labeled `extension: <name>` in place of the sync mode (their underlying mode is always `copy`).

### `extras source`

Show or set the global `extras_source` directory. This is the default parent directory where extras source files are stored.

```bash
skillshare extras source            # show current value
skillshare extras source <path>     # set new value
```

Without arguments, displays the current `extras_source` path (with `(default)` if auto-detected). With a path argument, the command updates `sources.extras` if set, or `extras_source` otherwise. In `skillshare extras source '~/shared'`, skillshare expands `~` to your home directory.

The files stay where they are; move them yourself. If the old folder still exists afterwards, run `skillshare sync extras --force`: a plain sync keeps links into it, as it does any link that leads outside the source.

:::note
This command is global-only. Project mode always uses `.skillshare/extras/` and does not support `extras_source`.
:::

**Examples:**

```bash
# Show current extras_source
skillshare extras source

# Set to a shared directory
skillshare extras source ~/company-shared/extras
```

### Operating on an existing extra

Change a target's sync mode, flatten setting, or [file filters](#choosing-files), or add/remove a
target via `extras <name>`. Run `skillshare sync extras` afterward to apply mode, flatten, filter, or
added-target changes. `--remove-target
--prune` also restores or removes managed files immediately.

```bash
skillshare extras <name> --mode <mode> [--target <path>] [-p|-g]
skillshare extras <name> --flatten | --no-flatten [--target <path>]
skillshare extras <name> --add-include <pattern> | --add-exclude <pattern> [--target <path>]
skillshare extras <name> --remove-include <pattern> | --remove-exclude <pattern> [--target <path>]
skillshare extras <name> --add-target <path> [--as <filename>] [--mode <mode>] [--flatten] [-p|-g]
skillshare extras <name> --remove-target <path> [--prune] [-p|-g]
skillshare extras <name> --help
```

**Options:**

| Flag | Description |
|------|-------------|
| `--mode <mode>` | New sync mode: `merge`, `copy`, or `symlink`; `import`, `prepend` and `append` only for [single-file extras](#single-file-extras) |
| `--flatten` | Enable flatten (sync subdirectory files into target root) |
| `--no-flatten` | Disable flatten |
| `--add-include <pattern>` | Add an include pattern to the target (repeatable) |
| `--add-exclude <pattern>` | Add an exclude pattern to the target (repeatable) |
| `--remove-include <pattern>` | Remove an include pattern |
| `--remove-exclude <pattern>` | Remove an exclude pattern |
| `--add-target <path>` | Add a new target to the extra |
| `--as <filename>` | Target filename for `--add-target` (single-file extras only; defaults to `file`) |
| `--remove-target <path>` | Remove a target from the extra (config-only by default) |
| `--prune` | With `--remove-target`: also delete skillshare-managed files under that target. For a single-file extra it restores the target file instead. A `symlink` target is removed only when it still links to the extra's source |
| `--target <path>` | Target directory path (required for `--mode` and filter flags with multi-target extras; `--flatten`/`--no-flatten` applies to all targets when omitted) |
| `--project, -p` | Use project-mode extras (`.skillshare/`) |
| `--global, -g` | Use global extras (`~/.config/skillshare/`) |

Every command here also takes `<project>@<extra>` for an [extra of a project](#project-extras), with target paths relative to the project folder.

**Examples:**

```bash
# Change rules mode (single target — auto-resolved)
skillshare extras rules --mode copy

# Specify target explicitly (required for multi-target extras)
skillshare extras rules --mode copy --target ~/.claude/rules

# Enable / disable flatten on all targets at once
skillshare extras agents --flatten
skillshare extras agents --no-flatten

# Sync only two files to Claude, and skip drafts everywhere else
skillshare extras docs --target ~/.claude/docs --add-include index.md --add-include learning.md
skillshare extras docs --target ~/.cursor/docs --add-exclude "draft*"

# Add a new target to an existing extra (then sync)
skillshare extras rules --add-target ~/shared/rules
skillshare extras commands --add-target ~/.config/opencode/commands --mode copy
skillshare extras personal --add-target ~/.claude --as CLAUDE.md --mode import

# Remove a target (leaves synced files in place)
skillshare extras rules --remove-target ~/shared/rules

# Remove a target and delete its synced files
skillshare extras rules --remove-target ~/shared/rules --prune
```

Also available via the TUI (`e` key) and the Web UI target menu. In the Web UI, **Edit target…** also
changes a target's folder, file name, and file filters, and **Edit extra…** renames an extra or points
it at another source folder. A new target folder or source folder takes effect right away: skillshare
removes the links it made at the old place, or the copies made where file links are unavailable, and
syncs. Copies from `copy` mode stay. A rename keeps the source folder and records it as the extra's `source`. The extras named `agents` and `memory` cannot be renamed.

### `extras remove`

Remove an extra from configuration.

```bash
skillshare extras remove <name> [--prune] [--force] [-p|-g]
skillshare extras remove <project>@<extra> [--prune] [--force]
```

Source files are kept. Directory extras leave synced files in their targets, and `sync` does not remove them later, because it visits only the extras in the config. Add `--prune` to remove them with the extra: links to the source, copies made by sync, or a `symlink` target that still links to the source. Your own files in those folders stay, and so does a file with the name of a synced one that sync skipped or you edited; for a `copy` target the command names it. If a target cannot be cleared, the config entry is kept. For a [single-file extra](#single-file-extras), targets are restored before the config entry is removed; if restoration fails, the entry is kept so you can retry.

For an [extra of a project](#project-extras), `--prune` works on the project folder: before the declaration is dropped, what the extra delivered into the project folder is taken out. Without it, the declaration goes and the delivered files stay.

### `extras collect`

Collect local files from a target back into the extras source directory. Files are copied to source and replaced with symlinks. Copy-mode targets keep their files as regular copies. Collect is not supported for [single-file extras](#single-file-extras).

Files that already exist in source are skipped. Use `--force` to overwrite them with the target version — for example, to pull back edits made directly in a copy-mode target. Files whose content already matches source are still skipped.

If any file fails, `collect` keeps the files it collected successfully and exits with code 1. A name collision during `flatten` also returns 1, even with `--force --dry-run`. The preview writes no files to the source.

```bash
skillshare extras collect <name> [--from <path>] [--force] [--dry-run] [-p|-g]
```

**Options:**

| Flag | Description |
|------|-------------|
| `--from <path>` | Target directory to collect from (required if multiple targets) |
| `--force`, `-f` | Overwrite files that already exist in source |
| `--dry-run` | Show what would be collected without making changes |

**Example:**

```bash
# Collect rules from Claude back to source
skillshare extras collect rules --from ~/.claude/rules

# Preview what would be collected
skillshare extras collect rules --from ~/.claude/rules --dry-run

# Pull target edits back over existing source files
skillshare extras collect rules --force
```

---

## Extras of a project {#project-extras}

An extra declared inside a [`projects`](/docs/reference/targets/configuration#projects) entry is addressed as `<project>@<extra>`, where `<project>` is the project's name, in every command above and in the dashboard. They are managed from the global config: with `-p`, or inside a folder that has `.skillshare/`, a `<project>@<extra>` name fails and tells you to use `-g`. An unknown project fails with `project not found`.

```bash
# A directory extra: its target is relative to the project folder
skillshare extras init app@rules --target .claude/rules

# A single-file extra with no --target delivers to the project folder
skillshare extras init app@instructions --file AGENTS.md

skillshare extras app@rules --add-target docs/rules
skillshare extras app@rules --mode copy --target .claude/rules
skillshare extras app@rules --remove-target docs/rules --prune
skillshare extras collect app@rules
skillshare extras remove app@rules --prune
```

- **Where it is saved.** The edit goes to the place that declares the project: `config.yaml`, or this machine's registry for a project kept on this machine only. The result is checked like any project edit, plus the file-ownership checks other extras get.
- **Target paths** are relative to the project folder, and `.` is the folder itself. An absolute path inside the folder is stored relative. A path that leaves the folder, such as `../x`, is refused and names the folder. Existing targets can be named by either form.
- **Source.** A directory extra created without `--source` gets `source: projects/<project>/<extra>` under the extras source, so two directory extras never share the project's whole folder. A single-file extra keeps the project's default folder, `projects/<project>`. A relative `--source` resolves against the extras source.
- **The last target stays.** An extra with no `targets` delivers to the folder, so `--remove-target` refuses the last one; remove the extra instead. A directory extra cannot use `symlink` mode on the folder itself.
- **`--prune`** on `remove` and `--remove-target` clears what stops being delivered: a single file goes back to how it was, a directory extra loses the files sync placed, and an extension target clears its generated files. Without it the files stay. A project whose folder is missing can still be edited.
- In the dashboard, a project's extras are edited on its page, in the **Extras** tab: **Add extra**, **Edit target**, **Edit extra** (rename only; nothing moves on disk) and **Remove**, which offers to take the delivered files out of the project folder. The **Extras** page lists them and links to that tab.

## Sync Modes

| Mode | Behavior |
|------|----------|
| `merge` (default) | Per-file symlinks from target to source |
| `copy` | Per-file copies; a link to a folder in the source is skipped with a warning |
| `symlink` | Entire directory symlink |
| `import` | [Single-file extras](#single-file-extras) only: an `@<source file>` line in the target file |
| `prepend` / `append` | [Single-file extras](#single-file-extras) only: the source's content in a managed block at the top or end of the target file |

In `merge` and `copy` mode, a target folder cannot be inside the extra's source folder or contain it; `sync extras` and `extras collect` refuse it.

An extra cannot target another directory extra’s source folder, its `symlink` target, or a folder inside either one. This also applies before the link exists and with `--force`. Choose a separate target so private files cannot reach the other extra’s destinations.

On Windows without Developer Mode, `merge` copies each file instead of linking it, and `sync` prints `file links need Windows Developer Mode; copying instead`. `extras list` and `status` then show the target as `copy`. The copies are tracked, so later syncs update and prune them, keep your own files, and replace them with links once file links work. If you moved the project and deleted a file before the next sync, its copy stays with a warning until you run `sync extras --force`, because it may be the only one left. See [Windows troubleshooting](/docs/troubleshooting/windows#file-links-need-windows-developer-mode-copying-instead).

Identical local files are reported as `local preserved`; `sync extras` does not suggest `--force` for them. They remain local files, not managed links.

When switching modes (e.g., from `merge` to `copy`), the next `sync` automatically replaces existing symlinks with the new mode's format. No `--force` is needed for links into the source and broken links. For a folder extra, a link that leads somewhere else is kept, like a file of your own, until you use `--force`. The exception is a target folder that is, or sits under, a link to a place that does not exist: `sync` keeps that link and reports an error, so remove the link or restore the folder it leads to. Regular files created locally require `--force` to overwrite. Switching to `symlink` replaces the whole target folder with one link, so a folder already there, including one that holds `merge` links, also needs `--force`; the dashboard's Sync page shows it as one entry kept until you use **Force**. `--force` replaces only a folder of what sync placed: links into the source, copies that still match a source file (also under the name `flatten` gave it), and extension outputs and Windows copies that sync recorded in the folder's `.skillshare-manifest.json` and you have not edited. An extension output is recorded when a sync writes it or finds it current, so outputs from an older Skillshare count once one sync has run with the extension still set. A folder that also holds files of your own is kept, and sync reports the first few of them; move them out, then sync again. `skillshare diff` and the dashboard show such a folder as `holds files skillshare did not place`.

---

## Flatten

Some AI tools (e.g., Claude Code's `/agents`) only discover files at the **top level** of their config directory — they do not recurse into subdirectories. If your extras source uses subdirectories for organization, synced files will be invisible to the tool.

The `flatten` option solves this by syncing all files directly into the target root, regardless of their subdirectory depth in the source:

```yaml
extras:
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true
```

**Behavior:**
- `flatten: true`: `source/curriculum/tactician.md` → `target/tactician.md`
- `flatten: false` (default): `source/curriculum/tactician.md` → `target/curriculum/tactician.md`

**Filename collisions:** When two files in different subdirectories share the same name (e.g., `team-a/agent.md` and `team-b/agent.md`), the first file wins (sorted alphabetically by path). Subsequent collisions are skipped with a warning.

**Constraints:**
- Only works with `merge` and `copy` modes — cannot be used with `symlink` mode
- With `collect`, a file at the top of the target goes back to the source file it came from, and a file with a new name goes to the source root. If several source files share a name and `sync` uses one from a subfolder, an edited copy is skipped with a warning, even with `--force`. So is a file in a subfolder of the target if a source file already has its name
- If the source scan fails, `collect` stops. It skips symbolic links in the source even with `--force`.

---

## Choosing files {#choosing-files}

Each target of a folder extra can sync only some of the source files with `include` and `exclude`:

```yaml
extras:
  - name: docs
    targets:
      - path: ~/.claude/docs
        include: [index.md, learning.md]
      - path: ~/.cursor/docs
        mode: copy
        exclude: ["draft*", images/]
```

Patterns use `.gitignore` syntax on the file's path inside the source, before `flatten` or an
extension renames it:

- A pattern without `/` matches at any depth: `draft*` also skips `notes/draft.md`.
- A pattern ending in `/` covers a folder, like `images/`. `**` matches any number of folders.
- With `include`, only matching files sync. `exclude` is applied after it.

`sync` warns when an `include` pattern matches no file, which usually means a typo.

When a filter stops matching a file, the next sync removes its link in `merge` mode, and `diff` lists
it as `still in source, but no longer goes here`. `copy` mode
does not delete files it copied before; remove them yourself. Filters cannot be used with `symlink`
mode, which links the whole folder, or with a [single-file extra](#single-file-extras). `extras
collect` skips files the target's filters leave out.

---

## Extension transforms

Some tools do not read markdown. Gemini CLI expects TOML commands; Codex CLI expects TOML agents. The `extension` field on a target runs an external script that converts each source file into the target's native format during sync.

```yaml
extras:
  - name: commands
    targets:
      - path: .claude/commands        # no extension — synced as-is
      - path: .gemini/commands
        extension: gemini-commands           # transform during sync
```

**Resolution** — a bare name resolves under the extensions directory (`~/.config/skillshare/extensions/<name>` global, `.skillshare/extensions/<name>` project); a path (`./x.sh`, `/abs/x`) is used directly.

**Copy semantics** — `extension` implies `copy` mode. Setting `mode: merge` or `mode: symlink` on a target with an `extension` is an error.

**One-way** — transforms run source → target only. `extras collect` skips extension targets.

**Overwrite safety** — generated output follows the same conflict rules as `copy` mode. A leftover symlink into the source, or a broken one, at an output path is replaced automatically; an existing regular file or directory you created locally, or a link that leads somewhere else, is left untouched and skipped unless you pass `--force` (with `--force`, a conflicting directory is replaced wholesale by the generated file).

### Extension layout

A single executable, or a directory with a manifest:

```
.skillshare/extensions/gemini-commands/
├── extension.yaml
├── convert.js        # mapping rules you edit
└── md-toml.js        # helper for markdown/frontmatter/TOML
```

`extension.yaml`:

```yaml
run: ["node", "convert.js"]      # explicit command (argv), execed directly
output_ext: toml                  # .md → .toml; omit to keep the source extension
description: "Markdown command → Gemini CLI TOML"
```

A bare single-file executable (no manifest) is execed directly (relies on the shebang on Unix) and keeps the source extension. Transforms that rename the extension must use the directory form. If `output_ext` gives two source files the same output path (e.g., `intro.md` and `intro.rst` both become `intro.txt`), the first in path order wins and the rest are skipped with a warning.

### Execution contract

- Source file content is passed on **stdin**; the script writes the converted content to **stdout**.
- Environment variables: `SS_SRC_PATH`, `SS_REL_PATH` (path relative to the source root — useful for Gemini's `/namespace:command` naming), `SS_TARGET_DIR`, `SS_MODE`.
- A non-zero exit code marks that file as failed; other files continue.

### Cross-platform

The mechanism is cross-platform; whether an extension runs depends on its interpreter. Because `run` is an explicit command, an extension written for `node` or `python3` works on Windows, macOS, and Linux. Pure `bash` scripts only run where a shell is available (Unix, or Windows with Git Bash). Node is the preferred interpreter for reference extensions because it ships uniformly across platforms.

### Reference extensions

The skillshare repo ships example extensions under `extensions/` (`gemini-commands`, `codex-agents`, `opencode-agents`). Copy one into your extensions directory and adapt it — they are references, not installed automatically. Each reference extension keeps `convert.js` short so you edit only the field mapping; `md-toml.js` handles reading markdown, parsing simple frontmatter, and writing TOML.

### Recipe: Codex agents

Codex CLI expects TOML agents rather than markdown. Because a `source` can point at any directory, you can reuse your agents source as an extras source and transform it with `codex-agents`:

```yaml
extras:
  - name: codex-agents
    source: ~/.config/skillshare/agents   # reuse the agents source
    targets:
      - path: ~/.codex/agents
        extension: codex-agents
```

`skillshare sync extras` converts each `<agent>.md` into `~/.codex/agents/<agent>.toml`, mapping frontmatter `name`, `description`, and `model` and folding the markdown body into `developer_instructions` (other frontmatter keys are dropped). Claude model names (`inherit`, `opus`, `sonnet`, `haiku`, `fable`, and `claude-*`) are omitted so Codex falls back to the session's model. The [Codex custom agent schema](https://developers.openai.com/codex/subagents#custom-agent-file-schema) requires `name`, `description`, and `developer_instructions`, so the reference transform reports a clear error when the resolved name, description, or Markdown body is blank. No separate copy of the agents is needed.

Agent targets can also take `extension` directly, without an extra. See [Converting agents with an extension](/docs/understand/agents#extensions).

---

## Recipe: shared instructions across agents

:::tip Dashboard
The web dashboard can set this up for you, with a preview, backups and a restore
button: see [Share one AGENTS.md across your tools](../../how-to/daily-tasks/sharing-instructions.md).
It uses [single-file extras](#single-file-extras) instead of a directory.
:::

Most coding agents now read an `AGENTS.md` for standing instructions, but each
one keeps its user-level copy in a different directory. One extra with several
targets distributes a single source file to all of them:

```bash
skillshare extras init instructions \
  --target ~/.codex \
  --target ~/.config/opencode \
  --target ~/.claude \
  --target ~/.gemini \
  --no-tui
```

Put your `AGENTS.md` in the resolved source directory
(`~/.config/skillshare/extras/instructions/` by default), then
`skillshare sync extras`.

| Agent | Global path | Reads `AGENTS.md` |
|-------|-------------|-------------------|
| Codex CLI | `~/.codex/AGENTS.md` | Directly |
| opencode | `~/.config/opencode/AGENTS.md` | Directly |
| Claude Code | `~/.claude/AGENTS.md` | Through a `CLAUDE.md` import |
| Antigravity | `~/.gemini/AGENTS.md` | Through a `GEMINI.md` import |

Two agents read a fixed filename of their own at the user level, so each needs a
one-line file next to the synced one. Write these once; skillshare never touches
them again:

```markdown title="~/.claude/CLAUDE.md"
@AGENTS.md
```

```markdown title="~/.gemini/GEMINI.md"
@AGENTS.md
```

Claude Code reads `CLAUDE.md` and not `AGENTS.md`, and the import is the approach
its [memory documentation](https://code.claude.com/docs/en/memory) recommends for
sharing one file with other agents. Antigravity keeps its global rules in
`~/.gemini/GEMINI.md` and resolves a relative `@filename` against the rules file's
own directory, so the same one-liner picks up the synced `AGENTS.md`. The
`~/.gemini` target also covers Antigravity CLI, which reads the same global file.

Keep the source file named `AGENTS.md`. A neutral name such as `memory.md` syncs
just as well but stops being read: Codex concatenates `AGENTS.md` files by name
and has no import syntax, so it recognises the file only by that name.

Because targets are directories, every target receives each file under its source
name. Keep the source directory to the files you want everywhere — an extra file
lands in all four targets.

:::note
This recipe shares the instructions you write, not the memory an agent writes for
itself. Agents store their own learnings in private formats — a directory of
Markdown for Claude Code, a database for Codex, non-file storage for Cursor — and
those are not portable by copying files between targets.
:::

---

## Single-file extras {#single-file-extras}

An extra with `file` syncs one file from its source directory instead of the whole
directory. Each target receives `<path>/<as>`, where `as` defaults to the `file`
name. Use it for any tool that reads one file at a fixed path. For example, Pi
appends `~/.pi/agent/APPEND_SYSTEM.md` (or the one in the folder `PI_CODING_AGENT_DIR`
names) to its system prompt; keep that text as
`system.md` in your dotfiles and link it in:

```yaml
extras:
  - name: pi-prompt
    source: ~/dotfiles/prompts     # project mode: relative to the project root
    file: system.md                # ~/dotfiles/prompts/system.md
    targets:
      - path: ~/.pi/agent
        as: APPEND_SYSTEM.md       # ~/.pi/agent/APPEND_SYSTEM.md becomes a link
```

The same extra from the CLI:

```bash
skillshare extras init pi-prompt --file system.md --as APPEND_SYSTEM.md \
  --source ~/dotfiles/prompts --target ~/.pi/agent
skillshare sync extras
```

`--as` on `extras init` applies to every target. To use a different file name at
one target, add it separately:

```bash
skillshare extras pi-prompt --add-target ~/Documents/prompts --as pi-system.md
```

The dashboard's [shared AGENTS.md files](../../how-to/daily-tasks/sharing-instructions.md)
are single-file extras too, and can mix plain links, renames and imports:

```yaml
extras:
  - name: personal
    file: AGENTS.md                # ~/.config/skillshare/extras/personal/AGENTS.md
    targets:
      - path: ~/.codex             # ~/.codex/AGENTS.md becomes a link
      - path: ~/.gemini
        as: GEMINI.md              # ~/.gemini/GEMINI.md becomes a link
      - path: ~/.claude
        as: CLAUDE.md
        mode: import               # ~/.claude/CLAUDE.md keeps its content and imports the file
```

| Mode | Target file |
|------|-------------|
| `merge` (default) or `symlink` | A symlink to the source file (a copy on Windows without Developer Mode). Sync warns about a linked `.goosehints` unless the link stays inside a project, because Goose ignores a link that leaves its folder |
| `copy` | A copy of the source file. `extras init` and `--add-target` save this mode for a `.goosehints` when `--mode` is omitted |
| `import` | Your file, with an `@<source file>` line in a managed block at the top |
| `prepend` / `append` | Your file, with the source's content in a managed block at the top or end |

`import` keeps the `@` line between `<!-- skillshare:instructions:begin -->` and
`<!-- skillshare:instructions:end -->` and never changes the rest of the file. Use it
only for tools that follow `@` imports, such as Claude Code. Spaces in the path are
written as `\ `, because Claude Code ends an import at a plain space; the next sync
rewrites a line that an earlier version wrote without the backslash.

`prepend` and `append` are for tools that do not: the source's content is written
between `<!-- skillshare:extra src="<source file>" sha256=… -->` and
`<!-- /skillshare:extra -->`, and the rest of the file is never changed. When the
source changes, the next sync replaces the block in place. The hash records what
skillshare wrote: a block edited by hand is not synced, and `extras list` shows the
target as `modified` until the block is removed. To keep the edit, copy it to the
source first. Several shared files can share one target this way, each in its own block.

Rules:

- A target file in link or `copy` mode can belong to only one shared file. It cannot also hold another shared file's `import` line or block.
- `file` and `as` must be plain file names, without `/` or `\`.
- `as`, `import`, `prepend` and `append` require `file`. `flatten` and `extension` can't be used with a
  single-file extra.
- When a target already has a different regular file or a symlink, sync saves it
  and replaces it without `--force`. A directory in the way is skipped.
- A target that was `modified` after it was linked is replaced as well; the edited
  file is kept as a drift backup, not as the restore point.
- `extras list` shows `modified` when a linked target was replaced by a regular file with different
  content, a managed copy was edited, or a `prepend`/`append` block was edited by hand.
- In `prepend` and `append` modes, sync stops at a hand-edited block until the block is
  removed. To keep the edit, copy it to the source first.
- Switching between modes removes what the previous mode wrote, so a target never
  holds the same source twice: `import` drops a block, `prepend`/`append` drop the `@`
  line and rebuild the file instead of keeping a `copy`, and a link or `copy` records the
  file without the block as its restore point. Switching between `prepend` and
  `append` moves the block. Several blocks on the same side keep their order.
- If the target is a symlink, switching out of `prepend` or `append` also removes the
  block from the linked file. A switch to `copy`, `merge` or `symlink` leaves a block
  that another target of the same extra still keeps there.
- If you edited a block by hand, preview and sync stop when you switch between
  `prepend` and `append` or from either mode to `import`. Save the edit in the source
  before removing the block. When a switch to `copy`, `merge` or `symlink` removes an edited
  block from a regular file, sync warns and backs up the file first. Preview only
  warns. In a linked file, both stop and leave the edit in place.
- A `prepend`/`append` target is refused when its file links to another extra's
  source (the block would be written into that source), when an `append` target ends
  inside an open code fence, and when the source has a line that reads as a block
  marker. A block whose markers were damaged by hand stops sync, mode changes and
  restore for that target until the markers are repaired. See
  [common errors](/docs/troubleshooting/common-errors#extras-errors).
- Switching a target from `merge`, `symlink` or `copy` to `import` restores its last
  own content from `import` mode, including empty content. If it has not used `import`,
  the pre-attach content is used. The import block is added, and an edited copy is
  kept as a drift backup first.
- Restore points use absolute paths. Before renaming a project folder, remove single-file extras that replace files. If you already renamed it in the same parent directory, sync and removal stop when an unchanged copy or managed link matches a possible old restore point. Check the listed backups. If you recognize the old path and it is free, rename the folder back and retry removal. Skillshare never restores a different path’s backup automatically.
- `extras remove` and `--remove-target --prune` restore each target file: the link,
  copy, import line or block goes, and the file or symlink that was there before the first
  sync comes back (or no file, if there was none). A `modified` target is kept as a
  drift backup first. For a block, only that block goes; the rest of the file stays,
  and a file the block created is removed only when nothing else is left in it. `--remove-target` without `--prune` leaves the single-file target in place and
  unmanaged, and forgets its restore point. Later syncs do not clean it up; attaching it again
  records a new restore point.
- `extras collect` is not supported. To keep an edit made in a target, copy it back
  to the source file. For a shared `AGENTS.md`, **Keep the edit** on the dashboard's **AGENTS.md** tab does this for you
  (**Collect into** in a project).

In the dashboard, single-file extras whose `file` is `AGENTS.md` appear on the
**AGENTS.md** tab; all other single-file extras appear on **Folders & files**. There,
**Add extra** offers **Folder** or **Single file**, each target has a **File name**,
and a single file can use `merge`, `copy`, `import`, `prepend` or `append`. A single file's **Name**
follows its file name without the extension (`APPEND_SYSTEM.md` gives
`APPEND_SYSTEM`) until you type one. The dashboard does not edit
the file's content; edit the source file directly.

### One folder, several files

Several single-file extras can share one `source` directory. Create one extra per
file; files in the folder that no extra names are not synced:

```yaml
extras:
  - name: pi-system
    source: ~/dotfiles/pi
    file: system.md
    targets:
      - path: ~/.pi/agent
        as: APPEND_SYSTEM.md
  - name: pi-agents
    source: ~/dotfiles/pi
    file: agents.md
    targets:
      - path: ~/.pi/agent
        as: AGENTS.md
```

```bash
skillshare extras init pi-system --source ~/dotfiles/pi --file system.md \
  --as APPEND_SYSTEM.md --target ~/.pi/agent
skillshare extras init pi-agents --source ~/dotfiles/pi --file agents.md \
  --as AGENTS.md --target ~/.pi/agent
```

In project mode, `source` is relative to the project root and must stay inside it;
absolute paths are rejected:

```bash
skillshare extras init review -p --source .skillshare/extras/prompts \
  --file review.md --target .claude/commands
skillshare extras init plan -p --source .skillshare/extras/prompts \
  --file plan.md --target .claude/commands
```

In the dashboard, a single file in the shared extras folder has a **Source folder**
field. It defaults to the extra's name; enter another extra's folder to keep both
files in one folder.

Backups are kept in skillshare's state directory
(`~/.local/state/skillshare/extras/backups/` on macOS and Linux), by default the last 10 per
file. Drift backups go to `extras/backups/<id>/drift/` there, where `<id>` is derived
from the target file's path; restore never uses them. To list or restore any saved
version, use [`backup files`](./backup.md#file-history).

---

## Directory Structure

```
~/.config/skillshare/
├── config.yaml          # extras config lives here
├── skills/              # skill source
└── extras/              # extras source root
    ├── rules/           # extras/rules/ source files
    │   ├── coding.md
    │   └── testing.md
    └── prompts/
        └── review.md
```

---

## Configuration

In `config.yaml`:

```yaml
# Optional: set a global default extras source directory
extras_source: ~/my-extras

extras:
  - name: rules
    source: ~/company-shared/rules    # optional per-extra override
    targets:
      - path: ~/.claude/rules
      - path: ~/shared/rules
        mode: copy
  - name: agents
    targets:
      - path: ~/.claude/agents
        flatten: true                  # sync subdirectory files flat
  - name: prompts
    targets:
      - path: ~/.claude/prompts
```

### Source Resolution Priority

The source directory for each extra is resolved with three-level priority:

1. **Per-extra `source`** (highest) — exact path, used as-is
2. **`extras_source`** — `<extras_source>/<name>/`
3. **Default** — `~/.config/skillshare/extras/<name>/` (global) or `.skillshare/extras/<name>/` (project)

The `extras list --json` output includes a `source_type` field (`per-extra`, `extras_source`, or `default`) indicating which level resolved the path.

:::tip Auto-populated
`extras_source` is automatically set to the default path (`~/.config/skillshare/extras/`) when you run `skillshare init` or create your first extra with `extras init`. To change it later, use `skillshare extras source <path>`.
:::

---

## Syncing

Extras are synced with:

```bash
skillshare sync extras        # sync extras only
skillshare sync --all         # sync skills + extras together
```

See [sync extras](/docs/reference/commands/sync#sync-extras) for full sync documentation including `--json`, `--dry-run`, and `--force` options.

---

## Workflow

```bash
# 1. Create a new extra
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules

# 1b. Or with a custom source directory
skillshare extras init rules --target ~/.claude/rules --source ~/my-rules

# 1c. Reconfigure an existing extra (overwrite)
skillshare extras init rules --target ~/.claude/rules --target ~/shared/rules --force

# 2. Add files to the source directory
# (edit the resolved source dir — check with: skillshare extras list --json)

# 3. Sync to targets
skillshare sync extras

# 4. List status (source_type shows where each extra's source is resolved from)
skillshare extras list

# 5. Collect a file edited in a target back to source
skillshare extras collect rules --from ~/.claude/rules

# 6. Change the global extras source directory
skillshare extras source ~/company-shared/extras
```

---

## See Also

- [sync](/docs/reference/commands/sync#sync-extras) — Sync extras to targets
- [status](/docs/reference/commands/status) — Show extras file and target counts
- [Configuration](/docs/reference/targets/configuration#extras) — Extras config reference
