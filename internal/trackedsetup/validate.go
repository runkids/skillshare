package trackedsetup

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"skillshare/internal/config"
	"skillshare/internal/hooks"
	"skillshare/internal/install"
)

// CheckPlugin refuses the same repository installed by Skillshare's native
// plugin manager: it can already publish both agents and hooks.
func CheckPlugin(cfg *config.Config, source string) error {
	if cfg.Plugins.Kind == 0 {
		return nil
	}
	var plugins struct {
		Packages map[string]struct {
			Source string `yaml:"source"`
		} `yaml:"packages"`
	}
	if err := cfg.Plugins.Decode(&plugins); err != nil {
		return err
	}
	for name, p := range plugins.Packages {
		url := p.Source
		if parsed, err := install.ParseSource(p.Source); err == nil && parsed.CloneURL != "" {
			url = parsed.CloneURL
		}
		if source != "" && install.CloneURLKey(source) == install.CloneURLKey(url) {
			return fmt.Errorf("native plugin %q already manages this source", name)
		}
	}
	return nil
}

func (p *Plan) captureConfig() error {
	data, err := os.ReadFile(config.ConfigPath())
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	p.configRevision = fingerprint(data)
	return nil
}

func (p *Plan) validate(cfg *config.Config) error {
	if len(p.Hooks.Bindings) == 0 {
		return nil
	}
	// Check the actual native schema during preview, without changing cfg.
	var section yaml.Node
	if cfg.Hooks.Kind != 0 {
		data, err := yaml.Marshal(&cfg.Hooks)
		if err != nil {
			return err
		}
		if err := yaml.Unmarshal(data, &section); err != nil {
			return err
		}
		section = *section.Content[0]
	}
	if err := hooks.SetManagedEntry(&section, config.SetupName(p.Repo), &p.Hooks); err != nil {
		return err
	}
	return hooks.ValidateSection(&section, config.ConfigPath(), false, cfg.AgentConfigDirTargetAgents())
}

// Use the same state directory resolution as config.StateDir on each POSIX
// host. Only the hex digest and the validated script name come from the plan.
func snapshotCommand(snapshot, script string) string {
	return `node "${XDG_STATE_HOME:-$HOME/.local/state}/skillshare/tracked-hooks/` + filepath.Base(snapshot) + `/hooks/` + script + `"`
}
