package main

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
)

func TestCollectExtrasDiff_SymlinkModeChecksTheFolderLink(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "a.md"), []byte("# A"), 0644); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "rules")
	if err := os.Symlink(src, target); err != nil {
		t.Fatal(err)
	}
	extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "symlink"}}}}

	got := collectExtrasDiff(extras, t.TempDir(), func(config.ExtraConfig) string { return src })
	if len(got) != 1 || !got[0].synced || len(got[0].items) != 0 {
		t.Errorf("a folder linked to the source: expected in sync, got %+v", got)
	}
}

// A project target's extras are linked with relative text, here written from
// the real folder behind a symlinked .claude.
func TestCollectExtrasDiff_MergeRelativeLinkInSync(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, ".skillshare", "extras", "rules")
	writeTestFile(t, src, "a.md", "# A")
	physical := filepath.Join(root, "storage", "nested", "claude")
	if err := os.MkdirAll(filepath.Join(physical, "rules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(physical, filepath.Join(root, ".claude")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	rel, err := filepath.Rel(filepath.Join(physical, "rules"), filepath.Join(src, "a.md"))
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, ".claude", "rules")
	if err := os.Symlink(rel, filepath.Join(target, "a.md")); err != nil {
		t.Fatal(err)
	}
	extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "merge"}}}}

	got := collectExtrasDiff(extras, t.TempDir(), func(config.ExtraConfig) string { return src })
	if len(got) != 1 || !got[0].synced || len(got[0].items) != 0 {
		t.Errorf("a synced relative link: expected in sync, got %+v", got)
	}
}

func TestCollectExtrasDiff_DanglingTargetFolder(t *testing.T) {
	src := t.TempDir()
	writeTestFile(t, src, "a.md", "# A")
	target := filepath.Join(t.TempDir(), "rules")
	if err := os.Symlink("missing", target); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "merge"}}}}

	got := collectExtrasDiff(extras, t.TempDir(), func(config.ExtraConfig) string { return src })
	want := extraDiffItem{action: "add", file: "a.md", reason: "missing in target"}
	if len(got) != 1 || got[0].synced || len(got[0].items) == 0 || got[0].items[0] != want {
		t.Fatalf("expected a per-file addition for a dangling folder link, got %+v", got)
	}
}

func TestCollectExtrasDiff_FlattenedExtension(t *testing.T) {
	src, dst, extensions := t.TempDir(), t.TempDir(), t.TempDir()
	writeTestFile(t, src, "nested/a.md", "source")
	writeTestFile(t, extensions, "convert/extension.yaml", "run: [cat]\noutput_ext: toml\n")
	writeTestFile(t, dst, "a.toml", "generated")
	writeTestFile(t, extensions, "plain/extension.yaml", "run: [cat]\n")
	writeTestFile(t, dst, "a.md", "changed")
	extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{
		{Path: dst, Flatten: true, Extension: "convert"},
		{Path: dst, Flatten: true, Extension: "plain"},
	}}}

	got := collectExtrasDiff(extras, extensions, func(config.ExtraConfig) string { return src })
	if len(got) != 2 || got[0].mode != "copy" || !got[0].synced || !got[1].synced || len(got[1].items) != 0 {
		t.Fatalf("unexpected extension diff: %+v", got)
	}
}

func TestExtraTargetFindings_FlattenedCopy(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeTestFile(t, src, "nested/a.md", "source")
	writeTestFile(t, dst, "a.md", "changed")
	target := config.ExtraTargetConfig{Path: dst, Flatten: true, Mode: "copy"}
	errs, warnings := extraTargetFindings(config.ExtraConfig{Name: "rules"}, target, src, dst)
	if len(errs) != 0 || len(warnings) != 1 {
		t.Fatalf("expected one drift warning, got errors %v and warnings %v", errs, warnings)
	}
}
