package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"skillshare/internal/childproc"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/theme"
	"skillshare/internal/ui"
	versioncheck "skillshare/internal/version"
)

var version = "dev"

// commands maps command names to their handler functions
var commands = map[string]func([]string) error{
	"init":         cmdInit,
	"install":      cmdInstall,
	"uninstall":    cmdUninstall,
	"link":         cmdLink,
	"unlink":       cmdUnlink,
	"list":         cmdList,
	"sync":         cmdSync,
	"status":       cmdStatus,
	"diff":         cmdDiff,
	"backup":       cmdBackup,
	"restore":      cmdRestore,
	"collect":      cmdCollect,
	"pull":         cmdPull,
	"push":         cmdPush,
	"commit":       cmdCommit,
	"doctor":       cmdDoctor,
	"target":       cmdTarget,
	"project":      cmdProject,
	"upgrade":      cmdUpgrade,
	"updates":      cmdUpdates,
	"run":          cmdRun,
	"update":       cmdUpdate,
	"check":        cmdCheck,
	"new":          cmdNew,
	"search":       cmdSearch,
	"trash":        cmdTrash,
	"analyze":      cmdAnalyze,
	"audit":        cmdAudit,
	"hub":          cmdHub,
	"log":          cmdLog,
	"ui":           cmdUI,
	"__ui-restart": cmdUIRestart,
	"tui":          cmdTUIToggle,
	"extras":       cmdExtras,
	"mcp":          cmdMCP,
	"hooks":        cmdHooks,
	"plugin":       cmdPlugin,
	"enable":       cmdEnable,
	"disable":      cmdDisable,
	"move":         cmdMove,
	"completion":   cmdCompletion,
}

func main() {
	// Windows: children stop when this process is terminated, and without a
	// console it reruns inside a hidden one so they do not each open a window.
	relaunchInHiddenConsole(childproc.BindToProcess())

	// Project commands must not migrate or rewrite shared config at startup,
	// so they all skip opportunistic maintenance.
	skipMaintenance := len(os.Args) > 1 && (os.Args[1] == "updates" || os.Args[1] == "run" || os.Args[1] == "project" && projectSkipsMaintenance(os.Args[2:]))
	if !skipMaintenance {
		cleanupOldBinary()
	}

	// Resolve theme early so OSC 11 probe overhead happens at startup,
	// not inside a TUI render loop. run does it only when it prints something: a late
	// answer from the terminal would land in the Agent it starts.
	if len(os.Args) < 2 || os.Args[1] != "run" {
		initTheme()
	}

	// Migrate Windows legacy ~/.config/skillshare → %AppData%\skillshare
	var results []config.MigrationResult
	if !skipMaintenance {
		results = config.MigrateWindowsLegacyDir()

		// Migrate legacy dirs (backups/trash/logs) to XDG data/state dirs
		results = append(results, config.MigrateXDGDirs()...)
	}
	// mcp serve speaks the protocol on stdout, so its errors, notices and trailers stay off it.
	serving := len(os.Args) > 2 && os.Args[1] == "mcp" && os.Args[2] == "serve"
	// A redirected snapshot must round-trip and a briefing must fit its budget.
	memoryText := memoryTextOutput(os.Args[1:])
	stdout := os.Stdout
	if serving || memoryText {
		os.Stdout = os.Stderr // ui writes through fmt.Printf
	}
	reportMigrationResults(results)
	os.Stdout = stdout

	// Set version for other packages to use
	versioncheck.Version = version

	// Inject target dotdirs for skill discovery (avoids circular import)
	targetDotDirs := config.ProjectTargetDotDirs()
	install.TargetDotDirs = targetDotDirs
	sourcewalk.TargetDotDirs = targetDotDirs

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	// Handle special commands (no error return)
	switch cmd {
	case "version":
		fmt.Printf("skillshare %s\n", ui.VersionLabel(version))
		return
	case "-v", "--version":
		fmt.Printf("skillshare %s\n", ui.VersionLabel(version))
		return
	case "help", "-h", "--help":
		printUsage()
		return
	}

	// Look up and execute command
	handler, ok := commands[cmd]
	if !ok {
		// A lone option such as --no-tui names no command: show the help.
		if strings.HasPrefix(cmd, "-") {
			printUsage()
		} else {
			printUnknownCommand(cmd)
		}
		os.Exit(1)
	}

	if err := handler(args); err != nil {
		exitCode := 1
		var auditErr *auditExecutionError
		if errors.As(err, &auditErr) {
			exitCode = 2
		}
		// jsonSilentError means JSON output was already written to stdout;
		// exit non-zero without adding plain-text noise.
		var silent *jsonSilentError
		if errors.As(err, &silent) {
			os.Exit(exitCode)
		}
		if serving || memoryText {
			fmt.Fprintf(os.Stderr, "✗ %v\n", err)
			os.Exit(1)
		}
		fmt.Println()
		ui.Error("%v", err)
		os.Exit(exitCode)
	}

	// Structured-output contract: machine-readable modes (--json, -j,
	// --format json/sarif/markdown) must produce only structured data on
	// stdout and nothing on stderr.  Skip the trailing newline and update
	// check entirely so machine consumers get a clean payload.
	if !isStructuredOutput(args) && !serving && !memoryText {
		fmt.Println()

		// Check for updates (at most one lookup a day, silent on errors)
		// Skip for upgrade (just upgraded, old version in process) and doctor (has its own check)
		if !skipMaintenance && cmd != "upgrade" && cmd != "doctor" && cmd != "updates" && config.AutoUpdateCheckEnabled() {
			method := versioncheck.DetectCurrentInstallMethod()
			if result := versioncheck.Check(version, method); result != nil && result.UpdateAvailable && config.AutoUpdateCheckEnabled() {
				ui.UpdateNotification(result.CurrentVersion, result.LatestVersion, result.InstallMethod.UpgradeCommand(), versioncheck.NixConfigUpgradeHint)
			}
		}
	}
}

// initTheme asks the terminal for its background once and turns colors off where they do not
// belong.
func initTheme() {
	if t := theme.Get(); t.NoColor || t.Plain {
		ui.DisableColors()
	}
}

func reportMigrationResults(results []config.MigrationResult) {
	for _, r := range results {
		switch r.Status {
		case config.MigrationMoved:
			ui.Success("Moved legacy data %s → %s", shortenPath(r.From), shortenPath(r.To))
		case config.MigrationFailed:
			if r.From != "" && r.To != "" {
				ui.Warning("Moving legacy data %s → %s failed: %v", shortenPath(r.From), shortenPath(r.To), r.Err)
				continue
			}
			ui.Warning("Legacy migration failed: %v", r.Err)
		}
		// MigrationSkippedDestinationExists is silent — it means the new
		// location already has data (normal after first migration).
	}
}

func printUsage() {
	fmt.Println(theme.Primary().Bold(true).Render("skillshare") + " " + ui.DimText(ui.VersionLabel(version)+"  Your AI coding setup, everywhere."))
	fmt.Println()
	printHelp("skillshare <command> [options]", "",
		helpGroup{title: "Start", rows: []helpRow{
			{"init", "Set up the source and pick Targets"},
			{"status", "Show the source and every Target"},
			{"sync", "Link skills, agents, extras and MCP into Targets"},
			{"ui", "Open the web dashboard"},
			{"doctor", "Find and explain setup problems"},
		}},
		helpGroup{title: "Skills and agents", rows: []helpRow{
			{"install", "Install from a repo or path"},
			{"uninstall", "Remove from the source"},
			{"move", "Move skills or folders within the source"},
			{"link", "Link a folder of your own skills into the source"},
			{"unlink", "Remove a link from the source"},
			{"list", "List what is installed"},
			{"search", "Find skills on GitHub or a hub"},
			{"new", "Create a skill from a template"},
			{"enable", "Turn a skill or agent back on"},
			{"disable", "Turn a skill or agent off"},
			{"check", "See which ones have updates"},
			{"update", "Pull updates"},
			{"collect", "Bring local skills from a Target into the source"},
			{"audit", "Scan for security problems"},
			{"analyze", "Show how much context each Target's skills use"},
		}},
		helpGroup{title: "More to sync", rows: []helpRow{
			{"extras", "Rules, commands and other shared files"},
			{"mcp", "MCP servers"},
			{"hooks", "Agent hooks"},
			{"plugin", "Agent plugins"},
		}},
		helpGroup{title: "Targets", rows: []helpRow{
			{"target", "Add, remove and list Targets"},
			{"run", "Start a Target's Agent on its account"},
			{"project", "Manage shared and local project folders"},
			{"diff", "Compare the source with a Target"},
		}},
		helpGroup{title: "History", rows: []helpRow{
			{"backup", "Back up Targets"},
			{"restore", "Roll a Target back"},
			{"trash", "Restore something you uninstalled"},
			{"log", "See what ran"},
		}},
		helpGroup{title: "Git", rows: []helpRow{
			{"commit", "Commit source changes without pushing"},
			{"push", "Commit and push the source to its remote"},
			{"pull", "Pull the source and sync every Target"},
		}},
		helpGroup{title: "CLI", rows: []helpRow{
			{"upgrade", "Upgrade the CLI and the built-in skill"},
			{"updates", "Turn automatic update checks on or off"},
			{"hub", "Manage saved hubs for search"},
			{"tui", "Turn the full-screen UI on or off"},
			{"completion", "Generate shell completion scripts"},
			{"version", "Show the installed version"},
		}},
		helpGroup{title: "Common options", rows: []helpRow{
			{"-p, --project", "Use this project's config"},
			{"-g, --global", "Use the global config"},
			{"-n, --dry-run", "Preview, write nothing"},
			{"--json", "Machine-readable output"},
			{"--no-tui", "Plain prompts, no full-screen UI"},
			{"-h, --help", "Help for any command"},
		}},
	)
	fmt.Println()
	fmt.Println(ui.DimText("Run 'skillshare <command> --help' for its subcommands and options."))
	fmt.Println(ui.DimText("Docs  https://skillshare.runkids.cc"))
}

// printUnknownCommand names the mistyped command, the closest real one,
// and where to find the rest.
func printUnknownCommand(cmd string) {
	ui.Error("Unknown command: %s", cmd)
	if s := suggestCommand(cmd, slices.Collect(maps.Keys(commands))); s != "" {
		ui.Note(fmt.Sprintf("Did you mean %q?", s))
	}
	ui.Note("Run 'skillshare help' to see all commands")
}

// cleanupOldBinary removes leftover .old files from Windows self-upgrade.
// On Windows, we rename the running exe to .old before replacing it.
// This cleanup runs on next startup to remove those files.
func cleanupOldBinary() {
	if runtime.GOOS != "windows" {
		return
	}
	execPath, err := os.Executable()
	if err != nil {
		return
	}
	execPath, err = filepath.EvalSymlinks(execPath)
	if err != nil {
		return
	}
	oldPath := execPath + ".old"
	// Silently try to remove - may not exist, that's fine
	os.Remove(oldPath)
}
