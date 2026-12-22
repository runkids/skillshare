package server

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/sync"
)

func TestComputeAgentTargetDiff_MissingInTarget(t *testing.T) {
	targetDir := t.TempDir()

	agents := []resource.DiscoveredResource{
		{FlatName: "helper.md", AbsPath: "/src/helper.md", RelPath: "helper.md"},
	}

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), config.ResourceTargetConfig{}, agents)

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Action != "link" {
		t.Errorf("expected action 'link', got %q", items[0].Action)
	}
	if items[0].Kind != "agent" {
		t.Errorf("expected kind 'agent', got %q", items[0].Kind)
	}
}

func TestComputeAgentTargetDiff_OrphanSymlink(t *testing.T) {
	targetDir := t.TempDir()
	os.Symlink("/nonexistent/old.md", filepath.Join(targetDir, "orphan.md"))

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), config.ResourceTargetConfig{}, nil)

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Action != "prune" {
		t.Errorf("expected action 'prune', got %q", items[0].Action)
	}
}

func TestComputeAgentTargetDiff_LocalFile(t *testing.T) {
	targetDir := t.TempDir()
	os.WriteFile(filepath.Join(targetDir, "local.md"), []byte("# Local"), 0644)

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), config.ResourceTargetConfig{}, nil)

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Action != "local" {
		t.Errorf("expected action 'local', got %q", items[0].Action)
	}
}

func TestComputeAgentTargetDiff_SymlinkPointsElsewhere(t *testing.T) {
	sourceDir := t.TempDir()
	otherDir := t.TempDir()
	targetDir := t.TempDir()

	srcFile := filepath.Join(sourceDir, "agent.md")
	os.WriteFile(srcFile, []byte("# Agent"), 0644)
	otherFile := filepath.Join(otherDir, "agent.md")
	os.WriteFile(otherFile, []byte("# Other"), 0644)

	// Symlink points to otherFile, not srcFile
	os.Symlink(otherFile, filepath.Join(targetDir, "agent.md"))

	agents := []resource.DiscoveredResource{
		{FlatName: "agent.md", AbsPath: srcFile, RelPath: "agent.md"},
	}

	items := computeAgentTargetDiff("claude", targetDir, sourceDir, config.ResourceTargetConfig{}, agents)

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Action != "update" {
		t.Errorf("expected action 'update', got %q", items[0].Action)
	}
	if items[0].Reason != "symlink points elsewhere" {
		t.Errorf("expected reason 'symlink points elsewhere', got %q", items[0].Reason)
	}
}

func TestComputeAgentTargetDiff_InSync(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()
	srcFile := filepath.Join(sourceDir, "agent.md")
	os.WriteFile(srcFile, []byte("# Agent"), 0644)
	os.Symlink(srcFile, filepath.Join(targetDir, "agent.md"))

	agents := []resource.DiscoveredResource{
		{FlatName: "agent.md", AbsPath: srcFile, RelPath: "agent.md"},
	}

	items := computeAgentTargetDiff("claude", targetDir, sourceDir, config.ResourceTargetConfig{}, agents)

	if len(items) != 0 {
		t.Fatalf("expected 0 items (in sync), got %d", len(items))
	}
}

func TestComputeAgentTargetDiff_InSyncThroughTargetAlias(t *testing.T) {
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

	items := computeAgentTargetDiff("claude", targetDir, sourceDir, config.ResourceTargetConfig{}, agents)

	if len(items) != 0 {
		t.Fatalf("synced link reported by diff: %+v", items)
	}
}

func extensionTargetFixture(t *testing.T) (targetDir string, agents []resource.DiscoveredResource) {
	t.Helper()
	srcDir, targetDir := t.TempDir(), t.TempDir()
	srcFile := filepath.Join(srcDir, "reviewer.md")
	os.WriteFile(srcFile, []byte("# Reviewer"), 0644)
	agents = []resource.DiscoveredResource{{FlatName: "reviewer.md", AbsPath: srcFile, RelPath: "reviewer.md"}}
	spec := &sync.ExtensionSpec{Run: []string{"cat"}, Dir: srcDir, Name: "id", OutputExt: "toml"}
	if _, err := sync.SyncAgentsTransform(agents, srcDir, targetDir, "copy", spec, false, false); err != nil {
		t.Fatal(err)
	}
	return targetDir, agents
}

func TestComputeAgentTargetDiff_ExtensionOutputInSync(t *testing.T) {
	targetDir, agents := extensionTargetFixture(t)

	items := computeAgentTargetDiff("codex", targetDir, t.TempDir(), config.ResourceTargetConfig{Extension: "x"}, agents)

	if len(items) != 0 {
		t.Fatalf("expected 0 items (converted output in sync), got %+v", items)
	}
}

func TestComputeAgentTargetDiff_ExtensionOutputOutdated(t *testing.T) {
	targetDir, agents := extensionTargetFixture(t)
	os.WriteFile(agents[0].AbsPath, []byte("# Reviewer v2"), 0644)

	items := computeAgentTargetDiff("codex", targetDir, t.TempDir(), config.ResourceTargetConfig{Extension: "x"}, agents)

	if len(items) != 1 || items[0].Action != "link" {
		t.Fatalf("expected 1 link item, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_ExtensionOrphanOutput(t *testing.T) {
	targetDir, _ := extensionTargetFixture(t)

	items := computeAgentTargetDiff("codex", targetDir, t.TempDir(), config.ResourceTargetConfig{Extension: "x"}, nil)

	if len(items) != 1 || items[0].Action != "prune" || items[0].Skill != "reviewer.toml" {
		t.Fatalf("expected prune of reviewer.toml, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_ExcludedAgentIsNotPending(t *testing.T) {
	agents := []resource.DiscoveredResource{
		{FlatName: "helper.md", AbsPath: "/src/helper.md", RelPath: "helper.md"},
	}

	items := computeAgentTargetDiff("claude", t.TempDir(), t.TempDir(), config.ResourceTargetConfig{Exclude: []string{"helper*"}}, agents)

	if len(items) != 0 {
		t.Fatalf("expected 0 items for an excluded agent, got %+v", items)
	}
}

// A live link to a file outside the source survives an agent sync, so the diff
// must not count it as a removal.
func TestComputeAgentTargetDiff_KeepsLiveLinkToAnotherLocation(t *testing.T) {
	sourceDir, targetDir, other := t.TempDir(), t.TempDir(), t.TempDir()
	theirs := filepath.Join(other, "theirs.md")
	if err := os.WriteFile(theirs, []byte("# Theirs"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(theirs, filepath.Join(targetDir, "theirs.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(other, "gone.md"), filepath.Join(targetDir, "broken.md")); err != nil {
		t.Fatal(err)
	}

	items := computeAgentTargetDiff("claude", targetDir, sourceDir, config.ResourceTargetConfig{}, nil)

	if len(items) != 1 || items[0].Skill != "broken.md" || items[0].Action != "prune" {
		t.Fatalf("items = %+v, want only the broken link pruned", items)
	}
}

// copiedAgentFixture syncs one agent into a fresh target in mode, as sync would leave it.
func copiedAgentFixture(t *testing.T, mode string) (targetDir string, agents []resource.DiscoveredResource) {
	t.Helper()
	srcDir, targetDir := t.TempDir(), t.TempDir()
	srcFile := filepath.Join(srcDir, "reviewer.md")
	os.WriteFile(srcFile, []byte("# Reviewer"), 0644)
	agents = []resource.DiscoveredResource{{FlatName: "reviewer.md", AbsPath: srcFile, RelPath: "reviewer.md"}}
	if _, err := sync.SyncAgents(agents, srcDir, targetDir, mode, false, false); err != nil {
		t.Fatal(err)
	}
	return targetDir, agents
}

func TestComputeAgentTargetDiff_CopyInSync(t *testing.T) {
	targetDir, agents := copiedAgentFixture(t, "copy")

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), config.ResourceTargetConfig{Mode: "copy"}, agents)

	if len(items) != 0 {
		t.Fatalf("expected an unchanged copy to be in sync, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_CopyContentChanged(t *testing.T) {
	targetDir, agents := copiedAgentFixture(t, "copy")
	os.WriteFile(agents[0].AbsPath, []byte("# Reviewer v2"), 0644)

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), config.ResourceTargetConfig{Mode: "copy"}, agents)

	if len(items) != 1 || items[0].Action != "update" || items[0].Reason != "content changed" {
		t.Fatalf("expected the copy to be updated for changed content, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_CopyReplacesLink(t *testing.T) {
	targetDir, agents := copiedAgentFixture(t, "merge")

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), config.ResourceTargetConfig{Mode: "copy"}, agents)

	if len(items) != 1 || items[0].Action != "update" || items[0].Reason != "content changed" {
		t.Fatalf("expected the merge link to be replaced by a copy, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_MergeCopyFallback(t *testing.T) {
	defer sync.SetFileLinksForTest(false)()
	targetDir, agents := copiedAgentFixture(t, "merge")
	os.WriteFile(agents[0].AbsPath, []byte("# Reviewer v2"), 0644)

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), config.ResourceTargetConfig{}, agents)

	if len(items) != 1 || items[0].Action != "update" || items[0].Reason != "content changed" {
		t.Fatalf("expected the tracked fallback copy to be updated, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_MergeRelinksFallbackCopy(t *testing.T) {
	restore := sync.SetFileLinksForTest(false)
	targetDir, agents := copiedAgentFixture(t, "merge")
	restore()

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), config.ResourceTargetConfig{}, agents)

	if len(items) != 1 || items[0].Action != "update" || items[0].Reason != sync.CopyToLinkReason {
		t.Fatalf("expected the tracked copy to be relinked, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_CopyOfRemovedAgentIsPruned(t *testing.T) {
	targetDir, _ := copiedAgentFixture(t, "copy")

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), config.ResourceTargetConfig{Mode: "copy"}, nil)

	if len(items) != 1 || items[0].Action != "prune" {
		t.Fatalf("expected sync's prune of the removed agent's copy, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_FallbackCopyOfRemovedAgentIsPruned(t *testing.T) {
	restore := sync.SetFileLinksForTest(false)
	targetDir, _ := copiedAgentFixture(t, "merge")
	restore()

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), config.ResourceTargetConfig{}, nil)

	if len(items) != 1 || items[0].Action != "prune" {
		t.Fatalf("expected merge sync's prune of the removed agent's copy, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_EditedCopyOfRemovedAgentStaysLocal(t *testing.T) {
	targetDir, agents := copiedAgentFixture(t, "copy")
	os.WriteFile(filepath.Join(targetDir, agents[0].FlatName), []byte("# my edits"), 0644)

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), config.ResourceTargetConfig{Mode: "copy"}, nil)

	if len(items) != 1 || items[0].Action != "local" {
		t.Fatalf("expected the edited copy kept as local, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_ClearedExtensionPrunesItsOutput(t *testing.T) {
	srcDir, targetDir := t.TempDir(), t.TempDir()
	srcFile := filepath.Join(srcDir, "reviewer.md")
	os.WriteFile(srcFile, []byte("# Reviewer"), 0644)
	agents := []resource.DiscoveredResource{{FlatName: "reviewer.md", AbsPath: srcFile, RelPath: "reviewer.md"}}
	spec := &sync.ExtensionSpec{Run: []string{"cat"}, Dir: srcDir, Name: "id", OutputExt: "toml"}
	if _, err := sync.SyncAgentsTransform(agents, srcDir, targetDir, "copy", spec, false, false); err != nil {
		t.Fatal(err)
	}

	items := computeAgentTargetDiff("claude", targetDir, srcDir, config.ResourceTargetConfig{Mode: "copy"}, agents)

	pruned := slices.ContainsFunc(items, func(i diffItem) bool { return i.Skill == "reviewer.toml" && i.Action == "prune" })
	if !pruned {
		t.Fatalf("expected sync's prune of the converted output, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_DirectorySymlink(t *testing.T) {
	src := t.TempDir()
	target := filepath.Join(t.TempDir(), "agents")
	if err := os.Symlink(src, target); err != nil {
		t.Skip("symlinks unavailable")
	}
	ac := config.ResourceTargetConfig{Mode: "symlink"}
	agents := []resource.DiscoveredResource{{FlatName: "plain.md"}, {FlatName: "team__critic.md"}}
	if items := computeAgentTargetDiff("claude", target, src, ac, agents); len(items) != 0 {
		t.Errorf("linked directory diff = %+v", items)
	}
	real := t.TempDir()
	if err := os.WriteFile(filepath.Join(real, "local.md"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "missing")
	if items := computeAgentTargetDiff("claude", missing, missing, ac, nil); len(items) != 0 {
		t.Errorf("missing source = %+v", items)
	}
	if err := os.Symlink(filepath.Join(src, "plain.md"), filepath.Join(real, "plain.md")); err != nil {
		t.Fatal(err)
	}
	wrong := filepath.Join(t.TempDir(), "wrong")
	if err := os.Symlink(t.TempDir(), wrong); err != nil {
		t.Fatal(err)
	}
	copied, _ := copiedAgentFixture(t, "copy")
	if err := os.WriteFile(filepath.Join(copied, "local.md"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(real, "local.md")
	for path, action := range map[string]string{wrong: "link", real: "skip", copied: "skip", file: "skip", missing: "link"} {
		want := 1
		if path == real || path == copied {
			want = 2
		}
		items := computeAgentTargetDiff("claude", path, src, ac, agents)
		if len(items) != want || items[0].Skill != "(entire directory)" || items[0].Kind != kindAgent || items[0].Action != action || (want == 2 && (items[1].Action != "local" || items[1].Skill != "local.md")) {
			t.Errorf("directory diff = %+v", items)
		}
	}
}
