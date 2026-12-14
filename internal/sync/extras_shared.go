package sync

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/sourcefs"
	"skillshare/internal/utils"
)

// CheckSharedParents refuses links on the way to a destination. The leaf
// itself may be a link placed by a previous sync.
func CheckSharedParents(path string) error {
	if !filepath.IsAbs(path) {
		return fmt.Errorf("shared path must be absolute")
	}
	root := filepath.VolumeName(path) + string(filepath.Separator)
	if home, err := os.UserHomeDir(); err == nil {
		if rel, err := filepath.Rel(home, path); err == nil && filepath.IsLocal(rel) {
			root = home
		}
	}
	r, err := sourcefs.Open(root)
	if err != nil {
		return err
	}
	defer r.Close()
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return err
	}
	return r.CheckParent(rel)
}

// CheckSharedSource also covers links nested inside an extra. A missing
// source is normal while Git or a file synchronizer delivers the files.
func CheckSharedSource(dir, file string) error {
	path := filepath.Join(dir, file)
	if err := CheckSharedParents(path); err != nil {
		return err
	}
	return checkSharedTree(path)
}

func checkSharedTree(path string) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if utils.IsLinkMode(path, info.Mode()) || (!info.IsDir() && !info.Mode().IsRegular()) {
		return fmt.Errorf("shared source %s is a link or special file", path)
	}
	if !info.IsDir() {
		return nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := checkSharedTree(filepath.Join(path, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

// Placements are private records, keyed by absolute output. A successful
// no-op on a pre-existing identical copy must never confer ownership.
type extraPlacements map[string]string

func (p extraPlacements) owns(path string) (bool, error) {
	record, ok := p[path]
	if !ok {
		return false, nil
	}
	if strings.HasPrefix(record, "link:") {
		return LinksTo(path, strings.TrimPrefix(record, "link:")), nil
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, nil
	}
	if record == "managed" {
		return true, nil
	}
	hash, err := utils.FileHash(path)
	return hash == record, err
}

func (p extraPlacements) record(path, source, mode string) error {
	switch {
	case config.ManagedExtraMode(mode):
		p[path] = "managed"
	case mode == "copy":
		hash, err := utils.FileHash(path)
		if err != nil {
			return err
		}
		p[path] = hash
	default:
		p[path] = "link:" + source
	}
	return nil
}

// RecordInstructionPlacement records a dashboard delivery only when
// restore's own attachment record or a source-specific marker proves it.
func RecordInstructionPlacement(f ExtraFile, placements map[string]string) error {
	if err := CheckSharedParents(f.Target); err != nil {
		return err
	}
	if config.ManagedExtraMode(f.Mode) {
		if utils.IsSymlinkOrJunction(f.Target) {
			return nil
		}
		data, err := os.ReadFile(f.Target)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if f.Mode == "import" {
			if !f.hasImport(string(data)) {
				return nil
			}
		} else if block, err := f.findContentBlock(strings.Split(string(data), "\n")); err != nil || block == nil {
			return err
		}
	} else if !extraAttached(f.Target) || (f.Mode == "copy" && (!isOurExtraCopy(f.Target) || !contentEqual(f.Source, f.Target))) || (f.Mode != "copy" && !f.isOurLink()) {
		return nil
	}
	return extraPlacements(placements).record(f.Target, f.Source, f.Mode)
}

// A local reinitialization can publish a new source before the next sync.
// Only detach a link that still matches the previous delivery receipt.
func (p extraPlacements) detachLink(path string, dryRun bool) error {
	source, ok := strings.CutPrefix(p[path], "link:")
	if !ok || !LinksTo(path, source) {
		return fmt.Errorf("refusing linked shared target %s", path)
	}
	if !dryRun {
		if _, errs := pruneExtraSymlinkTarget(path); len(errs) != 0 {
			return fmt.Errorf("%s", errs[0])
		}
		delete(p, path)
	}
	return nil
}

func syncSharedFile(f ExtraFile, opts ExtraSyncOptions) (*ExtraResult, error) {
	if err := CheckSharedParents(f.Target); err != nil {
		return nil, err
	}
	if utils.IsSymlinkOrJunction(f.Target) && (!f.isOurLink() || config.ManagedExtraMode(f.Mode)) {
		if config.ManagedExtraMode(f.Mode) || !f.sourceExists() {
			return nil, fmt.Errorf("refusing linked shared target %s", f.Target)
		}
		if err := opts.placements.detachLink(f.Target, opts.DryRun); err != nil {
			return nil, err
		}
		if opts.DryRun {
			return &ExtraResult{Synced: 1}, nil
		}
	}
	if _, recorded := opts.placements[f.Target]; recorded {
		if _, err := os.Lstat(f.Target); err == nil {
			owned, err := opts.placements.owns(f.Target)
			if err != nil {
				return nil, err
			}
			if !owned {
				return &ExtraResult{Skipped: 1}, nil
			}
		}
	}
	result, err := SyncExtraFile(f, opts.DryRun, opts.ProjectRoot)
	if err == nil && !opts.DryRun && result.Synced > 0 && (config.ManagedExtraMode(f.Mode) || extraAttached(f.Target)) {
		err = opts.placements.record(f.Target, f.Source, f.Mode)
	}
	return result, err
}

// clearSharedFolder checks the entire folder before removing any entry.
// Only directories containing a verified delivery and the explicitly
// requested target itself may be removed, and only once they are empty.
func (p extraPlacements) clearSharedFolder(dir string, dryRun bool) error {
	var paths []string
	var inspect func(string) error
	inspect = func(path string) error {
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if info.IsDir() && !utils.IsLinkMode(path, info.Mode()) {
			entries, err := os.ReadDir(path)
			if err != nil {
				return err
			}
			if len(entries) == 0 && path != dir {
				return fmt.Errorf("%s holds files skillshare did not place (%s)", dir, path)
			}
			for _, entry := range entries {
				if err := inspect(filepath.Join(path, entry.Name())); err != nil {
					return err
				}
			}
		} else {
			owned, err := p.owns(path)
			if err != nil {
				return err
			}
			if path == dir || !owned || p[path] == "managed" {
				return fmt.Errorf("%s holds files skillshare did not place (%s); move them out, then sync again", dir, path)
			}
		}
		paths = append(paths, path)
		return nil
	}
	if err := inspect(dir); err != nil || dryRun {
		return err
	}
	root, err := os.OpenRoot(filepath.Dir(dir))
	if err != nil {
		return err
	}
	defer root.Close()
	for _, path := range paths {
		rel, err := filepath.Rel(filepath.Dir(dir), path)
		if err != nil {
			return err
		}
		if err := root.Remove(rel); err != nil {
			return err
		}
		delete(p, path)
	}
	return nil
}

// ClearSharedExtra detaches only recorded outputs of targets that went
// away. A changed or replaced file stays local, even after its source is gone.
func ClearSharedExtra(cfg *config.Config, old config.ExtraConfig, records map[string]string) error {
	placements := extraPlacements(records)
	for _, target := range old.Targets {
		keep, all := stillDelivered(cfg, old, target)
		if all {
			continue
		}
		single := NewExtraFile(old.Source, old.File, target.Path, target.As, target.Mode)
		for path := range placements {
			if keep[path] {
				continue
			}
			switch {
			case old.File != "":
				if path != single.Target {
					continue
				}
			default:
				// A switch to symlink may still be waiting for --force,
				// leaving per-file placements under the same target.
				if rel, err := filepath.Rel(target.Path, path); err != nil || !filepath.IsLocal(rel) || rel == "." && target.Mode != "symlink" {
					continue
				}
			}
			if err := CheckSharedParents(path); err != nil {
				return err
			}
			owned, err := placements.owns(path)
			if err != nil {
				return err
			}
			if owned {
				if old.File != "" {
					if single.Mode == "import" {
						data, err := os.ReadFile(single.Target)
						if err != nil {
							return err
						}
						if malformedImportBlock(string(data)) {
							return fmt.Errorf("%s has a damaged managed import block", single.Target)
						}
					}
					if _, err := RestoreExtraTarget(single); err != nil {
						return err
					}
				} else {
					root, err := os.OpenRoot(filepath.Dir(path))
					if err != nil {
						return err
					}
					err = root.Remove(filepath.Base(path))
					root.Close()
					if err != nil {
						return err
					}
					if path != target.Path {
						cleanEmptyParents(filepath.Dir(path), target.Path)
					}
				}
			}
			delete(placements, path)
		}
	}
	return nil
}

func stillDelivered(cfg *config.Config, old config.ExtraConfig, target config.ExtraTargetConfig) (map[string]bool, bool) {
	keep := map[string]bool{}
	if old.Name == config.AgentsExtraName {
		var paths []string
		for name, tc := range cfg.Targets {
			builtin, _ := config.LookupGlobalAgentTarget(name)
			paths = append(paths, config.ExpandPath(cmp.Or(tc.AgentsConfig().Path, builtin.Path)))
		}
		if AgentTargetPaths(cfg.EffectiveAgentsSource(), paths)[target.Path] {
			return nil, true
		}
	}
	for _, e := range cfg.EffectiveExtras() {
		for _, other := range e.Targets {
			other.Path = config.ExpandPath(other.Path)
			if other.Path != target.Path {
				continue
			}
			if e.Name == old.Name {
				// A whole-folder replacement needs explicit force. Keep the
				// existing delivery until sync can check every file together.
				if old.File == "" && e.File == "" && target.Mode != "symlink" && other.Mode == "symlink" {
					return nil, true
				}
				if old.Source == config.ResolveExtrasSourceDir(e, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource()) && old.File == e.File && reflect.DeepEqual(other, target) {
					return nil, true
				}
			} else if e.File != "" {
				if !config.ManagedExtraMode(target.Mode) || !config.ManagedExtraMode(other.Mode) {
					keep[filepath.Join(other.Path, cmp.Or(other.As, e.File))] = true
				}
			} else if other.Mode == "symlink" {
				return nil, true
			} else {
				src := config.ResolveExtrasSourceDir(e, cfg.EffectiveExtrasSource(), cfg.EffectiveSkillsSource())
				files, err := ManagedExtraTargetFiles(other, src, filepath.Join(filepath.Dir(config.ConfigPath()), "extensions"))
				if err != nil {
					return nil, true
				}
				for rel := range files {
					keep[filepath.Join(other.Path, rel)] = true
				}
			}
		}
	}
	return keep, false
}
