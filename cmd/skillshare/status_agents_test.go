package main

import (
	"os"
	"path/filepath"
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

	if n := countLinkedAgents(config.ResourceTargetConfig{}, tgt, "", "", agents); n != 1 || mode != "copy" || status != "copied" {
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

	if n := countLinkedAgents(config.ResourceTargetConfig{}, tgt, "", "", expected); n != 0 {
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
	if n := countLinkedAgents(config.ResourceTargetConfig{}, tgt, "", "", agents, &preserved); n != 1 || preserved != 1 {
		t.Fatalf("current=%d preserved=%d", n, preserved)
	}
	if got := agentCountLabel(1, 1, preserved); got != "0/1 linked, 1 local preserved" {
		t.Fatal(got)
	}
}

// diff, status and doctor counted a link to the user's own file as synced.
func TestAgentDisplays_LinkToTheUsersOwnFile(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			src, tgt, mine := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "tutor.md")
			os.WriteFile(filepath.Join(src, "tutor.md"), []byte("# Tutor"), 0644)
			os.WriteFile(mine, []byte("# Mine"), 0644)
			if err := os.Symlink(mine, filepath.Join(tgt, "tutor.md")); err != nil {
				t.Skip("symlinks unavailable")
			}
			agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: filepath.Join(src, "tutor.md")}}
			ac := config.ResourceTargetConfig{Mode: mode}

			diff := computeAgentDiff("claude", tgt, src, "", ac, agents)
			if len(diff.items) != 1 || diff.items[0].reason != sync.ForeignAgentLinkReason {
				t.Errorf("diff = %+v; want the link listed as kept", diff.items)
			}
			if n := countLinkedAgents(ac, tgt, src, "", agents); n != 0 {
				t.Errorf("linked = %d, want 0", n)
			}
			result := &doctorResult{}
			suggestAgentSync(result, 1, diff)
			if len(result.next) != 2 || result.next[0] != "skillshare diff agents" {
				t.Errorf("doctor suggests %v; a plain sync would keep the link", result.next)
			}
			// Another agent is missing for a reason the diff does not list, such as a
			// matching copy that no manifest records yet.
			result = &doctorResult{}
			suggestAgentSync(result, 2, diff)
			if len(result.next) != 4 || result.next[0] != "skillshare sync agents" {
				t.Errorf("doctor suggests %v; want the sync that helps too", result.next)
			}
		})
	}
}

func TestSuggestAgentSync(t *testing.T) {
	folder := targetDiffResult{items: []copyDiffEntry{{name: "(entire directory)", reason: sync.ForeignAgentLinkReason}}}
	missing := targetDiffResult{items: []copyDiffEntry{{name: "tutor.md", reason: "not in target"}}}
	for _, tt := range []struct {
		name string
		diff targetDiffResult
		want string
	}{{"the folder is the user's link", folder, "skillshare diff agents"}, {"nothing is the user's", missing, "skillshare sync agents"}} {
		result := &doctorResult{}
		suggestAgentSync(result, 3, tt.diff)
		if len(result.next) != 2 || result.next[0] != tt.want {
			t.Errorf("%s: doctor suggests %v, want only %s", tt.name, result.next, tt.want)
		}
	}
}

// A file that the disk also finds under the agent's name, as after a rename that
// only changes case, is the agent's copy, not a file of the user's to collect.
// Two hard links stand in for that where the disk tells case apart.
func TestComputeAgentDiff_RenameThatOnlyChangesCase(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	path := filepath.Join(src, "tutor.md")
	os.WriteFile(path, []byte("# Tutor"), 0644)
	old := []resource.DiscoveredResource{{FlatName: "Tutor.md", AbsPath: path}}
	if _, err := sync.SyncAgents(old, src, tgt, "copy", false, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(tgt, "tutor.md")); os.IsNotExist(err) {
		if err := os.Link(filepath.Join(tgt, "Tutor.md"), filepath.Join(tgt, "tutor.md")); err != nil {
			t.Skipf("hard links unavailable: %v", err)
		}
	}
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: path}}

	if items := computeAgentDiff("claude", tgt, src, "", config.ResourceTargetConfig{Mode: "copy"}, agents).items; len(items) != 0 {
		t.Errorf("diff = %+v, want none", items)
	}
	if n := countLinkedAgents(config.ResourceTargetConfig{Mode: "copy"}, tgt, src, "", agents); n != 1 {
		t.Errorf("status counts %d linked, want 1", n)
	}
}

func TestAgentCountsMatchDiscovery(t *testing.T) {
	source := filepath.Join(t.TempDir(), "agents")
	for _, rel := range []string{
		"own.md", "group/a.md", "group/b.md", "_repo/agents/tracked.md", // agents
		"README.md", ".hidden.md", "_repo/CLAUDE.md", // not agents
	} {
		path := filepath.Join(source, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("# agent"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &config.Config{AgentsSource: source}

	if got := buildAgentStatusJSON(cfg).Count; got != 4 {
		t.Fatalf("status --json counts %d agents, want 4", got)
	}
	if got := countSourceAgents(source); got != 4 {
		t.Errorf("status counts %d agents, want 4", got)
	}
	if got := countSourceAgents(filepath.Join(source, "missing")); got != -1 {
		t.Errorf("a missing folder counts %d agents, want -1", got)
	}
	result := &doctorResult{}
	out := captureStdout(t, func() { checkAgentsSource(cfg, result) })
	if !strings.Contains(out, "4 agents") || !strings.Contains(result.checks[0].Message, "4 agents") {
		t.Errorf("doctor does not count 4 agents: %+v\n%s", result.checks, out)
	}
}

func TestCheckAgentsSource_UnreadableFolderIsAnError(t *testing.T) {
	source := t.TempDir()
	if err := os.Chmod(source, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(source, 0o755) })
	if _, err := os.ReadDir(source); err == nil {
		t.Skip("folder permissions are not enforced here")
	}

	result := &doctorResult{}
	out := captureStdout(t, func() { checkAgentsSource(&config.Config{AgentsSource: source}, result) })

	if result.errors != 1 || result.checks[0].Status != checkError || !strings.Contains(out, "cannot be read") {
		t.Errorf("errors = %d, checks = %+v, output:\n%s", result.errors, result.checks, out)
	}
}
