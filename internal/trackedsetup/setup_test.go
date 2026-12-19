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
	for path, body := range map[string]string{"SKILL.md": "# Demo", "agents/claude/a.md": "a", "agents/codex/b.toml": "b", "agents/codex/not.md": "ignore", "hooks/hooks.json": strings.ReplaceAll(manifest, "@@", "${CLAUDE_PLUGIN_ROOT}"), "hooks/check.js": "old", "lib/helper": "one"} {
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
	if len(p.Agents) != 2 {
		t.Fatalf("unexpected size: %v", p.Agents)
	}
	if len(p.Hooks.Bindings) != 2 {
		t.Fatalf("unexpected size: %v", p.Hooks.Bindings)
	}
	if _, err := os.Stat(p.Snapshot); !os.IsNotExist(err) {
		t.Fatal("unexpected snapshot")
	}
	if p.Apply(cfg, root, "bad") == nil {
		t.Fatal("expected refusal")
	}
	if _, err := os.Stat(p.Snapshot); !os.IsNotExist(err) {
		t.Fatal("unexpected snapshot")
	}
	if err := p.Apply(cfg, root, p.Revision); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Extras) != 2 {
		t.Fatalf("unexpected size: %v", cfg.Extras)
	}
	if err := os.WriteFile(filepath.Join(root, "lib/helper"), []byte("two"), 0600); err != nil {
		t.Fatal(err)
	}
	next, err := Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if p.Revision == next.Revision {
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
	if next.Apply(cfg, root, p.Revision) == nil {
		t.Fatal("expected refusal")
	}
	if err := next.Apply(cfg, root, next.Revision); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Extras) != 2 {
		t.Fatalf("unexpected size: %v", cfg.Extras)
	}
}

func TestRejectUnsafeInput(t *testing.T) {
	cfg, root := fixture(t)
	file := filepath.Join(root, "hooks/hooks.json")
	if err := os.WriteFile(file, []byte(strings.ReplaceAll(manifest, "@@", "/tmp")), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := Discover(cfg, root, root, "*")
	if err == nil {
		t.Fatal("expected refusal")
	}
	p, err := Discover(cfg, root, root, "agents@claude")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Agents) != 1 {
		t.Fatalf("unexpected size: %v", p.Agents)
	}
	if len(p.Hooks.Bindings) != 0 {
		t.Fatal("unexpected hook")
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "outside")); err != nil {
		t.Fatal(err)
	}
	_, err = Discover(cfg, root, root, "*")
	if err == nil {
		t.Fatal("expected refusal")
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
	if err := plan.Apply(first, root, plan.Revision); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(config.ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), filepath.Dir(filepath.Dir(root))) {
		t.Fatal("machine-specific path in shared setup")
	}
	_, other := fixture(t)
	if err := os.WriteFile(config.ConfigPath(), data, 0600); err != nil {
		t.Fatal(err)
	}
	second, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if second.Extras[0].Source != filepath.Join(other, "agents", "claude") {
		t.Fatalf("wrong source %s", second.Extras[0].Source)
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
	if err := local.Apply(second, other, plan.Revision); err == nil {
		t.Fatal("review must be local")
	}
	if err := local.Apply(second, other, local.Revision); err != nil {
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
	if err := plan.Apply(cfg, root, plan.Revision); err == nil {
		t.Fatal("concurrent change overwritten")
	}
	plan, err = Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(cfg, root, plan.Revision); err != nil {
		t.Fatal(err)
	}
	cfg.Extras[0].Targets[0].Mode = "copy"
	if _, err := Discover(cfg, root, root, "*"); err == nil {
		t.Fatal("local definitions overwritten")
	}
	if err := Detach(cfg, map[string]bool{"_demo": true}); err == nil {
		t.Fatal("local definitions detached")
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
		if err := p.Apply(cfg, root, p.Revision); err != nil {
			t.Fatal(err)
		}
	}
	p := review("*")
	apply(p)
	dir := p.Agents[0].Targets[0].Path
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "a.md")
	if err := os.Symlink(filepath.Join(root, "agents/claude/a.md"), link); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, "agents/claude")); err != nil {
		t.Fatal(err)
	}
	next := review("*")
	if strings.Join(next.Removed, ",") != "agents@claude" || len(cfg.Extras) != 2 {
		t.Fatal("expected a read-only removal preview")
	}
	apply(next)
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatal("obsolete link retained")
	}
	apply(review("agents@codex"))
	if len(cfg.Extras) != 1 || strings.Join(cfg.TrackedSetups[p.Repo].Parts, ",") != "agents@codex" {
		t.Fatal("selection not replaced")
	}
	if err := os.Rename(root, root+".old"); err != nil {
		t.Fatal(err)
	}
	if err := Pending(cfg, p.Repo); err == nil || !strings.Contains(err.Error(), "--track --with-setup") {
		t.Fatalf("missing recovery hint: %v", err)
	}
	if err := os.Rename(root+".old", root); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, "agents/codex")); err != nil {
		t.Fatal(err)
	}
	apply(review("*"))
	if len(cfg.TrackedSetups) != 0 || len(cfg.Extras) != 0 {
		t.Fatal("empty setup retained")
	}
}
