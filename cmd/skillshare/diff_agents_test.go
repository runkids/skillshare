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

	r := computeAgentDiff("codex", targetDir, srcDir, config.ResourceTargetConfig{Extension: "x"}, agents)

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

	r := computeAgentDiff("claude", targetDir, sourceDir, config.ResourceTargetConfig{}, agents)

	if !r.synced || len(r.items) != 0 {
		t.Fatalf("synced link reported by diff: %+v", r.items)
	}
}

func TestComputeAgentDiff_ExcludedAgentIsNotPending(t *testing.T) {
	agents := []resource.DiscoveredResource{{FlatName: "helper.md", AbsPath: "/src/helper.md", RelPath: "helper.md"}}

	r := computeAgentDiff("claude", t.TempDir(), t.TempDir(), config.ResourceTargetConfig{Exclude: []string{"helper*"}}, agents)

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

	merge := computeAgentDiff("claude", targetDir, srcDir, config.ResourceTargetConfig{}, nil)
	copyMode := computeAgentDiff("claude", targetDir, srcDir, config.ResourceTargetConfig{Mode: "copy"}, nil)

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

	if r := computeAgentDiff("claude", targetDir, srcDir, copyMode, agents); !r.synced {
		t.Fatalf("an unchanged copy should be in sync, got %+v", r.items)
	}
	os.WriteFile(srcFile, []byte("# Reviewer v2"), 0644)
	r := computeAgentDiff("claude", targetDir, srcDir, copyMode, agents)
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

	r := computeAgentDiff("claude", targetDir, srcDir, config.ResourceTargetConfig{Mode: "copy"}, nil)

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

	r := computeAgentDiff("claude", targetDir, srcDir, config.ResourceTargetConfig{Mode: "copy"}, agents)

	if !slices.ContainsFunc(r.items, func(e copyDiffEntry) bool { return e.name == "reviewer.toml" && e.action == "remove" }) {
		t.Fatalf("expected sync's prune of the converted output, got %+v", r.items)
	}
}

func TestComputeAgentDiff_FlatNameConflict(t *testing.T) {
	src, dir := t.TempDir(), t.TempDir()
	const name = "team__guide.md"
	literal := filepath.Join(src, name)
	if err := os.WriteFile(literal, []byte("guide"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(literal, filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{{FlatName: name, RelPath: "team/guide.md", AbsPath: filepath.Join(src, "team", "guide.md")}, {FlatName: name, RelPath: name, AbsPath: literal}}
	const reason = "agents team/guide.md and team__guide.md would each sync as team__guide.md; sync skips them until their names differ"
	for _, ac := range []config.ResourceTargetConfig{{}, {Mode: "copy", Extension: "id"}} {
		r := computeAgentDiff("claude", dir, src, ac, agents)
		items := r.items
		if r.synced || r.syncCount != 0 {
			t.Fatalf("unexpected counts: %+v", r)
		}
		if len(items) != 1 || items[0].action != "skip" || items[0].name != name || items[0].reason != reason {
			t.Fatalf("%+v: %+v", ac, items)
		}
	}
	ac := config.ResourceTargetConfig{Mode: "symlink"}
	if items := computeAgentDiff("claude", dir, src, ac, agents).items; len(items) != 0 {
		t.Fatalf("symlink: %+v", items)
	}
}

func TestAgentConflictCategory(t *testing.T) {
	const reason = "agents orphan/guide.md and orphan__guide.md would each sync as orphan__guide.md; sync skips them until their names differ"
	cats := categorizeItems([]copyDiffEntry{{action: "skip", name: "orphan__guide.md", kind: "agent", reason: reason}})
	if len(cats) != 1 || cats[0].kind != "warn" || cats[0].label != reason {
		t.Fatalf("conflict warning lost: %+v", cats)
	}
}
