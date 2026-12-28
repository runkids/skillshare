---
sidebar_position: 8
description: Register several project folders under projects in the global config so one sync sends each project its own set of skills and MCP servers.
---

# Recipe: Many Projects, One Config

> Send skills and MCP servers into several project folders from the global config, with one sync.

## Scenario

Global targets such as `~/.claude/skills` are read in every project, so every project sees the same skills. If that is what you want, you do not need this recipe.

This recipe is for when projects should get **different** things:

- You have many skills installed, and a frontend project only needs `frontend-*`. Fewer skills in a session means less context spent on descriptions and fewer wrong picks.
- One project must not load an MCP server that is fine everywhere else, such as a client's repository.
- A project should hold real copies of its skills so they can be committed, without committing any Skillshare config.
- A tool you use only reads a folder inside the project.

[Project mode](/docs/how-to/recipes/skill-per-project-workflow) also gives each project its own set. It keeps a `.skillshare/config.yaml` in every project, and you sync from inside each folder. `projects` in the global config gives the same result with one sync:

| | Global targets | Registered projects | Project mode |
|---|---|---|---|
| **Who gets the skills** | Every project, the same set | The folders you list, a set each | That one project |
| **Where the setup lives** | The global config | The global config, or this machine only | The project's repo |
| **Teammates get it** | No | No | Yes, by cloning |
| **Files added to the project** | None | Only the synced skills and agents | `.skillshare/` plus the synced files |
| **Sync** | One `sync` from anywhere | One `sync` from anywhere | `sync` inside each project |

Choose project mode when the setup should travel with the repo. Choose `projects` for your own projects, for client or open-source repos where you cannot add a `.skillshare/`, and when you want one `sync` to update them all.

## Solution

### Skills and agents: `projects`

The commands below save the project under `projects` in the global `config.yaml`, so every machine that uses that file gets it. For a folder that exists on this machine only, add `--machine-local`; to make that the default, set [`projects_storage: machine-local`](/docs/reference/targets/configuration#projects-storage). Move a saved project with `skillshare project localize` or `skillshare project share`. Inspect `origin` and `originPath` with `project list --json`. See [where projects are saved](/docs/reference/commands/project#local-registrations).

```bash
skillshare project add ~/work/project01 --target claude,codex \
  --skills-mode copy --skills-include 'myskill-*' --agents --dry-run
skillshare project add ~/work/project01 --target claude,codex \
  --skills-mode copy --skills-include 'myskill-*' --agents
```

```bash
skillshare sync --dry-run   # preview
skillshare sync
```

- `targets` names the tools you use in that project. Skillshare writes to each tool's project path, here `.claude/skills` and `.agents/skills`, so there is no path to type.
- `skills` and `agents` switch that part on. Left empty, they sync everything; `include` and `exclude` narrow it down. See [Filtering skills](/docs/how-to/daily-tasks/filtering-skills).
- `copy` writes real files, so the project can commit them. Leave the default `merge` if symlinks are fine.

```bash
skillshare project list --json
skillshare project edit project01 --skills-include= --skills-include 'core-*'
skillshare project sync project01 --dry-run --json
skillshare project sync project01
```

Use [`skillshare project`](/docs/reference/commands/project) to add, edit, sync, or remove projects, or use the dashboard’s **Projects** page. See [`projects`](/docs/reference/targets/configuration#projects) for every field.

### MCP servers: `mcp.projects`

MCP servers are written into each Agent's own config file, so they are listed by project folder instead of by path:

```yaml
# ~/.config/skillshare/config.yaml
mcp:
  servers:
    context7:
      command: npx
      args: ["-y", "@upstash/context7-mcp@4.4.1"]
      targets: [opencode]
  projects:
    ~/work/project01:
      servers:
        context7:            # loaded everywhere else, off here
          disabled: true
          targets: [opencode]
```

```bash
skillshare sync mcp --dry-run   # preview every file
skillshare sync mcp
```

To define a server once and load it in chosen projects only, mark it `global: false` and list it under `use`:

```yaml
mcp:
  targets: [claude]
  servers:
    internal-docs:
      global: false          # loads in no project unless a root uses it
      url: https://docs.example.com/mcp
  projects:
    ~/work/project01:
      use: [internal-docs]
    ~/work/project02:
      use: [internal-docs]
```

Editing `internal-docs` once updates both projects on the next `skillshare sync mcp`. In the dashboard, turn it on from a project's **MCP** tab, under **Opt-in MCPs**.

See [`mcp`: manage several projects](/docs/reference/commands/mcp#manage-several-projects-from-the-global-config) for the fields and limits.

## Verification

- `skillshare sync` reports the project's targets, for example `project01@claude  1 copied`
- `~/work/project01/.claude/skills/` contains only the skills matched by `include`
- `skillshare sync mcp --dry-run` lists one line per project file
- A second `skillshare sync mcp` reports every entry as `unchanged`

## Variations

- **A folder outside the tool paths**: a target is just a name and a path, so `skillshare target add project01 ~/work/project01/some/folder` still works for a folder no tool's project path covers. When such a target does point at a tool's project path, the dashboard's **Projects** page offers to convert it.
- **Commit copies with their manifest**: in `copy` mode, commit each target’s `.skillshare-manifest.json` alongside its copies. A fresh clone can then update and prune managed copies. Different checkout times alone won’t change a Git-tracked manifest. Without it, sync treats existing folders as local. Ignore the manifest only for local copies. To keep everything sync delivers out of `git status` on your machine only, turn on [`git_exclude`](/docs/reference/commands/project#git-exclude).
- **Path overlap warning**: if a project folder is one another target already uses, `sync` prints a path overlap warning. Run `skillshare doctor` to see which targets share it.
- **Same server in several projects**: use `global: false` and `use`, as above, instead of a copy per project. See [Share a server with chosen projects](/docs/reference/commands/mcp#share-a-server-with-chosen-projects). Existing copies are not converted; move one by hand.
- **One project needs a different setting**: list the shared server under that root's `overrides`, such as Pi's `exposure: direct`, instead of a copy. The connection stays shared. See [Change a shared server in one project](/docs/reference/commands/mcp#override-a-shared-server). A server that loads in every project can take an override of Pi's exposure only; see [Change Pi's exposure of a global server in one project](/docs/reference/commands/mcp#override-a-global-server).
- **Shared projects**: teammates who clone the project do not get your global config. When the setup must travel with the repo, use [project mode](/docs/how-to/recipes/skill-per-project-workflow).

## Related

- [`target` command reference](/docs/reference/commands/target)
- [`mcp` command reference](/docs/reference/commands/mcp)
- [Sharing MCP servers](/docs/how-to/daily-tasks/sharing-mcp)
