package sync

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTargetSkills_ReplacedLinkBeforeCopy(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, src, "notes", "source")
	if _, err := SyncTargetMerge("claude", skillTarget(dst, "merge"), src, false, false, ""); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dst, "notes")); err != nil {
		t.Fatal(err)
	}
	writeAnalyzeSkill(t, dst, "notes", "replacement")
	assertLocalNotes(t, src, dst, "copy")
}

func assertLocalNotes(t *testing.T, src, dst, mode string) {
	t.Helper()
	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := TargetSkills("claude", skillTarget(dst, mode), mode, src, discovered)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].Local || got[0].FlatName != "notes" {
		t.Fatalf("want only local notes, got %+v", got)
	}
}
