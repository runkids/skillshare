package server

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/resource"
	"skillshare/internal/sync"
)

func TestComputeAgentTargetDiff_MissingInTarget(t *testing.T) {
	targetDir := t.TempDir()

	agents := []resource.DiscoveredResource{
		{FlatName: "helper.md", AbsPath: "/src/helper.md", RelPath: "helper.md"},
	}

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), "", config.ResourceTargetConfig{}, agents)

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

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), "", config.ResourceTargetConfig{}, nil)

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

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), "", config.ResourceTargetConfig{}, nil)

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Action != "local" {
		t.Errorf("expected action 'local', got %q", items[0].Action)
	}
}

func TestComputeAgentTargetDiff_DisabledAgentIsNotLocal(t *testing.T) {
	sourceDir, targetDir := t.TempDir(), t.TempDir()
	for path, content := range map[string]string{
		filepath.Join(sourceDir, "tutor.md"):     "# Tutor",
		filepath.Join(sourceDir, ".agentignore"): "tutor.md\n",
		filepath.Join(targetDir, "tutor.md"):     "# Local tutor",
	} {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	if items := computeAgentTargetDiff("claude", targetDir, sourceDir, "", config.ResourceTargetConfig{}, nil); len(items) != 0 {
		t.Errorf("collect leaves a disabled agent alone, but the diff listed %+v", items)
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

	items := computeAgentTargetDiff("claude", targetDir, sourceDir, "", config.ResourceTargetConfig{}, agents)

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Action != "skip" || items[0].Reason != sync.ForeignAgentLinkReason {
		t.Errorf("expected the link kept as another tool's, got %+v", items[0])
	}

	// Copy mode keeps it as well.
	items = computeAgentTargetDiff("claude", targetDir, sourceDir, "", config.ResourceTargetConfig{Mode: "copy"}, agents)
	if len(items) != 1 || items[0].Action != "skip" || items[0].Reason != sync.ForeignAgentLinkReason {
		t.Errorf("copy mode: expected the link kept as another tool's, got %+v", items)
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

	items := computeAgentTargetDiff("claude", targetDir, sourceDir, "", config.ResourceTargetConfig{}, agents)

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

	items := computeAgentTargetDiff("claude", targetDir, sourceDir, "", config.ResourceTargetConfig{}, agents)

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

	extensionsDir := t.TempDir()
	writeExtension(t, extensionsDir, "x")
	items := computeAgentTargetDiff("codex", targetDir, t.TempDir(), extensionsDir, config.ResourceTargetConfig{Extension: "x"}, agents)

	if len(items) != 0 {
		t.Fatalf("expected 0 items (converted output in sync), got %+v", items)
	}
}

func TestComputeAgentTargetDiff_ExtensionOutputOutdated(t *testing.T) {
	targetDir, agents := extensionTargetFixture(t)
	os.WriteFile(agents[0].AbsPath, []byte("# Reviewer v2"), 0644)

	extensionsDir := t.TempDir()
	writeExtension(t, extensionsDir, "x")
	items := computeAgentTargetDiff("codex", targetDir, t.TempDir(), extensionsDir, config.ResourceTargetConfig{Extension: "x"}, agents)

	if len(items) != 1 || items[0].Action != "link" || items[0].Skill != "reviewer.toml" || items[0].Source != "reviewer.md" {
		t.Fatalf("expected 1 link item, got %+v", items)
	}
}

// uninstalledAgentsSource is an agents source after its last agent was
// uninstalled: the metadata stays, so it is not an empty folder.
func uninstalledAgentsSource(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := install.NewMetadataStore().Save(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

// Sync keeps the entries of an empty agents source, so the diff lists no prune
// and no local file for them.
func TestComputeAgentTargetDiff_EmptySourceKeepsEveryKindOfEntry(t *testing.T) {
	output, _ := extensionTargetFixture(t)
	copied, _ := copiedAgentFixture(t, "copy")
	linked, source := t.TempDir(), t.TempDir()
	if err := os.Symlink(filepath.Join(source, "gone.md"), filepath.Join(linked, "gone.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	extensionsDir := t.TempDir()
	writeExtension(t, extensionsDir, "x")
	for name, tt := range map[string]struct {
		target string
		ac     config.ResourceTargetConfig
	}{
		"output":               {output, config.ResourceTargetConfig{Extension: "x"}},
		"output, no extension": {output, config.ResourceTargetConfig{Mode: "copy"}},
		"copy":                 {copied, config.ResourceTargetConfig{Mode: "copy"}},
		"link":                 {linked, config.ResourceTargetConfig{}},
	} {
		items := computeAgentTargetDiff("claude", tt.target, source, extensionsDir, tt.ac, nil)
		if len(items) != 1 || items[0].Action != "skip" || items[0].Kind != kindAgent || !strings.Contains(items[0].Reason, "kept 1 agent from "+source) {
			t.Errorf("%s: %+v", name, items)
		}
	}
}

func TestComputeAgentTargetDiff_ExtensionOrphanOutput(t *testing.T) {
	targetDir, _ := extensionTargetFixture(t)

	extensionsDir := t.TempDir()
	writeExtension(t, extensionsDir, "x")
	items := computeAgentTargetDiff("codex", targetDir, uninstalledAgentsSource(t), extensionsDir, config.ResourceTargetConfig{Extension: "x"}, nil)

	if len(items) != 1 || items[0].Action != "prune" || items[0].Skill != "reviewer.toml" {
		t.Fatalf("expected prune of reviewer.toml, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_ExcludedAgentIsNotPending(t *testing.T) {
	agents := []resource.DiscoveredResource{
		{FlatName: "helper.md", AbsPath: "/src/helper.md", RelPath: "helper.md"},
	}

	items := computeAgentTargetDiff("claude", t.TempDir(), t.TempDir(), "", config.ResourceTargetConfig{Exclude: []string{"helper*"}}, agents)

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

	items := computeAgentTargetDiff("claude", targetDir, sourceDir, "", config.ResourceTargetConfig{}, nil)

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

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), "", config.ResourceTargetConfig{Mode: "copy"}, agents)

	if len(items) != 0 {
		t.Fatalf("expected an unchanged copy to be in sync, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_CopyContentChanged(t *testing.T) {
	targetDir, agents := copiedAgentFixture(t, "copy")
	os.WriteFile(agents[0].AbsPath, []byte("# Reviewer v2"), 0644)

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), "", config.ResourceTargetConfig{Mode: "copy"}, agents)

	if len(items) != 1 || items[0].Action != "update" || items[0].Reason != "content changed" {
		t.Fatalf("expected the copy to be updated for changed content, got %+v", items)
	}
}

// Copy mode takes over a file with the agent's content and keeps one that differs.
func TestComputeAgentTargetDiff_CopyKeepsTheUsersOwnFile(t *testing.T) {
	targetDir, agents := copiedAgentFixture(t, "copy")
	if err := sync.RemoveManifest(targetDir); err != nil {
		t.Fatal(err)
	}
	ac := config.ResourceTargetConfig{Mode: "copy"}
	if items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), "", ac, agents); len(items) != 0 {
		t.Errorf("same content: items = %+v, want none", items)
	}
	os.WriteFile(filepath.Join(targetDir, agents[0].FlatName), []byte("# Mine"), 0644)
	if items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), "", ac, agents); len(items) != 1 || items[0].Action != "skip" || items[0].Reason != sync.LocalAgentReason {
		t.Errorf("own file: items = %+v, want it kept", items)
	}
}

func TestComputeAgentTargetDiff_CopyReplacesLink(t *testing.T) {
	targetDir, agents := copiedAgentFixture(t, "merge")

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), "", config.ResourceTargetConfig{Mode: "copy"}, agents)

	if len(items) != 1 || items[0].Action != "update" || items[0].Reason != "content changed" {
		t.Fatalf("expected the merge link to be replaced by a copy, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_MergeCopyFallback(t *testing.T) {
	defer sync.SetFileLinksForTest(false)()
	targetDir, agents := copiedAgentFixture(t, "merge")
	os.WriteFile(agents[0].AbsPath, []byte("# Reviewer v2"), 0644)

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), "", config.ResourceTargetConfig{}, agents)

	if len(items) != 1 || items[0].Action != "update" || items[0].Reason != "content changed" {
		t.Fatalf("expected the tracked fallback copy to be updated, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_MergeRelinksFallbackCopy(t *testing.T) {
	restore := sync.SetFileLinksForTest(false)
	targetDir, agents := copiedAgentFixture(t, "merge")
	restore()

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), "", config.ResourceTargetConfig{}, agents)

	if len(items) != 1 || items[0].Action != "update" || items[0].Reason != sync.CopyToLinkReason {
		t.Fatalf("expected the tracked copy to be relinked, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_CopyOfRemovedAgentIsPruned(t *testing.T) {
	targetDir, _ := copiedAgentFixture(t, "copy")

	items := computeAgentTargetDiff("claude", targetDir, uninstalledAgentsSource(t), "", config.ResourceTargetConfig{Mode: "copy"}, nil)

	if len(items) != 1 || items[0].Action != "prune" {
		t.Fatalf("expected sync's prune of the removed agent's copy, got %+v", items)
	}

	// The same tracked file belongs to a converted extra when it has a source directory.
	m, err := sync.ReadManifest(targetDir)
	if err != nil {
		t.Fatal(err)
	}
	m.SourceDirs = map[string]string{"reviewer.md": t.TempDir()}
	if err := sync.WriteManifest(targetDir, m); err != nil {
		t.Fatal(err)
	}
	if got := computeAgentTargetDiff("claude", targetDir, t.TempDir(), "", config.ResourceTargetConfig{Mode: "copy"}, nil); len(got) != 0 {
		t.Fatalf("converted extra appeared in agent diff: %+v", got)
	}
}

func TestComputeAgentTargetDiff_FallbackCopyOfRemovedAgentIsPruned(t *testing.T) {
	restore := sync.SetFileLinksForTest(false)
	targetDir, _ := copiedAgentFixture(t, "merge")
	restore()

	items := computeAgentTargetDiff("claude", targetDir, uninstalledAgentsSource(t), "", config.ResourceTargetConfig{}, nil)

	if len(items) != 1 || items[0].Action != "prune" {
		t.Fatalf("expected merge sync's prune of the removed agent's copy, got %+v", items)
	}
}

func TestComputeAgentTargetDiff_EditedCopyOfRemovedAgentStaysLocal(t *testing.T) {
	targetDir, agents := copiedAgentFixture(t, "copy")
	os.WriteFile(filepath.Join(targetDir, agents[0].FlatName), []byte("# my edits"), 0644)

	items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), "", config.ResourceTargetConfig{Mode: "copy"}, nil)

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

	items := computeAgentTargetDiff("claude", targetDir, srcDir, "", config.ResourceTargetConfig{Mode: "copy"}, agents)

	pruned := slices.ContainsFunc(items, func(i diffItem) bool { return i.Skill == "reviewer.toml" && i.Action == "prune" })
	if !pruned {
		t.Fatalf("expected sync's prune of the converted output, got %+v", items)
	}
}

func TestDiff_LeftoverFolderLinkIsOneChange(t *testing.T) {
	source, target := t.TempDir(), filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(filepath.Join(source, "a.md"), []byte("# A"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(source, target); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	if items := computeAgentTargetDiff("claude", target, source, "", config.ResourceTargetConfig{Mode: "copy"}, nil); len(items) != 1 || items[0].Action != "update" {
		t.Errorf("agents: want one update, got %+v", items)
	}
	if items := buildExtrasDiffItems([]string{"a.md"}, source, "copy", config.ExtraTargetConfig{Path: target}, nil); len(items) != 1 || items[0].File != "target" {
		t.Errorf("extras: want one update, got %+v", items)
	}
}

// A symlink mode target that still has a folder of its own is not in sync.
func TestComputeAgentTargetDiff_FolderNotLinkedYet(t *testing.T) {
	targetDir, sourceDir := t.TempDir(), t.TempDir()
	ac := config.ResourceTargetConfig{Mode: "symlink"}
	if items := computeAgentTargetDiff("claude", targetDir, sourceDir, "", ac, nil); len(items) != 1 || items[0].Action != "link" {
		t.Errorf("empty folder: items = %+v, want one link", items)
	}
	if err := os.WriteFile(filepath.Join(targetDir, "mine.md"), []byte("own"), 0o644); err != nil {
		t.Fatal(err)
	}
	if items := computeAgentTargetDiff("claude", targetDir, sourceDir, "", ac, nil); len(items) != 1 || items[0].Action != "skip" {
		t.Errorf("folder with a local file: items = %+v, want one skip", items)
	}

	// Once linked, the source's own files are not local copies.
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: filepath.Join(sourceDir, "tutor.md")}}
	if err := os.WriteFile(agents[0].AbsPath, []byte("# Tutor"), 0o644); err != nil {
		t.Fatal(err)
	}
	for source, want := range map[string]int{sourceDir: 0, t.TempDir(): 1} {
		link := filepath.Join(t.TempDir(), "agents")
		if err := os.Symlink(source, link); err != nil {
			t.Skipf("cannot create a link: %v", err)
		}
		if items := computeAgentTargetDiff("claude", link, sourceDir, "", ac, agents); len(items) != want {
			t.Errorf("link to %s: items = %+v, want %d", source, items, want)
		} else if want == 1 && (items[0].Action != "skip" || items[0].Reason != sync.ForeignAgentLinkReason) {
			t.Errorf("link to another folder: items = %+v, want it kept", items)
		}
	}
}

// A file that the disk also finds under the agent's name, as after a rename that
// only changes case, is the agent's copy, not a file of the user's to collect.
// Two hard links stand in for that where the disk tells case apart.
func TestComputeAgentTargetDiff_RenameThatOnlyChangesCase(t *testing.T) {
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

	if items := computeAgentTargetDiff("claude", tgt, src, "", config.ResourceTargetConfig{Mode: "copy"}, agents); len(items) != 0 {
		t.Errorf("diff = %+v, want none", items)
	}
}

func TestComputeAgentTargetDiff_FlatNameCollision(t *testing.T) {
	agents := []resource.DiscoveredResource{
		{FlatName: "team__guide.md", RelPath: "team/guide.md"},
		{FlatName: "team__guide.md", RelPath: "team__guide.md"},
	}
	items := computeAgentTargetDiff("claude", t.TempDir(), t.TempDir(), "", config.ResourceTargetConfig{}, agents)
	if len(items) != 1 || items[0].Action != "kept" || !strings.Contains(items[0].Reason, "team/guide.md") {
		t.Fatalf("expected a collision diagnostic: %+v", items)
	}
	target := config.TargetConfig{Agents: &config.ResourceTargetConfig{Mode: "copy"}}
	if _, err := agentCopyChanges("claude", target, t.TempDir(), "team__guide.md", agents); err == nil {
		t.Fatal("copy changes selected one of two conflicting sources")
	}
}

func TestComputeAgentTargetDiff_ExtensionUnavailable(t *testing.T) {
	targetDir, agents := extensionTargetFixture(t)
	dir := t.TempDir()
	_, err := sync.ResolveExtensionSpec("x", dir)
	for _, agents := range [][]resource.DiscoveredResource{agents, nil} {
		items := computeAgentTargetDiff("codex", targetDir, t.TempDir(), dir, config.ResourceTargetConfig{Extension: "x"}, agents)
		if len(items) != 1 || items[0].Kind != kindAgent || items[0].Action != "kept" || items[0].Skill != "(agent extension)" || items[0].Reason != "extension unavailable: "+err.Error() {
			t.Errorf("expected one kept agent, got %+v", items)
		}
	}
	noAgentsFolder := filepath.Join(t.TempDir(), "agents")
	if items := computeAgentTargetDiff("codex", t.TempDir(), noAgentsFolder, dir, config.ResourceTargetConfig{Extension: "x"}, nil); len(items) != 0 {
		t.Errorf("without an agents folder: %+v; want none", items)
	}
}

func TestComputeAgentTargetDiff_FolderInPlaceOfAnAgent(t *testing.T) {
	targetDir, extensionsDir := t.TempDir(), t.TempDir()
	dir := filepath.Join(targetDir, "a.md")
	if err := errors.Join(os.Mkdir(dir, 0755), os.WriteFile(filepath.Join(extensionsDir, "x"), []byte("#!/bin/sh\ncat\n"), 0755)); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "a.md", RelPath: "a.md", AbsPath: filepath.Join(t.TempDir(), "a.md")}}
	check := func(extension, reason string) {
		t.Helper()
		items := computeAgentTargetDiff("claude", targetDir, t.TempDir(), extensionsDir, config.ResourceTargetConfig{Extension: extension}, agents)
		if len(items) != 1 || items[0].Action != "skip" || items[0].Reason != reason {
			t.Errorf("extension %q: got %+v, want %q", extension, items, reason)
		}
	}
	check("", sync.LocalAgentReason) // --force replaces an empty folder
	if err := os.WriteFile(filepath.Join(dir, "mine.txt"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	check("", sync.FolderBlocksReason)
	check("x", sync.FolderBlocksReason)
}
