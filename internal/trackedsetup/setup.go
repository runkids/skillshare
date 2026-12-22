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
)

// Plan contains only reviewed destinations and native declarations. Its
// revision binds the complete file tree, target selection and output paths.
type Plan struct {
	Repo           string      `json:"repo"`
	Removed        []string    `json:"removed,omitempty"`
	Parts          []string    `json:"parts"`
	Snapshot       string      `json:"snapshot,omitempty"`
	Hooks          hooks.Entry `json:"hooks"`
	Revision       string      `json:"revision"`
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
		if host != "claude" && host != "codex" {
			continue
		}
		_, ok := config.TargetFileRoot(target, tc, false, "")
		if !ok {
			continue
		}
		part := "hooks@" + target
		if _, e := os.Stat(filepath.Join(root, "hooks", "hooks.json")); selectPart(part) && e == nil {
			p.Snapshot = filepath.Join(config.StateDir(), "tracked-hooks", p.digest)
			if !filepath.IsAbs(p.Snapshot) {
				return nil, fmt.Errorf("setup requires an absolute state path")
			}
			b, err := readHooks(root, p.Snapshot)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", part, err)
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
