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

func syncSharedFile(f ExtraFile, opts ExtraSyncOptions) (*ExtraResult, error) {
	if err := CheckSharedParents(f.Target); err != nil {
		return nil, err
	}
	if utils.IsSymlinkOrJunction(f.Target) && (!f.isOurLink() || config.ManagedExtraMode(f.Mode)) {
		return nil, fmt.Errorf("refusing linked shared target %s", f.Target)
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
			case target.Mode == "symlink":
				if path != target.Path {
					continue
				}
			default:
				if rel, err := filepath.Rel(target.Path, path); err != nil || !filepath.IsLocal(rel) || rel == "." {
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
