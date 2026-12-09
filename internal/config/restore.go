package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/install"
)

// ScopeHoldsSkills reports whether a git scope includes the skills store.
func ScopeHoldsSkills(scope string) bool { return scope == "" || scope == "skills" || scope == "root" }

type entriesContext struct {
	install.InstallContext
	entries []install.SkillEntryDTO
}

func (c entriesContext) ConfigSkills() []install.SkillEntryDTO { return c.entries }

// Restore must retain records for installs that fail.
func (entriesContext) Reconcile() error { return nil }

// missingTrackedRepos lists the tracked repos recorded in store whose checkout
// is missing. Only tracked repos: the source repo ignores their checkouts, so
// a pull cannot bring them, while a plain skill's folder is committed and a
// missing one was removed on purpose.
func missingTrackedRepos(sourceDir string, store *install.MetadataStore) []install.SkillEntryDTO {
	repos := map[string]bool{}
	for _, key := range store.TrackedDeclarations() {
		repos[filepath.ToSlash(install.KeyToRelPath(key, store.Get(key)))] = true
	}
	var missing []install.SkillEntryDTO
	for _, entry := range install.MetadataSkillEntries(store) {
		if _, name := entry.EffectiveParts(); !repos[entry.FullName()] || strings.TrimSpace(name) == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(sourceDir, filepath.FromSlash(entry.FullName()))); err != nil {
			missing = append(missing, entry)
		}
	}
	return missing
}

// PreviewTrackedRestore names the tracked repos a pull would restore, writing
// nothing. legacy reports a registry.yaml the real pull migrates first, so its
// records cannot be listed yet.
func PreviewTrackedRestore(cfg *Config) (names []string, legacy bool, err error) {
	if !ScopeHoldsSkills(cfg.GitRoot) {
		return nil, false, nil
	}
	sourceDir := cfg.EffectiveSkillsSource()
	store, legacy, err := install.ReadMetadata(sourceDir)
	if err != nil {
		return nil, false, fmt.Errorf("failed to load metadata: %w", err)
	}
	for _, entry := range missingTrackedRepos(sourceDir, store) {
		names = append(names, entry.FullName())
	}
	return names, legacy, nil
}

// RestoreTrackedRepos clones the tracked repos whose checkout is missing. It
// writes no committed file, so the source repo stays clean: recorded hashes
// stay as recorded (an audit reports a mismatch, as after another machine's
// update), and a repo that fails keeps its record for the next pull.
func RestoreTrackedRepos(cfg *Config, ctx install.InstallContext, opts install.InstallOptions) (install.ConfigInstallResult, error) {
	if !ScopeHoldsSkills(cfg.GitRoot) {
		return install.ConfigInstallResult{}, nil
	}
	sourceDir := cfg.EffectiveSkillsSource()
	store, err := install.LoadMetadataWithMigration(sourceDir, "")
	if err != nil {
		return install.ConfigInstallResult{}, fmt.Errorf("failed to load metadata: %w", err)
	}
	missing := missingTrackedRepos(sourceDir, store)
	if len(missing) == 0 {
		return install.ConfigInstallResult{}, nil
	}
	return install.InstallFromConfig(entriesContext{ctx, missing}, opts)
}
