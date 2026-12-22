package trackedsetup

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"skillshare/internal/config"
	"skillshare/internal/hooks"
	"skillshare/internal/install"
	"skillshare/internal/utils"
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
	if cfg.Hooks.Kind != 0 {
		data, err := yaml.Marshal(&cfg.Hooks)
		if err != nil {
			return err
		}
		if err := yaml.Unmarshal(data, &p.section); err != nil {
			return err
		}
		p.section = *p.section.Content[0]
	}
	if err := hooks.SetManagedEntry(&p.section, config.SetupName(p.Repo), &p.Hooks); err != nil {
		return err
	}
	return hooks.ValidateSection(&p.section, config.ConfigPath(), false, cfg.AgentConfigDirTargetAgents())
}

// Hosts may not inherit XDG_STATE_HOME, so the command names the directory the
// snapshot was written to instead of resolving it again when the hook runs.
func snapshotCommand(snapshot, script string) string {
	return "node " + shellPath(filepath.Join(snapshot, "hooks", script))
}

var doubleQuoted = strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`, "`", "\\`")

// shellPath quotes path for a POSIX shell. A path under the home directory is
// written from $HOME, so a shared config names no machine's home.
func shellPath(path string) string {
	if rest, ok := strings.CutPrefix(utils.FoldHomePath(path), "~/"); ok {
		return `"$HOME/` + doubleQuoted.Replace(rest) + `"`
	}
	return `"` + doubleQuoted.Replace(path) + `"`
}
