package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/sync"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
)

func cmdExtrasSource(args []string) error {
	start := time.Now()

	mode, rest, err := parseModeArgs(args)
	if err != nil {
		return err
	}

	if mode == modeAuto {
		mode = modeGlobal
	}

	applyModeLabel(mode)

	// Project mode does not use extras_source.
	if mode == modeProject {
		return fmt.Errorf("extras source is not supported in project mode (source is always .skillshare/extras/)")
	}

	// Parse args
	var newPath string
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case "--help", "-h":
			printExtrasSourceHelp()
			return nil
		default:
			if newPath == "" {
				newPath = rest[i]
			} else {
				return fmt.Errorf("unexpected argument: %s", rest[i])
			}
		}
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// No argument → show current value
	if newPath == "" {
		effective := cfg.EffectiveExtrasSource()
		value := shortenPath(effective)
		if cfg.Sources.Extras == "" && cfg.ExtrasSource == "" {
			value += ui.DimText(" (default)")
		}
		ui.Row(ui.MarkNone, "extras_source", value, ui.RowWidth("extras_source"))
		return nil
	}

	// Set new value
	absPath, err := filepath.Abs(newPath)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	before := cfg.EffectiveExtras()
	oldRoot := cfg.EffectiveExtrasSource()

	// Write to whichever field the user already uses; default to legacy field
	// for fresh configs to preserve the existing on-disk shape. If the user
	// has migrated to sources.extras, update that to avoid being shadowed.
	if cfg.Sources.Extras != "" {
		cfg.Sources.Extras = absPath
	} else {
		cfg.ExtrasSource = absPath
	}
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	ui.Done(ui.MarkOK, "Set extras_source to "+shortenPath(absPath), 0)
	// Loading again resolves the extras of the projects against the new root.
	if moved, err := config.Load(); err == nil {
		after := moved.EffectiveExtras()
		for _, old := range before {
			if i := slices.IndexFunc(after, func(e config.ExtraConfig) bool { return e.Name == old.Name }); i >= 0 {
				noteOldExtraLinks(old,
					config.ResolveExtrasSourceDir(old, oldRoot, cfg.EffectiveSkillsSource()),
					config.ResolveExtrasSourceDir(after[i], moved.EffectiveExtrasSource(), moved.EffectiveSkillsSource()), "-g")
			}
		}
	}

	e := oplog.NewEntry("extras-source", "ok", time.Since(start))
	e.Args = map[string]any{"path": absPath}
	oplog.WriteWithLimit(config.ConfigPath(), oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck

	return nil
}

// noteOldExtraLinks says how to renew the links extra has into its old source
// folder. While that folder exists, sync takes them for the user's own. scope is
// the mode flag of the command.
func noteOldExtraLinks(extra config.ExtraConfig, oldDir, newDir, scope string) {
	links := extra.File == "" && slices.ContainsFunc(extra.Targets, func(t config.ExtraTargetConfig) bool {
		return sync.EffectiveMode(t.EffectiveMode()) != "copy"
	})
	if info, err := os.Stat(oldDir); err != nil || !info.IsDir() || !links || utils.SameDir(oldDir, newDir) {
		return
	}
	ui.Note("sync keeps links into " + shortenPath(oldDir) + ". To point them at the new folder: skillshare sync extras --force " + scope)
}

func printExtrasSourceHelp() {
	printHelp("skillshare extras source [path]", "Show or set the global extras_source directory.\n\nWithout arguments, shows the current extras_source path.\nWith a path argument, sets extras_source in the global config.\n\nThis setting is global-only. Project mode always uses .skillshare/extras/.",
		helpExamples(
			helpRow{"skillshare extras source", "Show current extras_source"},
			helpRow{"skillshare extras source ~/company-shared/extras", "Set extras_source"},
		),
	)
}
