package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
)

func cmdExtrasRemove(args []string) error {
	mode, rest, err := parseModeArgs(args)
	if err != nil {
		return err
	}

	cwd, _ := os.Getwd()
	mode = resolveAutoMode(mode, cwd)

	applyModeLabel(mode)

	// Parse flags
	var name string
	force := false
	prune := false
	for _, a := range rest {
		switch a {
		case "--force", "-f":
			force = true
		case "--prune":
			prune = true
		case "--help", "-h":
			printExtrasRemoveHelp()
			return nil
		default:
			if name == "" {
				name = a
			} else {
				return fmt.Errorf("unexpected argument: %s", a)
			}
		}
	}

	if name == "" {
		return fmt.Errorf("extras name is required: skillshare extras remove <name>")
	}

	project, extra, ok, err := parseProjectExtra(mode, name)
	if err != nil {
		return err
	}
	if ok {
		return extrasRemoveProjectExtra(project, extra, force, prune)
	}
	if mode == modeProject {
		return extrasRemoveProject(cwd, name, force, prune)
	}
	return extrasRemoveGlobal(name, force, prune)
}

func removeExtraFromGlobalConfig(cfg *config.Config, name string) (string, error) {
	idx := -1
	var removed config.ExtraConfig
	for i, e := range cfg.Extras {
		if e.Name == name {
			idx = i
			removed = e
			break
		}
	}
	if idx == -1 {
		return "", fmt.Errorf("extra %q not found in config", name)
	}

	sourceDir := config.ResolveExtrasSourceDir(removed, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource())

	restored, restoreErr := restoreExtraFileTargets(removed, sourceDir, modeGlobal, "")
	if restoreErr == nil {
		cfg.Extras = append(cfg.Extras[:idx], cfg.Extras[idx+1:]...)
		if err := cfg.Save(); err != nil {
			return "", fmt.Errorf("failed to save config: %w", err)
		}
	}

	e := oplog.NewEntry("extras-remove", statusFromErr(restoreErr), 0)
	e.Args = map[string]any{"name": name, "scope": "global", "restored": restored}
	if restoreErr != nil {
		e.Message = restoreErr.Error()
	}
	oplog.WriteWithLimit(config.ConfigPath(), oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck

	return sourceDir, restoreErr
}

func removeExtraFromProjectConfig(projCfg *config.ProjectConfig, cwd, name string) (string, error) {
	idx, removed := findExtraByName(projCfg.Extras, name)
	if idx == -1 {
		return "", fmt.Errorf("extra %q not found in project config", name)
	}

	sourceDir := config.ResolveExtrasSourceDirProject(removed, projCfg.EffectiveExtrasSource(cwd), cwd)
	restored, restoreErr := restoreExtraFileTargets(removed, sourceDir, modeProject, cwd)
	if restoreErr == nil {
		projCfg.Extras = append(projCfg.Extras[:idx], projCfg.Extras[idx+1:]...)
		if err := projCfg.Save(cwd); err != nil {
			return "", fmt.Errorf("failed to save project config: %w", err)
		}
	}

	cfgPath := config.ProjectConfigPath(cwd)
	e := oplog.NewEntry("extras-remove", statusFromErr(restoreErr), 0)
	e.Args = map[string]any{"name": name, "scope": "project", "restored": restored}
	if restoreErr != nil {
		e.Message = restoreErr.Error()
	}
	oplog.WriteWithLimit(cfgPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck

	return sourceDir, restoreErr
}

func extraRemoveTargetNote(extra config.ExtraConfig, prune bool) string {
	switch {
	case extra.File != "":
		return "Target files will be restored to how they were before skillshare replaced them."
	case prune:
		return "Files synced to its targets are removed."
	default:
		return "Files synced to its targets stay; add --prune to remove them."
	}
}

// pruneExtraTargets removes what sync put in the targets of a directory extra
// that is about to leave the config, so a failure can be retried. A
// single-file extra needs none: its targets are restored on removal.
func pruneExtraTargets(extra config.ExtraConfig, sourceDir, extensionsDir string, mode runMode, cwd string) error {
	if extra.File != "" {
		return nil
	}
	total := 0
	for _, target := range extra.Targets {
		pruned, kept, err := clearExtraTarget("", target, sourceDir, canonicalExtraTargetPath(mode, cwd, target.Path), extensionsDir)
		if err != nil {
			return err
		}
		if kept {
			ui.Warning("%s is not a link to %s's source; left in place", shortenPath(target.Path), extra.Name)
		}
		total += pruned
	}
	ui.Note("Pruned " + plural(total, "file") + " from " + plural(len(extra.Targets), "target"))
	return nil
}

// noteExtraFilesLeft says where the files of a removed directory extra remain:
// it is no longer in the config, so sync does not visit its targets.
func noteExtraFilesLeft(extra config.ExtraConfig) {
	paths := make([]string, len(extra.Targets))
	for i, target := range extra.Targets {
		paths[i] = shortenPath(target.Path)
	}
	if len(paths) > 0 {
		ui.Note("Synced files stay in " + strings.Join(paths, ", ") + ". Sync will not remove them; --prune removes them with the extra.")
	}
}

// restoreExtraFileTargets undoes the targets of a removed single-file extra:
// its links, copies, or import lines go, and files it replaced come back.
// Directory extras keep their targets unless pruneExtraTargets clears them.
func restoreExtraFileTargets(extra config.ExtraConfig, sourceDir string, mode runMode, cwd string) (int, error) {
	return sync.RestoreExtraFileTargets(extra, sourceDir, func(path string) string {
		return canonicalExtraTargetPath(mode, cwd, path)
	})
}

func extrasRemoveGlobal(name string, force, prune bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Pre-resolve source path for confirmation and cleanup (before removal mutates the slice).
	idx, found := findExtraByName(cfg.Extras, name)
	if idx == -1 {
		return fmt.Errorf("extra %q not found in config", name)
	}
	sourceDir := config.ResolveExtrasSourceDir(found, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource())

	if !force {
		ui.Warning("This removes %q from the config", name)
		ui.Note(fmt.Sprintf("Source files in %s stay", shortenPath(sourceDir)))
		ui.Note(extraRemoveTargetNote(found, prune))
		fmt.Println()
		ok, err := ui.ConfirmAction("Remove?", false)
		if err != nil {
			return err
		}
		if !ok {
			ui.Cancelled("removed")
			return nil
		}
	}

	if prune {
		if err := pruneExtraTargets(found, sourceDir, globalExtensionsDir(), modeGlobal, ""); err != nil {
			return err
		}
	}
	sourceDir, err = removeExtraFromGlobalConfig(cfg, name)
	if err != nil {
		return err
	}

	ui.Done(ui.MarkOK, fmt.Sprintf("Removed %q from the extras config", name), 0)
	cleanEmptyExtrasDir(sourceDir)
	if found.File == "" && !prune {
		noteExtraFilesLeft(found)
	}
	return nil
}

func extrasRemoveProject(cwd, name string, force, prune bool) error {
	projCfg, err := config.LoadProject(cwd)
	if err != nil {
		return err
	}

	idx, found := findExtraByName(projCfg.Extras, name)
	if idx == -1 {
		return fmt.Errorf("extra %q not found in project config", name)
	}
	sourceDir := config.ResolveExtrasSourceDirProject(found, projCfg.EffectiveExtrasSource(cwd), cwd)
	if !force {
		ui.Warning("This removes %q from the project config", name)
		ui.Note(fmt.Sprintf("Source files in %s stay", shortenPath(sourceDir)))
		ui.Note(extraRemoveTargetNote(found, prune))
		fmt.Println()
		ok, err := ui.ConfirmAction("Remove?", false)
		if err != nil {
			return err
		}
		if !ok {
			ui.Cancelled("removed")
			return nil
		}
	}

	if prune {
		if err := pruneExtraTargets(found, sourceDir, projectExtensionsDir(cwd), modeProject, cwd); err != nil {
			return err
		}
	}
	sourceDir, err = removeExtraFromProjectConfig(projCfg, cwd, name)
	if err != nil {
		return err
	}

	ui.Done(ui.MarkOK, fmt.Sprintf("Removed %q from the project extras config", name), 0)
	cleanEmptyExtrasDir(sourceDir)
	if found.File == "" && !prune {
		noteExtraFilesLeft(found)
	}
	return nil
}

// cleanEmptyExtrasDir removes the source directory if it exists and is empty.
// Also removes the parent extras/ directory if it becomes empty.
func cleanEmptyExtrasDir(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return // doesn't exist or unreadable — nothing to do
	}
	if len(entries) == 0 {
		os.Remove(dir)
		ui.Note("Removed the empty source directory " + shortenPath(dir))
	} else {
		ui.Note(fmt.Sprintf("Kept %s in %s", plural(len(entries), "file"), shortenPath(dir)))
	}

	// Clean parent extras/ directory if empty
	removeEmptyDir(filepath.Dir(dir))
}

// cleanEmptyExtrasDirQuiet is the quiet variant of cleanEmptyExtrasDir for TUI use (no stdout writes).
func cleanEmptyExtrasDirQuiet(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	if len(entries) == 0 {
		os.Remove(dir)
	}
	removeEmptyDir(filepath.Dir(dir))
}

// findExtraByName returns the index and a copy of the ExtraConfig with the given name.
// Returns -1 and zero-value if not found.
func findExtraByName(extras []config.ExtraConfig, name string) (int, config.ExtraConfig) {
	for i, e := range extras {
		if e.Name == name {
			return i, e
		}
	}
	return -1, config.ExtraConfig{}
}

func printExtrasRemoveHelp() {
	printHelp("skillshare extras remove <name> [options]", "Remove an extra resource type from config.\n\nSource files are NOT deleted. Single-file targets are restored to their\npre-attach state. Directory extras leave target files in place;\nuse --prune to remove those too.",
		helpGroup{title: "Arguments", rows: []helpRow{
			{"name", "Name of the extra to remove, or <project>@<name> for an extra of a project"},
		}},
		helpGroup{title: "Options", rows: []helpRow{
			{"--prune", "Also remove the files sync put in its targets"},
			{"-f, --force", "Skip confirmation prompt"},
			{"-p, --project", "Remove from project config (.skillshare/)"},
			{"-g, --global", "Remove from global config (~/.config/skillshare/)"},
		}},
	)
}
