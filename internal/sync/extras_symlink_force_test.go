package sync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

// Switching a merge or copy target to symlink mode with force replaces the
// folder, since it holds only what skillshare placed there.
func TestSyncExtraSymlinkForce_ReplacesFolderOfPlacedFiles(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			src, tgt := setupExtrasTest(t, map[string]string{"a.md": "# A", "sub/b.md": "# B"})
			if _, err := syncExtraDir(src, tgt, mode, config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
				t.Fatal(err)
			}

			if _, err := syncExtraDir(src, tgt, "symlink", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{Force: true}); err != nil {
				t.Fatalf("force switch from %s: %v", mode, err)
			}

			if !LinksTo(tgt, src) {
				t.Fatalf("%s is not a link to %s", tgt, src)
			}
		})
	}
}

// A folder that holds a file of the user's own is not replaced, even with
// force, and a dry run reports the same refusal.
func TestSyncExtraSymlinkForce_KeepsFolderWithOwnFiles(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"a.md": "# A"})
	if _, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	mine := filepath.Join(tgt, "mine.md")
	if err := os.WriteFile(mine, []byte("# Mine"), 0644); err != nil {
		t.Fatal(err)
	}

	for _, dryRun := range []bool{true, false} {
		_, err := syncExtraDir(src, tgt, "symlink", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{Force: true, DryRun: dryRun})
		if err == nil || !strings.Contains(err.Error(), "mine.md") {
			t.Fatalf("dry run %v: err = %v, want a refusal naming mine.md", dryRun, err)
		}
	}
	if data, err := os.ReadFile(mine); err != nil || string(data) != "# Mine" {
		t.Fatalf("own file after force sync: %q, %v", data, err)
	}
}

// Copies placed by a flattened copy target, a transform target, or a merge
// target's copy fallback count as skillshare's, so force can switch the folder
// to a link; an edited transform output still counts as the user's.
func TestSyncExtraSymlinkForce_ReplacesFolderOfEarlierOutputs(t *testing.T) {
	upper := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, OutputExt: "mdc"}
	cases := []struct {
		name   string
		target config.ExtraTargetConfig
		spec   *ExtensionSpec
	}{
		{"flatten", config.ExtraTargetConfig{Flatten: true}, nil},
		{"transform", config.ExtraTargetConfig{}, upper},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src, tgt := setupExtrasTest(t, map[string]string{"sub/b.md": "# b"})
			if _, err := syncExtraDir(src, tgt, "copy", tc.target, tc.spec, ExtraSyncOptions{}); err != nil {
				t.Fatal(err)
			}

			if _, err := syncExtraDir(src, tgt, "symlink", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{Force: true}); err != nil {
				t.Fatalf("force switch: %v", err)
			}
			if !LinksTo(tgt, src) {
				t.Fatalf("%s is not a link to %s", tgt, src)
			}
		})
	}

	t.Run("merge fallback manifest", func(t *testing.T) {
		src, tgt := setupExtrasTest(t, map[string]string{"a.md": "# A"})
		copies := loadCopyTracker(tgt)
		if err := copyFile(filepath.Join(src, "a.md"), filepath.Join(tgt, "a.md")); err != nil {
			t.Fatal(err)
		}
		copies.record("a.md")
		if err := copies.save(); err != nil {
			t.Fatal(err)
		}

		if own, err := OwnExtraFiles(tgt, src, 0); err != nil || len(own) != 0 {
			t.Fatalf("own = %v, %v; want none", own, err)
		}
	})

	t.Run("edited transform output", func(t *testing.T) {
		src, tgt := setupExtrasTest(t, map[string]string{"b.md": "# b"})
		if _, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, upper, ExtraSyncOptions{}); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tgt, "b.mdc"), []byte("# mine"), 0644); err != nil {
			t.Fatal(err)
		}

		if own, _ := OwnExtraFiles(tgt, src, 0); len(own) != 1 || own[0] != "b.mdc" {
			t.Fatalf("own = %v, want [b.mdc]", own)
		}
	})
}

// A symlink-mode target folder that holds the user's own files reports that
// state, not plain drift.
func TestCheckSyncStatus_SymlinkFolderWithOwnFiles(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"a.md": "# A"})
	if err := os.WriteFile(filepath.Join(tgt, "mine.md"), []byte("# Mine"), 0644); err != nil {
		t.Fatal(err)
	}

	if got := CheckSyncStatus([]string{"a.md"}, src, tgt, "symlink", false, ""); got != ExtraFolderHoldsOwnFiles {
		t.Fatalf("status = %q, want %q", got, ExtraFolderHoldsOwnFiles)
	}
}

// Clearing a transform target removes its outputs and the manifest that
// recorded them, so the folder is left as it was.
func TestClearExtraTarget_TransformDropsManifest(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"b.md": "# b"})
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, OutputExt: "mdc"}
	if _, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}

	if _, _, errs := ClearExtraTarget("", src, tgt, "", "copy", map[string]bool{"b.mdc": true}); len(errs) > 0 {
		t.Fatal(errs)
	}

	if entries, _ := os.ReadDir(tgt); len(entries) != 0 {
		t.Fatalf("target after clear holds %v, want nothing", entries)
	}
}

// An extension extra and a merge extra may share a target folder; the merge
// extra's prune must not delete the outputs the extension placed.
func TestSyncExtraPerFile_KeepsOtherExtrasTransformOutputs(t *testing.T) {
	srcA, tgt := setupExtrasTest(t, map[string]string{"foo.md": "# foo"})
	srcB, _ := setupExtrasTest(t, map[string]string{"bar.md": "# bar"})
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, OutputExt: "mdc"}
	if _, err := syncExtraDir(srcA, tgt, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}

	if got := ExtraMergeOrphans(srcB, config.ExtraTargetConfig{Path: tgt}, nil); len(got) != 0 {
		t.Fatalf("preview would remove another extra's outputs: %v", got)
	}

	for i := 0; i < 2; i++ {
		if _, err := syncExtraDir(srcB, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := os.Stat(filepath.Join(tgt, "foo.mdc")); err != nil {
		t.Fatalf("transform output was pruned by the merge extra: %v", err)
	}
	own, err := OwnExtraFiles(tgt, srcA, 0)
	if err != nil || strings.Contains(strings.Join(own, ","), "foo.mdc") {
		t.Fatalf("own = %v, %v; foo.mdc should stay recorded as placed", own, err)
	}
}

// An extra that stops using its extension prunes the outputs it converted
// earlier, even though another extra's outputs in a shared folder are kept.
func TestSyncExtraPerFile_PrunesOwnOutputsAfterExtensionRemoved(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"foo.md": "# foo"})
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, OutputExt: "toml"}
	if _, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}

	target := config.ExtraTargetConfig{Path: tgt}
	if got := ExtraMergeOrphans(src, target, []string{"foo.md"}); len(got) != 1 || got[0] != "foo.toml" {
		t.Fatalf("preview removals = %v, want [foo.toml]", got)
	}
	preview, err := syncExtraDir(src, tgt, "merge", target, nil, ExtraSyncOptions{DryRun: true})
	if err != nil || preview.Pruned != 1 {
		t.Fatalf("dry run = %+v, %v, want one removal", preview, err)
	}
	if _, err := os.Stat(filepath.Join(tgt, "foo.toml")); err != nil {
		t.Fatal(err)
	}

	if _, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Lstat(filepath.Join(tgt, "foo.toml")); !os.IsNotExist(err) {
		t.Fatalf("foo.toml after switching to merge: err = %v, want it pruned", err)
	}
}

func TestSyncExtraPerFile_MergeCopyRemoval(t *testing.T) {
	t.Cleanup(SetFileLinksForTest(false))
	src, dst := setupExtrasTest(t, map[string]string{"nested/keep.md": "keep", "nested/drop.md": "drop"})
	target := config.ExtraTargetConfig{Path: dst, Flatten: true}
	run := func(dry bool) int {
		t.Helper()
		result, err := syncExtraDir(src, dst, "merge", target, nil, ExtraSyncOptions{DryRun: dry})
		if err != nil || len(result.Errors) > 0 {
			t.Fatalf("sync = %+v, %v", result, err)
		}
		return result.Pruned
	}
	run(false)
	if err := os.Remove(filepath.Join(src, "nested", "drop.md")); err != nil {
		t.Fatal(err)
	}
	if got := ExtraMergeOrphans(src, target, []string{"nested/keep.md"}); len(got) != 1 || got[0] != "drop.md" {
		t.Fatalf("preview removals = %v, want [drop.md]", got)
	}
	if n := run(true); n != 1 {
		t.Errorf("dry run pruned %d, want 1", n)
	}
	drop := filepath.Join(dst, "drop.md")
	if _, err := os.Stat(drop); err != nil {
		t.Fatal(err)
	}
	if n := run(false); n != 1 {
		t.Errorf("live sync pruned %d, want 1", n)
	}
	if _, err := os.Lstat(drop); !os.IsNotExist(err) {
		t.Errorf("expected drop.md to be removed, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "keep.md")); err != nil {
		t.Fatal(err)
	}
}
