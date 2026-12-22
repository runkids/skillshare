package trackedsetup

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"skillshare/internal/config"
	"skillshare/internal/hooks"
)

func definitions(cfg *config.Config, repo string) (string, error) {
	name := config.SetupName(repo)
	var section struct {
		Entries map[string]any `yaml:"entries"`
	}
	if cfg.Hooks.Kind != 0 {
		if err := cfg.Hooks.Decode(&section); err != nil {
			return "", err
		}
	}
	entry, ok := section.Entries[name]
	if !ok {
		return "", nil
	}
	return fingerprint(entry), nil
}

// CheckOwner refuses to replace or detach locally modified definitions.
func CheckOwner(cfg *config.Config, repo string) error {
	digest, err := definitions(cfg, repo)
	if err != nil {
		return err
	}
	if digest != cfg.TrackedSetups[repo].Definitions {
		return fmt.Errorf("setup for %s conflicts with local changes; leaving existing definitions intact", repo)
	}
	return nil
}

func (p *Plan) Apply(cfg *config.Config, root, revision string) error {
	if revision != p.Revision || revision == "" {
		return fmt.Errorf("setup revision differs from preview; review again")
	}
	if err := CheckOwner(cfg, p.Repo); err != nil {
		return err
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
	digest, err := definitions(cfg, p.Repo)
	if err != nil {
		return err
	}
	if cfg.TrackedSetups == nil {
		cfg.TrackedSetups = make(map[string]config.TrackedSetup)
	}
	cfg.TrackedSetups[p.Repo] = config.TrackedSetup{Parts: p.Parts, Digest: p.digest, Definitions: digest}
	return cfg.Save()
}

// Detach removes only unchanged declarations.
// Leave snapshots available until native hook sync processes the removal.
func Detach(cfg *config.Config, removed map[string]bool) error {
	changed := false
	for key := range removed {
		repo := filepath.ToSlash(key)
		if _, ok := cfg.TrackedSetups[repo]; !ok {
			continue
		}
		if err := CheckOwner(cfg, repo); err != nil {
			return err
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
	if err := CheckOwner(cfg, repo); err != nil {
		return err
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
