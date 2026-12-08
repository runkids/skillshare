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
	m := extrasListTUIModel{cfg: cfg}
	if _, err := m.doSetMode("rules", filepath.Join(dir, "target"), "copy"); err == nil || !strings.Contains(err.Error(), "shared_owned") {
		t.Fatalf("mode: %v", err)
	}
	if _, err := m.doRemove("rules"); err == nil || !strings.Contains(err.Error(), "shared_owned") {
		t.Fatalf("remove: %v", err)
	}
	if _, err := m.doCollect("rules", ""); err == nil || !strings.Contains(err.Error(), "shared_owned") {
		t.Fatalf("collect: %v", err)
	}
}
