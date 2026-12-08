package config

import (
	"path/filepath"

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

// MissingGlobalSkills previews missing records after adopting moved skills in memory.
func MissingGlobalSkills(cfg *Config, ctx install.InstallContext, store *install.MetadataStore) ([]install.SkillEntryDTO, error) {
	if err := reconcileGlobalSkills(cfg, store, false, false); err != nil {
		return nil, err
	}
	return install.MissingFromConfig(entriesContext{ctx, install.MetadataSkillEntries(store)}), nil
}

// RestoreGlobalSkills installs missing records without pruning failures.
func RestoreGlobalSkills(cfg *Config, ctx install.InstallContext, store *install.MetadataStore, opts install.InstallOptions) (install.ConfigInstallResult, error) {
	if err := AdoptMovedGlobalSkills(cfg, store); err != nil {
		return install.ConfigInstallResult{}, err
	}
	missing := install.MissingFromConfig(entriesContext{ctx, install.MetadataSkillEntries(store)})
	if len(missing) == 0 {
		return install.ConfigInstallResult{}, nil
	}
	return installRestoredSkills(ctx, store, missing, opts)
}

// installRestoredSkills refreshes only successful tracked restores. Plain
// installs write their own metadata, so reload before touching the store.
func installRestoredSkills(ctx install.InstallContext, store *install.MetadataStore, missing []install.SkillEntryDTO, opts install.InstallOptions) (install.ConfigInstallResult, error) {
	result, err := install.InstallFromConfig(entriesContext{ctx, missing}, opts)
	if err != nil || opts.DryRun || result.InstalledRepos == 0 {
		return result, err
	}
	loaded, err := install.LoadMetadata(ctx.SourcePath())
	if err != nil {
		return result, err
	}
	excluded := make(map[string]bool)
	for _, name := range result.FailedSkills {
		excluded[name] = true
	}
	for _, name := range result.SkippedSkills {
		excluded[name] = true
	}
	changed := false
	for _, entry := range missing {
		name := entry.FullName()
		if !entry.Tracked || excluded[name] {
			continue
		}
		if updated, hashErr := loaded.RefreshTrackedRootSkillHashes(name, filepath.Join(ctx.SourcePath(), filepath.FromSlash(name)), opts.SourceFollow); hashErr == nil && updated {
			changed = true
		}
	}
	if changed {
		if err := loaded.Save(ctx.SourcePath()); err != nil {
			return result, err
		}
	}
	*store = *loaded
	return result, nil
}
