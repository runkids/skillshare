//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/testutil"
)

const switchGuide = "---\nname: guide\ndescription: Write notes\n---\nShared\n"

// symlinkSwitchProject syncs notes and team/guide to claude in mode, runs edit
// on the target folder, then sets the target to symlink mode without syncing.
func symlinkSwitchProject(t *testing.T, mode string, edit func(target string)) (sb *testutil.Sandbox, root, target string) {
	t.Helper()
	sb = testutil.NewSandbox(t)
	t.Cleanup(sb.Cleanup)
	root = sb.SetupProjectDir("claude")
	sb.RunCLIInDir(root, "target", "claude", "--mode", mode, "-p").AssertSuccess(t)
	for _, name := range []string{"notes", "team/guide"} {
		sb.WriteFile(filepath.Join(root, ".skillshare", "skills", name, "SKILL.md"), switchGuide)
	}
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)
	target = filepath.Join(root, ".claude", "skills")
	if edit != nil {
		edit(target)
	}
	sb.RunCLIInDir(root, "target", "claude", "--mode", "symlink", "-p").AssertSuccess(t)
	return sb, root, target
}

func assertSourceEntries(t *testing.T, root string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, ".skillshare", "skills"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		if e.IsDir() || e.Name() == "team__guide" {
			got = append(got, e.Name())
		}
	}
	if len(got) != len(want) {
		t.Fatalf("source entries = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("source entries = %v, want %v", got, want)
		}
	}
}

// Issue 1496: the switch dropped the edit without saying so.
func TestSync_SwitchToSymlink_KeepsEditedCopy(t *testing.T) {
	edited := switchGuide + "My local paragraph\n"
	sb, root, target := symlinkSwitchProject(t, "copy", func(target string) {
		if err := os.WriteFile(filepath.Join(target, "notes", "SKILL.md"), []byte(edited), 0o644); err != nil {
			t.Fatal(err)
		}
	})

	for _, args := range [][]string{{"sync", "-p", "--dry-run"}, {"sync", "-p"}} {
		result := sb.RunCLIInDir(root, args...)
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "notes/SKILL.md")
		if sb.IsSymlink(target) {
			t.Fatalf("%v replaced the target folder", args)
		}
		if got := sb.ReadFile(filepath.Join(target, "notes", "SKILL.md")); got != edited {
			t.Fatalf("%v changed the local file: %q", args, got)
		}
		assertSourceEntries(t, root, "notes", "team")
	}

	sb.RunCLIInDir(root, "sync", "-p", "--force").AssertSuccess(t)
	if !sb.IsSymlink(target) {
		t.Fatal("--force did not link the target")
	}
	if got := sb.ReadFile(filepath.Join(root, ".skillshare", "skills", "notes", "SKILL.md")); got != switchGuide {
		t.Fatalf("--force changed the source: %q", got)
	}
}

func TestSync_SwitchToSymlink_UneditedEntriesAreNotMigrated(t *testing.T) {
	for _, mode := range []string{"copy", "merge"} {
		t.Run(mode, func(t *testing.T) {
			sb, root, target := symlinkSwitchProject(t, mode, nil)
			sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)
			if !sb.IsSymlink(target) {
				t.Fatal("target was not linked")
			}
			assertSourceEntries(t, root, "notes", "team")
		})
	}
}
