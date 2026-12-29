package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

	var absPath string
	if newPath == "~" || strings.HasPrefix(filepath.ToSlash(newPath), "~/") {
		absPath, err = config.ResolveGlobalPath(newPath)
	} else {
		absPath, err = filepath.Abs(newPath)
	}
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
		var dirs []string
		for _, old := range before {
			if i := slices.IndexFunc(after, func(e config.ExtraConfig) bool { return e.Name == old.Name }); i >= 0 {
				dirs = append(dirs, oldExtraLinkDirs(old,
					config.ResolveExtrasSourceDir(old, oldRoot, cfg.EffectiveSkillsSource()),
					config.ResolveExtrasSourceDir(after[i], moved.EffectiveExtrasSource(), moved.EffectiveSkillsSource()))...)
			}
		}
		noteOldExtraLinks(dirs, "-g")
	}

	e := oplog.NewEntry("extras-source", "ok", time.Since(start))
	e.Args = map[string]any{"path": absPath}
	oplog.WriteWithLimit(config.ConfigPath(), oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck

	return nil
}

// oldExtraLinkDirs returns oldDir when extra moved from it to newDir and sync
// takes the links extra has there for the user's own, else nothing.
func oldExtraLinkDirs(extra config.ExtraConfig, oldDir, newDir string) []string {
	links := extra.File == "" && slices.ContainsFunc(extra.Targets, func(t config.ExtraTargetConfig) bool {
		return sync.EffectiveMode(t.EffectiveMode()) != "copy"
	})
	if info, err := os.Stat(oldDir); err != nil || !info.IsDir() || !links || utils.SameDir(oldDir, newDir) {
		return nil
	}
	return []string{shortenPath(oldDir)}
}

// noteOldExtraLinks says how to renew links into the old source folders dirs.
// scope is the mode flag of the command.
func noteOldExtraLinks(dirs []string, scope string) {
	if len(dirs) == 0 {
		return
	}
	ui.Note("A plain sync keeps links into " + strings.Join(dirs, ", "))
	ui.Note("To link to the new source instead: skillshare sync extras --force " + scope)
	ui.Note("That also replaces your own files on synced names; skillshare backup files keeps them")
}

func printExtrasSourceHelp() {
	printHelp("skillshare extras source [path]", "Show or set the global extras_source directory.\n\nWithout arguments, shows the current extras_source path.\nWith a path argument, updates sources.extras if set, otherwise extras_source.\n\nThis setting is global-only. Project mode always uses .skillshare/extras/.",
		helpExamples(
			helpRow{"skillshare extras source", "Show current extras_source"},
			helpRow{"skillshare extras source ~/company-shared/extras", "Set extras_source"},
		),
	)
}
