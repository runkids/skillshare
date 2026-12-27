package install

import (
	"path"
	"path/filepath"
	"strings"
)

// SetTargetOverride records the targets for a managed (tracked-repo or
// installed) skill, keyed by its source-relative path. An empty list is kept
// as an explicit "all targets" override so it still replaces the skill's
// frontmatter.
func (s *MetadataStore) SetTargetOverride(relPath string, targets []string) {
	if s.TargetOverrides == nil {
		s.TargetOverrides = make(map[string][]string)
	}
	if targets == nil {
		targets = []string{}
	}
	s.TargetOverrides[filepath.ToSlash(relPath)] = targets
}

// RemoveTargetOverrides drops the override for relPath and every skill below
// it, e.g. all skills of a tracked repo when the repo is uninstalled.
func (s *MetadataStore) RemoveTargetOverrides(relPath string) {
	relPath = filepath.ToSlash(relPath)
	for key := range s.TargetOverrides {
		if key == relPath || strings.HasPrefix(key, relPath+"/") {
			delete(s.TargetOverrides, key)
		}
	}
}

// HasTargetOverrideOwner reports whether relPath has an install metadata entry
// in the store (directly or through an ancestor folder install), so dashboard
// target edits live in .metadata.json instead of modifying SKILL.md.
func (s *MetadataStore) HasTargetOverrideOwner(sourceDir, relPath string) bool {
	if s == nil {
		return false
	}
	relPath = filepath.ToSlash(relPath)
	if s.GetByPath(relPath) != nil {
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
	store, err := loadMetadataFile(dir)
	if err != nil {
		return nil
	}
	return store.TargetOverrides
}

// LoadEffectiveTargetOverrides reads dir's .metadata.json without migrating or
// rewriting it, returning target overrides together with a predicate reporting
// whether relPath has an install metadata owner.
func LoadEffectiveTargetOverrides(dir string) (map[string][]string, func(relPath string) bool) {
	store, err := loadMetadataFile(dir)
	if err != nil || len(store.TargetOverrides) == 0 {
		return nil, nil
	}
	return store.TargetOverrides, func(relPath string) bool {
		return store.HasTargetOverrideOwner(dir, relPath)
	}
}
