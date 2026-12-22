//go:build !windows

package trackedsetup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestReviewChangedConfig(t *testing.T) {
	cfg, root := fixture(t)
	p, err := Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(config.ConfigPath(), []byte("targets:\n  codex:\n    config_dir: /new\n"), 0600); err != nil {
		t.Fatal(err)
	}
	next, err := Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if next.Revision == p.Revision {
		t.Fatal("accepted stale configuration")
	}
}

func TestReviewUnavailablePart(t *testing.T) {
	cfg, root := fixture(t)
	if _, err := Discover(cfg, root, root, "hooks@cluade"); err == nil || !strings.Contains(err.Error(), "hooks@cluade") {
		t.Fatalf("missing part name: %v", err)
	}
}

func TestReviewManifest(t *testing.T) {
	for name, body := range map[string]string{"description": strings.Replace(manifest, "{", `{"description":"Checks",`, 1), "wildcard": strings.Replace(manifest, "^Bash$", "*", 1), "event": strings.Replace(manifest, "PreToolUse", "SessionStart", 1)} {
		t.Run(name, func(t *testing.T) {
			cfg, root := fixture(t)
			if err := os.WriteFile(filepath.Join(root, "hooks/hooks.json"), []byte(strings.ReplaceAll(body, "@@", "${PLUGIN_ROOT}")), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := Discover(cfg, root, root, "*"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestApplyUsesValidatedSection(t *testing.T) {
	cfg, root := fixture(t)
	p, err := Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	p.Hooks.Bindings = nil
	if err = p.Apply(cfg, root); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(config.ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "check.js") {
		t.Fatal("lost validated hook")
	}
}
