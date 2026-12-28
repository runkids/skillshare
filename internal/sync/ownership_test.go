package sync

// Regression tests: sync and prune must not delete or re-point entries that
// skillshare did not create. Links are made with createLink, so on Windows
// without Developer Mode they are junctions and these tests still run.

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/utils"
)

func dirLink(t *testing.T, link, target string) {
	t.Helper()
	if err := createLink(link, target, false); err != nil {
		t.Fatalf("create link %s -> %s: %v", link, target, err)
	}
}

func recordInManifest(t *testing.T, targetPath, name string) {
	t.Helper()
	m, err := ReadManifest(targetPath)
	if err != nil {
		t.Fatal(err)
	}
	m.Managed[name] = manifestSymlink
	if err := WriteManifest(targetPath, m); err != nil {
		t.Fatal(err)
	}
}

func TestPruneKeepsUnmanagedFoldersWithSkillshareLikeNames(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	names := []string{"team__shared", "_drafts"}
	for _, name := range names {
		writeSkillMD(t, filepath.Join(tgt, name), "---\nname: "+name+"\n---\nmine")
	}

	res, err := PruneOrphanLinks(tgt, src, nil, nil, "test", "", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) != 0 {
		t.Errorf("removed %v; folders skillshare did not create must be kept", res.Removed)
	}
	for _, name := range names {
		if _, err := os.Stat(filepath.Join(tgt, name, "SKILL.md")); err != nil {
			t.Errorf("%s was deleted: %v", name, err)
		}
		if !slices.Contains(res.LocalDirs, name) {
			t.Errorf("%s not reported as a local entry: %v", name, res.LocalDirs)
		}
	}
	if len(res.Warnings) != len(names) {
		t.Errorf("want one warning per kept look-alike, got %v", res.Warnings)
	}
}

func TestPruneForceStillRemovesSkillshareLikeNames(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	writeSkillMD(t, filepath.Join(tgt, "team__old"), "---\nname: old\n---\nold")

	res, err := PruneOrphanLinks(tgt, src, nil, nil, "test", "", false, true)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(res.Removed, "team__old") {
		t.Errorf("--force should remove team__old, removed %v", res.Removed)
	}
}

func TestPruneKeepsBrokenLinkItDidNotCreate(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	gone := filepath.Join(t.TempDir(), "gone")
	if err := os.MkdirAll(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(tgt, "broken-link")
	dirLink(t, link, gone)
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}

	res, err := PruneOrphanLinks(tgt, src, nil, nil, "test", "", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(link); err != nil {
		t.Fatalf("broken link skillshare did not create was removed: %v", err)
	}
	if len(res.Removed) != 0 || len(res.Warnings) != 1 {
		t.Errorf("want kept with one warning, got removed=%v warnings=%v", res.Removed, res.Warnings)
	}
}

func TestPruneOrphanLinkForgetsExternalReplacement(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	link := filepath.Join(tgt, "alpha")
	other := t.TempDir()
	dirLink(t, link, other)
	recordInManifest(t, tgt, "alpha")
	for _, dry := range []bool{true, false} {
		if _, err := PruneOrphanLinks(tgt, src, nil, []string{"alpha"}, "test", "", dry, true); err != nil {
			t.Fatal(err)
		}
		m, err := ReadManifest(tgt)
		if err != nil {
			t.Fatal(err)
		}
		if m.Records("alpha") != dry {
			t.Fatalf("dryRun=%v: unexpected manifest %v", dry, m.Managed)
		}
	}
	if _, err := SyncTargetMerge("test", config.TargetConfig{Path: tgt, Mode: "merge"}, src, false, false, ""); err != nil {
		t.Fatal(err)
	}
	if got, err := utils.ResolveLinkTarget(link); err != nil || !utils.PathsEqual(got, other) {
		t.Fatalf("external replacement lost: %q (%v)", got, err)
	}
}

func TestPruneRemovesBrokenLinkItCreated(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	oldSource := filepath.Join(t.TempDir(), "old-source", "moved")
	if err := os.MkdirAll(oldSource, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(tgt, "moved")
	dirLink(t, link, oldSource)
	recordInManifest(t, tgt, "moved")
	if err := os.RemoveAll(oldSource); err != nil {
		t.Fatal(err)
	}

	res, err := PruneOrphanLinks(tgt, src, nil, nil, "test", "", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(res.Removed, "moved") {
		t.Errorf("a broken link in the manifest should be removed, removed %v", res.Removed)
	}
}

func TestSyncMergeKeepsSameNameLinkFromAnotherTool(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	other := filepath.Join(t.TempDir(), "other-store", "alpha")
	writeSkillMD(t, other, "---\nname: alpha\n---\nanother manager's copy")
	link := filepath.Join(tgt, "alpha")
	dirLink(t, link, other)

	res, err := SyncTargetMerge("test", config.TargetConfig{Path: tgt, Mode: "merge"}, src, false, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(res.Skipped, "alpha") || slices.Contains(res.Updated, "alpha") {
		t.Errorf("want alpha skipped, got skipped=%v updated=%v", res.Skipped, res.Updated)
	}
	if got, err := utils.ResolveLinkTarget(link); err != nil || !utils.PathsEqual(got, other) {
		t.Errorf("link was re-pointed: %q (%v), want %q", got, err, other)
	}
	m, _ := ReadManifest(tgt)
	if _, ok := m.Managed["alpha"]; ok {
		t.Error("a link skillshare kept must not be recorded as its own")
	}
}

func TestSyncMergeForceReplacesSameNameLinkFromAnotherTool(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	other := filepath.Join(t.TempDir(), "other-store", "alpha")
	writeSkillMD(t, other, "---\nname: alpha\n---\nanother manager's copy")
	dirLink(t, filepath.Join(tgt, "alpha"), other)

	res, err := SyncTargetMerge("test", config.TargetConfig{Path: tgt, Mode: "merge"}, src, false, true, "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(res.Updated, "alpha") {
		t.Errorf("--force should re-point alpha, updated=%v", res.Updated)
	}
	if _, err := os.Stat(filepath.Join(other, "SKILL.md")); err != nil {
		t.Errorf("the other tool's files must survive a re-point: %v", err)
	}
}

// A link into the source is skillshare's even when the manifest is gone and
// the source is reached through an alias, so it is still repaired. The link is
// broken, as a link to a renamed skill is, so its own path cannot be resolved.
func TestSyncMergeRepointsUnrecordedLinkIntoAliasedSource(t *testing.T) {
	for _, linkThroughAlias := range []bool{false, true} {
		src, tgt := setupMergeTest(t, "alpha")
		alias := filepath.Join(t.TempDir(), "alias")
		if err := os.Symlink(src, alias); err != nil {
			t.Skipf("directory symlinks unavailable: %v", err)
		}
		// One spelling of the source goes into the link, the other to sync.
		linked, synced := src, alias
		if linkThroughAlias {
			linked, synced = alias, src
		}
		// The link is made while its destination exists: Windows cannot make a
		// junction to a missing folder.
		renamed := filepath.Join(linked, "renamed-away")
		if err := os.MkdirAll(renamed, 0o755); err != nil {
			t.Fatal(err)
		}
		dirLink(t, filepath.Join(tgt, "alpha"), renamed)
		if err := os.RemoveAll(renamed); err != nil {
			t.Fatal(err)
		}

		res, err := SyncTargetMerge("test", config.TargetConfig{Path: tgt, Mode: "merge"}, synced, false, false, "")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(res.Updated, "alpha") {
			t.Errorf("link through alias=%v: want alpha re-pointed, got updated=%v skipped=%v", linkThroughAlias, res.Updated, res.Skipped)
		}
	}
}

// Project mode writes relative links. One that predates the manifest and now
// points at a skill that moved inside the source is still skillshare's.
func TestSyncMergeRepointsUnrecordedRelativeLinkIntoSource(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, ".skillshare", "skills")
	tgt := filepath.Join(root, ".claude", "skills")
	writeSkillMD(t, filepath.Join(src, "alpha"), "---\nname: alpha\n---\n# alpha")
	if err := os.MkdirAll(tgt, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(tgt, "alpha")
	if err := os.Symlink(filepath.Join("..", "..", ".skillshare", "skills", "old-alpha"), link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	res, err := SyncTargetMerge("test", config.TargetConfig{Path: tgt, Mode: "merge"}, src, false, false, root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(res.Updated, "alpha") {
		t.Fatalf("want alpha re-pointed, got updated=%v skipped=%v", res.Updated, res.Skipped)
	}
	if _, err := os.Stat(filepath.Join(link, "SKILL.md")); err != nil {
		t.Errorf("alpha does not resolve to the source skill: %v", err)
	}
}

func TestSyncCopyKeepsSameNameLinkFromAnotherTool(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	other := filepath.Join(t.TempDir(), "other-store", "alpha")
	writeSkillMD(t, other, "---\nname: alpha\n---\nanother manager's copy")
	link := filepath.Join(tgt, "alpha")
	dirLink(t, link, other)

	res, err := SyncTargetCopy("test", config.TargetConfig{Path: tgt, Mode: "copy"}, src, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(res.KeptLocal, "alpha") {
		t.Errorf("want alpha kept local, got %+v", res)
	}
	if got, err := utils.ResolveLinkTarget(link); err != nil || !utils.PathsEqual(got, other) {
		t.Errorf("link was replaced: %q (%v), want a link to %q", got, err, other)
	}
}

func TestSyncCopyForceReplacesSameNameLinkFromAnotherTool(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	other := filepath.Join(t.TempDir(), "other-store", "alpha")
	writeSkillMD(t, other, "---\nname: alpha\n---\nanother manager's copy")
	link := filepath.Join(tgt, "alpha")
	dirLink(t, link, other)

	if _, err := SyncTargetCopy("test", config.TargetConfig{Path: tgt, Mode: "copy"}, src, false, true); err != nil {
		t.Fatal(err)
	}
	if utils.IsSymlinkOrJunction(link) {
		t.Error("--force should replace the link with a copy")
	}
	if _, err := os.Stat(filepath.Join(other, "SKILL.md")); err != nil {
		t.Errorf("the other tool's files must survive: %v", err)
	}
}

// ManagedOnly cleans directories that belong to another tool: the manifest is
// the only proof an external broken link is skillshare's.
func TestPruneManagedOnlyRemovesOnlyRecordedBrokenLinks(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	gone := filepath.Join(t.TempDir(), "gone")
	for _, name := range []string{"ours", "theirs"} {
		if err := os.MkdirAll(filepath.Join(gone, name), 0o755); err != nil {
			t.Fatal(err)
		}
		dirLink(t, filepath.Join(tgt, name), filepath.Join(gone, name))
	}
	recordInManifest(t, tgt, "ours")
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}

	res, err := PruneOrphanLinksWithSkills(PruneOptions{TargetPath: tgt, SourcePath: src, TargetName: "test", ManagedOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Removed, []string{"ours"}) {
		t.Errorf("removed %v, want only the recorded link", res.Removed)
	}
	if _, err := os.Lstat(filepath.Join(tgt, "theirs")); err != nil {
		t.Errorf("unrecorded broken link was removed: %v", err)
	}
}

// Only flat naming produces names like team__x, so under standard naming such
// a folder is an ordinary local folder: kept, and not worth a warning.
func TestPruneStandardNamingKeepsLookAlikeFolderQuietly(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	writeSkillMD(t, filepath.Join(tgt, "team__shared"), "---\nname: team__shared\n---\nmine")

	res, err := PruneOrphanLinks(tgt, src, nil, nil, "test", "standard", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) != 0 || len(res.Warnings) != 0 || !slices.Contains(res.LocalDirs, "team__shared") {
		t.Errorf("want kept as local without a warning, got %+v", res)
	}
}

func TestPruneDryRunForceReportsButKeepsUnownedEntries(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	writeSkillMD(t, filepath.Join(tgt, "team__old"), "---\nname: old\n---\nold")
	gone := filepath.Join(t.TempDir(), "gone")
	if err := os.MkdirAll(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	dirLink(t, filepath.Join(tgt, "broken-link"), gone)
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}

	res, err := PruneOrphanLinks(tgt, src, nil, nil, "test", "", true, true)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(res.Removed)
	if !slices.Equal(res.Removed, []string{"broken-link", "team__old"}) {
		t.Errorf("dry run should report both, got %v", res.Removed)
	}
	for _, name := range []string{"broken-link", "team__old"} {
		if _, err := os.Lstat(filepath.Join(tgt, name)); err != nil {
			t.Errorf("dry run removed %s: %v", name, err)
		}
	}
}

// The manifest still records the copy that copy mode made, but the user has
// since replaced it with a link of their own. That link is not skillshare's.
func TestSyncCopyKeepsLinkThatReplacedARecordedCopy(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	target := config.TargetConfig{Path: tgt, Mode: "copy"}
	if _, err := SyncTargetCopy("test", target, src, false, false); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "other-store", "alpha")
	writeSkillMD(t, other, "---\nname: alpha\n---\nanother manager's copy")
	link := filepath.Join(tgt, "alpha")
	if err := os.RemoveAll(link); err != nil {
		t.Fatal(err)
	}
	dirLink(t, link, other)

	if _, err := SyncTargetCopy("test", target, src, false, false); err != nil {
		t.Fatal(err)
	}
	if got, err := utils.ResolveLinkTarget(link); err != nil || !utils.PathsEqual(got, other) {
		t.Errorf("link was replaced: %q (%v), want a link to %q", got, err, other)
	}

	for _, dryRun := range []bool{true, false} {
		result, err := PruneOrphanCopies(tgt, src, nil, []string{"alpha"}, "test", "", dryRun)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Removed) != 0 {
			t.Errorf("dryRun=%v: unexpected removals: %v", dryRun, result.Removed)
		}
		if got, err := utils.ResolveLinkTarget(link); err != nil || !utils.PathsEqual(got, other) {
			t.Errorf("dryRun=%v: got link %q (%v), want %q", dryRun, got, err, other)
		}
		manifest, err := ReadManifest(tgt)
		if err != nil {
			t.Fatal(err)
		}
		if manifest.Records("alpha") != dryRun {
			t.Errorf("dryRun=%v: expected only real prune to forget alpha", dryRun)
		}
	}
}

func TestSyncCopyForceKeepsLinkThatReplacedARecordedCopy(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	setupExternalLinks(t, tgt)
	link := filepath.Join(tgt, "live-external")
	dest, err := utils.ResolveLinkTarget(link)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(tgt, &Manifest{Managed: map[string]string{"live-external": "checksum"}}); err != nil {
		t.Fatal(err)
	}

	for _, dryRun := range []bool{true, false} {
		res := SyncSkillTarget(SkillTarget{Name: "test", Target: config.TargetConfig{Path: tgt}, Mode: "copy"}, nil,
			SkillRunOptions{Source: src, Force: true, DryRun: dryRun})
		if res.Err != nil {
			t.Fatal(res.Err)
		}
		if len(res.Pruned) != 0 {
			t.Errorf("dryRun=%v: unexpected removals %v", dryRun, res.Pruned)
		}
	}
	if got, err := utils.ResolveLinkTarget(link); err != nil || !utils.PathsEqual(got, dest) {
		t.Errorf("--force changed the external link: %q (%v)", got, err)
	}
	if !exists(dest) {
		t.Error("the folder the link led to was removed")
	}
}

func TestPruneOrphanCopiesUsesCurrentLinkDestination(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	setupExternalLinks(t, tgt)
	m := &Manifest{Managed: map[string]string{
		"live-external":   manifestSymlink,
		"broken-external": "checksum",
	}}
	if err := WriteManifest(tgt, m); err != nil {
		t.Fatal(err)
	}

	for _, dryRun := range []bool{true, false} {
		res, err := PruneOrphanCopies(tgt, src, nil, nil, "test", "", dryRun)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(res.Removed, []string{"broken-external"}) {
			t.Errorf("dryRun=%v: removed %v, want only broken", dryRun, res.Removed)
		}
	}
	if !utils.IsSymlinkOrJunction(filepath.Join(tgt, "live-external")) {
		t.Error("removed live external link recorded in merge mode")
	}
	if _, err := os.Lstat(filepath.Join(tgt, "broken-external")); !os.IsNotExist(err) {
		t.Errorf("expected broken link to be pruned, got %v", err)
	}
}

func setupExternalLinks(t *testing.T, tgt string) {
	t.Helper()
	other := t.TempDir()
	gone := filepath.Join(other, "gone")
	if err := os.MkdirAll(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	dirLink(t, filepath.Join(tgt, "live-external"), other)
	dirLink(t, filepath.Join(tgt, "broken-external"), gone)
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}
}

// OrphanLink is the one rule prune and its previews share. Each row is a link
// no skill maps to, with what prune does to it.
func TestOrphanLinkVerdict(t *testing.T) {
	src, tgt := setupMergeTest(t, "alpha")
	setupExternalLinks(t, tgt)
	dirLink(t, filepath.Join(tgt, "live-in-source"), filepath.Join(src, "alpha"))
	t.Run("permission denied on external destination", func(t *testing.T) {
		skipUnlessPermissionsEnforced(t)
		blocked := t.TempDir()
		child := filepath.Join(blocked, "child")
		if err := os.Mkdir(child, 0o755); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(tgt, "blocked-external")
		dirLink(t, link, child)
		if err := os.Chmod(blocked, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(blocked, 0o755) })
		if _, err := os.Stat(child); !os.IsPermission(err) {
			t.Fatalf("stat destination: got %v, want permission denied", err)
		}
		if got := OrphanLink(link, src, true, false); got.RemoveReason != "" || got.KeptWarning == "" {
			t.Errorf("got %+v, want link kept with warning", got)
		}
	})
	renamed := filepath.Join(src, "renamed")
	if err := os.MkdirAll(renamed, 0o755); err != nil {
		t.Fatal(err)
	}
	dirLink(t, filepath.Join(tgt, "broken-in-source"), renamed)
	if err := os.RemoveAll(renamed); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		link              string
		inManifest, force bool
		remove, warn      bool
	}{
		{link: "live-in-source"},
		{link: "live-in-source", inManifest: true, remove: true},
		{link: "live-in-source", force: true, remove: true},
		{link: "broken-in-source", remove: true},
		{link: "live-external"},
		{link: "live-external", inManifest: true, warn: true},
		{link: "live-external", force: true},
		{link: "live-external", inManifest: true, force: true, warn: true},
		{link: "broken-external", warn: true},
		{link: "broken-external", inManifest: true, remove: true},
		{link: "broken-external", force: true, remove: true},
	}
	for _, c := range cases {
		got := OrphanLink(filepath.Join(tgt, c.link), src, c.inManifest, c.force)
		if (got.RemoveReason != "") != c.remove || (got.KeptWarning != "") != c.warn {
			t.Errorf("%s inManifest=%v force=%v: got %+v, want remove=%v warn=%v", c.link, c.inManifest, c.force, got, c.remove, c.warn)
		}
	}
}

func deliveredChecksum(t *testing.T, dir string) string {
	t.Helper()
	sum, err := DirChecksum(dir)
	if err != nil {
		t.Fatal(err)
	}
	return sum
}

func TestPruneProtectsEditedOrphanCopy(t *testing.T) {
	for _, mode := range []string{"copy", "merge"} {
		t.Run(mode, func(t *testing.T) {
			src, tgt := setupMergeTest(t, "alpha", "beta", "gamma")
			target := config.TargetConfig{Path: tgt, Mode: "copy"}
			if _, err := SyncTargetCopy("test", target, src, false, false); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(tgt, "alpha", "SKILL.md")
			if err := os.WriteFile(path, []byte("local edit"), 0644); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"alpha", "beta"} {
				if err := os.RemoveAll(filepath.Join(src, name)); err != nil {
					t.Fatal(err)
				}
			}
			skills, err := DiscoverSourceSkills(src)
			if err != nil {
				t.Fatal(err)
			}
			st := SkillTarget{Name: "test", Target: target, Mode: mode}
			for _, dry := range []bool{true, false} {
				res := SyncSkillTarget(st, skills, SkillRunOptions{Source: src, DryRun: dry})
				if res.Err != nil {
					t.Fatal(res.Err)
				}
				if !slices.Equal(res.Pruned, []string{"beta"}) || len(res.Warnings) == 0 {
					t.Errorf("dry=%v: %+v", dry, res)
				}
				if got, err := os.ReadFile(path); err != nil || string(got) != "local edit" {
					t.Fatalf("lost edit: %q %v", got, err)
				}
			}
			res := SyncSkillTarget(st, skills, SkillRunOptions{Source: src, Force: true})
			if res.Err != nil || !slices.Equal(res.Pruned, []string{"alpha"}) {
				t.Fatalf("force: %+v", res)
			}
		})
	}
}
