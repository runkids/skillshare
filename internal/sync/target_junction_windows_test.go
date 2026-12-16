//go:build windows

package sync

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/utils"
)

func TestSyncTargetMerge_ProjectTargetJunction(t *testing.T) {
	project := t.TempDir()
	source := filepath.Join(project, ".skillshare", "skills")
	// The two paths have different depths. Check both reads on the first
	// sync before checking whether the second sync preserves the link.
	physical := filepath.Join(project, "storage", "nested", "target-skills")
	alias := filepath.Join(project, ".claude", "skills")
	const content = "---\nname: junction-demo\ndescription: fixture\n---\n# Junction demo\n"
	writeSkillMD(t, filepath.Join(source, "junction-demo"), content)
	for _, dir := range []string{physical, filepath.Dir(alias)} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := utils.CreateJunction(alias, physical); err != nil {
		t.Fatalf("create target junction: %v", err)
	}
	target := config.TargetConfig{Path: alias, Mode: "merge"}
	var first os.FileInfo
	for run := 1; run <= 2; run++ {
		result, err := SyncTargetMerge("claude", target, source, false, false, project)
		if err != nil {
			t.Fatalf("sync %d: %v", run, err)
		}
		if len(result.Linked) != 1 || len(result.Updated) != 0 || len(result.Skipped) != 0 {
			t.Fatalf("sync %d: unexpected result: %+v", run, result)
		}
		link := filepath.Join(alias, "junction-demo")
		info, err := os.Lstat(link)
		if err != nil || !utils.IsSymlinkOrJunction(link) {
			t.Fatalf("sync %d: expected skill link at %s: %v", run, link, err)
		}
		// Windows loads file identity lazily; capture it before the next sync.
		if !os.SameFile(info, info) {
			t.Fatalf("sync %d: cannot read link identity", run)
		}
		if run == 1 {
			first = info
		} else if !os.SameFile(first, info) {
			t.Fatal("second sync replaced the existing skill link")
		}
		for _, dir := range []string{alias, physical} {
			path := filepath.Join(dir, "junction-demo", "SKILL.md")
			got, err := os.ReadFile(path)
			if err != nil || string(got) != content {
				t.Fatalf("sync %d: read %s = %q, %v", run, path, got, err)
			}
		}
	}
}

func TestShouldUseRelative_ProjectUnderJunction(t *testing.T) {
	root := t.TempDir()
	physical := filepath.Join(root, "storage", "dev")
	if err := os.MkdirAll(filepath.Join(physical, "project"), 0755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "dev")
	if err := utils.CreateJunction(alias, physical); err != nil {
		t.Fatalf("create parent junction: %v", err)
	}

	for _, project := range []string{alias, filepath.Join(alias, "project")} {
		source := filepath.Join(project, ".skillshare", "skills")
		target := filepath.Join(project, ".claude", "skills")
		if !shouldUseRelative(project, source, target) {
			t.Fatalf("expected relative links for project %s", project)
		}
	}
}
