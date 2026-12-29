package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
)

// cmdExtrasRemoveTarget handles `skillshare extras <name> --remove-target <path>
// [--prune]`. It removes one target from an existing extra. By default only the
// config entry is removed (synced files are left on disk); --prune additionally
// deletes the skillshare-managed files under that target.
func cmdExtrasRemoveTarget(args []string) error {
	start := time.Now()

	mode, rest, err := parseModeArgs(args, "--remove-target")
	if err != nil {
		return err
	}

	cwd, _ := os.Getwd()
	mode = resolveAutoMode(mode, cwd)
	applyModeLabel(mode)

	var name, rmPath string
	var prune bool
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case "--remove-target":
			if i+1 >= len(rest) {
				return fmt.Errorf("--remove-target requires a path argument")
			}
			i++
			rmPath = rest[i]
		case "--prune":
			prune = true
		case "--help", "-h":
			printExtrasRemoveTargetHelp()
			return nil
		default:
			if name == "" {
				name = rest[i]
			} else {
				return fmt.Errorf("unexpected argument: %s", rest[i])
			}
		}
	}

	if name == "" {
		return fmt.Errorf("extras name is required: skillshare extras <name> --remove-target <path>")
	}
	if rmPath == "" {
		return fmt.Errorf("--remove-target requires a path argument")
	}
	if project, extra, ok, err := parseProjectExtra(mode, name); err != nil {
		return err
	} else if ok {
		return extrasRemoveTargetProjectExtra(project, extra, rmPath, prune, start)
	}

	var extras []config.ExtraConfig
	var configPath string
	var saveFn func() error
	var sourceDirForExtra func(config.ExtraConfig) string
	var extensionsDir string
	if mode == modeProject {
		projCfg, loadErr := config.LoadProject(cwd)
		if loadErr != nil {
			return loadErr
		}
		extras = projCfg.Extras
		configPath = config.ProjectConfigPath(cwd)
		saveFn = func() error { return projCfg.Save(cwd) }
		projectExtrasSource := projCfg.EffectiveExtrasSource(cwd)
		sourceDirForExtra = func(extra config.ExtraConfig) string {
			return config.ResolveExtrasSourceDirProject(extra, projectExtrasSource, cwd)
		}
		extensionsDir = projectExtensionsDir(cwd)
	} else {
		cfg, loadErr := config.Load()
		if loadErr != nil {
			return loadErr
		}
		extras = cfg.Extras
		configPath = config.ConfigPath()
		saveFn = cfg.Save
		extrasSource := cfg.EffectiveExtrasSource()
		skillsSource := cfg.EffectiveSkillsSource()
		sourceDirForExtra = func(extra config.ExtraConfig) string {
			return config.ResolveExtrasSourceDir(extra, extrasSource, skillsSource)
		}
		extensionsDir = globalExtensionsDir()
	}

	idx := -1
	for i := range extras {
		if extras[i].Name == name {
			idx = i
			break
		}
	}
	if idx == -1 {
		return fmt.Errorf("extra %q not found", name)
	}

	tIdx := -1
	var target config.ExtraTargetConfig
	for j, t := range extras[idx].Targets {
		if extraTargetPathMatches(mode, cwd, t.Path, rmPath) {
			tIdx = j
			target = t
			break
		}
	}
	if tIdx == -1 {
		return fmt.Errorf("target %q not found in extra %q", rmPath, name)
	}
	if len(extras[idx].Targets) == 1 {
		return fmt.Errorf("%q is the last target of %q — use 'skillshare extras remove %s' to remove the whole extra", rmPath, name, name)
	}
	// Resolve the on-disk target path for optional pruning before mutating config.
	resolved := canonicalExtraTargetPath(mode, cwd, target.Path)

	var pruned int
	var kept bool
	if prune {
		pruned, kept, err = clearExtraTarget(extras[idx], target, sourceDirForExtra(extras[idx]), extensionsDir, func(p string) string { return canonicalExtraTargetPath(mode, cwd, p) })
		if err != nil {
			return err
		}
	}

	extras[idx].Targets = append(extras[idx].Targets[:tIdx], extras[idx].Targets[tIdx+1:]...)

	if err := saveFn(); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}
	if !prune && extras[idx].File != "" {
		// No longer managed: a later attach here must record a fresh restore point.
		sync.ForgetExtraTarget(sync.NewExtraFile(sourceDirForExtra(extras[idx]), extras[idx].File, resolved, target.As, target.Mode))
	}

	ui.Done(ui.MarkOK, fmt.Sprintf("Removed target %s from %s", shortenPath(rmPath), name), 0)

	if kept {
		warnExtraTargetKept(rmPath, name, target.Mode)
	} else if prune {
		ui.Note(fmt.Sprintf("Pruned %s from %s", plural(pruned, "file"), shortenPath(rmPath)))
	} else if extras[idx].File != "" {
		ui.Note("Target file left in place and no longer managed. Sync will not remove it.")
	} else {
		ui.Note("Synced files left in place. Sync will not remove them; --prune removes them with the target.")
	}

	e := oplog.NewEntry("extras-target", "ok", time.Since(start))
	e.Args = map[string]any{"name": name, "target": rmPath, "action": "remove", "prune": prune}
	oplog.WriteWithLimit(configPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck

	return nil
}

// clearExtraTarget takes out what skillshare put at one target of an extra;
// resolve makes a target path absolute. kept reports a target that stays:
// see warnExtraTargetKept.
func clearExtraTarget(extra config.ExtraConfig, target config.ExtraTargetConfig, sourceDir, extensionsDir string, resolve func(string) string) (pruned int, kept bool, err error) {
	resolved := resolve(target.Path)
	mode := target.Mode
	if target.Extension != "" {
		if mode, err = validateExtensionMode(mode); err != nil {
			return 0, false, fmt.Errorf("target %q: %w", target.Path, err)
		}
	}
	var managedFiles map[string]bool
	var changed []string
	if extra.File == "" && mode == "copy" {
		if managedFiles, changed, err = sync.ManagedExtraTargetFiles(target, sourceDir, resolved, extensionsDir); err != nil {
			return 0, false, err
		}
	}
	pruned, kept, errs := sync.ClearExtraTarget(extra, sourceDir, resolved, target.As, mode, managedFiles, resolve)
	if len(errs) > 0 {
		for _, msg := range errs {
			ui.Warning("%s", msg)
		}
		return pruned, kept, fmt.Errorf("failed to prune target %s", shortenPath(target.Path))
	}
	for i, rel := range changed {
		changed[i] = filepath.Join(resolved, rel)
	}
	warnExtraFilesKept(changed)
	return pruned, kept, nil
}

// warnExtraFilesKept names files pruning left in place because they are not, or
// no longer, what sync writes there.
func warnExtraFilesKept(paths []string) {
	if len(paths) == 0 {
		return
	}
	short := make([]string, len(paths))
	for i, path := range paths {
		short[i] = shortenPath(path)
	}
	ui.Warning("Left in place, not what sync would write: %s", strings.Join(short, ", "))
}

// warnExtraTargetKept says why pruning left a whole target in place.
func warnExtraTargetKept(path, name, mode string) {
	if mode == "symlink" {
		ui.Warning("%s is not a link to %s's source; left in place", shortenPath(path), name)
		return
	}
	ui.Warning("%s is %s's source folder; left in place", shortenPath(path), name)
}

func printExtrasRemoveTargetHelp() {
	printHelp("skillshare extras <name> --remove-target <path> [--prune]", "Remove one target from an existing extra. By default only the config entry is\nremoved; synced files are left on disk. Use --prune to also delete the\nskillshare-managed files under that target.",
		helpGroup{title: "Options", rows: []helpRow{
			{"--remove-target <path>", "Target directory to remove (required; relative to the project folder for a project extra)"},
			{"--prune", "Also delete skillshare-managed files under that target"},
			{"-p, --project", "Use project mode (.skillshare/)"},
			{"-g, --global", "Use global mode (~/.config/skillshare/)"},
		}},
		helpExamples(
			helpRow{"skillshare extras rules --remove-target ~/.cursor/rules", ""},
			helpRow{"skillshare extras rules --remove-target ~/.cursor/rules --prune", ""},
		),
	)
}
