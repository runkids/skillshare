//go:build !online

package integration

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/testutil"
)

func TestCompletion_Updates_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for _, shell := range []string{"bash", "zsh", "fish", "powershell", "nushell"} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, "updates")
	}
}

func TestCompletion_Run_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for shell, want := range map[string][]string{
		"bash":       {"doctor run target", `run)        [[ ${cword} -eq 2 ]]`},
		"zsh":        {"'run:Start the Agent of a target'", "'1:target:' '*::Agent argument:_files'"},
		"fish":       {"-a run -d 'Start the Agent of a target'", "__fish_skillshare_using_command run; and test (count (commandline -opc)) -eq 2' -l dry-run"},
		"powershell": {"@{ Name = 'run'; Desc = 'Start the Agent of a target' }", "'run' = '--dry-run', '-n', '--json'"},
		// Its own extern without short flags: the one of skillshare would turn the Agent's -p into --project.
		"nushell": {`{ value: "run", description: "Start the Agent of a target" }`, "export extern \"skillshare run\" [\n    target?: string\n    ...args: string\n    --dry-run  "},
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		for _, w := range want {
			result.AssertOutputContains(t, w)
		}
	}
}

func TestCompletion_AnalyzeFailOn_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for _, shell := range []string{"bash", "zsh", "fish", "powershell", "nushell"} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, "fail-on")
	}
}

func TestCompletion_Bash_OutputsScript(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("completion", "bash")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "complete -F _skillshare skillshare")
	for _, cmd := range []string{"sync", "install", "list", "target", "commit", "completion"} {
		result.AssertOutputContains(t, cmd)
	}
}

func TestCompletion_ProjectLocalize_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for _, shell := range []string{"bash", "zsh", "fish", "powershell", "nushell"} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, "localize")
		result.AssertOutputContains(t, "share")
		result.AssertOutputContains(t, "machine-local")
		scan := "--scan"
		if shell == "fish" {
			scan = "-l scan"
		}
		result.AssertOutputContains(t, scan)
	}
}

func TestCompletion_Trash_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for shell, want := range map[string][]string{
		"bash":       {`trash_subcmds="skills agents `, `trash_flags="--all --force -f `},
		"zsh":        {"'skills:Trashed skills (default)'", "'--force[Empty without asking]'"},
		"fish":       {"__fish_skillshare_using_command trash' -a skills", "__fish_skillshare_using_command trash' -l force -s f"},
		"powershell": {"@{ Name = 'skills'; Desc = 'Trashed skills (default)' }", "'trash' = '--all', '--force', '-f'"},
		"nushell":    {`{ value: "skills", description: "Trashed skills (default)" }`, "--force(-f)              # Empty without asking"},
	} {
		t.Run(shell, func(t *testing.T) {
			result := sb.RunCLI("completion", shell)
			result.AssertSuccess(t)
			for _, w := range want {
				result.AssertOutputContains(t, w)
			}
		})
	}
}

func TestCompletion_PluginUnimport_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for _, shell := range []string{"bash", "zsh", "fish", "powershell", "nushell"} {
		t.Run(shell, func(t *testing.T) {
			result := sb.RunCLI("completion", shell)
			result.AssertSuccess(t)
			result.AssertOutputContains(t, "unimport")
		})
	}
}

func TestCompletion_Zsh_OutputsScript(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("completion", "zsh")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "#compdef skillshare")
	result.AssertOutputContains(t, "_skillshare")
}

func TestCompletion_Fish_OutputsScript(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("completion", "fish")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "complete -c skillshare")
	result.AssertOutputContains(t, "__fish_skillshare_no_subcommand")
}

func TestCompletion_PowerShell_OutputsScript(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("completion", "powershell")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Register-ArgumentCompleter")
}

func TestCompletion_Nushell_OutputsScript(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("completion", "nushell")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "export extern \"skillshare\"")
}

func TestCompletion_BackupCleanupDescription(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for _, shell := range []string{"fish", "zsh", "nushell"} {
		t.Run(shell, func(t *testing.T) {
			result := sb.RunCLI("completion", shell)
			result.AssertSuccess(t)
			result.AssertOutputContains(t, "Remove old backups and abandoned incomplete directories")
		})
	}
}

func TestCompletion_MCPCheck_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, subcommands := range map[string]string{
		"bash":       "add check edit import list remove restore serve",
		"zsh":        "(add check edit import list remove restore serve)",
		"fish":       "-a 'add check edit import list remove restore serve'",
		"powershell": "@{ Name = 'serve'; Desc = 'MCP serve' }",
		"nushell":    "[add check edit import list remove restore serve]",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, subcommands)
		result.AssertOutputContains(t, "no-dns")
		result.AssertOutputContains(t, "live")
		result.AssertOutputContains(t, "accept-tools")
		// Match the MCP client list, rather than Hermes's and OpenClaw's independent skill/plugin target lists.
		if shell == "powershell" {
			result.AssertOutputContains(t, "'goose', 'hermes', 'junie'")
			result.AssertOutputContains(t, "'lmstudio', 'muse', 'openclaw', 'warp'")
		} else {
			result.AssertOutputContains(t, "goose hermes junie")
			result.AssertOutputContains(t, "lmstudio muse openclaw warp")
		}
		// The Agents target add --agent takes, Muse included.
		if shell == "powershell" {
			result.AssertOutputContains(t, "'pi', 'omp', 'muse')")
		} else {
			result.AssertOutputContains(t, "opencode pi omp muse")
		}
		result.AssertOutputContains(t, "timeout")
		for _, flag := range []string{"tools-allow", "tools-deny", "http-allow-insecure"} {
			result.AssertOutputContains(t, flag)
		}
		result.AssertOutputNotContains(t, "direct-tools")
		result.AssertOutputNotContains(t, "tools-expose")
	}
}

func TestCompletion_CheckDiff_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, flag := range map[string]string{
		"bash":       `check_flags="--json --diff `,
		"zsh":        "'--diff[Show changes since install]'",
		"fish":       "check' -l diff",
		"powershell": "'check' = '--json', '--diff'",
		"nushell":    "--diff                   # Show changes since install",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, flag)
	}
}

func TestCompletion_CheckExitCode_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, flag := range map[string]string{
		"bash":       `--diff --exit-code `,
		"zsh":        "'--exit-code[Exit 1 when anything is not up to date]'",
		"fish":       "check' -l exit-code",
		"powershell": "'--diff', '--exit-code'",
		"nushell":    "--exit-code              # Exit 1 when anything is not up to date",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, flag)
	}
}

func TestCompletion_InstallFrozen_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, flag := range map[string]string{
		"bash":       "--yes -y --frozen --json",
		"zsh":        "'--frozen[Fail unless skills match the lockfile]'",
		"fish":       "install' -l frozen",
		"powershell": "'-y', '--frozen'",
		"nushell":    "--frozen                 # Fail unless skills match the lockfile",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, flag)
	}
}

func TestCompletion_InstallFromCommand_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, flag := range map[string]string{
		"bash":       "--json --from-command",
		"zsh":        "'--from-command[Install the skills a CLI ships by running its command]:command:'",
		"fish":       "install' -l from-command -r",
		"powershell": "'--from-command'",
		"nushell":    "--from-command: string",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, flag)
	}
}

func TestCompletion_PluginAcceptAuditAndYes_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, flag := range map[string]string{
		"bash":       "--force -f --accept-audit --yes -y --skip-audit",
		"zsh":        "'--accept-audit[Accept audit findings (unpack, update)]'",
		"fish":       "plugin' -l yes -s y",
		"powershell": "'-f', '--accept-audit', '--yes', '-y'",
		"nushell":    "--accept-audit\n    --yes(-y)",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, flag)
	}
}

// Muse is a plugin target for both --target and --from, in every shell.
func TestCompletion_PluginTargetsIncludeMuse_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for _, shell := range []string{"bash", "zsh", "fish", "powershell", "nushell"} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		want := "copilot grok muse kimi"
		if shell == "powershell" {
			want = "'copilot', 'grok', 'muse', 'kimi'"
		}
		if got := strings.Count(result.Stdout, want); got != 2 {
			t.Errorf("%s: %q appears %d times, want 2 (--target and --from)", shell, want, got)
		}
	}
}

func TestCompletion_PluginMachineLocal_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, flag := range map[string]string{
		"bash":       "--accept-native --machine-local",
		"zsh":        "'--machine-local[Save the selection on this machine only (enable, disable)]'",
		"fish":       "plugin' -l machine-local -d",
		"powershell": "'--accept-native', '--machine-local'",
		"nushell":    "--accept-native\n    --machine-local",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, flag)
	}
}

func TestCompletion_PluginShareAndAcceptNative_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, flag := range map[string]string{
		"bash":       "--skip-audit --share --accept-native",
		"zsh":        "'--accept-native[Install declared native IDs (sync, update)]'",
		"fish":       "plugin' -l share -d",
		"powershell": "'--skip-audit', '--share', '--accept-native'",
		"nushell":    "--share\n    --accept-native",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, flag)
	}
}

func TestCompletion_AuditRespectAccepted_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, flag := range map[string]string{
		"bash":       `--no-tui --respect-accepted `,
		"zsh":        "'--respect-accepted[Do not fail on findings accepted earlier]'",
		"fish":       "audit' -l respect-accepted",
		"powershell": "'--no-tui', '--respect-accepted'",
		"nushell":    "--respect-accepted       # Do not fail on findings accepted earlier",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, flag)
	}
}

func TestCompletion_TargetCLIFlag_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, flag := range map[string]string{
		"bash":       "--config-dir --cli",
		"zsh":        "'--cli[",
		"fish":       "-l cli -r",
		"powershell": "'--config-dir', '--cli'",
		"nushell":    "--cli: string",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, flag)
	}
}

func TestCompletion_PushPullFlag_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, flag := range map[string]string{
		"bash":       `push_flags="--dry-run -n --pull`,
		"zsh":        "'--pull[",
		"fish":       "using_command push' -l pull",
		"powershell": "'push' = '--dry-run', '-n', '--pull'",
		"nushell":    "--pull                   # Merge remote",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, flag)
	}
}

func TestCompletion_Subcommands_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, subcommands := range map[string][]string{
		"bash": {
			`backup_subcmds="files agents"`,
			`backup_files_subcmds="list show restore cleanup delete purge retention"`,
			`extras_subcmds="init list remove collect source memory"`,
			`audit_rules_subcmds="disable enable severity reset init builtin"`,
			`audit_rules_flags="--pattern --severity --disabled --format --no-tui --yes -y --help -h"`,
			`ui_subcmds="start stop"`,
			"--base-path -b --trusted-origin",
		},
		"zsh": {
			"'files:Versions of single files skillshare rewrote'",
			"'1:files command:(list show restore cleanup delete purge retention)'",
			"'1:rules command:(disable enable severity reset init builtin)'",
			"'(-y --yes)'{-y,--yes}'[Turn off built-in rules without asking]'",
			"'1:subcommand:(start stop)'",
			"'*--trusted-origin[Also answer at this origin]:origin:'",
		},
		"fish": {
			"backup' -a files",
			"backup files' -a 'list show restore cleanup delete purge retention'",
			"audit rules' -a 'disable enable severity reset init builtin'",
			"audit rules' -l yes -s y",
			"ui' -a 'start stop'",
			"ui' -l trusted-origin -r",
		},
		"powershell": {
			"@{ Name = 'purge'; Desc = 'Preview deleting a file history' }",
			"'backup files' = @(",
			"'audit rules' = @(",
			"@{ Name = 'builtin'; Desc = 'Turn built-in rules on or off' }",
			"@{ Name = 'start'; Desc = 'Start a background UI server' }",
			"@{ Name = 'plugins'; Desc = 'Sync plugins' }",
			"'-b', '--trusted-origin'",
		},
		"nushell": {
			"--confirm: string",
			`export extern "skillshare backup files"`,
			`export extern "skillshare audit rules"`,
			`{ value: "builtin", description: "Turn built-in rules on or off" }`,
			`export extern "skillshare status"`,
			`subcommand?: string@"nu-complete skillshare ui"`,
			"--trusted-origin: string",
		},
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		for _, flag := range []string{"keep", "days", "max-mb", "missing", "confirm"} {
			prefix := "--"
			if shell == "fish" {
				prefix = "-l "
			}
			result.AssertOutputContains(t, prefix+flag)
		}
		for _, s := range subcommands {
			result.AssertOutputContains(t, s)
		}
		// Completed once, but not in the CLI: backup restore, extras mode, hub index --audit-skills.
		result.AssertOutputNotContains(t, "Restore from backup")
		result.AssertOutputNotContains(t, "Change sync mode or flatten")
		result.AssertOutputNotContains(t, "audit-skills")
	}
}

func TestCompletion_Hooks_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, want := range map[string][2]string{
		"bash":       {"add blocked disable edit enable external import list remove restore sync", "--keep-files --trust --yes -y"},
		"zsh":        {"(add blocked disable edit enable external import list remove restore sync)", "'(-y --yes)'{-y,--yes}'[sync --trust: record trust without asking]'"},
		"fish":       {"-a 'add blocked disable edit enable external import list remove restore sync'", "-s y -l yes -d 'sync --trust: record trust without asking'"},
		"powershell": {"@{ Name = 'sync'; Desc = 'Hooks sync' }", "'--keep-files', '--trust', '--yes', '-y'"},
		"nushell":    {"[add blocked disable edit enable external import list remove restore sync]", "--yes(-y) # sync --trust: record trust without asking"},
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, want[0])
		result.AssertOutputContains(t, want[1])
	}
}

func TestCompletion_RestoreYes_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, want := range map[string]string{
		"bash":       `restore_flags="--from -f --force --yes -y --all`,
		"zsh":        "'(-y --yes)'{-y,--yes}'[Restore a backup of another folder without asking]'",
		"fish":       "__fish_skillshare_using_command restore' -l yes -s y",
		"powershell": "'restore' = '--from', '-f', '--force', '--yes', '-y'",
		"nushell":    "--yes(-y)                # Restore a backup of another folder without asking",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, want)
	}
}

func TestCompletion_UnsupportedShell_Errors(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("completion", "tcsh")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "unsupported shell")
}

func TestCompletion_NoArgs_ShowsUsage(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("completion")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Usage  skillshare completion")
}

func TestCompletion_Install_WritesFile(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("completion", "bash", "--install")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "installed")

	destPath := filepath.Join(sb.Home, ".local", "share", "bash-completion", "completions", "skillshare")
	if _, err := os.Stat(destPath); os.IsNotExist(err) {
		t.Errorf("expected completion script at %s, but file does not exist", destPath)
	}

	assertCandidates(t, completeIn(t, "bash", "--noprofile", "--norc", "-c", `
source "$1"
COMP_WORDS=(skillshare hooks '')
COMP_CWORD=2
_skillshare
printf '%s\n' "${COMPREPLY[@]}"
`, "bash", destPath), "add", "disable", "edit", "enable", "external", "import", "list", "remove", "restore", "sync")
	assertCandidates(t, completeIn(t, "bash", "--noprofile", "--norc", "-c", `
source "$1"
COMP_WORDS=(skillshare sync '')
COMP_CWORD=2
_skillshare
printf '%s\n' "${COMPREPLY[@]}"
`, "bash", destPath), "agents", "extras", "mcp", "hooks", "plugins")
	assertCandidates(t, completeIn(t, "bash", "--noprofile", "--norc", "-c", `
source "$1"
COMP_WORDS=(skillshare hooks external '')
COMP_CWORD=3
_skillshare
printf '%s\n' "${COMPREPLY[@]}"
`, "bash", destPath), "list", "add", "remove")
	assertCandidates(t, completeIn(t, "bash", "--noprofile", "--norc", "-c", `
source "$1"
COMP_WORDS=(skillshare hooks external add --)
COMP_CWORD=4
_skillshare
printf '%s\n' "${COMPREPLY[@]}"
`, "bash", destPath), "--command", "--file", "--dry-run")
	assertCandidates(t, completeIn(t, "bash", "--noprofile", "--norc", "-c", `
source "$1"
COMP_WORDS=(skillshare mcp check --)
COMP_CWORD=3
_skillshare
printf '%s\n' "${COMPREPLY[@]}"
`, "bash", destPath), "--live", "--accept-tools", "--timeout", "--no-dns")
}

// zshCapture completes a command line in an interactive zsh under zpty and prints each
// candidate compadd receives. Arguments: the fpath directory, then the command line.
const zshCapture = `zmodload zsh/zpty
zpty z zsh -f -i
zpty -w z "PS1=''; fpath=($1 \$fpath); autoload -Uz compinit; compinit -u -d $1/.zcompdump"
zpty -w z "bindkey '^I' complete-word; comppostfuncs=( exit )"
zpty -w z 'compadd () {
  if [[ ${@[1,(i)(-|--)]} == *-(O|A|D)\ * ]]; then builtin compadd "$@"; return $?; fi
  typeset -a __hits
  builtin compadd -A __hits "$@"
  local h; for h in $__hits; do print -r -- "HIT:$h"; done
}'
zpty -w z "$2"$'\t'
local line
while zpty -r z line; do
  line=${line%$'\r'}
  # The first candidate can share a line with the echoed input; skip the echoed definition.
  [[ $line == *HIT:* && $line != *'HIT:$h'* ]] && print -r -- ${line##*HIT:}
done
zpty -d z
`

// completeIn runs a real shell and returns its candidates, one per line; it skips when
// the shell is not installed, as on most CI images.
func completeIn(t *testing.T, shell string, args ...string) []string {
	t.Helper()
	if _, err := exec.LookPath(shell); err != nil {
		t.Skipf("%s is not installed", shell)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, args...)
	cmd.Dir = t.TempDir()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", shell, args, err, out)
	}
	var candidates []string
	for _, line := range strings.Split(string(out), "\n") {
		// fish prints "candidate<TAB>description".
		if name, _, _ := strings.Cut(strings.TrimSpace(line), "\t"); name != "" {
			candidates = append(candidates, name)
		}
	}
	return candidates
}

func assertCandidates(t *testing.T, got []string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("missing completion %q in %q", w, got)
		}
	}
}

func TestCompletion_Fish_CompletesMCPCheck(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	result := sb.RunCLI("completion", "fish")
	result.AssertSuccess(t)
	script := filepath.Join(sb.Home, "skillshare.fish")
	if err := os.WriteFile(script, []byte(result.Stdout), 0644); err != nil {
		t.Fatal(err)
	}

	assertCandidates(t, completeIn(t, "fish", "--no-config", "-c", "source "+script+"; complete -C 'skillshare mcp '"), "add", "check", "edit", "import", "list", "remove", "restore")
	assertCandidates(t, completeIn(t, "fish", "--no-config", "-c", "source "+script+"; complete -C 'skillshare mcp check --'"), "--no-dns", "--live", "--accept-tools", "--timeout")
	assertCandidates(t, completeIn(t, "fish", "--no-config", "-c", "source "+script+"; complete -C 'skillshare mcp add --'"), "--url", "--target", "--sync", "--replace", "--dry-run", "--json", "--no-tui")
	assertCandidates(t, completeIn(t, "fish", "--no-config", "-c", "source "+script+"; complete -C 'skillshare backup '"), "files", "agents")
	assertCandidates(t, completeIn(t, "fish", "--no-config", "-c", "source "+script+"; complete -C 'skillshare hub index --'"), "--audit", "--full")
	assertCandidates(t, completeIn(t, "fish", "--no-config", "-c", "source "+script+"; complete -C 'skillshare extras '"), "init", "list", "remove", "collect", "source", "memory")
	assertCandidates(t, completeIn(t, "fish", "--no-config", "-c", "source "+script+"; complete -C 'skillshare extras memory '"), "init", "list", "show", "write", "delete", "instructions")
	assertCandidates(t, completeIn(t, "fish", "--no-config", "-c", "source "+script+"; complete -C 'skillshare extras memory write --'"), "--from", "--version")
	assertCandidates(t, completeIn(t, "fish", "--no-config", "-c", "source "+script+"; complete -C 'skillshare trash '"), "skills", "agents", "list", "restore", "delete", "empty")
	assertCandidates(t, completeIn(t, "fish", "--no-config", "-c", "source "+script+"; complete -C 'skillshare hooks external '"), "list", "add", "remove")
	assertCandidates(t, completeIn(t, "fish", "--no-config", "-c", "source "+script+"; complete -C 'skillshare hooks external add --'"), "--command", "--file", "--dry-run")
	if got := completeIn(t, "fish", "--no-config", "-c", "source "+script+"; complete -C 'skillshare hooks external add '"); slices.Contains(got, "remove") {
		t.Errorf("fish offers subcommands after one: %q", got)
	}
}

func TestCompletion_Zsh_CompletesMCPCheck(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	result := sb.RunCLI("completion", "zsh")
	result.AssertSuccess(t)
	dir := filepath.Join(sb.Home, "zsh-functions")
	capture := filepath.Join(sb.Home, "capture.zsh")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "_skillshare"), []byte(result.Stdout), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(capture, []byte(zshCapture), 0644); err != nil {
		t.Fatal(err)
	}

	completeIn(t, "zsh", "-n", filepath.Join(dir, "_skillshare"))
	assertCandidates(t, completeIn(t, "zsh", "-f", capture, dir, "skillshare mcp "), "add", "check", "edit", "import", "list", "remove", "restore")
	assertCandidates(t, completeIn(t, "zsh", "-f", capture, dir, "skillshare mcp check --"), "--no-dns", "--live", "--accept-tools", "--timeout")
	assertCandidates(t, completeIn(t, "zsh", "-f", capture, dir, "skillshare backup "), "files", "agents")
	assertCandidates(t, completeIn(t, "zsh", "-f", capture, dir, "skillshare backup files "), "list", "show", "restore", "cleanup", "delete", "purge", "retention")
	assertCandidates(t, completeIn(t, "zsh", "-f", capture, dir, "skillshare hub index --"), "--audit", "--full")
	assertCandidates(t, completeIn(t, "zsh", "-f", capture, dir, "skillshare extras "), "init", "list", "remove", "collect", "source", "memory")
	assertCandidates(t, completeIn(t, "zsh", "-f", capture, dir, "skillshare extras memory "), "init", "list", "show", "write", "delete", "instructions")
	assertCandidates(t, completeIn(t, "zsh", "-f", capture, dir, "skillshare extras memory write --"), "--from", "--version")
	assertCandidates(t, completeIn(t, "zsh", "-f", capture, dir, "skillshare trash "), "skills", "agents", "list", "restore", "delete", "empty")
	assertCandidates(t, completeIn(t, "zsh", "-f", capture, dir, "skillshare hooks external "), "list", "add", "remove")
	assertCandidates(t, completeIn(t, "zsh", "-f", capture, dir, "skillshare hooks external add --"), "--command", "--file", "--dry-run")
}

func TestCompletion_Memory_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for shell, commands := range map[string]string{
		"bash":       "init list show write delete instructions recall doctor brief handoff resume archive restore recap",
		"zsh":        "(init list show write delete instructions recall doctor brief handoff resume archive restore recap)",
		"fish":       "-a 'init list show write delete instructions recall doctor brief handoff resume archive restore recap'",
		"powershell": "'extras memory' = @(",
		"nushell":    "[init list show write delete instructions recall doctor brief handoff resume archive restore recap]",
	} {
		t.Run(shell, func(t *testing.T) {
			result := sb.RunCLI("completion", shell)
			result.AssertSuccess(t)
			result.AssertOutputContains(t, commands)
			for _, flag := range []string{"version", "search", "from", "update-mode", "recall", "doctor", "brief", "handoff", "resume", "limit", "include-superseded", "query", "budget", "handoffs", "apply", "claim", "complete", "include-archived", "include-skipped", "related", "compact", "lines", "suggest", "preview", "reason", "days"} {
				result.AssertOutputContains(t, flag)
			}
			// "log" alone is also the name of a command.
			result.AssertOutputContains(t, map[string]string{
				"bash":       `init) memory_flags="${memory_flags} --log" ;;`,
				"zsh":        "init) extras_sub_flags=('--log[Record note changes in log.md]') ;;",
				"fish":       "'__fish_skillshare_using_subcommand extras memory; and __fish_seen_subcommand_from init' -l log -d",
				"powershell": "'extras memory' = '--log',",
				"nushell":    "    --log                    # init: record note changes in log.md",
			}[shell])
		})
	}
}

func TestCompletion_HooksExternal_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for shell, want := range map[string][]string{
		"bash":       {"enable external import", `hooks_external_flags="--command --file`},
		"zsh":        {"enable external import", "'1:command:(list add remove)'", "'--command["},
		"fish":       {"enable external import", "-a 'list add remove'", "hooks external' -l command"},
		"powershell": {"Name = 'external'", "'hooks external' = @(", "'hooks external' = '--command'"},
		"nushell":    {"enable external import", `export extern "skillshare hooks external"`, "--command: string"},
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		for _, s := range want {
			result.AssertOutputContains(t, s)
		}
	}
}

func TestCompletion_HooksBlocked_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for shell, want := range map[string][]string{
		"bash":       {"add blocked disable", `== external || "${subcmd}" == blocked`},
		"zsh":        {"add blocked disable", "== (external|blocked)"},
		"fish":       {"add blocked disable", "hooks blocked' -l command"},
		"powershell": {"Name = 'blocked'", "'hooks blocked' = @(", "'hooks blocked' = '--command'"},
		"nushell":    {"add blocked disable", `export extern "skillshare hooks blocked"`},
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		for _, s := range want {
			result.AssertOutputContains(t, s)
		}
	}
}

func TestCompletion_LinkUnlink_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, want := range map[string][]string{
		"bash":       {"uninstall link unlink", `link_flags="--name --enable`},
		"zsh":        {"'link:", "'unlink:", "'--enable["},
		"fish":       {"-a link ", "-a unlink ", "using_command link' -l enable"},
		"powershell": {"Name = 'link'", "Name = 'unlink'", "'link' = '--name', '--enable'"},
		"nushell":    {`export extern "skillshare link"`, `export extern "skillshare unlink"`},
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		for _, s := range want {
			result.AssertOutputContains(t, s)
		}
	}
}

func TestCompletion_Move_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, want := range map[string][]string{
		"bash":       {"unlink move list", `move_flags="--dry-run -n --force -f --json`},
		"zsh":        {"'move:", "'--force[Accept a target name collision]'"},
		"fish":       {"-a move ", "using_command move' -l force"},
		"powershell": {"Name = 'move'", "'move' = '--dry-run', '-n', '--force', '-f', '--json'"},
		"nushell":    {`export extern "skillshare move"`, "--force(-f)"},
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		for _, s := range want {
			result.AssertOutputContains(t, s)
		}
	}
}

func TestCompletion_TargetRemoveForce_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, want := range map[string]string{
		"bash":       `target_remove_flags="--all -a --dry-run -n --force -f"`,
		"zsh":        "'--force[With remove: ",
		"fish":       "using_subcommand target remove' -l force -s f",
		"powershell": "'--all', '-a', '--force', '-f', '--dry-run', '-n', '--project'",
		"nushell":    "--force(-f)              # With remove: ",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, want)
	}
}

func TestCompletion_EnableDisableJSON_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// These shells name the command in the same line as the flag.
	for shell, want := range map[string]string{
		"bash":       `enable_flags="--dry-run -n --kind --json --help -h"`,
		"fish":       "-n '__fish_skillshare_using_command enable' -l json",
		"powershell": "'enable' = '--dry-run', '-n', '--kind', '--json'",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, want)
	}

	// zsh and nushell repeat the same rows for enable and disable, so check
	// each command's own block.
	for shell, blocks := range map[string][][2]string{
		"zsh": {
			{"enable)\n", "disable)\n"},
			{"disable)\n", "analyze)\n"},
		},
		"nushell": {
			{`export extern "skillshare enable" [`, `export extern "skillshare disable" [`},
			{`export extern "skillshare disable" [`, `export extern "skillshare analyze" [`},
		},
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		for _, block := range blocks {
			start := strings.Index(result.Stdout, block[0])
			if start < 0 {
				t.Fatalf("%s completion missing %q", shell, block[0])
			}
			rest := result.Stdout[start+len(block[0]):]
			end := strings.Index(rest, block[1])
			if end < 0 {
				t.Fatalf("%s completion missing %q after %q", shell, block[1], block[0])
			}
			if !strings.Contains(rest[:end], "--json") {
				t.Errorf("%s completion for %q is missing --json", shell, strings.TrimSpace(block[0]))
			}
		}
	}
}

// These assertions are scoped to project so another command cannot satisfy them.
func TestCompletion_Project_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for _, shell := range []string{"bash", "zsh", "fish", "powershell", "nushell"} {
		t.Run(shell, func(t *testing.T) {
			result := sb.RunCLI("completion", shell)
			result.AssertSuccess(t)
			start := strings.Index(result.Stdout, "# Project command")
			end := strings.Index(result.Stdout, "# End project command")
			if start < 0 || end < start {
				t.Fatal("missing project completion block")
			}
			block := result.Stdout[start:end]
			registration := map[string]string{
				"bash":       "target project upgrade",
				"zsh":        "'project:Manage project folders'",
				"fish":       "-a project -d 'Manage project folders'",
				"powershell": "@{ Name = 'project'; Desc = 'Manage project folders' }",
				"nushell":    `{ value: "project", description: "Manage project folders" }`,
			}
			if !strings.Contains(result.Stdout, registration[shell]) {
				t.Error("missing top-level project command")
			}
			for _, flag := range []string{"target", "name", "skills", "no-skills", "agents", "no-agents", "git-exclude", "no-git-exclude", "skills-mode", "agents-mode", "skills-naming", "skills-include", "skills-exclude", "agents-include", "agents-exclude", "add-include", "add-exclude", "remove-include", "remove-exclude", "add-agent-include", "add-agent-exclude", "remove-agent-include", "remove-agent-exclude", "sync", "dry-run", "yes", "force", "json", "help", "global"} {
				pattern := "--" + flag
				if shell == "fish" {
					pattern = "-l " + flag
				}
				// Delimit the flag so --skills-mode cannot satisfy --skills.
				if !strings.Contains(block, pattern+" ") && !strings.Contains(block, pattern+"\n") && !strings.Contains(block, pattern+"'") && !strings.Contains(block, pattern+"[") && !strings.Contains(block, pattern+":") && !strings.Contains(block, pattern+"(") {
					t.Errorf("project completions missing flag %q", flag)
				}
			}
			// Tokenize values and short flags so xcode-codex cannot satisfy
			// codex, nor --no-skills satisfy -n.
			tokens := strings.FieldsFunc(block, func(r rune) bool {
				return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-')
			})
			for _, short := range []string{"n", "f", "h", "g"} {
				found := slices.Contains(tokens, "-"+short) || shell == "nushell" && strings.Contains(block, "(-"+short+")")
				if shell == "fish" {
					found = strings.Contains(block, "-s "+short+"\n") || strings.Contains(block, "-s "+short+" ")
				}
				if !found {
					t.Errorf("project completions missing short flag -%s", short)
				}
			}
			if shell == "nushell" {
				for _, flag := range []string{"skills-mode", "agents-mode"} {
					if !strings.Contains(block, "--"+flag+`: string@"nu-complete skillshare sync-mode"`) {
						t.Errorf("missing %s mode completer", flag)
					}
				}
				start := strings.Index(result.Stdout, `def "nu-complete skillshare sync-mode"`)
				if start < 0 {
					t.Fatal("missing sync-mode completer")
				}
				end := strings.Index(result.Stdout[start:], "}")
				if end < 0 {
					t.Fatal("unterminated sync-mode completer")
				}
				modeTokens := strings.FieldsFunc(result.Stdout[start:start+end], func(r rune) bool { return !(r >= 'a' && r <= 'z') })
				tokens = append(tokens, modeTokens...)
			}
			for _, word := range []string{"list", "show", "add", "edit", "sync", "remove", "merge", "symlink", "copy", "flat", "standard", "prefixed"} {
				if !slices.Contains(tokens, word) {
					t.Errorf("project completions missing %q", word)
				}
			}
			for name := range config.ProjectTargets() {
				if !slices.Contains(tokens, name) {
					t.Errorf("project target completions missing %q", name)
				}
			}
		})
	}
}

func TestCompletion_Project_RealShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for _, shell := range []string{"bash", "zsh", "fish"} {
		t.Run(shell, func(t *testing.T) {
			if _, err := exec.LookPath(shell); err != nil {
				t.Skipf("%s is not installed", shell)
			}
			result := sb.RunCLI("completion", shell)
			result.AssertSuccess(t)
			dir := t.TempDir()
			script := filepath.Join(dir, "_skillshare")
			capture := filepath.Join(dir, "capture.zsh")
			if err := os.WriteFile(script, []byte(result.Stdout), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(capture, []byte(zshCapture), 0644); err != nil {
				t.Fatal(err)
			}
			complete := func(line string) []string {
				switch shell {
				case "bash":
					return completeIn(t, shell, "--noprofile", "--norc", "-c", `source "$1"; read -ra COMP_WORDS <<< "$2"; [[ "$2" == *" " ]] && COMP_WORDS+=(""); COMP_CWORD=$((${#COMP_WORDS[@]}-1)); _skillshare; printf '%s\n' "${COMPREPLY[@]}"`, "bash", script, line)
				case "zsh":
					return completeIn(t, shell, "-f", capture, dir, line)
				default:
					return completeIn(t, shell, "--no-config", "-c", `source "$argv[1]"; complete -C "$argv[2]"`, script, line)
				}
			}
			assertCandidates(t, complete("skillshare "), "project")
			assertCandidates(t, complete("skillshare project "), "list", "show", "add", "edit", "sync", "remove")
			for _, action := range []string{"add", "edit"} {
				prefix := "skillshare project " + action + " example "
				assertCandidates(t, complete(prefix+"--"), "--target", "--name", "--skills", "--no-skills", "--agents", "--no-agents", "--skills-mode", "--agents-mode", "--skills-naming", "--skills-include", "--skills-exclude", "--agents-include", "--agents-exclude", "--add-exclude", "--remove-agent-include", "--sync", "--dry-run", "--json", "--help", "--global")
				assertCandidates(t, complete(prefix+"-"), "-n", "-h", "-g")
				for _, flag := range []string{"--skills-mode", "--agents-mode"} {
					assertCandidates(t, complete(prefix+flag+" "), "merge", "symlink", "copy")
				}
				assertCandidates(t, complete(prefix+"--skills-naming "), "flat", "standard", "prefixed")
				targets := complete(prefix + "--target ")
				for name := range config.ProjectTargets() {
					assertCandidates(t, targets, name)
				}
			}
			assertCandidates(t, complete("skillshare project remove example --"), "--yes", "--dry-run", "--json")
		})
	}
}

func TestCompletion_AuditDisplayFloor_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	for _, shell := range []string{"bash", "zsh", "fish", "powershell", "nushell"} {
		got := sb.RunCLI("completion", shell)
		got.AssertSuccess(t)
		flag := "--min-severity"
		if shell == "fish" {
			flag = "-l min-severity"
		}
		got.AssertOutputContains(t, flag)
		if shell == "nushell" {
			got.AssertOutputContains(t, `def "nu-complete skillshare audit-min-severity"`)
			got.AssertOutputContains(t, `["critical" "high" "medium" "low" "info"]`)
		}
	}
}

func TestCompletion_UpdateMerge_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, want := range map[string]string{
		"bash":       "--force -f --merge --skip-audit",
		"zsh":        "'--merge[Merge upstream changes into local edits]'",
		"fish":       "using_command update' -l merge",
		"powershell": "'--force', '-f', '--merge'",
		"nushell":    "--merge                  # Merge upstream changes into local edits",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, want)
	}
}

func TestCompletion_ExtrasRemovePrune_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, want := range map[string]string{
		"bash":       `extras_remove_flags="--force -f --prune --help -h"`,
		"zsh":        "'--prune[Also remove the synced files from its targets]'",
		"fish":       "using_subcommand extras remove' -l prune",
		"powershell": "'--add-target', '--remove-target', '--prune'",
		"nushell":    "# remove or --remove-target: also remove the synced files",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, want)
	}
}

func TestCompletion_UpdateDiscover_AllShells(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	for shell, want := range map[string]string{
		"bash":       "--prune --discover --json",
		"zsh":        "'--discover[Also install skills added upstream]'",
		"fish":       "using_command update' -l discover",
		"powershell": "'--prune', '--discover', '--json'",
		"nushell":    "--discover               # Also install skills added upstream",
	} {
		result := sb.RunCLI("completion", shell)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, want)
	}
}
