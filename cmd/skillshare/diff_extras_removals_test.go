package main

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/sync"
)

func TestCollectExtrasDiff_MergeCopyRemoval(t *testing.T) {
	t.Cleanup(sync.SetFileLinksForTest(false))
	src, dst := t.TempDir(), t.TempDir()
	extra := config.ExtraConfig{Name: "notes", Targets: []config.ExtraTargetConfig{{Path: dst, Flatten: true}}}
	if err := os.Mkdir(filepath.Join(src, "nested"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"keep.md", "drop.md"} {
		if err := os.WriteFile(filepath.Join(src, "nested", name), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(dry bool) int {
		t.Helper()
		tr := sync.RunExtraTargets(extra, src, sync.ExtraRunOptions{DryRun: dry, ResolvePath: filepath.Clean}).Targets[0]
		if tr.Err != nil || tr.Result == nil || len(tr.Result.Errors) > 0 {
			t.Fatalf("sync: %+v", tr)
		}
		return tr.Result.Pruned
	}
	run(false)
	if err := os.Remove(filepath.Join(src, "nested", "drop.md")); err != nil {
		t.Fatal(err)
	}
	got := collectExtrasDiff([]config.ExtraConfig{extra}, func(config.ExtraConfig) string { return src })
	var removed []string
	for _, item := range got[0].items {
		if item.action == "remove" {
			removed = append(removed, item.file)
		}
	}
	if len(removed) != 1 || removed[0] != "drop.md" {
		t.Errorf("pending removals: %v", removed)
	}
	if n := run(true); n != 1 {
		t.Errorf("dry run pruned %d, want 1", n)
	}
	if n := run(false); n != 1 {
		t.Errorf("live sync pruned %d, want 1", n)
	}
}
