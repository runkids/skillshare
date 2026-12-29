package main

import (
	"fmt"
	"os"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
)

// cmdExtrasAddTarget handles `skillshare extras <name> --add-target <path>
// [--mode <m>] [--flatten]`. It adds a new target to an existing extra.
// Config-only: it does not sync — the user runs `skillshare sync extras`.
func cmdExtrasAddTarget(args []string) error {
	start := time.Now()

	mode, rest, err := parseModeArgs(args, "--add-target", "--as", "--mode")
	if err != nil {
		return err
	}

	cwd, _ := os.Getwd()
	mode = resolveAutoMode(mode, cwd)
	applyModeLabel(mode)

	var name, addPath, syncMode, as string
	var flatten bool
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case "--add-target":
			if i+1 >= len(rest) {
				return fmt.Errorf("--add-target requires a path argument")
			}
			i++
			addPath = rest[i]
		case "--as":
			if i+1 >= len(rest) {
				return fmt.Errorf("--as requires a filename")
			}
			i++
			as = rest[i]
		case "--mode":
			if i+1 >= len(rest) {
				return fmt.Errorf("--mode requires an argument (merge/copy/symlink)")
			}
			i++
			syncMode = rest[i]
		case "--flatten":
			flatten = true
		case "--help", "-h":
			printExtrasAddTargetHelp()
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
		return fmt.Errorf("extras name is required: skillshare extras <name> --add-target <path>")
	}
	if addPath == "" {
		return fmt.Errorf("--add-target requires a path argument")
	}
	project, projectExtra, isProjectExtra, err := parseProjectExtra(mode, name)
	if err != nil {
		return err
	}
	if err := config.ValidateExtraMode(syncMode); err != nil {
		return err
	}
	if err := config.ValidateExtraFlatten(flatten, syncMode); err != nil {
		return err
	}
	if isProjectExtra {
		return extrasAddTargetProjectExtra(project, projectExtra, addPath, syncMode, as, flatten, start)
	}

	var extras []config.ExtraConfig
	var configPath string
	var saveFn func() error
	var validateFn func() error
	if mode == modeProject {
		projCfg, loadErr := config.LoadProject(cwd)
		if loadErr != nil {
			return loadErr
		}
		extras = projCfg.Extras
		configPath = config.ProjectConfigPath(cwd)
		saveFn = func() error { return projCfg.Save(cwd) }
		validateFn = func() error { return projCfg.ValidateExtras(cwd, name) }
	} else {
		cfg, loadErr := config.Load()
		if loadErr != nil {
			return loadErr
		}
		extras = cfg.Extras
		configPath = config.ConfigPath()
		saveFn = cfg.Save
		validateFn = func() error { return cfg.ValidateExtras(name) }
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
	for _, t := range extras[idx].Targets {
		if extraTargetPathMatches(mode, cwd, t.Path, addPath) {
			return fmt.Errorf("target %q already exists on extra %q — use --mode/--flatten to change its settings", addPath, name)
		}
	}

	storedPath, err := storedExtraTargetPath(mode, addPath)
	if err != nil {
		return fmt.Errorf("resolve target path: %w", err)
	}
	et := config.ExtraTargetConfig{Path: storedPath, Flatten: flatten, As: as, Mode: syncMode}
	if extras[idx].File != "" && et.Mode == "" && sync.NeedsCopy(singleFileTargetPath(extras[idx], et)) {
		et.Mode = "copy"
	}
	if err := config.ValidateExtraConfig(config.ExtraConfig{Name: name, File: extras[idx].File, Targets: []config.ExtraTargetConfig{et}}); err != nil {
		return err
	}
	extras[idx].Targets = append(extras[idx].Targets, et)

	if err := validateFn(); err != nil {
		return err
	}
	if err := saveFn(); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	shown := addPath
	if extras[idx].File != "" {
		shown = singleFileTargetPath(extras[idx], et)
	}
	ui.Done(ui.MarkOK, fmt.Sprintf("Added target %s to %s", shortenPath(shown), name), 0)
	ui.Next("skillshare sync extras"+projectSuffix(mode), "sync the new target")

	e := oplog.NewEntry("extras-target", "ok", time.Since(start))
	e.Args = map[string]any{"name": name, "target": addPath, "action": "add", "mode": syncMode}
	oplog.WriteWithLimit(configPath, oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck

	return nil
}

func printExtrasAddTargetHelp() {
	printHelp("skillshare extras <name> --add-target <path> [options]", "Add a new target directory to an existing extra. Config-only — run\n'skillshare sync extras' afterwards to sync files into the new target.",
		helpGroup{title: "Options", rows: []helpRow{
			{"--add-target <path>", "Target directory to add (required; relative to the project folder for a project extra)"},
			{"--mode <mode>", "Sync mode: merge (default; copy for a .goosehints target file), copy, symlink;\nimport, prepend or append for single-file extras"},
			{"--as <filename>", "Target filename (single-file extras only)"},
			{"--flatten", "Flatten subdirectory files into the target root"},
			{"-p, --project", "Use project mode (.skillshare/)"},
			{"-g, --global", "Use global mode (~/.config/skillshare/)"},
		}},
		helpExamples(
			helpRow{"skillshare extras rules --add-target ~/.cursor/rules", ""},
			helpRow{"skillshare extras commands --add-target ~/.config/opencode/commands --mode copy", ""},
		),
	)
}

// projectSuffix returns " -p" in project mode for use in user-facing hints.
func projectSuffix(mode runMode) string {
	if mode == modeProject {
		return " -p"
	}
	return ""
}
