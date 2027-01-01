# skillshare for Herdr

![The skillshare panel in Herdr: what needs a sync and a line to every target, everything installed, and every machine](panels.png)

[skillshare](../../README.md) keeps your skills, agents, MCP servers, plugins, hooks and extras in one
source you control and syncs them to Claude Code, Codex, Gemini CLI and the other AI coding tools
you use. This panel puts it beside your agents in [Herdr](https://herdr.dev):

- **See what needs you.** Overview answers in one line, with one Sync button, a count of everything
  in the source and a line to every target that shows which ones are waiting.
- **Read before you act.** Click any row to preview it: a skill's `SKILL.md` and files, an agent, an
  MCP server's settings with secret values hidden, a hook, a plugin, an extra's file or folder, a
  memory note, and the targets each goes to.
- **Fix it without leaving Herdr.** Update, sync, enable or disable, uninstall, or install from a URL; every install
  is audited first, and a blocked one shows its findings before anything is written.
- **Ask your agent.** Hand an audit of any skill to the focused agent.
- **Every machine.** The Machines tab shows each Herdr machine's version, its remote, source and
  targets, with Pull and sync, or Sync both ways when that machine has work of its own.
- **The source repository.** Pull, push or sync both ways, and pick a version per file when both
  sides changed it.

New to skillshare? Start with the [main README](../../README.md) or the
[docs](https://skillshare.runkids.cc/docs/learn/with-herdr). If the panel saves you time, a star on
[runkids/skillshare](https://github.com/runkids/skillshare) helps other people find it.

![Herdr with the skillshare panel beside a Claude Code session](preview.png)

## Install

Both packages install the same way: the panel goes into the window you are using. With
Skillshare installed, its plugin manager does it and keeps the panel up to date; without
it, an agent follows the recipe by hand.

### Mod: keep your current window

[Install and manage the mod with Skillshare](../README.md#install-and-open-the-panel):
the Dashboard's **Plugins → Add plugin**, or `skillshare plugin add …`. It adds the
button and panel to the layout you are using, and later updates and removal touch only
those nodes.

To have an agent walk you through the installation, paste this prompt in Herdr.
It uses Skillshare when available and falls back to the
[standalone Mod recipe](../skillshare-mod/RECIPE.md):

```text
Read ~/.config/herdr-app/AGENTS.md and the recipe at https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod. If `skillshare plugin --help` lists --place, install it with Skillshare: run `skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app --place -g --dry-run`, show me the preview, and run it again without --dry-run once I agree. Otherwise follow the manual recipe and add the panel to my current layout.
```

The Mod package contains no layout file. Neither path switches to the complete skillshare
layout. On one of Herdr's own layouts, which Herdr replaces on every start, the panel goes
into a copy of it, made once. The recipe explains network access, commands and files to
review first.

### Layout: from Herdr layouts

The same panel is listed at [Herdr layouts](https://herdr.dev/layouts/runkids/skillshare--herdr--skillshare/). Paste this prompt into an agent in Herdr:

```text
Read ~/.config/herdr-app/AGENTS.md, then add this layout: herdr.dev/layouts/runkids/skillshare--herdr--skillshare. Follow its RECIPE.md: put the panel in my current window and do not switch layouts.
```

Its recipe has the agent install the panel into your current window, exactly as the Mod
does. Ask for the complete layout if you want it as a separate window instead.

### By hand

For either option, review every mod file before copying it. Preserve an unrelated installed
mod of the same name by following Herdr's rename procedure; for this panel already installed,
use the update instructions below instead.

1. Copy `mods/skillshare/` to `~/.config/herdr-app/mods/skillshare/`.
2. Copy `layouts/herdr-skillshare.json` and `layouts/herdr-skillshare.png` to
   `~/.config/herdr-app/layouts/` and switch to it (`layout.switch {name: "herdr-skillshare"}`).
   `RECIPE.md` describes it in full and `preview.png` shows it. Keep any existing layout of
   that name: add the new layout under another name instead of replacing it.
   For the **Mod** option, skip copying layouts. Clone a Herdr-shipped layout first, or edit
   your existing custom layout, preserving all unrelated nodes and properties. Add or reuse:
   - a toggle block after the tab bar:
     `{ "id": "skillshare-toggle", "type": "block", "content": { "mod": "skillshare", "props": { "role": "toggle" } }, "size": { "px": 118 } }`
     The tab bar is the block whose mod is `tabs` or, in Herdr's current `main` layout,
     `sheet-tabs`; the toggle matches whichever it sits beside. On Linux and Windows with a
     `"titlebar": "none"` root, that mod draws the window controls at its right end: put the
     toggle before the tab bar, with `"side": "left"` in `props`.
   - a column beside the work area:
     `{ "id": "skillshare-panel", "type": "column", "children": [{ "id": "skillshare", "type": "block", "content": { "mod": "skillshare" } }], "size": { "px": 400 }, "min": 380, "max": 720 }`
3. Run `herdr-app check ~/.config/herdr-app/mods/skillshare`.

The panel lives in its own layout node instead of the per-space `panel` stack. Herdr's tab bar mod
restores that stack per space, so a panel there closes when you switch spaces. This node's
shown or hidden state is a layout click, which Herdr keeps across spaces and restarts.

## Update

When a newer skillshare release is published, the panel's header shows **Update panel**. It asks
first. A panel Skillshare's plugin manager installed is then updated by
`skillshare plugin update skillshare -g --source-ref <tag>`, which keeps Skillshare's record of its files. Otherwise
it replaces the files in `~/.config/herdr-app/mods/skillshare/` with the ones that release ships,
keeping the replaced files in that folder's `.bak-update-<version>`; changes you made to them are
not carried over. Herdr reloads the panel either way. The layout is not touched.

For an agent-assisted update, use this prompt instead of the installation prompt:

```text
Read ~/.config/herdr-app/AGENTS.md, then update only the installed skillshare mod. If `skillshare plugin list -g` shows skillshare on herdr-app, run `skillshare plugin update skillshare -g`. Otherwise use herdr/skillshare/mods/skillshare of the latest published release of https://github.com/runkids/skillshare and back up the mod first. Preserve every layout, including custom status bars and CLI usage meters, plus settings, keys and unrelated mods. Keep the current layout selected. If skillshare needs a layout change, merge only its own nodes; do not replace the layout.
```

A panel installed before this button existed has no update check. Update it once by hand: copy
`mods/skillshare/` from the latest release over `~/.config/herdr-app/mods/skillshare/`, or paste this prompt into an
agent in Herdr:

```text
Read ~/.config/herdr-app/AGENTS.md, then update only the installed skillshare mod using the Update section of https://github.com/runkids/skillshare/blob/main/herdr/skillshare/README.md. Preserve my current layout and all customizations.
```

## How it reads

- It runs on the shown space's machine (`exec` with `on`), in the focused terminal's folder.
  On Windows, which has no `sh`, it runs through Git for Windows' `bin/sh.exe`.
  On another machine each load or request keeps at most 4 calls in flight there and queues the
  rest, because Herdr refuses an exec while 16 run on a machine.
- A folder with `.skillshare/config.yaml` or `skillshare/config.yaml` is a project; both
  scopes show and the All · Project · Global switch appears beside the tabs.
- Per scope, independent detached reads run `list --all`, `diff`, `mcp list`, `plugin list`,
  `hooks list`, `extras list` and `extras memory list` with `--json`. Each result appears as soon
  as it is ready; a slow plugin inventory does not hold up other resources or the source's Git
  state. Refreshes keep existing rows visible.
  Pending or failed inventories show `…` instead of zero, and sync states remain unconfirmed until
  the reads succeed. Memory notes never wait for a sync and are not counted, so their read is the
  exception: a pending or failed memory read leaves sync states and counts confirmed; skillshare
  before 0.24 has no memory list. Read errors stay visible beside the available data; the next
  refresh retries.
  `check` and `check agents` run every 10 minutes. When a skill, agent or tracked repo check
  reports an error, affected entries show `check failed` (with the error message) under Need a
  look instead of In sync, and Overview reports the failed source checks. Git state comes from
  `git status` in the source repository, because the CLI has no JSON for it.
- The install dialog reads canonical names, repository-relative paths, and the resolved Git
  `clone_url` and `branch` from `skillshare install <source> --dry-run --json --kind skill`
  (`planned`), so its pick list follows the CLI's discovery and ignore rules without pre-cloning.
  Older CLIs without `planned` must be upgraded on that machine before installing through the
  panel. Ambiguous names are refused. During the audit step, a temporary shallow clone of that
  resolved URL and branch is created for `skillshare audit <path> --json` (and removed when audit
  finishes), so a block shows findings before anything is written; "Install anyway" runs the
  install with `--force`. Any non-zero install exit is shown as a failure, even when an older CLI
  omits `error`. Preview, audit and install fetch separately; a moving upstream branch can change
  between them.
- The panel's version is `mods/skillshare/version.js`, the skillshare release it shipped with.
  Once an hour while shown, the panel asks where `github.com/runkids/skillshare/releases/latest`
  lands (`curl`, on this computer) and offers the update when that release is newer. The update
  clones only the mod's folder at that release's tag.
- The source dialog runs `skillshare pull` and `skillshare push -m`. When a pull or
  `push --pull` stops on files both sides changed, the panel reads both versions with
  `git show HEAD:<file>` and `git show @{u}:<file>`, puts the repository back, and asks
  which version to keep for each file.

- A preview reads on the item's machine: a skill's file names (40 at most) and the first 60 kB of
  the file shown, an agent's `.md`, the MCP source file, an extra's file or a folder extra's file
  names (40 at most, saying so when there are more) and one file, or a memory note. Env, header and bearer-token values are replaced before
  the dialog gets them, so it shows names only.
- The map's target names come from `status --json` and `diff --json`. A target's count is what
  `diff` reports for skills and agents, plus each MCP server, plugin, hook or extra waiting on it.
  An extra's target is named by the target whose skills folder shares its parent folder; a
  project's relative extras paths start from the project folder, and when targets share a folder
  the first by name names it. Windows paths match in any case; POSIX paths match only in the same
  case.

Overview lists only what needs you: what waits for a sync, what has an update, hook notices, extras
whose source is missing, and machines that are behind once the Machines tab has read them. Library
lists everything by kind, in Need a look, Needs sync, Update available, In sync and Off; disabled rows are always under Off.
Extras lists each file or folder extra, then each memory note under Memory notes. A note has no
sync state and is not counted; the memory folder is also listed as the `memory` extra, and that
row is the one counted. An extra waits for a sync while a target's status in `extras list` is not `synced`. A missing source is the
exception: a sync can't fix it, so that extra is under Need a look as "source missing", and with
nothing waiting Overview says how many extras need a look instead of "Everything is in sync".
For skills and agents, In sync switches between List and By source (the default), which folds
rows from the same repository, or local ones, into collapsible groups. A source with one row stays
a plain row, and a filter opens every group.
In sync shows up to 150 items per page across open groups and standalone rows. Previous and Next keep the filter and open groups. Changing the filter searches all items and returns to the first page.

Hook rows name their agents or planned changes, and their preview shows the description, agents
and native files. Top-level declared hooks offer confirmed Enable, Disable and Remove actions;
Sync applies them through `sync --all`. Counts include named hook entries and pending named
cleanup, excluding diagnostic notices, which get rows of their own. When a preview of the plan
fails, named entries stay listed as “sync status unknown”; they do not count as pending or in
sync. Hook conflicts block `sync --all` for every resource kind; resolve them with the CLI or
dashboard, then Sync again.

## Maintaining the gallery packages

`herdr/skillshare/` remains the Layout package and canonical mod source. `herdr/skillshare-mod/`
is the standalone Mod package, with no `layouts/`. After changing the canonical mod or
`panels.png`, run `python3 scripts/herdr/package-mod.py` inside the devcontainer to refresh the
standalone files; `make test-herdr` checks that both packages match. Release Please updates
both copies of `version.js`.

Gallery discovery uses the public repository topics `herdr-layout` and `herdr-mod`, respectively.
Keep both topics to offer both packages. Adding a topic or publishing is a separate maintainer action.

## Tests

`make test-herdr` (`node --test herdr/tests/*.test.mjs`) covers `model.js`, `jobs.js`,
`channel.js`, `operations.js` and `loader.js`, which have no Herdr imports. It runs in `make check` and CI. Check `main.js` with `herdr-app check`.
