package sync

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/utils"
)

// sharedTestHome points HOME, the config and the machine-local state into a temp folder.
func sharedTestHome(t *testing.T) string {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config", "config.yaml"))
	return home
}

func TestSharedPlacements_RecordFailureKeepsForcedCopy(t *testing.T) {
	home := sharedTestHome(t)
	source, target := filepath.Join(home, "source"), filepath.Join(home, "target")
	for _, dir := range []string{source, target} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(source, "rule.md"), []byte("replacement"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "rule.md"), []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}
	state, err := config.SharedFileStatePath(filepath.Join(home, "config", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(state, 0755); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Source: filepath.Join(home, "repo")}
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}
	opts := ExtraRunOptions{ResolvePath: config.ExpandPath, Placements: &SharedPlacements{cfg: cfg, shared: map[string]bool{"rules": true}}, Force: true}
	run := RunExtraTargets(extra, source, opts)
	if len(run.Targets) != 1 || run.Targets[0].Result == nil || len(run.Targets[0].Result.Errors) == 0 {
		t.Fatalf("expected record failure: %+v", run)
	}
	data, err := os.ReadFile(filepath.Join(target, "rule.md"))
	if err != nil || string(data) != "replacement" {
		t.Fatalf("forced replacement lost: %q, %v", data, err)
	}
}

func TestDetachSharedExtras_DoesNotMutateTargets(t *testing.T) {
	home := sharedTestHome(t)
	cfg := &config.Config{Source: filepath.Join(home, "repo"), Extras: []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: "~/.claude/rules", Mode: "copy"}}}}}
	if _, err := DetachSharedExtras(cfg, true); err != nil {
		t.Fatal(err)
	}
	if got := cfg.Extras[0].Targets[0].Path; got != "~/.claude/rules" {
		t.Fatalf("caller target changed to %q", got)
	}
}

func TestSharedPlacements_DetachCopiedAgentsAfterNativeYield(t *testing.T) {
	home := sharedTestHome(t)
	source, target := filepath.Join(home, "agents"), filepath.Join(home, ".claude", "agents")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"helper.md", "reviewer.md"} {
		if err := os.WriteFile(filepath.Join(source, name), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	extra := config.ExtraConfig{Name: "agents", Source: source, Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}
	cfg := &config.Config{Source: filepath.Join(home, "skills")}
	opts := runTestOptions()
	opts.Placements = &SharedPlacements{cfg: cfg, shared: map[string]bool{"agents": true}}
	run := RunExtraTargets(extra, source, opts)
	if run.Targets[0].Err != nil || run.Targets[0].Result == nil || len(run.Targets[0].Result.Errors) != 0 || len(run.Targets[0].Result.Placed) != 2 {
		t.Fatalf("initial copy: %+v", run)
	}
	agents, err := (resource.AgentKind{}).Discover(source)
	if err != nil || len(agents) != 2 {
		t.Fatalf("discover agents: %+v, %v", agents, err)
	}
	result, err := SyncAgents(agents, source, target, "merge", false, false)
	if err != nil || len(result.Skipped) != 2 {
		t.Fatalf("native merge must skip copies: %+v, %v", result, err)
	}
	opts.AgentTargetPaths = AgentTargetPaths(source, []string{target})
	run = RunExtraTargets(extra, source, opts)
	if run.Targets[0].SkippedBy != "agents" || run.Targets[0].Err != nil {
		t.Fatalf("native target yield: %+v", run)
	}
	if _, err := DetachSharedExtras(cfg, false); err != nil {
		t.Fatal(err)
	}
	for _, agent := range agents {
		if _, err := os.Lstat(filepath.Join(target, agent.FlatName)); !os.IsNotExist(err) {
			t.Errorf("unchanged copy %s was not detached: %v", agent.FlatName, err)
		}
	}
}

func TestSharedPlacements_NativeAgentsTakeOwnership(t *testing.T) {
	home := sharedTestHome(t)
	source, target := filepath.Join(home, "agents"), filepath.Join(home, "claude", "agents")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"helper.md", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(source, name), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	extra := config.ExtraConfig{Name: "agents", Source: source, Targets: []config.ExtraTargetConfig{{Path: target, Mode: "merge"}}}
	cfg := &config.Config{Source: filepath.Join(home, "skills")}
	placements := &SharedPlacements{cfg: cfg, shared: map[string]bool{"agents": true}}
	opts := runTestOptions()
	opts.Placements = placements
	run := RunExtraTargets(extra, source, opts)
	if run.Targets[0].Result == nil || len(run.Targets[0].Result.Errors) != 0 {
		t.Fatalf("initial delivery: %+v", run)
	}
	records, err := cfg.SharedPlacements()
	if err != nil || len(records) != 1 || len(records[0].Placed) != 2 {
		t.Fatalf("initial records: %+v, %v", records, err)
	}
	opts.AgentTargetPaths = AgentTargetPaths(source, []string{target})
	run = RunExtraTargets(extra, source, opts)
	if run.Targets[0].SkippedBy != "agents" || run.Targets[0].Err != nil {
		t.Fatalf("native target skip: %+v", run)
	}
	if _, err := DetachSharedExtras(cfg, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(target, "helper.md")); err != nil {
		t.Errorf("native agent link removed: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(target, "notes.txt")); !os.IsNotExist(err) {
		t.Errorf("extra-only link not detached: %v", err)
	}
}

func TestDetachSharedExtras_RetriesDamagedImport(t *testing.T) {
	home := sharedTestHome(t)
	source, target := filepath.Join(home, "source"), filepath.Join(home, "target")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "rule.md"), []byte("source"), 0644); err != nil {
		t.Fatal(err)
	}
	f := NewExtraFile(source, "rule.md", target, "", "import")
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(f.Target)
	if err != nil {
		t.Fatal(err)
	}
	damaged := strings.Replace(string(data), importBlockBegin+"\n", "", 1)
	if damaged == string(data) || !strings.Contains(damaged, f.ImportLine()) {
		t.Fatal("import fixture missing opening marker or source line")
	}
	if err := os.WriteFile(f.Target, []byte(damaged), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Source: filepath.Join(home, "skills")}
	extra := config.ExtraConfig{Name: "rules", Source: source, File: "rule.md", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "import"}}}
	if err := cfg.SaveSharedPlacements([]config.SharedPlacement{{Extra: extra}}); err != nil {
		t.Fatal(err)
	}
	_, err = DetachSharedExtras(cfg, false)
	if err == nil || !strings.Contains(err.Error(), "damaged managed import block") {
		t.Errorf("detach error = %v, want damaged import block", err)
	}
	data, err = os.ReadFile(f.Target)
	if err != nil || !strings.Contains(string(data), f.ImportLine()) {
		t.Errorf("import line missing after failed detach: %q, %v", data, err)
	}
	remaining, err := cfg.SharedPlacements()
	if err != nil || len(remaining) != 1 || remaining[0].Extra.Name != extra.Name {
		t.Errorf("placement not retained for retry: %+v, %v", remaining, err)
	}
	if t.Failed() {
		return
	}
	if err := os.WriteFile(f.Target, []byte(importBlockBegin+"\n"+damaged), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := DetachSharedExtras(cfg, false); err != nil {
		t.Fatalf("retry: %v", err)
	}
	remaining, err = cfg.SharedPlacements()
	if err != nil || len(remaining) != 0 {
		t.Errorf("placement after retry: %+v, %v", remaining, err)
	}
	data, err = os.ReadFile(f.Target)
	if err != nil && !os.IsNotExist(err) || strings.Contains(string(data), f.ImportLine()) {
		t.Errorf("import line remains after retry: %q, %v", data, err)
	}
}

func TestDetachSharedExtras_RetriesFailedRemoval(t *testing.T) {
	skipUnlessPermissionsEnforced(t)
	home := sharedTestHome(t)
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

func TestDetachSharedExtras_PlacedEntries(t *testing.T) {
	for _, kind := range []string{"target file", "target link", "entry link", "entry directory", "ancestor link", "hidden link"} {
		t.Run(kind, func(t *testing.T) {
			home := sharedTestHome(t)
			target, source := filepath.Join(home, "target"), filepath.Join(home, "source")
			outside := filepath.Join(home, "outside")
			if err := os.MkdirAll(outside, 0755); err != nil {
				t.Fatal(err)
			}
			outsideFile := filepath.Join(outside, "rule.md")
			if err := os.WriteFile(outsideFile, []byte("rule"), 0644); err != nil {
				t.Fatal(err)
			}
			hash, err := utils.FileHash(outsideFile)
			if err != nil {
				t.Fatal(err)
			}
			name, mode := "rule.md", "copy"
			switch kind {
			case "target file":
				if err := os.WriteFile(target, []byte("obstruction"), 0644); err != nil {
					t.Fatal(err)
				}
			case "target link":
				if err := os.Symlink(outside, target); err != nil {
					t.Fatal(err)
				}
			case "entry link", "entry directory":
				if err := os.MkdirAll(target, 0755); err != nil {
					t.Fatal(err)
				}
				if kind == "entry link" {
					err = os.Symlink(outsideFile, filepath.Join(target, name))
				} else {
					err = os.Mkdir(filepath.Join(target, name), 0755)
				}
				if err != nil {
					t.Fatal(err)
				}
			case "ancestor link":
				name = "nested/deep/rule.md"
				if err := os.MkdirAll(target, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(filepath.Join(outside, "deep"), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(outside, "deep", "rule.md"), []byte("rule"), 0644); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(outside, filepath.Join(target, "nested")); err != nil {
					t.Fatal(err)
				}
			case "hidden link":
				name, mode, hash = ".hidden.md", "merge", ""
				if err := os.MkdirAll(target, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(source, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(source, name), []byte("rule"), 0644); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(source, name), filepath.Join(target, name)); err != nil {
					t.Fatal(err)
				}
			}
			cfg := &config.Config{Source: filepath.Join(home, "repo", "skills")}
			extra := config.ExtraConfig{Source: source, Targets: []config.ExtraTargetConfig{{Path: target, Mode: mode}}}
			if err := cfg.SaveSharedPlacements([]config.SharedPlacement{{Extra: extra, Placed: map[string]string{name: hash}}}); err != nil {
				t.Fatal(err)
			}
			report, err := DetachSharedExtras(cfg, false)
			if err != nil {
				t.Fatal(err)
			}
			placed := filepath.Join(target, name)
			if kind == "hidden link" {
				if _, err := os.Lstat(placed); !os.IsNotExist(err) || !slices.Contains(report.Removed, placed) {
					t.Fatalf("hidden link: %v, %+v", err, report)
				}
			} else if !slices.Contains(report.Retained, placed) {
				t.Fatalf("not retained: %+v", report)
			}
			if data, err := os.ReadFile(outsideFile); err != nil || string(data) != "rule" {
				t.Fatalf("outside file: %q, %v", data, err)
			}
			if kind == "target file" {
				if data, err := os.ReadFile(target); err != nil || string(data) != "obstruction" {
					t.Fatalf("target: %q, %v", data, err)
				}
			}
			if kind == "ancestor link" {
				if data, err := os.ReadFile(filepath.Join(outside, "deep", "rule.md")); err != nil || string(data) != "rule" {
					t.Fatalf("outside nested file: %q, %v", data, err)
				}
			}
		})
	}
}

func TestDetachSharedExtras_DoesNotFollowRecordedParentLink(t *testing.T) {
	home := sharedTestHome(t)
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

func TestSharedPlacements_KeepOnRecordFailure(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			home := sharedTestHome(t)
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
			var err error
			if mode == "merge" {
				err = os.Symlink(filepath.Join(source, "existing.md"), filepath.Join(target, "existing.md"))
			} else {
				err = os.WriteFile(filepath.Join(target, "existing.md"), []byte("existing.md"), 0644)
			}
			if err != nil {
				t.Fatal(err)
			}
			state, err := config.SharedFileStatePath(filepath.Join(home, "config", "config.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(state, 0755); err != nil {
				t.Fatal(err)
			}
			cfg := &config.Config{Source: filepath.Join(home, "repo")}
			placements := &SharedPlacements{cfg: cfg, shared: map[string]bool{"rules": true}}
			extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: mode}}}
			opts := ExtraRunOptions{ResolvePath: config.ExpandPath, Placements: placements}
			run := RunExtraTargets(extra, source, opts)
			if len(run.Targets) != 1 || run.Targets[0].Result == nil || len(run.Targets[0].Result.Errors) == 0 {
				t.Fatalf("expected record failure: %+v", run.Targets)
			}
			if _, err := os.Lstat(filepath.Join(target, "existing.md")); err != nil {
				t.Fatalf("existing placement removed: %v", err)
			}
			if _, err := os.Lstat(filepath.Join(target, "new.md")); err != nil {
				t.Fatalf("new placement removed: %v", err)
			}
			if mode == "copy" {
				if err := os.Remove(state); err != nil {
					t.Fatal(err)
				}
				run = RunExtraTargets(extra, source, opts)
				if len(run.Targets[0].Result.Errors) != 0 {
					t.Fatalf("retry: %+v", run)
				}
				records, err := cfg.SharedPlacements()
				if err != nil || len(records) != 1 || len(records[0].Placed) != 0 {
					t.Fatalf("records: %+v %v", records, err)
				}
			}
		})
	}
}

func TestDetachSharedExtras_KeepsOtherActiveDelivery(t *testing.T) {
	home := sharedTestHome(t)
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
	if _, err := DetachSharedExtras(cfg, false); err != nil {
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

func TestDetachSharedExtras_DryRunOwnership(t *testing.T) {
	for _, kind := range []string{"unattached file", "replaced directory link", "backed up edit", "fresh edit"} {
		t.Run(kind, func(t *testing.T) {
			home := sharedTestHome(t)
			source, target := filepath.Join(home, "source"), filepath.Join(home, "target")
			if err := os.MkdirAll(source, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(source, "rule.md"), []byte("source"), 0644); err != nil {
				t.Fatal(err)
			}
			extra := config.ExtraConfig{Source: source, File: "rule.md", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}
			if kind == "replaced directory link" {
				extra.File = ""
				extra.Targets[0].Mode = "symlink"
			}
			if err := os.MkdirAll(target, 0755); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(target, "rule.md")
			if kind == "unattached file" {
				if err := os.WriteFile(file, []byte("local"), 0644); err != nil {
					t.Fatal(err)
				}
			} else if extra.File != "" {
				f := NewExtraFile(source, "rule.md", target, "", "copy")
				if _, err := SyncExtraFile(f, false, ""); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte("edited"), 0644); err != nil {
					t.Fatal(err)
				}
				if kind == "backed up edit" {
					if _, err := SyncExtraFile(f, false, ""); err != nil {
						t.Fatal(err)
					}
				}
			}
			cfg := &config.Config{Source: filepath.Join(home, "skills")}
			if err := cfg.SaveSharedPlacements([]config.SharedPlacement{{Extra: extra}}); err != nil {
				t.Fatal(err)
			}
			preview, err := DetachSharedExtras(cfg, true)
			if err != nil {
				t.Fatal(err)
			}
			applied, err := DetachSharedExtras(cfg, false)
			if err != nil {
				t.Fatal(err)
			}
			if kind == "fresh edit" {
				dir := filepath.Join(extraBackupDir(file), "drift")
				if len(applied.Retained) != 1 || filepath.Dir(applied.Retained[0]) != dir {
					t.Fatalf("applied drift: %+v", applied)
				}
				applied.Retained = []string{dir}
			}
			if !reflect.DeepEqual(preview, applied) {
				t.Fatalf("preview = %+v, applied = %+v", preview, applied)
			}
		})
	}
}

func TestDetachSharedExtras_DryRunExistingBlockDrift(t *testing.T) {
	home := sharedTestHome(t)
	source, target := filepath.Join(home, "source"), filepath.Join(home, "target")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "rule.md"), []byte("source"), 0644); err != nil {
		t.Fatal(err)
	}
	f := NewExtraFile(source, "rule.md", target, "", "prepend")
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	if err := backupExtraDrift(f.Target, DriftReasonOverwrite); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Source: filepath.Join(home, "skills")}
	extra := config.ExtraConfig{Source: source, File: "rule.md", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "prepend"}}}
	if err := cfg.SaveSharedPlacements([]config.SharedPlacement{{Extra: extra}}); err != nil {
		t.Fatal(err)
	}
	preview, err := DetachSharedExtras(cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	applied, err := DetachSharedExtras(cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(preview, applied) {
		t.Fatalf("preview = %+v, applied = %+v", preview, applied)
	}
}
