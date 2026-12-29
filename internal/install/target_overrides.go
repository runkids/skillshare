package install

import (
	"path"
	"path/filepath"
	"strings"
)

// SetTargetOverride records a tracked-repository skill's dashboard choice.
func (s *MetadataStore) SetTargetOverride(relPath string, targets []string) {
	setTargets(&s.TargetOverrides, relPath, targets)
}

// SetInstalledTargets records a choice independent of the install record.
func (s *MetadataStore) SetInstalledTargets(relPath string, targets []string) {
	setTargets(&s.InstalledTargets, relPath, targets)
}

func setTargets(overrides *map[string][]string, relPath string, targets []string) {
	if *overrides == nil {
		*overrides = make(map[string][]string)
	}
	if targets == nil {
		targets = []string{}
	}
	(*overrides)[filepath.ToSlash(relPath)] = targets
}

// RemoveTargetOverrides drops the override for relPath and every skill below
// it, e.g. all skills of a tracked repo when the repo is uninstalled.
func (s *MetadataStore) RemoveTargetOverrides(relPath string) {
	relPath = filepath.ToSlash(relPath)
	for _, overrides := range []map[string][]string{s.TargetOverrides, s.InstalledTargets} {
		for key := range overrides {
			if key == relPath || strings.HasPrefix(key, relPath+"/") {
				delete(overrides, key)
			}
		}
	}
}

// HasTargetOverrideOwner keeps dashboard choices in metadata for installed
// skills, folder members and skills already managed this way.
func (s *MetadataStore) HasTargetOverrideOwner(sourceDir, relPath string) bool {
	if s == nil {
		return false
	}
	relPath = filepath.ToSlash(relPath)
	if _, ok := s.InstalledTargets[relPath]; ok || s.GetByPath(relPath) != nil {
		return true
	}
	for parent := path.Dir(relPath); parent != "." && parent != "/"; parent = path.Dir(parent) {
		if e := s.GetByPath(parent); e != nil && IsFolderInstall(filepath.Join(sourceDir, filepath.FromSlash(parent)), e) {
			return true
		}
	}
	return false
}

// LoadTargetOverrides reads the target overrides from dir's .metadata.json
// without migrating or rewriting the file. Returns nil when there are none.
func LoadTargetOverrides(dir string) map[string][]string {
	repos, _ := LoadEffectiveTargetOverrides(dir)
	return repos
}

// LoadEffectiveTargetOverrides reads both kinds of dashboard choices without
// migrating the metadata file. A stale repo setting never affects a local skill.
func LoadEffectiveTargetOverrides(dir string) (repos, installed map[string][]string) {
	store, err := loadMetadataFile(dir)
	if err != nil {
		return nil, nil
	}
	return store.TargetOverrides, store.InstalledTargets
}
