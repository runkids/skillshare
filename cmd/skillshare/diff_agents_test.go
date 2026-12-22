package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/sync"
)

func TestComputeAgentDiff_ExtensionOutputInSync(t *testing.T) {
	srcDir, targetDir := t.TempDir(), t.TempDir()
	srcFile := filepath.Join(srcDir, "reviewer.md")
	os.WriteFile(srcFile, []byte("# Reviewer"), 0644)
	agents := []resource.DiscoveredResource{{FlatName: "reviewer.md", AbsPath: srcFile, RelPath: "reviewer.md"}}
	spec := &sync.ExtensionSpec{Run: []string{"cat"}, Dir: srcDir, Name: "id", OutputExt: "toml"}
	if _, err := sync.SyncAgentsTransform(agents, srcDir, targetDir, "copy", spec, false, false); err != nil {
		t.Fatal(err)
	}

	extensionsDir := agentTestExtensions(t)
	r := computeAgentDiff("codex", targetDir, srcDir, extensionsDir, config.ResourceTargetConfig{Extension: "x"}, agents)

	if !r.synced || len(r.items) != 0 {
		t.Fatalf("expected converted output in sync, got %+v", r.items)
	}
}

func TestComputeAgentDiff_InSyncThroughTargetAlias(t *testing.T) {
	// The project itself is opened through a symlink too, so the link's real
	// destination and the source path are spelled differently.
	root := filepath.Join(t.TempDir(), "project")
	if err := os.Symlink(t.TempDir(), root); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	sourceDir := filepath.Join(root, ".skillshare", "agents")
	physical := filepath.Join(root, "storage", "nested", "claude")
	for _, dir := range []string{sourceDir, physical} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(physical, filepath.Join(root, ".claude")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	srcFile := filepath.Join(sourceDir, "reviewer.md")
	if err := os.WriteFile(srcFile, []byte("# Reviewer"), 0o644); err != nil {
		t.Fatal(err)
	}
	targetDir := filepath.Join(root, ".claude", "agents")
	agents := []resource.DiscoveredResource{{FlatName: "reviewer.md", AbsPath: srcFile, RelPath: "reviewer.md"}}
	if _, err := sync.SyncAgents(agents, sourceDir, targetDir, "merge", false, false, root); err != nil {
		t.Fatal(err)
	}

	r := computeAgentDiff("claude", targetDir, sourceDir, "", config.ResourceTargetConfig{}, agents)

	if !r.synced || len(r.items) != 0 {
		t.Fatalf("synced link reported by diff: %+v", r.items)
	}
}

func TestComputeAgentDiff_ExcludedAgentIsNotPending(t *testing.T) {
	agents := []resource.DiscoveredResource{{FlatName: "helper.md", AbsPath: "/src/helper.md", RelPath: "helper.md"}}

	r := computeAgentDiff("claude", t.TempDir(), t.TempDir(), "", config.ResourceTargetConfig{Exclude: []string{"helper*"}}, agents)

	if !r.synced || len(r.items) != 0 {
		t.Fatalf("expected excluded agent to be skipped, got %+v", r.items)
	}
}

// The diff lists an orphan agent link only when sync would prune it: a broken
// link, or one into the source. A live link to another location stays.
func TestComputeAgentDiff_ListsOnlyOrphanLinksSyncPrunes(t *testing.T) {
	srcDir, targetDir, other := t.TempDir(), t.TempDir(), t.TempDir()
	for _, file := range []string{filepath.Join(srcDir, "stale.md"), filepath.Join(other, "theirs.md")} {
		if err := os.WriteFile(file, []byte("# Agent"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	links := map[string]string{
		"theirs.md": filepath.Join(other, "theirs.md"),
		"broken.md": filepath.Join(other, "gone.md"),
	}
	for name, dest := range links {
		if err := os.Symlink(dest, filepath.Join(targetDir, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	// A project target links into the source with a relative path.
	rel, err := filepath.Rel(targetDir, filepath.Join(srcDir, "stale.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(rel, filepath.Join(targetDir, "stale.md")); err != nil {
		t.Fatal(err)
	}

	merge := computeAgentDiff("claude", targetDir, srcDir, "", config.ResourceTargetConfig{}, nil)
	copyMode := computeAgentDiff("claude", targetDir, srcDir, "", config.ResourceTargetConfig{Mode: "copy"}, nil)

	var listed []string
	for _, item := range merge.items {
		listed = append(listed, item.action+" "+item.name)
	}
	slices.Sort(listed)
	if !slices.Equal(listed, []string{"remove broken.md", "remove stale.md"}) {
		t.Errorf("merge listed %v, want only the two links sync prunes", listed)
	}
	if len(copyMode.items) != 0 {
		t.Errorf("copy mode prunes no links, but the diff listed %+v", copyMode.items)
	}
}

func TestComputeAgentDiff_CopyModeMatchesWhatSyncWrites(t *testing.T) {
	srcDir, targetDir := t.TempDir(), t.TempDir()
	srcFile := filepath.Join(srcDir, "reviewer.md")
	os.WriteFile(srcFile, []byte("# Reviewer"), 0644)
	agents := []resource.DiscoveredResource{{FlatName: "reviewer.md", AbsPath: srcFile, RelPath: "reviewer.md"}}
	if _, err := sync.SyncAgents(agents, srcDir, targetDir, "copy", false, false); err != nil {
		t.Fatal(err)
	}
	copyMode := config.ResourceTargetConfig{Mode: "copy"}

	if r := computeAgentDiff("claude", targetDir, srcDir, "", copyMode, agents); !r.synced {
		t.Fatalf("an unchanged copy should be in sync, got %+v", r.items)
	}
	os.WriteFile(srcFile, []byte("# Reviewer v2"), 0644)
	r := computeAgentDiff("claude", targetDir, srcDir, "", copyMode, agents)
	if len(r.items) != 1 || r.items[0].reason != "content changed" {
		t.Fatalf("expected the changed copy to be updated, got %+v", r.items)
	}
}

func TestComputeAgentDiff_CopyOfRemovedAgentIsPruned(t *testing.T) {
	srcDir, targetDir := t.TempDir(), t.TempDir()
	srcFile := filepath.Join(srcDir, "reviewer.md")
	os.WriteFile(srcFile, []byte("# Reviewer"), 0644)
	agents := []resource.DiscoveredResource{{FlatName: "reviewer.md", AbsPath: srcFile, RelPath: "reviewer.md"}}
	if _, err := sync.SyncAgents(agents, srcDir, targetDir, "copy", false, false); err != nil {
		t.Fatal(err)
	}

	r := computeAgentDiff("claude", targetDir, srcDir, "", config.ResourceTargetConfig{Mode: "copy"}, nil)

	if len(r.items) != 1 || r.items[0].action != "remove" || !r.items[0].isSync {
		t.Fatalf("expected sync's prune of the removed agent's copy, got %+v", r.items)
	}
}

func TestComputeAgentDiff_ClearedExtensionPrunesItsOutput(t *testing.T) {
	srcDir, targetDir := t.TempDir(), t.TempDir()
	srcFile := filepath.Join(srcDir, "reviewer.md")
	os.WriteFile(srcFile, []byte("# Reviewer"), 0644)
	agents := []resource.DiscoveredResource{{FlatName: "reviewer.md", AbsPath: srcFile, RelPath: "reviewer.md"}}
	spec := &sync.ExtensionSpec{Run: []string{"cat"}, Dir: srcDir, Name: "id", OutputExt: "toml"}
	if _, err := sync.SyncAgentsTransform(agents, srcDir, targetDir, "copy", spec, false, false); err != nil {
		t.Fatal(err)
	}

	r := computeAgentDiff("claude", targetDir, srcDir, "", config.ResourceTargetConfig{Mode: "copy"}, agents)

	if !slices.ContainsFunc(r.items, func(e copyDiffEntry) bool { return e.name == "reviewer.toml" && e.action == "remove" }) {
		t.Fatalf("expected sync's prune of the converted output, got %+v", r.items)
	}
}

func agentTestExtensions(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeSourceFile(t, filepath.Join(dir, "x", "extension.yaml"), "run: [never-run]\noutput_ext: toml\n")
	return dir
}

func TestMergeAgentDiffsProject_ExtensionRename(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, ".skillshare", "agents")
	writeSourceFile(t, config.ProjectConfigPath(root), "targets:\n  - name: claude\n    agents:\n      extension: review\n")
	writeSourceFile(t, filepath.Join(root, ".skillshare", "extensions", "review", "extension.yaml"), "run: [never-run]\noutput_ext: agent.md\n")
	writeSourceFile(t, filepath.Join(src, "guide.md"), "---\nname: guide\n---\nGuide.")
	agents, err := resource.AgentKind{}.Discover(src)
	if err != nil {
		t.Fatal(err)
	}
	spec := &sync.ExtensionSpec{Run: []string{"cat"}, Dir: src, Name: "review", OutputExt: "md"}
	if _, err := sync.SyncAgentsTransform(agents, src, filepath.Join(root, ".claude", "agents"), "copy", spec, false, false); err != nil {
		t.Fatal(err)
	}

	got := mergeAgentDiffsProject(root, nil, "claude")
	if len(got) != 1 || len(got[0].items) != 2 {
		t.Fatalf("expected a replacement, got %+v", got)
	}
	items := got[0].items
	if items[0].action != "add" || items[0].name != "guide.agent.md" || items[1].action != "remove" || items[1].name != "guide.md" {
		t.Fatalf("unexpected replacement: %+v", items)
	}
}

func TestComputeAgentDiff_ExtensionUnavailable(t *testing.T) {
	agents := []resource.DiscoveredResource{{FlatName: "reviewer.md"}}
	dir := t.TempDir()
	_, err := sync.ResolveExtensionSpec("x", dir)
	for _, agents := range [][]resource.DiscoveredResource{agents, nil} {
		r := computeAgentDiff("codex", t.TempDir(), t.TempDir(), dir, config.ResourceTargetConfig{Extension: "x"}, agents)
		if r.synced || r.inSync() || r.syncCount != 0 || len(r.items) != 1 {
			t.Errorf("expected one skip, synced=%v syncCount=%d items=%+v", r.synced, r.syncCount, r.items)
			continue
		}
		if item := r.items[0]; item.action != "skip" || item.isSync || item.kind != "agent" || item.name != "(agent extension)" || item.reason != "extension unavailable: "+err.Error() {
			t.Errorf("unexpected skip: %+v", item)
		}
	}
}
