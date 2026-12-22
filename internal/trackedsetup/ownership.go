package trackedsetup

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"skillshare/internal/config"
	"skillshare/internal/hooks"
)

func (p *Plan) Apply(cfg *config.Config, root, revision string) error {
	if revision != p.Revision || revision == "" {
		return fmt.Errorf("setup revision differs from preview; review again")
	}
	reviewed := p.configRevision
	if err := p.captureConfig(); err != nil {
		return err
	}
	if reviewed != p.configRevision {
		return fmt.Errorf("configuration changed during setup review; preview again")
	}
	if len(p.Parts) == 0 {
		return Detach(cfg, map[string]bool{p.Repo: true})
	}
	name := config.SetupName(p.Repo)
	if len(p.Hooks.Bindings) > 0 {
		if err := hooks.SetManagedEntry(&cfg.Hooks, name, &p.Hooks); err != nil {
			return err
		}
		if err := hooks.ValidateSection(&cfg.Hooks, config.ConfigPath(), false, cfg.AgentConfigDirTargetAgents()); err != nil {
			return err
		}
		if err := hooks.PublishTrackedSnapshot(root, p.Snapshot, p.digest); err != nil {
			return err
		}
	} else if err := hooks.SetManagedEntry(&cfg.Hooks, name, nil); err != nil {
		return err
	}
	if cfg.TrackedSetups == nil {
		cfg.TrackedSetups = make(map[string]config.TrackedSetup)
	}
	cfg.TrackedSetups[p.Repo] = config.TrackedSetup{Parts: p.Parts, Digest: p.digest}
	return cfg.Save()
}

// Detach removes generated hook declarations.
// Leave snapshots available until native hook sync processes the removal.
func Detach(cfg *config.Config, removed map[string]bool) error {
	changed := false
	for key := range removed {
		repo := filepath.ToSlash(key)
		if _, ok := cfg.TrackedSetups[repo]; !ok {
			continue
		}
		name := config.SetupName(repo)
		if err := hooks.SetManagedEntry(&cfg.Hooks, name, nil); err != nil {
			return err
		}
		delete(cfg.TrackedSetups, repo)
		changed = true
	}
	if !changed {
		return nil
	}
	return cfg.Save()
}

// Pending never fetches or publishes code.
func Pending(cfg *config.Config, repo string) error {
	record, ok := cfg.TrackedSetups[repo]
	if !ok {
		return nil
	}
	if !filepath.IsLocal(repo) {
		return fmt.Errorf("invalid setup path %q", repo)
	}
	checkout := filepath.Join(cfg.EffectiveSkillsSource(), repo)
	if _, err := os.Stat(checkout); err != nil {
		return fmt.Errorf("%s: cannot access tracked checkout. Restore it or reinstall with --track --with-setup: %w", repo, err)
	}
	if err := hooks.CheckTrackedSnapshot(config.StateDir(), repo, record.Digest); err != nil {
		return err
	}
	digest, err := hooks.TrackedDigest(checkout)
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
