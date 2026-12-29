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

// LegacyExtra is a legacy extras folder: moved to its new place, or kept and
// read where it is.
type LegacyExtra struct {
	Name, Dir string
	Kept      bool
}

// MigrateExtrasDir moves the legacy folder of an extra, <config folder>/<name>/,
// to <config folder>/extras/<name>/. It moves only the folder of an extra whose
// source is that default place. A folder that other settings may use is kept, and
// one of skillshare's own is no extra. A dry run only returns what it would do.
// Warnings are for cases that need the user's attention.
func MigrateExtrasDir(cfg *Config, dryRun bool) (found []LegacyExtra, warnings []string) {
	configDir := filepath.Dir(cfg.EffectiveSkillsSource())
	for _, extra := range cfg.Extras {
		name := extra.Name
		oldPath := filepath.Join(configDir, name)
		newPath := filepath.Join(configDir, "extras", name)
		source := ResolveExtrasSourceDir(extra, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource())
		if !dirExists(oldPath) || !utils.PathsEqual(sourcewalk.Canonical(source), sourcewalk.Canonical(newPath)) {
			continue
		}
		own := cfg.ownFolder(oldPath)
		used := own || cfg.mayUse(oldPath)
		switch _, err := os.Lstat(newPath); {
		case err == nil && used:
			continue
		case err == nil:
			warnings = append(warnings, fmt.Sprintf("both legacy %s/ and extras/%s/ exist; using new", name, name))
			continue
		case !errors.Is(err, fs.ErrNotExist):
			warnings = append(warnings, fmt.Sprintf("failed to move %s/ to extras/%s/: %v", name, name, err))
			continue
		case own:
			warnings = append(warnings, fmt.Sprintf("%s/ was not moved to extras/%s/, because skillshare uses it for something else", name, name))
			continue
		case used:
			warnings = append(warnings, fmt.Sprintf("%s/ was not moved to extras/%s/, because other settings may use it; to keep it there, set this extra's source to %s", name, name, utils.FoldHomePath(oldPath)))
			found = append(found, LegacyExtra{Name: name, Dir: oldPath, Kept: true})
			continue
		}
		if !dryRun {
			if err := moveExtrasDir(oldPath, newPath); err != nil && !dirExists(oldPath) && dirExists(newPath) {
				continue // another sync moved it
			} else if err != nil {
				warnings = append(warnings, fmt.Sprintf("failed to move %s/ to extras/%s/: %v", name, name, err))
				continue
			}
			// In symlink mode the target links to the old place; the sync makes the link again.
			for _, target := range extra.Targets {
				if !linksTo(target.Path, oldPath) {
					continue
				}
				if err := os.Remove(target.Path); err != nil {
					warnings = append(warnings, fmt.Sprintf("the link to the old %s/ stays: %v", name, err))
				}
			}
		}
		found = append(found, LegacyExtra{Name: name, Dir: oldPath})
	}
	return found, warnings
}

func moveExtrasDir(oldPath, newPath string) error {
	if err := os.MkdirAll(filepath.Dir(newPath), 0755); err != nil {
		return err
	}
	dest, err := os.Readlink(oldPath)
	if err != nil || filepath.IsAbs(dest) {
		return os.Rename(oldPath, newPath)
	}
	// A relative link leads elsewhere from its new place.
	if err := os.Symlink(filepath.Join(utils.ResolveSymlink(filepath.Dir(oldPath)), dest), newPath); err != nil {
		return err
	}
	return os.Remove(oldPath)
}

// linksTo reports whether link is a link to path, where nothing is any more.
func linksTo(link, path string) bool {
	dest, err := os.Readlink(link)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(dest) {
		dest = filepath.Join(utils.ResolveSymlink(filepath.Dir(link)), dest)
	}
	return utils.PathsEqual(sourcewalk.Canonical(dest), sourcewalk.Canonical(path))
}

// ownFolder reports whether dir holds the skills or agents source, or files that
// skillshare keeps for itself.
func (c *Config) ownFolder(dir string) bool {
	paths := []string{c.EffectiveSkillsSource(), c.EffectiveAgentsSource()}
	for _, own := range []struct {
		parent string
		names  []string
	}{
		{filepath.Dir(ConfigPath()), []string{"extensions", "hub-drafts"}},
		{DataDir(), []string{"backups", "trash"}}, // on Windows these three are the config folder
		{StateDir(), []string{"bundles", "hooks", "listing", "log-locks", "logs", "mcp", "plugins", "projects"}},
		{CacheDir(), []string{"ui", "usage"}},
	} {
		for _, name := range own.names {
			paths = append(paths, filepath.Join(own.parent, name))
		}
	}
	return slices.ContainsFunc(paths, func(path string) bool { return within(path, dir) })
}

// mayUse reports whether an extra or a file setting reads from dir, or a value
// anywhere in the config names it.
func (c *Config) mayUse(dir string) bool {
	extras := slices.Clone(c.Extras)
	for root, p := range c.Projects { // also those whose folder is missing now
		declared, err := c.ProjectExtras(root, p)
		if err != nil {
			return true // cannot tell
		}
		extras = append(extras, declared...)
	}
	var paths []string
	for _, extra := range extras {
		paths = append(paths, ResolveExtrasSourceDir(extra, c.EffectiveExtrasSource(), c.EffectiveSkillsSource()))
	}
	for _, file := range codeFiles(&c.Hooks) {
		paths = append(paths, filepath.Join(filepath.Dir(ConfigPath()), file))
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

// mentions reports whether a value in the YAML file has the name of dir after the
// name of the folder it is in, as a path to it has however it starts: with ~, with
// a variable, or in the middle of a command.
func mentions(file, dir string) bool {
	data, err := os.ReadFile(file)
	if err != nil {
		return !errors.Is(err, fs.ErrNotExist) // cannot tell
	}
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil {
		return true
	}
	parent := filepath.Dir(dir)
	named := regexp.MustCompile(`(?i)(` + regexp.QuoteMeta(filepath.Base(parent)) + `|` + regexp.QuoteMeta(filepath.Base(sourcewalk.Canonical(parent))) +
		`)["']?[/\\]+` + regexp.QuoteMeta(filepath.Base(dir)) + `($|[^a-z0-9_.-])`)
	home, _ := os.UserHomeDir() // the parent itself, as in ~/<name>
	expand := strings.NewReplacer("${HOME}", home, "$HOME", home, "~/", home+"/")
	return slices.ContainsFunc(scalars(&doc), func(text string) bool { return named.MatchString(expand.Replace(text)) })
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

// codeFiles returns the codeFile values under node. They are relative to the config.
func codeFiles(node *yaml.Node) []string {
	var out []string
	for i, child := range node.Content {
		if node.Kind == yaml.MappingNode && i%2 == 1 && node.Content[i-1].Value == "codeFile" {
			if child.Alias != nil {
				child = child.Alias
			}
			out = append(out, child.Value)
		}
		out = append(out, codeFiles(child)...)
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
