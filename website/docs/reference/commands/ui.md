---
sidebar_position: 1
description: Reference for skillshare ui, which runs the web dashboard in the foreground or as a background server, with its flags and request security checks.
---

# ui

Launch the web dashboard for visual skill management.

Remote searches (`GET /api/search`) and install previews (`GET /api/preview`) use the same origin checks as mutations: cross-site browser requests are refused before fetching. Direct clients without browser origin/fetch headers remain supported. GitHub API credentials are restricted to HTTPS `api.github.com` and `raw.githubusercontent.com` on the default port or 443; authorization is removed on cross-origin redirects.

```bash
skillshare ui                  # Run in the foreground
skillshare ui start            # Start (or reuse) a background server
skillshare ui stop             # Stop the background server
```

Opens `http://127.0.0.1:19420` in your default browser.

## Modes

| Mode | Behavior |
|------|----------|
| `skillshare ui` (default) | Runs the UI server in the foreground; `Ctrl+C` stops it |
| `skillshare ui start` | Starts a background UI. Reuses a healthy server only for the same project or global configuration and trusted origins. Otherwise use a different `--port` or stop the existing server first. |
| `skillshare ui stop` | Stops the background UI server started by `skillshare ui start` |

## When to Use

- Manage skills, targets, and sync through a visual web interface
- Browse and install skills without memorizing CLI flags
- Run security audits with a visual findings report
- Share a dashboard view with team members less comfortable with CLI

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-p`, `--project` | | Run in project mode (uses `.skillshare/`) |
| `-g`, `--global` | | Run in global mode (uses `~/.config/skillshare/`) |
| `--port <port>` | `19420` | HTTP server port |
| `--host <host>` | `127.0.0.1` | Bind address (use `0.0.0.0` for Docker) |
| `-b`, `--base-path <path>` | | Sub-path for reverse proxy (e.g., `/skillshare`) |
| `--trusted-origin <url>` | | Another address the dashboard answers at, such as `https://tools.example.com` behind a [reverse proxy](#reverse-proxy). Repeat for more |
| `--no-open` | `false` | Don't open browser automatically |
| `--app` | `false` | Open the dashboard as a desktop-style Chromium app window when available (`start` mode only) |
| `--clear-cache` | | In the foreground form: clear cached UI assets and exit. Combined with `start`: clear cache, then start in the background |

:::tip Auto-Detection
If `.skillshare/config.yaml` exists in the current directory, the dashboard automatically starts in project mode. Use `-g` to force global mode.
:::

## Examples

```bash
# Default: opens browser on localhost:19420 (foreground)
skillshare ui

# Project mode (manage .skillshare/ skills)
skillshare ui -p

# Custom port
skillshare ui --port 8080

# Docker / remote access
skillshare ui --host 0.0.0.0 --no-open

# Start in the background and return to the shell
skillshare ui start

# Start as a chrome-less desktop-style app window
skillshare ui start --app

# Stop the background server (uses the remembered host/port)
skillshare ui stop

# Clear the cached UI assets, then start fresh in the background
skillshare ui start --clear-cache
```

## Dashboard Pages

The sidebar groups pages by task: syncing, what you manage, where it goes, and upkeep. The line under the name shows the mode and its folder, such as `Global · ~/.config/skillshare`.

Some pages show a count in the sidebar when they need attention. The counts refresh every 15 seconds while the dashboard tab is open:

- **Sync**: changes a sync would apply
- **Git Sync**: uncommitted files, or commits not pushed yet when the tree is clean
- **Audit**: skills and agents blocked by the last scan (shown after you run one)

| Page | Description |
|------|-------------|
| **Dashboard** | Counts for skills, agents, extras, MCP servers, hooks, plugins, and targets, plus items that need attention. Uninstalling a tracked repo with uncommitted changes, or whose git status can't be read, explains why and asks again before moving it to the trash as it is, like `uninstall --force`. A tracked repo recorded in metadata but not cloned on this machine shows **No checkout on this machine**; uninstalling it removes only its record and audit acceptances, and nothing moves to the trash. If the checkout appears before you confirm, the dashboard says so and you select **Uninstall** again. **Versions** shows the CLI and built-in skill versions; the skill shows **Disabled** when `.skillignore` disables it, since sync then leaves it out of every target not in symlink mode. The **Relation map** tab draws what goes from the source to each target: skills, agents, extras, MCP servers, hooks and plugins. Click a card to light up its relations, or use the magnifier on a kind to see where one item goes. On **Skills** the magnifier can also list only the ones that are **Not on every target**, each with the targets that have it or lack it; a skill a target reads from another target's folder counts as there. A target that also reads another target's skills folder says how many more skills it finds there, such as **Skills off · still reads 19**, with the logo of the target the folder belongs to, and picking it draws an arrow from that target's card. The labels on the lines turn a target's skills on or off, change its sync mode, add or remove one skill or agent from its filters, and connect MCP servers; project cards are view only and link to the project's page. Changes stay a draft until you select **Save**, which writes `config.yaml`; turning **Skills** off also removes that target's links right away. **Sync** then lists what will change and syncs every part. With more than seven destinations, targets that are set up the same share one card. Drag or two-finger scroll to move the map, and pinch or turn the mouse wheel to zoom |
| **Sync** | Preview every change per target before writing. Each part (Skills, Agents, Extras, MCP, Hooks) has its own section, with a checkbox while it has something to sync; a part left out shows only how many changes it has and is not synced. Files edited inside a target are kept unless **Force** is on; **Force** sits in the menu next to **Sync**, which appears when a target holds edited files or a sync failed in a way **Force** gets past. Items that exist only in a target can be collected back to source from here; a skill another tool linked into a target is listed with an **another tool** tag, and sync and collect leave it alone. Each sync backs up target folders first. When a target fails, the others still sync: the page lists each failed target with its part (Skills, Agents, Extras or Config), a plain-language explanation when the cause is a common one (a symlink that points elsewhere, permission denied, a read-only file system, a missing file or folder, invalid target settings) and the error, above the other warnings, offers **Turn on Force** for a skills symlink that points elsewhere and for a switch to symlink mode that stopped to keep local edits, and marks the target in the change list. Even when every target fails, the page lists them the same way. The line under the title counts the pending changes, says when skills and agents last synced and whether that sync succeeded, and links to the log and backups; when it failed, a card names the targets that failed. Each change is listed once, with the logos of every target it goes to, and skills are grouped by folder. A project's targets sit after the global ones, in a pill behind a folder icon that shows each tool once and, when several projects get the change, how many; hovering either side names its targets, project by project. The target filter narrows the list to one target, or to Global or one project, without changing what **Sync** writes. For a target that holds copies (copy mode, or merge mode where file links are unavailable), the name of a skill or agent whose source files changed opens what the sync will change: each file's diff between the target's copy and what sync writes, with a picker to switch between them when the targets hold different copies. An extra file that differs from its source opens the same view, even while **Force** is off. Opening an MCP or hooks row shows each server entry or hooks event the sync writes into it, nothing else from the file, with secrets such as env and header values hidden; a hidden value that changed ends with `*`. **Discard all** moves skills that no target has received yet to the trash, after a confirmation. When a target's `include` filter matches no skill, a notice says the target gets no skills, and **Edit filter** opens the place where that filter is set; Git Sync shows the same notice after a pull. The result lists the skill listing keys the sync set, changed or removed in the Agents' settings; a key that cannot be read or written fails the sync, and the page shows the failure beside what was synced |
| **Git Sync** | Commit and push the source repo, push commits that aren't on the remote yet, and pull. Opening the page fetches from the remote, so **Pull** shows how many commits the remote has. When both computers have new commits, **Pull and merge** preserves both histories before you push. With uncommitted changes and remote updates, **Commit and pull** saves your changes first. Pull syncs what the repo scope holds (`skills`, `agents`, `extras`, or `root`), like [`pull`](/docs/reference/commands/pull). **Sync both ways** commits local changes, pulls and merges, syncs targets, then pushes, like [`push --pull`](/docs/reference/commands/push#push-and-pull-together); a conflict stops it before pushing. Conflicting files open a version comparison; choose the local or remote version of each whole file (or keep all local or all remote at once), then **Apply choices and pull**. Cancel leaves your files unchanged. When a first pull can't merge with the remote, it offers a force pull that replaces local files with the remote branch. A skill listing key the sync after a pull cannot read or write is reported as a warning beside what that sync did |
| **Hubs** | Reached from the Skills page. Lists the built-in hub, saved hubs, and your own Hubs (**Mine**); pick one to filter its skills and install them. **Add or create a Hub** adds an existing hub, creates a new Hub, or imports a `skillshare-hub.json`. Your own Hubs are changed with **Edit**; **Share** downloads the index and builds the `hub add` command. **Refresh** reloads a saved or built-in hub's list now instead of waiting for the two-minute cache. See [`hub`](/docs/reference/commands/hub) |
| **Skills** / **Agents** | Installed items, the **Updates** tab, and the **Trash** tab. **Install** searches GitHub or installs from a URL or path. Clicking the empty source field, or pressing ↓ in it, lists the sources installed items came from, one row per repo and branch, with local folders listed apart; typing narrows the list. Picking a row fills in the source and the branch it was installed from, and both stay editable. A pasted source fills in nothing. Its menu also holds **New skill**, which opens the creation wizard, and **Link folder**. When the config lists entries that are not installed, the **Updates** tab and the install dialog offer to install them, each page for its own kind; a bare [`install`](/docs/reference/commands/install) does both. After a check, skills deleted from their source repo are listed with **Prune** and **Prune all**, which move them to the trash. A folder installed with several skills has one row there; **Update all** [leaves it as it is](/docs/reference/commands/update#folders-skipped-by---all) when updating it would delete one of its skills or bring one back, and the row says why. **Link folder** links a folder into the skills source like [`link`](/docs/reference/commands/link): it takes a path (the field lists the folders already linked, to fill in and edit, then local folders skills were installed from), an optional link name and, while `follow_source_links` is off, a checkbox that turns it on, and a refused folder shows the same reason as the command. A linked folder is listed as its own group with the link icon and the folder it points at; the icon button on its row (the link icon turns into an unlink icon on hover) asks for confirmation and then unlinks it like [`unlink`](/docs/reference/commands/unlink): the folder is not touched and the link can be restored from the **Trash** tab. A skill inside a linked folder can still be uninstalled on its own, which moves it out of that folder to the trash; linked folders have no **Update repo** or **Uninstall repo**. The list and card views can filter by **Folder** (a tracked repo, a folder such as `frontend/react`, or **Root**) and group by **Folder**, with the root first and folders A→Z. Grouped by source, skills installed from the same GitHub repository share one group named after it (`owner/repo`), and each group's heading says how many skills it holds and how many of them are disabled. **Set targets** opens one switch per target, with how many of the skills each one gets: on a group's heading (the **N/M targets** button, in the list and card views), in a skill's right-click menu, in the selection bar and in the tree view's details. Turning a target off asks for confirmation, then adds the skills to that target's `exclude` list, so the next sync removes them there, and a target that writes the same skills folder switches with it, so their filters stay the same; turning it on takes those entries off again and adds them to an `include` list that misses them. It removes only entries that match one of those skills alone, so other patterns you wrote stay, and a notice says how many skills one of them still keeps out. A symlink-mode target gets every skill, and a target the skills' own `targets` field leaves out cannot be switched on; both are shown locked. When the field leaves a target out for only some of the skills, that target's count still includes them, as the logos on the rows do, and its switch changes the others. Below the targets, each of your [projects](/docs/reference/commands/project) has a switch too, with **All projects** above them. It changes the project's own skills filter by the same rules, for all of its tools at once, in the file that declares the project. A project in symlink mode, with skills off or whose folder is missing is locked. The icon on a locked row says why when you point at it. **Remove the targets limit**, at the bottom of the switches, drops that field from the skills that have it (for an installed skill or a tracked repo member, it saves an empty list in `.metadata.json`), so they go to every target their filters allow. Disabled skills sync nowhere, so they have no targets to switch, and the switches leave their filters alone. The checkbox on a group's heading, by source or by folder, selects every skill in that group that matches the search and filters, including ones on later pages or in collapsed rows, and keeps what is already selected elsewhere. In the list view, a skill inside another skill's folder is listed under that skill: the count button after the package's name opens its skills below it, joined to the package by a faint tree line (packages start collapsed), and deeper packages are indented further. A search opens the packages that hold a match, shows counts such as `1 / 3`, and marks the matched text in names; packages you close during a search open again when the search changes, and the packages you opened before stay as they were. Paging counts only top-level rows. Each row shows the `description` from the skill's frontmatter on one line, in full while the row has keyboard focus; **Group and sort** → **Show** → **Descriptions** hides them. **Expand all** / **Collapse all** also opens and closes packages, and the selection bar says how many selected items are not shown. Only a name opens the detail page. Uninstalling a package also moves the skills inside its folder to the trash, and the confirmation says how many. The **tree** view shows the source folders on the left and details on the right: click a folder or skill to select it, Cmd/Ctrl-click to add to the selection, Shift-click for a range, and double-click a skill to open it. The right side turns everything selected on or off with one switch (an item that a `!` rule in `.skillignore.local` keeps on is reported as failed, with the reason), opens the same target switches, and lists each skill with its own switch; a tracked repo also offers **Update repo** and **Uninstall repo**. A skill with `disable-model-invocation: true` carries a **manual only** tag in the list, on its tile and on its detail page, the same state [`list`](/docs/reference/commands/list) toggles with `m`. A skill or agent installed from a branch other than the remote default (`install --branch`) shows that branch as a tag in the list, on its tile and on the **Updates** tab. A skill or agent whose frontmatter sets `metadata.version` shows it as a tag, such as `v1.2.0`, in the list, on its tile, in the tree view's details and on the **Updates** tab; a tracked repo's row on **Updates** holds several skills and shows none. The detail page lists it as **Version**, above **Commit**, the commit the skill was installed from. On the detail page of a skill installed from a remote source (not a tracked repo, which changes branch on **Git Sync**), **Branch** lists the source's branches, for any Git remote (HTTPS or SSH, on any host). Picking one asks for confirmation, then reinstalls the skill from that branch with the same security audit and local-changes check as an update. If that branch has no such skill, the install stays as it was. In a project, a successful switch also records the branch in `.skillshare/config.yaml`, so teammates install from it. In the skill editor, **Add field** describes what each frontmatter field does. **Sync skills** / **Sync agents** previews, then syncs only that kind to every target; the same dialog opens from **Sync Now** after an update, an uninstall or a collect. The file browser lists `SKILL.md` and attachments through followed source links, including when the link itself is the skill root. A skill installed more than once from the same repo and path shows a **Duplicate** tag, and a notice above the list opens **Choose which to keep…**: it keeps one copy of each such skill (the one in a folder, at the top level, the newest, or one you pick), **Compare** shows two copies side by side, file by file, and the other copies are disabled as [`doctor`](/docs/reference/commands/doctor#duplicate-installs) suggests. **Needs attention** on the Dashboard and the Doctor page open the same dialog. Source groups from GitHub show the owner's avatar, which the browser loads from `avatars.githubusercontent.com`. |
| **Extras** | **Folders & files**: rules, commands, and other files synced alongside skills. **Edit target** changes a target's folder, file name, mode, flatten setting and [file filters](./extras.md#choosing-files) with a preview; **Edit extra** renames an extra or points it at another source folder. In global mode the list also shows the extras a project declares in [`projects`](/docs/reference/targets/configuration#projects), as `<project>@<extra>` with a tag that opens the project; they sync here and in **Sync**, and their menu opens the project's **Extras** tab, where they are edited. **Add extra** on this page adds a top-level extra. **Relation map** draws which targets each extra syncs to and marks the ones that need a sync; pick an extra or a target to see what it is tied to. It covers the top-level extras; a project's extras have their own map on the project's **Extras** tab. See [Extras of a project](./extras.md#project-extras). **AGENTS.md**: in global mode, shared `AGENTS.md` files and which targets use them; in a project, the project's `./AGENTS.md` and whether each target reads it. See [Share one AGENTS.md across your tools](../../how-to/daily-tasks/sharing-instructions.md). **Memory**: browse, search, preview, edit, and delete shared Markdown notes; add INDEX links, see on the **Relation map** how notes link to each other and which ones the index never leads to, preserve drafts on conflicts, open a note's file backup history, and connect agents through reviewed instruction-file changes. Configured status does not prove a read. See the [Memory walkthrough](../../how-to/daily-tasks/sharing-memory.md) |
| **MCP** | One row per server; the count button on the row shows the logos of the Agents it syncs to and opens their toggles, and a line under the name says when it follows **Default targets**, syncs to no Agent, or has Pi use its tools in a way other than the default; in the toggles, **Use default targets** drops the server's own list; the server dialog shows **Uses default targets** or **Custom** next to **Targets**, with the same link. **Add MCP** takes a URL, a command, a pasted snippet or a file; **Import from a target** reads what an installed Agent already has. The server dialog lists its sections on the left, each with what it holds now: **Connection** (the only required one, where **Command or URL** picks the transport from what you enter), **Loads in**, **Tools**, **Targets**, then one per ticked Agent, or unticked Agent that still has fields set, for its native fields. A project leaves out **Loads in**, `skillshare mcp serve` has no **Tools**, and an off switch is one short form with its name and **Targets**. Each server's menu has **View what each Agent gets**, which lists the source and every Agent's file and shows the one you pick, including unsaved edits. Conflicts offer **Import from** the Agent or **Replace with source**. The server dialog's **Tools** section sets the [tool policy](./mcp.md#tool-policy): **Load tools**, which starts the server once with the dialog's settings, saved or not, and lists its tools to tick; an **Exclude rules** row for `*` patterns; it lists each selected Agent that does not apply part of the policy, and the row shows a tag when a policy is set. For a Pi server, the dialog also has [Pi's built-in MCP](./mcp.md#pi) settings: description, how Pi uses the tools and other Pi settings, which take [`piOptions`](./mcp.md#pi-options) as JSON, with their help in info tooltips. **Default targets** edits `mcp.targets`. **Sync MCP**, in the Sync box, lists the pending changes and writes only the MCP config files, keeping a backup of each; below it, [**Check**](./mcp.md#check-servers-before-an-agent-starts-them) checks the servers and **Backups and restore** previews and restores those backups. The server dialog's **Loads in** picks **Every project** or **Chosen projects**, which makes it a [shared server](./mcp.md#share-a-server-with-chosen-projects); once one exists, the server list splits into **Global** and **Only in chosen projects**, and a shared server's row shows **N projects**. Expanding that row, or picking **Chosen projects** in the dialog, lists the projects to tick; **Add folder…** adds one that is not listed yet. Each project that uses it shows its [override](./mcp.md#override-a-shared-server), or how Pi uses its tools when it inherits that; in the row, a button opens the **Override** dialog for that project. A project with its own server of that name is marked **Has its own**. An arrow on each project opens its **MCP** tab once the ticks and the dialog's fields are saved or discarded. A global server that projects [override for Pi](./mcp.md#override-a-global-server) shows **N overrides**, and its row lists those projects with what each changes; a project's link opens its **MCP** tab, once ticks are saved or discarded. Removing such a server lists those projects' files among its changes, and picking **Chosen projects** for it warns that saving drops the overrides, ticked projects included. |
| **Plugins** | One row per plugin, with its Agents as toggles. Expanding a row also lists the other Agents the source supports; ticking one previews an install. The row menu syncs, updates, removes, or opens **View files**, a read-only browser of the local copy Skillshare reviewed. Plugins added from the same source share one row, whose menu acts on all of them. The box at the start of a row selects it, **Select all in** selects a section, and the bar at the bottom turns sync on, pauses it, updates or removes the selection. **Share** copies one command that adds the ticked plugins from their HTTPS sources and has Pi install the ticked npm Pi packages. The **config.yaml** button opens **Settings → Files** at the `plugins:` section. **Add plugin**, then the **Skills and MCP servers** tab (after discovery), [unpacks](./plugin.md#unpack) an Agent Plugin: choose its skills and MCP servers, which Agents the servers go to, the name it is saved as and a folder for its skills, then **Review changes** and **Apply changes**. The review names audit blocks, with **Add anyway** to accept the findings for that version, and servers that would run or receive something else. The **A plugin** tab installs it natively instead. Unpacked plugins are listed beside the others with an **Unpacked** tag, their version and update status. Expanding a row shows the skills and servers it added; its menu has **Check for updates**, **Update**, **Choose skills and MCP servers…** and **Remove**, which moves its skills to the trash and keeps the ones you edited. An update that adds a server, or changes what one runs or receives, asks for confirmation first. The dashboard has no `--force`, `--skip-audit` or threshold option; use the CLI for those. Their skills and servers stay on the Skills and MCP pages, read-only, with the plugin named. See [Manage plugins across tools](/docs/how-to/daily-tasks/sharing-plugins) |
| **Targets** | Target list with status. **Add target** also takes **Another account**: a second config folder of an Agent you already use, and **Custom target**: a tool that is not in the list. Each shows where the tool reads what skillshare syncs. Each target's page edits include/exclude filters and collects local-only skills back to source. An account target has a terminal button, in the list and on its page, that copies its [`skillshare run`](/docs/reference/commands/run) command. The right column sums up the filters; **Edit filters** (**Set filters** when there are none) opens a dialog with the rules beside the rows they let through. There a pattern shows how many rows it matches, a rule that matches nothing says so, typing suggests names and a pattern, three or more rules that share a start can merge into one pattern, and a switch on each row excludes it or adds it back. Changes show on the page at once: **Cancel** puts back the rules the dialog opened with, and the page's **Save** writes them. Hovering a rule marks the rows it matches; hovering a row offers **Exclude**, **Include** or **Unexclude**, and the rows a change flips are tinted for a moment. A search box above the filter preview narrows its rows by name and marks the matching text; it changes only what is shown, not the filters. Project pages and the Extras **Edit target** dialog share this preview and its search. The **Syncing** column shows what each target gets, as links: **Skills**, **Agents**, **MCP** and **Hooks** with their counts, **Extensions** for Pi, and the target's instruction file when a shared `AGENTS.md` is connected to it; each opens that tab of the target's page. A target that has an MCP config file gets an **MCP** tab with one row per server; a click saves at once, and **Sync all targets** writes the MCP files of every target. Each target also has a tab named after its instruction file (**CLAUDE.md**, **GEMINI.md**, **AGENTS.md**, ...) that shows the read order, edits the file and converts it to `AGENTS.md`. A target whose Agent has a [skill listing limit](/docs/reference/commands/sync#skill-listing-limits) shows on its page how much of the limit its skill listing uses, and whether it is over, and sets or clears [`skills.listing_budget`](/docs/reference/targets/configuration#skills-listing-budget) in the Agent's own unit; it says when the next sync has yet to write the budget and when a value set outside skillshare keeps it from applying. The editor is there only in global mode, for an Agent whose setting sync writes (Claude Code and Codex); for other Agents, and in project mode, the page only clears a budget already set. A managed project's target shows the limit without the editor |
| **Projects** | Global mode only. Project folders that the global config syncs into, from [`projects`](/docs/reference/targets/configuration#projects) in `config.yaml`, projects kept on this machine only (marked **This machine**), and [`mcp.projects`](./mcp.md#projects-in-the-dashboard). The same projects can be managed from the terminal with [`skillshare project`](./project.md). **Add project** takes a folder, its targets and what to sync, and saves it in `config.yaml` unless you pick **This machine only** under **Saved to** at the bottom of the dialog (the default when [`projects_storage`](/docs/reference/targets/configuration#projects-storage) is `machine-local`). **Make every Git repo inside it a project** does what [`project add --scan`](./project.md#scan) does: list folders such as `.worktrees` under **Where to look**, then **Review** shows each folder as Added, Kept or Skipped, with the reason, before anything is saved. MCP and Hooks, when picked, are set up for each added project. Edits are saved where the project is. To move a saved project, use `skillshare project localize` or `share`. Removing a project that this machine overrides asks whether to remove only this machine's copy or `config.yaml`'s as well. A removed project's `mcp.projects` and `hooks.projects` entries stay, so the folder stays listed; removing it again deletes them. Each project has **Skills** and **Agents** tabs with filters, a preview and the folders that get written, and an **MCP** tab that turns global servers off in that folder or gives it servers of its own, with **Check** for those servers. **Sync project** previews, then syncs only that project's skills, agents, extras and MCP. Targets that already point into a project folder can be converted. The **MCP** tab also turns on [shared servers](./mcp.md#share-a-server-with-chosen-projects) under **Opt-in MCPs**, where a pencil button changes what this project [overrides](./mcp.md#override-a-shared-server) and an overridden server is tagged **Overridden**; a global server's row has the same pencil for [Pi's exposure in that project](./mcp.md#override-a-global-server) where Pi loads it. **How MCPs load** draws where its servers come from and which Agents load them, global servers included; hover or focus a box to see its servers. The **Skills** and **Agents** tabs show the targets, **Keep synced files out of git status** (the project's [`git_exclude`](./project.md#git-exclude), applied when you save), a switch, the filters with a preview that splits what syncs from what is skipped, the folders that get written and the sync mode. The **Extras** tab lists the extras the project declares and adds, edits and removes them, with target paths relative to the project folder; **Edit extra** only renames, and **Remove** can also take the files an extra delivered out of the folder. The **Hooks** tab lists the project's hooks, and **Stop managing hooks here** takes the folder out of `hooks.projects`; the next sync removes the hooks Skillshare wrote there |
| **Context** | Under **Maintain**, above **Audit**. The **Skills** tab estimates how many tokens each skill adds to a target's context, for the skill target you pick (`?target=`), like [`analyze`](./analyze.md), and warns when that target's skill listing is over its Agent's own limit ([Skill Listing Limits](./sync.md#skill-listing-limits)). The skills show right away with the last use counts, if any, while the session logs are read for new ones. The **MCP** tab (`?tab=mcp&agent=<target>`, or `<root>@<target>` for a project) has an Agent selector and shows the counted tokens against [`warn_mcp_tool_tokens`](/docs/reference/targets/configuration#context_budget), the tool count, how many servers are counted, an over-budget warning and a bar per server; servers no live check has counted are tagged **not counted**. Select **Server**, **Tools**, or **Tokens** to sort; select the same header again to switch the sort direction. Uncounted servers stay last when sorting by Tools or Tokens. **Check live** runs [`mcp check --live`](./mcp.md#count-tool-tokens), which starts every server, and refreshes the counts. The **Sync** page warns about each MCP target over budget after a sync, with **Open Context**, and the **MCP** page's right rail has a **Context cost** card for the global target with the most tokens, or the heaviest project target when only projects load servers |
| **Audit** | Security scan of skills and agents, with findings by severity. When a [followed source link](/docs/reference/targets/configuration#follow_source_links) could not be read, the counts are marked **Scan incomplete** beside the Skills and Agents tabs, so a partial scan is not mistaken for a full one; the scan then warns instead of reporting all clear, and the Dashboard lists it under **Needs attention**. The **Rules** tab browses every rule by category: switch one off, change its severity, apply a severity to a whole category, pick the scan profile (`default`, `strict`, `permissive`; choosing `strict` also raises a looser block threshold to `HIGH`), or open the editor for custom `audit-rules.yaml` |
| **Settings** | Tabbed: **General** (source paths, sync mode, update checks, [built-in audit rules](./audit-rules.md#builtin-rules), audit threshold, log size, and [old plugin copies](./plugin.md#prune-copies) to clean up), **Appearance** (style, mode, language, and the custom theme editor), **Backup** (target folder snapshots, earlier versions of files such as `AGENTS.md`, and MCP config backups; see [`backup`](./backup.md#dashboard)), **Log** (operation history), **Health** (the same checks as [`doctor`](/docs/reference/commands/doctor)), **Extensions** (sync-time file transforms; **View files** shows the extensions folder in the page, read only, and **Open directory** opens it in the file manager), **Files** (direct editors for `config.yaml`, `.skillignore`, and `.agentignore`; when a `.skillignore.local` or `.agentignore.local` exists, the editor shows its rules above the file, since they apply after it and can override it) |

The compass button at the bottom of the sidebar opens **See how it works**: short clips for newcomers. Six at the top show what Skillshare does for you, such as one setup for every tool or the same skills on a new computer. The how-to clips below are grouped by page. Pick one to play it. The bar under it pauses it or moves to another moment, and the arrow goes back to the list. With reduced motion turned on, a clip changes from step to step without moving.

A page with nothing on it yet, and a choice that is hard to picture such as tracking a repo or adding a project, plays a short example once. **Replay** plays it again. On Settings the example waits until you pick another sync mode. With reduced motion turned on, only its end is shown.

**Discard changes** beside the change list restores all tracked files and the index in the selected Git scope to the last commit and deletes untracked files and folders, after confirmation. Ignored files, nested Git repositories, [leftover folders](./doctor.md#environment), and root-scope `config.yaml` are kept. It does not change commits or push; the action cannot be undone. **Dry run** previews without changing files. A first commit is required.

The Git conflict comparison uses complete file versions. Choosing a deleted version deletes that file in the merge; non-conflicting files merge normally. Both commit histories remain available. Metadata conflicts resolve automatically. Binary files and files larger than 16 KiB can be selected but have no text preview. If either reviewed revision changes before you apply your choices, the dialog refreshes and requires new choices. After the merge, push to share the result with your other computer.

On the **Updates** tab, a progress bar tracks the update run and each row is marked while it updates. Blocked or failed updates appear in a separate section under the search box, and the search and filters narrow it as well as the list; when they hide some of its rows, a line says how many, with **Clear filters**. Skills from the same repository share one fetch, so their rows are marked together and finish together, and a skill that did not change upstream is left alone and shown as up to date. After a successful update, the tab checks for pending sync changes of that kind. **Sync Now** appears only when there are changes to apply; otherwise it reports that no sync is needed. Existing symlinks already read updated source content. If the sync check fails, the tab shows the error and offers **Retry** instead of reporting that everything is up to date. Followed Git checkouts are listed as informational rows with their link name and target path. Like `skillshare update --all`, this tab does not check, update, or force-retry them; manage those checkouts yourself or use an explicit CLI update by name. **Check for updates** checks installed skills, agents and tracked repositories. On the Skills tab, ticking rows adds **Check N selected**, which checks only those skills and tracked repositories; every other row keeps its last result. The search box above the list takes text or a glob such as `pr-*`, matched against names and folders (plain text also matches sources), and the **Source**, **Status** and **Folder** filters narrow the list; each option shows how many rows it would leave. Rows that are up to date are folded into **Show N up to date** while no search or status filter is set. **Update all** leaves out the rows the last check found up to date or deleted upstream (those wait for **Prune**); rows not checked yet, rows whose check failed and items with local edits are still included. A check that fails says why under the row's name, and the failure count under the tab's headline filters the list to those rows. On the Skills tab, a row with an update from a Git source has **Preview**, which shows what the update brings in before you run it: for a skill, each changed file with its diff between the installed and the latest commit; for a tracked repository, the new commits and the files they touch. A skill with local edits has **View changes**, which shows those edits and offers **Merge** or **Force overwrite local edits**. Each row's `⋯` menu holds the actions that apply to it: **Check for updates** (skills only), **Update** and, for a source on GitHub, GitLab or Bitbucket, **Open on GitHub** (or GitLab, Bitbucket). The link opens the branch the source follows. For a source installed without a branch, a check finds the remote's default branch and the link opens it by name; before any check, it opens `HEAD`. A full **Check for updates** also lists skills added to a source repository since you last installed or updated from it in a **New upstream** section. **Install** and **Install all** run the same security audit as `skillshare install` and show its results the same way: a skill the audit blocks opens **Security threats detected** with its findings and **Force install**, and findings below the threshold open **Installed with warnings**. A blocked row keeps its first finding and offers **Retry**.

On the Skills tab, **Not updating yet** lists skills that come with a [CLI Skillshare knows](/docs/reference/commands/update#cli-skills) and have no recorded source, or whose command is not approved on this computer yet. **Set up updates** shows the command it would run, or the GitHub folder, before **Agree and update**. Skills updated by a command show **Checked when you update** instead of a check result. When the command fails, the row opens the CLI's own message and a field for a new command. The install dialog accepts an install command in its source field, and the collect dialog offers to set up updates for such skills. The dashboard runs a new command only when you open it on the computer it runs on, not through a reverse proxy. When a project lists such a skill that is not installed here, **Install missing** shows its command first.

Old links such as `/collect`, `/install`, `/search`, `/trash`, `/backup`, `/log`, and `/doctor` redirect to their new place, and `/analyze` and `/skills?tab=analyze` redirect to the **Context** page at `/context`, keeping `target`.

The **Files** tab puts a panel beside the editor, or below it in a narrow window. For `config.yaml` it shows what the field under the cursor does, the file's structure, and the unsaved changes; for the ignore files it lists what the patterns currently hide. `Cmd+S` / `Ctrl+S` saves. If `config.yaml` changed after you opened it, for example because a terminal added a target, the save writes nothing, keeps your text and offers to reload the current file. A save that goes through keeps the replaced version in [file history](./backup.md#file-history). The rules editor under **Audit -> Rules -> Edit YAML** has the same panel plus a **Test** tab that runs a rule's regex against lines you paste.

### Theme System

The dashboard has three styles and three color modes, switchable via the **Theme** button in the sidebar or **Settings -> Appearance**:

| Setting | Options | Default |
|---------|---------|---------|
| **Style** | `Clean` (quiet, dense; the page sits on an inset panel at desktop width), `Playful` (ink outlines, offset shadows, handwritten headings), `Custom` (your own colors on top of Clean or Playful) | Clean |
| **Mode** | `Light`, `Dark`, `System` (follows OS preference) | Light |

**Custom** opens a theme editor under **Settings -> Appearance**. Start from one of 14 presets (ten on Clean, four on Playful) or pick the base style, accent color, background tint, corners and font yourself; on a Clean base you can also add a dot texture to the page and set how far cards and lists stand off it. **Advanced** adds a separate link color, and on a Clean base the layout, heading and button styles, border and icon weight, and the glass: **Floating** (menus and the sticky toolbar), **Everywhere** (cards, lists and the sidebar too, over soft light behind the page), or **Solid**. Dark mode colors are derived from the accent unless you set your own dark accent. Every text color is adjusted until it reads at 4.5:1 or better on the surfaces it sits on, and the editor says when it changed a color you picked. The font changes Latin letters and numbers only; Chinese, Japanese and Korean text keeps the system font unless you turn on the switch that appears when the interface is in one of those languages, which also loads the matching Noto Sans. Fonts other than System load from Google Fonts. A preview at the top of the editor stays in view while you change options and briefly highlights the part each change affects; an edited preset is marked as modified, and picking it again restores it. Each hex field also opens the system color picker.

**Share** exports the theme as a small JSON file, imports one, or copies a link that opens **Settings -> Appearance** with the theme offered to apply. A link opens on the same dashboard address it was copied from.

Theme preferences, including the custom theme, persist in this browser's localStorage. `?style=clean|playful|custom` and `?mode=light|dark` in a dashboard URL pick a style or mode for that browser.

### Project Mode Differences

When running in project mode (`-p`), the dashboard adapts:

- **Sidebar** shows `Project · <project path>` under the name
- **Git Sync page** is hidden (project skills use the project's own git)
- **Sync** backs up agent target folders only, like `skillshare sync -p`
- **Backup tab** is hidden in Settings (use version control instead)
- **Tracked Repos section** is hidden from Dashboard (not applicable)
- **Settings -> Files** shows `.skillshare/config.yaml` and the project-level `.skillignore` instead of the global versions
- **Versions** on the Dashboard shows the built-in skill from your global source, marked **Global**, since that is where it is installed
- **Available targets** lists project-level targets (e.g., `.claude/skills/` relative to project root)
- **Targets** count and switch the project's MCP servers, written to the project's own files (such as `.mcp.json`). For Claude Code, OpenCode, Kilo Code and Pi, the **MCP** tab also lists the switches that turn a global server off in this project
- **Install** automatically reconciles `skills:` entries in the project config
- **Extras -> AGENTS.md** edits the project's `./AGENTS.md` instead of shared files, and offers a small fix for targets that only read their own file

## UI Preview

<div style={{display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))', gap: '1rem'}}>
  <img src="/img/web-install-demo.png" alt="Install flow" />
  <img src="/img/web-dashboard-demo.png" alt="Dashboard relation map" />
  <img src="/img/web-skills-demo.png" alt="Skills browser" />
  <img src="/img/web-skill-detail-demo.png" alt="Skill detail view" />
  <img src="/img/web-sync-demo.png" alt="Sync controls" />
  <img src="/img/web-search-skills-demo.png" alt="GitHub search view" />
  <img src="/img/web-projects-demo.png" alt="Projects page listing project folders" />
</div>

## REST API

The web dashboard exposes a REST API at `/api/`. All endpoints return JSON.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/overview` | Skill/target counts, mode, version, config folder (`configDir`) |
| GET | `/api/resources?kind=skill` | List all skills with metadata |
| GET | `/api/resources/{name}` | Skill detail + SKILL.md content |
| GET | `/api/resources/templates` | Get available patterns and categories for skill creation |
| POST | `/api/resources` | Create a new skill (name, pattern, category, scaffoldDirs) |
| DELETE | `/api/resources/{name}` | Uninstall a skill |
| GET | `/api/targets` | List targets with status, include/exclude filters, per-target expected counts, and `skillListing`: the skill listing limit each target's Agent applies, where it comes from and where the target's `listing_budget` stands |
| POST | `/api/targets` | Add a target |
| PATCH | `/api/targets/{name}` | Update a target's settings and filters; `listing_budget` sets `skills.listing_budget` and `0` clears it |
| DELETE | `/api/targets/{name}` | Remove a target. `warnings` names the MCP and hook settings that still name it, and the targets whose tools still read its folder when copies of synced skills stay there |
| POST | `/api/targets/exclude` | Add skills to, or take them off, the `exclude` list of one or more targets (`targets`, `names`, `exclude`). Each name is written as a literal pattern and only those entries are removed; turning on also adds the names an `include` list misses. Targets that write the same skills folder are written together. `kept` counts, per target, the named skills a pattern still keeps out. Symlink-mode targets, targets with skills off and project targets are refused; for projects, use `/api/projects/exclude` |
| POST | `/api/projects/exclude` | The same for the skills filter of one or more projects (`projects`, by root, `names`, `exclude`), written in the file that declares each one. `kept` counts per project root. Projects in symlink mode or with skills off are refused, and then nothing is written. Global mode only |
| POST | `/api/sync` | Run sync (supports `dryRun`, `force`, `kind`, and `project`, a declared project root that limits the sync to that project's targets). Backs up targets first unless `dryRun` is set. A skill listing key that cannot be read or written answers 500, with the sync's results and `listing_error` in the body |
| POST | `/api/git/commit` | Create a local git commit from the source repo without pushing |
| POST | `/api/git/discard` | Discard uncommitted changes in the configured Git scope (global mode only; requires a first commit). Supports `dryRun`. Keeps ignored files, nested Git repositories, leftover folders, and root-scope `config.yaml` |
| GET | `/api/git/status` | Source repo status, including commits not pushed yet (`ahead`) and upstream commits not pulled yet as of the last fetch (`behind`). Never fetches |
| POST | `/api/push` | Commit any changes, then push. Sets the upstream on the first push. When the remote has commits this repo lacks, it fails with `409` and error code `push_rejected`; pull, then push again |
| POST | `/api/pull` | Pull, then sync what the repo scope holds. Diverged history is merged; the managed block in `.gitignore` and `.metadata.json` conflicts resolve automatically. Other conflicts return `409 pull_conflict` with the merge undone and `error_params` containing `localHash`, `remoteHash`, and `files` with local/remote previews. Retry with `resolution: { localHash, remoteHash, choices }`, where `choices` maps every conflicting path to `local` or `remote`. Stale or incomplete choices return a fresh conflict review. Supports `dryRun`. When a first pull can't merge, it fails with error code `merge_failed`; retry with `force: true` to replace local files with the remote branch. `alwaysSync: true` syncs targets even when nothing new was pulled. A remote with no branches returns `400 remote_empty` |
| GET | `/api/diff` | Diff between source and targets |
| GET | `/api/diff/changes?kind=&name=&target=&file=` | A copied skill's, agent's or extra file's (`kind`; an extra's `target` is its path and `file` one of its files) per-file diff between each target's copy and what sync writes; targets with the same differences are grouped |
| GET | `/api/mcp/changes?path=&project=` | Each MCP server entry sync writes into the Agent file at `path`, as a diff with secrets hidden; `project` picks Claude Code's per-project off list |
| GET | `/api/hooks/changes?path=` | Each hooks event sync writes into the Agent file at `path`, as a diff with secrets hidden |
| GET | `/api/search?q=` | Search GitHub for skills |
| POST | `/api/install` | Install a skill from source |
| GET | `/api/audit` | Scan all skills for security threats; adds `warnings` and `incomplete: true` when a followed source link could not be read, as `audit --format json` does. Findings accepted earlier carry `acknowledged: true` and are counted in `summary.accepted` instead of their severity |
| POST | `/api/audit/accept` | Accept one finding of one skill or agent, or take that back (`{"kind": "skill", "path": "…", "key": "…", "accepted": true}`, with `path` and `key` from the scan's `scanTarget` and `acceptKey`). `409` with `finding_changed` when the finding is no longer there |
| GET | `/api/audit/rules` | Get custom audit rules YAML |
| PUT | `/api/audit/rules` | Save custom audit rules (validates regex) |
| POST | `/api/audit/rules` | Create starter audit-rules.yaml |
| GET | `/api/audit/rules/compiled` | Every rule after merging built-ins with custom rules, plus the active profile, the block threshold in force, and whether built-in rules run |
| POST | `/api/audit/rules/builtin` | Turn all built-in rules off or back on (`{"enabled": false}`) |
| POST | `/api/audit/rules/toggle` | Enable, disable, or re-rate a rule or a whole pattern |
| POST | `/api/audit/rules/reset` | Delete custom rules and restore the built-in defaults |
| PATCH | `/api/audit/policy` | Set `blockThreshold`, `profile`, or both. A `profile` sent on its own also saves its threshold when that is stricter. Returns the policy that now applies |
| GET | `/api/log` | List log entries with optional filters |
| GET | `/api/config` | Get config as YAML, with a `revision` of its exact content |
| PUT | `/api/config` | Update config YAML. Send the `revision` from `GET` to refuse the save with `409` and error code `config_changed` if the file has changed since; without it, the save replaces whatever is there |
| GET | `/api/skillignore` | Get `.skillignore` content, `.skillignore.local` content when present, and ignore stats |
| PUT | `/api/skillignore` | Update `.skillignore` content. Takes the `revision` from `GET` like `/api/config` |
| GET | `/api/doctor` | Run all health checks (JSON) |
| GET | `/api/doctor/stream` | Run all health checks as Server-Sent Events: a `check` event for each check as it is found, then `done` with the same JSON as `/api/doctor`. A slow check first arrives with status `pending`; a later `check` event with the same name replaces it. Checks that do not need its result stream in the meantime |
| GET | `/api/health` | Liveness probe; returns `200` once the server is ready |
| GET | `/api/version` | Current/latest version, whether an upgrade is available (`cliCheckFailed` is true when the last automatic check got no answer), and, for a Nix, PyPI or pixi install, the command that updates the CLI (`nixUpgradeCommand`, `pypiUpgradeCommand` or `pixiUpgradeCommand`); `skillDisabled` is true when `.skillignore` disables the built-in skill |
| POST | `/api/upgrade` | Run `skillshare upgrade` in place (returns `devMode: true` when the binary is a dev build, and `409` with code `upgrade.nix`, `upgrade.pypi` or `upgrade.pixi` when a Nix, PyPI or pixi install has a newer CLI waiting) |
| POST | `/api/restart` | Restart the local UI server; optional `{ "clearCache": true }` body clears cached UI assets first |

## In-place Upgrade

When the dashboard detects that a newer CLI release is available, the **Update** dialog and the **Updates** section of **Settings → General** both expose an **Update now** button:

1. The UI calls `POST /api/upgrade`, which runs `skillshare upgrade` on the host.
2. Once the new binary is in place, the UI calls `POST /api/restart` to restart the local server.
3. The browser polls `GET /api/health` and reloads automatically once the new server is ready.

If skillshare is installed with Nix, the endpoint still updates the built-in skillshare skill but leaves the CLI to Nix. When a newer CLI is available, it answers `409` (`upgrade.nix`) and the dialog then shows how to update through Nix. Before you click, the dialog already notes how Nix updates the CLI: `nix profile upgrade skillshare` for a `nix profile` install, or a rebuild of your Nix configuration. See [upgrade](./upgrade.md#nix-users).

A uv, pipx, pip or pixi install of `skillshare-cli` is handled the same way. The endpoint updates the built-in skill and answers `409` (`upgrade.pypi`) when a newer CLI is available, and the dialog shows your installer's command, such as `uv tool upgrade skillshare-cli`, before and after you click. See [upgrade](./upgrade.md#pypi-users).

A `skillshare` conda package that pixi installed answers `409` (`upgrade.pixi`) the same way, with `pixi global update skillshare` or `pixi upgrade skillshare`. See [upgrade](./upgrade.md#pixi-users).

If the running binary is a development build (`version == "dev"`), the upgrade endpoint returns `devMode: true` and the UI simulates a restart without modifying anything on disk.

If the auto-reload doesn't complete, the dialog tells you to run `skillshare ui start` to bring the background server back up.

## Reverse Proxy {#reverse-proxy}

To open the dashboard of another of your machines over SSH or a private network such as Tailscale, without a proxy, see [Machines on a Private Network](/docs/how-to/sharing/private-network).

If you run the dashboard on a shared server behind a reverse proxy (e.g., homelab, internal tools platform), pass the address you open in the browser with `--trusted-origin`, and use `--base-path` to serve it under a sub-path alongside other services:

```bash
skillshare ui --base-path /skillshare --host 0.0.0.0 --trusted-origin https://tools.example.com --no-open
```

Or via environment variables:

```bash
SKILLSHARE_UI_BASE_PATH=/skillshare SKILLSHARE_UI_TRUSTED_ORIGINS=https://tools.example.com skillshare ui --host 0.0.0.0 --no-open
```

The dashboard answers only at `localhost`, an IP address such as `http://192.168.1.20:19420`, the name given with `--host`, and each trusted origin. Any other domain name gets 403, because a DNS rebinding attack points a domain name it controls at your machine. Give each origin as a scheme and host, plus the port when it is not the default, such as `https://tools.example.com` or `http://nas.local:8080`. Repeat `--trusted-origin`, or separate origins with commas in `SKILLSHARE_UI_TRUSTED_ORIGINS`. Anyone who can reach a trusted address can use the whole dashboard, including the MCP, Hooks and Plugins pages that write commands Agents run, so list only addresses you control and restrict who can reach them at the proxy.

### Nginx

```nginx
location /skillshare/ {
    proxy_pass http://127.0.0.1:19420;
    proxy_set_header Host $http_host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_read_timeout 600s;
}
```

### Caddy

```
handle /skillshare/* {
    reverse_proxy 127.0.0.1:19420
}

redir /skillshare /skillshare/
```

Keep the browser's `Host` header, including its port, as both examples do. The dashboard matches `Host` against the trusted origins, and refuses a change when the request's `Origin` does not match its `Host`, so another website cannot make changes through your browser. Caddy keeps `Host` by default; do not rewrite it with `header_up Host`.

Installing or updating from a large repository on a slow network, or syncing many resources, can take several minutes. Nginx ends a request after 60 seconds by default, so the example raises `proxy_read_timeout` to 600 seconds. Caddy waits by default.

:::tip
Without `--base-path`, the dashboard behaves identically to before — no configuration needed for direct access on `localhost:19420`.
:::

## Docker Usage

To use the web UI inside Docker (requires network access for first-time UI download):

```bash
make playground

# Inside container:
skillshare ui --host 0.0.0.0 --no-open
```

Then open `http://localhost:19420` on your host machine (port 19420 is mapped automatically).

## Project Mode

The web dashboard fully supports project-level skills:

```bash
cd my-project
skillshare ui -p
```

Or simply `skillshare ui` if `.skillshare/config.yaml` exists (auto-detected).

The dashboard reads and writes `.skillshare/config.yaml`, syncs to project-local targets, and reconciles remote skill entries after install — just like the CLI.

## Runtime UI Download

`skillshare ui` automatically downloads pre-built UI assets from the matching GitHub Release on first launch. The assets are cached in `~/.cache/skillshare/ui/<version>/` (respects `XDG_CACHE_HOME`) so subsequent launches are instant and offline.

- **First run** requires an internet connection to download the UI assets (about 2 MB)
- **Subsequent runs** use the cached assets — no network needed
- **On upgrade**, `skillshare upgrade` pre-downloads the new UI and keeps both the new and pre-upgrade versions cached; other cached versions are cleaned up
- **To clear the cache manually**, run `skillshare ui --clear-cache`

## Homebrew Note

All install methods (Homebrew, Nix, PyPI, installer script, manual binary) use runtime UI download. When you run `skillshare ui`, it automatically downloads the UI assets from GitHub on first launch. After that, the cached assets are used offline.

To clear the downloaded UI cache:

```bash
skillshare ui --clear-cache
```

## Architecture

The web UI is a single-page React application downloaded at runtime from the matching GitHub Release and served from disk cache (`~/.cache/skillshare/ui/<version>/`).

```
skillshare ui
  ├── Go HTTP server (net/http)
  │   ├── /api/*    → REST API handlers
  │   └── /*        → Cached React SPA (runtime download)
  └── Browser opens http://127.0.0.1:19420
```

## See Also

- [status](/docs/reference/commands/status) — CLI status check
- [sync](/docs/reference/commands/sync) — CLI sync command
- [Project Setup](/docs/how-to/sharing/project-setup) — Project mode setup guide
- [Docker Sandbox](/docs/how-to/advanced/docker-sandbox) — Run UI in Docker
