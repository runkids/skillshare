package config

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"skillshare/internal/install"
)

// ScopeHoldsSkills reports whether a git scope includes the skills store.
func ScopeHoldsSkills(scope string) bool { return scope == "" || scope == "skills" || scope == "root" }

type entriesContext struct {
	install.InstallContext
	sourceDir string
	entries   []install.SkillEntryDTO
}

func (c entriesContext) SourcePath() string                    { return c.sourceDir }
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
	tracked := entriesContext{sourceDir: sourceDir}
	for _, entry := range install.MetadataSkillEntries(store) {
		if repos[entry.FullName()] {
			tracked.entries = append(tracked.entries, entry)
		}
	}
	return install.MissingFromConfig(tracked)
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
	// Records are the missing tracked repos it tried to install.
	Records []install.SkillEntryDTO
	// Moved names the installed repos whose content differs from their
	// recorded hashes: upstream moved on after the record was made, and an
	// audit reports the difference until an update records it.
	Moved []string
	// Legacy is a registry.yaml not yet migrated, so nothing was restored.
	Legacy bool
}

// InstallCommand is the command that installs the tracked repo named name
// despite the audit, built from its record; empty when it was not attempted.
func (r TrackedRestore) InstallCommand(name string) string {
	for _, e := range r.Records {
		if e.FullName() == name {
			return e.TrackedInstallCommand()
		}
	}
	return ""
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
	res.Records = missing
	res.ConfigInstallResult, err = install.InstallFromConfig(entriesContext{InstallContext: ctx, sourceDir: ctx.SourcePath(), entries: missing}, opts)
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
	res.Moved = movedSinceRecorded(sourceDir, store, res.Repos, opts)
	return res, err
}

// movedSinceRecorded lists the repos whose checkout no longer matches the
// hashes recorded for it. Refreshing them would write the committed metadata.
func movedSinceRecorded(sourceDir string, store *install.MetadataStore, repos []string, opts install.InstallOptions) []string {
	installed := map[string]bool{}
	for _, name := range repos {
		installed[name] = true
	}
	var moved []string
	for _, key := range store.TrackedDeclarations() {
		entry := store.Get(key)
		rel := filepath.ToSlash(install.KeyToRelPath(key, entry))
		if !installed[rel] || len(entry.FileHashes) == 0 {
			continue
		}
		if hashes, err := install.ComputeFileHashes(filepath.Join(sourceDir, filepath.FromSlash(rel)), opts.SourceFollow); err == nil && !maps.Equal(hashes, entry.FileHashes) {
			moved = append(moved, rel)
		}
	}
	slices.Sort(moved)
	return moved
}

func wrapMetadataErr(err error) error {
	if err != nil {
		return fmt.Errorf("failed to load metadata: %w", err)
	}
	return nil
}
