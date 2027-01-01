---
sidebar_position: 8
description: How to add the skillshare panel to a Herdr layout with skillshare plugin add or the Herdr dashboard, keep it updated, and use it to see and act on skills needing an update or sync.
---

# Using skillshare in Herdr

> A skillshare panel beside your agents: see what needs an update or a sync, and act on it without leaving [Herdr](https://herdr.dev).

![skillshare panel in Herdr](/img/herdr-panel-demo.png)

## Prerequisites

- Herdr 0.1.12 or later
- skillshare installed on each machine Herdr connects to, in `~/.local/bin`, `~/go/bin`, `/opt/homebrew/bin` or `/usr/local/bin`

## Setup

Every option below adds the panel to the layout you are using; nothing else in it changes. Herdr replaces its own layouts (Herdr, Terminals and Herdr 98) on every start, so on one of them the panel goes into a copy of it, made once, and Herdr switches to that copy.

### With skillshare's plugin manager (recommended)

With Herdr open on the same computer, open **Plugins → Add plugin** in the dashboard, paste the [Mod package](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod) link, keep **Show the Skillshare panel in Herdr** selected, review the preview and apply. Or preview and apply it from a terminal; with Herdr open, `add` places the panel without a flag:

```bash
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g --dry-run
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g
```

skillshare then updates and removes the panel for you. See [Other Herdr mods and launchers](#other-herdr-mods-and-launchers).

### With an agent in Herdr

Paste this prompt into an agent in Herdr. It uses skillshare's plugin manager when your skillshare has it, and otherwise follows the Mod package's recipe:

```text
Read ~/.config/herdr-app/AGENTS.md and the recipe at https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod. If `skillshare plugin --help` lists --place, install it with Skillshare: run `skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app --place -g --dry-run`, show me the preview, and run it again without --dry-run once I agree. Otherwise follow the manual recipe and add the panel to my current layout.
```

The recipe adds or reuses only the skillshare toggle and panel, preserving your status bar, CLI usage meters, theme and other customizations.

### From Herdr layouts

The panel is also listed at [Herdr layouts](https://herdr.dev/layouts/runkids/skillshare--herdr--skillshare/). Paste this prompt into an agent in Herdr:

```text
Read ~/.config/herdr-app/AGENTS.md, then add this layout: herdr.dev/layouts/runkids/skillshare--herdr--skillshare. Follow its RECIPE.md: put the panel in my current window and do not switch layouts.
```

The agent reads every file first. The layout's recipe has it add the panel to your current window, as above; ask it for the complete layout if you want a separate window instead.

### By hand

The panel ships in the skillshare repository under [`herdr/skillshare`](https://github.com/runkids/skillshare/tree/main/herdr/skillshare).

1. Copy `mods/skillshare/` to `~/.config/herdr-app/mods/skillshare/`.
2. Add the two blocks listed in the folder's `README.md` to your layout; clone one of Herdr's own layouts first. For the complete layout as a separate window instead, copy `layouts/herdr-skillshare.json` and `layouts/herdr-skillshare.png` to `~/.config/herdr-app/layouts/` and switch to `herdr-skillshare` in Herdr's settings.
3. Run `herdr-app check ~/.config/herdr-app/mods/skillshare`.

A **skillshare** button appears in the tab bar. It shows and hides the panel, and the panel stays open or closed as you switch spaces.

## Updating the Panel

If skillshare's plugin manager installed the panel, update it with `skillshare plugin update skillshare -g`. Otherwise, an agent-assisted update should back up and replace only the installed skillshare mod. Keep the current layout selected; preserve every layout, custom status bar, usage meter, setting, key binding and unrelated mod. If a layout adjustment is necessary, merge only skillshare's own nodes instead of reapplying the complete layout.

While it is shown, the panel asks GitHub once an hour for the latest skillshare release. When a newer one is published, its header shows **Update panel**. It asks first. A panel skillshare's plugin manager installed is then updated with `skillshare plugin update skillshare -g --source-ref <tag>`. Otherwise it replaces the files in `~/.config/herdr-app/mods/skillshare/` with the ones that release ships, keeping the replaced files in that folder's `.bak-update-<version>`; changes you made to them are not carried over. Herdr reloads the panel either way, and your layout is not touched.

A panel installed before this button existed has no update check. Copy `mods/skillshare/` from the latest release over `~/.config/herdr-app/mods/skillshare/` once by hand; later updates come from the button.

## What the Panel Does

The panel follows the space Herdr shows. It runs skillshare on that space's machine, in the focused terminal's folder.

- **Overview** answers first: *Everything is in sync*, how many targets need a sync (with a single Sync button), or how many source checks failed. Under it, a count of each kind in the source and a line to every target show which ones are waiting. The rest of the tab lists only what needs you: what waits for a sync, what has an update, hook notices, extras whose source is missing, and entries whose source check failed (`check failed`). In a project with `.skillshare/config.yaml`, an All · Project · Global switch beside the tabs picks the scope.
- **Library** lists skills, agents, MCP servers, plugins, hooks and extras (file and folder extras), grouped into *Need a look* (including `check failed` entries), *Needs sync*, *Update available*, *In sync* and *Off* for disabled entries. Memory notes are listed on their own under the extras, without a sync state. For skills and agents, *In sync* groups entries from the same repository into collapsible rows; switch to List for a flat list. In sync shows up to 150 items per page. Filtering searches all items and returns to the first page.
- **Rows** open a preview. A skill shows its `SKILL.md` and files, an MCP server its settings with secret values hidden, an extra its file or a folder's files, and the preview's Targets tab shows the state per target. Skills and agents offer Update, Diff, Disable (or Enable for a disabled one; the next sync applies it), Uninstall, and *Ask &lt;agent&gt; to audit…*, which sends the item to the focused Herdr agent after you confirm. Top-level declared hooks offer Enable, Disable and Remove, each after confirmation; Sync applies the saved changes.
- Hook counts include named entries and pending cleanup; diagnostic notices get rows of their own. Hook conflicts block syncing all resource kinds until resolved in the CLI or dashboard. If the plan cannot be read, entries show unknown sync status outside the groups.
- **Install** takes a repository URL or shorthand source. The panel previews the install plan with `skillshare install --dry-run --json` and shows a pick list when a repository has several skills. During the audit step, it makes a temporary shallow clone, runs [`skillshare audit`](/docs/reference/commands/audit) on the selected skills, and installs only when the audit passes. A blocked audit shows the findings, with *Install anyway* (`--force`) and *Ask &lt;agent&gt; to review…*.
- **Source** shows your source repository's state. Its dialog offers Pull, Commit and push, and Sync both ways. When a pull stops on files both machines changed, you pick a version per file from a side-by-side preview. `.metadata.json` merges per entry, the way [`skillshare pull`](/docs/reference/commands/pull) does.
- **Machines** shows each Herdr machine's skillshare version, its remote, source and targets, and doctor warnings, with Pull and sync and, when a newer release exists, Update. A machine with uncommitted or unpushed changes offers Sync both ways instead, because a plain pull would refuse.

The panel refreshes every 20 seconds while it is shown, runs `skillshare check` every 10 minutes, and does nothing while hidden.

## Other Herdr mods and launchers {#other-herdr-mods-and-launchers}

[`skillshare plugin`](/docs/reference/commands/plugin#herdr-app) can install other Herdr mods, and launcher apps such as Lantern, with the `herdr-app` target. It keeps them up to date with `check` and `update`, like any other plugin:

```bash
skillshare plugin add owner/herdr-mods --target herdr-app -g
```

For a mod inside a larger repository, paste the GitHub link to its package folder
or its `mods/<id>/main.js` file into **Plugins → Add plugin**. This also works with
[this panel's Mod package](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod)
and its [Layout package](https://github.com/runkids/skillshare/tree/main/herdr/skillshare), which installs the same panel.
With Herdr open on the same computer, keep **Show the Skillshare panel in Herdr**
selected (the CLI places it by default; `--no-place` skips it). The preview names the layout that will receive the
toggle and panel: the one you are using, or the copy made of one of Herdr's own layouts.
Mods with a dock of their own are placed the same way, each with nodes of its own, so
several share one layout. Pausing or removing a mod takes out only its nodes.

## Related

- [Sync](/docs/reference/commands/sync)
- [Push](/docs/reference/commands/push) and [Pull](/docs/reference/commands/pull)
- [Audit](/docs/reference/commands/audit)
