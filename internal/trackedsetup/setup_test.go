//go:build !windows

package trackedsetup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/hooks"
)

const manifest = `{"hooks":{"PreToolUse":[{"matcher":"^Bash$","hooks":[{"type":"command","command":"node \"@@/hooks/check.js\"","timeout":60,"statusMessage":"Check changes"}]}]}}`

func fixture(t *testing.T) (*config.Config, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config.yaml"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	root := filepath.Join(home, "skills", "_demo")
	for path, body := range map[string]string{"SKILL.md": "# Demo", "hooks/hooks.json": strings.ReplaceAll(manifest, "@@", "${CLAUDE_PLUGIN_ROOT}"), "hooks/check.js": "old", "lib/helper": "one"} {
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &config.Config{Source: filepath.Dir(root), Targets: map[string]config.TargetConfig{"claude": {}, "codex": {}}}
	return cfg, root
}

func TestReview(t *testing.T) {
	cfg, root := fixture(t)
	p, err := Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Hooks.Bindings) != 2 {
		t.Fatalf("unexpected size: %v", p.Hooks.Bindings)
	}
	if _, err := os.Stat(p.Snapshot); !os.IsNotExist(err) {
		t.Fatal("unexpected snapshot")
	}
	if err := p.Apply(cfg, root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "lib/helper"), []byte("two"), 0600); err != nil {
		t.Fatal(err)
	}
	next, err := Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if p.Snapshot == next.Snapshot {
		t.Fatal("dependency change missed")
	}
	if _, err := os.Stat(filepath.Join(p.Snapshot, "hooks/check.js")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(p.Snapshot, "lib/helper"))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "one" {
		t.Fatal("snapshot changed")
	}
	if err := next.Apply(cfg, root); err != nil {
		t.Fatal(err)
	}
}

func TestRejectUnsafeInput(t *testing.T) {
	cfg, root := fixture(t)
	file := filepath.Join(root, "hooks/hooks.json")
	valid := strings.ReplaceAll(manifest, "@@", "${PLUGIN_ROOT}")
	for _, tc := range []struct {
		body, selection string
		reject          bool
	}{
		{strings.ReplaceAll(manifest, "@@", "/tmp"), "*", true},
		{strings.Replace(valid, "60", "0", 1), "*", true},
		{`{"hooks":{}}`, "*", true},
		{valid, "hooks@cluade", true},
		{strings.Replace(valid, "{", `{"description":"Checks",`, 1), "*", false},
		{strings.Replace(valid, "^Bash$", "*", 1), "*", false},
		{strings.Replace(valid, "PreToolUse", "SessionStart", 1), "*", false},
	} {
		if err := os.WriteFile(file, []byte(tc.body), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := Discover(cfg, root, root, tc.selection)
		if (err != nil) != tc.reject {
			t.Errorf("Discover(%q, %s): reject=%t, got %v", tc.selection, tc.body, tc.reject, err)
		} else if err != nil && tc.selection != "*" && !strings.Contains(err.Error(), tc.selection) {
			t.Errorf("missing part name: %v", err)
		}
	}
	if err := os.WriteFile(file, []byte(valid), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("lib/helper", filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := Discover(cfg, root, root, "*"); err == nil {
		t.Fatal("accepted a link")
	}
}

func TestSharedConfigLocalSnapshots(t *testing.T) {
	first, root := fixture(t)
	// Load the path as the CLI does when sharing a home-relative config.
	first.PreserveTildeOnSave = true
	plan, err := Discover(first, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(first, root); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(config.ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), filepath.Dir(filepath.Dir(root))) {
		t.Fatal("machine-specific path in shared setup")
	}
	if !strings.Contains(string(data), "$HOME/state/skillshare/") {
		t.Fatal("saved hook does not use the home-relative state directory")
	}
	_, other := fixture(t)
	if err := os.WriteFile(config.ConfigPath(), data, 0600); err != nil {
		t.Fatal(err)
	}
	second, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := Pending(second, "_demo"); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("expected local approval: %v", err)
	}
	service := hooks.Service{ConfigPath: config.ConfigPath(), StateDir: config.StateDir()}
	if _, err := service.Preview(); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("unreviewed hook published: %v", err)
	}
	local, err := Discover(second, other, other, "*")
	if err != nil {
		t.Fatal(err)
	}
	if err := local.Apply(second, other); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Preview(); err != nil {
		t.Fatalf("reviewed hook unavailable: %v", err)
	}
	if err := Pending(second, "_demo"); err != nil {
		t.Fatal(err)
	}
}

func TestLocalEditsAndConflicts(t *testing.T) {
	cfg, root := fixture(t)
	plan, err := Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config.ConfigPath(), []byte("mode: copy\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(cfg, root); err == nil {
		t.Fatal("concurrent change overwritten")
	}
	oldRevision := plan.Revision
	plan, err = Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Revision == oldRevision {
		t.Fatal("configuration change missed")
	}
	if err := plan.Apply(cfg, root); err != nil {
		t.Fatal(err)
	}
}

func TestPluginOverlap(t *testing.T) {
	cfg, _ := fixture(t)
	if err := cfg.Plugins.Encode(map[string]any{"packages": map[string]any{"editor": map[string]string{"source": "owner/editor"}}}); err != nil {
		t.Fatal(err)
	}
	if err := CheckPlugin(cfg, "https://github.com/owner/editor.git"); err == nil {
		t.Fatal("duplicate plugin accepted")
	}
}

func TestReviewRemovedParts(t *testing.T) {
	cfg, root := fixture(t)
	review := func(selection string) *Plan {
		t.Helper()
		p, err := Discover(cfg, root, root, selection)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	apply := func(p *Plan) {
		t.Helper()
		if err := p.Apply(cfg, root); err != nil {
			t.Fatal(err)
		}
	}
	p := review("*")
	apply(p)
	next := review("hooks@codex")
	if strings.Join(next.Removed, ",") != "hooks@claude" || len(cfg.TrackedSetups[p.Repo].Parts) != 2 {
		t.Fatal("expected a read-only removal preview")
	}
	apply(next)
	if strings.Join(cfg.TrackedSetups[p.Repo].Parts, ",") != "hooks@codex" {
		t.Fatal("selection not replaced")
	}
	if err := os.RemoveAll(filepath.Join(root, "hooks")); err != nil {
		t.Fatal(err)
	}
	apply(review("*"))
	if len(cfg.TrackedSetups) != 0 {
		t.Fatal("empty setup retained")
	}
}

func TestReviewEditedHook(t *testing.T) {
	cfg, root := fixture(t)
	p, err := Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if err = p.Apply(cfg, root); err != nil {
		t.Fatal(err)
	}
	if err = hooks.SetManagedEntry(&cfg.Hooks, config.SetupName(p.Repo), nil); err != nil {
		t.Fatal(err)
	}
	if _, err = Discover(cfg, root, root, "*"); err != nil {
		t.Error(err)
	}
	if err = Detach(cfg, p.Repo); err != nil {
		t.Error(err)
	}
}
