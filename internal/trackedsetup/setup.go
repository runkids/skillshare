package trackedsetup

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/hooks"
	ssync "skillshare/internal/sync"
)

// Plan contains only reviewed destinations and native declarations. Its
// revision binds the complete file tree, target selection and output paths.
type Plan struct {
	Repo           string               `json:"repo"`
	Removed        []string             `json:"removed,omitempty"`
	Parts          []string             `json:"parts"`
	Agents         []config.ExtraConfig `json:"agents,omitempty"`
	Files          []string             `json:"files,omitempty"`
	Snapshot       string               `json:"snapshot,omitempty"`
	Hooks          hooks.Entry          `json:"hooks"`
	Revision       string               `json:"revision"`
	digest         string
	configRevision string
}

func fingerprint(v any) string {
	data, _ := json.Marshal(v)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

// Discover can inspect a temporary clone without using that temporary path
// in the plan. A repeat install follows only previously selected components.
func Discover(cfg *config.Config, root, dest, selection string) (*Plan, error) {
	rel, err := filepath.Rel(cfg.EffectiveSkillsSource(), dest)
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return nil, fmt.Errorf("invalid tracked setup destination")
	}
	p := &Plan{Repo: filepath.ToSlash(rel)}
	if err := CheckOwner(cfg, p.Repo); err != nil {
		return nil, err
	}
	if err := p.captureConfig(); err != nil {
		return nil, err
	}
	p.digest, err = hooks.TrackedDigest(root)
	if err != nil {
		return nil, err
	}
	previous, exists := cfg.TrackedSetups[p.Repo]
	repeat := exists && selection == "*"
	if repeat {
		selection = strings.Join(previous.Parts, ",")
	}
	wanted := strings.Split(selection, ",")
	selectPart := func(part string) bool { return selection == "*" || slices.Contains(wanted, part) }
	for _, target := range slices.Sorted(maps.Keys(cfg.Targets)) {
		tc := cfg.Targets[target]
		host := tc.Agent
		if host == "" {
			host = target
		}
		if host != "claude" && host != "codex" && host != "opencode" {
			continue
		}
		dir, ok := config.TargetFileRoot(target, tc, false, "")
		if !ok {
			continue
		}
		part := "agents@" + target
		sub := filepath.Join("agents", host)
		path := filepath.Join(root, sub)
		if st, e := os.Stat(path); selectPart(part) && e == nil && st.IsDir() {
			ext := ".md"
			if host == "codex" {
				ext = ".toml"
			}
			to := tc.AgentsConfig().Path
			if to == "" {
				to = filepath.Join(dir, "agents")
			}
			if !filepath.IsAbs(to) {
				return nil, fmt.Errorf("no absolute agent destination for %s", target)
			}
			if err := ssync.CheckAgentDirectory(to); err != nil {
				return nil, fmt.Errorf("%s: %w", part, err)
			}
			files, err := os.ReadDir(path)
			if err != nil {
				return nil, err
			}
			var agentNames []string
			for _, f := range files {
				if !f.IsDir() && strings.HasSuffix(f.Name(), ext) {
					file := filepath.Join(to, f.Name())
					if slices.Contains(p.Files, file) {
						return nil, fmt.Errorf("multiple setup targets write %s", file)
					}
					if _, err := os.Lstat(file); err == nil {
						link, err := os.Readlink(file)
						if err != nil {
							return nil, fmt.Errorf("existing agent file %s; move it before enabling setup", file)
						}
						if !filepath.IsAbs(link) {
							link = filepath.Join(to, link)
						}
						if filepath.Clean(link) != filepath.Join(dest, sub, f.Name()) || !exists {
							return nil, fmt.Errorf("existing agent link %s is not owned by this setup", file)
						}
					} else if !os.IsNotExist(err) {
						return nil, err
					}
					p.Files = append(p.Files, file)
					agentNames = append(agentNames, f.Name())
				}
			}
			if err := checkDeclaredAgentOwnership(cfg, p.Repo, to, agentNames); err != nil {
				return nil, err
			}
			p.Agents = append(p.Agents, config.ExtraConfig{
				Name:   config.SetupName(p.Repo) + "-" + target,
				Source: filepath.Join(dest, sub),
				Targets: []config.ExtraTargetConfig{{
					Path: to, Mode: "merge", Include: []string{"/*" + ext}, Exclude: []string{"*/"},
				}},
			})
			p.Parts = append(p.Parts, part)
		}
		part = "hooks@" + target
		if _, e := os.Stat(filepath.Join(root, "hooks", "hooks.json")); selectPart(part) && host != "opencode" && e == nil {
			p.Snapshot = filepath.Join(config.StateDir(), "tracked-hooks", p.digest)
			if !filepath.IsAbs(p.Snapshot) {
				return nil, fmt.Errorf("setup requires an absolute state path")
			}
			b, err := readHooks(root, p.Snapshot)
			if err != nil {
				return nil, fmt.Errorf("%s: %w (select agents only with --with-setup=agents@%s)", part, err, target)
			}
			if p.Hooks.Bindings == nil {
				p.Hooks = hooks.Entry{Description: "Reviewed hooks for " + p.Repo, Bindings: map[string]hooks.Binding{}}
			}
			p.Hooks.Bindings[target] = b
			p.Parts = append(p.Parts, part)
		}
	}
	if len(p.Parts) == 0 && !repeat {
		return nil, fmt.Errorf("no supported setup for configured targets")
	}
	if selection != "*" && !repeat {
		for _, part := range wanted {
			if !slices.Contains(p.Parts, part) {
				return nil, fmt.Errorf("setup part %q unavailable", part)
			}
		}
	}
	for _, part := range previous.Parts {
		if !slices.Contains(p.Parts, part) {
			p.Removed = append(p.Removed, part)
		}
	}
	if err := p.validate(cfg); err != nil {
		return nil, err
	}
	p.Revision = fingerprint([]any{p, p.digest})
	return p, nil
}
