package main

import (
	"skillshare/internal/config"
	"skillshare/internal/install"
)

// Compile-time interface satisfaction checks.
var (
	_ install.InstallContext = (*globalInstallContext)(nil)
	_ install.InstallContext = (*projectInstallContext)(nil)
)

// ---------------------------------------------------------------------------
// globalInstallContext
// ---------------------------------------------------------------------------

// globalInstallContext implements install.InstallContext for global mode.
type globalInstallContext struct {
	cfg   *config.Config
	store *install.MetadataStore
}

func (g *globalInstallContext) SourcePath() string { return g.cfg.EffectiveSkillsSource() }
func (g *globalInstallContext) ConfigSkills() []install.SkillEntryDTO {
	return install.MetadataSkillEntries(g.store)
}
func (g *globalInstallContext) Reconcile(leftOut []string) error {
	// g.store predates the install; saving it would undo the new records.
	store, err := install.LoadMetadataWithMigration(g.SourcePath(), "")
	if err != nil {
		return err
	}
	g.store = store
	return config.ReconcileGlobalInstall(g.cfg, store, leftOut)
}
func (g *globalInstallContext) PostInstallSkills([]string) error { return nil }
func (g *globalInstallContext) Mode() string                     { return "global" }
func (g *globalInstallContext) GitLabHosts() []string            { return g.cfg.EffectiveGitLabHosts() }
func (g *globalInstallContext) AzureHosts() []string             { return g.cfg.EffectiveAzureHosts() }
func (g *globalInstallContext) CNBHosts() []string               { return g.cfg.EffectiveCNBHosts() }
func (g *globalInstallContext) GiteaHosts() []string             { return g.cfg.EffectiveGiteaHosts() }

// ---------------------------------------------------------------------------
// projectInstallContext
// ---------------------------------------------------------------------------

// projectInstallContext implements install.InstallContext for project mode.
type projectInstallContext struct {
	runtime *projectRuntime
}

func (p *projectInstallContext) SourcePath() string { return p.runtime.sourcePath }
func (p *projectInstallContext) ConfigSkills() []install.SkillEntryDTO {
	return config.ProjectSkillEntries(p.runtime.config.Skills)
}
func (p *projectInstallContext) Reconcile(leftOut []string) error {
	rt := p.runtime
	reloadProjectSkillsStore(rt)
	return config.ReconcileProjectFromConfig(rt.root, rt.config, rt.skillsStore, rt.sourcePath, leftOut)
}
func (p *projectInstallContext) PostInstallSkills(names []string) error {
	gitDir, prefix := config.ProjectGitignoreTarget(p.runtime.root, p.runtime.sourcePath)
	return config.IgnoreProjectSkills(gitDir, prefix, names)
}
func (p *projectInstallContext) Mode() string { return "project" }
func (p *projectInstallContext) GitLabHosts() []string {
	return p.runtime.config.EffectiveGitLabHosts()
}
func (p *projectInstallContext) AzureHosts() []string {
	return p.runtime.config.EffectiveAzureHosts()
}
func (p *projectInstallContext) CNBHosts() []string {
	return p.runtime.config.EffectiveCNBHosts()
}
func (p *projectInstallContext) GiteaHosts() []string {
	return p.runtime.config.EffectiveGiteaHosts()
}
