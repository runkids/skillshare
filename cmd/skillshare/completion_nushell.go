package main

const nushellCompletionScript = `# skillshare Nushell completion

def "nu-complete skillshare commands" [] {
    [
        { value: "init", description: "Initialize skillshare" }
        { value: "install", description: "Install skills/agents from local path or git repo" }
        { value: "uninstall", description: "Remove skills/agents from source directory" }
        { value: "link", description: "Link a folder of your own skills into the source" }
        { value: "unlink", description: "Remove a link from the source" }
        { value: "move", description: "Move skills or folders within the source" }
        { value: "list", description: "List installed skills" }
        { value: "search", description: "Search or browse GitHub for skills" }
        { value: "sync", description: "Sync skills/agents/extras/MCP to targets" }
        { value: "plugin", description: "Manage complete native plugins" }
        { value: "mcp", description: "Manage MCP connections" }
        { value: "hooks", description: "Manage Agent hooks" }
        { value: "status", description: "Show status of all targets" }
        { value: "diff", description: "Show differences between source and targets" }
        { value: "backup", description: "Create backup of targets" }
        { value: "restore", description: "Restore target from backup" }
        { value: "collect", description: "Collect local skills/agents from targets" }
        { value: "pull", description: "Pull from git remote and sync" }
        { value: "push", description: "Commit and push source to git remote" }
        { value: "commit", description: "Create local git commit without pushing" }
        { value: "doctor", description: "Check environment and diagnose issues" }
        { value: "target", description: "Manage targets" }
        { value: "run", description: "Start the Agent of a target" }
        { value: "project", description: "Manage project folders" }
        { value: "updates", description: "Control automatic version checks" }
        { value: "upgrade", description: "Upgrade CLI and/or skillshare skill" }
        { value: "update", description: "Update skills/agents or tracked repositories" }
        { value: "check", description: "Check for available updates" }
        { value: "new", description: "Create a new skill" }
        { value: "trash", description: "Manage trashed skills/agents" }
        { value: "analyze", description: "Analyze skills/agents" }
        { value: "audit", description: "Scan skills/agents for security threats" }
        { value: "hub", description: "Manage hubs" }
        { value: "log", description: "View operation log" }
        { value: "ui", description: "Launch web dashboard" }
        { value: "tui", description: "Toggle interactive TUI mode" }
        { value: "extras", description: "Manage extra resource types" }
        { value: "enable", description: "Enable a disabled skill/agent" }
        { value: "disable", description: "Disable a skill/agent" }
        { value: "completion", description: "Generate shell completion scripts" }
        { value: "version", description: "Show version" }
        { value: "help", description: "Show help" }
    ]
}

# Update preferences
def "nu-complete skillshare updates" [] { [on off check] }
export extern "skillshare updates" [
    action?: string@"nu-complete skillshare updates"
    --json
    --help(-h)
]

# Start an Agent. No short flags here: Nushell would rewrite the Agent's own -n or -p to them.
export extern "skillshare run" [
    target?: string
    ...args: string
    --dry-run        # Show what would be started
    --json           # List targets as JSON
]

# Project command
def "nu-complete skillshare project" [] { [list show add edit sync remove localize share] }
def "nu-complete skillshare project-naming" [] { [flat standard prefixed] }
def "nu-complete skillshare project-target" [] { [adal aiderdesk amp antigravity antigravity-cli astrbot augment autohand-code bob claw claw-code claude cline codearts codebuddy codestudio codex comate commandcode continue copilot cortex crow crush cuga cursor deepagents deepseek-harness devin dexto droid firebender forgecode freebuff fx gemini gitlab-duo goose grok hermes iflow jazz jcode junie kilocode kimchi kimi kimi-code kiro kode letta lingma mcpjam minimax-code muse neovate omp ona openclaw opencode openhands pi pi-roam pochi posit-assistant purecode qoder qoder-cn qwen reasonix replit roo rovodev tabnine trae trae-cn universal verdent vibe warp windsurf witsy workbuddy xcode-claude xcode-codex xum zcode zed zencoder] }

export extern "skillshare project" [
    subcommand?: string@"nu-complete skillshare project"
    project?: string
    --target: string@"nu-complete skillshare project-target"
    --name: string
    --skills
    --no-skills
    --agents
    --no-agents
    --git-exclude
    --no-git-exclude
    --skills-mode: string@"nu-complete skillshare sync-mode"
    --agents-mode: string@"nu-complete skillshare sync-mode"
    --skills-naming: string@"nu-complete skillshare project-naming"
    --skills-include: string
    --skills-exclude: string
    --agents-include: string
    --agents-exclude: string
    --add-include: string
    --add-exclude: string
    --remove-include: string
    --remove-exclude: string
    --add-agent-include: string
    --add-agent-exclude: string
    --remove-agent-include: string
    --remove-agent-exclude: string
    --scan: path
    --machine-local
    --shared
    --force(-f)
    --sync
    --dry-run(-n)
    --yes
    --json
    --global(-g)
    --help(-h)
]
# End project command

def "nu-complete skillshare plugin" [] {
    [add discover import unimport list inspect sync check update enable disable remove prune unpack]
}

def "nu-complete skillshare mcp" [] {
    [add check edit import list remove restore serve]
}

def "nu-complete skillshare mcp-target" [] {
    [claude codex cursor vscode opencode kilocode grok antigravity amp claude-desktop cline copilot factory gemini goose hermes junie kiro lmstudio muse openclaw warp windsurf pi pi-roam omp]
}

def "nu-complete skillshare account-agent" [] {
    [claude codex opencode pi omp muse]
}

def "nu-complete skillshare hooks" [] {
    [add blocked disable edit enable external import list remove restore sync]
}

def "nu-complete skillshare plugin-target" [] {
    [claude codex cursor antigravity agy antigravity-cli copilot grok muse kimi hermes devin pi pi-roam opencode omp herdr-app]
}

def "nu-complete skillshare plugin-from" [] {
    [claude codex cursor antigravity agy antigravity-cli copilot grok muse kimi hermes devin pi opencode omp]
}

export extern "skillshare mcp" [
    command?: string@"nu-complete skillshare mcp"
    name?: string
    --tools-allow: string # Only these tools, comma-separated, * matches any characters; empty clears
    --tools-deny: string # Never these tools, comma-separated, * matches any characters; empty clears
    --pi-options: string # Other Pi built-in per-server fields as JSON
    --target: string@"nu-complete skillshare mcp-target"
    --from: string@"nu-complete skillshare mcp-target"
    --url: string
    --file: string
    --revision: string
    --sync
    --replace
    --disabled # add: turn off the server in the project
    --keep-files # remove: leave Agent entries as they are
    --dry-run(-n)
    --json
    --no-dns # Skip host lookups
    --live # check: start or call each server
    --accept-tools # check --live: accept the tools a server lists as the new baseline
    --timeout: string # check --live: per-server timeout, such as 10s
    --http: string # serve: Streamable HTTP listen address
    --tls-cert: string # serve --http: TLS certificate file
    --tls-key: string # serve --http: TLS key file
    --http-allow-insecure # serve --http: allow plain HTTP on a trusted private network
    --check # serve: list skipped skills without serving
    --no-tui
    --project(-p)
    --global(-g)
    --help(-h)
]

export extern "skillshare hooks" [
    command?: string@"nu-complete skillshare hooks"
    name?: string
    --file: string # Entry or native file
    --from: string # Import Agent
    --revision: string
    --sync
    --replace
    --keep-files # remove: leave Agent entries as they are
    --trust # sync: record Codex trust
    --yes(-y) # sync --trust: record trust without asking
    --dry-run(-n)
    --json
    --project(-p)
    --global(-g)
    --help(-h)
]

export extern "skillshare hooks external" [
    command?: string@[list add remove]
    --command: string        # Hook command pattern; * matches anything
    --file: string           # Hook file or folder name, not a path
    --dry-run(-n)            # Preview changes
    --json                   # JSON output
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

export extern "skillshare hooks blocked" [
    command?: string@[list add remove]
    --command: string        # Hook command pattern; * matches anything
    --file: string           # Hook file or folder name, not a path
    --dry-run(-n)            # Preview changes
    --json                   # JSON output
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

export extern "skillshare plugin" [
    command?: string@"nu-complete skillshare plugin"
    value?: string
    --target: string@"nu-complete skillshare plugin-target"
    --from: string@"nu-complete skillshare plugin-from"
    --plugin: string
    --name: string
    --source-ref: string
    --entry: string
    --place
    --no-place
    --revision: string
    --all(-a)
    --into: string
    --skills: string
    --exclude-skills: string
    --all-skills
    --no-skills
    --mcp: string
    --exclude-mcp: string
    --all-mcp
    --no-mcp
    --force(-f)
    --accept-audit
    --yes(-y)
    --skip-audit
    --share
    --accept-native
    --machine-local
    --audit-threshold: string
    --dry-run(-n)
    --json
    --no-tui
    --global(-g)
    --project(-p)
    --help(-h)
]

def "nu-complete skillshare target" [] {
    [
        { value: "add", description: "Add a target" }
        { value: "remove", description: "Unlink target and restore skills" }
        { value: "list", description: "List all targets" }
    ]
}

def "nu-complete skillshare trash" [] {
    [
        { value: "list", description: "List trashed items" }
        { value: "restore", description: "Restore from trash" }
        { value: "delete", description: "Delete permanently" }
        { value: "empty", description: "Clear all trash" }
        { value: "skills", description: "Trashed skills (default)" }
        { value: "agents", description: "Trashed agents" }
    ]
}

def "nu-complete skillshare hub" [] {
    [
        { value: "add", description: "Add hub" }
        { value: "list", description: "List hubs" }
        { value: "remove", description: "Remove hub" }
        { value: "default", description: "Set default hub" }
        { value: "index", description: "Create skill index" }
    ]
}

def "nu-complete skillshare extras" [] {
    [
        { value: "init", description: "Create extra resource type" }
        { value: "list", description: "List extras with sync status" }
        { value: "remove", description: "Remove extra resource type" }
        { value: "collect", description: "Collect local files into extras" }
        { value: "source", description: "Show/set extras source" }
        { value: "memory", description: "Manage shared Markdown notes" }
    ]
}

def "nu-complete skillshare audit" [] {
    [
        { value: "rules", description: "Manage security rules" }
        { value: "agents", description: "Audit agents" }
    ]
}

def "nu-complete skillshare backup" [] {
    [
        { value: "files", description: "Versions of single files skillshare rewrote" }
        { value: "agents", description: "Back up agents" }
    ]
}

def "nu-complete skillshare completion" [] {
    [
        { value: "bash", description: "Generate bash completions" }
        { value: "zsh", description: "Generate zsh completions" }
        { value: "fish", description: "Generate fish completions" }
        { value: "powershell", description: "Generate PowerShell completions" }
        { value: "nushell", description: "Generate Nushell completions" }
    ]
}

def "nu-complete skillshare tui" [] {
    [
        { value: "on", description: "Enable TUI mode" }
        { value: "off", description: "Disable TUI mode" }
    ]
}

def "nu-complete skillshare backup-files" [] {
    [
        { value: "list", description: "List files with saved versions" }
        { value: "show", description: "Show versions of one file" }
        { value: "restore", description: "Restore a saved version" }
        { value: "cleanup", description: "Preview file history cleanup" }
        { value: "delete", description: "Preview deleting one version" }
        { value: "purge", description: "Preview deleting a file history" }
        { value: "retention", description: "View or set local file limits" }
    ]
}

def "nu-complete skillshare audit-rules" [] {
    [
        { value: "disable", description: "Disable a rule" }
        { value: "enable", description: "Enable a rule" }
        { value: "severity", description: "Override rule severity" }
        { value: "reset", description: "Reset rule overrides" }
        { value: "init", description: "Create rules file" }
        { value: "builtin", description: "Turn built-in rules on or off" }
    ]
}

def "nu-complete skillshare ui" [] {
    [
        { value: "start", description: "Start a background UI server" }
        { value: "stop", description: "Stop a background UI server" }
    ]
}

def "nu-complete skillshare sync-scope" [] {
    ["agents" "extras" "mcp" "hooks" "plugins"]
}

def "nu-complete skillshare kind" [] {
    ["agents"]
}

def "nu-complete skillshare kind-flag" [] {
    ["skill" "agent"]
}

def "nu-complete skillshare new-pattern" [] {
    ["tool-wrapper" "generator" "reviewer" "inversion" "pipeline" "none"]
}

def "nu-complete skillshare sync-mode" [] {
    ["merge" "copy" "symlink"]
}

def "nu-complete skillshare audit-threshold" [] {
    ["low" "medium" "high" "critical"]
}

def "nu-complete skillshare audit-min-severity" [] {
    ["critical" "high" "medium" "low" "info"]
}

def "nu-complete skillshare audit-format" [] {
    ["text" "json" "sarif" "markdown"]
}

def "nu-complete skillshare audit-profile" [] {
    ["default" "strict" "permissive"]
}

def "nu-complete skillshare list-type" [] {
    ["tracked" "local" "github"]
}

def "nu-complete skillshare list-sort" [] {
    ["name" "newest" "oldest"]
}

def "nu-complete skillshare list-status" [] {
    ["all" "enabled" "disabled"]
}

# Main command
export extern "skillshare" [
    command?: string@"nu-complete skillshare commands"
    --project(-p)    # Use project-level config
    --global(-g)     # Use global config
    --help(-h)       # Show help
]

# Init
export extern "skillshare init" [
    --source(-s): path       # Set source directory
    --remote: string         # Set git remote
    --copy-from(-c): string  # Copy skills from CLI directory
    --no-copy                # Skip copying skills from tools
    --targets(-t): string    # Comma-separated target names
    --all-targets            # Add all detected targets
    --no-targets             # Skip target setup
    --mode(-m): string@"nu-complete skillshare sync-mode"
    --git                    # Initialize git
    --no-git                 # Skip git initialization
    --skill                  # Install built-in skillshare skill
    --no-skill               # Skip built-in skill installation
    --discover(-d)           # Detect new AI CLI agents
    --select: string         # Select specific agents
    --subdir: string         # Use subdirectory as source
    --git-root: string       # Git repository scope (skills, agents, extras, root)
    --visible                # Project: create visible skillshare/ directory
    --config: string         # Project: "local" gitignores config.yaml
    --dry-run(-n)            # Preview without changes
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Install
export extern "skillshare install" [
    source?: string          # Source path or git repo
    --name: string           # Custom skill name
    --force(-f)              # Overwrite existing
    --update(-u)             # Update if exists
    --dry-run(-n)            # Preview changes
    --frozen                 # Fail unless skills match the lockfile
    --from-command: string   # Install the skills a CLI ships by running its command
    --skip-audit             # Skip security audit
    --audit-verbose          # Verbose audit output
    --audit-threshold: string@"nu-complete skillshare audit-threshold"
    --threshold(-T): string@"nu-complete skillshare audit-threshold"
    --branch(-b): string     # Checkout specific branch
    --track(-t)              # Track the repository
    --kind: string           # Filter by kind (skill or agent)
    --agent(-a): string      # Install specific agents
    --skill(-s): string      # Install specific skills
    --exclude: string        # Exclude items
    --into: string           # Custom destination path
    --all                    # Install all items
    --yes(-y)                # Skip confirmation
    --json                   # JSON output
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Uninstall
export extern "skillshare uninstall" [
    scope?: string@"nu-complete skillshare kind" # agents or a skill name
    ...names: string         # Skill names to remove
    --all                    # Remove all enabled skills
    --force(-f)              # Skip confirmation
    --dry-run(-n)            # Preview changes
    --json                   # JSON output
    --group(-G): string      # Uninstall by group
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Link
export extern "skillshare link" [
    path: path               # Folder to link into the source
    --name: string           # Link name in the source
    --enable                 # Set follow_source_links: true
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Unlink
export extern "skillshare unlink" [
    name: string             # Link name in the source
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Move
export extern "skillshare move" [
    ...names: string         # Skills or folders, then the destination folder
    --dry-run(-n)            # Preview changes
    --force(-f)              # Accept a target name collision
    --json                   # JSON output
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# List
export extern "skillshare list" [
    scope?: string@"nu-complete skillshare kind"
    --verbose(-v)            # Show detailed information
    --json(-j)               # JSON output
    --no-tui                 # Skip interactive TUI
    --type(-t): string@"nu-complete skillshare list-type"
    --status: string@"nu-complete skillshare list-status"
    --sort(-s): string@"nu-complete skillshare list-sort"
    --all                    # List skills + agents
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Sync
export extern "skillshare sync" [
    scope?: string@"nu-complete skillshare sync-scope"
    --all                    # Sync skills + agents + extras
    --plugins                # With --all, also sync plugins
    --dry-run(-n)            # Preview changes
    --force(-f)              # Force sync
    --json                   # JSON output
    --quiet(-q)              # Suppress token summary
    --replace-entry: string  # mcp: back up and overwrite an unmanaged Agent entry (target:server)
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Status
export extern "skillshare status" [
    --json                   # JSON output
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Diff
export extern "skillshare diff" [
    target?: string@"nu-complete skillshare kind" # agents or a target name
    --no-tui                 # Skip interactive TUI
    --patch                  # Show unified diff patch
    --stat                   # Show statistics
    --json                   # JSON output
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Backup
export extern "skillshare backup" [
    subcommand?: string@"nu-complete skillshare backup"
    --list(-l)               # List existing backups
    --cleanup(-c)            # Remove old backups and abandoned incomplete directories
    --delete: string         # Delete one backup (timestamp)
    --all                    # Back up skills + agents
    --dry-run(-n)            # Preview changes
    --target(-t): string     # Backup specific target
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Backup files
export extern "skillshare backup files" [
    command?: string@"nu-complete skillshare backup-files"
    path?: string
    id?: string
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

export extern "skillshare backup files retention" [
    --keep: int
    --days: int
    --max-mb: int
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

export extern "skillshare backup files cleanup" [
    --missing
    --confirm: string
    --dry-run(-n)            # Preview changes
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

export extern "skillshare backup files delete" [
    path: string
    id: string
    --confirm: string
    --dry-run(-n)            # Preview changes
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

export extern "skillshare backup files purge" [
    path: string
    --confirm: string
    --dry-run(-n)            # Preview changes
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

export extern "skillshare backup files restore" [
    path: string
    id: string
    --unlink
    --dry-run(-n)            # Preview changes
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Restore
export extern "skillshare restore" [
    target?: string@"nu-complete skillshare kind" # agents or a target name
    --from(-f): string       # Restore from timestamp
    --force                  # Overwrite non-empty target directory
    --yes(-y)                # Restore a backup of another folder without asking
    --all                    # Restore skills + agents
    --dry-run(-n)            # Preview changes
    --no-tui                 # Skip interactive TUI
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Collect
export extern "skillshare collect" [
    scope?: string@"nu-complete skillshare kind" # agents or target name
    --all(-a)                # Collect from all targets
    --dry-run(-n)            # Preview changes
    --force(-f)              # Overwrite existing
    --json                   # JSON output
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Pull
export extern "skillshare pull" [
    --dry-run(-n)            # Preview changes
    --force(-f)              # Force pull
    --help(-h)               # Show help
]

# Push
export extern "skillshare push" [
    --dry-run(-n)            # Preview changes
    --pull                   # Merge remote changes before pushing, then sync
    --message(-m): string    # Commit message
    --help(-h)               # Show help
]

# Commit
export extern "skillshare commit" [
    --dry-run(-n)            # Preview changes
    --message(-m): string    # Commit message
    --help(-h)               # Show help
]

# Doctor
export extern "skillshare doctor" [
    --json                   # JSON output
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Target
export extern "skillshare target" [
    subcommand?: string@"nu-complete skillshare target"
    --json                   # JSON output
    --no-tui                 # Skip interactive TUI
    --mode(-m): string@"nu-complete skillshare sync-mode"
    --agent-mode: string@"nu-complete skillshare sync-mode"
    --target-naming: string  # Set naming (flat, standard, or prefixed)
    --add-include: string    # Add include filter
    --add-exclude: string    # Add exclude filter
    --remove-include: string # Remove include filter
    --remove-exclude: string # Remove exclude filter
    --add-agent-include: string    # Add agent include filter
    --add-agent-exclude: string    # Add agent exclude filter
    --remove-agent-include: string # Remove agent include filter
    --remove-agent-exclude: string # Remove agent exclude filter
    --agent: string@"nu-complete skillshare account-agent" # With add: the Agent this is another account of
    --config-dir: string     # With add: that account's config directory
    --cli: string            # With add: the executable for its plugin commands and skillshare run
    --data-dir: path         # With add: the folder a Muse account reads as $XDG_DATA_HOME/muse
    --skills: string         # Sync skills to this target (true or false)
    --no-skills              # With add: do not sync skills to the new target
    --all(-a)                # With remove: remove all targets
    --force(-f)              # With remove: remove even when the source folder is not available or empty
    --dry-run(-n)            # With --skills=false: preview removed links
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Upgrade
export extern "skillshare upgrade" [
    --dry-run(-n)            # Preview changes
    --force(-f)              # Force upgrade
    --skill                  # Install built-in skill
    --cli                    # Upgrade CLI
    --help(-h)               # Show help
]

# Update
export extern "skillshare update" [
    name?: string@"nu-complete skillshare kind" # agents or a skill/agent name
    --all(-a)                # Update all
    --dry-run(-n)            # Preview changes
    --force(-f)              # Force update
    --merge                  # Merge upstream changes into local edits
    --skip-audit             # Skip security audit
    --audit-threshold: string@"nu-complete skillshare audit-threshold"
    --threshold(-T): string@"nu-complete skillshare audit-threshold"
    --diff                   # Show changes
    --audit-verbose          # Verbose audit output
    --prune                  # Prune items
    --discover               # Also install skills added upstream
    --json                   # JSON output
    --group(-G): string      # Update by group
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Check
export extern "skillshare check" [
    scope?: string@"nu-complete skillshare kind"
    --json                   # JSON output
    --diff                   # Show changes since install
    --exit-code              # Exit 1 when anything is not up to date
    --all                    # Check skills and agents
    --group(-G): string      # Check by group
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# New
export extern "skillshare new" [
    name?: string            # Skill name
    --pattern(-P): string@"nu-complete skillshare new-pattern"
    --dry-run(-n)            # Preview changes
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Search
export extern "skillshare search" [
    query?: string           # Search query
    --json                   # JSON output
    --list(-l)               # List results only
    --hub                    # Search a hub index (URL optional)
    --limit(-n): int         # Maximum results
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Trash
export extern "skillshare trash" [
    subcommand?: string@"nu-complete skillshare trash"
    name?: string            # Skill name
    --all                    # Include skills + agents
    --force(-f)              # Empty without asking
    --no-tui                 # Skip interactive TUI
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Audit
export extern "skillshare audit" [
    --min-severity: string@"nu-complete skillshare audit-min-severity" # Display minimum severity
    subcommand?: string@"nu-complete skillshare audit"
    --init-rules             # Initialize audit rules
    --json                   # JSON output
    --format: string@"nu-complete skillshare audit-format"
    --quiet(-q)              # Suppress output
    --yes(-y)                # Skip confirmation
    --no-tui                 # Skip interactive TUI
    --respect-accepted       # Do not fail on findings accepted earlier
    --threshold(-T): string@"nu-complete skillshare audit-threshold"
    --group(-G): string      # Filter by group
    --profile: string@"nu-complete skillshare audit-profile"
    --dedupe: string         # Deduplication mode (legacy, global)
    --analyzer: string       # Enable analyzer
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Audit rules
export extern "skillshare audit rules" [
    command?: string@"nu-complete skillshare audit-rules"
    id?: string
    level?: string
    --pattern: string        # Filter by pattern name
    --severity: string       # Filter by minimum severity
    --disabled               # Only show disabled rules
    --format: string         # Output format (json)
    --no-tui                 # Skip interactive TUI
    --yes(-y)                # Turn off built-in rules without asking
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Hub
export extern "skillshare hub" [
    subcommand?: string@"nu-complete skillshare hub"
    name?: string
    --source(-s): path       # Source directory (hub index)
    --output(-o): path       # Output path (hub index)
    --full                   # Full index (hub index)
    --audit                  # Include audit risk scores (hub index)
    --label(-l): string      # Label for the hub (hub add)
    --reset                  # Clear default hub (hub default)
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Log
export extern "skillshare log" [
    --audit(-a)              # Show audit logs
    --clear(-c)              # Clear logs
    --json                   # JSON output
    --no-tui                 # Skip interactive TUI
    --stats                  # Show statistics
    --cmd: string            # Filter by command
    --status: string         # Filter by status (ok, error)
    --since: string          # Filter by date
    --tail(-t): int          # Show last N entries
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# UI
export extern "skillshare ui" [
    subcommand?: string@"nu-complete skillshare ui"
    --port: int              # Set port
    --host: string           # Set host
    --base-path(-b): string  # Base path prefix for reverse proxy
    --trusted-origin: string # Also answer at this origin
    --no-open                # Do not open browser
    --clear-cache            # Clear cached UI assets
    --app                    # Open as app window (start only)
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# TUI
export extern "skillshare tui" [
    state?: string@"nu-complete skillshare tui"
    --help(-h)               # Show help
]

# Extras
export extern "skillshare extras" [
    subcommand?: string@"nu-complete skillshare extras"
    name?: string
    --mode: string           # Sync mode (merge, copy, symlink, import, prepend, append)
    --target: string         # Target directory
    --source: string         # init: custom source directory
    --file: string           # init: single-file extra
    --as: string             # Target filename
    --flatten                # Flatten subdirectory files
    --no-flatten             # Disable flatten
    --include: string        # init: sync only matching files
    --exclude: string        # init: skip matching files
    --add-include: string    # Add an include pattern
    --add-exclude: string    # Add an exclude pattern
    --remove-include: string # Remove an include pattern
    --remove-exclude: string # Remove an exclude pattern
    --add-target: string     # Add a target
    --remove-target: string  # Detach a target
    --prune                  # remove or --remove-target: also remove the synced files
    --from: string           # collect: target directory
    --dry-run                # collect: preview changes
    --force(-f)              # Overwrite existing
    --json                   # list: JSON output
    --no-tui                 # Skip interactive TUI
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

export extern "skillshare extras memory" [
    command?: string@[init list show write delete instructions recall doctor brief handoff resume archive restore recap]
    argument?: string        # Relative Markdown path, search query or handoff ID
    --from: string           # Input file or - for stdin
    --version: string        # Last read hash for updates
    --search: string         # list: search names and content
    --update-mode: string    # instructions: passive or active
    --limit: int             # recall: maximum hits
    --include-superseded     # recall: include old decisions
    --include-archived       # recall: include archived notes
    --related                # recall and brief: follow links and backlinks
    --compact                # brief: only selected sections in JSON
    --include-skipped        # recall: include indexes, logs, drafts and deprecated notes
    --log                    # init: record note changes in log.md
    --lines: string          # show/write: inclusive lines A:B
    --suggest                # doctor: suggest notes to compare or review
    --preview                # write: check a draft without saving
    --reason: string         # archive: why the note no longer applies
    --days: int              # recap: days to look back
    --query: string          # brief: search terms
    --budget: int            # brief: character budget
    --handoffs               # brief: include local handoffs
    --apply                  # handoff: apply creation or deletion
    --completed              # handoff: list completed snapshots
    --delete                 # handoff: delete a completed snapshot
    --claim: string          # resume: claim task for owner
    --complete               # resume: complete task
    --json                   # JSON output
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Enable
export extern "skillshare enable" [
    name: string             # Skill/agent name or pattern
    --kind: string@"nu-complete skillshare kind-flag"
    --dry-run(-n)            # Preview changes
    --json                   # JSON output
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Disable
export extern "skillshare disable" [
    name: string             # Skill/agent name or pattern
    --kind: string@"nu-complete skillshare kind-flag"
    --dry-run(-n)            # Preview changes
    --json                   # JSON output
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Analyze
export extern "skillshare analyze" [
    --verbose(-v)            # Show detailed information
    --filter: string         # Filter skills by name or path
    --fail-on: string        # Exit 1 on lint issues at or above a severity (error, warning)
    --no-tui                 # Skip interactive TUI
    --json                   # JSON output
    --project(-p)            # Use project-level config
    --global(-g)             # Use global config
    --help(-h)               # Show help
]

# Completion
export extern "skillshare completion" [
    shell?: string@"nu-complete skillshare completion"
    --install                # Install completion script
    --help(-h)               # Show help
]

# Version
export extern "skillshare version" []

# Help
export extern "skillshare help" []
`
