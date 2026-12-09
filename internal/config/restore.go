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
// nothing. legacy reports a registry.yaml not yet migrated: a pull never
// migrates it, so it restores nothing until a command that migrates has run.
func PreviewTrackedRestore(cfg *Config) (names []string, legacy bool, err error) {
	if !ScopeHoldsSkills(cfg.GitRoot) {
		return nil, false, nil
	}
	sourceDir := cfg.EffectiveSkillsSource()
	store, legacy, err := install.ReadMetadata(sourceDir)
	if err != nil || legacy {
		return nil, legacy, wrapMetadataErr(err)
	}
	for _, entry := range missingTrackedRepos(sourceDir, store) {
		names = append(names, entry.FullName())
	}
	return names, false, nil
}

// TrackedRestore is the outcome of RestoreTrackedRepos.
type TrackedRestore struct {
	install.ConfigInstallResult
	// Repos names the tracked repos installed; InstalledSkills names the
	// skills found inside them.
	Repos []string
	// Legacy is a registry.yaml not yet migrated, so nothing was restored.
	Legacy bool
}

// RestoreTrackedRepos clones the tracked repos whose checkout is missing. It
// writes no committed file, so the source repo stays clean: it never migrates
// a legacy registry, recorded hashes stay as recorded (an audit reports a
// mismatch, as after another machine's update), and a repo that fails keeps
// its record for the next pull.
func RestoreTrackedRepos(cfg *Config, ctx install.InstallContext, opts install.InstallOptions) (TrackedRestore, error) {
	var res TrackedRestore
	if !ScopeHoldsSkills(cfg.GitRoot) {
		return res, nil
	}
	sourceDir := cfg.EffectiveSkillsSource()
	store, legacy, err := install.ReadMetadata(sourceDir)
	if err != nil || legacy {
		res.Legacy = legacy
		return res, wrapMetadataErr(err)
	}
	missing := missingTrackedRepos(sourceDir, store)
	if len(missing) == 0 {
		return res, nil
	}
	res.ConfigInstallResult, err = install.InstallFromConfig(entriesContext{ctx, missing}, opts)
	done := map[string]bool{}
	for _, names := range [][]string{res.FailedSkills, res.SkippedSkills} {
		for _, name := range names {
			done[name] = true
		}
	}
	for _, entry := range missing {
		if name := entry.FullName(); !done[name] {
			res.Repos = append(res.Repos, name)
		}
	}
	return res, err
}

func wrapMetadataErr(err error) error {
	if err != nil {
		return fmt.Errorf("failed to load metadata: %w", err)
	}
	return nil
}
