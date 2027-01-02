package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"skillshare/internal/backup"
	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/sync"
	"skillshare/internal/theme"
	"skillshare/internal/trash"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

func cmdBackup(args []string) error {
	mode, args, err := parseModeArgs(args, "--target", "-t", "--delete", "--confirm", "--keep", "--days", "--max-mb")
	if err != nil {
		return err
	}

	if len(args) > 0 && args[0] == "files" {
		return cmdBackupFiles(mode, args[1:])
	}

	cwd, _ := os.Getwd()

	// Extract kind filter (e.g. "skillshare backup agents" or "--all").
	kind, args := parseKindArgWithAll(args)
	hintMode := mode
	if mode == modeAuto && kind == kindAll {
		// An unqualified --all backs up globally, even inside a project.
		hintMode = modeGlobal
	}
	defer useHintScope(hintMode)()

	start := time.Now()
	var targetName, deleteTimestamp string
	doList := false
	doCleanup := false
	dryRun := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--help", "-h":
			printBackupHelp()
			return nil
		case "--list", "-l":
			doList = true
		case "--cleanup", "-c":
			doCleanup = true
		case "--dry-run", "-n":
			dryRun = true
		case "--target", "-t":
			if i+1 >= len(args) {
				return fmt.Errorf("%s requires a value", args[i])
			}
			i++
			targetName = args[i]
		case "--delete":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return fmt.Errorf("--delete requires a backup timestamp (see backup --list)")
			}
			i++
			deleteTimestamp = args[i]
		default:
			if targetName != "" || strings.HasPrefix(args[i], "-") {
				return unknownArg(args[i])
			}
			targetName = args[i]
		}
	}

	if mode == modeAuto && kind == kindAgents && projectConfigExists(cwd) {
		mode = modeProject
	}

	// --delete works on either mode's snapshot folders, so it is handled
	// before the project-mode restriction below.
	if deleteTimestamp != "" {
		if targetName != "" {
			return fmt.Errorf("--delete removes the whole backup, not only %s; leave the target out", targetName)
		}
		applyModeLabel(mode)
		return backupDelete(mode, cwd, deleteTimestamp, dryRun)
	}

	applyModeLabel(mode)

	// Listing and cleanup work on the project's snapshots too (agents only).
	if doList || doCleanup {
		backupDir := backup.BackupDir()
		if mode == modeProject {
			backupDir = backup.ProjectBackupDir(cwd)
		}
		if doList {
			return backupList(backupDir, entryReaderFor(mode))
		}
		// Retention limits come from the global config; project snapshots keep the defaults.
		retention := backup.DefaultCleanupConfig()
		if mode != modeProject {
			cfg, err := loadGlobalConfigIfAny()
			if err != nil {
				return fmt.Errorf("%w; no backup was removed", err)
			}
			if cfg != nil {
				retention = backup.RetentionConfig(cfg)
			}
		}
		if dryRun {
			return backupCleanupDryRun(backupDir, retention)
		}
		return backupCleanup(mode, cwd, backupDir, retention)
	}

	// Project mode is only supported for agents.
	if mode == modeProject && kind != kindAgents && kind != kindAll {
		return fmt.Errorf("backup is not supported in project mode (except for agents)")
	}

	switch {
	case mode == modeProject || kind == kindAgents:
		err = createAgentBackup(mode, cwd, targetName, dryRun)
	case kind == kindAll:
		err = createAllBackups(targetName, dryRun)
	default:
		err = createBackup(targetName, dryRun)
	}

	if !dryRun {
		e := oplog.NewEntry("backup", statusFromErr(err), time.Since(start))
		if targetName != "" {
			e.Args = map[string]any{"target": targetName}
		}
		if err != nil {
			e.Message = err.Error()
		}
		oplog.WriteWithLimit(backupOplogConfigPath(mode, cwd), oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
	}

	return err
}

func backupOplogConfigPath(mode runMode, cwd string) string {
	if mode == modeProject {
		return config.ProjectConfigPath(cwd)
	}
	return config.ConfigPath()
}

// Skills and agents share a snapshot namespace, including on case-insensitive disks.
func checkAgentBackupName(cfg *config.Config, targetName string) error {
	entry := backup.AgentsEntry(targetName)
	if skillsTarget, shared := backup.NameShared(entry, cfg.Targets, hasAgentsFolder()); shared {
		return fmt.Errorf("backup entry %q conflicts with skills target %q; rename the skills target", entry.Name(), skillsTarget)
	}
	return nil
}

func createAllBackups(targetName string, dryRun bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	targetName = config.ResolveTargetKey(cfg.Targets, targetName)
	backupDir, agents, err := resolveGlobalAgentBackupContextFromCfg(cfg)
	if err != nil {
		return err
	}

	if targetName == "" {
		for _, target := range agents {
			if err := checkAgentBackupName(cfg, target.name); err != nil {
				return err
			}
		}
	}

	run := backup.NewRun(backupDir, time.Now(), true)
	return errors.Join(createSkillBackups(cfg, targetName, dryRun, run), createAgentBackups(backupDir, agents, targetName, dryRun, run))
}

func createBackup(targetName string, dryRun bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	targetName = config.ResolveTargetKey(cfg.Targets, targetName)
	run := backup.NewRun(backup.BackupDir(), time.Now(), targetName == "" && len(cfg.Targets) > 1)
	return createSkillBackups(cfg, targetName, dryRun, run)
}

func createSkillBackups(cfg *config.Config, targetName string, dryRun bool, run *backup.Run) error {
	targets := cfg.Targets
	if targetName != "" {
		if t, exists := cfg.Targets[targetName]; exists {
			targets = map[string]config.TargetConfig{targetName: t}
		} else {
			return fmt.Errorf("target '%s' not found", targetName)
		}
	}

	names := slices.Sorted(maps.Keys(targets))
	width := ui.RowWidth(names...)
	if dryRun {
		for _, name := range names {
			target := targets[name]
			if err := previewBackup(backup.BackupDir(), name, sync.ResolveTargetRoot(target.SkillsConfig().Path, cfg.EffectiveSkillsSource()), width); err != nil {
				ui.Row(ui.MarkWarn, name, fmt.Sprintf("could not inspect: %v", err), width)
			}
		}
		fmt.Println()
		ui.DryRun()
		return nil
	}

	type backupResult struct {
		name       string
		backupPath string
		errMsg     string
	}

	spinner := ui.StartSpinner("Backing up targets...")
	var results []backupResult
	var errs []error
	created := 0
	failed := 0
	for _, name := range names {
		spinner.Update(fmt.Sprintf("Backing up %s...", name))
		target := targets[name]
		backupPath, err := run.Create(backup.SkillsEntry(name), sync.ResolveTargetRoot(target.SkillsConfig().Path, cfg.EffectiveSkillsSource()), cfg.EffectiveSkillsSource())
		if err != nil {
			results = append(results, backupResult{name: name, errMsg: err.Error()})
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
			failed++
			continue
		}
		if backupPath != "" {
			results = append(results, backupResult{name: name, backupPath: backupPath})
			created++
		} else {
			results = append(results, backupResult{name: name})
		}
	}
	spinner.Stop()

	for _, r := range results {
		if r.errMsg != "" {
			ui.Row(ui.MarkFail, r.name, r.errMsg, width)
		} else if r.backupPath != "" {
			ui.Row(ui.MarkOK, r.name, utils.FoldHomePath(r.backupPath), width)
		} else {
			ui.Row(ui.MarkNone, r.name, ui.DimText("nothing to back up (empty or symlink)"), width)
		}
	}

	fmt.Println()
	printBackupDone(created, failed, kindSkills, spinner.Started())
	return errors.Join(errs...)
}

// printBackupDone names the folders backed up and the command that restores them.
func printBackupDone(created, failed int, kind resourceKindFilter, start time.Time) {
	what, restore := "", "skillshare restore <target>"
	if kind == kindAgents {
		what, restore = "agents of ", "skillshare restore agents <target>"
	}
	switch {
	case failed > 0:
		ui.Done(ui.MarkFail, fmt.Sprintf("Backed up %s%s, %d failed", what, plural(created, "target"), failed), time.Since(start))
	case created == 0:
		ui.Done(ui.MarkNone, "Nothing to back up", 0)
	default:
		ui.Done(ui.MarkOK, fmt.Sprintf("Backed up %s%s", what, plural(created, "target")), time.Since(start))
		scopedNext(restore, "roll a target back")
	}
}

func previewBackup(backupDir, targetName, targetPath string, width int) error {
	if backupDir == "" {
		return fmt.Errorf("cannot determine backup directory: home directory not found")
	}

	info, err := os.Lstat(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			ui.Row(ui.MarkNone, targetName, ui.DimText("nothing to back up (missing)"), width)
			return nil
		}
		return err
	}

	if utils.IsLinkMode(targetPath, info.Mode()) {
		ui.Row(ui.MarkNone, targetName, ui.DimText("nothing to back up (symlink)"), width)
		return nil
	}

	hasContent, err := backup.HasLocalContent(targetPath)
	if err != nil {
		return err
	}
	if !hasContent {
		ui.Row(ui.MarkNone, targetName, ui.DimText("nothing to back up (empty or symlink)"), width)
		return nil
	}

	// The final timestamp depends on earlier snapshots and the staged content.
	backupPath := filepath.Join(backupDir, "<timestamp>", targetName)
	ui.Row(ui.MarkNone, targetName, "would back up to "+utils.FoldHomePath(backupPath), width)

	return nil
}

func backupList(backupDir string, entryIn func(snapshotDir, name string) backup.Entry) error {
	backups, err := backup.ListInDir(backupDir)
	if err != nil {
		return err
	}

	if len(backups) == 0 {
		ui.Done(ui.MarkNone, "No backups found", 0)
		return nil
	}

	fmt.Println(theme.Primary().Bold(true).Render("Backups") + "  " + utils.FoldHomePath(backupDir))
	width := ui.RowWidth(backups[0].Timestamp)
	for _, b := range backups {
		ui.Row(ui.MarkNone, b.Timestamp, strings.Join(backupLabels(b, entryIn), ", ")+ui.DimText(" · "+formatBytes(b.Size())), width)
	}
	totalSize, _ := backup.TotalSizeInDir(backupDir)
	fmt.Println()
	ui.Done(ui.MarkNone, fmt.Sprintf("%s, %s", plural(len(backups), "backup"), formatBytes(totalSize)), 0)
	ui.Next("skillshare restore <target> --from <timestamp>", "roll a target back")
	return nil
}

// backupLabels names the folders of a snapshot. Agent folders end in "-agents";
// a skills folder that does too is marked.
func backupLabels(b backup.BackupInfo, entryIn func(snapshotDir, name string) backup.Entry) []string {
	labels := slices.Clone(b.Targets)
	for i, name := range labels {
		if strings.HasSuffix(name, backup.AgentsEntrySuffix) && entryIn(b.Path, name).Kind == backup.KindSkills {
			labels[i] += " (skills)"
		}
	}
	return labels
}

// backupDelete removes one snapshot folder: the global one, or the project's
// (agents only) with -p.
func backupDelete(mode runMode, cwd, timestamp string, dryRun bool) error {
	start := time.Now()
	backupDir := backup.BackupDir()
	if mode == modeProject {
		backupDir = backup.ProjectBackupDir(cwd)
	}
	if !backup.ValidTimestamp(timestamp) {
		return fmt.Errorf("invalid backup timestamp %q (expected e.g. 2024-01-15_14-30-45)", timestamp)
	}
	info, err := backup.GetBackupByTimestampInDir(backupDir, timestamp)
	if err != nil {
		return err
	}
	size := info.Size()
	if dryRun {
		ui.Done(ui.MarkNone, "Would delete backup "+timestamp, 0)
		ui.Note(fmt.Sprintf("%s · %s", strings.Join(backupLabels(*info, entryReaderFor(mode)), ", "), formatBytes(size)))
		fmt.Println()
		ui.DryRun()
		return nil
	}

	err = backup.DeleteInDir(backupDir, timestamp)
	e := oplog.NewEntry("backup", statusFromErr(err), time.Since(start))
	e.Args = map[string]any{"action": "delete", "timestamp": timestamp}
	if err != nil {
		e.Message = err.Error()
	}
	oplog.WriteWithLimit(backupOplogConfigPath(mode, cwd), oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
	if err != nil {
		return err
	}
	ui.Done(ui.MarkOK, fmt.Sprintf("Deleted backup %s, freed %s", timestamp, formatBytes(size)), time.Since(start))
	return nil
}

func backupCleanup(mode runMode, cwd, backupDir string, cfg backup.CleanupConfig) (err error) {
	start := time.Now()
	var removed int
	var freed int64
	defer func() {
		e := oplog.NewEntry("backup", statusFromErr(err), time.Since(start))
		e.Args = map[string]any{"action": "cleanup", "removed": removed, "freed": freed,
			"summary": fmt.Sprintf("cleanup: removed %d, freed %s", removed, formatBytes(freed)),
		}
		if err != nil {
			e.Message = err.Error()
		}
		oplog.WriteWithLimit(backupOplogConfigPath(mode, cwd), oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
	}()

	backups, err := backup.ListInDir(backupDir)
	if err != nil {
		return err
	}

	totalSize, err := backup.TotalSizeInDir(backupDir)
	if err != nil {
		return err
	}
	removed, freed, err = backup.CleanupWithStatsInDir(backupDir, cfg)
	if err != nil {
		return err
	}

	if removed > 0 {
		newSize, _ := backup.TotalSizeInDir(backupDir)
		remaining, err := backup.ListInDir(backupDir)
		if err != nil {
			return err
		}
		ui.Done(ui.MarkOK, fmt.Sprintf("Removed %s, freed %s", plural(removed, "backup directory"), formatBytes(freed)), time.Since(start))
		ui.Note(fmt.Sprintf("%s left, %s", plural(len(remaining), "backup"), formatBytes(newSize)))
	} else if len(backups) == 0 && totalSize == 0 {
		ui.Done(ui.MarkNone, "No backups to clean up", 0)
	} else {
		ui.Done(ui.MarkNone, "No old backups to remove", 0)
		ui.Note(fmt.Sprintf("%s, %s", plural(len(backups), "backup"), formatBytes(totalSize)))
	}

	return nil
}

func backupCleanupDryRun(backupDir string, cfg backup.CleanupConfig) error {
	backups, err := backup.ListInDir(backupDir)
	if err != nil {
		return err
	}

	totalSize, err := backup.TotalSizeInDir(backupDir)
	if err != nil {
		return err
	}
	removed, freed, err := backup.PreviewCleanupInDir(backupDir, cfg)
	if err != nil {
		return err
	}
	if removed > 0 {
		ui.Done(ui.MarkNone, fmt.Sprintf("Would remove %s, freeing %s", plural(removed, "backup directory"), formatBytes(freed)), 0)
	} else if len(backups) == 0 && totalSize == 0 {
		ui.Done(ui.MarkNone, "No backups to clean up", 0)
	} else {
		ui.Done(ui.MarkNone, "No old backups to remove", 0)
	}
	ui.Note(fmt.Sprintf("%s, %s", plural(len(backups), "backup"), formatBytes(totalSize)))
	fmt.Println()
	ui.DryRun()
	return nil
}

func cmdRestore(args []string) error {
	mode, args, err := parseModeArgs(args, "--from", "-f")
	if err != nil {
		return err
	}

	// Extract kind filter (e.g. "skillshare restore agents").
	// Extract kind filter (e.g. "skillshare restore agents" or "--all").
	kind, args := parseKindArgWithAll(args)

	// Project mode is only supported for agents.
	if mode == modeProject && kind != kindAgents && kind != kindAll {
		return fmt.Errorf("restore is not supported in project mode (except for agents)")
	}

	cwd, _ := os.Getwd()
	if mode == modeAuto && kind == kindAgents && projectConfigExists(cwd) {
		mode = modeProject
	}
	applyModeLabel(mode)

	var targetName string
	var fromTimestamp string
	force := false
	yes := false
	dryRun := false
	noTUI := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--help", "-h":
			printRestoreHelp()
			return nil
		case "--from", "-f":
			if i+1 >= len(args) {
				return fmt.Errorf("%s requires a value", args[i])
			}
			i++
			fromTimestamp = args[i]
		case "--force":
			force = true
		case "--yes", "-y":
			yes = true
		case "--dry-run", "-n":
			dryRun = true
		case "--no-tui":
			noTUI = true
		default:
			if targetName != "" || strings.HasPrefix(args[i], "-") {
				return unknownArg(args[i])
			}
			targetName = args[i]
		}
	}

	opts := restoreOptions{from: fromTimestamp, force: force, yes: yes, dryRun: dryRun}
	if mode == modeProject || kind == kindAgents {
		err := restoreAgentBackup(mode, cwd, targetName, opts)
		if err == errRestoreDeclined {
			return nil
		}
		if dryRun && err == nil {
			fmt.Println()
			ui.DryRun()
		}
		return err
	}

	// No target specified → TUI dispatch (or plain text fallback)
	if targetName == "" && fromTimestamp == "" && !dryRun {
		return restoreTUIDispatch(noTUI)
	}

	// Original CLI path (with target name)
	if targetName == "" {
		return fmt.Errorf("usage: skillshare restore <target> [--from <timestamp>] [--force] [--yes] [--dry-run]")
	}

	start := time.Now()
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	targetName = config.ResolveTargetKey(cfg.Targets, targetName)
	target, exists := cfg.Targets[targetName]
	if !exists {
		return fmt.Errorf("target '%s' not found in config", targetName)
	}

	// Another tool's link keeps pointing where it did; the snapshot goes into its directory.
	dest := sync.ResolveTargetRoot(target.SkillsConfig().Path, cfg.EffectiveSkillsSource())
	var restoreErr error
	declined := "" // the part of --all that was answered with no
	if kind == kindAll {
		declined, restoreErr = restoreAllBackups(cfg, targetName, dest, opts)
	} else {
		restoreErr = restoreSkillBackup(cfg, targetName, dest, opts)
	}
	if dryRun {
		if restoreErr == nil {
			fmt.Println()
			ui.DryRun()
		}
		return restoreErr
	}

	if restoreErr == errRestoreDeclined {
		return nil
	}
	e := oplog.NewEntry("restore", statusFromErr(restoreErr), time.Since(start))
	e.Args = map[string]any{"target": targetName}
	if fromTimestamp != "" {
		e.Args["from"] = fromTimestamp
	}
	if declined != "" {
		e.Args["summary"] = declined + " not restored: declined"
	}
	if restoreErr != nil {
		e.Message = restoreErr.Error()
	}
	oplog.WriteWithLimit(config.ConfigPath(), oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck

	return restoreErr
}

// restoreAllBackups restores a global target's skills and agents. Either may have
// no backup, because backup leaves out a folder without local files; only a
// target with neither is an error. It also returns the kind the user declined, if
// the other one was tried.
func restoreAllBackups(cfg *config.Config, targetName, dest string, o restoreOptions) (string, error) {
	backupDir, targets, err := resolveGlobalAgentBackupContextFromCfg(cfg)
	if err != nil {
		return "", err
	}
	hasSkills, err := hasBackup(backupDir, backup.SkillsEntry(targetName), o.from)
	if err != nil {
		return "", err
	}
	hasAgents := false
	if slices.ContainsFunc(targets, func(at agentTarget) bool { return at.name == targetName }) {
		if hasAgents, err = hasBackup(backupDir, backup.AgentsEntry(targetName), o.from); err != nil {
			return "", err
		}
	}

	results := map[backup.Kind]error{}
	if hasSkills || !hasAgents {
		results[backup.KindSkills] = restoreSkillBackup(cfg, targetName, dest, o)
	} else {
		ui.Done(ui.MarkNone, fmt.Sprintf("Skills for %s: nothing to restore", targetName), 0)
	}
	if hasAgents {
		results[backup.KindAgents] = restoreAgentBackup(modeGlobal, "", targetName, o)
	} else {
		ui.Done(ui.MarkNone, fmt.Sprintf("Agents for %s: nothing to restore", targetName), 0)
	}
	return joinRestoreResults(results)
}

// joinRestoreResults leaves out a declined question and names it, unless there is
// nothing else.
func joinRestoreResults(results map[backup.Kind]error) (declined string, err error) {
	for _, kind := range []backup.Kind{backup.KindSkills, backup.KindAgents} {
		if result, tried := results[kind]; tried && result == errRestoreDeclined {
			declined = string(kind)
			delete(results, kind)
		}
	}
	if len(results) == 0 {
		return "", errRestoreDeclined
	}
	return declined, errors.Join(results[backup.KindSkills], results[backup.KindAgents])
}

// hasBackup reports whether entry is in any snapshot, or in the one at
// timestamp when that is set.
func hasBackup(backupDir string, entry backup.Entry, timestamp string) (bool, error) {
	backups, err := backup.FindBackupsInDir(backupDir, entry)
	return slices.ContainsFunc(backups, func(b backup.BackupInfo) bool {
		return timestamp == "" || b.Timestamp == timestamp
	}), err
}

func restoreSkillBackup(cfg *config.Config, targetName, dest string, o restoreOptions) error {
	entry := backup.SkillsEntry(targetName)
	return restoreEntry(backup.BackupDir(), entry, dest, !backupNameShared(entry, cfg.Targets), o)
}

// backupNameShared reports whether entry's folder name in a backup is also that of
// a configured target's other kind.
func backupNameShared(entry backup.Entry, targets map[string]config.TargetConfig) bool {
	_, shared := backup.NameShared(entry, targets, hasAgentsFolder())
	return shared
}

func hasAgentsFolder() func(string, config.TargetConfig) bool {
	builtin := config.DefaultAgentTargets()
	return func(name string, tc config.TargetConfig) bool {
		return resolveAgentTargetPath(tc, builtin, name) != ""
	}
}

// entryReader tells what a folder name in a global snapshot belongs to.
func entryReader(targets map[string]config.TargetConfig) func(snapshotDir, name string) backup.Entry {
	hasAgents := hasAgentsFolder()
	return func(snapshotDir, name string) backup.Entry {
		return backup.EntryFor(snapshotDir, name, targets, hasAgents)
	}
}

// entryReaderFor is entryReader for a mode's snapshots; a project's hold agents
// only. Without a readable config the name decides.
func entryReaderFor(mode runMode) func(snapshotDir, name string) backup.Entry {
	if mode != modeProject {
		if cfg, err := config.Load(); err == nil {
			return entryReader(cfg.Targets)
		}
	}
	return backup.EntryIn
}

// restoreOptions are the flags of restore.
type restoreOptions struct {
	from   string
	force  bool
	yes    bool // restore a backup of another folder without asking
	dryRun bool
}

// errRestoreDeclined is a "no" to the question about another folder, already reported.
var errRestoreDeclined = errors.New("restore declined")

// restoreEntry restores or previews one folder. A backup made from another folder
// is asked about: a name can be reused for other files, or its folder moved on purpose.
func restoreEntry(backupDir string, entry backup.Entry, dest string, ownName bool, o restoreOptions) error {
	opts := backup.RestoreOptions{Force: o.force, OwnName: ownName}
	run := func() error {
		if o.dryRun {
			return previewRestoreInDir(backupDir, entry, dest, o.from, opts)
		}
		if o.from != "" {
			return restoreFromTimestampInDir(backupDir, entry, dest, o.from, opts)
		}
		return restoreFromLatestInDir(backupDir, entry, dest, opts)
	}

	err := run()
	// A preview replaces nothing, so it goes on and says what the restore needs.
	if o.dryRun && errors.Is(err, backup.ErrNotEmpty) {
		ui.Note("restore needs --force to replace what is in " + utils.FoldHomePath(dest))
		opts.Force = true
		err = run()
	}
	var other *backup.OtherFolderError
	if !errors.As(err, &other) {
		return err
	}
	ui.Warning("The backup of %s was made from another folder", entry.Name())
	ui.Note("made from      " + utils.FoldHomePath(other.From))
	ui.Note("restores into  " + utils.FoldHomePath(other.To))
	switch {
	case o.yes:
	case o.dryRun:
		ui.Note("restore asks before it does this; --yes answers yes")
	default:
		ok, err := ui.ConfirmAction("Restore it into this folder?", false)
		if err != nil {
			return err
		}
		if !ok && canAsk() {
			ui.Cancelled("restored for " + entry.Name())
			return errRestoreDeclined
		}
		if !ok { // a script has to notice that nothing was restored
			return fmt.Errorf("%s was not restored; --yes restores a backup of another folder without asking", entry.Name())
		}
	}
	// The answer is for this backup, not for one made while the question was open.
	o.from = other.Snapshot
	opts.OtherFolder = true
	return run()
}

// restoreTUIDispatch handles the no-args TUI flow for restore.
func restoreTUIDispatch(noTUI bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if !shouldLaunchTUI(noTUI, cfg) {
		return backupList(backup.BackupDir(), entryReader(cfg.Targets))
	}

	// Step 1: Source picker — Backup or Trash
	selected, err := runChecklistTUI(checklistConfig{
		title:        "Restore from",
		singleSelect: true,
		itemName:     "source",
		items: []checklistItemData{
			{label: "Backup", desc: "restore a target from a snapshot"},
			{label: "Trash", desc: "restore deleted skills"},
		},
	})
	if err != nil {
		return err
	}
	if selected == nil {
		return nil // cancelled
	}

	switch selected[0] {
	case 0: // Backup Restore
		backupDir := backup.BackupDir()
		summaries, err := backup.ListTargetsWithBackups(backupDir, entryReader(cfg.Targets))
		if err != nil {
			return err
		}
		if len(summaries) == 0 {
			ui.Done(ui.MarkNone, "No backups found", 0)
			return nil
		}
		return runRestoreTUI(summaries, backupDir, cfg)

	case 1: // Trash Restore
		cwd, _ := os.Getwd()
		mode := modeGlobal
		if projectConfigExists(cwd) {
			mode = modeProject
		}
		skillTrashBase := resolveTrashBase(mode, cwd, kindSkills)
		agentTrashBase := resolveTrashBase(mode, cwd, kindAgents)

		// Merge skill + agent trash
		var items []trash.TrashEntry
		for _, e := range trash.List(skillTrashBase) {
			e.Kind = "skill"
			items = append(items, e)
		}
		for _, e := range trash.List(agentTrashBase) {
			e.Kind = "agent"
			items = append(items, e)
		}
		if len(items) == 0 {
			ui.Done(ui.MarkNone, "Trash is empty", 0)
			return nil
		}
		sort.Slice(items, func(i, j int) bool {
			return items[i].Date.After(items[j].Date)
		})

		modeLabel := "global"
		if mode == modeProject {
			modeLabel = "project"
		}
		cfgPath := resolveTrashCfgPath(mode, cwd)
		destDir, err := resolveSourceDir(mode, cwd, kindSkills)
		if err != nil {
			return err
		}
		agentDestDir, err := resolveSourceDir(mode, cwd, kindAgents)
		if err != nil {
			return err
		}
		follow, err := resolveTrashFollow(mode, cwd)
		if err != nil {
			return err
		}
		return runTrashTUI(items, kindAll, skillTrashBase, agentTrashBase, destDir, agentDestDir, cfgPath, modeLabel, follow,
			func(restored []string) error { return reconcileRestoredSkills(mode, cwd, restored...) },
			func() (func() error, error) { return trackRestoredAgents(mode, cwd) })
	}

	return nil
}

func restoreFromTimestampInDir(backupDir string, entry backup.Entry, targetPath, timestamp string, opts backup.RestoreOptions) error {
	backupInfo, err := backup.GetBackupByTimestampInDir(backupDir, timestamp)
	if err != nil {
		return err
	}

	if err := backup.RestoreToPath(backupInfo.Path, entry, targetPath, opts); err != nil {
		return err
	}
	ui.Done(ui.MarkOK, fmt.Sprintf("Restored %s from backup %s", entry.Name(), timestamp), 0)
	return nil
}

func restoreFromLatestInDir(backupDir string, entry backup.Entry, targetPath string, opts backup.RestoreOptions) error {
	timestamp, err := backup.RestoreLatestInDir(backupDir, entry, targetPath, opts)
	if err != nil {
		return err
	}
	ui.Done(ui.MarkOK, fmt.Sprintf("Restored %s from the latest backup, %s", entry.Name(), timestamp), 0)
	return nil
}

func previewRestoreFromTimestamp(backupDir string, entry backup.Entry, targetPath, timestamp string, opts backup.RestoreOptions) error {
	backupInfo, err := backup.GetBackupByTimestampInDir(backupDir, timestamp)
	if err != nil {
		return err
	}

	if err := backup.ValidateRestore(backupInfo.Path, entry, targetPath, opts); err != nil {
		return err
	}

	ui.Done(ui.MarkNone, fmt.Sprintf("Would restore %s from backup %s", entry.Name(), timestamp), 0)
	return nil
}

func previewRestoreInDir(backupDir string, entry backup.Entry, targetPath, timestamp string, opts backup.RestoreOptions) error {
	if timestamp != "" {
		return previewRestoreFromTimestamp(backupDir, entry, targetPath, timestamp, opts)
	}

	backups, err := backup.FindBackupsInDir(backupDir, entry)
	if err != nil {
		return err
	}

	if len(backups) == 0 {
		return backup.NoBackupError(entry)
	}

	latest := backups[0]
	if err := backup.ValidateRestore(latest.Path, entry, targetPath, opts); err != nil {
		return err
	}

	ui.Done(ui.MarkNone, fmt.Sprintf("Would restore %s from the latest backup, %s", entry.Name(), latest.Timestamp), 0)
	return nil
}

func printBackupHelp() {
	printHelp("skillshare backup [agents] [target] [options]\n       skillshare backup files [list|show|restore|retention|cleanup|delete|purge] ...", "Create a snapshot of target skill directories.\nWithout arguments, backs up all targets.",
		helpGroup{title: "Arguments", rows: []helpRow{
			{"target", "Target name to backup (optional; backs up all if omitted)"},
		}},
		helpGroup{title: "Options", rows: []helpRow{
			{"--all", "Backup both skills and agents"},
			{"-p, --project", "Use project mode (.skillshare/backups/); agents only"},
			{"-g, --global", "Use global mode (default for skills)"},
			{"-l, --list", "List all existing backups"},
			{"-c, --cleanup", "Remove backups beyond retention limits and abandoned incomplete directories"},
			{"--delete <ts>", "Delete one backup (timestamp from --list); with -p, or\n'backup agents' in a project, from .skillshare/backups/"},
			{"-n, --dry-run", "Preview what would be backed up, cleaned up, or deleted"},
			{"-t, --target <name>", "Specify target name (alternative to positional arg)"},
		}},
		helpExamples(
			helpRow{"skillshare backup", "Backup all targets"},
			helpRow{"skillshare backup claude", "Backup only claude"},
			helpRow{"skillshare backup --list", "List all backups"},
			helpRow{"skillshare backup --cleanup", "Remove old backups and abandoned incomplete directories"},
			helpRow{"skillshare backup --cleanup --dry-run", "Preview cleanup"},
			helpRow{"skillshare backup --list -p", "List this project's (agents) backups"},
			helpRow{"skillshare backup --delete 2024-01-15_14-30-45", ""},
			helpRow{"skillshare backup files", "Files skillshare saved before rewriting them"},
			helpRow{"skillshare backup agents", "Backup all agent targets"},
			helpRow{"skillshare backup agents -p", "Backup project agent targets"},
			helpRow{"skillshare backup --all", "Backup skills + agents"},
		),
	)
}

func printRestoreHelp() {
	printHelp("skillshare restore [agents] [target] [options]", "Restore target skills from a backup snapshot.\nWithout arguments, launches an interactive TUI.",
		helpGroup{title: "Arguments", rows: []helpRow{
			{"target", "Target name to restore (optional)"},
		}},
		helpGroup{title: "Options", rows: []helpRow{
			{"--all", "Restore both skills and agents"},
			{"-p, --project", "Use project mode (.skillshare/backups/); agents only"},
			{"-g, --global", "Use global mode (default for skills)"},
			{"-f, --from <ts>", "Restore from specific timestamp (e.g. 2024-01-15_14-30-45)"},
			{"--force", "Overwrite non-empty target directory"},
			{"-y, --yes", "Restore a backup made from another folder without asking"},
			{"-n, --dry-run", "Preview what would be restored without making changes"},
			{"--no-tui", "Skip interactive TUI, show backup list instead"},
		}},
		helpExamples(
			helpRow{"skillshare restore", "Interactive TUI"},
			helpRow{"skillshare restore claude", "Restore claude from latest backup"},
			helpRow{"skillshare restore claude --from 2024-01-15_14-30-45", ""},
			helpRow{"skillshare restore claude --dry-run", "Preview restore"},
			helpRow{"skillshare restore --no-tui", "List backups (no TUI)"},
			helpRow{"skillshare restore agents claude", "Restore agents claude target"},
			helpRow{"skillshare restore agents claude -p", "Restore project agents"},
			helpRow{"skillshare restore --all claude", "Restore skills + agents"},
		),
	)
}
