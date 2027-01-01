package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/sync"
)

func TestDiffMergeRelativeLinkThroughTargetAlias(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
	writeTestFile(t, filepath.Join(source, "alpha"), "SKILL.md", "---\nname: alpha\n---\n")
	physical := filepath.Join(root, "physical", "nested")
	if err := os.MkdirAll(physical, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(physical, target); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := sync.SyncTargetMerge("test", config.TargetConfig{Path: target, Mode: "merge"}, source, false, false, root); err != nil {
		t.Fatal(err)
	}
	var result targetDiffResult
	collectMergeDiff(&result, target, source, map[string]bool{"alpha": true}, map[string]string{"alpha": filepath.Join(source, "alpha")}, nil, nil)
	if len(result.items) != 0 {
		t.Fatalf("synced link reported by diff: %+v", result.items)
	}
}

func TestDiffMergeAbsoluteLinkToSourceAlias(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	skill := filepath.Join(source, "alpha")
	writeTestFile(t, skill, "SKILL.md", "---\nname: alpha\n---\n")
	alias := filepath.Join(t.TempDir(), "source")
	if err := os.Symlink(source, alias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(alias, "alpha"), filepath.Join(target, "alpha")); err != nil {
		t.Fatal(err)
	}
	if err := sync.WriteManifest(target, &sync.Manifest{Managed: map[string]string{"alpha": "symlink"}}); err != nil {
		t.Fatal(err)
	}
	var result targetDiffResult
	collectMergeDiff(&result, target, source, map[string]bool{"alpha": true}, map[string]string{"alpha": skill}, nil, nil)
	if len(result.items) != 0 {
		t.Fatalf("source alias reported by diff: %+v", result.items)
	}
}

func TestRenderFileStat(t *testing.T) {
	files := []fileDiffEntry{
		{RelPath: "new.md", Action: "add", SrcSize: 100},
		{RelPath: "changed.md", Action: "modify", DstSize: 200, SrcSize: 250},
		{RelPath: "removed.md", Action: "delete", DstSize: 50},
	}

	result := renderFileStat(files)

	if !strings.Contains(result, "+ new.md (100 bytes)") {
		t.Errorf("expected add line for new.md, got:\n%s", result)
	}
	if !strings.Contains(result, "~ changed.md (200") {
		t.Errorf("expected modify line for changed.md, got:\n%s", result)
	}
	if !strings.Contains(result, "- removed.md (50 bytes)") {
		t.Errorf("expected delete line for removed.md, got:\n%s", result)
	}
}

// writeTestFile creates a file relative to dir with the given content.
func writeTestFile(t *testing.T, dir, relPath, content string) {
	t.Helper()
	full := filepath.Join(dir, relPath)
	parent := filepath.Dir(full)
	if err := os.MkdirAll(parent, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

// Sync keeps another tool's link on a skill's name, so diff lists it as a
// local override instead of reporting the target in sync or a skill to add.
func TestDiffListsLinkFromAnotherToolAsOverride(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	skill := filepath.Join(source, "alpha")
	if err := os.MkdirAll(skill, 0o755); err != nil {
		t.Fatal(err)
	}
	// Broken, so a check that follows the link would see nothing there.
	if err := os.Symlink(filepath.Join(t.TempDir(), "gone"), filepath.Join(target, "alpha")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	resolved := []sync.ResolvedTargetSkill{{Skill: sync.DiscoveredSkill{SourcePath: skill, FlatName: "alpha"}, TargetName: "alpha"}}
	names := map[string]bool{"alpha": true}
	manifest, _ := sync.ReadManifest(target)

	var merge, copyMode targetDiffResult
	collectMergeDiff(&merge, target, source, names, map[string]string{"alpha": skill}, nil, nil)
	collectCopyDiff(&copyMode, "claude", target, source, resolved, names, nil, manifest, nil, nil)

	for mode, r := range map[string]targetDiffResult{"merge": merge, "copy": copyMode} {
		cats := categorizeItems(r.items)
		if len(cats) != 1 || cats[0].kind != "override" {
			t.Errorf("%s: want one local override, got items %+v", mode, r.items)
		}
	}
}

func TestDiffMergePrunesUnselectedCopy(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	writeTestFile(t, filepath.Join(source, "other"), "SKILL.md", "# other")
	copyDir := filepath.Join(target, "alpha")
	writeTestFile(t, copyDir, "SKILL.md", "# alpha")
	checksum, err := sync.DirChecksum(copyDir)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, target, "beta", "regular file")
	if err := sync.WriteManifest(target, &sync.Manifest{Managed: map[string]string{"alpha": checksum, "beta": checksum}}); err != nil {
		t.Fatal(err)
	}

	var r targetDiffResult
	collectMergeDiff(&r, target, source, nil, nil, nil, nil)
	if len(r.items) != 1 || r.items[0].name != "alpha" || r.items[0].reason != "orphan (will be pruned)" || r.syncCount != 1 {
		t.Fatalf("items = %+v syncCount = %d, want one prune", r.items, r.syncCount)
	}
}

func TestDiffEditedOrphanCopy(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	writeTestFile(t, filepath.Join(source, "other"), "SKILL.md", "# other")
	dir := filepath.Join(target, "alpha")
	writeTestFile(t, dir, "SKILL.md", "# alpha")
	sum, err := sync.DirChecksum(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "SKILL.md", "# local")
	manifest := &sync.Manifest{Managed: map[string]string{"alpha": sum}}
	if err := sync.WriteManifest(target, manifest); err != nil {
		t.Fatal(err)
	}
	var copyMode, merge targetDiffResult
	collectCopyDiff(&copyMode, "claude", target, source, nil, nil, nil, manifest, nil, nil)
	collectMergeDiff(&merge, target, source, nil, nil, nil, nil)
	for mode, r := range map[string]targetDiffResult{"copy": copyMode, "merge": merge} {
		if len(r.items) != 1 || r.items[0].action != "skip" || r.items[0].reason != sync.EditedRemovalReason || r.syncCount != 0 {
			t.Fatalf("%s: unexpected diff: %+v", mode, r)
		}
	}
}

// A copy made under ignore: ["!.DS_Store"] holds .DS_Store; merge sync still
// recognizes it as copy mode's copy and replaces it, so diff says so.
func TestDiffMergeModeCopyWithReincludedDefaultIsReplacedWithLink(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	skill, copyDir := filepath.Join(source, "alpha"), filepath.Join(target, "alpha")
	for _, dir := range []string{skill, copyDir} {
		writeTestFile(t, dir, "SKILL.md", "# alpha")
		writeTestFile(t, dir, ".DS_Store", "finder")
	}
	patterns := sync.EffectiveFileIgnorePatterns([]string{"!.DS_Store"})
	checksum, err := sync.DirChecksumWithIgnore(skill, patterns)
	if err != nil {
		t.Fatal(err)
	}
	if err := sync.WriteManifest(target, &sync.Manifest{Managed: map[string]string{"alpha": checksum}}); err != nil {
		t.Fatal(err)
	}

	var r targetDiffResult
	collectMergeDiff(&r, target, source, map[string]bool{"alpha": true}, map[string]string{"alpha": skill}, nil, patterns)

	if len(r.items) != 1 || r.items[0].reason != sync.CopyToLinkReason {
		t.Fatalf("items = %+v, want the copy replaced with a link", r.items)
	}
}

// Sync to copy or merge replaces a link to the source with an empty folder, so
// diff lists every selected skill as new and does not compare the source with
// itself through the link. Symlink mode keeps the link and is in sync.
func TestDiffTargetLinkedToSource(t *testing.T) {
	source := t.TempDir()
	for _, name := range []string{"notes", "red/plan", "diary"} {
		writeTestFile(t, filepath.Join(source, name), "SKILL.md", "---\nname: "+filepath.Base(name)+"\n---\n")
	}
	target := filepath.Join(t.TempDir(), "skills")
	if err := os.Symlink(source, target); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	discovered, err := sync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	tc := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Exclude: []string{"diary"}}}
	resolution, err := sync.ResolveTargetSkillsForTarget("claude", tc.SkillsConfig(), discovered)
	if err != nil {
		t.Fatal(err)
	}

	for mode, want := range map[string][]string{"symlink": nil, "merge": {"notes", "red__plan"}, "copy": {"notes", "red__plan"}} {
		r := collectTargetDiff("claude", tc, source, mode, resolution, sync.DefaultFileIgnorePatterns(), false, nil)
		var got []string
		for _, item := range r.items {
			got = append(got, item.name)
			item.ensureFiles()
			if item.action != "add" || item.reason != "source only" || len(item.files) != 1 || item.files[0].Action != "add" {
				t.Errorf("%s: item = %+v, want a new skill with its file added", mode, item)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, want) || r.mode != mode || r.syncCount != len(want) || r.inSync() != (len(want) == 0) || !r.dstMtime.IsZero() {
			t.Errorf("%s: result = %+v, want %v to sync", mode, r, want)
		}
	}
}

// A file ignore: keeps out of the copy does not move "source changed".
func TestCopiedMtimeLeavesOutIgnoredFiles(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, dir, "SKILL.md", "# a")
	writeTestFile(t, dir, "notes.md", "later")
	skillTime := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(filepath.Join(dir, "SKILL.md"), skillTime, skillTime); err != nil {
		t.Fatal(err)
	}

	if got := copiedMtime(dir, sync.EffectiveFileIgnorePatterns([]string{"notes.md"})); !got.Equal(skillTime) {
		t.Errorf("copiedMtime = %v, want SKILL.md's %v", got, skillTime)
	}
}

// In merge mode sync prunes a link whose skill left the source, so diff lists
// it. A live link to another location is kept, so diff says nothing about it.
func TestDiffListsOrphanLinkThatSyncPrunes(t *testing.T) {
	source, target, other := t.TempDir(), t.TempDir(), t.TempDir()
	writeTestFile(t, source, "README.md", "not a skill")
	if err := os.Symlink(filepath.Join(source, "removed"), filepath.Join(target, "removed")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(other, filepath.Join(target, "theirs")); err != nil {
		t.Fatal(err)
	}
	if err := sync.WriteManifest(target, &sync.Manifest{Managed: map[string]string{"removed": "symlink"}}); err != nil {
		t.Fatal(err)
	}

	var r targetDiffResult
	collectMergeDiff(&r, target, source, map[string]bool{}, map[string]string{}, nil, nil)

	if len(r.items) != 1 || r.items[0].name != "removed" || r.items[0].action != "remove" || !r.items[0].isSync || r.syncCount != 1 {
		t.Fatalf("items = %+v syncCount = %d, want only the orphan link listed as a sync change", r.items, r.syncCount)
	}
	if cats := categorizeItems(r.items); len(cats) != 1 || cats[0].kind != "orphan" {
		t.Errorf("want one orphan category, got %+v", cats)
	}

	writeTestFile(t, target, "notes/SKILL.md", "edited")
	writeTestFile(t, source, ".skillignore", "notes\n")
	if err := sync.WriteManifest(target, &sync.Manifest{Managed: map[string]string{"notes": "symlink"}}); err != nil {
		t.Fatal(err)
	}
	var edited targetDiffResult
	collectMergeDiff(&edited, target, source, map[string]bool{}, map[string]string{}, nil, nil)
	if edited.syncCount != 2 || len(edited.items) != 2 {
		t.Errorf("items = %+v, want both the removed link and disabled folder pruned", edited.items)
	}
}

// Both modes list the same entries no source skill maps to: a folder holding a
// skill, which collect takes, and another tool's skill, which it leaves alone.
// A folder without SKILL.md and a plain file are not skills.
func TestDiffListsLocalSkillsAndAnotherToolsSkill(t *testing.T) {
	source, target, other := t.TempDir(), t.TempDir(), t.TempDir()
	for _, dir := range []string{filepath.Join(target, "mine"), filepath.Join(target, "mlops", "axolotl"), filepath.Join(other, "ext")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(target, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "readme.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(other, "ext"), filepath.Join(target, "ext")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	manifest, _ := sync.ReadManifest(target)

	var merge, copyMode targetDiffResult
	collectMergeDiff(&merge, target, source, map[string]bool{}, map[string]string{}, nil, nil)
	collectCopyDiff(&copyMode, "claude", target, source, nil, map[string]bool{}, nil, manifest, nil, nil)

	manifest.Managed["ext"] = "checksum"
	var replaced targetDiffResult
	collectCopyDiff(&replaced, "claude", target, source, nil, map[string]bool{}, nil, manifest, nil, nil)

	for mode, r := range map[string]targetDiffResult{"merge": merge, "copy": copyMode, "replaced copy": replaced} {
		got := map[string][]string{}
		for _, cat := range categorizeItems(r.items) {
			got[cat.kind] = cat.names
		}
		slices.Sort(got["local"])
		if r.syncCount != 0 || len(got) != 2 || !slices.Equal(got["local"], []string{"mine", "mlops__axolotl"}) || strings.Join(got["foreign"], ",") != "ext" || r.localCount != 2 {
			t.Errorf("%s: categories %v, local count %d; want local [mine mlops__axolotl], foreign [ext], count 2", mode, got, r.localCount)
		}
	}
}

func TestDiffPrefixedCopy(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	skill := sync.ResolvedTargetSkill{
		Skill: sync.DiscoveredSkill{SourcePath: src}, SkillName: "notes",
		TargetName: "library-notes", Naming: "prefixed",
	}
	const raw = "---\nname: notes\n---\nbefore\n"
	const generated = "---\nname: library-notes\n---\nbefore\n"
	writeTestFile(t, src, "SKILL.md", raw)
	writeTestFile(t, src, "reference.md", "after\n")
	preview := func(dst string) targetDiffResult {
		t.Helper()
		resolution := &sync.TargetSkillResolution{Skills: []sync.ResolvedTargetSkill{skill}}
		result := collectTargetDiff("test", config.TargetConfig{Path: dst, Mode: "copy"}, src, "copy", resolution, nil, false, nil)
		if len(result.items) != 1 {
			t.Fatalf("unexpected entries: %+v", result.items)
		}
		return result
	}
	copyDir := filepath.Join(dst, skill.TargetName)
	writeTestFile(t, copyDir, "SKILL.md", generated)
	writeTestFile(t, copyDir, "reference.md", "before\n")
	result := preview(dst)
	if got := expandDiffCmd(&result.items[0])().(diffExpandMsg); len(got.files) != 1 || got.files[0].RelPath != "reference.md" {
		t.Fatalf("expected only reference.md: %+v", got)
	}
	// Switching from standard naming changes even a byte-identical source and copy.
	writeTestFile(t, copyDir, "SKILL.md", raw)
	result = preview(dst)
	patch := captureStdout(t, func() {
		renderDiffGroup(result, diffRenderOpts{showPatch: true}, &diffNext{}, 12)
	})
	if !strings.Contains(patch, "+ name: library-notes") {
		t.Fatalf("missing generated name in patch: %s", patch)
	}
	got := expandDiffCmd(&result.items[0])().(diffExpandMsg)
	if len(got.files) != 2 || got.files[0].SrcSize != int64(len(generated)) || !strings.Contains(got.diff, "+ name: library-notes") {
		t.Fatalf("missing generated name or size: %+v", got)
	}

	// Sync turns a link to this skill into a copy, and --force any other link, so
	// both show the new name:.
	for _, dir := range []string{src, copyDir} {
		target := t.TempDir()
		if err := os.Symlink(dir, filepath.Join(target, skill.TargetName)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		result := preview(target)
		got := expandDiffCmd(&result.items[0])().(diffExpandMsg)
		if !strings.Contains(got.diff, "+ name: library-notes") {
			t.Fatalf("link to %s: missing generated name: %+v", dir, got)
		}
		// Only SKILL.md is rewritten; the other file is the same through the link.
		if dir == src && len(got.files) != 1 {
			t.Fatalf("source link: expected only SKILL.md: %+v", got)
		}
	}
}

func TestCopyDiffBrokenLinkHoldsOrphans(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeTestFile(t, src, "broken/SKILL.md", "# Broken")
	writeTestFile(t, dst, "old/SKILL.md", "# Old")
	if err := os.Symlink("missing", filepath.Join(src, "broken", "link")); err != nil {
		t.Skip(err)
	}
	sum, err := sync.DirChecksum(filepath.Join(dst, "old"))
	if err != nil {
		t.Fatal(err)
	}
	m := &sync.Manifest{Managed: map[string]string{"old": sum}}
	resolved := []sync.ResolvedTargetSkill{{TargetName: "broken", Skill: sync.DiscoveredSkill{SourcePath: filepath.Join(src, "broken"), FlatName: "broken"}}}
	var r targetDiffResult
	collectCopyDiff(&r, "claude", dst, src, resolved, map[string]bool{"broken": true}, nil, m, nil, nil)
	if len(r.items) != 2 {
		t.Fatalf("want skipped skill and held orphan: %+v", r.items)
	}
	for _, i := range r.items {
		if i.isSync || i.action != "skip" {
			t.Errorf("unexpected change: %+v", i)
		}
	}
	link := filepath.Join(src, "broken", "link")
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(".", link); err != nil {
		t.Fatal(err)
	}
	r = targetDiffResult{}
	collectCopyDiff(&r, "claude", dst, src, resolved, map[string]bool{"broken": true}, nil, m, nil, nil)
	if r.errMsg == "" || len(r.items) != 0 {
		t.Fatalf("want target error for cycle: %+v", r)
	}
}

func TestDiffSkillJSONIncludesSourcePath(t *testing.T) {
	src := t.TempDir()
	skillDir := filepath.Join(src, "frontend", "vue")
	writeTestFile(t, skillDir, "SKILL.md", "---\nname: vue\n---\n# Vue\n")

	for _, mode := range []string{"merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			dst := t.TempDir()
			resolution := &sync.TargetSkillResolution{
				Skills: []sync.ResolvedTargetSkill{{
					Skill: sync.DiscoveredSkill{
						SourcePath: skillDir,
						RelPath:    "frontend/vue",
						FlatName:   "frontend__vue",
					},
					TargetName: "vue",
					Naming:     "standard",
				}},
			}
			result := collectTargetDiff("claude", config.TargetConfig{Path: dst, Mode: mode}, src, mode, resolution, nil, false, nil)
			if len(result.items) != 1 {
				t.Fatalf("want 1 item, got %+v", result.items)
			}
			got := diffItemToJSON(result.items[0], "")
			if got.Name != "vue" || got.Source != "frontend/vue" || !got.IsSync {
				t.Fatalf("diffItemToJSON = %+v, want name=vue source=frontend/vue is_sync=true", got)
			}
		})
	}
	t.Run("same name omits source", func(t *testing.T) {
		dst := t.TempDir()
		topDir := filepath.Join(src, "plain")
		writeTestFile(t, topDir, "SKILL.md", "---\nname: plain\n---\n# Plain\n")
		resolution := &sync.TargetSkillResolution{
			Skills: []sync.ResolvedTargetSkill{{
				Skill: sync.DiscoveredSkill{
					SourcePath: topDir,
					RelPath:    "plain",
					FlatName:   "plain",
				},
				TargetName: "plain",
				Naming:     "standard",
			}},
		}
		result := collectTargetDiff("claude", config.TargetConfig{Path: dst, Mode: "merge"}, src, "merge", resolution, nil, false, nil)
		if len(result.items) != 1 {
			t.Fatalf("want 1 item, got %+v", result.items)
		}
		got := diffItemToJSON(result.items[0], "")
		if got.Name != "plain" || got.Source != "" {
			t.Fatalf("diffItemToJSON = %+v, want name=plain source=\"\"", got)
		}
	})
}
