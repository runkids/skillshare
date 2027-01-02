package main

const zshCompletionScript = `#compdef skillshare

_skillshare() {
    local -a commands
    commands=(
        'init:Initialize skillshare'
        'install:Install skills/agents from local path or git repo'
        'uninstall:Remove skills/agents from source directory'
        'link:Link a folder of your own skills into the source'
        'unlink:Remove a link from the source'
        'move:Move skills or folders within the source'
        'list:List installed skills'
        'search:Search or browse GitHub for skills'
        'sync:Sync skills/agents/extras/MCP to targets'
        'plugin:Manage complete native plugins'
        'mcp:Manage MCP connections'
        'hooks:Manage Agent hooks'
        'status:Show status of all targets'
        'diff:Show differences between source and targets'
        'backup:Create backup of targets'
        'restore:Restore target from backup'
        'collect:Collect local skills/agents from targets'
        'pull:Pull from git remote and sync'
        'push:Commit and push source to git remote'
        'commit:Create local git commit without pushing'
        'doctor:Check environment and diagnose issues'
        'target:Manage targets'
        'run:Start the Agent of a target'
        'project:Manage project folders'
        'updates:Control automatic version checks'
        'upgrade:Upgrade CLI and/or skillshare skill'
        'update:Update skills/agents or tracked repositories'
        'check:Check for available updates'
        'new:Create a new skill'
        'trash:Manage trashed skills/agents'
        'analyze:Analyze skills/agents'
        'audit:Scan skills/agents for security threats'
        'hub:Manage hubs'
        'log:View operation log'
        'ui:Launch web dashboard'
        'tui:Toggle interactive TUI mode'
        'extras:Manage extra resource types'
        'enable:Enable a disabled skill/agent'
        'disable:Disable a skill/agent'
        'completion:Generate shell completion scripts'
        'version:Show version'
        'help:Show help'
    )

    local -a global_flags
    global_flags=(
        '--project[Use project-level config]'
        '-p[Use project-level config]'
        '--global[Use global config]'
        '-g[Use global config]'
    )

    _arguments -C \
        '1:command:->command' \
        '*::arg:->args'

    case $state in
        command)
            _describe 'command' commands
            ;;
        args)
            case ${words[1]} in
                run)
                    _arguments '--dry-run[Show what would be started]' '-n[Show what would be started]' '--json[List targets as JSON]' '--help[Show help]' '-h[Show help]' '1:target:' '*::Agent argument:_files'
                    ;;
                updates)
                    _arguments '1:action:(on off check)' '--json[Output JSON]' '--help[Show help]' '-h[Show help]'
                    ;;
                init)
                    _arguments \
                        '--source[Set source directory]:path:_files -/' \
                        '-s[Set source directory]:path:_files -/' \
                        '--remote[Set git remote]:url:' \
                        '--copy-from[Copy skills from existing CLI directory]:name:' \
                        '-c[Copy skills from existing CLI directory]:name:' \
                        '--no-copy[Skip copying skills from tools]' \
                        '--targets[Comma-separated target names]:targets:' \
                        '-t[Comma-separated target names]:targets:' \
                        '--all-targets[Add all detected targets]' \
                        '--no-targets[Skip target setup]' \
                        '--mode[Set sync mode]:mode:(merge copy symlink)' \
                        '-m[Set sync mode]:mode:(merge copy symlink)' \
                        '--git[Initialize git]' \
                        '--no-git[Skip git initialization]' \
                        '--skill[Install built-in skillshare skill]' \
                        '--no-skill[Skip built-in skill installation]' \
                        '--discover[Detect and add new AI CLI agents]' \
                        '-d[Detect and add new AI CLI agents]' \
                        '--select[Select specific agents]:agents:' \
                        '--subdir[Use subdirectory as source]:name:' \
                        '--git-root[Git repository scope]:scope:(skills agents extras root)' \
                        '--visible[Project: create visible skillshare/ directory]' \
                        '--config[Project: gitignore config.yaml]:value:(local)' \
                        '--dry-run[Preview without changes]' \
                        '-n[Preview without changes]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                mcp)
                    _arguments \
                        '1:command:(add check edit import list remove restore serve)' \
                        '--tools-allow[Only these tools, comma-separated, * matches any characters; empty clears]:tools:' \
                        '--tools-deny[Never these tools, comma-separated, * matches any characters; empty clears]:tools:' \
                        '--pi-options[Other Pi built-in per-server fields as JSON]:json:' \
                        '--target[Receiving client]:target:(claude codex cursor vscode opencode kilocode grok antigravity amp claude-desktop cline copilot factory gemini goose hermes junie kiro lmstudio muse openclaw warp windsurf pi pi-roam omp)' \
                        '--from[Import client]:target:(claude codex cursor vscode opencode kilocode grok antigravity amp claude-desktop cline copilot factory gemini goose hermes junie kiro lmstudio muse openclaw warp windsurf pi pi-roam omp)' \
                        '--url[MCP endpoint]:url:' \
                        '--file[Import file]:file:_files' \
                        '--sync[Sync after saving]' \
                        '--replace[Replace an existing entry]' \
                        '--disabled[add: turn off the server in the project]' \
                        '--keep-files[remove: leave Agent entries as they are]' \
                        '--revision[Preview revision]:revision:' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--json[JSON output]' \
                        '--no-dns[Skip host lookups]' \
                        '--live[check: start or call each server]' \
                        '--accept-tools[check --live: accept the tools a server lists as the new baseline]' \
                        '--timeout[check --live: per-server timeout]:duration:' \
                        '--http[serve: Streamable HTTP listen address]:address:' \
                        '--tls-cert[serve --http: TLS certificate file]:file:_files' \
                        '--tls-key[serve --http: TLS key file]:file:_files' \
                        '--http-allow-insecure[serve --http: allow plain HTTP on a trusted private network]' \
                        '--check[serve: list skipped skills without serving]' \
                        '--no-tui[Disable interactive menus]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                hooks)
                    if [[ ${words[2]} == (external|blocked) ]] && (( CURRENT > 2 )); then
                        shift words; (( CURRENT-- ))
                        _arguments \
                            '1:command:(list add remove)' \
                            '--command[Hook command pattern; * matches anything]:pattern:' \
                            '--file[Hook file or folder name, not a path]:name:' \
                            '--dry-run[Preview changes]' \
                            '-n[Preview changes]' \
                            '--json[JSON output]' \
                            $global_flags \
                            '--help[Show help]'
                    else
                        _arguments \
                            '1:command:(add blocked disable edit enable external import list remove restore sync)' \
                            '--file[Entry or native file]:file:_files' \
                            '--from[Import Agent]:agent:' \
                            '--sync[Sync after saving]' \
                            '--replace[Replace an existing entry]' \
                            '--keep-files[remove: leave Agent entries as they are]' \
                            '--trust[sync: record Codex trust]' \
                            '(-y --yes)'{-y,--yes}'[sync --trust: record trust without asking]' \
                            '--revision[Preview revision]:revision:' \
                            '--dry-run[Preview changes]' \
                            '-n[Preview changes]' \
                            '--json[JSON output]' \
                            $global_flags \
                            '--help[Show help]'
                    fi
                    ;;
                plugin)
                    _arguments \
                        '1:command:(add discover import unimport list inspect sync check update enable disable remove prune unpack)' \
                        '--target[Receiving target]:target:(claude codex cursor antigravity agy antigravity-cli copilot grok muse kimi hermes devin pi pi-roam opencode omp herdr-app)' \
                        '--from[Import target]:target:(claude codex cursor antigravity agy antigravity-cli copilot grok muse kimi hermes devin pi opencode omp)' \
                        '--plugin[Source plugin]:name:' \
                        '--name[Logical package name]:name:' \
                        '--source-ref[Git branch, tag or commit]:ref:' \
                        '--entry[OpenCode or Herdr entry path]:path:' \
                        '--place[Require adding the Herdr mod panel to the current layout]' \
                        '--no-place[Install a Herdr mod without changing the layout]' \
                        '--revision[Preview revision]:revision:' \
                        '--all[Update all managed plugins (update only)]' \
                        '-a[Update all managed plugins (update only)]' \
                        '--into[Subdirectory under skills source (unpack)]:dir:' \
                        '--skills[Comma-separated skills include list (unpack)]:skills:' \
                        '--exclude-skills[Comma-separated skills exclude list (unpack)]:skills:' \
                        '--all-skills[Keep all skills (unpack)]' \
                        '--no-skills[Keep no skills (unpack)]' \
                        '--mcp[Comma-separated MCP include list (unpack)]:servers:' \
                        '--exclude-mcp[Comma-separated MCP exclude list (unpack)]:servers:' \
                        '--all-mcp[Keep all portable MCP servers (unpack)]' \
                        '--no-mcp[Keep no MCP servers (unpack)]' \
                        '--force[Overwrite collisions or local edits]' \
                        '-f[Overwrite collisions or local edits]' \
                        '--accept-audit[Accept audit findings (unpack, update)]' \
                        '--yes[Confirm MCP servers that are added or changed (unpack, update)]' \
                        '-y[Confirm MCP servers that are added or changed (unpack, update)]' \
                        '--skip-audit[Skip security audit]' \
                        '--share[Share the native ID in config (import)]' \
                        '--accept-native[Install declared native IDs (sync, update)]' \
                        '--machine-local[Save the selection on this machine only (enable, disable)]' \
                        '--audit-threshold[Override audit block threshold]:threshold:' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--json[JSON output]' \
                        '--no-tui[Disable interactive menus]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                install)
                    _arguments \
                        '1:source:_files' \
                        '--name[Custom skill name]:name:' \
                        '--force[Overwrite existing]' \
                        '-f[Overwrite existing]' \
                        '--update[Update if exists]' \
                        '-u[Update if exists]' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--frozen[Fail unless skills match the lockfile]' \
                        '--from-command[Install the skills a CLI ships by running its command]:command:' \
                        '--skip-audit[Skip security audit]' \
                        '--audit-verbose[Verbose audit output]' \
                        '--audit-threshold[Set audit threshold]:level:(low medium high critical)' \
                        '--threshold[Set audit threshold]:level:(low medium high critical)' \
                        '-T[Set audit threshold]:level:(low medium high critical)' \
                        '--branch[Checkout specific branch]:branch:' \
                        '-b[Checkout specific branch]:branch:' \
                        '--track[Track the repository]' \
                        '-t[Track the repository]' \
                        '--kind[Filter by kind]:kind:(skill agent)' \
                        '--agent[Install specific agents]:agents:' \
                        '-a[Install specific agents]:agents:' \
                        '--skill[Install specific skills]:skills:' \
                        '-s[Install specific skills]:skills:' \
                        '--exclude[Exclude items]:names:' \
                        '--into[Custom destination path]:path:' \
                        '--all[Install all items]' \
                        '--yes[Skip confirmation]' \
                        '-y[Skip confirmation]' \
                        '--json[JSON output]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                uninstall)
                    _arguments \
                        '1:scope:(agents)' \
                        '--all[Remove all enabled skills]' \
                        '--force[Skip confirmation]' \
                        '-f[Skip confirmation]' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--json[JSON output]' \
                        '--group[Uninstall by group]:group:' \
                        '-G[Uninstall by group]:group:' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                link)
                    _arguments \
                        '1:path:_files -/' \
                        '--name[Link name in the source]:name:' \
                        '--enable[Set follow_source_links: true]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                unlink)
                    _arguments \
                        '1:name:' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                move)
                    _arguments \
                        '*:skill, folder or destination:' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--force[Accept a target name collision]' \
                        '-f[Accept a target name collision]' \
                        '--json[JSON output]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                list)
                    _arguments \
                        '1:type:(agents)' \
                        '--verbose[Show detailed information]' \
                        '-v[Show detailed information]' \
                        '--json[JSON output]' \
                        '-j[JSON output]' \
                        '--no-tui[Skip interactive TUI]' \
                        '--type[Filter by type]:type:(tracked local github)' \
                        '-t[Filter by type]:type:(tracked local github)' \
                        '--status[Filter by status]:status:(all enabled disabled)' \
                        '--sort[Sort by]:order:(name newest oldest)' \
                        '-s[Sort by]:order:(name newest oldest)' \
                        '--all[List skills + agents]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                sync)
                    _arguments \
                        '1:scope:(agents extras mcp hooks plugins)' \
                        '--all[Sync skills + agents + extras]' \
                        '--plugins[With --all, also sync plugins]' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--force[Force sync]' \
                        '-f[Force sync]' \
                        '--json[JSON output]' \
                        '--quiet[Suppress token summary]' \
                        '-q[Suppress token summary]' \
                        '*--replace-entry[mcp: back up and overwrite an unmanaged Agent entry (target:server)]:entry:' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                status)
                    _arguments \
                        '--json[JSON output]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                diff)
                    _arguments \
                        '1:scope:(agents)' \
                        '--no-tui[Skip interactive TUI]' \
                        '--patch[Show unified diff patch]' \
                        '--stat[Show statistics]' \
                        '--json[JSON output]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                backup)
                    if (( CURRENT > 2 )) && [[ ${words[2]} == files ]]; then
                        shift words; (( CURRENT-- ))
                        local -a file_flags
                        case "${words[2]}" in
                            retention) file_flags=('--keep[Versions per kind]:count:' '--days[Age in days]:days:' '--max-mb[Total size in MiB]:size:') ;;
                            cleanup|delete|purge)
                                file_flags=('--confirm[Apply preview token]:token:' '--dry-run[Preview changes]' '-n[Preview changes]')
                                [[ ${words[2]} == cleanup ]] && file_flags+=('--missing[Include missing files only]')
                                ;;
                            restore) file_flags=('--unlink[Replace a symlink]' '--dry-run[Preview changes]' '-n[Preview changes]') ;;
                        esac
                        _arguments \
                            '1:files command:(list show restore cleanup delete purge retention)' \
                            $file_flags \
                            $global_flags \
                            '--help[Show help]' \
                            '-h[Show help]'
                        return
                    fi
                    local -a backup_subcmds
                    backup_subcmds=(
                        'files:Versions of single files skillshare rewrote'
                        'agents:Back up agents'
                    )
                    _arguments -C \
                        '1:subcommand:->subcmd' \
                        '--list[List existing backups]' \
                        '-l[List existing backups]' \
                        '--cleanup[Remove old backups and abandoned incomplete directories]' \
                        '-c[Remove old backups and abandoned incomplete directories]' \
                        '--delete[Delete one backup]:timestamp:' \
                        '--all[Back up skills + agents]' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--target[Backup specific target]:target:' \
                        '-t[Backup specific target]:target:' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    case $state in
                        subcmd)
                            _describe 'subcommand' backup_subcmds
                            ;;
                    esac
                    ;;
                restore)
                    _arguments \
                        '1:scope:(agents)' \
                        '--from[Restore from timestamp]:timestamp:' \
                        '-f[Restore from timestamp]:timestamp:' \
                        '--force[Overwrite non-empty target directory]' \
                        '(-y --yes)'{-y,--yes}'[Restore a backup of another folder without asking]' \
                        '--all[Restore skills + agents]' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--no-tui[Skip interactive TUI]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                collect)
                    _arguments \
                        '1:scope:(agents)' \
                        '--all[Collect from all targets]' \
                        '-a[Collect from all targets]' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--force[Overwrite existing]' \
                        '-f[Overwrite existing]' \
                        '--json[JSON output]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                pull)
                    _arguments \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--force[Force pull]' \
                        '-f[Force pull]' \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                push)
                    _arguments \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--pull[Merge remote changes before pushing, then sync]' \
                        '--message[Commit message]:message:' \
                        '-m[Commit message]:message:' \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                commit)
                    _arguments \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--message[Commit message]:message:' \
                        '-m[Commit message]:message:' \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                doctor)
                    _arguments \
                        '--json[JSON output]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                # Project command
                project)
                    _arguments \
                        '1:project command:(list show add edit sync remove localize share)' \
                        '2:project: ' \
                        '*--target[Replace targets]:target:(adal aiderdesk amp antigravity antigravity-cli astrbot augment autohand-code bob claw claw-code claude cline codearts codebuddy codestudio codex comate commandcode continue copilot cortex crow crush cuga cursor deepagents deepseek-harness devin dexto droid firebender forgecode freebuff fx gemini gitlab-duo goose grok hermes iflow jazz jcode junie kilocode kimchi kimi kimi-code kiro kode letta lingma mcpjam minimax-code muse neovate omp ona openclaw opencode openhands pi pi-roam pochi posit-assistant purecode qoder qoder-cn qwen reasonix replit roo rovodev tabnine trae trae-cn universal verdent vibe warp windsurf witsy workbuddy xcode-claude xcode-codex xum zcode zed zencoder)' \
                        '--name[Set project name]:name: ' \
                        '--skills[Enable skills]' \
                        '--no-skills[Disable skills]' \
                        '--agents[Enable agents]' \
                        '--no-agents[Disable agents]' \
                        '--git-exclude[List delivered files in Git info/exclude]' \
                        '--no-git-exclude[Stop listing delivered files in Git info/exclude]' \
                        '--skills-mode[Set skills mode]:mode:(merge symlink copy)' \
                        '--agents-mode[Set agents mode]:mode:(merge symlink copy)' \
                        '--skills-naming[Set skills naming]:naming:(flat standard prefixed)' \
                        '*--skills-include[Replace skills include filters]:pattern: ' \
                        '*--skills-exclude[Replace skills exclude filters]:pattern: ' \
                        '*--agents-include[Replace agents include filters]:pattern: ' \
                        '*--agents-exclude[Replace agents exclude filters]:pattern: ' \
                        '*--add-include[Edit: add a skills include filter]:pattern: ' \
                        '*--add-exclude[Edit: add a skills exclude filter]:pattern: ' \
                        '*--remove-include[Edit: remove a skills include filter]:pattern: ' \
                        '*--remove-exclude[Edit: remove a skills exclude filter]:pattern: ' \
                        '*--add-agent-include[Edit: add an agents include filter]:pattern: ' \
                        '*--add-agent-exclude[Edit: add an agents exclude filter]:pattern: ' \
                        '*--remove-agent-include[Edit: remove an agents include filter]:pattern: ' \
                        '*--remove-agent-exclude[Edit: remove an agents exclude filter]:pattern: ' \
                        '*--scan[Also add Git checkouts below this folder]:folder:_directories' \
                        '--machine-local[Save a new project on this machine only]' \
                        '--shared[Save in config.yaml, or also remove its copy]' \
                        '--force[Edit, remove: also remove links whose source is not available or empty]' \
                        '-f[Edit, remove: also remove links whose source is not available or empty]' \
                        '--sync[Sync after add or edit]' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--yes[Skip remove or share confirmation]' \
                        '--json[JSON output]' \
                        '--global[Use global config]' \
                        '-g[Use global config]' \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                # End project command
                target)
                    local -a target_subcmds
                    target_subcmds=(
                        'add:Add a target'
                        'remove:Unlink target and restore skills'
                        'list:List all targets'
                    )
                    _arguments -C \
                        '1:subcommand:->subcmd' \
                        '--json[JSON output]' \
                        '--no-tui[Skip interactive TUI]' \
                        '--mode[Set sync mode]:mode:(merge copy symlink)' \
                        '-m[Set sync mode]:mode:(merge copy symlink)' \
                        '--agent-mode[Set agents sync mode]:mode:(merge copy symlink)' \
                        '--target-naming[Set naming]:naming:(flat standard prefixed)' \
                        '--add-include[Add include filter]:pattern:' \
                        '--add-exclude[Add exclude filter]:pattern:' \
                        '--remove-include[Remove include filter]:pattern:' \
                        '--remove-exclude[Remove exclude filter]:pattern:' \
                        '--add-agent-include[Add agent include filter]:pattern:' \
                        '--add-agent-exclude[Add agent exclude filter]:pattern:' \
                        '--remove-agent-include[Remove agent include filter]:pattern:' \
                        '--remove-agent-exclude[Remove agent exclude filter]:pattern:' \
                        '--agent[With add: the Agent this is another account of]:agent:(claude codex opencode pi omp muse)' \
                        '--config-dir[With add: the config directory of that account]:dir:_files -/' \
                        '--cli[With add: the executable for its plugin commands and skillshare run]:executable:_command_names' \
                        '--data-dir[With add: the folder a Muse account reads as $XDG_DATA_HOME/muse]:directory:_files -/' \
                        '--skills=[Sync skills to this target]:enabled:(true false)' \
                        '--no-skills[With add: do not sync skills]' \
                        '--all[With remove: remove all targets]' \
                        '-a[With remove: remove all targets]' \
                        '--force[With remove: remove even when the source folder is not available or empty]' \
                        '-f[With remove: remove even when the source folder is not available or empty]' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    case $state in
                        subcmd)
                            _describe 'subcommand' target_subcmds
                            ;;
                    esac
                    ;;
                upgrade)
                    _arguments \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--force[Force upgrade]' \
                        '-f[Force upgrade]' \
                        '--skill[Install built-in skill]' \
                        '--cli[Upgrade CLI]' \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                update)
                    _arguments \
                        '1:scope:(agents)' \
                        '--all[Update all]' \
                        '-a[Update all]' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--force[Force update]' \
                        '-f[Force update]' \
                        '--merge[Merge upstream changes into local edits]' \
                        '--skip-audit[Skip security audit]' \
                        '--audit-threshold[Set audit threshold]:level:(low medium high critical)' \
                        '--threshold[Set audit threshold]:level:(low medium high critical)' \
                        '-T[Set audit threshold]:level:(low medium high critical)' \
                        '--diff[Show changes]' \
                        '--audit-verbose[Verbose audit output]' \
                        '--prune[Prune items]' \
                        '--discover[Also install skills added upstream]' \
                        '--json[JSON output]' \
                        '--group[Update by group]:group:' \
                        '-G[Update by group]:group:' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                check)
                    _arguments \
                        '1:scope:(agents)' \
                        '--json[JSON output]' \
                        '--diff[Show changes since install]' \
                        '--exit-code[Exit 1 when anything is not up to date]' \
                        '--all[Check skills and agents]' \
                        '--group[Check by group]:group:' \
                        '-G[Check by group]:group:' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                new)
                    _arguments \
                        '--pattern[Use a design pattern]:pattern:(tool-wrapper generator reviewer inversion pipeline none)' \
                        '-P[Use a design pattern]:pattern:(tool-wrapper generator reviewer inversion pipeline none)' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                search)
                    _arguments \
                        '--json[JSON output]' \
                        '--list[List results only]' \
                        '-l[List results only]' \
                        '--hub[Search a hub index]:url:' \
                        '--limit[Maximum results]:count:' \
                        '-n[Maximum results]:count:' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                trash)
                    local -a trash_subcmds
                    trash_subcmds=(
                        'skills:Trashed skills (default)'
                        'agents:Trashed agents'
                        'list:List trashed items'
                        'restore:Restore from trash'
                        'delete:Delete permanently'
                        'empty:Clear all trash'
                    )
                    _arguments -C \
                        '1:subcommand:->subcmd' \
                        '--all[Include skills + agents]' \
                        '--force[Empty without asking]' \
                        '-f[Empty without asking]' \
                        '--no-tui[Skip interactive TUI]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    case $state in
                        subcmd)
                            _describe 'subcommand' trash_subcmds
                            ;;
                    esac
                    ;;
                audit)
                    if (( CURRENT > 2 )) && [[ ${words[2]} == rules ]]; then
                        shift words; (( CURRENT-- ))
                        if (( CURRENT == 3 )) && [[ ${words[2]} == builtin ]]; then
                            _values 'built-in rules' on off
                            return
                        fi
                        _arguments \
                            '1:rules command:(disable enable severity reset init builtin)' \
                            '--pattern[Filter by pattern name]:pattern:' \
                            '--severity[Filter by minimum severity]:level:(critical high medium low info)' \
                            '--disabled[Only show disabled rules]' \
                            '--format[Output format]:format:(json)' \
                            '--no-tui[Skip interactive TUI]' \
                            '(-y --yes)'{-y,--yes}'[Turn off built-in rules without asking]' \
                            $global_flags \
                            '--help[Show help]' \
                            '-h[Show help]'
                        return
                    fi
                    local -a audit_subcmds
                    audit_subcmds=(
                        'rules:Manage security rules'
                        'agents:Audit agents'
                    )
                    _arguments -C \
                        '1:subcommand:->subcmd' \
                        '--min-severity[Display minimum severity]:level:(critical high medium low info)' \
                        '--init-rules[Initialize audit rules]' \
                        '--json[JSON output]' \
                        '--format[Output format]:format:(text json sarif markdown)' \
                        '--quiet[Suppress output]' \
                        '-q[Suppress output]' \
                        '--yes[Skip confirmation]' \
                        '-y[Skip confirmation]' \
                        '--no-tui[Skip interactive TUI]' \
                        '--respect-accepted[Do not fail on findings accepted earlier]' \
                        '--threshold[Block threshold]:level:(low medium high critical)' \
                        '-T[Block threshold]:level:(low medium high critical)' \
                        '--group[Filter by group]:group:' \
                        '-G[Filter by group]:group:' \
                        '--profile[Security profile]:profile:(default strict permissive)' \
                        '--dedupe[Deduplication mode]:mode:(legacy global)' \
                        '--analyzer[Enable analyzer]:analyzer:(static dataflow tier integrity metadata structure cross-skill)' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    case $state in
                        subcmd)
                            _describe 'subcommand' audit_subcmds
                            ;;
                    esac
                    ;;
                hub)
                    if (( CURRENT > 2 )); then
                        local -a hub_sub_flags
                        case ${words[2]} in
                            index)
                                hub_sub_flags=(
                                    '--source[Source directory to scan]:path:_files -/'
                                    '-s[Source directory to scan]:path:_files -/'
                                    '--output[Output path]:path:_files'
                                    '-o[Output path]:path:_files'
                                    '--full[Full index]'
                                    '--audit[Include audit risk scores]'
                                )
                                ;;
                            add)
                                hub_sub_flags=(
                                    '--label[Label for the hub]:label:'
                                    '-l[Label for the hub]:label:'
                                )
                                ;;
                            default)
                                hub_sub_flags=(
                                    '--reset[Clear default hub]'
                                )
                                ;;
                        esac
                        shift words; (( CURRENT-- ))
                        _arguments $hub_sub_flags $global_flags '--help[Show help]' '-h[Show help]'
                        return
                    fi
                    local -a hub_subcmds
                    hub_subcmds=(
                        'add:Add hub'
                        'list:List hubs'
                        'remove:Remove hub'
                        'default:Set default hub'
                        'index:Create skill index'
                        'help:Show help'
                    )
                    _arguments -C \
                        '1:subcommand:->subcmd' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    case $state in
                        subcmd)
                            _describe 'subcommand' hub_subcmds
                            ;;
                    esac
                    ;;
                log)
                    _arguments \
                        '--audit[Show audit logs]' \
                        '-a[Show audit logs]' \
                        '--clear[Clear logs]' \
                        '-c[Clear logs]' \
                        '--json[JSON output]' \
                        '--no-tui[Skip interactive TUI]' \
                        '--stats[Show statistics]' \
                        '--cmd[Filter by command]:command:' \
                        '--status[Filter by status]:status:(ok error)' \
                        '--since[Filter by date]:date:' \
                        '--tail[Show last N entries]:count:' \
                        '-t[Show last N entries]:count:' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                ui)
                    _arguments \
                        '1:subcommand:(start stop)' \
                        '--port[Set port]:port:' \
                        '--host[Set host]:host:' \
                        '--base-path[Base path prefix for reverse proxy]:path:' \
                        '-b[Base path prefix for reverse proxy]:path:' \
                        '*--trusted-origin[Also answer at this origin]:origin:' \
                        '--no-open[Do not open browser]' \
                        '--clear-cache[Clear cached UI assets]' \
                        '--app[Open as app window (start only)]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                tui)
                    _arguments \
                        '1:state:(on off)' \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                extras)
                    if (( CURRENT > 2 )); then
                        local -a extras_sub_flags
                        if [[ ${words[2]} == memory ]]; then
                            shift words; (( CURRENT-- ))
                            if (( CURRENT == 2 )); then
                                _arguments '1:command:(init list show write delete instructions recall doctor brief handoff resume archive restore recap)' $global_flags '--help[Show help]' '-h[Show help]'
                            else
                                case ${words[2]} in
                                    recall) extras_sub_flags=('--limit[Maximum hits]:count:' '--include-superseded[Include old decisions]' '--include-archived[Include archived notes]' '--include-skipped[Include indexes, logs, drafts and deprecated notes]' '--related[Follow links and backlinks]') ;;
                                    archive) extras_sub_flags=('--reason[Why the note no longer applies]:reason:' '--version[Last read hash]:hash:') ;;
                                    restore) extras_sub_flags=('--version[Last read hash]:hash:') ;;
                                    init) extras_sub_flags=('--log[Record note changes in log.md]') ;;
                                    recap) extras_sub_flags=('--days[Days to look back]:count:') ;;
                                    brief) extras_sub_flags=('--query[Search terms]:query:' '--budget[Character budget]:count:' '--handoffs[Include local handoffs]' '--related[Follow links and backlinks]' '--compact[Only selected sections in JSON]') ;;
                                    handoff) extras_sub_flags=('--from[Input file or stdin]:file:_files' '--apply[Apply creation or deletion]' '--completed[List completed handoffs]' '--delete[Delete a completed handoff]' '--version[Last read hash]:hash:') ;;
                                    resume) extras_sub_flags=('--claim[Claim task]:owner:' '--complete[Complete task]' '--version[Last read hash]:hash:') ;;
                                    list) extras_sub_flags=('--search[Search names and content]:text:') ;;
                                    delete) extras_sub_flags=('--version[Last read hash]:hash:') ;;
                                    show) extras_sub_flags=('--lines[Read source lines]:start-end:') ;;
                                    doctor) extras_sub_flags=('--suggest[Suggest notes to compare or review]') ;;
                                    write) extras_sub_flags=('--lines[Replace body lines]:start-end:' '--preview[Check draft without writing]' '--from[Input file or stdin]:file:_files' '--version[Last read hash]:hash:') ;;
                                    instructions) extras_sub_flags=('--update-mode[How agents update notes]:mode:(passive active)') ;;
                                esac
                                shift words; (( CURRENT-- ))
                                _arguments '1:note: ' $extras_sub_flags '--json[JSON output]' $global_flags '--help[Show help]' '-h[Show help]'
                            fi
                            return
                        fi
                        case ${words[2]} in
                            init)
                                extras_sub_flags=(
                                    '--target[Target directory]:path:_files -/'
                                    '--mode[Sync mode]:mode:(merge copy symlink import prepend append)'
                                    '--source[Custom source directory]:path:_files -/'
                                    '--file[Single-file extra]:file:_files'
                                    '--as[Target filename]:filename:'
                                    '--flatten[Flatten subdirectory files]'
                                    '*--include[Sync only matching files]:pattern:'
                                    '*--exclude[Skip matching files]:pattern:'
                                    '--force[Overwrite existing extra]'
                                    '--no-tui[Skip interactive TUI]'
                                )
                                ;;
                            list)
                                extras_sub_flags=(
                                    '--json[JSON output]'
                                    '--no-tui[Skip interactive TUI]'
                                )
                                ;;
                            remove)
                                extras_sub_flags=(
                                    '--force[Skip confirmation]'
                                    '-f[Skip confirmation]'
                                    '--prune[Also remove the synced files from its targets]'
                                )
                                ;;
                            collect)
                                extras_sub_flags=(
                                    '--from[Target directory to collect from]:path:_files -/'
                                    '--dry-run[Preview changes]'
                                    '--force[Overwrite existing files]'
                                    '-f[Overwrite existing files]'
                                )
                                ;;
                            source)
                                ;;
                            *)
                                extras_sub_flags=(
                                    '--mode[Change sync mode]:mode:(merge copy symlink import prepend append)'
                                    '--target[Target for --mode]:path:_files -/'
                                    '--flatten[Enable flatten]'
                                    '--no-flatten[Disable flatten]'
                                    '*--add-include[Add an include pattern]:pattern:'
                                    '*--add-exclude[Add an exclude pattern]:pattern:'
                                    '*--remove-include[Remove an include pattern]:pattern:'
                                    '*--remove-exclude[Remove an exclude pattern]:pattern:'
                                    '--add-target[Add a target]:path:_files -/'
                                    '--as[Target filename]:filename:'
                                    '--remove-target[Detach a target]:path:_files -/'
                                    '--prune[Also delete managed files]'
                                )
                                ;;
                        esac
                        shift words; (( CURRENT-- ))
                        _arguments $extras_sub_flags $global_flags '--help[Show help]' '-h[Show help]'
                        return
                    fi
                    local -a extras_subcmds
                    extras_subcmds=(
                        'init:Create extra resource type'
                        'list:List extras with sync status'
                        'remove:Remove extra resource type'
                        'collect:Collect local files into extras'
                        'source:Show/set extras source'
                        'memory:Manage shared Markdown notes'
                    )
                    _arguments -C \
                        '1:subcommand:->subcmd' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    case $state in
                        subcmd)
                            _describe 'subcommand' extras_subcmds
                            ;;
                    esac
                    ;;
                enable)
                    _arguments \
                        '--kind[Resource kind]:kind:(skill agent)' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--json[JSON output]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                disable)
                    _arguments \
                        '--kind[Resource kind]:kind:(skill agent)' \
                        '--dry-run[Preview changes]' \
                        '-n[Preview changes]' \
                        '--json[JSON output]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                analyze)
                    _arguments \
                        '--verbose[Show detailed information]' \
                        '-v[Show detailed information]' \
                        '--filter[Filter skills by name or path]:text:' \
                        '--fail-on[Exit 1 on lint issues at or above a severity]:severity:(error warning)' \
                        '--no-tui[Skip interactive TUI]' \
                        '--json[JSON output]' \
                        $global_flags \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
                completion)
                    _arguments \
                        '1:shell:(bash zsh fish powershell nushell)' \
                        '--install[Install completion script]' \
                        '--help[Show help]' \
                        '-h[Show help]'
                    ;;
            esac
            ;;
    esac
}

_skillshare "$@"

# Auto-detect aliases and register completion for them
() {
    local _ss_name
    for _ss_name in ${(k)aliases}; do
        [[ "${aliases[$_ss_name]}" == "skillshare" ]] && compdef _skillshare $_ss_name
    done
}
`
