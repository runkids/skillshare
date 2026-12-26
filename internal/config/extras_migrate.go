package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"skillshare/internal/utils"
)

// ExtrasMove is a legacy extras folder moved to its new place.
type ExtrasMove struct {
	Name, From string
}

// MigrateExtrasDir moves the legacy folder of an extra, <config folder>/<name>/,
// to <config folder>/extras/<name>/, and returns the moves. It moves only the
// folder of an extra whose source is that default place, and never one that the
// config uses for something else. A dry run only returns the moves. Warnings are
// for cases that need the user's attention.
func MigrateExtrasDir(cfg *Config, dryRun bool) (moves []ExtrasMove, warnings []string) {
	configDir := filepath.Dir(cfg.EffectiveSkillsSource())
	for _, extra := range cfg.Extras {
		name := extra.Name
		oldPath := filepath.Join(configDir, name)
		newPath := filepath.Join(configDir, "extras", name)
		source := ResolveExtrasSourceDir(extra, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource())
		if !utils.PathsEqual(filepath.Clean(source), newPath) || cfg.usesAsSource(oldPath) {
			continue
		}

		oldExists := dirExists(oldPath)
		newExists := dirExists(newPath)

		if !oldExists {
			// Nothing to migrate (neither exists, or only new exists)
			continue
		}

		if oldExists && newExists {
			warnings = append(warnings, fmt.Sprintf("both legacy %s/ and extras/%s/ exist; using new", name, name))
			continue
		}

		if dryRun {
			moves = append(moves, ExtrasMove{name, oldPath})
			continue
		}

		// Old exists, new does not — perform migration
		if err := os.MkdirAll(filepath.Join(configDir, "extras"), 0755); err != nil {
			warnings = append(warnings, fmt.Sprintf("failed to create extras/ dir for %s: %v; using legacy path", name, err))
			continue
		}

		if err := os.Rename(oldPath, newPath); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				// Already migrated by another process — idempotent no-op
				continue
			}
			warnings = append(warnings, fmt.Sprintf("failed to migrate %s/ to extras/%s/: %v; using legacy path", name, name, err))
			continue
		}

		moves = append(moves, ExtrasMove{name, oldPath})
	}

	return moves, warnings
}

// usesAsSource reports whether the skills, the agents, an extra or skillshare's
// own files come from dir, from a folder in it or from one around it.
func (c *Config) usesAsSource(dir string) bool {
	sources := []string{c.EffectiveSkillsSource(), c.EffectiveAgentsSource(), c.EffectiveExtrasSource()}
	for _, own := range []string{"extensions", "hub-drafts"} {
		sources = append(sources, filepath.Join(filepath.Dir(ConfigPath()), own))
	}
	extras := c.EffectiveExtras()
	for root, p := range c.Projects { // also those whose folder is missing now
		declared, err := c.ProjectExtras(root, p)
		if err != nil {
			return true // cannot tell, so leave the folder
		}
		extras = append(extras, declared...)
	}
	for _, extra := range extras {
		sources = append(sources, ResolveExtrasSourceDir(extra, c.EffectiveExtrasSource(), c.EffectiveSkillsSource()))
	}
	within := func(path, folder string) bool {
		return utils.PathsEqual(path, folder) || utils.PathHasPrefix(path, folder+string(filepath.Separator))
	}
	dir = utils.ResolveSymlink(dir)
	return slices.ContainsFunc(sources, func(source string) bool {
		source = utils.ResolveSymlink(filepath.Clean(source))
		return within(source, dir) || within(dir, source)
	})
}

// dirExists reports whether path exists and is a directory.
func dirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}
