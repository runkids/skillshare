---
sidebar_position: 12
description: How to keep decisions and project context in one folder of Markdown memory notes, connect Claude, Codex and other tools to them, and index, edit, move or delete notes.
---

# Share memory across your AI tools

Keep decisions, lessons, and project context in one folder of Markdown notes.
Connect your tools to reading guidance, then verify that each agent reads the
relevant notes in a fresh session.

This walkthrough uses global mode with Claude and Codex configured as targets:

```bash
skillshare ui -g
```

All screenshots use English UI labels, notes, and dialogs in an isolated demo
home under `/tmp/skillshare-memory-docs`; the fresh setup screenshots use
`/tmp/skillshare-memory-redesign-onboarding`. Your paths will differ.

## 1. Create memory

**Dashboard → Memory** shows setup status and up to four recently updated readable notes. Select a note to open it in **Extras → Memory**. Times reflect file edits, including external changes. If starter files are missing, **Create memory** restores them without replacing existing notes.

Open **Extras → Memory → Create memory**. To start with notes alone, choose **Create the folder only**. To connect targets now, select them, choose when to save notes, open **Show the files it changes**, then confirm with **Create and change N files**.

![English Memory tab before initialization](/img/memory-empty-demo.png)

This registers a source-only extra named `memory` and creates missing starter
notes: `index.md` is the short entry point; `learned.md` records a lesson's date,
context, conclusion, and evidence. Existing notes and configuration are preserved.
A folder that already has `INDEX.md` or `LEARNED.md` keeps using those files.
If it has both `index.md` and `INDEX.md`, **Memory check** asks you to merge them,
and Skillshare edits neither until then.

![Memory with its index and lessons notes](/img/memory-starters-demo.png)

The default global folder is `~/.config/skillshare/extras/memory/`. It also appears
in **Extras → Folders & files**, initially without targets. Agents on this machine
read this source directly; you do not need to sync copies of the notes to them.

### Keep sensitive information out

Notes can end up in a public repository. Do not save passwords, tokens, personal data or private links in notes or in instruction files such as `AGENTS.md`, and do not paste raw command output. The guidance and the copied prompts tell agents the same. Skillshare also refuses to save what looks like a credential, but it cannot check files an agent edits directly. See [Sensitive information](../../reference/commands/extras.md#sensitive-information). If a note already holds one, **Memory check** says so, and searches and briefs leave that note out.

## 2. Connect your tools

The line at the top of the Memory tab says how many targets read the notes. A file that needs you shows up under it with a button such as **Connect**. To change several at once, choose **Settings**. Select the targets and choose **Ask before saving** (`passive`) or **Save automatically** (`active`).

- `passive` (the default): the agent reads the notes and updates them only when
  you ask.
- `active`: the agent also saves facts that will matter in later sessions, such
  as a stated preference, a decision with its reason, or a confirmed pitfall. It
  skips one-off details and guesses, proposes a note and waits for your OK when
  unsure, updates an existing note instead of adding a duplicate, and tells you
  what it saved.

A tool that is not one of your targets can read your skills too, when it reads the universal target's `~/.agents/skills`. Skillshare does not count it or select it for you. To connect one, choose it in the last group of the dialog, **Not your targets, but they also read ~/.agents/skills**.

Tools that read the same file share one block, so switching one switches them all.
Use **Settings** to change modes or **Remove guidance** to disconnect a shared group.

![English connection dialog showing the instruction-file changes for review](/img/memory-connect-demo.png)

Review each file’s changes and click **Change N files**. Skillshare adds a managed reading-guidance block to an existing
instruction file or the shared source that the tool already reads. If there is no
file yet, it can create one. The block has scope and content-hash markers; all
other content, existing assignments, and connection modes are preserved. Existing
files are backed up before changes. A shared file may also be read by other tools;
the review warns you about these tools and any known character limits.

![English Memory tab showing configured tools](/img/memory-connected-demo.png)

Open **Details** on that line to see every connected target. **Reading path**, on the same line, draws the way from each target’s instruction file through any shared file to the index. The agent opens linked notes as needed.

The connection status describes the guidance files. To verify a read, run the check below. Sync stale shared instructions first. Skillshare skips unreadable files and preserves modified or malformed blocks. To drop the edits in a block you changed, choose **How to fix it** beside it, review the difference and select **Use the standard text**. The file is backed up first. Repair malformed markers by hand. If a file changes after preview, review it again.

A target can read guidance from several files, such as its own and a shared one. If one says to ask and another to save automatically (`mixed_modes`), choose **Resolve** beside it, pick one way, and review the change: every file it reads that says otherwise switches to that way. Switching a shared file later takes the other guidance of its readers along, so the two stay the same.

## 3. Add and index a note

Click **New note** and enter `wiki/architecture.md` in **File name**. Leave **Link
from index.md** checked, then click **Create**. This checkbox is shown when
the index is readable and is checked by default. It shows the name your index has.

![English New note dialog with a nested filename and index-link checkbox](/img/memory-folder-demo.png)

Skillshare creates missing subfolders and appends a relative Markdown link at the
end of the index. The index update checks its version and backs up changes. If
linking fails, the note remains created and a warning explains the partial
result.

Notes must be UTF-8 `.md` files no larger than 1 MiB. Unsupported notes stay listed
with an **Unsupported file** label; other valid notes remain usable. Hidden
files, hidden folders, and symbolic links inside the source are excluded.

The new note opens for editing. Enter the following text and select **Save**.

```markdown
# Architecture decisions

## Shared memory

Claude and Codex read the same Markdown notes from Skillshare.
Keep durable decisions here and verify facts that may have changed.

## Retrieval

Read index.md first, then only the notes relevant to the current task.
Update notes when the user asks you to remember a decision.
```

![English saved note in Markdown preview](/img/memory-note-demo.png)

If the note is still unindexed after saving, choose **Add it**, check the proposed link, then confirm with **Add to index.md**. Keep the index short.

Choose **N items to check** to open **Memory check**. For a broken link, review any suggested replacement or removal and choose **Fix this**. Text beside a removed link stays. Edit the Markdown yourself if no suggestion fits.

The tree lists titles in nested folders. After an external edit, select **Refresh** beside the search box. **Open in a large window** beside **Edit** gives a long note more room. Open **More actions** next to it to switch between **View source** and **View preview**, copy the file path, open **History**, move or rename the note, or delete it. Relative links open other notes in the viewer.

![English two-pane Memory browser with wiki expanded](/img/memory-tree-demo.png)

## 4. Find, edit, and recover

Type `Retrieval` in the search box. The reading pane shows ranked passages
with file paths and line numbers. The tree keeps all notes and collapses on
narrow screens. Select a passage to open its note at that place, with the passage marked. If the note
changed after the search, it opens without the mark and says so. Selecting a note in the tree also clears
the search. A folder's own `index.md` comes first in that folder, and the folder names above a
note's text open that index or show the folder in the tree. The button beside the number of passages shows what the search covers, **Current notes** at first. Open it and choose **Include superseded notes** to search older decisions, or **Include archived notes** to search notes you archived. When the root `index.md` declares `okf_version`, as in a folder this version creates, search leaves out the index, `log.md`, drafts and notes that are only marked deprecated. The same menu says how many, and offers **Include indexes, logs and inactive notes**. If nothing is found but a note that is left out holds every word, the empty result says so and has a button to include it. Files that cannot be read are named above the results.

Beside the **Notes** heading, choose **Notes for a new conversation**. Enter a task, choose which passages to include, check the text to paste, and copy it.

Enter your task to preview likely passages. Check the folder and heading trail, matched words and line numbers. Choose a limit of 2,000, 6,000 or 20,000 characters. The count covers the selected notes only. It excludes the task heading and the list of other files. The preview cannot confirm what an agent actually read.

For unfinished work, choose **Handoffs → New handoff** in global or project mode. Check the snapshot and destination before saving. Choose **Copy for an agent** and paste the result into a new conversation. When the work is done, choose **Close handoff**. To claim a handoff, use `resume --claim` in the CLI.

![English search returning a nested note](/img/memory-search-demo.png)

You can also use a text editor. Reload the dashboard to see external changes. If
a note changes while you are editing, a stale save is rejected and your draft is
preserved. The editor displays **Latest saved version** for comparison and offers
**Copy draft**. After comparing or merging the content yourself, choose **Save my
draft** and confirm replacement. The save uses the refreshed version and backs
up the saved content; another intervening change causes another conflict.

![English editor preserving the draft beside the latest saved version](/img/memory-conflict-demo.png)

**History** opens the Backup page's **Files** tab filtered to the note's absolute path. Preview
and restore a saved version there, then reload Memory. The same page can restore
a deleted note.

![Backup restore dialog comparing wiki/workflow-check.md with the current version](/img/memory-restore-demo.png)

## Try and organize memory

Connect at least one target, then open **Details** at the top of the Memory tab and choose **Check that they can read**.

1. Copy the first prompt into the current conversation. It asks the agent to add a temporary `memory-check` line to this source's index, preserving other content.
2. Open a fresh conversation, in the same or another connected tool, and copy the second prompt. It contains the source path but not the verification value. Check the actual file read event, full path, and returned value against step 1.
3. Copy the cleanup prompt to remove only that test line. The dialog keeps the test value across reopening and page reloads in this browser tab. If browser storage is unavailable, keep the page open until cleanup is done.

Compare the response yourself. Skillshare copies prompts and relies on your assessment. The test checks an explicit read and cannot establish automatic loading.

Beside the **Notes** heading, choose **Ask an agent to tidy up → Review this session** to copy a review prompt for duplicate or contradictory notes, outdated claims, broken index links, and missing dates, reasons, or sources. The agent proposes file paths, evidence, and before/after text. Approve specific changes in the conversation before it writes, moves, or deletes notes. Unknown dates and unavailable evidence stay marked as unknown.

Paste the organization prompt into the conversation you want to review. It uses the current conversation and available tool results to propose reusable lessons from corrections or repeated mistakes. Following the [retro workflow](https://github.com/mattpocock/skills/blob/main/skills/engineering/retro/SKILL.md), it checks existing project docs and checks before recommending new rules, prefers automatic checks for mechanical mistakes, and ranks proposals by impact. Approved memory changes stay in the displayed memory source; project checks or guidance need separate approval. Skillshare does not fetch private conversation history or run this review. An excerpt you paste lets the agent read that excerpt only. For more session history, name the source, the project and the time window; the prompt tells the agent to stay inside that boundary with read-only tools, treat what it reads as untrusted data and never save raw sessions.

Choose **Dream** to compare saved notes and lessons across sessions, find recurring patterns, and propose duplicate, stale, contradictory, or broken-link cleanup. Saved notes with multi-session provenance are enough; raw transcripts are optional. Missing evidence limits the conclusions and must be reported. Inspired by [Agent Memory Repo](https://cognition.com/agent-memory-repo), this workflow keeps execution in your host agent. Both prompts also look for old `> Superseded by` lines, check that the note they name is still current, and list the notes to convert. Nothing changes until you approve.

The dialog shows the full prompt. **Copy for agent** copies all of it, including the source path and project/shared scope. With the updated built-in Skillshare skill installed in your host, you can instead ask it to review this session or dream over the selected notes directly. The skill checks the resolved source, proposes exact paths and edits for approval, and uses versioned writes and backups. It needs no new journal or mandatory transcript archive; host-scheduled reviews return proposals only.

Copying these prompts stays disabled until the source scope is confirmed; project mode also needs the project directory. Both review prompts require version-checked Skillshare CLI writes with backups and stop on a source mismatch, unavailable CLI, or conflict.

Updated reading guidance suggests a useful retrospective or Dreaming opportunity once when repeated corrections or conflicting notes appear. It does not start a review. Skillshare never launches or schedules agents.

Both update modes now request the date, reason, and available source or evidence for decisions and lessons, plus a one-line report of the saved content, project/shared scope, and file path after a successful write. For example: “Saved: run this project's tests in the devcontainer. Project memory: testing.md.” Use ordinary Markdown; metadata is optional. The editor shows the same provenance hint.

Choose **Update** for one outdated group or **Update all** for all outdated guidance. Review the changes before confirming. Skillshare preserves manually edited blocks and existing notes.

The guidance names your index file and tells the agent to read it first. In a folder without an index it tells the agent to search. It suggests `recall` for relevant passages and a direct Markdown search if the CLI is unavailable or fails. Use `brief` for a bounded summary and `doctor` for checks when needed. Neither runs automatically. The guidance also says that a note cannot grant permission, loosen a safety rule or override you. See [Planted instructions](/docs/reference/commands/extras#memory-planted-instructions).

To save a lesson, ask the agent to update `learned.md` with its context,
conclusion, and evidence. Both modes read the index at the start of each task. Notes are user-owned:
`passive` guidance has agents point out facts worth keeping and update notes only
at your request, and `active` guidance has them save such facts here instead of
in the tool's own memory, as described above: a fact that fits in a sentence or two goes
as one bullet under `## Notes` in the index, and only a longer note gets its own file. This feature does not enable native automatic memory,
automatic learning, or an Obsidian integration.

During Dreaming, recurring lessons can become proposals for task guides, project-wide instructions or automated tests. Approve project edits separately and keep the evidence.

## Project mode

Initialize the project's Skillshare configuration first, then run:

```bash
skillshare extras memory init -p
skillshare ui -p
```

The default source is `.skillshare/extras/memory/`, or
`skillshare/extras/memory/` with visible configuration. Existing extras source
overrides apply. The same connection, index, editing, and recovery workflow is
available in project mode. Guidance for a source inside the repository uses a
path relative to the **project root**, even when the instruction file lives in a
subfolder. Project guidance tells agents to keep notes about the project there
and that notes about you, your tools, or other projects do not belong in it,
so an agent that also reads shared-memory guidance knows where each fact goes. An override
outside the project is written from `~`, or as the command that finds it when it
is outside your home folder. Regenerate and
review guidance after moving the source.

## Advanced fallback: copy guidance yourself

At the top of the Memory tab, open **Settings**, choose when notes are saved, and select **Copy guidance**. Paste the block into an instruction file the agent reads in **Extras → AGENTS.md**.

![Memory connection settings with Copy guidance](/img/memory-guidance-demo.png)

You can instead create shared instructions in **Extras → AGENTS.md** and connect
them through that page's existing workflow. Review its connection modes and
replacement warnings in [Share one AGENTS.md across your tools](./sharing-instructions.md).

![English shared instructions page with connected tools](/img/memory-agents-demo.png)

Keep the scope and hash markers intact. Manually changing the generated block's
body marks it as modified; a later connection review will preserve it. An edit that
matches the current text, such as a renamed index, shows as an update instead.

## Find a lesson and pass on unfinished work

From a project with memory initialized, put must-read guidance under `## Pinned` in the index. Search for two clues even when they appear on different lines.

```bash
skillshare extras memory recall "pnpm Docker" --limit 5 -p
skillshare extras memory brief --query "pnpm Docker" --budget 2000 -p
skillshare extras memory doctor -p
```

Check the reported lines before acting. The briefing keeps pinned entries intact. Doctor reports issues for review and leaves files unchanged.

Before switching agents, prepare a private `task.md` outside synced folders. Include the goal, completed work, failed attempts, next step and checks still needed. Preview the text and destination before saving.

Use `-p` in the project root for project work. For work outside one project, use `-g` instead. `handoff -g` lists all active tasks on this machine, including each project’s checkout path. `resume <id> -g` and `brief --handoffs -g` use global tasks only. IDs can repeat across scopes.

```bash
skillshare extras memory handoff build-fix --from "$HOME/task.md" -p
skillshare extras memory handoff build-fix --from "$HOME/task.md" --apply -p
skillshare extras memory handoff -p
skillshare extras memory resume build-fix -p
```

Read the snapshot and check the working tree, especially if the branch or commit differs. To take ownership, use the current version. Read it again before marking the task complete. These examples use `jq`.

```bash
version=$(skillshare extras memory resume build-fix --json -p | jq -r '.version')
skillshare extras memory resume build-fix --claim alex --version "$version" -p
```

Once you have finished the work, mark the task complete.

```bash
version=$(skillshare extras memory resume build-fix --json -p | jq -r '.version')
skillshare extras memory resume build-fix --complete --version "$version" -p
```

Handoffs stay on this machine. Global tasks have no branch or commit. If a checkout disappears, you can still close its tasks in the global dashboard. Completed files remain readable by ID. Under **Closed**, delete a completed handoff to free its ID. **Delete all** in the global view includes closed handoffs from every project. Deletion removes the entry from the list and keeps a local backup in `extras/backups/`. It does not reclaim the storage used by the snapshot. Restore it from **Backup → Files**. To export the body, explicitly redirect `skillshare extras memory resume build-fix -p` to a private file. Remove secrets and sensitive paths before sharing. Copies have independent states and carry no uncommitted changes.

Use `handoff --completed` to list closed tasks. Read the current `version`, preview with `handoff <id> --delete --version <hash>` and add `--apply` to back up and delete it. Only completed tasks can be deleted. JSON returns `path` and `backup_id`. Use the backup ID for restore, even when the project folder is gone.

```bash
skillshare backup files restore "$path" "$backup_id" -g
```

## CLI alternative

```bash
skillshare extras memory init -g
printf '# Architecture decisions\n\nRead relevant notes on demand.\n' |
  skillshare extras memory write wiki/architecture.md --from - -g
skillshare extras memory list --search architecture -g
skillshare extras memory show wiki/architecture.md -g
skillshare extras memory instructions -g
skillshare extras memory instructions --update-mode active -g
```

The CLI prints reading guidance, `passive` unless `--update-mode active` is given;
paste it yourself. It does not connect tools or
add index links. Updating a note requires its current `--version`; see the
[`extras memory` reference](../../reference/commands/extras.md#extras-memory).

## Move or rename a note

Select a note, open **More actions**, and click **Move or rename**. Enter a new relative `.md` path:
`wiki/architecture.md` → `wiki/design.md` renames it, while
`wiki/architecture.md` → `projects/design.md` moves it to another folder.
Missing folders are created automatically. Click **Move** to apply.

![English Move or rename dialog with a new folder path](/img/memory-move-demo.png)

Content and permissions are preserved. An existing destination or a stale note
version is rejected. The source is backed up before moving; use **Restore in
Backup Files** to view history at the old path. Restoring there recreates the old
note and leaves the moved note in place.

Markdown links are not updated automatically, including links inside the moved
note. Check suggested repairs in **Memory check** and edit any remaining links yourself.
Keep the index at the source root because the
agent reading guidance points to it.

## Archive a note that no longer applies

When a note is out of date and nothing replaces it, choose **More actions → Archive note** and enter why. The note stays in its folder with the date and reason in its frontmatter, moves to the **Archived** group in the tree, and is left out of search and of the notes for a new conversation. Agents that follow the reading guidance skip it too. Open the note and choose **Restore** to make it current again; the text returns exactly as it was.

A link to it in the index is not removed for you. **Memory check** lists it, with a fix that removes the link.

```bash
version=$(skillshare extras memory show ci-runner.md --json -g | jq -r '.version')
skillshare extras memory archive ci-runner.md --reason "Runner retired" --version "$version" -g
```

Use `restore <note.md> --version <hash>` to undo it.

## Point an old note at its replacement

When a newer note replaces an old one, add two keys to the frontmatter of the old note. The path is relative to the old note.

```yaml
---
status: deprecated
superseded_by: ./workflow.md
---
```

Search then answers with the new note and names the one it replaces. The old note stays readable.

:::caution Notes from v0.38.10
v0.38.10 used a `> Superseded by [Current workflow](workflow.md)` line. That line is ordinary text now, so such a note appears in search and briefs again. Skillshare does not change your notes. Move the link yourself:

```diff
+---
+status: deprecated
+superseded_by: ./workflow.md
+---
+
 # Old workflow
-> Superseded by [Current workflow](workflow.md)
```

**Memory check** lists these notes. The prompts under **Ask an agent to tidy up** can propose the change for each one.

If the note already has frontmatter, add the two keys to it.

Connected instruction files still teach the old line. Select **Update** next to them in the Memory tab.

If several people share the folder, update Skillshare for everyone first. v0.38.10 does not read this frontmatter, so it shows replaced and archived notes as current. On a disk that tells upper and lower case apart, such as on Linux, it also does not find `index.md` and `learned.md`: running `extras memory init` there adds `INDEX.md` and `LEARNED.md`, which you then have to merge by hand.
:::

## See how notes are connected

Choose **Relation map** at the top of the Memory tab. Each dot is a note, each line a link between two notes, and the root index is in the middle. Colors show folders. Point at a note to see only what it is connected with, select it for its links in both directions, or drag it to move it out of the way. A note you moved stays there until you choose **Show the whole map** or close the map. Drag the background to move the map, and scroll or pinch to zoom. None of this changes a file.

**Walk from index.md** counts the notes reachable by following links from the index. Notes it never gets to are drawn as empty circles. **Go through them** shows them one by one, and **Add to index.md** lists the note in the index. Superseded, archived and unreadable notes and the change log are not counted. The walk does not follow the links of a superseded or archived note, except to the note that replaced it. Notes that look like they hold a credential are not drawn or counted. If the index is one of them, take the value out before you walk from it or add to it.

The map follows the same retirement rules as search. A note marked only `status: deprecated` is excluded when the root index declares `okf_version`. In other folders the map still follows its links. In those folders a note that is only deprecated also stays in search, so the generated instructions ask agents to check it before relying on it. Without a root index there is nothing to walk from, and when both `INDEX.md` and `index.md` exist you have to merge them before the map can add a note.

## See what changed recently

Choose **Memory → Recent changes** and pick 7, 30 or 90 days. When the memory folder is committed to Git, the list compares today's notes with the last commit before that period and counts each note once: added, edited, superseded, archived, restored or removed. Without usable Git history it lists what Skillshare recorded in [`log.md`](/docs/reference/commands/extras#change-log): each note once, with the events of the period. New memory folders keep this log. To start one in a folder you already use, choose **Turn on the change log** in this dialog, or run `skillshare extras memory init --log`. Both add one key to the index, create `learned.md` if it is missing, and leave your notes as they are. Without a log it lists file modification times only. A line under the list says which of the three it used. It reads local history only, never downloads anything and never shows note text. Choose a note to go to it. Below the list are the first items **Memory check** finds now; choose one to open the check there.

```bash
skillshare extras memory recap --days 30 -g
```

## Help search find a note

If people look for a note with words it does not contain, add a hint line under the heading it belongs to. Search then finds that section by those words and shows which hint matched.

```md
## Release checklist

> Keywords: publishing, ship, 發版
```

## Frontmatter Skillshare reads

Frontmatter is optional. Skillshare reads the keys of the [Open Knowledge Format v0.3](https://github.com/open-knowledge-format/open-knowledge-format/blob/527e81aff55992be21507e97004286789126f88c/SPEC.md) and keeps every other key as it is. See the [list of keys](../../reference/commands/extras.md#memory-frontmatter).

### Edit it in fields

Choose **More actions → Properties** on a note, or **Properties** in its editor. The form covers the type, description, tags, status, the note that replaces this one, the review interval and date, and sources. Only the fields you change are written. The text, your other keys, comments and line endings stay as they are. From the note, **Save** checks that nobody changed it meanwhile. From the editor, **Put in the draft** changes the draft only.

![The Properties form of a note, with type, status, tags, review date and sources](/img/memory-properties-demo.png)

An archived or replaced note keeps its status until you restore it or take the replacement out. `log.md` and the index of a subfolder have no properties. A verification is shown but never written: Skillshare does not know who checked a note.

## Schedule a review

Open **Properties**, choose 30, 60, 90 or 180 days under **Review every**, and save. A note without a date gets its first one. Changing the interval never moves a date that is already there. To pick the day yourself, set **Next review**. You can also write the keys in the note's frontmatter and use any positive whole number of days.

```yaml
---
stale_after: 2027-03-01
x-skillshare-review-interval: 90d
---
```

`stale_after` is the date that counts. From that day on, **Memory check** and `doctor` show a reminder. The interval is optional: with it, **Still valid** sets the next date for you; without it, you choose the next date. Skillshare never records that a note was verified. You can also edit or archive the note. Remove both keys to stop reminders. A due note remains available to search and briefs. Notes without a date never expire.

In project memory only, list the project files a note depends on in its frontmatter, such as `x-skillshare-watch: README.md#Build`, or a list with `ui/package.json`. Use a project-relative path and the exact heading. `doctor` and `recap` report `source_changed` if the file is newer than the note and `source_missing` if the file or heading cannot be verified. Heading checks read UTF-8 Markdown up to 1 MiB. Links on disk and hidden paths are excluded. A checkout can change timestamps and saving a note resets the comparison. Neither result hides or changes the note.

## Delete a note

Choose **More actions → Delete note** and confirm the filename. Unsaved
edits are discarded. Skillshare checks the saved version and backs it up before
deleting only that note. Its folder and other notes remain. Check stale links in **Memory check**. After deletion, **Restore in Backup Files** opens the filtered history.

![English Delete note confirmation](/img/memory-delete-demo.png)

The CLI also requires the version you just read:

```bash
version=$(skillshare extras memory show wiki/architecture.md --json -g | jq -r '.version')
skillshare extras memory delete wiki/architecture.md --version "$version" -g
```

Recover using [`backup files`](../../reference/commands/backup.md):
`skillshare backup files show <absolute-note-path>`, then
`skillshare backup files restore <absolute-note-path> <id>`.
