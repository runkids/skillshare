package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestExtrasListTUI_SetModeRejectsSymlinkForFilteredTarget(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".skillshare"), 0755)
	os.WriteFile(filepath.Join(dir, ".skillshare", "config.yaml"), []byte(`extras:
  - name: docs
    targets:
      - path: .claude/docs
        include: [index.md]
`), 0644)
	m := extrasListTUIModel{projCfg: &config.ProjectConfig{}, cwd: dir}

	if _, err := m.doSetMode("docs", ".claude/docs", "symlink"); err == nil {
		t.Fatal("expected symlink to be refused for a target with filters")
	}
}

func TestExtrasListTUI_RefusesSharedOwned(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(dir, "config.yaml"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	shared := "version: 1\nextras:\n  - name: rules\n    targets:\n      - path: ./target\n"
	if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte(shared), 0644); err != nil {
		t.Fatal(err)
	}
	cfgText := "source: " + filepath.Join(dir, "skills") + "\ntargets: {}\nshared: {path: ./team.yaml}\n"
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(cfgText), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	m := extrasListTUIModel{cfg: cfg, sourceFunc: func(config.ExtraConfig) string { return filepath.Join(dir, "source") }}
	if _, err := m.doSetMode("rules", filepath.Join(dir, "target"), "copy"); err == nil || !strings.Contains(err.Error(), "shared_owned") {
		t.Fatalf("mode: %v", err)
	}
	if _, err := m.doRemove("rules"); err == nil || !strings.Contains(err.Error(), "shared_owned") {
		t.Fatalf("remove: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "target"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "target", "rule.md"), []byte("rule"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := m.doCollect("rules", ""); err != nil {
		t.Fatalf("collect: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "source", "rule.md")); err != nil || string(data) != "rule" {
		t.Fatalf("collected: %q %v", data, err)
	}
}
