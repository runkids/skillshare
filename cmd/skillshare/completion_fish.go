package main

const fishCompletionScript = `# skillshare fish completion

# Disable file completions by default
complete -c skillshare -f

# Helper: no subcommand yet
function __fish_skillshare_no_subcommand
    set -l cmd (commandline -opc)
    test (count $cmd) -eq 1
end

# Helper: current subcommand matches
function __fish_skillshare_using_command
    set -l cmd (commandline -opc)
    test (count $cmd) -gt 1; and test "$cmd[2]" = "$argv[1]"
end

# Helper: subcommand at position 3 matches
function __fish_skillshare_using_subcommand
    set -l cmd (commandline -opc)
    test (count $cmd) -gt 2; and test "$cmd[2]" = "$argv[1]"; and test "$cmd[3]" = "$argv[2]"
end

# Project command
complete -c skillshare -n __fish_skillshare_no_subcommand -a project -d 'Manage project folders'
complete -c skillshare -n '__fish_skillshare_using_command project' -a 'list show add edit sync remove localize share'
complete -c skillshare -n '__fish_skillshare_using_command project' -l target -r -a 'adal aiderdesk amp antigravity antigravity-cli astrbot augment autohand-code bob claw claw-code claude cline codearts codebuddy codestudio codex comate commandcode continue copilot cortex crow crush cuga cursor deepagents deepseek-harness devin dexto droid firebender forgecode freebuff fx gemini gitlab-duo goose grok hermes iflow jazz jcode junie kilocode kimchi kimi kimi-code kiro kode letta lingma mcpjam minimax-code muse neovate omp ona openclaw opencode openhands pi pi-roam pochi posit-assistant purecode qoder qoder-cn qwen reasonix replit roo rovodev tabnine trae trae-cn universal verdent vibe warp windsurf witsy workbuddy xcode-claude xcode-codex xum zcode zed zencoder'
complete -c skillshare -n '__fish_skillshare_using_command project' -l name -r
complete -c skillshare -n '__fish_skillshare_using_command project' -l skills
complete -c skillshare -n '__fish_skillshare_using_command project' -l no-skills
complete -c skillshare -n '__fish_skillshare_using_command project' -l agents
complete -c skillshare -n '__fish_skillshare_using_command project' -l no-agents
complete -c skillshare -n '__fish_skillshare_using_command project' -l git-exclude
complete -c skillshare -n '__fish_skillshare_using_command project' -l no-git-exclude
complete -c skillshare -n '__fish_skillshare_using_command project' -l skills-mode -r -a 'merge symlink copy'
complete -c skillshare -n '__fish_skillshare_using_command project' -l agents-mode -r -a 'merge symlink copy'
complete -c skillshare -n '__fish_skillshare_using_command project' -l skills-naming -r -a 'flat standard prefixed'
complete -c skillshare -n '__fish_skillshare_using_command project' -l skills-include -r
complete -c skillshare -n '__fish_skillshare_using_command project' -l skills-exclude -r
complete -c skillshare -n '__fish_skillshare_using_command project' -l scan -x -a '(__fish_complete_directories)' -d 'Also add Git checkouts below this folder'
complete -c skillshare -n '__fish_skillshare_using_command project' -l machine-local -d 'Save a new project on this machine only'
complete -c skillshare -n '__fish_skillshare_using_command project' -l shared -d 'Save in config.yaml, or also remove its copy'
complete -c skillshare -n '__fish_skillshare_using_command project' -l force -s f -d 'Edit, remove: also remove links whose source is not available or empty'
complete -c skillshare -n '__fish_skillshare_using_command project' -l agents-include -r
complete -c skillshare -n '__fish_skillshare_using_command project' -l agents-exclude -r
complete -c skillshare -n '__fish_skillshare_using_command project' -l add-include -r -d 'Edit: add a skills include filter'
complete -c skillshare -n '__fish_skillshare_using_command project' -l add-exclude -r -d 'Edit: add a skills exclude filter'
complete -c skillshare -n '__fish_skillshare_using_command project' -l remove-include -r -d 'Edit: remove a skills include filter'
complete -c skillshare -n '__fish_skillshare_using_command project' -l remove-exclude -r -d 'Edit: remove a skills exclude filter'
complete -c skillshare -n '__fish_skillshare_using_command project' -l add-agent-include -r -d 'Edit: add an agents include filter'
complete -c skillshare -n '__fish_skillshare_using_command project' -l add-agent-exclude -r -d 'Edit: add an agents exclude filter'
complete -c skillshare -n '__fish_skillshare_using_command project' -l remove-agent-include -r -d 'Edit: remove an agents include filter'
complete -c skillshare -n '__fish_skillshare_using_command project' -l remove-agent-exclude -r -d 'Edit: remove an agents exclude filter'
complete -c skillshare -n '__fish_skillshare_using_command project' -l sync
complete -c skillshare -n '__fish_skillshare_using_command project' -l dry-run -s n
complete -c skillshare -n '__fish_skillshare_using_command project' -l yes
complete -c skillshare -n '__fish_skillshare_using_command project' -l json
complete -c skillshare -n '__fish_skillshare_using_command project' -l help -s h
complete -c skillshare -n '__fish_skillshare_using_command project' -l global -s g
# End project command

# Commands
complete -c skillshare -n __fish_skillshare_no_subcommand -a run -d 'Start the Agent of a target'
complete -c skillshare -n '__fish_skillshare_using_command run; and test (count (commandline -opc)) -eq 2' -l dry-run -s n -d 'Show what would be started'
complete -c skillshare -n '__fish_skillshare_using_command run; and test (count (commandline -opc)) -eq 2' -l json -d 'List targets as JSON'
complete -c skillshare -n '__fish_skillshare_using_command run; and test (count (commandline -opc)) -eq 2' -l help -s h -d 'Show help'
complete -c skillshare -n __fish_skillshare_no_subcommand -a updates -d 'Control automatic version checks'
complete -c skillshare -n '__fish_skillshare_using_command updates' -a 'on off check'
complete -c skillshare -n '__fish_skillshare_using_command updates' -l json
complete -c skillshare -n '__fish_skillshare_using_command updates' -l help -s h
complete -c skillshare -n __fish_skillshare_no_subcommand -a init -d 'Initialize skillshare'
complete -c skillshare -n __fish_skillshare_no_subcommand -a install -d 'Install skills/agents from local path or git repo'
complete -c skillshare -n __fish_skillshare_no_subcommand -a uninstall -d 'Remove skills/agents from source directory'
complete -c skillshare -n __fish_skillshare_no_subcommand -a link -d 'Link a folder of your own skills into the source'
complete -c skillshare -n __fish_skillshare_no_subcommand -a unlink -d 'Remove a link from the source'
complete -c skillshare -n __fish_skillshare_no_subcommand -a move -d 'Move skills or folders within the source'
complete -c skillshare -n __fish_skillshare_no_subcommand -a list -d 'List installed skills'
complete -c skillshare -n __fish_skillshare_no_subcommand -a search -d 'Search or browse GitHub for skills'
complete -c skillshare -n __fish_skillshare_no_subcommand -a sync -d 'Sync skills/agents/extras/MCP to targets'
complete -c skillshare -n __fish_skillshare_no_subcommand -a plugin -d 'Manage complete native plugins'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -a 'add discover import unimport list inspect sync check update enable disable remove prune unpack'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l target -r -a 'claude codex cursor antigravity agy antigravity-cli copilot grok muse kimi hermes devin pi pi-roam opencode omp herdr-app' -d 'Plugin target'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l from -r -a 'claude codex cursor antigravity agy antigravity-cli copilot grok muse kimi hermes devin pi opencode omp' -d 'Plugin target'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l plugin -r
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l name -r
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l source-ref -r
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l entry -r
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l place -d 'Require adding the Herdr mod panel to the current layout'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l no-place -d 'Install a Herdr mod without changing the layout'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l revision -r
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l all -s a -d 'Update all managed plugins (update only)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l into -r -d 'Subdirectory under skills source (unpack)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l skills -r -d 'Skills include list (unpack)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l exclude-skills -r -d 'Skills exclude list (unpack)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l all-skills -d 'Keep all skills (unpack)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l no-skills -d 'Keep no skills (unpack)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l mcp -r -d 'MCP servers include list (unpack)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l exclude-mcp -r -d 'MCP servers exclude list (unpack)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l all-mcp -d 'Keep all portable MCP servers (unpack)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l no-mcp -d 'Keep no MCP servers (unpack)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l force -s f -d 'Overwrite collisions or local edits'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l accept-audit -d 'Accept audit findings (unpack, update)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l yes -s y -d 'Confirm MCP servers that are added or changed (unpack, update)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l skip-audit -d 'Skip security audit'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l share -d 'Share the native ID in config (import)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l accept-native -d 'Install declared native IDs (sync, update)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l machine-local -d 'Save the selection on this machine only (enable, disable)'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l audit-threshold -r -d 'Override audit block threshold'
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l dry-run -s n
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l json
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l no-tui
complete -c skillshare -n '__fish_skillshare_using_command plugin' -l help -s h
complete -c skillshare -n __fish_skillshare_no_subcommand -a mcp -d 'Manage MCP connections'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l tools-allow -r -d 'Only these tools, comma-separated; empty clears'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l tools-deny -r -d 'Never these tools, comma-separated; empty clears'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l pi-options -r -d 'Other Pi built-in per-server fields as JSON'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l no-dns -d 'Skip host lookups'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l live -d 'check: start or call each server'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l accept-tools -d 'check --live: accept the tools a server lists as the new baseline'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l timeout -r -d 'check --live: per-server timeout'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l http -r -d 'serve: Streamable HTTP listen address'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l tls-cert -r -F -d 'serve --http: TLS certificate file'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l tls-key -r -F -d 'serve --http: TLS key file'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l http-allow-insecure -d 'serve --http: allow plain HTTP on a trusted private network'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l check -d 'serve: list skipped skills without serving'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l url -r -d 'MCP endpoint'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l target -r -a 'claude codex cursor vscode opencode kilocode grok antigravity amp claude-desktop cline copilot factory gemini goose hermes junie kiro lmstudio muse openclaw warp windsurf pi pi-roam omp' -d 'Receiving client'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l from -r -a 'claude codex cursor vscode opencode kilocode grok antigravity amp claude-desktop cline copilot factory gemini goose hermes junie kiro lmstudio muse openclaw warp windsurf pi pi-roam omp' -d 'Import client'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l file -r -F -d 'Import file'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l sync -d 'Sync after saving'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l replace -d 'Replace an existing entry'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l disabled -d 'add: turn off the server in the project'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l keep-files -d 'remove: leave Agent entries as they are'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l revision -r -d 'Preview revision'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l no-tui -d 'Disable interactive menus'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -l help -s h -d 'Show help'
complete -c skillshare -n '__fish_skillshare_using_command mcp' -a 'add check edit import list remove restore serve'
complete -c skillshare -n __fish_skillshare_no_subcommand -a hooks -d 'Manage Agent hooks'
complete -c skillshare -n '__fish_skillshare_using_command hooks; and not __fish_seen_subcommand_from external blocked' -a 'add blocked disable edit enable external import list remove restore sync'
complete -c skillshare -n '__fish_skillshare_using_command hooks; and not __fish_seen_subcommand_from external blocked' -l file -r -F -d 'Entry or native file'
complete -c skillshare -n '__fish_skillshare_using_command hooks; and not __fish_seen_subcommand_from external blocked' -l from -r -d 'Import Agent'
complete -c skillshare -n '__fish_skillshare_using_command hooks; and not __fish_seen_subcommand_from external blocked' -l sync -d 'Sync after saving'
complete -c skillshare -n '__fish_skillshare_using_command hooks; and not __fish_seen_subcommand_from external blocked' -l replace -d 'Replace an existing entry'
complete -c skillshare -n '__fish_skillshare_using_command hooks; and not __fish_seen_subcommand_from external blocked' -l keep-files -d 'remove: leave Agent entries as they are'
complete -c skillshare -n '__fish_skillshare_using_command hooks; and not __fish_seen_subcommand_from external blocked' -l trust -d 'sync: record Codex trust'
complete -c skillshare -n '__fish_skillshare_using_command hooks; and not __fish_seen_subcommand_from external blocked' -s y -l yes -d 'sync --trust: record trust without asking'
complete -c skillshare -n '__fish_skillshare_using_command hooks; and not __fish_seen_subcommand_from external blocked' -l revision -r -d 'Preview revision'
complete -c skillshare -n '__fish_skillshare_using_command hooks; and not __fish_seen_subcommand_from external blocked' -s n -l dry-run -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command hooks; and not __fish_seen_subcommand_from external blocked' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_subcommand hooks external; and not __fish_seen_subcommand_from list add remove' -a 'list add remove'
complete -c skillshare -n '__fish_skillshare_using_subcommand hooks external' -l command -r -d 'Hook command pattern; * matches anything'
complete -c skillshare -n '__fish_skillshare_using_subcommand hooks external' -l file -r -d 'Hook file or folder name, not a path'
complete -c skillshare -n '__fish_skillshare_using_subcommand hooks external' -s n -l dry-run -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_subcommand hooks external' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_subcommand hooks blocked; and not __fish_seen_subcommand_from list add remove' -a 'list add remove'
complete -c skillshare -n '__fish_skillshare_using_subcommand hooks blocked' -l command -r -d 'Hook command pattern; * matches anything'
complete -c skillshare -n '__fish_skillshare_using_subcommand hooks blocked' -l file -r -d 'Hook file or folder name, not a path'
complete -c skillshare -n '__fish_skillshare_using_subcommand hooks blocked' -s n -l dry-run -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_subcommand hooks blocked' -l json -d 'JSON output'
complete -c skillshare -n __fish_skillshare_no_subcommand -a status -d 'Show status of all targets'
complete -c skillshare -n __fish_skillshare_no_subcommand -a diff -d 'Show differences between source and targets'
complete -c skillshare -n __fish_skillshare_no_subcommand -a backup -d 'Create backup of targets'
complete -c skillshare -n __fish_skillshare_no_subcommand -a restore -d 'Restore target from backup'
complete -c skillshare -n __fish_skillshare_no_subcommand -a collect -d 'Collect local skills/agents from targets'
complete -c skillshare -n __fish_skillshare_no_subcommand -a pull -d 'Pull from git remote and sync'
complete -c skillshare -n __fish_skillshare_no_subcommand -a push -d 'Commit and push source to git remote'
complete -c skillshare -n __fish_skillshare_no_subcommand -a commit -d 'Create local git commit without pushing'
complete -c skillshare -n __fish_skillshare_no_subcommand -a doctor -d 'Check environment and diagnose issues'
complete -c skillshare -n __fish_skillshare_no_subcommand -a target -d 'Manage targets'
complete -c skillshare -n __fish_skillshare_no_subcommand -a upgrade -d 'Upgrade CLI and/or skillshare skill'
complete -c skillshare -n __fish_skillshare_no_subcommand -a update -d 'Update skills/agents or tracked repositories'
complete -c skillshare -n __fish_skillshare_no_subcommand -a check -d 'Check for available updates'
complete -c skillshare -n __fish_skillshare_no_subcommand -a new -d 'Create a new skill'
complete -c skillshare -n __fish_skillshare_no_subcommand -a trash -d 'Manage trashed skills/agents'
complete -c skillshare -n __fish_skillshare_no_subcommand -a analyze -d 'Analyze skills/agents'
complete -c skillshare -n __fish_skillshare_no_subcommand -a audit -d 'Scan skills/agents for security threats'
complete -c skillshare -n __fish_skillshare_no_subcommand -a hub -d 'Manage hubs'
complete -c skillshare -n __fish_skillshare_no_subcommand -a log -d 'View operation log'
complete -c skillshare -n __fish_skillshare_no_subcommand -a ui -d 'Launch web dashboard'
complete -c skillshare -n __fish_skillshare_no_subcommand -a tui -d 'Toggle interactive TUI mode'
complete -c skillshare -n __fish_skillshare_no_subcommand -a extras -d 'Manage extra resource types'
complete -c skillshare -n __fish_skillshare_no_subcommand -a enable -d 'Enable a disabled skill/agent'
complete -c skillshare -n __fish_skillshare_no_subcommand -a disable -d 'Disable a skill/agent'
complete -c skillshare -n __fish_skillshare_no_subcommand -a completion -d 'Generate shell completion scripts'
complete -c skillshare -n __fish_skillshare_no_subcommand -a version -d 'Show version'
complete -c skillshare -n __fish_skillshare_no_subcommand -a help -d 'Show help'

# Global flags
complete -c skillshare -n 'not __fish_seen_subcommand_from pull push commit project' -l project -s p -d 'Use project-level config'
complete -c skillshare -n 'not __fish_seen_subcommand_from pull push commit' -l global -s g -d 'Use global config'

# init
complete -c skillshare -n '__fish_skillshare_using_command init' -l source -s s -r -d 'Set source directory'
complete -c skillshare -n '__fish_skillshare_using_command init' -l remote -r -d 'Set git remote'
complete -c skillshare -n '__fish_skillshare_using_command init' -l copy-from -s c -r -d 'Copy skills from CLI directory'
complete -c skillshare -n '__fish_skillshare_using_command init' -l no-copy -d 'Skip copying skills from tools'
complete -c skillshare -n '__fish_skillshare_using_command init' -l targets -s t -r -d 'Comma-separated target names'
complete -c skillshare -n '__fish_skillshare_using_command init' -l all-targets -d 'Add all detected targets'
complete -c skillshare -n '__fish_skillshare_using_command init' -l no-targets -d 'Skip target setup'
complete -c skillshare -n '__fish_skillshare_using_command init' -l mode -s m -r -a 'merge copy symlink' -d 'Set sync mode'
complete -c skillshare -n '__fish_skillshare_using_command init' -l git -d 'Initialize git'
complete -c skillshare -n '__fish_skillshare_using_command init' -l no-git -d 'Skip git initialization'
complete -c skillshare -n '__fish_skillshare_using_command init' -l skill -d 'Install built-in skillshare skill'
complete -c skillshare -n '__fish_skillshare_using_command init' -l no-skill -d 'Skip built-in skill installation'
complete -c skillshare -n '__fish_skillshare_using_command init' -l discover -s d -d 'Detect new AI CLI agents'
complete -c skillshare -n '__fish_skillshare_using_command init' -l select -r -d 'Select specific agents'
complete -c skillshare -n '__fish_skillshare_using_command init' -l subdir -r -d 'Use subdirectory as source'
complete -c skillshare -n '__fish_skillshare_using_command init' -l git-root -r -a 'skills agents extras root' -d 'Git repository scope'
complete -c skillshare -n '__fish_skillshare_using_command init' -l visible -d 'Project: create visible skillshare/ directory'
complete -c skillshare -n '__fish_skillshare_using_command init' -l config -r -a 'local' -d 'Project: gitignore config.yaml'
complete -c skillshare -n '__fish_skillshare_using_command init' -l dry-run -s n -d 'Preview without changes'
complete -c skillshare -n '__fish_skillshare_using_command init' -l help -s h -d 'Show help'

# install
complete -c skillshare -n '__fish_skillshare_using_command install' -l name -r -d 'Custom skill name'
complete -c skillshare -n '__fish_skillshare_using_command install' -l force -s f -d 'Overwrite existing'
complete -c skillshare -n '__fish_skillshare_using_command install' -l update -s u -d 'Update if exists'
complete -c skillshare -n '__fish_skillshare_using_command install' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command install' -l frozen -d 'Fail unless skills match the lockfile'
complete -c skillshare -n '__fish_skillshare_using_command install' -l from-command -r -d 'Install the skills a CLI ships by running its command'
complete -c skillshare -n '__fish_skillshare_using_command install' -l skip-audit -d 'Skip security audit'
complete -c skillshare -n '__fish_skillshare_using_command install' -l audit-verbose -d 'Verbose audit output'
complete -c skillshare -n '__fish_skillshare_using_command install' -l audit-threshold -r -a 'low medium high critical' -d 'Set audit threshold'
complete -c skillshare -n '__fish_skillshare_using_command install' -l threshold -s T -r -a 'low medium high critical' -d 'Set audit threshold'
complete -c skillshare -n '__fish_skillshare_using_command install' -l branch -s b -r -d 'Checkout specific branch'
complete -c skillshare -n '__fish_skillshare_using_command install' -l track -s t -d 'Track the repository'
complete -c skillshare -n '__fish_skillshare_using_command install' -l kind -r -a 'skill agent' -d 'Filter by kind'
complete -c skillshare -n '__fish_skillshare_using_command install' -l agent -s a -r -d 'Install specific agents'
complete -c skillshare -n '__fish_skillshare_using_command install' -l skill -s s -r -d 'Install specific skills'
complete -c skillshare -n '__fish_skillshare_using_command install' -l exclude -r -d 'Exclude items'
complete -c skillshare -n '__fish_skillshare_using_command install' -l into -r -d 'Custom destination path'
complete -c skillshare -n '__fish_skillshare_using_command install' -l all -d 'Install all items'
complete -c skillshare -n '__fish_skillshare_using_command install' -l yes -s y -d 'Skip confirmation'
complete -c skillshare -n '__fish_skillshare_using_command install' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command install' -l help -s h -d 'Show help'

# uninstall
complete -c skillshare -n '__fish_skillshare_using_command uninstall' -a agents -d 'Uninstall agents'
complete -c skillshare -n '__fish_skillshare_using_command uninstall' -l all -d 'Remove all enabled skills'
complete -c skillshare -n '__fish_skillshare_using_command uninstall' -l force -s f -d 'Skip confirmation'
complete -c skillshare -n '__fish_skillshare_using_command uninstall' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command uninstall' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command uninstall' -l group -s G -r -d 'Uninstall by group'
complete -c skillshare -n '__fish_skillshare_using_command uninstall' -l help -s h -d 'Show help'

# link / unlink
complete -c skillshare -n '__fish_skillshare_using_command link' -F
complete -c skillshare -n '__fish_skillshare_using_command link' -l name -r -d 'Link name in the source'
complete -c skillshare -n '__fish_skillshare_using_command link' -l enable -d 'Set follow_source_links: true'
complete -c skillshare -n '__fish_skillshare_using_command link' -l help -s h -d 'Show help'
complete -c skillshare -n '__fish_skillshare_using_command unlink' -l help -s h -d 'Show help'

# move
complete -c skillshare -n '__fish_skillshare_using_command move' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command move' -l force -s f -d 'Accept a target name collision'
complete -c skillshare -n '__fish_skillshare_using_command move' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command move' -l help -s h -d 'Show help'

# list
complete -c skillshare -n '__fish_skillshare_using_command list' -a agents -d 'List agents'
complete -c skillshare -n '__fish_skillshare_using_command list' -l verbose -s v -d 'Show detailed information'
complete -c skillshare -n '__fish_skillshare_using_command list' -l json -s j -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command list' -l no-tui -d 'Skip interactive TUI'
complete -c skillshare -n '__fish_skillshare_using_command list' -l type -s t -r -a 'tracked local github' -d 'Filter by type'
complete -c skillshare -n '__fish_skillshare_using_command list' -l status -r -a 'all enabled disabled' -d 'Filter by status'
complete -c skillshare -n '__fish_skillshare_using_command list' -l sort -s s -r -a 'name newest oldest' -d 'Sort by'
complete -c skillshare -n '__fish_skillshare_using_command list' -l all -d 'List skills + agents'
complete -c skillshare -n '__fish_skillshare_using_command list' -l help -s h -d 'Show help'

# sync
complete -c skillshare -n '__fish_skillshare_using_command sync' -a 'agents extras mcp hooks plugins' -d 'Sync scope'
complete -c skillshare -n '__fish_skillshare_using_command sync' -l all -d 'Sync skills + agents + extras'
complete -c skillshare -n '__fish_skillshare_using_command sync' -l plugins -d 'With --all, also sync plugins'
complete -c skillshare -n '__fish_skillshare_using_command sync' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command sync' -l force -s f -d 'Force sync'
complete -c skillshare -n '__fish_skillshare_using_command sync' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command sync' -l quiet -s q -d 'Suppress token summary'
complete -c skillshare -n '__fish_skillshare_using_command sync' -l replace-entry -r -d 'mcp: back up and overwrite an unmanaged Agent entry (target:server)'
complete -c skillshare -n '__fish_skillshare_using_command sync' -l help -s h -d 'Show help'

# status
complete -c skillshare -n '__fish_skillshare_using_command status' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command status' -l help -s h -d 'Show help'

# diff
complete -c skillshare -n '__fish_skillshare_using_command diff' -a agents -d 'Diff agents'
complete -c skillshare -n '__fish_skillshare_using_command diff' -l no-tui -d 'Skip interactive TUI'
complete -c skillshare -n '__fish_skillshare_using_command diff' -l patch -d 'Show unified diff patch'
complete -c skillshare -n '__fish_skillshare_using_command diff' -l stat -d 'Show statistics'
complete -c skillshare -n '__fish_skillshare_using_command diff' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command diff' -l help -s h -d 'Show help'

# backup
complete -c skillshare -n '__fish_skillshare_using_command backup' -a files -d 'Versions of single files skillshare rewrote'
complete -c skillshare -n '__fish_skillshare_using_command backup' -a agents -d 'Back up agents'
complete -c skillshare -n '__fish_skillshare_using_command backup' -l list -s l -d 'List existing backups'
complete -c skillshare -n '__fish_skillshare_using_command backup' -l cleanup -s c -d 'Remove old backups and abandoned incomplete directories'
complete -c skillshare -n '__fish_skillshare_using_command backup' -l delete -r -d 'Delete one backup'
complete -c skillshare -n '__fish_skillshare_using_command backup' -l all -d 'Back up skills + agents'
complete -c skillshare -n '__fish_skillshare_using_command backup' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command backup' -l target -s t -r -d 'Backup specific target'
complete -c skillshare -n '__fish_skillshare_using_command backup' -l help -s h -d 'Show help'

# backup files
complete -c skillshare -n '__fish_skillshare_using_subcommand backup files' -a 'list show restore cleanup delete purge retention' -d 'Backup files command'
complete -c skillshare -n '__fish_skillshare_using_subcommand backup files; and contains -- (commandline -opc)[4] cleanup' -l missing -d 'Include missing files only'
complete -c skillshare -n '__fish_skillshare_using_subcommand backup files; and contains -- (commandline -opc)[4] cleanup delete purge' -l confirm -r -d 'Apply preview token'
complete -c skillshare -n '__fish_skillshare_using_subcommand backup files; and contains -- (commandline -opc)[4] retention' -l keep -r -d 'Versions per file'
complete -c skillshare -n '__fish_skillshare_using_subcommand backup files; and contains -- (commandline -opc)[4] retention' -l days -r -d 'Age in days'
complete -c skillshare -n '__fish_skillshare_using_subcommand backup files; and contains -- (commandline -opc)[4] retention' -l max-mb -r -d 'Total size in MiB'
complete -c skillshare -n '__fish_skillshare_using_subcommand backup files; and contains -- (commandline -opc)[4] restore' -l unlink -d 'restore: replace a symlink'

# restore
complete -c skillshare -n '__fish_skillshare_using_command restore' -a agents -d 'Restore agents'
complete -c skillshare -n '__fish_skillshare_using_command restore' -l from -s f -r -d 'Restore from timestamp'
complete -c skillshare -n '__fish_skillshare_using_command restore' -l force -d 'Overwrite non-empty target directory'
complete -c skillshare -n '__fish_skillshare_using_command restore' -l yes -s y -d 'Restore a backup of another folder without asking'
complete -c skillshare -n '__fish_skillshare_using_command restore' -l all -d 'Restore skills + agents'
complete -c skillshare -n '__fish_skillshare_using_command restore' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command restore' -l no-tui -d 'Skip interactive TUI'
complete -c skillshare -n '__fish_skillshare_using_command restore' -l help -s h -d 'Show help'

# collect
complete -c skillshare -n '__fish_skillshare_using_command collect' -a agents -d 'Collect agents'
complete -c skillshare -n '__fish_skillshare_using_command collect' -l all -s a -d 'Collect from all targets'
complete -c skillshare -n '__fish_skillshare_using_command collect' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command collect' -l force -s f -d 'Overwrite existing'
complete -c skillshare -n '__fish_skillshare_using_command collect' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command collect' -l help -s h -d 'Show help'

# pull
complete -c skillshare -n '__fish_skillshare_using_command pull' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command pull' -l force -s f -d 'Force pull'
complete -c skillshare -n '__fish_skillshare_using_command pull' -l help -s h -d 'Show help'

# push
complete -c skillshare -n '__fish_skillshare_using_command push' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command push' -l pull -d 'Merge remote changes before pushing, then sync'
complete -c skillshare -n '__fish_skillshare_using_command push' -l message -s m -r -d 'Commit message'
complete -c skillshare -n '__fish_skillshare_using_command push' -l help -s h -d 'Show help'

# commit
complete -c skillshare -n '__fish_skillshare_using_command commit' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command commit' -l message -s m -r -d 'Commit message'
complete -c skillshare -n '__fish_skillshare_using_command commit' -l help -s h -d 'Show help'

# doctor
complete -c skillshare -n '__fish_skillshare_using_command doctor' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command doctor' -l help -s h -d 'Show help'

# target subcommands
complete -c skillshare -n '__fish_skillshare_using_command target' -a add -d 'Add a target'
complete -c skillshare -n '__fish_skillshare_using_command target' -a remove -d 'Unlink target and restore skills'
complete -c skillshare -n '__fish_skillshare_using_command target' -a list -d 'List all targets'
complete -c skillshare -n '__fish_skillshare_using_command target' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command target' -l no-tui -d 'Skip interactive TUI'
complete -c skillshare -n '__fish_skillshare_using_command target' -l mode -s m -r -a 'merge copy symlink' -d 'Set sync mode'
complete -c skillshare -n '__fish_skillshare_using_command target' -l agent-mode -r -a 'merge copy symlink' -d 'Set agents sync mode'
complete -c skillshare -n '__fish_skillshare_using_command target' -l target-naming -r -a 'flat standard prefixed' -d 'Set naming'
complete -c skillshare -n '__fish_skillshare_using_command target' -l add-include -r -d 'Add include filter'
complete -c skillshare -n '__fish_skillshare_using_command target' -l add-exclude -r -d 'Add exclude filter'
complete -c skillshare -n '__fish_skillshare_using_command target' -l remove-include -r -d 'Remove include filter'
complete -c skillshare -n '__fish_skillshare_using_command target' -l remove-exclude -r -d 'Remove exclude filter'
complete -c skillshare -n '__fish_skillshare_using_command target' -l add-agent-include -r -d 'Add agent include filter'
complete -c skillshare -n '__fish_skillshare_using_command target' -l add-agent-exclude -r -d 'Add agent exclude filter'
complete -c skillshare -n '__fish_skillshare_using_command target' -l remove-agent-include -r -d 'Remove agent include filter'
complete -c skillshare -n '__fish_skillshare_using_command target' -l remove-agent-exclude -r -d 'Remove agent exclude filter'
complete -c skillshare -n '__fish_skillshare_using_command target' -l agent -r -a 'claude codex opencode pi omp muse' -d 'With add: the Agent this is another account of'
complete -c skillshare -n '__fish_skillshare_using_command target' -l config-dir -r -F -d 'With add: the config directory of that account'
complete -c skillshare -n '__fish_skillshare_using_command target' -l cli -r -d 'With add: the executable for its plugin commands and skillshare run'
complete -c skillshare -n '__fish_skillshare_using_command target' -l data-dir -r -a '(__fish_complete_directories)' -d 'With add: the folder a Muse account reads as $XDG_DATA_HOME/muse'
complete -c skillshare -n '__fish_skillshare_using_command target' -l skills -r -a 'true false' -d 'Sync skills to this target'
complete -c skillshare -n '__fish_skillshare_using_command target' -l no-skills -d 'With add: do not sync skills'
complete -c skillshare -n '__fish_skillshare_using_command target' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command target' -l help -s h -d 'Show help'

# target remove
complete -c skillshare -n '__fish_skillshare_using_subcommand target remove' -l all -s a -d 'Remove all targets'
complete -c skillshare -n '__fish_skillshare_using_subcommand target remove' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_subcommand target remove' -l force -s f -d 'Remove even when the source folder is not available or empty'

# upgrade
complete -c skillshare -n '__fish_skillshare_using_command upgrade' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command upgrade' -l force -s f -d 'Force upgrade'
complete -c skillshare -n '__fish_skillshare_using_command upgrade' -l skill -d 'Install built-in skill'
complete -c skillshare -n '__fish_skillshare_using_command upgrade' -l cli -d 'Upgrade CLI'
complete -c skillshare -n '__fish_skillshare_using_command upgrade' -l help -s h -d 'Show help'

# update
complete -c skillshare -n '__fish_skillshare_using_command update' -a agents -d 'Update agents'
complete -c skillshare -n '__fish_skillshare_using_command update' -l all -s a -d 'Update all'
complete -c skillshare -n '__fish_skillshare_using_command update' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command update' -l force -s f -d 'Force update'
complete -c skillshare -n '__fish_skillshare_using_command update' -l merge -d 'Merge upstream changes into local edits'
complete -c skillshare -n '__fish_skillshare_using_command update' -l skip-audit -d 'Skip security audit'
complete -c skillshare -n '__fish_skillshare_using_command update' -l audit-threshold -r -a 'low medium high critical' -d 'Set audit threshold'
complete -c skillshare -n '__fish_skillshare_using_command update' -l threshold -s T -r -a 'low medium high critical' -d 'Set audit threshold'
complete -c skillshare -n '__fish_skillshare_using_command update' -l diff -d 'Show changes'
complete -c skillshare -n '__fish_skillshare_using_command update' -l audit-verbose -d 'Verbose audit output'
complete -c skillshare -n '__fish_skillshare_using_command update' -l prune -d 'Prune items'
complete -c skillshare -n '__fish_skillshare_using_command update' -l discover -d 'Also install skills added upstream'
complete -c skillshare -n '__fish_skillshare_using_command update' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command update' -l group -s G -r -d 'Update by group'
complete -c skillshare -n '__fish_skillshare_using_command update' -l help -s h -d 'Show help'

# check
complete -c skillshare -n '__fish_skillshare_using_command check' -a agents -d 'Check agents'
complete -c skillshare -n '__fish_skillshare_using_command check' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command check' -l diff -d 'Show changes since install'
complete -c skillshare -n '__fish_skillshare_using_command check' -l exit-code -d 'Exit 1 when anything is not up to date'
complete -c skillshare -n '__fish_skillshare_using_command check' -l all -d 'Check skills and agents'
complete -c skillshare -n '__fish_skillshare_using_command check' -l group -s G -r -d 'Check by group'
complete -c skillshare -n '__fish_skillshare_using_command check' -l help -s h -d 'Show help'

# new
complete -c skillshare -n '__fish_skillshare_using_command new' -l pattern -s P -r -a 'tool-wrapper generator reviewer inversion pipeline none' -d 'Use a design pattern'
complete -c skillshare -n '__fish_skillshare_using_command new' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command new' -l help -s h -d 'Show help'

# search
complete -c skillshare -n '__fish_skillshare_using_command search' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command search' -l list -s l -d 'List results only'
complete -c skillshare -n '__fish_skillshare_using_command search' -l hub -r -d 'Search a hub index'
complete -c skillshare -n '__fish_skillshare_using_command search' -l limit -s n -r -d 'Maximum results'
complete -c skillshare -n '__fish_skillshare_using_command search' -l help -s h -d 'Show help'

# trash subcommands
complete -c skillshare -n '__fish_skillshare_using_command trash' -a skills -d 'Trashed skills (default)'
complete -c skillshare -n '__fish_skillshare_using_command trash' -a agents -d 'Trashed agents'
complete -c skillshare -n '__fish_skillshare_using_command trash' -a list -d 'List trashed items'
complete -c skillshare -n '__fish_skillshare_using_command trash' -a restore -d 'Restore from trash'
complete -c skillshare -n '__fish_skillshare_using_command trash' -a delete -d 'Delete permanently'
complete -c skillshare -n '__fish_skillshare_using_command trash' -a empty -d 'Clear all trash'
complete -c skillshare -n '__fish_skillshare_using_command trash' -l all -d 'Include skills + agents'
complete -c skillshare -n '__fish_skillshare_using_command trash' -l force -s f -d 'Empty without asking'
complete -c skillshare -n '__fish_skillshare_using_command trash' -l no-tui -d 'Skip interactive TUI'
complete -c skillshare -n '__fish_skillshare_using_command trash' -l help -s h -d 'Show help'

# audit
complete -c skillshare -n '__fish_skillshare_using_command audit' -a rules -d 'Manage security rules'
complete -c skillshare -n '__fish_skillshare_using_command audit' -a agents -d 'Audit agents'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l init-rules -d 'Initialize audit rules'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l format -r -a 'text json sarif markdown' -d 'Output format'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l quiet -s q -d 'Suppress output'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l yes -s y -d 'Skip confirmation'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l no-tui -d 'Skip interactive TUI'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l respect-accepted -d 'Do not fail on findings accepted earlier'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l threshold -s T -r -a 'low medium high critical' -d 'Block threshold'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l min-severity -r -a 'critical high medium low info' -d 'Display minimum severity'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l group -s G -r -d 'Filter by group'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l profile -r -a 'default strict permissive' -d 'Security profile'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l dedupe -r -a 'legacy global' -d 'Deduplication mode'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l analyzer -r -a 'static dataflow tier integrity metadata structure cross-skill' -d 'Enable analyzer'
complete -c skillshare -n '__fish_skillshare_using_command audit' -l help -s h -d 'Show help'

# audit rules
complete -c skillshare -n '__fish_skillshare_using_subcommand audit rules' -a 'disable enable severity reset init builtin' -d 'Rules command'
complete -c skillshare -n '__fish_skillshare_using_subcommand audit rules' -l pattern -r -d 'Filter by pattern name'
complete -c skillshare -n '__fish_skillshare_using_subcommand audit rules' -l severity -r -a 'critical high medium low info' -d 'Filter by minimum severity'
complete -c skillshare -n '__fish_skillshare_using_subcommand audit rules' -l disabled -d 'Only show disabled rules'
complete -c skillshare -n '__fish_skillshare_using_subcommand audit rules' -l yes -s y -d 'Turn off built-in rules without asking'
complete -c skillshare -n '__fish_skillshare_using_subcommand audit rules; and __fish_seen_subcommand_from builtin' -a 'on off' -d 'Turn built-in rules on or off'

# hub subcommands
complete -c skillshare -n '__fish_skillshare_using_command hub' -a add -d 'Add hub'
complete -c skillshare -n '__fish_skillshare_using_command hub' -a list -d 'List hubs'
complete -c skillshare -n '__fish_skillshare_using_command hub' -a remove -d 'Remove hub'
complete -c skillshare -n '__fish_skillshare_using_command hub' -a default -d 'Set default hub'
complete -c skillshare -n '__fish_skillshare_using_command hub' -a index -d 'Create skill index'
complete -c skillshare -n '__fish_skillshare_using_command hub' -a help -d 'Show help'
complete -c skillshare -n '__fish_skillshare_using_command hub' -l help -s h -d 'Show help'

# hub index
complete -c skillshare -n '__fish_skillshare_using_subcommand hub index' -l source -s s -r -d 'Source directory'
complete -c skillshare -n '__fish_skillshare_using_subcommand hub index' -l output -s o -r -d 'Output path'
complete -c skillshare -n '__fish_skillshare_using_subcommand hub index' -l full -d 'Full index'
complete -c skillshare -n '__fish_skillshare_using_subcommand hub index' -l audit -d 'Include audit risk scores'

# hub add / default
complete -c skillshare -n '__fish_skillshare_using_subcommand hub add' -l label -s l -r -d 'Label for the hub'
complete -c skillshare -n '__fish_skillshare_using_subcommand hub default' -l reset -d 'Clear default hub'

# log
complete -c skillshare -n '__fish_skillshare_using_command log' -l audit -s a -d 'Show audit logs'
complete -c skillshare -n '__fish_skillshare_using_command log' -l clear -s c -d 'Clear logs'
complete -c skillshare -n '__fish_skillshare_using_command log' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command log' -l no-tui -d 'Skip interactive TUI'
complete -c skillshare -n '__fish_skillshare_using_command log' -l stats -d 'Show statistics'
complete -c skillshare -n '__fish_skillshare_using_command log' -l cmd -r -d 'Filter by command'
complete -c skillshare -n '__fish_skillshare_using_command log' -l status -r -a 'ok error' -d 'Filter by status'
complete -c skillshare -n '__fish_skillshare_using_command log' -l since -r -d 'Filter by date'
complete -c skillshare -n '__fish_skillshare_using_command log' -l tail -s t -r -d 'Show last N entries'
complete -c skillshare -n '__fish_skillshare_using_command log' -l help -s h -d 'Show help'

# ui
complete -c skillshare -n '__fish_skillshare_using_command ui' -l port -r -d 'Set port'
complete -c skillshare -n '__fish_skillshare_using_command ui' -l host -r -d 'Set host'
complete -c skillshare -n '__fish_skillshare_using_command ui' -a 'start stop' -d 'Background UI server'
complete -c skillshare -n '__fish_skillshare_using_command ui' -l base-path -s b -r -d 'Base path prefix for reverse proxy'
complete -c skillshare -n '__fish_skillshare_using_command ui' -l trusted-origin -r -d 'Also answer at this origin'
complete -c skillshare -n '__fish_skillshare_using_command ui' -l no-open -d 'Do not open browser'
complete -c skillshare -n '__fish_skillshare_using_command ui' -l clear-cache -d 'Clear cached UI assets'
complete -c skillshare -n '__fish_skillshare_using_command ui' -l app -d 'Open as app window (start only)'
complete -c skillshare -n '__fish_skillshare_using_command ui' -l help -s h -d 'Show help'

# tui
complete -c skillshare -n '__fish_skillshare_using_command tui' -a 'on off' -d 'Toggle TUI mode'
complete -c skillshare -n '__fish_skillshare_using_command tui' -l help -s h -d 'Show help'

# extras subcommands
complete -c skillshare -n '__fish_skillshare_using_command extras' -a init -d 'Create extra resource type'
complete -c skillshare -n '__fish_skillshare_using_command extras' -a list -d 'List extras with sync status'
complete -c skillshare -n '__fish_skillshare_using_command extras' -a remove -d 'Remove extra resource type'
complete -c skillshare -n '__fish_skillshare_using_command extras' -a collect -d 'Collect local files into extras'
complete -c skillshare -n '__fish_skillshare_using_command extras' -a source -d 'Show/set extras source'
complete -c skillshare -n '__fish_skillshare_using_command extras' -l help -s h -d 'Show help'

complete -c skillshare -n '__fish_skillshare_using_command extras' -a memory -d 'Manage shared Markdown notes'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory' -a 'init list show write delete instructions recall doctor brief handoff resume archive restore recap'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from list' -l search -r -d 'Search names and content'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from recall' -l limit -r -d 'Maximum hits'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from recall' -l include-superseded -d 'Include old decisions'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from recall' -l include-archived -d 'Include archived notes'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from recall' -l include-skipped -d 'Include indexes, logs, drafts and deprecated notes'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from archive' -l reason -r -d 'Why the note no longer applies'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from init' -l log -d 'Record note changes in log.md'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from recap' -l days -r -d 'Days to look back'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from brief' -l query -r -d 'Search terms'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from brief' -l budget -r -d 'Character budget'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from recall brief' -l related -d 'Follow links and backlinks'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from brief' -l compact -d 'Only selected sections in JSON'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from brief' -l handoffs -d 'Include local handoffs'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from handoff' -l apply -d 'Apply creation or deletion'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from handoff' -l completed -d 'List completed handoffs'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from handoff' -l delete -d 'Preview deleting a completed handoff'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from resume' -l claim -r -d 'Claim task for owner'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from resume' -l complete -d 'Complete task'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from show write' -l lines -r -d 'Inclusive source lines A:B'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from write' -l preview -d 'Check the draft without saving'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from doctor' -l suggest -d 'Suggest notes to compare or review'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from write handoff' -l from -r -F -d 'Input file or stdin'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from write delete resume handoff archive restore' -l version -r -d 'Last read hash'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from instructions' -l update-mode -r -a 'passive active' -d 'How agents update notes'

# extras subcommands and extras <name>
complete -c skillshare -n '__fish_skillshare_using_subcommand extras init' -l target -r -F -d 'Target directory'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras init' -l mode -r -a 'merge copy symlink import prepend append' -d 'Sync mode'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras init' -l source -r -F -d 'Custom source directory'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras init' -l file -r -F -d 'Single-file extra'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras init' -l as -r -d 'Target filename'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras init' -l include -r -d 'Sync only matching files'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras init' -l exclude -r -d 'Skip matching files'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras init' -l flatten -d 'Flatten subdirectory files'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras init' -l force -d 'Overwrite existing extra'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras init' -l no-tui -d 'Skip interactive TUI'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras list' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras list' -l no-tui -d 'Skip interactive TUI'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras remove' -l force -s f -d 'Skip confirmation'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras remove' -l prune -d 'Also remove the synced files from its targets'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras collect' -l from -r -F -d 'Target directory to collect from'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras collect' -l dry-run -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_subcommand extras collect' -l force -s f -d 'Overwrite existing files'
complete -c skillshare -n '__fish_skillshare_using_command extras; and not __fish_seen_subcommand_from init list remove collect source memory' -l mode -r -a 'merge copy symlink import prepend append' -d 'Change sync mode'
complete -c skillshare -n '__fish_skillshare_using_command extras; and not __fish_seen_subcommand_from init list remove collect source memory' -l target -r -F -d 'Target for --mode'
complete -c skillshare -n '__fish_skillshare_using_command extras; and not __fish_seen_subcommand_from init list remove collect source memory' -l flatten -d 'Enable flatten'
complete -c skillshare -n '__fish_skillshare_using_command extras; and not __fish_seen_subcommand_from init list remove collect source memory' -l no-flatten -d 'Disable flatten'
complete -c skillshare -n '__fish_skillshare_using_command extras; and not __fish_seen_subcommand_from init list remove collect source memory' -l add-include -r -d 'Add an include pattern'
complete -c skillshare -n '__fish_skillshare_using_command extras; and not __fish_seen_subcommand_from init list remove collect source memory' -l add-exclude -r -d 'Add an exclude pattern'
complete -c skillshare -n '__fish_skillshare_using_command extras; and not __fish_seen_subcommand_from init list remove collect source memory' -l remove-include -r -d 'Remove an include pattern'
complete -c skillshare -n '__fish_skillshare_using_command extras; and not __fish_seen_subcommand_from init list remove collect source memory' -l remove-exclude -r -d 'Remove an exclude pattern'
complete -c skillshare -n '__fish_skillshare_using_command extras; and not __fish_seen_subcommand_from init list remove collect source memory' -l add-target -r -F -d 'Add a target'
complete -c skillshare -n '__fish_skillshare_using_command extras; and not __fish_seen_subcommand_from init list remove collect source memory' -l as -r -d 'Target filename'
complete -c skillshare -n '__fish_skillshare_using_command extras; and not __fish_seen_subcommand_from init list remove collect source memory' -l remove-target -r -F -d 'Detach a target'
complete -c skillshare -n '__fish_skillshare_using_command extras; and not __fish_seen_subcommand_from init list remove collect source memory' -l prune -d 'Also delete managed files'

# enable
complete -c skillshare -n '__fish_skillshare_using_command enable' -l kind -r -a 'skill agent' -d 'Resource kind'
complete -c skillshare -n '__fish_skillshare_using_command enable' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command enable' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command enable' -l help -s h -d 'Show help'

# disable
complete -c skillshare -n '__fish_skillshare_using_command disable' -l kind -r -a 'skill agent' -d 'Resource kind'
complete -c skillshare -n '__fish_skillshare_using_command disable' -l dry-run -s n -d 'Preview changes'
complete -c skillshare -n '__fish_skillshare_using_command disable' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command disable' -l help -s h -d 'Show help'

# analyze
complete -c skillshare -n '__fish_skillshare_using_command analyze' -l verbose -s v -d 'Show detailed information'
complete -c skillshare -n '__fish_skillshare_using_command analyze' -l filter -r -d 'Filter skills by name or path'
complete -c skillshare -n '__fish_skillshare_using_command analyze' -l fail-on -r -a 'error warning' -d 'Exit 1 on lint issues at or above a severity'
complete -c skillshare -n '__fish_skillshare_using_command analyze' -l no-tui -d 'Skip interactive TUI'
complete -c skillshare -n '__fish_skillshare_using_command analyze' -l json -d 'JSON output'
complete -c skillshare -n '__fish_skillshare_using_command analyze' -l help -s h -d 'Show help'

# completion
complete -c skillshare -n '__fish_skillshare_using_command completion' -a 'bash zsh fish powershell nushell' -d 'Shell type'
complete -c skillshare -n '__fish_skillshare_using_command completion' -l install -d 'Install completion script'
complete -c skillshare -n '__fish_skillshare_using_command completion' -l help -s h -d 'Show help'
`
