package install

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// cleanupSidecars runs both skill and agent sidecar migration on dir.
// Returns true if any sidecars were found and cleaned up.
func cleanupSidecars(store *MetadataStore, dir string) bool {
	before := storeFingerprint(store)
	migrateSkillSidecars(store, dir)
	migrateAgentSidecars(store, dir)
	return storeFingerprint(store) != before
}

// storeFingerprint returns a cheap fingerprint for change detection.
func storeFingerprint(s *MetadataStore) uint64 {
	var h uint64
	for k, e := range s.Entries {
		h += uint64(len(k))
		if e != nil && e.Source != "" {
			h += uint64(len(e.Source))
		}
	}
	return h
}

// ReadSkillMetadata includes pending skill declarations without saving the
// store or removing registry files during discovery.
func ReadSkillMetadata(dir string) (*MetadataStore, error) {
	store, legacy, err := ReadMetadata(dir)
	if err == nil && (legacy || store.RegistryPending) {
		migrateRegistryEntries(store, dir, "")
		if parent := filepath.Dir(dir); parent != dir {
			migrateRegistryEntries(store, parent, "")
		}
	}
	return store, err
}

// LoadMetadataWithMigration loads .metadata.json, or migrates from old format if needed.
// kind is "" for skills directories, "agent" for agents directories.
// When .metadata.json already exists, LoadMetadata handles sidecar cleanup automatically.
func LoadMetadataWithMigration(dir, kind string) (*MetadataStore, error) {
	// Fast path: .metadata.json exists — LoadMetadata handles sidecar cleanup.
	metaPath := filepath.Join(dir, MetadataFileName)
	if _, err := os.Stat(metaPath); err == nil {
		store, err := LoadMetadata(dir)
		if err != nil || !store.RegistryPending {
			return store, err
		}
		// A file without an entry of this kind is left for the folder it is for:
		// the skills and agents folders may share one.
		var merged []string
		for _, d := range legacyRegistryDirs(dir) {
			if migrateRegistryEntries(store, d, kind) {
				merged = append(merged, d)
			}
		}
		store.RegistryPending = false
		if err := store.Save(dir); err != nil {
			return store, err
		}
		for _, d := range merged {
			cleanupOldRegistry(d)
		}
		return store, nil
	}

	store := NewMetadataStore()

	// Phase 1: Migrate registry.yaml entries
	var migrated []string
	if migrateRegistryEntries(store, dir, kind) {
		migrated = append(migrated, dir)
	}
	if parent := filepath.Dir(dir); parent != dir && migrateRegistryEntries(store, parent, kind) {
		migrated = append(migrated, parent)
	}

	// Phase 2: Migrate sidecar .skillshare-meta.json files
	if kind == "agent" {
		migrateAgentSidecars(store, dir)
	} else {
		migrateSkillSidecars(store, dir)
	}

	store.dropOSMetadataHashes()

	// Phase 3: Save if we found anything to migrate
	if len(store.Entries) > 0 {
		if err := store.Save(dir); err != nil {
			return store, err
		}
	}

	// Phase 4: Clean up each old registry.yaml whose entries are saved now. Any
	// other file of that name may be the user's own.
	for _, d := range migrated {
		cleanupOldRegistry(d)
	}

	return store, nil
}

// localRegistryEntry mirrors config.SkillEntry without importing internal/config.
type localRegistryEntry struct {
	Name    string `yaml:"name"`
	Kind    string `yaml:"kind,omitempty"`
	Source  string `yaml:"source"`
	Tracked bool   `yaml:"tracked,omitempty"`
	Group   string `yaml:"group,omitempty"`
	Branch  string `yaml:"branch,omitempty"`
}

// localRegistry mirrors config.Registry without importing internal/config.
type localRegistry struct {
	Skills []localRegistryEntry `yaml:"skills,omitempty"`
}

// legacyRegistryDirs returns dir and its parent when their registry.yaml holds
// entries to migrate. Any other file of that name may be the user's own.
func legacyRegistryDirs(dir string) []string {
	var found []string
	for _, d := range []string{dir, filepath.Dir(dir)} {
		var reg localRegistry
		data, err := os.ReadFile(filepath.Join(d, "registry.yaml"))
		if err != nil || yaml.Unmarshal(data, &reg) != nil || slices.Contains(found, d) {
			continue
		}
		if slices.ContainsFunc(reg.Skills, func(e localRegistryEntry) bool { return e.Name != "" && e.Source != "" }) {
			found = append(found, d)
		}
	}
	return found
}

// migrateRegistryEntries reads registry.yaml in dir and merges matching entries into store.
// For skills dirs (kind=""), agent entries are skipped.
// For agents dirs (kind="agent"), skill entries are skipped.
// It reports whether the file held an entry that was merged.
func migrateRegistryEntries(store *MetadataStore, dir, kind string) (merged bool) {
	registryPath := filepath.Join(dir, "registry.yaml")
	data, err := os.ReadFile(registryPath)
	if err != nil {
		return false
	}

	var reg localRegistry
	if err := yaml.Unmarshal(data, &reg); err != nil {
		return false
	}

	for _, e := range reg.Skills {
		if e.Name == "" || e.Source == "" {
			continue
		}

		isAgent := e.Kind == "agent"

		// Filter: skills dir skips agent entries, agents dir skips skill entries
		if kind == "agent" && !isAgent {
			continue
		}
		if kind == "" && isAgent {
			continue
		}

		entry := store.Get(e.Name)
		if entry == nil {
			entry = &MetadataEntry{}
			store.Set(e.Name, entry)
		}

		entry.Source = e.Source
		entry.Kind = e.Kind
		entry.Tracked = e.Tracked
		entry.Group = e.Group
		entry.Branch = e.Branch
		merged = true
	}
	return merged
}

// migrateSkillSidecars walks subdirectories of dir, looks for .skillshare-meta.json
// inside each, reads as SkillMeta, merges fields into store entry, and removes old sidecar.
func migrateSkillSidecars(store *MetadataStore, dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, de := range entries {
		if !de.IsDir() {
			continue
		}
		skillName := de.Name()
		skillPath := filepath.Join(dir, skillName)
		walkSkillDir(store, skillPath, skillName, "")
	}
}

// walkSkillDir recursively walks a skill directory to find .skillshare-meta.json sidecars.
// group is the parent group prefix (empty for top-level skills).
// A tracked repo is left alone: a sidecar in it belongs to the repo's author, and
// removing it would leave uncommitted changes that block every update. Any other
// folder with a .git is an ordinary skill that an old version installed.
func walkSkillDir(store *MetadataStore, skillPath, name, group string) {
	if IsTrackedCheckout(skillPath) {
		return
	}
	sidecarPath := filepath.Join(skillPath, MetaFileName)
	if _, err := os.Stat(sidecarPath); err == nil {
		// This directory has a sidecar — it's a leaf skill
		mergeSkillSidecar(store, name, group, sidecarPath)
		os.Remove(sidecarPath)
		return
	}

	// Check if this has subdirectories (nested skills)
	subEntries, err := os.ReadDir(skillPath)
	if err != nil {
		return
	}

	for _, sub := range subEntries {
		if sub.IsDir() {
			subGroup := name
			if group != "" {
				subGroup = group + "/" + name
			}
			walkSkillDir(store, filepath.Join(skillPath, sub.Name()), sub.Name(), subGroup)
		}
	}
}

// mergeSkillSidecar reads a SkillMeta sidecar and merges its fields into the store.
func mergeSkillSidecar(store *MetadataStore, name, group, sidecarPath string) {
	data, err := os.ReadFile(sidecarPath)
	if err != nil {
		return
	}

	var meta SkillMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return
	}

	// Use full-path key for grouped skills.
	key := name
	if group != "" {
		key = group + "/" + name
	}

	entry := store.Get(key)
	if entry == nil {
		entry = &MetadataEntry{}
		store.Set(key, entry)
	}

	// Merge sidecar fields — sidecar has richer data
	if meta.Source != "" && entry.Source == "" {
		entry.Source = meta.Source
	}
	if meta.Kind != "" {
		entry.Kind = meta.Kind
	}
	if meta.Type != "" {
		entry.Type = meta.Type
	}
	if !meta.InstalledAt.IsZero() {
		entry.InstalledAt = meta.InstalledAt
	}
	if meta.RepoURL != "" {
		entry.RepoURL = meta.RepoURL
	}
	if meta.Subdir != "" {
		entry.Subdir = meta.Subdir
	}
	if meta.Version != "" {
		entry.Version = meta.Version
	}
	if meta.TreeHash != "" {
		entry.TreeHash = meta.TreeHash
	}
	if meta.FileHashes != nil {
		entry.FileHashes = meta.FileHashes
	}
	if meta.Branch != "" && entry.Branch == "" {
		entry.Branch = meta.Branch
	}
	if group != "" && entry.Group == "" {
		entry.Group = group
	}
	// Detect tracked repos: top-level parent starts with "_"
	root := group
	if idx := strings.Index(root, "/"); idx >= 0 {
		root = root[:idx]
	}
	if len(root) > 0 && root[0] == '_' {
		entry.Tracked = true
	}
}

// migrateAgentSidecars recursively scans dir for *.skillshare-meta.json files,
// merges them into the centralized store with Kind="agent", and removes the sidecars.
func migrateAgentSidecars(store *MetadataStore, dir string) {
	walkAgentSidecars(store, dir, "")
}

// walkAgentSidecars recursively walks dir for agent sidecar files.
// group is the parent prefix (empty for top-level, e.g. "demo" for agents/demo/).
// Tracked repos are left alone, as in walkSkillDir.
func walkAgentSidecars(store *MetadataStore, dir, group string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	const suffix = ".skillshare-meta.json"
	for _, de := range entries {
		if de.IsDir() {
			if IsTrackedCheckout(filepath.Join(dir, de.Name())) {
				continue
			}
			subGroup := de.Name()
			if group != "" {
				subGroup = group + "/" + de.Name()
			}
			walkAgentSidecars(store, filepath.Join(dir, de.Name()), subGroup)
			continue
		}
		if !strings.HasSuffix(de.Name(), suffix) {
			continue
		}

		agentName := strings.TrimSuffix(de.Name(), suffix)
		if agentName == "" {
			continue
		}
		// Use full-path key for grouped agents (e.g. "demo/reviewer")
		key := agentName
		if group != "" {
			key = group + "/" + agentName
		}

		sidecarPath := filepath.Join(dir, de.Name())
		mergeAgentSidecar(store, key, group, sidecarPath)
		os.Remove(sidecarPath)
	}
}

// mergeAgentSidecar reads a SkillMeta sidecar and merges its fields into the store.
func mergeAgentSidecar(store *MetadataStore, key, group, sidecarPath string) {
	data, err := os.ReadFile(sidecarPath)
	if err != nil {
		return
	}

	var meta SkillMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return
	}

	entry := store.Get(key)
	if entry == nil {
		entry = &MetadataEntry{}
		store.Set(key, entry)
	}

	if meta.Source != "" && entry.Source == "" {
		entry.Source = meta.Source
	}
	entry.Kind = "agent"
	if meta.Type != "" {
		entry.Type = meta.Type
	}
	if !meta.InstalledAt.IsZero() {
		entry.InstalledAt = meta.InstalledAt
	}
	if meta.RepoURL != "" {
		entry.RepoURL = meta.RepoURL
	}
	if meta.Subdir != "" {
		entry.Subdir = meta.Subdir
	}
	if meta.Version != "" {
		entry.Version = meta.Version
	}
	if meta.TreeHash != "" {
		entry.TreeHash = meta.TreeHash
	}
	if meta.FileHashes != nil {
		entry.FileHashes = meta.FileHashes
	}
	if meta.Branch != "" && entry.Branch == "" {
		entry.Branch = meta.Branch
	}
	if group != "" && entry.Group == "" {
		entry.Group = group
	}
}

// cleanupOldRegistry removes registry.yaml from dir (best-effort, ignores errors).
func cleanupOldRegistry(dir string) {
	os.Remove(filepath.Join(dir, "registry.yaml"))
}
