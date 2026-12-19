package sync

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func runTestOptions() ExtraRunOptions {
	return ExtraRunOptions{
		ResolvePath: func(p string) string { return p },
		ResolveExtension: func(ext string) (*ExtensionSpec, error) {
			return nil, errors.New("no extension " + ext)
		},
	}
}

func TestRunExtraTargets_MissingSourceSkip(t *testing.T) {
	src := filepath.Join(t.TempDir(), "missing")
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: t.TempDir()}}}

	run := RunExtraTargets(extra, src, runTestOptions())

	if !run.SourceMissing || len(run.Targets) != 0 {
		t.Fatalf("expected skipped extra, got %+v", run)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Errorf("source must not be created, stat err = %v", err)
	}
}

func TestRunExtraTargets_SkipsAgentOverlap(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"a.md": "a"})
	extra := config.ExtraConfig{Name: "agents", Targets: []config.ExtraTargetConfig{{Path: tgt}}}
	opts := runTestOptions()
	opts.AgentTargetPaths = map[string]bool{filepath.Clean(tgt): true}

	run := RunExtraTargets(extra, src, opts)

	if got := run.Targets[0]; got.SkippedBy != "agents" || got.Result != nil {
		t.Fatalf("expected target skipped by agents, got %+v", got)
	}
}

// Only the "agents" extra's target at an agents sync path is skipped.
func TestRunExtraTargets_AgentOverlapIsPerTargetAndPerName(t *testing.T) {
	src, overlap := setupExtrasTest(t, map[string]string{"a.md": "a"})
	other := t.TempDir()
	opts := runTestOptions()
	opts.AgentTargetPaths = map[string]bool{filepath.Clean(overlap): true}
	targets := []config.ExtraTargetConfig{{Path: overlap}, {Path: other}}

	agents := RunExtraTargets(config.ExtraConfig{Name: "agents", Targets: targets}, src, opts).Targets
	if agents[0].SkippedBy != "agents" || agents[1].SkippedBy != "" || agents[1].Result == nil {
		t.Errorf("agents extra: want only the overlapping target skipped, got %+v", agents)
	}
	rules := RunExtraTargets(config.ExtraConfig{Name: "rules", Targets: targets[:1]}, src, opts).Targets
	if rules[0].SkippedBy != "" || rules[0].Result == nil {
		t.Errorf("rules extra at an agents path must sync, got %+v", rules[0])
	}
}

func TestAgentTargetPaths(t *testing.T) {
	source := t.TempDir()
	target := filepath.Join(t.TempDir(), "agents")

	if got := AgentTargetPaths(source, []string{target}); got != nil {
		t.Errorf("no agents in the source: want nil, got %v", got)
	}

	if err := os.WriteFile(filepath.Join(source, "helper.md"), []byte("# Helper"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := AgentTargetPaths(source, []string{target + "/", ""})
	if len(got) != 1 || !got[target] {
		t.Errorf("want only the cleaned %s, got %v", target, got)
	}
}

func TestRunExtraTargets_ReportsModeAndExtensionErrors(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"a.md": "a"})
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: tgt, Mode: "merge", Extension: "x"}}}

	got := RunExtraTargets(extra, src, runTestOptions()).Targets[0]

	if got.ModeErr == nil || got.ExtensionErr == nil || got.Result != nil || got.Mode != "merge" {
		t.Fatalf("expected both errors, no sync and configured mode, got %+v", got)
	}
}

func TestRunExtraTargetsSharedMergeFallbackPrunesOwnedCopies(t *testing.T) {
	withoutFileLinks(t)
	src, tgt := setupExtrasTest(t, map[string]string{"owned.md": "body", "edited.md": "body"})
	opts := runTestOptions()
	opts.Placements = map[string]string{}
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: tgt}}}
	run := RunExtraTargets(extra, src, opts).Targets[0]
	if run.Err != nil || run.Result.Synced != 2 {
		t.Fatalf("first delivery: %+v", run)
	}
	for _, name := range []string{"owned.md", "edited.md"} {
		if !isRegularFile(t, filepath.Join(tgt, name)) {
			t.Fatal("missing fallback copy")
		}
		if err := os.Remove(filepath.Join(src, name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"edited.md", "local.md"} {
		if err := os.WriteFile(filepath.Join(tgt, name), []byte("local"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	run = RunExtraTargets(extra, src, opts).Targets[0]
	owned := filepath.Join(tgt, "owned.md")
	if _, err := os.Lstat(owned); !os.IsNotExist(err) || run.Err != nil || run.Result.Pruned != 1 || opts.Placements[owned] != "" {
		t.Fatalf("owned fallback copy not pruned: %+v", run)
	}
	for _, name := range []string{"edited.md", "local.md"} {
		if readFile(t, filepath.Join(tgt, name)) != "local" {
			t.Fatal("lost local changes")
		}
	}
}

func TestRunExtraTargetsSharedSymlinkProtectsExistingDirectory(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"a.md": "identical"})
	opts := runTestOptions()
	opts.Placements = map[string]string{}
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: tgt, Mode: "symlink"}}}
	for _, dry := range []bool{true, false} {
		opts.DryRun = dry
		tr := RunExtraTargets(extra, src, opts).Targets[0]
		if tr.Err != nil || tr.Result.Skipped != 1 || ExtraDirLinkState(src, tgt) != ExtraLinkNotLink || len(opts.Placements) != 0 {
			t.Fatalf("empty directory replaced without force (dry=%t): %+v", dry, tr)
		}
	}
	local := filepath.Join(tgt, "a.md")
	if err := os.WriteFile(local, []byte("identical"), 0644); err != nil {
		t.Fatal(err)
	}
	opts.Force = true
	for _, dry := range []bool{true, false} {
		opts.DryRun = dry
		tr := RunExtraTargets(extra, src, opts).Targets[0]
		if tr.Err == nil || !strings.Contains(tr.Err.Error(), "holds files skillshare did not place") || !strings.Contains(tr.Err.Error(), local) {
			t.Fatalf("expected ownership error naming %s (dry=%t): %v", local, dry, tr.Err)
		}
		if !isRegularFile(t, local) || ExtraDirLinkState(src, tgt) != ExtraLinkNotLink {
			t.Fatalf("unowned identical file replaced (dry=%t): %+v", dry, tr)
		}
	}
	if err := os.Remove(local); err != nil {
		t.Fatal(err)
	}
	opts.Placements[filepath.Join(tgt, "removed.md")] = "link:" + filepath.Join(src, "removed.md")
	tr := RunExtraTargets(extra, src, opts).Targets[0]
	if tr.Err != nil || tr.Result.Synced != 1 || !LinksTo(tgt, src) || opts.Placements[tgt] != "link:"+src || len(opts.Placements) != 1 {
		t.Fatalf("failed to replace empty directory with force: %+v", tr)
	}
}

func TestRunExtraTargetsSharedLinkPreviewCountsFiles(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"a.md": "one", "sub/a.md": "two", "b.md": "three", "skip.txt": "skip"})
	if err := os.Remove(tgt); err != nil {
		t.Fatal(err)
	}
	opts := runTestOptions()
	opts.Placements = map[string]string{}
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: tgt, Mode: "symlink"}}}
	if tr := RunExtraTargets(extra, src, opts).Targets[0]; tr.Err != nil || !LinksTo(tgt, src) {
		t.Fatalf("setup: %+v", tr)
	}
	extra.Targets[0] = config.ExtraTargetConfig{Path: tgt, Mode: "merge", Flatten: true, Include: []string{"*.md"}}
	for _, dry := range []bool{true, false} {
		opts.DryRun = dry
		tr := RunExtraTargets(extra, src, opts).Targets[0]
		if tr.Err != nil || tr.Result.Synced != 2 || tr.Result.Skipped != 1 || LinksTo(tgt, src) != dry {
			t.Fatalf("filtered merge (dry=%t): %+v, %+v", dry, tr, tr.Result)
		}
	}
}
