package config

import "skillshare/internal/install"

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
	return install.InstallFromConfig(entriesContext{ctx, missing}, opts)
}
