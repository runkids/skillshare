package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/memory"
	"skillshare/internal/oplog"
	"skillshare/internal/sync"
	"skillshare/internal/theme"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

// cmdBackupFiles handles `skillshare backup files`: the versions skillshare
// saved of single files (instruction files, shared-file targets, config.yaml
// saved in the dashboard's editor, and source files edited from the dashboard
// or over MCP) before rewriting them.
func cmdBackupFiles(mode runMode, args []string) error {
	cwd, _ := os.Getwd()
	if mode == modeAuto && projectConfigExists(cwd) {
		mode = modeProject
	}
	applyModeLabel(mode)
	var scope []string
	var memoryRoot string
	if mode == modeProject {
		var err error
		if scope, memoryRoot, err = projectFileScope(cwd); err != nil {
			return err
		}
	}

	sub := "list"
	if len(args) > 0 {
		sub, args = args[0], args[1:]
	}
	if hasFlag(args, "--help") || hasFlag(args, "-h") || sub == "--help" || sub == "-h" {
		printBackupFilesHelp()
		return nil
	}

	switch sub {
	case "list", "ls":
		return backupFilesList(scope)
	case "show":
		if len(args) != 1 {
			return fmt.Errorf("usage: skillshare backup files show <path>")
		}
		return backupFilesShow(scope, args[0])
	case "retention":
		return memory.SafeError(backupFilesRetention(scope, args))
	case "cleanup", "purge", "delete":
		return memory.SafeError(backupFilesCleanup(scope, sub, args))
	case "restore":
		var positional []string
		unlink, dryRun := false, false
		for _, a := range args {
			switch a {
			case "--unlink":
				unlink = true
			case "--dry-run", "-n":
				dryRun = true
			default:
				positional = append(positional, a)
			}
		}
		if len(positional) != 2 {
			return fmt.Errorf("usage: skillshare backup files restore <path> <id> [--unlink] [--dry-run]")
		}
		return backupFilesRestore(scope, memoryRoot, positional[0], positional[1], unlink, dryRun)
	default:
		return fmt.Errorf("unknown backup files command %q (see --help)", sub)
	}
}

// projectFileScope lists the folders whose files belong to the project at
// root: the project itself and its skills and agents sources, which may live
// outside it.
func projectFileScope(root string) ([]string, string, error) {
	var memoryRoot string
	scope := []string{root}
	if !projectConfigExists(root) {
		return scope, "", nil
	}
	cfg, err := config.LoadProject(root)
	if err != nil {
		return nil, "", err
	}
	if _, found, err := memory.Extra(cfg.Extras); found && err == nil {
		if dir, err := memory.ProjectRoot(cfg, root); err == nil {
			memoryRoot = dir
			scope = append(scope, dir)
		}
	}
	return append(scope, cfg.EffectiveSkillsSource(root), cfg.EffectiveAgentsSource(root)), memoryRoot, nil
}

// inFileScope reports whether path is inside one of scope's folders; an empty
// scope (global mode) holds every file.
func inFileScope(scope []string, path string) bool {
	if len(scope) == 0 {
		return true
	}
	if sync.IsHandoffPath(path) {
		return memory.OwnsHandoffPath(scope[0], path)
	}
	for _, dir := range scope {
		if sync.PathInside(dir, path) {
			return true
		}
	}
	return false
}

// resolveBackupFilePath makes path absolute and, in project mode (scope set),
// requires it to belong to the project.
func resolveBackupFilePath(scope []string, path string) (string, error) {
	abs, err := filepath.Abs(config.ExpandPath(path))
	if err != nil {
		return "", err
	}
	if !inFileScope(scope, abs) {
		return "", fmt.Errorf("%s is outside the project (use -g for global file history)", abs)
	}
	return abs, nil
}

func backupFilesList(scope []string) error {
	files, err := sync.ListFileBackups()
	if err != nil {
		return err
	}
	var shown []sync.FileBackup
	for _, f := range files {
		if inFileScope(scope, f.Path) {
			shown = append(shown, f)
		}
	}
	if len(shown) == 0 {
		ui.Done(ui.MarkNone, "No file backups found", 0)
		return nil
	}
	fmt.Println(theme.Primary().Bold(true).Render("File history"))
	paths := make([]string, len(shown))
	for i, f := range shown {
		paths[i] = utils.FoldHomePath(f.Path)
	}
	width := ui.RowWidth(paths...)
	for i, f := range shown {
		ui.Row(ui.MarkNone, paths[i], plural(f.Versions, "version")+ui.DimText(" · latest "+f.Latest.Format("2006-01-02 15:04:05")), width)
	}
	ui.Next("skillshare backup files show <path>", "see a file's versions")
	return nil
}

func backupFilesShow(scope []string, path string) error {
	abs, err := resolveBackupFilePath(scope, path)
	if err != nil {
		return err
	}
	versions, err := sync.FileBackupVersions(abs)
	if err != nil {
		return err
	}
	fmt.Println(theme.Primary().Bold(true).Render("Versions") + "  " + utils.FoldHomePath(abs))
	ids := make([]string, len(versions))
	for i, v := range versions {
		ids[i] = v.ID
	}
	width := ui.RowWidth(ids...)
	for _, v := range versions {
		detail := v.Preview
		switch {
		case v.None:
			detail = "(no file existed)"
		case v.LinkTo != "":
			detail = "(link to " + v.LinkTo + ")"
		}
		value := fmt.Sprintf("%s  %-18s  %8s", v.Time.Format("2006-01-02 15:04:05"), fileVersionLabel(v), formatBytes(v.Size))
		ui.Row(ui.MarkNone, v.ID, value+"  "+ui.DimText(detail), width)
	}
	return nil
}

// fileVersionLabel is "<kind>" or "<kind>/<reason>".
func fileVersionLabel(v sync.FileBackupVersion) string {
	if v.Reason == "" {
		return v.Kind
	}
	return v.Kind + "/" + v.Reason
}

func backupFilesRestore(scope []string, memoryRoot, path, id string, unlink, dryRun bool) error {
	start := time.Now()
	abs, err := resolveBackupFilePath(scope, path)
	if err != nil {
		return err
	}
	if dryRun {
		data, v, err := sync.ReadFileBackupVersion(abs, id)
		if err != nil {
			return err
		}
		if err := memory.CheckBackupRestore(memoryRoot, abs, data); err != nil {
			return err
		}
		if st := sync.CurrentFileState(abs); st.LinkTo != "" && !unlink {
			return fmt.Errorf("%s is a link to %s; add --unlink to replace the link", abs, st.LinkTo)
		}
		ui.Done(ui.MarkNone, fmt.Sprintf("Would restore %s to version %s", utils.FoldHomePath(abs), v.ID), 0)
		ui.Note(fmt.Sprintf("%s · %s", fileVersionLabel(v), v.Time.Format("2006-01-02 15:04:05")))
		fmt.Println()
		ui.DryRun()
		return nil
	}

	saved, log, err := memory.RestoreBackupIn(memoryRoot, abs, id, unlink)
	var linkErr *sync.FileBackupLinkError
	if errors.As(err, &linkErr) {
		return fmt.Errorf("%s is a link to %s; add --unlink to replace the link", linkErr.Path, linkErr.LinkTo)
	}
	e := oplog.NewEntry("restore", statusFromErr(err), time.Since(start))
	e.Args = map[string]any{"action": "restore-file", "path": memory.Loggable(abs), "id": memory.Loggable(id)}
	if saved != "" {
		e.Args["backup_id"] = saved
	}
	if err != nil {
		e.Message = memory.Loggable(err.Error())
	}
	oplog.WriteWithLimit(config.ConfigPath(), oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
	if err != nil {
		return err
	}
	ui.Done(ui.MarkOK, fmt.Sprintf("Restored %s to version %s", utils.FoldHomePath(abs), id), time.Since(start))
	if saved != "" {
		ui.Note("The previous content was saved as version " + saved)
	}
	if log.LogError != "" {
		ui.Warning("The note was changed, but log.md was not updated: %s", log.LogError)
	}
	return nil
}

func printBackupFilesHelp() {
	printHelp("skillshare backup files [list] [-p|-g]\n       skillshare backup files show <path>\n       skillshare backup files restore <path> <id> [--unlink] [--dry-run]", "Versions skillshare saved of single files (instruction files, targets of shared\nfiles, config.yaml saved in the dashboard's editor, and skill or agent files\nedited from the dashboard or over MCP) before it rewrote or replaced them.",
		helpGroup{title: "Commands", rows: []helpRow{
			{"list", "List files with saved versions (default)"},
			{"show <path>", "List the versions of one file, newest first"},
			{"retention [--keep N] [--days N] [--max-mb N]", "Local limits, 0 disables a limit. Change in global mode"},
			{"cleanup [--missing]", "Preview pruning, or all versions of missing files"},
			{"delete <path> <id>", "Preview deleting one version (except origin)"},
			{"purge <path>", "Preview removing history and drift, keeping origin"},
			{"restore <path> <id>", "Put a version back; the current content is saved first"},
		}},
		helpGroup{title: "Options", rows: []helpRow{
			{"-p, --project", "Only project files, skills, agents and memory sources, and this checkout’s handoffs"},
			{"-g, --global", "All files (default outside a project)"},
			{"--confirm <token>", "Apply exactly the previewed cleanup, delete or purge"},
			{"--unlink", "Replace a symlink at <path>"},
			{"-n, --dry-run", "Preview restore or cleanup without changes"},
		}},
		helpGroup{title: "Version IDs", rows: []helpRow{
			{"<time>[.<reason>]", "Saved before skillshare rewrote the file"},
			{"drift:<time>...", "An edit of yours that skillshare replaced"},
			{"origin", "The file as it was when first attached"},
		}},
		helpExamples(
			helpRow{"skillshare backup files", ""},
			helpRow{"skillshare backup files show ~/.claude/CLAUDE.md", ""},
			helpRow{"skillshare backup files restore ~/.claude/CLAUDE.md origin", ""},
		),
	)
}
