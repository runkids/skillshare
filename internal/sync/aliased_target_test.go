package sync

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
)

// aliasedProject is a project whose .claude is a symlink to a deeper folder of
// the same project, so the ".." count in a relative link is wrong when it is
// read from .claude. It returns the project root with symlinks resolved.
func aliasedProject(t *testing.T) string {
	t.Helper()
	root := evalOrClean(t.TempDir())
	physical := filepath.Join(root, "storage", "nested", "claude")
	if err := os.MkdirAll(physical, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(physical, filepath.Join(root, ".claude")); err != nil {
		t.Skipf("directory symlinks unavailable: %v", err)
	}
	return root
}

func syncedAliasedSkill(t *testing.T) (source, target string) {
	t.Helper()
	root := aliasedProject(t)
	source, target = filepath.Join(root, ".skillshare", "skills"), filepath.Join(root, ".claude", "skills")
	writeSkillMD(t, filepath.Join(source, "alpha"), "---\nname: alpha\n---\n# Alpha")
	if _, err := SyncTargetMerge("claude", config.TargetConfig{Path: target, Mode: "merge"}, source, false, false, root); err != nil {
		t.Fatal(err)
	}
	return source, target
}

func TestCheckStatusMerge_CountsLinksThroughTargetAlias(t *testing.T) {
	source, target := syncedAliasedSkill(t)

	status, linked, local := CheckStatusMerge(target, source)
	if status != StatusMerged || linked != 1 || local != 0 {
		t.Fatalf("status = %s, %d linked, %d local; want merged, 1, 0", status, linked, local)
	}
}

func TestDetachSkills_RemovesLinksThroughTargetAlias(t *testing.T) {
	source, target := syncedAliasedSkill(t)

	res, err := DetachSkills(onlyTarget(target), "gemini", source, false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Removed, []string{"alpha"}) || exists(filepath.Join(target, "alpha")) {
		t.Fatalf("link into the source should be removed: %+v", res)
	}
}

func TestSyncAgents_MergeMode_StableThroughTargetAlias(t *testing.T) {
	root := aliasedProject(t)
	source, target := filepath.Join(root, ".skillshare", "agents"), filepath.Join(root, ".claude", "agents")
	file := filepath.Join(source, "reviewer.md")
	mustWrite(t, file, "# Reviewer")
	agents := []resource.DiscoveredResource{{FlatName: "reviewer.md", AbsPath: file}}

	if _, err := SyncAgents(agents, source, target, "merge", false, false, root); err != nil {
		t.Fatal(err)
	}
	second, err := SyncAgents(agents, source, target, "merge", false, false, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Updated) != 0 || !slices.Equal(second.Linked, []string{"reviewer.md"}) {
		t.Fatalf("second sync should keep the link: %+v", second)
	}
}

func TestCheckSyncStatus_MergeThroughTargetAlias(t *testing.T) {
	root := aliasedProject(t)
	source, target := filepath.Join(root, ".skillshare", "extras", "rules"), filepath.Join(root, ".claude", "rules")
	file := filepath.Join(source, "style.md")
	mustWrite(t, file, "# Style")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	if err := createLink(filepath.Join(target, "style.md"), file, true); err != nil {
		t.Fatal(err)
	}

	if got := CheckSyncStatus([]string{"style.md"}, source, target, "merge", false, nil); got != "synced" {
		t.Fatalf("status = %q, want synced", got)
	}
}
