# Skillshare for Herdr

Install the Skillshare panel from a GitHub link and manage it alongside your other
Herdr mods and launchers. The panel brings sync status, updates, and your Skillshare
library into the Herdr window.

![Skillshare panel in Herdr](skillshare-mod/preview.png)

## Install and open the panel

Use a Skillshare build with `herdr-app` plugin support, and leave Herdr open on the
same computer.

1. Open **Plugins → Add plugin** in the global Skillshare Dashboard.
2. Paste the [Skillshare mod package URL](https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod)
   and choose **Find plugins**.
3. Keep **Show the Skillshare panel in Herdr** selected and choose **Preview changes**.
   Review the layout name and apply. Skillshare adds a tab-bar button and a panel to
   the layout you are using, and the window stays on it. If Herdr was closed, only the
   files are installed; open Herdr and choose **Show panel in Herdr** from the plugin's
   menu.

From a terminal, or from an agent, preview and then apply the same installation. With
Herdr open, `add` places the panel without a flag; with Herdr closed it installs the files
and says to run it again once Herdr is open. `--no-place` installs the files only:

```bash
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g --dry-run
skillshare plugin add https://github.com/runkids/skillshare/tree/main/herdr/skillshare-mod --target herdr-app -g
```

Herdr replaces its own layouts (Herdr, Terminals and Herdr 98) on every start. On one
of them, Skillshare copies it once as `<name>-skillshare`, adds the panel to the copy
and switches to it. Later mods go into that copy too, even if you went back to the
original.

Skillshare finds the tab bar by its mod, `tabs` or `sheet-tabs`. For a layout without
exactly one of those and one workspace, use the
[manual placement recipe](skillshare-mod/RECIPE.md#add-to-the-existing-window).
The [complete layout package](skillshare/README.md) is separate and is not required.

## Manage it from Skillshare

Use **Plugins** to check for updates and apply them. The panel's own **Update panel**
button hands a panel installed this way to `skillshare plugin update skillshare -g --source-ref <tag>`.
To pause the mod, deselect **Herdr app** and sync: this uninstalls the mod and takes
its button and panel out of the layout. The window stays where it is. Select
**Herdr app** and sync again to put them back.

To remove it permanently, choose **Remove** and review the changes. Skillshare takes
out only its own nodes, so your edits and other mods stay. A copy it made of one of
Herdr's layouts is deleted, and the window switches back to the original, once no
other mod is placed in it and you have not changed it. Panels that earlier versions
placed in a separate layout copy are removed with that copy, as before; a copy you
changed is kept without the panel.

Each mod placed this way has nodes of its own, so several mods sit side by side in the
same layout, and removing one leaves the others where they are.

Other Herdr mods and launchers use the same plugin manager. Paste the mod package's
GitHub folder or `main.js` link. For a launcher, select **Herdr launcher** and enter
its executable path. See the [Herdr app plugin reference](../website/docs/reference/commands/plugin.md#herdr-app).
