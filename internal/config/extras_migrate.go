package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"skillshare/internal/mcp"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// ExtrasMove is a legacy extras folder moved to its new place.
type ExtrasMove struct {
	Name, From string
}

// MigrateExtrasDir moves the legacy folder of an extra, <config folder>/<name>/,
// to <config folder>/extras/<name>/, and returns the moves. It moves only the
// folder of an extra whose source is that default place, and never one that
// something else uses. A dry run only returns the moves. Warnings are for cases
// that need the user's attention.
func MigrateExtrasDir(cfg *Config, dryRun bool) (moves []ExtrasMove, warnings []string) {
	configDir := filepath.Dir(cfg.EffectiveSkillsSource())
	for _, extra := range cfg.Extras {
		name := extra.Name
		oldPath := filepath.Join(configDir, name)
		newPath := filepath.Join(configDir, "extras", name)
		source := ResolveExtrasSourceDir(extra, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource())
		if !dirExists(oldPath) || !utils.PathsEqual(sourcewalk.Canonical(source), sourcewalk.Canonical(newPath)) {
			continue
		}
		used := cfg.uses(oldPath)
		switch _, err := os.Lstat(newPath); {
		case err == nil && used:
			continue
		case err == nil:
			warnings = append(warnings, fmt.Sprintf("both legacy %s/ and extras/%s/ exist; using new", name, name))
			continue
		case !errors.Is(err, fs.ErrNotExist):
			warnings = append(warnings, fmt.Sprintf("failed to move %s/ to extras/%s/: %v", name, name, err))
			continue
		case used:
			warnings = append(warnings, fmt.Sprintf("%s/ is also used by something else, so it was not moved to extras/%s/", name, name))
			continue
		}
		if !dryRun {
			if err := moveExtrasDir(oldPath, newPath, extra); err != nil {
				warnings = append(warnings, fmt.Sprintf("failed to move %s/ to extras/%s/: %v", name, name, err))
				continue
			}
		}
		moves = append(moves, ExtrasMove{name, oldPath})
	}
	return moves, warnings
}

// moveExtrasDir moves the folder of extra and removes the links that targets in
// symlink mode have to its old place, so that the sync makes them again.
func moveExtrasDir(oldPath, newPath string, extra ExtraConfig) error {
	if err := os.MkdirAll(filepath.Dir(newPath), 0755); err != nil {
		return err
	}
	var links []string
	for _, target := range extra.Targets {
		if dest, err := os.Readlink(target.Path); err == nil {
			if !filepath.IsAbs(dest) {
				dest = filepath.Join(utils.ResolveSymlink(filepath.Dir(target.Path)), dest)
			}
			if utils.SameDir(dest, oldPath) {
				links = append(links, target.Path)
			}
		}
	}
	if dest, err := os.Readlink(oldPath); err == nil && !filepath.IsAbs(dest) {
		// A relative link leads elsewhere from its new place.
		if err := os.Symlink(filepath.Join(utils.ResolveSymlink(filepath.Dir(oldPath)), dest), newPath); err != nil {
			return err
		}
		if err := os.Remove(oldPath); err != nil {
			return err
		}
	} else if err := os.Rename(oldPath, newPath); err != nil {
		return err
	}
	for _, link := range links {
		if err := os.Remove(link); err != nil {
			return err
		}
	}
	return nil
}

// uses reports whether dir, or something in it, is a source of skills, agents or
// extras, a folder of skillshare's own, or named anywhere in the config.
func (c *Config) uses(dir string) bool {
	paths := []string{c.EffectiveSkillsSource(), c.EffectiveAgentsSource()}
	configDir := filepath.Dir(ConfigPath())
	for _, own := range []struct {
		parent string
		names  []string
	}{
		{configDir, []string{"extensions", "hub-drafts"}},
		{DataDir(), []string{"backups", "trash"}}, // on Windows these three are the config folder
		{StateDir(), []string{"bundles", "hooks", "listing", "logs", "mcp", "plugins", "projects"}},
		{CacheDir(), []string{"ui", "usage"}},
	} {
		for _, name := range own.names {
			paths = append(paths, filepath.Join(own.parent, name))
		}
	}
	extras := slices.Clone(c.Extras)
	for root, p := range c.Projects { // also those whose folder is missing now
		declared, err := c.ProjectExtras(root, p)
		if err != nil {
			return true // cannot tell, so leave the folder
		}
		extras = append(extras, declared...)
	}
	for _, extra := range extras {
		paths = append(paths, ResolveExtrasSourceDir(extra, c.EffectiveExtrasSource(), c.EffectiveSkillsSource()))
	}
	for _, text := range scalars(&c.Hooks) {
		if strings.ContainsAny(text, `/\`) { // codeFile is relative to the config
			paths = append(paths, filepath.Join(configDir, text))
		}
	}
	files := []string{ConfigPath()}
	if c.Sources.MCP != "" {
		if file, err := mcp.ExternalPath(ConfigPath(), c.Sources.MCP); err == nil {
			paths, files = append(paths, file), append(files, file)
		}
	}
	return slices.ContainsFunc(paths, func(path string) bool { return within(path, dir) }) ||
		slices.ContainsFunc(files, func(file string) bool { return mentions(file, dir) })
}

// within reports whether path is dir or inside it, whatever way it is spelled.
func within(path, dir string) bool {
	for path = sourcewalk.Canonical(path); ; path = filepath.Dir(path) {
		if utils.SameDir(path, dir) {
			return true
		}
		if path == filepath.Dir(path) {
			return false
		}
	}
}

// mentions reports whether a value in the YAML file names dir or a file in it,
// also as a part, as in the command of a hook.
func mentions(file, dir string) bool {
	data, err := os.ReadFile(file)
	if err != nil {
		return !errors.Is(err, fs.ErrNotExist) // cannot tell, so leave the folder
	}
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil {
		return true
	}
	forms := regexp.QuoteMeta(filepath.ToSlash(dir))
	if folded := utils.FoldHomePath(dir); utils.HasTildePrefix(folded) {
		forms += `|(~|\$HOME|\$\{HOME\})` + regexp.QuoteMeta(filepath.ToSlash(folded[1:]))
	}
	named := regexp.MustCompile(`(?i)(` + forms + `)($|[^a-z0-9_.-])`)
	return slices.ContainsFunc(scalars(&doc), func(text string) bool { return named.MatchString(filepath.ToSlash(text)) })
}

// scalars returns the keys and values under node.
func scalars(node *yaml.Node) []string {
	if node.Kind == yaml.ScalarNode {
		return []string{node.Value}
	}
	var out []string
	for _, child := range node.Content {
		out = append(out, scalars(child)...)
	}
	return out
}

// dirExists reports whether path exists and is a directory.
func dirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}
