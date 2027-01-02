package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	if len(copyMode.items) != 1 || copyMode.items[0].action != "remove" || copyMode.items[0].name != "stale.md" {
		t.Errorf("copy mode should prune only the previous merge link, got %+v", copyMode.items)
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

// Sync keeps the converted files of an empty agents source, also after the
// extension was removed from the target.
func TestComputeAgentDiff_EmptySourceKeepsConvertedFiles(t *testing.T) {
	srcDir, targetDir := t.TempDir(), t.TempDir()
	file := filepath.Join(srcDir, "gone.md")
	if err := os.WriteFile(file, []byte("# Gone"), 0644); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "gone.md", AbsPath: file, RelPath: "gone.md"}}
	spec := &sync.ExtensionSpec{Run: []string{"cat"}, Dir: srcDir, Name: "x", OutputExt: "toml"}
	if _, err := sync.SyncAgentsTransform(agents, srcDir, targetDir, "copy", spec, false, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	extensionsDir := agentTestExtensions(t)
	for _, ac := range []config.ResourceTargetConfig{{Extension: "x"}, {Mode: "copy"}} {
		r := computeAgentDiff("claude", targetDir, srcDir, extensionsDir, ac, nil)
		if r.syncCount != 0 || len(r.items) != 1 || r.items[0].name != sync.EmptySourceRow {
			t.Errorf("%+v: %+v", ac, r.items)
		}
	}
}

func TestCategorizeItems_ListsEachEmptySourceFolderOnItsOwn(t *testing.T) {
	cats := categorizeItems([]copyDiffEntry{
		{action: "skip", name: sync.EmptySourceRow, reason: "kept 1 skill from /s"},
		{action: "skip", name: sync.EmptySourceRow, reason: "kept 1 agent from /a", kind: "agent"},
	})
	if len(cats) != 2 || cats[0].names[0] == cats[1].names[0] {
		t.Errorf("%+v", cats)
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

	// The same tracked file belongs to a converted extra when it has a source directory.
	m, err := sync.ReadManifest(targetDir)
	if err != nil {
		t.Fatal(err)
	}
	m.SourceDirs = map[string]string{"reviewer.md": t.TempDir()}
	if err := sync.WriteManifest(targetDir, m); err != nil {
		t.Fatal(err)
	}
	if got := computeAgentDiff("claude", targetDir, srcDir, "", config.ResourceTargetConfig{Mode: "copy"}, nil).items; len(got) != 0 {
		t.Fatalf("converted extra appeared in agent diff: %+v", got)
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

// Through a leftover folder link the source's own files must not count as local
// agents, which the diff offers to collect.
func TestComputeAgentDiff_LeftoverFolderLinkIsOneChange(t *testing.T) {
	src, target := t.TempDir(), filepath.Join(t.TempDir(), "agents")
	writeTestFile(t, src, "a.md", "# A")
	if err := os.Symlink(src, target); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	r := computeAgentDiff("claude", target, src, "", config.ResourceTargetConfig{Mode: "copy"}, nil)
	if r.synced || r.localCount != 0 || r.syncCount != 1 || len(r.items) != 1 {
		t.Errorf("want one change for the folder, got %+v", r)
	}

	var next diffNext
	captureStdout(t, func() { renderDiffGroup(r, diffRenderOpts{}, &next, 10) })
	if !next.agents {
		t.Error("the change should suggest skillshare sync agents")
	}
}

// Collect leaves a disabled agent's file in the target alone, so the diff must
// not offer it as local only.
func TestComputeAgentDiff_DisabledAgentIsNotLocalOnly(t *testing.T) {
	src, target := t.TempDir(), t.TempDir()
	writeTestFile(t, src, "tutor.md", "# Tutor")
	writeTestFile(t, src, ".agentignore", "tutor.md\n")
	writeTestFile(t, target, "tutor.md", "# Local tutor")
	writeTestFile(t, target, "mine.md", "# Mine")

	r := computeAgentDiff("claude", target, src, "", config.ResourceTargetConfig{}, nil)

	if r.localCount != 1 || len(r.items) != 1 || r.items[0].name != "mine.md" {
		t.Errorf("listed %+v, want only mine.md", r.items)
	}
}

func TestComputeAgentDiff_FlatNameCollision(t *testing.T) {
	agents := []resource.DiscoveredResource{
		{FlatName: "team__guide.md", RelPath: "team/guide.md"},
		{FlatName: "team__guide.md", RelPath: "team__guide.md"},
	}
	r := computeAgentDiff("claude", t.TempDir(), t.TempDir(), "", config.ResourceTargetConfig{Mode: "copy"}, agents)
	if r.inSync() || r.synced || r.mode != "copy" || len(r.items) != 1 || r.items[0].action != "skip" || r.items[0].reason == "" {
		t.Fatalf("expected a collision diagnostic: %+v", r)
	}
}

func TestAgentFlatNameCollisionAfterConversion(t *testing.T) {
	ext := t.TempDir()
	if err := os.WriteFile(filepath.Join(ext, "extension.yaml"), []byte("run: [cat]\noutput_ext: toml\n"), 0644); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{
		{FlatName: "team__guide.MD", RelPath: "team/guide.MD"},
		{FlatName: "team__guide.md", RelPath: "team__guide.md"},
	}
	ac := config.ResourceTargetConfig{Path: t.TempDir(), Mode: "copy", Extension: ext}
	source := t.TempDir()
	r := computeAgentDiff("codex", ac.Path, source, "", ac, agents)
	if len(r.items) != 1 || r.items[0].name != "team__guide.toml" || r.inSync() {
		t.Fatalf("converted conflict: %+v", r)
	}
	result := &doctorResult{}
	checkAgentTargetInline("codex", "", config.TargetConfig{Agents: &ac}, nil, source, agents, result, func(_, _, _ string) {})
	if result.errors != 1 || len(result.checks) != 1 || !strings.Contains(result.checks[0].Message, "team__guide.toml") {
		t.Fatalf("doctor missed converted conflict: %+v", result.checks)
	}
}

func TestRenderGroupedDiffs_CountsEmptyAndUnreadableSourceFolders(t *testing.T) {
	out := captureStdout(t, func() {
		renderGroupedDiffs([]targetDiffResult{{name: "claude", items: []copyDiffEntry{
			{action: "skip", name: sync.EmptySourceRow, reason: "kept 1 skill from /s/a, which is empty"},
			{action: "skip", name: sync.UnreadableSourceRow, reason: "kept 1 skill from /s/b, which cannot be read"},
		}}}, nil, diffRenderOpts{})
	})
	if !strings.Contains(out, "1 with an empty source folder") || !strings.Contains(out, "1 with a source folder that cannot be read") {
		t.Errorf("got:\n%s", out)
	}
}

func TestRenderGroupedDiffs_AgentPatchAndStat(t *testing.T) {
	srcDir, targetDir := t.TempDir(), t.TempDir()
	nestedDir := filepath.Join(srcDir, "team")
	if err := os.MkdirAll(nestedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	srcFile := filepath.Join(nestedDir, "guide.md")
	if err := os.WriteFile(srcFile, []byte("# Guide\nsource line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "team__guide.md", AbsPath: srcFile, RelPath: "team/guide.md"}}
	ac := config.ResourceTargetConfig{Mode: "copy"}
	if _, err := sync.SyncAgents(agents, srcDir, targetDir, "copy", false, false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(targetDir, "team__guide.md"), []byte("# Guide\ntarget line\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	r := computeAgentDiff("claude", targetDir, srcDir, "", ac, agents)
	if len(r.items) != 1 || r.items[0].action != "modify" {
		t.Fatalf("expected 1 modified agent item, got %+v", r.items)
	}

	out := captureStdout(t, func() {
		renderGroupedDiffs([]targetDiffResult{r}, nil, diffRenderOpts{showPatch: true, noTUI: true})
	})
	for _, want := range []string{"--- team__guide.md", "- target line", "+ source line"} {
		if !strings.Contains(out, want) {
			t.Errorf("--patch output missing %q:\n%s", want, out)
		}
	}

	msg := expandDiffCmd(&r.items[0])().(diffExpandMsg)
	if !strings.Contains(msg.diff, "- target line") || !strings.Contains(msg.diff, "+ source line") {
		t.Errorf("TUI expandDiffCmd missing diff lines:\n%s", msg.diff)
	}
}

func TestAgentPatchPerTarget(t *testing.T) {
	src := filepath.Join(t.TempDir(), "guide.md")
	if err := os.WriteFile(src, []byte("source\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var results []targetDiffResult
	for _, name := range []string{"claude", "codex"} {
		dst := filepath.Join(t.TempDir(), "guide.md")
		if err := os.WriteFile(dst, []byte(name+" copy\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		results = append(results, targetDiffResult{name: name, syncCount: 1, items: []copyDiffEntry{{
			action: "modify", kind: "agent", name: "guide.md", reason: "content changed", isSync: true, srcDir: src, dstDir: dst,
		}}})
	}
	out := captureStdout(t, func() {
		renderGroupedDiffs(results, nil, diffRenderOpts{showPatch: true, noTUI: true})
	})
	if !strings.Contains(out, "- claude copy") || !strings.Contains(out, "- codex copy") {
		t.Fatalf("missing target-specific patch:\n%s", out)
	}

	for i := range results {
		item := &results[i].items[0]
		item.action, item.reason, item.srcDir = "remove", "orphan copy", ""
		item.files = nil
	}
	out = captureStdout(t, func() {
		renderGroupedDiffs(results, nil, diffRenderOpts{showStat: true, noTUI: true})
	})
	if !strings.Contains(out, "(12 bytes)") || !strings.Contains(out, "(11 bytes)") {
		t.Fatalf("missing target-specific sizes:\n%s", out)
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
	noAgentsFolder := filepath.Join(t.TempDir(), "agents")
	if r := computeAgentDiff("codex", t.TempDir(), noAgentsFolder, dir, config.ResourceTargetConfig{Extension: "x"}, nil); !r.inSync() {
		t.Errorf("without an agents folder: %+v; want in sync", r.items)
	}
}

func TestComputeAgentDiff_FolderInPlaceOfAnAgent(t *testing.T) {
	targetDir, srcDir, extensionsDir := t.TempDir(), t.TempDir(), t.TempDir()
	writeTestFile(t, extensionsDir, "x", "#!/bin/sh\ncat\n")
	writeTestFile(t, srcDir, "a.md", "a")
	dir := filepath.Join(targetDir, "a.md")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "a.md", RelPath: "a.md", AbsPath: filepath.Join(srcDir, "a.md")}}
	diff := func(extension string) targetDiffResult {
		return computeAgentDiff("claude", targetDir, srcDir, extensionsDir, config.ResourceTargetConfig{Extension: extension}, agents)
	}
	if r := diff(""); r.synced || len(r.items) != 1 || r.items[0].reason != sync.LocalAgentReason {
		t.Errorf("want the empty folder kept unless forced, got %+v", r)
	}
	writeTestFile(t, dir, "mine.txt", "")
	for _, extension := range []string{"", "x"} {
		if r := diff(extension); r.synced || r.inSync() || r.syncCount != 0 || len(r.items) != 1 || r.items[0].reason != sync.FolderBlocksReason {
			t.Errorf("extension %q: want a.md blocked and nothing for sync to do, got %+v", extension, r)
		}
	}
}

func TestComputeAgentDiff_ExtensionPrunesPreviousMergeLink(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "paused.md"), []byte("paused"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(source, "paused.md"), filepath.Join(target, "paused.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	diff := computeAgentDiff("codex", target, source, agentTestExtensions(t), config.ResourceTargetConfig{Mode: "copy", Extension: "x"}, nil)
	if len(diff.items) != 1 || diff.items[0].name != "paused.md" || diff.items[0].action != "remove" {
		t.Fatalf("expected stale link removal, got %+v", diff.items)
	}
}
