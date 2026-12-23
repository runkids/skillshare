package sync

import (
	"os"
	"path/filepath"
	"slices"

	"skillshare/internal/config"
	"skillshare/internal/utils"
)

// ProjectDeliveries lists what sync has placed in the project folder root (an
// absolute path): skills and agents in the project's targets, and the files of
// project and top-level extras targeting this folder. It reads the disk, so the
// list does not depend on which part of sync ran last. A link counts when it
// points into its source; a copy counts when the target's manifest records it,
// or for a copy-mode extra when it matches its source. Paths are absolute and sorted.
// Files an extra edits in place (import, prepend, append) are the user's and
// are left out.
func ProjectDeliveries(cfg *config.Config, root string) []string {
	var out []string
	skillsSource := cfg.EffectiveSkillsSource()
	agentsSource := cfg.EffectiveAgentsSource()
	for _, target := range cfg.Targets {
		if target.ProjectRoot() == "" || !utils.PathsEqual(target.ProjectRoot(), root) {
			continue
		}
		if path := target.SkillsConfig().Path; path != "" {
			out = append(out, deliveredIn(path, skillsSource)...)
		}
		if target.Agents != nil {
			if path := target.AgentsConfig().Path; path != "" {
				out = append(out, deliveredIn(path, agentsSource)...)
			}
		}
	}
	extensionsDir := filepath.Join(filepath.Dir(config.ConfigPath()), "extensions")
	key, _ := cfg.ProjectKey(root)
	projectName := cfg.Projects[key].ProjectName(key)
	for _, extra := range cfg.EffectiveExtras() {
		// A nested project's targets also lie inside root, but belong to its own block.
		if owner, _, scoped := config.SplitProjectTarget(extra.Name); scoped && owner != projectName {
			continue
		}
		source := config.ResolveExtrasSourceDir(extra, cfg.EffectiveExtrasSource(), skillsSource)
		for _, target := range extra.Targets {
			path := config.ExpandPath(target.Path)
			if !within(path, root) {
				continue
			}
			out = append(out, extraDeliveries(extra, target, source, path, extensionsDir)...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// deliveredIn lists the entries sync placed in a skills or agents folder: the
// folder itself when it is a link into source (symlink mode), else the entries
// its manifest records, its links into source, and the manifest file.
func deliveredIn(dir, source string) []string {
	if utils.IsSymlinkOrJunction(dir) {
		if linksIntoSource(dir, source) {
			return []string{dir}
		}
		return nil
	}
	var out []string
	if manifest, err := ReadManifest(dir); err == nil {
		for name := range manifest.Managed {
			if p := filepath.Join(dir, filepath.FromSlash(name)); lexists(p) {
				out = append(out, p)
			}
		}
	}
	if p := filepath.Join(dir, ManifestFile); lexists(p) {
		out = append(out, p)
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if p := filepath.Join(dir, e.Name()); utils.IsSymlinkOrJunction(p) && linksIntoSource(p, source) {
			out = append(out, p)
		}
	}
	return out
}

func extraDeliveries(extra config.ExtraConfig, target config.ExtraTargetConfig, source, path, extensionsDir string) []string {
	if extra.File != "" {
		f := NewExtraFile(source, extra.File, path, target.As, target.Mode)
		if f.Mode == "import" || isContentBlockMode(f.Mode) || ExtraFileStatus(f) != "synced" {
			return nil
		}
		return []string{f.Target}
	}
	if ExtraTargetMode(target.Mode, false) == "symlink" && target.Extension == "" {
		if utils.IsSymlinkOrJunction(path) && linksIntoSource(path, source) {
			return []string{path}
		}
		return nil
	}
	files, _, err := DiscoverExtraTargetFiles(source, "", target)
	if err != nil {
		return nil
	}
	// A transform writes generated files under its output extension; like the
	// extras status, one that exists counts, since its content cannot be
	// checked without running the extension.
	outputExt := ""
	if target.Extension != "" {
		spec, err := ResolveExtensionSpec(target.Extension, extensionsDir)
		if err != nil || spec == nil {
			return nil
		}
		outputExt = spec.OutputExt
	}
	// Merge preserves local files even when identical. Only its tracked,
	// unedited fallback copies belong to sync.
	copies := loadCopyTracker(path)
	var out []string
	seen := map[string]bool{}
	for _, rel := range files {
		tgtRel, ok := FlattenRel(rel, target.Flatten, seen)
		if !ok {
			continue
		}
		p := filepath.Join(path, ApplyOutputExt(tgtRel, outputExt))
		src := filepath.Join(source, rel)
		switch {
		case !lexists(p):
		case target.Extension != "":
			if info, err := os.Lstat(p); err == nil && info.Mode().IsRegular() {
				out = append(out, p)
			}
		case utils.IsSymlinkOrJunction(p):
			if linksIntoSource(p, source) {
				out = append(out, p)
			}
		case copies.owns(tgtRel), target.Mode == "copy" && contentEqual(src, p):
			out = append(out, p)
		}
	}
	if p := filepath.Join(path, ManifestFile); lexists(p) {
		out = append(out, p)
	}
	return out
}

// within reports whether path is dir or lies below it; case-insensitive on Windows.
func within(path, dir string) bool {
	path, dir = filepath.Clean(path), filepath.Clean(dir)
	return utils.PathsEqual(path, dir) || utils.PathHasPrefix(path, dir+string(filepath.Separator))
}

func lexists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}
