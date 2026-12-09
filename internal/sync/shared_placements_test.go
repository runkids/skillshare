package sync

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/utils"
)

func TestDetachSharedExtras_CopiesSurviveSourceRemoval(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config", "config.yaml"))
	target := filepath.Join(home, "target")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	clean, edited := filepath.Join(target, "clean.md"), filepath.Join(target, "edited.md")
	for _, p := range []string{clean, edited} {
		if err := os.WriteFile(p, []byte("original"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	hash, err := utils.FileHash(clean)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(edited, []byte("edited"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Source: filepath.Join(home, "repo", "skills")}
	extra := config.ExtraConfig{Name: "team", Source: filepath.Join(home, "deleted-source"), Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}
	if err := cfg.SaveSharedPlacements([]config.SharedPlacement{{Extra: extra, Placed: map[string]string{"clean.md": hash, "edited.md": hash}}}); err != nil {
		t.Fatal(err)
	}
	report, err := DetachSharedExtras(cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(clean); !os.IsNotExist(err) {
		t.Fatalf("clean copy remains: %v", err)
	}
	if data, err := os.ReadFile(edited); err != nil || string(data) != "edited" {
		t.Fatalf("edit: %q %v", data, err)
	}
	if !slices.Contains(report.Retained, edited) {
		t.Fatalf("retained: %v", report.Retained)
	}
	records, err := cfg.SharedPlacements()
	if err != nil || len(records) != 0 {
		t.Fatalf("records: %v %v", records, err)
	}
}

func TestDetachSharedExtras_RetriesFailedRemoval(t *testing.T) {
	skipUnlessPermissionsEnforced(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config", "config.yaml"))
	cfg := &config.Config{Source: filepath.Join(home, "repo", "skills")}
	var records []config.SharedPlacement
	for _, name := range []string{"locked", "other"} {
		target := filepath.Join(home, name)
		if err := os.MkdirAll(target, 0755); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(target, "rule.md")
		if err := os.WriteFile(file, []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
		hash, err := utils.FileHash(file)
		if err != nil {
			t.Fatal(err)
		}
		extra := config.ExtraConfig{Name: name, Source: filepath.Join(home, "source", name), Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}
		records = append(records, config.SharedPlacement{Extra: extra, Placed: map[string]string{"rule.md": hash}})
	}
	if err := cfg.SaveSharedPlacements(records); err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(home, "locked")
	if err := os.Chmod(locked, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0755) })
	report, err := DetachSharedExtras(cfg, false)
	if err == nil {
		t.Fatal("expected removal failure")
	}
	if _, err := os.Stat(filepath.Join(locked, "rule.md")); err != nil {
		t.Fatalf("failed placement missing: %v", err)
	}
	other := filepath.Join(home, "other", "rule.md")
	if _, err := os.Stat(other); !os.IsNotExist(err) || !slices.Contains(report.Removed, other) {
		t.Fatalf("other delivery not removed: %v, %+v", err, report)
	}
	remaining, err := cfg.SharedPlacements()
	if err != nil || len(remaining) != 1 || remaining[0].Extra.Name != "locked" || remaining[0].Placed["rule.md"] != records[0].Placed["rule.md"] {
		t.Fatalf("remaining records: %+v, %v", remaining, err)
	}
	if err := os.Chmod(locked, 0755); err != nil {
		t.Fatal(err)
	}
	report, err = DetachSharedExtras(cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(locked, "rule.md")
	if _, err := os.Stat(file); !os.IsNotExist(err) || !slices.Contains(report.Removed, file) {
		t.Fatalf("retry did not remove placement: %v, %+v", err, report)
	}
	remaining, err = cfg.SharedPlacements()
	if err != nil || len(remaining) != 0 {
		t.Fatalf("records after retry: %+v, %v", remaining, err)
	}
}

func TestSharedPlacements_RecordSharedTarget(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	configPath := filepath.Join(home, "config", "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", configPath)
	root := filepath.Join(home, "repo")
	source, target := filepath.Join(root, "rules"), filepath.Join(home, "target")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "one.md"), []byte("one"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(root, "team.yaml")
	if err := os.WriteFile(shared, []byte("version: 1\nextras:\n  - name: rules\n    source: ./rules\n    targets:\n      - path: "+target+"\n        mode: copy\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, []byte("source: "+filepath.Join(root, "skills")+"\ntargets: {}\nshared: {path: "+shared+"}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadReadOnlyPath(configPath)
	if err != nil {
		t.Fatal(err)
	}
	placements, err := LoadSharedPlacements(cfg)
	if err != nil {
		t.Fatal(err)
	}
	extra := cfg.SharedExtras()[0]
	run := RunExtraTargets(extra, source, ExtraRunOptions{ResolvePath: config.ExpandPath, Placements: placements})
	if len(run.Targets) != 1 || run.Targets[0].Err != nil {
		t.Fatalf("run: %+v", run)
	}
	records, err := cfg.SharedPlacements()
	if err != nil || len(records) != 1 || records[0].Placed["one.md"] == "" {
		t.Fatalf("records: %+v %v", records, err)
	}
}

func TestDetachSharedExtras_DoesNotFollowTargetLink(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config", "config.yaml"))
	outside, target := filepath.Join(home, "outside"), filepath.Join(home, "target")
	if err := os.MkdirAll(outside, 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(outside, "rule.md")
	if err := os.WriteFile(file, []byte("rule"), 0644); err != nil {
		t.Fatal(err)
	}
	hash, err := utils.FileHash(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, target); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Source: filepath.Join(home, "repo", "skills")}
	extra := config.ExtraConfig{Source: filepath.Join(home, "source"), Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}
	if err := cfg.SaveSharedPlacements([]config.SharedPlacement{{Extra: extra, Placed: map[string]string{"rule.md": hash}}}); err != nil {
		t.Fatal(err)
	}
	_, _ = DetachSharedExtras(cfg, false)
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("followed target link: %v", err)
	}
}

func TestDetachSharedExtras_ReportsSingleFileDriftBackup(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config", "config.yaml"))
	source, target := filepath.Join(home, "source"), filepath.Join(home, "target")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "rule.md"), []byte("rule"), 0644); err != nil {
		t.Fatal(err)
	}
	extra := config.ExtraConfig{Name: "rules", Source: source, File: "rule.md", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}
	_, err := SyncExtraTarget(extra, extra.Targets[0], source, target, "copy", nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "rule.md"), []byte("edited"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Source: filepath.Join(home, "repo", "skills")}
	if err := cfg.SaveSharedPlacements([]config.SharedPlacement{{Extra: extra}}); err != nil {
		t.Fatal(err)
	}
	report, err := DetachSharedExtras(cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Retained) != 1 {
		t.Fatalf("retained: %+v", report)
	}
	data, err := os.ReadFile(report.Retained[0])
	if err != nil || string(data) != "edited" {
		t.Fatalf("backup: %q %v", data, err)
	}
}

func TestDetachSharedExtras_ReplacedTargetIsRetained(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config", "config.yaml"))
	target := filepath.Join(home, "target")
	if err := os.WriteFile(target, []byte("obstruction"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Source: filepath.Join(home, "repo", "skills")}
	extra := config.ExtraConfig{Source: filepath.Join(home, "source"), Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}
	if err := cfg.SaveSharedPlacements([]config.SharedPlacement{{Extra: extra, Placed: map[string]string{"rule.md": "hash"}}}); err != nil {
		t.Fatal(err)
	}
	report, err := DetachSharedExtras(cfg, false)
	if err != nil || !slices.Contains(report.Retained, filepath.Join(target, "rule.md")) {
		t.Fatalf("report: %+v, error: %v", report, err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "obstruction" {
		t.Fatalf("target: %q %v", data, err)
	}
}

func TestDetachSharedExtras_DoesNotFollowRecordedParentLink(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config", "config.yaml"))
	outside, target := filepath.Join(home, "outside"), filepath.Join(home, "target")
	for _, dir := range []string{outside, target} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(outside, "rule.md")
	if err := os.WriteFile(file, []byte("rule"), 0644); err != nil {
		t.Fatal(err)
	}
	hash, err := utils.FileHash(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(target, "nested")); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Source: filepath.Join(home, "repo", "skills")}
	extra := config.ExtraConfig{Source: filepath.Join(home, "source"), Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}
	if err := cfg.SaveSharedPlacements([]config.SharedPlacement{{Extra: extra, Placed: map[string]string{"nested/rule.md": hash}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := DetachSharedExtras(cfg, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("followed parent link: %v", err)
	}
}

func TestDetachSharedExtras_FallbackCopy(t *testing.T) {
	t.Cleanup(SetFileLinksForTest(false))
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	configPath := filepath.Join(home, "config", "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", configPath)
	root := filepath.Join(home, "repo")
	source, target := filepath.Join(root, "rules"), filepath.Join(home, "target")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "rule.md"), []byte("rule"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(root, "team.yaml")
	if err := os.WriteFile(shared, []byte("version: 1\nextras:\n  - name: rules\n    source: ./rules\n    targets:\n      - path: "+target+"\n        mode: merge\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, []byte("source: "+filepath.Join(root, "skills")+"\ntargets: {}\nshared: {path: "+shared+"}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadReadOnlyPath(configPath)
	if err != nil {
		t.Fatal(err)
	}
	placements, err := LoadSharedPlacements(cfg)
	if err != nil {
		t.Fatal(err)
	}
	run := RunExtraTargets(cfg.SharedExtras()[0], source, ExtraRunOptions{ResolvePath: config.ExpandPath, Placements: placements})
	if len(run.Targets) != 1 || run.Targets[0].Err != nil {
		t.Fatalf("run: %+v", run)
	}
	if err := os.WriteFile(shared, []byte("version: 1\nextras: []\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err = config.LoadReadOnlyPath(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DetachSharedExtras(cfg, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(target, "rule.md")); !os.IsNotExist(err) {
		t.Fatalf("fallback copy remains: %v", err)
	}
}

func TestSharedPlacements_RecordFailureFailsTarget(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config", "config.yaml"))
	root, source, target := filepath.Join(home, "repo"), filepath.Join(home, "source"), filepath.Join(home, "target")
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "rule.md"), []byte("rule"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Source: root}
	p := &SharedPlacements{cfg: cfg, shared: map[string]bool{"rules": true}}
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}
	run := RunExtraTargets(extra, source, ExtraRunOptions{ResolvePath: config.ExpandPath, Placements: p})
	if len(run.Targets) != 1 || run.Targets[0].Result == nil || len(run.Targets[0].Result.Errors) == 0 {
		t.Fatalf("record failure did not fail target: %+v", run.Targets)
	}
}

func TestSharedPlacements_RecordFailurePreservesExistingLink(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config", "config.yaml"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	source, target := filepath.Join(home, "source"), filepath.Join(home, "target")
	for _, dir := range []string{source, target} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"existing.md", "new.md"} {
		if err := os.WriteFile(filepath.Join(source, name), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(source, "existing.md"), filepath.Join(target, "existing.md")); err != nil {
		t.Fatal(err)
	}
	state, err := config.SharedFileStatePath(filepath.Join(home, "config", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(state, 0755); err != nil {
		t.Fatal(err)
	}
	p := &SharedPlacements{cfg: &config.Config{Source: filepath.Join(home, "repo")}, shared: map[string]bool{"rules": true}}
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "merge"}}}
	run := RunExtraTargets(extra, source, ExtraRunOptions{ResolvePath: config.ExpandPath, Placements: p})
	if len(run.Targets) != 1 || run.Targets[0].Result == nil || len(run.Targets[0].Result.Errors) == 0 {
		t.Fatalf("expected record failure: %+v", run.Targets)
	}
	if _, err := os.Lstat(filepath.Join(target, "existing.md")); err != nil {
		t.Errorf("existing link removed: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(target, "new.md")); !os.IsNotExist(err) {
		t.Errorf("new link not rolled back: %v", err)
	}
}

func TestSharedPlacements_RollbackOnRecordFailure(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	configPath := filepath.Join(home, "config", "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", configPath)
	source, target := filepath.Join(home, "source"), filepath.Join(home, "target")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"new.md", "existing.md"} {
		if err := os.WriteFile(filepath.Join(source, name), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(target, "existing.md"), []byte("existing.md"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(home, "config", "team.yaml")
	if err := os.WriteFile(shared, []byte("version: 1\nextras:\n  - name: rules\n    source: "+source+"\n    targets:\n      - path: "+target+"\n        mode: copy\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, []byte("source: "+filepath.Join(home, "skills")+"\ntargets: {}\nshared: {path: ./team.yaml}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadReadOnlyPath(configPath)
	if err != nil {
		t.Fatal(err)
	}
	placements, err := LoadSharedPlacements(cfg)
	if err != nil {
		t.Fatal(err)
	}
	state, err := config.SharedFileStatePath(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(state, 0755); err != nil {
		t.Fatal(err)
	}
	extra := cfg.SharedExtras()[0]
	opts := ExtraRunOptions{ResolvePath: config.ExpandPath, Placements: placements}
	run := RunExtraTargets(extra, source, opts)
	if len(run.Targets[0].Result.Errors) == 0 {
		t.Fatal("missing record error")
	}
	if _, err := os.Stat(filepath.Join(target, "new.md")); !os.IsNotExist(err) {
		t.Fatalf("new copy not rolled back: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "existing.md")); err != nil {
		t.Fatalf("existing copy removed: %v", err)
	}
	if err := os.Remove(state); err != nil {
		t.Fatal(err)
	}
	run = RunExtraTargets(extra, source, opts)
	if len(run.Targets[0].Result.Errors) != 0 {
		t.Fatalf("retry: %+v", run)
	}
	records, err := cfg.SharedPlacements()
	if err != nil || len(records) != 1 || records[0].Placed["new.md"] == "" || records[0].Placed["existing.md"] != "" {
		t.Fatalf("records: %+v %v", records, err)
	}
}

func TestDetachSharedExtras_SelectedKeepsOtherActiveDelivery(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config", "config.yaml"))
	source, target := filepath.Join(home, "source"), filepath.Join(home, "target")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(target, "rule.md")
	if err := os.WriteFile(path, []byte("rule"), 0644); err != nil {
		t.Fatal(err)
	}
	hash, err := utils.FileHash(path)
	if err != nil {
		t.Fatal(err)
	}
	extra := config.ExtraConfig{Name: "old", Source: source, Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}
	active := extra
	active.Name = "active"
	cfg := &config.Config{Source: filepath.Join(home, "skills"), Extras: []config.ExtraConfig{active}}
	if err := cfg.SaveSharedPlacements([]config.SharedPlacement{{Extra: extra, Placed: map[string]string{"rule.md": hash}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := DetachSharedExtras(cfg, false, "old"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("active delivery removed: %v", err)
	}
	records, err := cfg.SharedPlacements()
	if err != nil || len(records) != 1 {
		t.Fatalf("records: %+v %v", records, err)
	}
}
