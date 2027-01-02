---
sidebar_position: 9
description: How to add a plugin bundling skills, MCP connections and hooks in the dashboard, adopt one already installed, choose which tools receive it, and handle updates and recovery.
---

# Manage plugins across tools

A plugin can include skills, MCP connections, hooks, scripts, and other files
that work together. Skillshare keeps that package intact and lets you select
which tools receive it. You do not need to write YAML to get started.

## Add your first plugin

In the dashboard, open **Plugins → Add plugin**:

1. Paste a GitHub repository (`owner/repo`), HTTPS Git URL, or local directory.
2. Choose a plugin if the source contains several, then select compatible tools.
3. Review the changes and apply them.

![Add plugin dialog: discovered plugin with compatible and unsupported targets](/img/plugins-add-dialog.png)

Most users only need a repository and target checkboxes. The optional **Git branch,
tag, or commit** field chooses a release. Discovery shows each target's components and
compatibility separately. When OpenCode is listed as unsupported because its entry
could not be detected, **Set entry path** on that row takes the built file and
searches the source again, keeping what you already chose. Safe relative repository
symlinks are preserved.

The same guided flow is available in a terminal:

```bash
skillshare plugin add
```

Claude Code, Codex, Copilot, Antigravity CLI, Grok, Muse Code, Pi, or OpenCode CLI must be installed **where the Skillshare backend runs**.
An Oh My Pi plugin whose `package.json` lists dependencies also needs bun there.
For Codex, the CLI inside the Codex desktop app counts; on a machine where Codex is elsewhere, set [`SKILLSHARE_CODEX_CLI`](/docs/reference/appendix/environment-variables#skillshare_codex_cli).
Cursor and Antigravity desktop instead receive complete files in their local plugin directories.
A dashboard running inside a container cannot manage plugins installed only on
the host machine. Use the local CLI, or run Skillshare beside the native clients.

Install targets are **Claude Code, Codex, Cursor, Antigravity Desktop, Antigravity CLI,
GitHub Copilot CLI, Muse Code, Pi, and OpenCode**. Grok requires native installation and trust
before import. Muse Code runs a plugin's hooks and MCP servers only after you approve
them with `muse plugins approve`; Skillshare never approves them. Kimi, Hermes, and Devin formats are discoverable; their automatic
installation is unavailable and the interface explains why.
Choose the format published for your target; Skillshare does not translate plugins
between tools. Project mode supports Claude, Antigravity Desktop, Pi, and OpenCode.
Antigravity Desktop (`antigravity` or `agy`) and CLI (`antigravity-cli`) use separate
stores. Choose the one you run.

## Already installed something?

Choose **Import installed** and select a native installation. Importing records
it without reinstalling, copying its authentication, or changing whether it is
enabled in its Agent. Import is available for Claude, Codex, Copilot, Antigravity CLI, Grok, Muse Code, Pi, and OpenCode;
use **Add plugin** for Cursor and Antigravity local packages.
To import several at once, tick them (or an Agent's header) and choose
**Import selected**; each is imported in turn and the dialog stays open.
An installation with resource filters is imported on its own, after a review.

```bash
skillshare plugin import review@team --from claude --no-tui
```

If a logical package uses different native distributions for different tools,
add/import each distribution using the same `--name` and the appropriate target.
Skillshare does not infer equivalence from display names.

An import records this machine's native installation. A new machine skips a
native-only declaration until you install it natively and import its local ID
with the same `--name`. The dashboard package selector and TUI named import choices
can attach it to that declaration. Importing into an existing source-managed target
leaves its shared recipe and other machines' installations unchanged. For source
review and migration requirements, see
[Cross-Machine Sync — Plugins](/docs/how-to/sharing/cross-machine-sync#plugins).

When an Agent's copy of a plugin is an import but the plugin has a Git or local
source, choose **Let Skillshare manage** in its row menu, or on its row in the
update dialog. The review removes the Agent's own copy and installs the source in
one step; if the install would be blocked, nothing changes. Skillshare then checks
and updates it with the other Agents. npm packages and Agents with sync turned off
do not offer this.

## Choose where to sync

Each managed binding has a checkbox. The checkbox means **include this target in
sync**, not “enable inside the Agent.”

- Check it, then sync to install a missing plugin.
- Opening a plugin's row also lists, unticked, the other Agents its source has a package
  for. Ticking one opens the install preview. Agents the source cannot serve are counted
  at the end of the row, and that count opens the reasons.
- A plugin can be added with no Agent ticked. It is kept in Skillshare, shown as
  **No Agents yet**, and nothing is installed until you tick an Agent in its row.
- Uncheck it, then sync to remove that managed installation.
- The package definition remains, so you can select the target again later.
- A plugin disabled inside Claude or Codex stays disabled; manage native settings
  in that tool.
- Plugins added from the same source share one row, which counts how many of them
  sync. Open it for each plugin's own row. Its menu updates, pauses or resumes sync
  for, or removes all of them at once.
- Tick the box at the start of rows, in any section, to act on them together. The bar
  at the bottom turns sync on or pauses it, updates what the last check found, or
  removes them. Each action skips the plugins it does not apply to.
- To install a plugin on some machines and not others, open its menu on the machine
  that differs and choose **Set for this machine only…**. Each Agent gets a switch for
  this machine, with what the other machines get below it; **Restore** sets it back to
  that. The choice stays in this machine's state, not the shared config, and the row
  and its Agents show **This machine only**. Ticking an Agent in the row changes every
  machine and drops this machine's own choice. The CLI equivalent is
  [`--machine-local`](/docs/reference/commands/plugin#machine-local).

In the dashboard, the **Sync** box at the top right of the Plugins page lists what
the next sync would install or remove for each Agent. Its button opens a preview;
nothing changes in an Agent until you confirm it. The plugin list appears at once,
while the **Agents** column below the box fills in as each Agent's CLI answers.
After a run, the box lists what happened: failures first, then other changes, with
Agents that ended the same way on one row. What stayed the same is folded into one
**Unchanged** line, which opens to one row per plugin, Pi packages apart. The preview
folds what it leaves alone the same way, below the changes it will make. The list shows
the installed version of every Pi package, read from the package Pi installed.

```bash
skillshare plugin disable review --target codex --no-tui
skillshare sync plugins --dry-run
skillshare sync plugins --no-tui
```

A plugin's menu has **View files**: the reviewed local copy of its source, read only,
with rendered Markdown. An imported plugin has no local copy, so it has no such entry.

**Share** in the page header, or in a plugin's menu, lists the plugins added from an
HTTPS Git source. Tick several and copy one command that adds them all in order, each
with the same source, plugin, name, ref, and entry. Every add passes `-g`, so the
plugins go to the global configuration even when the command runs inside a project.
By default the command also passes `--no-tui`, so it adds every plugin to Skillshare
without prompting; whoever runs it then ticks Agents on the Plugins page to install. Tick **Ask where to install each
one** to leave out `--no-tui`, so each add opens its Agent picker instead. Plugins from a local directory are not listed, because the path
only exists on your machine.

The same dialog lists the npm packages, after the plugins. An npm package is downloaded
when it is added, so its add names a target: `skillshare plugin add npm:<package>
--target pi -g --no-tui` installs it into Pi right away, and a package only Oh My Pi has
names `--target omp`. With **Ask where to install each one** ticked, the command leaves
out the target and asks which targets to use. Pi packages from Git or a local path are
not listed.

Plugins are separate from ordinary skills and MCP synchronization. Their bundled
components are not also copied into standalone Skillshare sources.

## Updates and recovery {#updates-and-recovery}

While the dashboard stays open, a return visit to Plugins within a day shows the
last check without asking again. Reloading the page, a plugin that could not be
checked, adding, syncing, updating or removing plugins here, or **Check updates**
checks again sooner. Older results stay visible during the new check.
Use the refresh button in **Tools** to ask the Agents again, and **Check updates**
in the header to check for updates immediately.
Plugins are checked at the same time: each row shows its result as soon as its own
check finishes, and the header shows the Agents the check asks, grey until each
answers, and counts the plugins checked so far. When the check and the **Tools** column
run together, as they do when the page opens, they share each Agent's CLI ask; Codex may be
asked separately, so the check does not wait on its plugin catalog. A plugin that cannot be checked shows **Check failed**, including
one whose Agent's CLI does not answer within 3 minutes; hover it for the reason. A row whose source has a newer version shows `old → new`, and
the header button reads **Update N**. It opens one dialog that lists every plugin
with an update, ticked by default, with the Agents it is installed on; untick a
plugin or an Agent to leave it out. **New in this version** names what an update adds
to a plugin, such as hooks. **Update N plugins** runs the picks one at a
time and shows each row as waiting, updating, updated, failed or skipped.
**Stop after this one** finishes the running plugin and leaves the rest. A failed
row names the Agents that updated and the ones that failed, with the error, and
**Retry** sends only the failed Agents. The results update the page, so there is
no need to check again. A source that changed since the check installs nothing;
check again to review the new version. An npm package in Pi is the exception: Pi
installs the version npm names latest. When a check you start finds
everything up to date, the header button reads **All up to date** for a moment
instead of opening the dialog. When the only plugins left are imports, which their own
Agent checks, it reads **No updates; imports not checked** instead; hover it for why.

Pi Roam sources are part of the same count and dialog. Each source updates as a whole, with
every plugin in it, after the other picks. A source Skillshare does not manage yet, or one
Pi Roam has to settle first, is listed under **Update inside the Agent**.

Claude can update through its native CLI. Codex adds the plugin again from the
reviewed snapshot, unless it is disabled in Codex, which adding would turn back
on; an imported Codex plugin is updated by upgrading its marketplace. Cursor and
Antigravity replace managed local copies after checking for local edits. Pi and
OpenCode update the reviewed snapshot. Oh My Pi removes its own installation and
installs the reviewed commit again, without running OMP's native upgrade. Copilot and Antigravity CLI can refresh a
reviewed source while preserving known enabled state. Muse Code installs the
refreshed snapshot again and keeps a plugin you disabled in Muse disabled; approve
its hooks and MCP servers again afterwards. Grok updates stay in
the native tool, and the dialog lists such installs apart under **Update inside
the Agent**; see the command reference for imported-package limits. A source that
no longer provides a compatible plugin is listed under **Cannot update**. An unreachable target is reported as failed with the reason, and the plugin's other Agents still update.

An npm package in Pi has no source to compare, so the check compares its
installed version with the latest version on npm. An npm package in Oh My Pi is
checked the same way, against the version Skillshare installed; its update installs
the new version like any other source.

If one target fails, the result keeps the successful outcomes. Resolve the native
client's authentication or configuration issue, then sync that target again:

```bash
skillshare sync plugins review --target claude --no-tui
```

Snapshots are owned by Skillshare. If their content has been edited externally,
Skillshare blocks replacement so you can preserve those edits first. Python
`__pycache__` folders that a plugin's scripts leave behind when they run, in a
snapshot or in the local copy Cursor and Antigravity use, are not counted as edits (in a snapshot, unless the plugin's source includes `__pycache__` itself), and an update does not keep them. Source
digests detect changes; they are not a guarantee that every native installation
or imported marketplace is reproducible across machines.

For automation, scope details and all flags, see [plugin](/docs/reference/commands/plugin).
