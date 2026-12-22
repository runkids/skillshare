package trackedsetup

import (
	"fmt"
	"path/filepath"
	"slices"

	"skillshare/internal/config"
	"skillshare/internal/hooks"
)

// Apply saves a plan whose revision the caller has already accepted.
func (p *Plan) Apply(cfg *config.Config, root string) error {
	reviewed := p.configRevision
	if err := p.captureConfig(); err != nil {
		return err
	}
	if reviewed != p.configRevision {
		return fmt.Errorf("configuration changed during setup review; preview again")
	}
	if len(p.Parts) == 0 {
		return Detach(cfg, p.Repo)
	}
	if err := hooks.PublishTrackedSnapshot(root, p.Snapshot, p.digest); err != nil {
		return err
	}
	cfg.Hooks = p.section
	if cfg.TrackedSetups == nil {
		cfg.TrackedSetups = make(map[string]config.TrackedSetup)
	}
	cfg.TrackedSetups[p.Repo] = config.TrackedSetup{Parts: p.Parts, Digest: p.digest}
	return cfg.Save()
}

// Detach removes generated hook declarations.
// Leave snapshots available until native hook sync processes the removal.
func Detach(cfg *config.Config, repo string) error {
	repo = filepath.ToSlash(repo)
	if _, ok := cfg.TrackedSetups[repo]; !ok {
		return nil
	}
	if err := hooks.SetManagedEntry(&cfg.Hooks, config.SetupName(repo), nil); err != nil {
		return err
	}
	delete(cfg.TrackedSetups, repo)
	return cfg.Save()
}

// Pending never fetches or publishes code.
func Pending(cfg *config.Config, repo string) error {
	record, ok := cfg.TrackedSetups[repo]
	if !ok {
		return nil
	}
	if err := hooks.CheckTrackedSnapshot(config.StateDir(), repo, record.Digest); err != nil {
		return err
	}
	digest, err := hooks.TrackedDigest(filepath.Join(cfg.EffectiveSkillsSource(), repo))
	if err != nil {
		return err
	}
	if digest != record.Digest {
		return fmt.Errorf("%s: checkout changed; hooks stay on the reviewed snapshot. Repeat install --track --with-setup to review", repo)
	}
	return nil
}

// Warnings returns a deterministic, read-only view for CLI and API consumers.
func Warnings(cfg *config.Config) []string {
	var messages []string
	for repo := range cfg.TrackedSetups {
		if err := Pending(cfg, repo); err != nil {
			messages = append(messages, err.Error())
		}
	}
	slices.Sort(messages)
	return messages
}
