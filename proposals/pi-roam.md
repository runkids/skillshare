# Feature Proposal: Support Pi Roam in Targets, Projects and native plugin management

**Status** — Draft for maintainer review. The examples below describe proposed behavior.
This proposal does not change the existing `pi` target.

## Problem

A developer uses Pi CLI in a terminal and Pi Roam on the same computer.
Their personal skills reach Pi CLI under `~/.pi/agent/skills/`, while Roam
reads a different directory. In a repository, both tools read `.pi/skills/`.
Selecting both tools can therefore mean two global destinations but only one
project destination.

There are two common ways to manage that repository. A developer can register
it in **Destinations → Projects** and use their global source. A team can instead
check in a repository-local Skillshare configuration and run `sync -p`.
Supporting only the global target would leave both workflows incomplete.

Plugins add a different problem. A Roam owner can install one source containing
many plugins, enable only two of them, and share the running Pi with teammates.
Removing a source to disable one plugin could disrupt everyone. Installing a Pi
CLI package would not register the corresponding Roam plugins.

## Proposed Solution

Add **Pi Roam** as an independent tool with the canonical key `pi-roam`.
Ship file delivery first. Gate native plugin management on a separate review
of the installed CLI's capabilities. Neither operation should require Radius,
a new daemon, a new package manager or a running Roam server for file sync.

### Resource and scope contract

The paths below are defaults on a typical local installation. A project path
is relative to the selected checkout. A registered project and a repo using
`-p` have different configuration owners even when they address the same files.

| Resource | Global target | Registered project | Repository mode (`-p`) |
|---|---|---|---|
| Skills | `~/.config/pi/skills/` | `.pi/skills/` from global source | `.pi/skills/` from project source |
| Instructions | `~/.config/pi/AGENTS.md` | Existing project instruction location at `AGENTS.md`, explicitly opted in | Existing instruction workflow at `AGENTS.md` where supported |
| Prompts | `~/.config/pi/prompts/` via Extras | Explicit project extra to `.pi/prompts/` | Explicit project extra to `.pi/prompts/` |
| MCP | `~/.config/pi/mcp.json` after compatibility checks | Project MCP settings for `.pi/mcp.json` after verification | Same file through project MCP support after verification |
| Agent definition files | Unsupported pending a documented loader | Unsupported | Unsupported |
| Roam plugins | Selected running Pi instance, owner only | Unavailable | Unavailable |

Skills are the only new resource enabled by selecting this tool. The other
rows describe separate opt-in resource workflows. A destination folder does
not establish support for every resource type. In particular, sharing the
skills path does not grant Roam Pi CLI's `.pi/agents` or package support.

### 1. Global targets

Register `pi-roam` in `internal/config/targets.yaml`. Load paths through the
target registry and expose them through the existing CLI and dashboard APIs.
Keep the Pi CLI defaults, aliases and `PI_CODING_AGENT_DIR` behavior unchanged.

- Detect a local Roam installation using a verified Roam-specific signal such
  as the server directory or the macOS executable inside Pi Roam.app in
  `~/Applications` or `/Applications`. A generic `~/.config/pi` directory, a
  repository's `.pi` directory or the `pi` executable alone is ambiguous.
  Offer explicit selection when discovery is inconclusive.
- Resolve user-level files on the machine running Skillshare. Verify the
  effective family directory on each supported platform, including XDG
  overrides. Do not derive the skills directory from an instance's plugin
  directory. Retain the existing custom destination path override.
- Show **Pi Roam** and its resolved path under **Destinations → Targets**.
  Support add, edit, disable, preview, sync, status, doctor and removal through
  existing target operations. Preserve naming, filtering and ownership checks.
- A local sync makes no claim that an SSH host, Radius machine or active
  session has loaded the files. A browser connected to a remote Pi does not
  turn its host into a local destination.

```bash
skillshare target add pi-roam
skillshare sync --dry-run
skillshare sync
skillshare status
```

When upgrading, leave existing custom targets untouched. If a user already
has a custom target named `pi-roam`, preserve its path and settings. Require
explicit confirmation before binding any native plugin capability. Global registration
uses the existing target-name checks. A differently named custom target can
point at the same directory. Check existing paths before adding Pi Roam.
Offering to reuse that target during registration remains a follow-up.

### 2. Destinations → Projects (registered projects)

This is a first-class entry point. A user must be able to add Roam for one
checkout without adding a global Roam target or creating a local
`.skillshare/config.yaml` in the repository.

```bash
skillshare project add ~/work/shop --name shop --target pi-roam --dry-run
skillshare project add ~/work/shop --name shop --target pi-roam
skillshare project show shop --json
skillshare project sync shop --dry-run
skillshare project sync shop
skillshare project edit shop --target pi,pi-roam --dry-run
```

Use the existing registration storage choice, including machine-local
registrations. The project reads the global source and uses its registration's
resource settings. A regular global sync includes it. A scoped project sync
does not update unrelated registrations. Preserve workspace scanning,
worktree boundaries, project locking and the managed Git exclude policy.

**Dashboard flow**

1. In **Projects → Add project**, select a folder and choose Pi Roam. Offer
   the same tool on Edit and on each checkout proposed by a workspace scan.
2. Show the resolved path before saving. With Pi and Pi Roam selected, show
   both names and one skills folder. Explain that both tools can read every
   skill delivered there, even when only one tool was selected.
3. Keep the registration's existing skills controls, filters and preview.
   Disable or explain unavailable agent delivery for Roam alone. In a mixed
   selection identify the tools that actually receive agent files.
4. Show one physical delivery and one set of counts in project details,
   sync results and errors. Keep both selected tool names on reopen and in
   `project show --json`. Do not expose an instance-wide plugin switch here.
5. Removing Roam from a mixed registration must keep the folder managed for
   Pi. Removing the final writer uses the existing detach preview, ownership
   and confirmation rules. Preserve local files and other registrations.

Use the tools returned by `internal/server/handler_projects.go`,
`ui/src/components/projects/AddProjectDialog.tsx`, `ProjectTools.tsx` and
`ProjectsPage.tsx`. Reuse `ManagedProject.ToolGroups` in
`internal/config/projects.go` for physical grouping. Its representative tool
is insufficient to infer capabilities for every member. Test round trips
through the API as well as the picker. Keep the current project API shape.

### 3. Repository-owned configuration

```bash
# In a repository where the team wants a shared Skillshare configuration
skillshare init -p --targets pi-roam
skillshare sync -p --dry-run
skillshare sync -p
```

Resolve the project's own source and filters. Do not add a global registration,
modify personal targets or require a Roam instance. Reuse the existing
configuration format and project lifecycle. A shared path by itself cannot
tell discovery which product a team uses.

Audit `GroupedProjectTargets`, `LookupProjectTarget`,
`MatchesTargetName` and the project target resolver in
`internal/config/targets.go`. The grouped picker currently chooses a
representative by name. Do not silently turn an explicit Roam-only choice into
a Pi CLI configuration. If the picker groups the two names, preserve the
selected tool identities for capability checks. Do not reinterpret existing
`pi`-only configurations or rewrite their stored spelling on read.

### Shared destinations and selection

| Selection | Expected result |
|---|---|
| Pi and Roam globally, distinct default paths | Two independent plans, filters and ownership records |
| Roam alone in a project | One skills writer and no inferred agent or plugin writer |
| Pi and Roam in the same project | One skills writer, both names visible, Pi-only resources remain Pi-only |
| Same physical path with incompatible delivery settings | Explain the conflicting settings and stop before changing that destination |
| Registered and repo-local configurations address the same checkout | Respect the selected command scope and existing ownership checks. Never merge their configurations implicitly |

For project skills use the existing shared-folder target matching rules.
A skill restricted to one member can still be read by the other program
once written. Show this in preview. Do not promise isolation through a
target filter. Where separate declarations disagree on mode, naming or
filters and cannot yield one unambiguous plan, reject the conflict before
writing. Never let target order decide which settings win.

Group before backup, copy manifest updates, pruning and reporting. Check
`diff`, `sync --dry-run`, sync, status, doctor, analysis and dashboard
previews against the same resolved plan. Count physical writes once.
Per-tool context estimates may describe the same shared skill for each
reader. Do not sum those estimates as separate files on disk.

### 4. Instructions, prompts and MCP

- Use existing instruction ownership and preview rules. Preserve unmanaged
  text and edits in a shared `AGENTS.md`. Adding a tool must not create a
  second managed block or silently enroll the repository in instruction sync.
- Document prompts as an Extras recipe. Make the source and destination
  explicit. Do not infer that Pi CLI templates and Roam prompts have identical
  syntax. Removing the skills target cannot delete an independent extra.
- Before enabling MCP, compare real Roam fixtures with the Pi adapter in
  `internal/mcp/clients.go`. Verify transport keys, environment expansion,
  enabled state, unknown fields and round trips. A matching filename alone
  is insufficient. If formats conflict, leave the file untouched and report
  which clients share it. Use existing MCP project settings and secret
  handling. Keep MCP unavailable until this compatibility gate passes.

Roam 1.12.0 rejects credential fields such as `headers` and `oauth` in
`plugins/mcp/file-config.ts`. The adapter limits output to compatible fields and refuses two writers
for the shared project file.

### 5. Native plugin management

Treat the installation source and the individual plugins as separate records.
A Git repository, npm package or local folder can supply several `plugin.json`
manifests. For example, the community collection below installs as a source,
then lets the owner enable individual plugins.

```text
Pi instance: default
Source: git:github.com/rcarmo/pi-roam-plugins
  rcarmo.themes          on
  rcarmo.powertoys       on
  rcarmo.subscriptions   off
```

This illustrates a possible state after owner selection. Never hardcode this
catalogue or assume all plugins from other sources default to off.

**Native adapter contract**

| Operation | Native interface | Required behavior |
|---|---|---|
| Discover | `pi-roam paths --json` | Resolve the requested Pi and show its scope |
| Inventory | `pi-roam plugin list --json` and `pi-roam plugin sources --json` | Join effective plugin state to its source, version and locks |
| Check for updates | `pi-roam plugin check-updates --json` | Join the dashboard update check for eligible remote sources. Keep inventory reads local. |
| Install | `pi-roam plugin install <source>` | Review origin and affected instance, preserve native confirmation |
| Enable or disable | `pi-roam plugin on` or `off` with selected names | Show dependency locks, respect native refusals, refresh state |
| Update or remove | `pi-roam plugin update <source>` or `remove <source>` | Preview all affected plugins, always identify the exact source |
| Recover | `pi-roam plugin retry <source>` where supported | Offer only after inspecting failed state and getting confirmation |

Use the native `--pi <name>` selector consistently. Initially support the
local default instance, display its name on every preview, and reject any
unsupported instance selection. Add named-instance writes only after proving
isolation. Never retry a failed named operation against the default instance.

Expose inventory and import through Skillshare's existing plugin list,
import and dashboard flows. Import records a reviewed binding without
reinstalling the source. Reuse the target-specific plugin registry and
operation log. Key a binding by target, instance and native source identity.
Keep desired plugin names separate from the source reference and observed
enabled state. Do not overload Pi CLI's npm binding or infer identity from a
display name. Version any necessary persisted changes before enabling writes.

Proposed user flow once the adapter passes its compatibility gate:

```bash
skillshare plugin list --target pi-roam --json
skillshare plugin add git:github.com/rcarmo/pi-roam-plugins --target pi-roam
```

In **Plugins**, group rows by instance and source. Show installed, enabled,
disabled, locked, unavailable and unmanaged states distinctly. Disabling one
plugin keeps its source and siblings installed. Removing a source requires
a preview listing every affected sibling, including disabled ones. A source
update must surface added or removed plugins and retain existing selections
where the native host permits. Show any difference after refreshing.

**Failure and trust boundaries**

- Installation belongs to a Roam owner. Keep built-ins and unmanaged local
  folders read-only. Surface instance-local overrides of family plugins.
  Do not overwrite `pi.json`, edit runtime stores, copy plugin trees through
  Extras, read sign-in data or invoke the Pi CLI package installer.
- Use structured arguments and validated identifiers. Do not silently add
  `--yes`, change all plugins with `--only`, or run an unscoped update.
  If a dashboard action cannot preserve native confirmation, provide the
  exact reviewed command for the owner to run instead.
- Plugin writes require a running compatible instance. Missing CLI, malformed
  JSON, offline instance, insufficient permissions or ambiguous provenance
  must yield an actionable error. Unknown state cannot authorize removal.
  File-only target operations continue independently.
- A dry run must not install, enable, fetch updates, start a server or modify
  state. Recheck the source and instance before mutation. After a partial
  failure refresh inventory and report what changed. Never remove an
  installation to simulate rollback.
- Reject project plugin requests before executing a native command. Do not
  fall back to global scope. A Roam workspace's inherited settings and roles
  are distinct from a Git checkout's Skillshare configuration.

## Alternatives Considered

- **Reuse the Pi CLI target or an account alias.** A custom path can deliver
  skills today, but the two tools have different global roots and native
  installers. An alias would make unsupported actions look available.
- **Use only custom targets and Extras.** Useful for early adopters and
  prompts. This leaves discovery, registered project selection and plugin
  provenance to the user.
- **Write Roam configuration directly.** This would couple Skillshare to
  alpha storage formats and bypass the host's dependency and owner checks.
- **Build a Roam plugin for Skillshare.** An embedded management panel could
  be considered later. It requires a separate permissions and deployment
  model and does not address users managing many tools from Skillshare.

## Scope

- [ ] Small (1–3 files, fewer than 200 lines)
- [ ] Medium (3–10 files, 200–500 lines)
- [x] Large (10+ files, 500+ lines across the proposed series)

| Delivery | Independent acceptance gate |
|---|---|
| A. Skills and destinations | Global Targets, registered Projects and repo-local mode all pass the shared-folder tests. Include CLI help, dashboard labels, icon fallback and documentation. |
| B. Companion resources | Verify instruction ownership, publish the Extras recipe and gate MCP on real fixtures. Each resource can ship independently. |
| C. Plugin inventory | Verify CLI version and JSON fixtures, instance identity, ownership and read-only dashboard states. No mutations. |
| D. Plugin lifecycle | Approve the binding format, native confirmation flow and multi-plugin impact preview before enabling writes. Named instances follow separately. |

No changes to global Git policy, existing Pi registrations, remote machine
provisioning, workspace permissions, session management or plugin authoring.
No migration on upgrade. Removing a Roam target must not uninstall plugins,
unregister a server or erase a user's Roam configuration.

### Acceptance and verification

Use disposable homes, repositories and test instances. The following are
implementation gates, not results of this proposal.

1. Start with Pi CLI alone, Roam alone, both, and neither. Verify detection,
   explicit addition, custom paths and unchanged existing Pi behavior.
   Check platform-specific paths against a pinned Roam release before
   advertising platform support.
2. Register a checkout through CLI and dashboard. Test local and shared
   registration storage, edit, reopen, project scan, sync, preview and remove.
   Verify no repository-local Skillshare configuration is created.
3. Initialize a separate checkout with `-p`. Select Roam alone and both
   tools in both orders. Verify one delivery to `.pi/skills/`, no unintended
   agents, no duplicate backup or prune and no global registration.
4. Exercise copy and merge, target selectors, inherited filters, incompatible
   plans, edited files, missing destinations and path aliases. Compare CLI
   text, JSON and dashboard counts. Repeat sync to verify idempotence.
5. Remove one member and then the final member. Verify retained ownership,
   unmanaged content, Git excludes and shared instruction text. Try stale
   edits and concurrent writers using existing project lock tests.
6. Exercise the plugin adapter with a fake CLI first. Cover multi-plugin
   sources, disabled siblings, dependency locks, duplicate IDs, cancellation,
   version drift, partial updates, unavailable instances and rejected
   `-p` operations. Assert no native writes on preview or refusal.
7. Validate a disposable real instance against the supported CLI version
   before each native capability ships. Use a local fixture with two plugins.
   Verify actual skill discovery and plugin state after refresh. Do not run
   community plugin code in CI.
8. Run targeted tests and `make check` in the devcontainer. For UI changes,
   verify picker and plugin interactions, type checking, localization and
   accessibility. Update the built-in skill and all supported documentation
   locales, build the site and run the context-router check.

## Open Questions

1. Which Roam release and operating systems can be verified for the first
   target? Default to explicit selection on unverified discovery layouts.
2. Should conflicting project filters require one shared selection in the
   editor? The proposed default is to block ambiguous writes and explain why.
3. Does the native CLI expose stable source IDs and enough confirmation
   information for dashboard writes? Keep inventory read-only until verified.
4. Should named Pi instances be selected per operation or saved as separate
   bindings? Do not duplicate machine-wide skills for each instance.

## References

- [Pi Roam overview and alpha status](https://pi.dev/roam)
- [Roam agent files, roles, workspaces and plugins](https://docs.earendil.com/pi/latest/roam)
- [Roam native CLI and instance paths](https://github.com/earendil-works/pi/blob/main/apps/roam/README.md)
- [Pi CLI configuration](https://docs.earendil.com/pi/latest/configuration) and [Pi CLI packages](https://docs.earendil.com/pi/latest/packages)
- [Community multi-plugin source](https://github.com/rcarmo/pi-roam-plugins) and [community UI design examples](https://rcarmo.github.io/pi-roam-plugins/design/)
- [Skillshare target registry](../internal/config/targets.yaml), [project grouping](../internal/config/projects.go), [project command](../website/docs/reference/commands/project.md) and [plugin management](../website/docs/reference/commands/plugin.md)
