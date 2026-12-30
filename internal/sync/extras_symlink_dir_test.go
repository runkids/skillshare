package sync

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/utils"
)

func symlinkDirOrSkip(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
}

func TestDiscoverExtraFiles_SymlinkSourceDir(t *testing.T) {
	realSrc := t.TempDir()
	for _, rel := range []string{"a.md", filepath.Join("sub", "c.md")} {
		full := filepath.Join(realSrc, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(rel), 0644); err != nil {
			t.Fatal(err)
		}
	}

	linkSrc := filepath.Join(t.TempDir(), "linked")
	symlinkDirOrSkip(t, realSrc, linkSrc)

	files, err := DiscoverExtraFiles(linkSrc)
	if err != nil {
		t.Fatalf("DiscoverExtraFiles failed: %v", err)
	}
	want := []string{"a.md", filepath.Join("sub", "c.md")}
	if len(files) != len(want) || files[0] != want[0] || files[1] != want[1] {
		t.Fatalf("got %v, want %v", files, want)
	}
}

func TestSyncExtra_SymlinkSourceDir_MergePreservesLocalAndCreatesRealTargetDir(t *testing.T) {
	realSrc := t.TempDir()
	for _, rel := range []string{"a.md", filepath.Join("sub", "c.md")} {
		full := filepath.Join(realSrc, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(rel), 0644); err != nil {
			t.Fatal(err)
		}
	}
	linkSrc := filepath.Join(t.TempDir(), "linked")
	symlinkDirOrSkip(t, realSrc, linkSrc)

	// Case 1: target folder already holds a local file.
	existingTgt := t.TempDir()
	localFile := filepath.Join(existingTgt, "mine.md")
	if err := os.WriteFile(localFile, []byte("mine"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := syncExtraDir(linkSrc, existingTgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("syncExtraDir existing target failed: %v", err)
	}
	if res.Synced != 2 || res.Skipped != 0 || len(res.Errors) != 0 {
		t.Fatalf("unexpected sync result: %+v", res)
	}
	if _, err := os.Stat(localFile); err != nil {
		t.Fatalf("local file should be preserved: %v", err)
	}
	for _, rel := range []string{"a.md", filepath.Join("sub", "c.md")} {
		tgtFile := filepath.Join(existingTgt, rel)
		if !utils.IsSymlinkOrJunction(tgtFile) {
			t.Fatalf("expected symlink at %s", tgtFile)
		}
	}

	// Case 2: target folder does not exist yet — merge must create a real directory, not a directory symlink.
	newTgt := filepath.Join(t.TempDir(), "new-target")
	res2, err := syncExtraDir(linkSrc, newTgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("syncExtraDir new target failed: %v", err)
	}
	if res2.Synced != 2 || len(res2.Errors) != 0 {
		t.Fatalf("unexpected sync result for new target: %+v", res2)
	}
	if utils.IsSymlinkOrJunction(newTgt) {
		t.Fatalf("merge mode must create a real directory at %s, not a symlink", newTgt)
	}
}

func TestSyncExtra_SymlinkTargetDir_PrunesBrokenSourceOrphans(t *testing.T) {
	srcDir, realTgt := setupExtrasTest(t, map[string]string{
		"a.md": "alpha",
		"b.md": "beta",
	})
	linkTgt := filepath.Join(t.TempDir(), "rules-link")
	symlinkDirOrSkip(t, realTgt, linkTgt)

	res, err := syncExtraDir(srcDir, linkTgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("initial sync failed: %v", err)
	}
	if res.Synced != 2 {
		t.Fatalf("expected 2 synced, got %+v", res)
	}

	// Delete a.md from source and re-sync: the broken symlink inside realTgt must be pruned.
	if err := os.Remove(filepath.Join(srcDir, "a.md")); err != nil {
		t.Fatal(err)
	}
	res2, err := syncExtraDir(srcDir, linkTgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("resync failed: %v", err)
	}
	if res2.Pruned != 1 {
		t.Fatalf("expected 1 pruned, got %+v", res2)
	}
	if _, err := os.Lstat(filepath.Join(realTgt, "a.md")); !os.IsNotExist(err) {
		t.Fatalf("broken link a.md should be pruned, lstat err = %v", err)
	}
	if _, err := os.Lstat(filepath.Join(realTgt, "b.md")); err != nil {
		t.Fatalf("b.md should remain, lstat err = %v", err)
	}
}

func TestPruneExtraTargetFiles_SymlinkTargetDir(t *testing.T) {
	srcDir, realTgt := setupExtrasTest(t, map[string]string{"a.md": "alpha"})
	linkTgt := filepath.Join(t.TempDir(), "rules-link")
	symlinkDirOrSkip(t, realTgt, linkTgt)

	// Merge mode prune
	if _, err := syncExtraDir(srcDir, linkTgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(realTgt, "local.md"), []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	pruned, errs := PruneExtraTargetFiles(linkTgt, srcDir, "merge", nil)
	if len(errs) != 0 || pruned != 1 {
		t.Fatalf("merge prune got pruned=%d errs=%v, want 1 / nil", pruned, errs)
	}
	if _, err := os.Lstat(filepath.Join(realTgt, "a.md")); !os.IsNotExist(err) {
		t.Fatalf("a.md symlink should be pruned")
	}
	if _, err := os.Stat(filepath.Join(realTgt, "local.md")); err != nil {
		t.Fatalf("local.md must be preserved: %v", err)
	}

	// Copy mode prune
	if _, err := syncExtraDir(srcDir, linkTgt, "copy", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	pruned, errs = PruneExtraTargetFiles(linkTgt, srcDir, "copy", map[string]bool{"a.md": true})
	if len(errs) != 0 || pruned != 1 {
		t.Fatalf("copy prune got pruned=%d errs=%v, want 1 / nil", pruned, errs)
	}
	if _, err := os.Lstat(filepath.Join(realTgt, "a.md")); !os.IsNotExist(err) {
		t.Fatalf("a.md copy should be pruned")
	}
	if _, err := os.Stat(filepath.Join(realTgt, "local.md")); err != nil {
		t.Fatalf("local.md must be preserved: %v", err)
	}
}

func TestCollectExtraFiles_SymlinkTargetDir(t *testing.T) {
	srcDir := t.TempDir()
	realTgt := t.TempDir()
	if err := os.WriteFile(filepath.Join(realTgt, "new.md"), []byte("collected"), 0644); err != nil {
		t.Fatal(err)
	}
	linkTgt := filepath.Join(t.TempDir(), "rules-link")
	symlinkDirOrSkip(t, realTgt, linkTgt)

	res, err := CollectExtraFiles(srcDir, linkTgt, config.ExtraTargetConfig{Path: linkTgt, Mode: "merge"}, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("CollectExtraFiles failed: %v", err)
	}
	if res.Collected != 1 || len(res.Errors) != 0 {
		t.Fatalf("unexpected collect result: %+v", res)
	}
	got, err := os.ReadFile(filepath.Join(srcDir, "new.md"))
	if err != nil || string(got) != "collected" {
		t.Fatalf("collected file missing or wrong: %q %v", string(got), err)
	}
	if !utils.IsSymlinkOrJunction(filepath.Join(realTgt, "new.md")) {
		t.Fatalf("expected new.md in target to become a symlink")
	}
}

func TestExtraLinkedTargetContainingSource(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src")
	if err := os.Mkdir(src, 0755); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(src, "base.md")
	if err := os.WriteFile(base, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(src, "alias.md")
	symlinkDirOrSkip(t, base, alias)
	target := filepath.Join(t.TempDir(), "linked")
	symlinkDirOrSkip(t, root, target)
	if _, err := syncExtraDir(src, target, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err == nil {
		t.Error("sync accepted overlap")
	}
	for _, mode := range []string{"merge", "copy"} {
		if n, errs := PruneExtraTargetFiles(target, src, mode, map[string]bool{"src/alias.md": true}); n != 0 || len(errs) == 0 {
			t.Errorf("prune %s: %d, %v", mode, n, errs)
		}
	}
	if _, err := os.Readlink(alias); err != nil {
		t.Error(err)
	}
	if _, err := CollectExtraFiles(src, target, config.ExtraTargetConfig{Mode: "merge"}, ExtraSyncOptions{}); err == nil {
		t.Error("collect accepted overlap")
	}
	if info, err := os.Lstat(base); err != nil || !info.Mode().IsRegular() {
		t.Errorf("source changed: %v %v", info, err)
	}
}
