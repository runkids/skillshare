package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/sync"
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
}

func TestExtrasListTUI_CollectsSharedExtra(t *testing.T) {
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

func TestExtrasListTUI_RefreshesBeforeSyncAndCollect(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(dir, "config.yaml"))
	cfgPath := filepath.Join(dir, "config.yaml")
	base := "source: " + filepath.Join(dir, "skills") + "\ntargets: {}\nshared: {path: team.yaml}\n"
	if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte("version: 1\nextras:\n  - name: rules\n    targets: [{path: ./target}]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte(base), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	m := extrasListTUIModel{cfg: cfg, sourceFunc: func(config.ExtraConfig) string { return filepath.Join(dir, "source") }}
	if err := os.WriteFile(cfgPath, []byte("source: "+filepath.Join(dir, "skills")+"\ntargets: {}\nshared: {path: team.yaml, skip: {extras: [rules]}}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for name, run := range map[string]func(string, string) (string, error){"sync": m.doSync, "collect": m.doCollect} {
		if _, err := run("rules", ""); err == nil || !strings.Contains(err.Error(), "not found") {
			t.Errorf("%s: expected missing extra, got %v", name, err)
		}
	}
	if err := os.WriteFile(cfgPath, []byte("source: "+filepath.Join(dir, "skills")+"\ntargets: {}\nshared: {path: missing.yaml}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for name, run := range map[string]func(string, string) (string, error){"sync": m.doSync, "collect": m.doCollect} {
		_, err := run("rules", "")
		var unavailable *config.SharedFileUnavailable
		if !errors.As(err, &unavailable) {
			t.Errorf("%s: expected shared file error, got %v", name, err)
		}
	}
}

func TestExtrasListTUI_SyncRejectsSharedOwnershipConflict(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(dir, "config.yaml"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	target := filepath.Join(dir, "target")
	localSource := filepath.Join(dir, "local")
	sharedSource := filepath.Join(dir, "shared")
	for _, path := range []string{target, localSource, sharedSource} {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	localFile := filepath.Join(localSource, "CLAUDE.md")
	if err := os.WriteFile(localFile, []byte("local content\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sharedSource, "shared.md"), []byte("shared content\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(localFile, filepath.Join(target, "CLAUDE.md")); err != nil {
		t.Fatal(err)
	}
	shared := "version: 1\nextras:\n  - name: shared\n    file: shared.md\n    source: " + sharedSource + "\n    targets:\n      - path: " + target + "\n        as: CLAUDE.md\n        mode: import\n"
	if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte(shared), 0644); err != nil {
		t.Fatal(err)
	}
	cfgText := "source: " + filepath.Join(dir, "skills") + "\ntargets: {}\nshared: {path: team.yaml}\nextras:\n  - name: local\n    file: CLAUDE.md\n    source: " + localSource + "\n    targets:\n      - path: " + target + "\n        mode: symlink\n"
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(cfgText), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateExtras(); err == nil {
		t.Fatal("fixture must have conflicting ownership")
	}
	m := extrasListTUIModel{cfg: cfg, sourceFunc: func(e config.ExtraConfig) string { return e.Source }}
	_, err = m.doSync("shared", target)
	data, readErr := os.ReadFile(localFile)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if err == nil || string(data) != "local content\n" {
		t.Fatalf("sync error = %v, local source = %q; want conflict and unchanged source", err, data)
	}
}

func TestExtrasListTUI_RejectsRemovedTargetAfterRefresh(t *testing.T) {
	for _, action := range []string{"sync", "collect"} {
		t.Run(action, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("HOME", dir)
			t.Setenv("USERPROFILE", dir)
			t.Setenv("SKILLSHARE_CONFIG", filepath.Join(dir, "config.yaml"))
			t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
			a, b, source := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "source")
			for _, path := range []string{a, b, source} {
				if err := os.MkdirAll(path, 0755); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(source, "source.md"), []byte("source"), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(b, "target.md"), []byte("target"), 0644); err != nil {
				t.Fatal(err)
			}
			configText := "source: " + filepath.Join(dir, "skills") + "\ntargets: {}\nextras:\n  - name: rules\n    targets:\n      - path: " + b + "\n        mode: copy\n"
			cfgPath := filepath.Join(dir, "config.yaml")
			if err := os.WriteFile(cfgPath, []byte(configText+"      - path: "+a+"\n        mode: copy\n"), 0644); err != nil {
				t.Fatal(err)
			}
			cfg, err := config.Load()
			if err != nil {
				t.Fatal(err)
			}
			m := extrasListTUIModel{cfg: cfg, sourceFunc: func(config.ExtraConfig) string { return source }}
			if err := os.WriteFile(cfgPath, []byte(configText), 0644); err != nil {
				t.Fatal(err)
			}
			run := m.doSync
			if action == "collect" {
				run = m.doCollect
			}
			_, err = run("rules", a)
			if err == nil {
				t.Errorf("%s accepted removed target", action)
			}
			unexpected := filepath.Join(b, "source.md")
			if action == "collect" {
				unexpected = filepath.Join(source, "target.md")
			}
			if _, statErr := os.Stat(unexpected); !os.IsNotExist(statErr) {
				t.Errorf("%s acted on unconfirmed target: %v", action, statErr)
			}
		})
	}
}

func TestExtrasListTUI_SyncRecordsSharedPlacement(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	configDir := filepath.Join(dir, "config")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(configDir, "config.yaml"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	source, target, other := filepath.Join(dir, "source"), filepath.Join(dir, "target"), filepath.Join(dir, "other")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "rule.md"), []byte("rule"), 0644); err != nil {
		t.Fatal(err)
	}
	shared := "version: 1\nextras:\n  - name: rules\n    source: " + source + "\n    targets:\n      - path: " + target + "\n        mode: copy\n      - path: " + other + "\n        mode: copy\n"
	if err := os.WriteFile(filepath.Join(configDir, "team.yaml"), []byte(shared), 0644); err != nil {
		t.Fatal(err)
	}
	base := "source: " + filepath.Join(dir, "skills") + "\ntargets: {}\nshared: {path: ./team.yaml}\n"
	if err := os.WriteFile(filepath.Join(configDir, "config.yaml"), []byte(base), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	m := extrasListTUIModel{cfg: cfg, sourceFunc: func(config.ExtraConfig) string { return source }}
	if _, err := m.doSync("rules", target); err != nil {
		t.Fatal(err)
	}
	if records, err := cfg.SharedPlacements(); err != nil || len(records) != 1 {
		t.Fatalf("placements = %+v, err = %v", records, err)
	}
	if _, err := os.Stat(filepath.Join(other, "rule.md")); !os.IsNotExist(err) {
		t.Fatalf("other target changed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "config.yaml"), []byte(strings.Replace(base, "path: ./team.yaml", "path: ./team.yaml, skip: {extras: [rules]}", 1)), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err = config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sync.DetachSharedExtras(cfg, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(target, "rule.md")); !os.IsNotExist(err) {
		t.Fatalf("placement remains: %v", err)
	}
}

func TestExtrasListTUI_SyncDetachesMovedSharedPlacement(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	configDir := filepath.Join(dir, "config")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(configDir, "config.yaml"))
	source, old, next := filepath.Join(dir, "source"), filepath.Join(dir, "old"), filepath.Join(dir, "next")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "rule.md"), []byte("rule"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "config.yaml"), []byte("source: "+filepath.Join(dir, "skills")+"\ntargets: {}\nshared: {path: ./team.yaml}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	setTarget := func(target string) {
		t.Helper()
		data := "version: 1\nextras:\n  - name: rules\n    source: " + source + "\n    targets:\n      - path: " + target + "\n        mode: copy\n"
		if err := os.WriteFile(filepath.Join(configDir, "team.yaml"), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	setTarget(old)
	m := extrasListTUIModel{sourceFunc: func(config.ExtraConfig) string { return source }}
	if _, err := m.doSync("rules", ""); err != nil {
		t.Fatal(err)
	}
	setTarget(next)
	if _, err := m.doSync("rules", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(old, "rule.md")); !os.IsNotExist(err) {
		t.Fatalf("old target remains: %v", err)
	}
	if _, err := os.Stat(filepath.Join(next, "rule.md")); err != nil {
		t.Fatalf("new target missing: %v", err)
	}
}
