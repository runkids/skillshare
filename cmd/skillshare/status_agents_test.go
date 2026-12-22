package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/sync"
)

func TestCountLinkedAgents_CountsFallbackCopiesAsCopyMode(t *testing.T) {
	t.Cleanup(sync.SetFileLinksForTest(false))
	src, tgt := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(src, "tutor.md"), []byte("# Tutor"), 0644)
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: filepath.Join(src, "tutor.md")}}
	if _, err := sync.SyncAgents(agents, src, tgt, "merge", false, false); err != nil {
		t.Fatal(err)
	}

	mode, status := agentStatusLabel(config.ResourceTargetConfig{})

	if n := countLinkedAgents(config.ResourceTargetConfig{}, tgt, src, agents); n != 1 || mode != "copy" || status != "copied" {
		t.Errorf("linked = %d, mode = %q, status = %q; want 1 copy in sync", n, mode, status)
	}
}

func TestCountLinkedAgents_IgnoresLinksOutsideExpected(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(src, "reviewer.md"), []byte("# Reviewer"), 0644)
	// A link left for an agent the target no longer syncs, and nothing for tutor.
	if err := os.Symlink(filepath.Join(src, "reviewer.md"), filepath.Join(tgt, "reviewer.md")); err != nil {
		t.Skip("symlinks unavailable")
	}
	expected := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: filepath.Join(src, "tutor.md")}}

	if n := countLinkedAgents(config.ResourceTargetConfig{}, tgt, src, expected); n != 0 {
		t.Errorf("linked = %d, want 0 (reviewer link is not an expected agent)", n)
	}
}

func TestAgentStatusPreservedFallbackCopy(t *testing.T) {
	t.Cleanup(sync.SetFileLinksForTest(false))
	src, tgt := t.TempDir(), t.TempDir()
	path := filepath.Join(src, "tutor.md")
	os.WriteFile(path, []byte("same"), 0644)
	os.WriteFile(filepath.Join(tgt, "tutor.md"), []byte("same"), 0644)
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: path}}
	preserved := 0
	if n := countLinkedAgents(config.ResourceTargetConfig{}, tgt, src, agents, &preserved); n != 1 || preserved != 1 {
		t.Fatalf("current=%d preserved=%d", n, preserved)
	}
	if got := agentCountLabel(1, 1, preserved); got != "0/1 linked, 1 local preserved" {
		t.Fatal(got)
	}
}

func TestAgentDirectorySymlinkStatus(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "source")
	if err := os.MkdirAll(filepath.Join(src, "team"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"plain.md", "team/critic.md"} {
		if err := os.WriteFile(filepath.Join(src, name), []byte("# Agent"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	agents, err := (resource.AgentKind{}).Discover(src)
	if err != nil || len(agents) != 2 {
		t.Fatalf("discovered %d agents, err = %v", len(agents), err)
	}
	if err := os.Symlink("source", filepath.Join(root, "linked")); err != nil {
		t.Skip("symlinks unavailable")
	}
	if err := os.Mkdir(filepath.Join(root, "real"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real", filepath.Join(root, "wrong")); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(filepath.Join(src, "plain.md"), filepath.Join(root, "real", "plain.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "real", "local.md"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	copied := filepath.Join(root, "copied")
	if _, err := sync.SyncAgents(agents[:1], src, copied, "copy", false, false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(copied, "local.md"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"linked", "missing", "real", "copied", "wrong"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(root, name)
			ac := config.ResourceTargetConfig{Mode: "symlink", Path: path, Include: []string{"plain"}}
			target := config.TargetConfig{Agents: &ac}
			cfg := &config.Config{AgentsSource: src, Targets: map[string]config.TargetConfig{"claude": target}}
			rt := &projectRuntime{
				root: root, agentsSourcePath: src,
				config: &config.ProjectConfig{Targets: []config.ProjectTargetEntry{
					{Name: "claude", Agents: &config.ResourceTargetConfig{Path: name, Mode: "symlink"}},
				}},
			}
			ok := name == "linked"
			want, changes, reason := 0, 1, "not in target"
			if name == "real" || name == "copied" {
				changes, reason = 2, "real folder (sync agents --force to replace)"
			}
			if ok {
				want, changes = 2, 0
			}
			for _, status := range []*statusJSONAgents{buildAgentStatusJSON(cfg), buildProjectAgentStatusJSON(rt)} {
				if len(status.Targets) != 1 {
					t.Fatalf("targets = %+v", status.Targets)
				}
				got := status.Targets[0]
				if got.Expected != 2 || got.Linked != want || got.Drift == ok {
					t.Errorf("status = %+v", got)
				}
			}
			var result doctorResult
			checkAgentTargetInline("claude", target, nil, src, agents, &result, func(_, _, _ string) {})
			wantStatus := checkWarning
			if ok {
				wantStatus = checkPass
			}
			if len(result.checks) != 1 || result.checks[0].Status != wantStatus {
				t.Errorf("doctor = %+v", result.checks)
			}
			diff := computeAgentDiff("claude", path, src, ac, agents)
			if diff.mode != "symlink" || diff.inSync() != ok || len(diff.items) != changes {
				t.Errorf("agent diff = %+v", diff)
			}
			if !ok && (len(diff.items) == 0 || diff.items[0].reason != reason) {
				t.Errorf("directory reason = %+v", diff.items)
			}
			if name == "copied" && (len(diff.items) != 2 || diff.items[1].action != "local" || diff.items[1].name != "local.md") {
				t.Errorf("local diff = %+v", diff.items)
			}
			merged := mergeAgentResults(nil, []targetDiffResult{diff})
			if len(merged) != 1 || merged[0].mode != "symlink" || merged[0].inSync() != ok {
				t.Errorf("agent-only diff = %+v", merged)
			}
			combined := mergeAgentDiffsGlobal(cfg, []targetDiffResult{{name: "claude", mode: "merge", synced: true}}, "")
			if len(combined) != 1 || combined[0].agentMode != "symlink" || combined[0].mode != "merge" || combined[0].inSync() != ok {
				t.Errorf("combined diff = %+v", combined)
			}
		})
	}
}

func TestAgentDirectorySymlinkEmptySource(t *testing.T) {
	src := t.TempDir()
	path := filepath.Join(t.TempDir(), "agents")
	ac := config.ResourceTargetConfig{Mode: "symlink", Path: path}
	target := config.TargetConfig{Agents: &ac}
	cfg := &config.Config{AgentsSource: src, Targets: map[string]config.TargetConfig{"claude": target}}
	rt := &projectRuntime{root: filepath.Dir(path), agentsSourcePath: src, config: &config.ProjectConfig{Targets: []config.ProjectTargetEntry{{Name: "claude", Agents: &config.ResourceTargetConfig{Path: "agents", Mode: "symlink"}}}}}
	rt.targets = cfg.Targets
	for name, printStatus := range map[string]func() error{
		"global":  func() error { return printTargetsStatus(cfg, nil, true) },
		"project": func() error { return printProjectTargetsStatus(rt, nil, true) },
	} {
		var err error
		out := captureStdout(t, func() { err = printStatus() })
		if err != nil || !strings.Contains(stripANSIWarnings(out), "0/0") {
			t.Errorf("%s missing link: %v, %s", name, err, out)
		}
	}
	for _, status := range []*statusJSONAgents{buildAgentStatusJSON(cfg), buildProjectAgentStatusJSON(rt)} {
		if len(status.Targets) != 1 || !status.Targets[0].Drift {
			t.Errorf("missing link = %+v", status)
		}
	}
	if diff := computeAgentDiff("claude", path, src, ac, nil); len(diff.items) != 1 {
		t.Errorf("empty source = %+v", diff)
	}
	if diff := computeAgentDiff("claude", path, filepath.Join(src, "absent"), ac, nil); !diff.inSync() {
		t.Errorf("missing source = %+v", diff)
	}
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	paths := []string{path}
	if runtime.GOOS != "windows" { // Windows reports a path under a file as missing
		paths = append(paths, filepath.Join(path, "child"))
	}
	for _, ac.Path = range paths {
		var result doctorResult
		checkAgentTargetInline("claude", target, nil, src, nil, &result, func(_, _, _ string) {})
		if len(result.checks) != 1 || result.checks[0].Status != checkError {
			t.Errorf("doctor = %+v", result.checks)
		}
	}
}

func TestAgentDirectorySymlinkInvalidPattern(t *testing.T) {
	ac := config.ResourceTargetConfig{Mode: "symlink", Include: []string{"["}}
	if _, err := expectedAgentsForTarget(ac, "claude", []resource.DiscoveredResource{{FlatName: "plain.md"}}); err == nil {
		t.Fatal("accepted invalid agent include pattern")
	}
}
