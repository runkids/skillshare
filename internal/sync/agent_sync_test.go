package sync

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/utils"
)

func TestCheckAgentCollisions_NoCollision(t *testing.T) {
	agents := []resource.DiscoveredResource{
		{FlatName: "tutor.md", RelPath: "tutor.md"},
		{FlatName: "reviewer.md", RelPath: "reviewer.md"},
	}
	collisions := CheckAgentCollisions(agents, "")
	if len(collisions) != 0 {
		t.Errorf("expected 0 collisions, got %d", len(collisions))
	}
}

func TestCheckAgentCollisions_HasCollision(t *testing.T) {
	agents := []resource.DiscoveredResource{
		{FlatName: "team__helper.md", RelPath: "team/helper.md"},
		{FlatName: "team__helper.md", RelPath: "team__helper.md"},
	}
	collisions := CheckAgentCollisions(agents, "")
	if len(collisions) != 1 {
		t.Fatalf("expected 1 collision, got %d", len(collisions))
	}
	if collisions[0].FlatName != "team__helper.md" {
		t.Errorf("collision FlatName = %q", collisions[0].FlatName)
	}
}

func TestSyncAgentsToTarget_NewLinks(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	// Create agent source files
	os.WriteFile(filepath.Join(sourceDir, "tutor.md"), []byte("# Tutor"), 0644)
	os.WriteFile(filepath.Join(sourceDir, "reviewer.md"), []byte("# Reviewer"), 0644)

	agents := []resource.DiscoveredResource{
		{FlatName: "tutor.md", AbsPath: filepath.Join(sourceDir, "tutor.md")},
		{FlatName: "reviewer.md", AbsPath: filepath.Join(sourceDir, "reviewer.md")},
	}

	result, err := SyncAgentsToTarget(agents, targetDir, false, false)
	if err != nil {
		t.Fatalf("SyncAgentsToTarget: %v", err)
	}

	if len(result.Linked) != 2 {
		t.Errorf("expected 2 linked, got %d", len(result.Linked))
	}

	// Verify symlinks exist
	for _, name := range []string{"tutor.md", "reviewer.md"} {
		linkPath := filepath.Join(targetDir, name)
		info, err := os.Lstat(linkPath)
		if err != nil {
			t.Errorf("expected symlink %s to exist", name)
			continue
		}
		if info.Mode()&os.ModeSymlink == 0 {
			t.Errorf("expected %s to be a symlink", name)
		}
	}
}

func TestSyncAgentsToTarget_ExistingSymlinkCorrect(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	srcFile := filepath.Join(sourceDir, "tutor.md")
	os.WriteFile(srcFile, []byte("# Tutor"), 0644)

	// Pre-create correct symlink
	os.Symlink(srcFile, filepath.Join(targetDir, "tutor.md"))

	agents := []resource.DiscoveredResource{
		{FlatName: "tutor.md", AbsPath: srcFile},
	}

	result, err := SyncAgentsToTarget(agents, targetDir, false, false)
	if err != nil {
		t.Fatalf("SyncAgentsToTarget: %v", err)
	}

	if len(result.Linked) != 1 {
		t.Errorf("expected 1 linked (existing correct), got %d", len(result.Linked))
	}
	if len(result.Updated) != 0 {
		t.Errorf("expected 0 updated, got %d", len(result.Updated))
	}
}

func TestSyncAgentsToTarget_LocalFileSkipped(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	srcFile := filepath.Join(sourceDir, "tutor.md")
	os.WriteFile(srcFile, []byte("# Tutor source"), 0644)

	// Pre-create local file (not a symlink)
	os.WriteFile(filepath.Join(targetDir, "tutor.md"), []byte("# Local tutor"), 0644)

	agents := []resource.DiscoveredResource{
		{FlatName: "tutor.md", AbsPath: srcFile},
	}

	result, err := SyncAgentsToTarget(agents, targetDir, false, false)
	if err != nil {
		t.Fatalf("SyncAgentsToTarget: %v", err)
	}

	if len(result.Skipped) != 1 {
		t.Errorf("expected 1 skipped, got %d", len(result.Skipped))
	}
}

func TestSyncAgentsToTarget_ForceReplacesLocal(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	srcFile := filepath.Join(sourceDir, "tutor.md")
	os.WriteFile(srcFile, []byte("# Tutor source"), 0644)

	os.WriteFile(filepath.Join(targetDir, "tutor.md"), []byte("# Local"), 0644)

	agents := []resource.DiscoveredResource{
		{FlatName: "tutor.md", AbsPath: srcFile},
	}

	result, err := SyncAgentsToTarget(agents, targetDir, false, true)
	if err != nil {
		t.Fatalf("SyncAgentsToTarget: %v", err)
	}

	if len(result.Updated) != 1 {
		t.Errorf("expected 1 updated, got %d", len(result.Updated))
	}

	// Should now be a symlink
	info, _ := os.Lstat(filepath.Join(targetDir, "tutor.md"))
	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("expected symlink after force")
	}
}

func TestPruneOrphanAgentLinks(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	// Create source file and active symlink
	srcFile := filepath.Join(sourceDir, "active.md")
	os.WriteFile(srcFile, []byte("# Active"), 0644)
	os.Symlink(srcFile, filepath.Join(targetDir, "active.md"))

	// Create orphan symlink
	orphanSrc := filepath.Join(sourceDir, "orphan.md")
	os.WriteFile(orphanSrc, []byte("# Orphan"), 0644)
	os.Symlink(orphanSrc, filepath.Join(targetDir, "orphan.md"))

	// Create non-symlink file (should not be removed)
	os.WriteFile(filepath.Join(targetDir, "local.md"), []byte("# Local"), 0644)

	agents := []resource.DiscoveredResource{
		{FlatName: "active.md"},
	}

	removed, err := PruneOrphanAgentLinks(targetDir, sourceDir, agents, nil, false)
	if err != nil {
		t.Fatalf("PruneOrphanAgentLinks: %v", err)
	}

	if len(removed) != 1 {
		t.Fatalf("expected 1 removed, got %d: %v", len(removed), removed)
	}
	if removed[0] != "orphan.md" {
		t.Errorf("expected orphan.md removed, got %q", removed[0])
	}

	// local.md should still exist
	if _, err := os.Stat(filepath.Join(targetDir, "local.md")); err != nil {
		t.Error("local.md should not be removed")
	}
}

// A link the user made to an agent outside the source is not skillshare's to remove.
func TestPruneOrphanAgentLinks_KeepsExternalLink(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	extFile := filepath.Join(t.TempDir(), "mine.md")
	os.WriteFile(extFile, []byte("# Mine"), 0644)
	link := filepath.Join(targetDir, "mine.md")
	os.Symlink(extFile, link)

	removed, err := PruneOrphanAgentLinks(targetDir, sourceDir, nil, nil, false)
	if err != nil {
		t.Fatalf("PruneOrphanAgentLinks: %v", err)
	}
	if len(removed) != 0 {
		t.Errorf("expected external link kept, removed: %v", removed)
	}
	if _, err := os.Lstat(link); err != nil {
		t.Error("external link should not be removed")
	}
}

// A link left behind by an old source location is broken and still pruned.
func TestPruneOrphanAgentLinks_RemovesBrokenExternalLink(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	os.Symlink(filepath.Join(t.TempDir(), "moved.md"), filepath.Join(targetDir, "moved.md"))

	removed, err := PruneOrphanAgentLinks(targetDir, sourceDir, nil, nil, false)
	if err != nil {
		t.Fatalf("PruneOrphanAgentLinks: %v", err)
	}
	if len(removed) != 1 {
		t.Errorf("expected broken link removed, got %v", removed)
	}
}

// Relative links are written from the target's real directory, so an orphan
// under a symlinked target directory must still resolve into the source.
func TestPruneOrphanAgentLinks_RelativeLinkUnderSymlinkedTarget(t *testing.T) {
	tmp := t.TempDir()
	sourceDir := filepath.Join(tmp, "proj", ".skillshare", "agents")
	realDir := filepath.Join(tmp, "home", "dotfiles", "claude") // deeper than the lexical path
	os.MkdirAll(sourceDir, 0755)
	os.MkdirAll(filepath.Join(realDir, "agents"), 0755)
	os.Symlink(realDir, filepath.Join(tmp, "proj", ".claude"))
	targetDir := filepath.Join(tmp, "proj", ".claude", "agents")

	srcFile := filepath.Join(sourceDir, "gone.md")
	os.WriteFile(srcFile, []byte("# Gone"), 0644)
	link := filepath.Join(targetDir, "gone.md")
	if err := createLink(link, srcFile, true); err != nil {
		t.Fatal(err)
	}
	// Keep the link live so only path resolution decides, not broken-link cleanup.
	removed, err := PruneOrphanAgentLinks(targetDir, sourceDir, nil, nil, false)
	if err != nil {
		t.Fatalf("PruneOrphanAgentLinks: %v", err)
	}
	if len(removed) != 1 {
		t.Errorf("expected orphan relative link removed, got %v", removed)
	}
}

// skipUnlessPermissionsEnforced skips where chmod cannot deny access.
func skipUnlessPermissionsEnforced(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires POSIX permissions enforced for a non-root user")
	}
}

// A link whose referent cannot be read is not proven broken, so it stays.
func TestPruneOrphanAgentLinks_KeepsLinkItCannotStat(t *testing.T) {
	skipUnlessPermissionsEnforced(t)
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	locked := filepath.Join(t.TempDir(), "locked")
	os.MkdirAll(locked, 0755)
	os.WriteFile(filepath.Join(locked, "mine.md"), []byte("# Mine"), 0644)
	link := filepath.Join(targetDir, "mine.md")
	os.Symlink(filepath.Join(locked, "mine.md"), link)
	os.Chmod(locked, 0)
	t.Cleanup(func() { os.Chmod(locked, 0755) })

	removed, err := PruneOrphanAgentLinks(targetDir, sourceDir, nil, nil, false)
	if err != nil {
		t.Fatalf("PruneOrphanAgentLinks: %v", err)
	}
	if len(removed) != 0 {
		t.Errorf("expected unreadable link kept, removed: %v", removed)
	}
	if _, err := os.Lstat(link); err != nil {
		t.Error("unreadable link should not be removed")
	}
}

// A failed removal is an error, not a reported removal.
func TestPruneOrphanAgentLinks_ReportsRemoveFailure(t *testing.T) {
	skipUnlessPermissionsEnforced(t)
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	orphan := filepath.Join(sourceDir, "orphan.md")
	os.WriteFile(orphan, []byte("# Orphan"), 0644)
	os.Symlink(orphan, filepath.Join(targetDir, "orphan.md"))
	os.Chmod(targetDir, 0555)
	t.Cleanup(func() { os.Chmod(targetDir, 0755) })

	removed, err := PruneOrphanAgentLinks(targetDir, sourceDir, nil, nil, false)
	if err == nil {
		t.Error("expected an error for the failed removal")
	}
	if len(removed) != 0 {
		t.Errorf("failed removal reported as removed: %v", removed)
	}
}

func TestPruneOrphanAgentLinks_NonExistentDir(t *testing.T) {
	removed, err := PruneOrphanAgentLinks("/nonexistent/path", "", nil, nil, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(removed) != 0 {
		t.Errorf("expected 0 removed, got %d", len(removed))
	}
}

func TestFindLocalAgentsAndPullAgents(t *testing.T) {
	targetDir := t.TempDir()
	sourceDir := t.TempDir()

	// Create a local (non-symlink) agent file in target
	os.WriteFile(filepath.Join(targetDir, "new-agent.md"), []byte("# New agent"), 0644)

	// Create a symlink (should be skipped)
	srcFile := filepath.Join(sourceDir, "existing.md")
	os.WriteFile(srcFile, []byte("# Existing"), 0644)
	os.Symlink(srcFile, filepath.Join(targetDir, "existing.md"))

	// Create README (should be skipped)
	os.WriteFile(filepath.Join(targetDir, "README.md"), []byte("# Readme"), 0644)

	// Create non-md file (should be skipped)
	os.WriteFile(filepath.Join(targetDir, "config.yaml"), []byte("key: val"), 0644)

	collectDir := t.TempDir()
	agents, err := FindLocalAgents(targetDir, collectDir)
	if err != nil {
		t.Fatalf("FindLocalAgents: %v", err)
	}

	if len(agents) != 1 {
		t.Fatalf("expected 1 local agent, got %d: %v", len(agents), agents)
	}
	if agents[0].Name != "new-agent.md" {
		t.Errorf("agent name = %q, want %q", agents[0].Name, "new-agent.md")
	}

	result, err := PullAgents(agents, collectDir, PullOptions{})
	if err != nil {
		t.Fatalf("PullAgents: %v", err)
	}
	if len(result.Pulled) != 1 || result.Pulled[0] != "new-agent.md" {
		t.Fatalf("expected pulled=[new-agent.md], got %#v", result)
	}

	// Verify file was copied
	data, err := os.ReadFile(filepath.Join(collectDir, "new-agent.md"))
	if err != nil {
		t.Fatalf("collected file not found: %v", err)
	}
	if string(data) != "# New agent" {
		t.Errorf("collected content = %q", string(data))
	}
}

func TestFindLocalAgents_TargetSymlinkToSource_ReturnsEmpty(t *testing.T) {
	sourceDir := t.TempDir()
	targetParent := t.TempDir()
	targetDir := filepath.Join(targetParent, "agents")

	os.WriteFile(filepath.Join(sourceDir, "tutor.md"), []byte("# Tutor"), 0644)
	os.Symlink(sourceDir, targetDir)

	agents, err := FindLocalAgents(targetDir, sourceDir)
	if err != nil {
		t.Fatalf("FindLocalAgents: %v", err)
	}
	if len(agents) != 0 {
		t.Fatalf("expected 0 local agents, got %d", len(agents))
	}
}

func TestPullAgents_PreviewMatchesApplyForSameName(t *testing.T) {
	first, second, source := t.TempDir(), t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(first, "tutor.md"), "first")
	writeFile(t, filepath.Join(second, "tutor.md"), "second")
	agents := []LocalAgentInfo{
		{Name: "tutor.md", Path: filepath.Join(first, "tutor.md")},
		{Name: "tutor.md", Path: filepath.Join(second, "tutor.md")},
	}
	preview, err := PullAgents(agents, source, PullOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	applied, err := PullAgents(agents, source, PullOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(preview.Pulled, applied.Pulled) || !slices.Equal(preview.Skipped, applied.Skipped) {
		t.Errorf("preview %+v, applied %+v", preview, applied)
	}
}

func TestPullAgents_SkipsExistingWithoutForce(t *testing.T) {
	targetDir := t.TempDir()
	collectDir := t.TempDir()

	os.WriteFile(filepath.Join(targetDir, "agent.md"), []byte("# Target"), 0644)
	os.WriteFile(filepath.Join(collectDir, "agent.md"), []byte("# Source"), 0644)

	agents, err := FindLocalAgents(targetDir, collectDir)
	if err != nil {
		t.Fatalf("FindLocalAgents: %v", err)
	}

	result, err := PullAgents(agents, collectDir, PullOptions{})
	if err != nil {
		t.Fatalf("PullAgents: %v", err)
	}
	if len(result.Skipped) != 1 || result.Skipped[0] != "agent.md" {
		t.Fatalf("expected skipped=[agent.md], got %#v", result)
	}

	data, err := os.ReadFile(filepath.Join(collectDir, "agent.md"))
	if err != nil {
		t.Fatalf("read source agent: %v", err)
	}
	if string(data) != "# Source" {
		t.Fatalf("source agent should remain unchanged, got %q", string(data))
	}
}

func TestPullAgents_ForceOverwritesExisting(t *testing.T) {
	targetDir := t.TempDir()
	collectDir := t.TempDir()

	os.WriteFile(filepath.Join(targetDir, "agent.md"), []byte("# Target"), 0644)
	os.WriteFile(filepath.Join(collectDir, "agent.md"), []byte("# Source"), 0644)

	agents, err := FindLocalAgents(targetDir, collectDir)
	if err != nil {
		t.Fatalf("FindLocalAgents: %v", err)
	}

	result, err := PullAgents(agents, collectDir, PullOptions{Force: true})
	if err != nil {
		t.Fatalf("PullAgents: %v", err)
	}
	if len(result.Pulled) != 1 || result.Pulled[0] != "agent.md" {
		t.Fatalf("expected pulled=[agent.md], got %#v", result)
	}

	data, err := os.ReadFile(filepath.Join(collectDir, "agent.md"))
	if err != nil {
		t.Fatalf("read source agent: %v", err)
	}
	if string(data) != "# Target" {
		t.Fatalf("source agent should be overwritten, got %q", string(data))
	}
}

// --- Symlink mode tests ---

func TestSyncAgents_SymlinkMode_NewDir(t *testing.T) {
	sourceDir := t.TempDir()
	os.WriteFile(filepath.Join(sourceDir, "tutor.md"), []byte("# Tutor"), 0644)

	targetDir := filepath.Join(t.TempDir(), "agents")

	result, err := SyncAgents(nil, sourceDir, targetDir, "symlink", false, false)
	if err != nil {
		t.Fatalf("SyncAgents symlink: %v", err)
	}

	if len(result.Linked) != 1 {
		t.Errorf("expected 1 linked, got %d", len(result.Linked))
	}

	// targetDir should be a symlink to sourceDir
	info, err := os.Lstat(targetDir)
	if err != nil {
		t.Fatalf("Lstat: %v", err)
	}
	if !utils.IsLinkMode(targetDir, info.Mode()) {
		t.Error("expected targetDir to be a symlink")
	}
}

func TestSyncAgents_SymlinkMode_AlreadyCorrect(t *testing.T) {
	sourceDir := t.TempDir()
	parentDir := t.TempDir()
	targetDir := filepath.Join(parentDir, "agents")

	os.Symlink(sourceDir, targetDir)

	result, err := SyncAgents(nil, sourceDir, targetDir, "symlink", false, false)
	if err != nil {
		t.Fatalf("SyncAgents symlink: %v", err)
	}

	if len(result.Linked) != 1 {
		t.Errorf("expected 1 linked (already correct), got %d", len(result.Linked))
	}
	if len(result.Updated) != 0 {
		t.Errorf("expected 0 updated, got %d", len(result.Updated))
	}
}

func TestSyncAgents_SymlinkMode_RealDirSkipped(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir() // real directory
	if err := os.WriteFile(filepath.Join(targetDir, "mine.md"), []byte("own"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := SyncAgents(nil, sourceDir, targetDir, "symlink", false, false)
	if err != nil {
		t.Fatalf("SyncAgents symlink: %v", err)
	}

	if len(result.Skipped) != 1 {
		t.Errorf("expected 1 skipped, got %d", len(result.Skipped))
	}
}

// Regression for #2032: after a switch to symlink mode the folder skillshare had
// filled was kept, so new agents never arrived.
func TestSyncAgents_SymlinkMode_ReplacesWhatSyncWrote(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		for _, own := range []string{"", "mine.md", "tutor.md"} {
			t.Run(mode+"/"+own, func(t *testing.T) {
				sourceDir, targetDir := t.TempDir(), filepath.Join(t.TempDir(), "agents")
				src := filepath.Join(sourceDir, "tutor.md")
				if err := os.WriteFile(src, []byte("# Tutor"), 0o644); err != nil {
					t.Fatal(err)
				}
				agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: src}}
				if _, err := SyncAgents(agents, sourceDir, targetDir, mode, false, false); err != nil {
					t.Fatal(err)
				}
				if own != "" { // a file of the user's, or an edit of the copy
					path := filepath.Join(targetDir, own)
					os.Remove(path)
					if err := os.WriteFile(path, []byte("own"), 0o644); err != nil {
						t.Fatal(err)
					}
				}

				result, err := SyncAgents(agents, sourceDir, targetDir, "symlink", false, false)
				if err != nil {
					t.Fatal(err)
				}
				if linked := utils.IsSymlinkOrJunction(targetDir); linked != (own == "") {
					t.Errorf("folder linked = %v, result %+v", linked, result)
				}
				if own != "" {
					if data, _ := os.ReadFile(filepath.Join(targetDir, own)); string(data) != "own" {
						t.Errorf("the user's %s = %q", own, data)
					}
				}
			})
		}
	}
}

// The switch also reaches a folder that skillshare left empty, and one whose
// source agent is itself a link to a file elsewhere (dotfiles). It keeps a
// folder that an extra converts into.
func TestSyncAgents_SymlinkMode_FolderItMayReplace(t *testing.T) {
	for name, linked := range map[string]bool{
		"empty": true, "linked source": true, "copy of a disabled agent": true,
		"extra output": false, "extra copy": false, "link to another folder": false,
	} {
		t.Run(name, func(t *testing.T) {
			sourceDir, targetDir := t.TempDir(), t.TempDir()
			switch name {
			case "linked source":
				outside, src := filepath.Join(t.TempDir(), "ext.md"), filepath.Join(sourceDir, "ext.md")
				if err := os.WriteFile(outside, []byte("# Ext"), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(outside, src); err != nil {
					t.Skipf("cannot create a file link: %v", err)
				}
				agents := []resource.DiscoveredResource{{FlatName: "ext.md", AbsPath: src}}
				if _, err := SyncAgents(agents, sourceDir, targetDir, "merge", false, false); err != nil {
					t.Fatal(err)
				}
			case "copy of a disabled agent":
				for path, text := range map[string]string{
					filepath.Join(sourceDir, "off.md"): "# Off", filepath.Join(targetDir, "off.md"): "# Off",
					filepath.Join(sourceDir, ".agentignore"): "off.md\n",
				} {
					if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				copies := loadCopyTracker(targetDir)
				copies.record("off.md", "")
				if err := copies.save(); err != nil {
					t.Fatal(err)
				}
			case "extra copy": // as a merge extra writes it where no file link can be made
				if err := os.WriteFile(filepath.Join(targetDir, "notes.md"), []byte("notes"), 0o644); err != nil {
					t.Fatal(err)
				}
				copies := loadCopyTracker(targetDir)
				copies.record("notes.md", "")
				if err := copies.save(); err != nil {
					t.Fatal(err)
				}
			case "link to another folder":
				if err := os.Symlink(t.TempDir(), filepath.Join(targetDir, "mine")); err != nil {
					t.Skipf("cannot create a link: %v", err)
				}
			case "extra output":
				if err := os.WriteFile(filepath.Join(targetDir, "extra.md"), []byte("converted"), 0o644); err != nil {
					t.Fatal(err)
				}
				copies := loadCopyTracker(targetDir)
				copies.record("extra.md", "")
				copies.recordSourceDir("extra.md", t.TempDir())
				if err := copies.save(); err != nil {
					t.Fatal(err)
				}
			}
			result, err := SyncAgents(nil, sourceDir, targetDir, "symlink", false, false)
			if err != nil {
				t.Fatal(err)
			}
			if got := utils.IsSymlinkOrJunction(targetDir); got != linked {
				t.Errorf("folder linked = %v, want %v; result %+v", got, linked, result)
			}
		})
	}
}

// The dashboard stores an agents path as typed. A trailing slash removed the
// folder and then failed to put the link in its place, and once linked it looked
// like the source itself, which stopped every later sync.
func TestRunAgentSync_SymlinkMode_PathWithATrailingSlash(t *testing.T) {
	sourceDir, targetDir := t.TempDir(), filepath.Join(t.TempDir(), "agents")
	if err := os.Mkdir(targetDir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(sourceDir, "tutor.md")
	if err := os.WriteFile(src, []byte("# Tutor"), 0o644); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", RelPath: "tutor.md", AbsPath: src}}
	typed := targetDir + string(filepath.Separator)
	for i, mode := range []string{"symlink", "symlink", "copy", "symlink", "merge"} {
		target := AgentTarget{Name: "claude", Path: typed, Config: config.ResourceTargetConfig{Mode: mode}}
		res := RunAgentSync([]AgentTarget{target}, agents, AgentRunOptions{Source: sourceDir, ResolveExtension: func(string) (*ExtensionSpec, error) { return nil, nil }})[0]
		if res.Err != nil || res.SyncErr != nil {
			t.Fatalf("sync %d in %s mode: %v, %v", i, mode, res.Err, res.SyncErr)
		}
		if linked := AgentsFolderLinked(typed, sourceDir); linked != (mode == "symlink") {
			t.Fatalf("sync %d in %s mode: folder linked = %v", i, mode, linked)
		}
		if data, _ := os.ReadFile(src); string(data) != "# Tutor" {
			t.Fatalf("sync %d in %s mode changed the source", i, mode)
		}
	}
}

func TestAgentsFolderChange_NoSourceToLinkTo(t *testing.T) {
	if got := AgentsFolderChange(t.TempDir(), filepath.Join(t.TempDir(), "gone")); got != "" {
		t.Errorf("change = %q, want none: sync does nothing without a source", got)
	}
}

// A folder that cannot become a link keeps what is in it, and the next sync that
// can make the link does.
func TestSyncAgents_SymlinkMode_KeepsTheFolderWhenNoLinkCanBeMade(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a folder this user cannot write to")
	}
	for _, force := range []bool{false, true} {
		sourceDir, parent := t.TempDir(), t.TempDir()
		targetDir, src := filepath.Join(parent, "agents"), filepath.Join(sourceDir, "tutor.md")
		if err := os.WriteFile(src, []byte("# Tutor"), 0o644); err != nil {
			t.Fatal(err)
		}
		agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: src}}
		if _, err := SyncAgents(agents, sourceDir, targetDir, "copy", false, false); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(parent, 0o555); err != nil {
			t.Fatal(err)
		}
		_, err := SyncAgents(agents, sourceDir, targetDir, "symlink", false, force)
		if chmodErr := os.Chmod(parent, 0o755); chmodErr != nil {
			t.Fatal(chmodErr)
		}
		if err == nil {
			t.Errorf("force %v: the sync reported success", force)
		}
		if data, _ := os.ReadFile(filepath.Join(targetDir, "tutor.md")); string(data) != "# Tutor" {
			t.Errorf("force %v: the copy was lost", force)
		}
		if _, err := SyncAgents(agents, sourceDir, targetDir, "symlink", false, force); err != nil || !utils.IsSymlinkOrJunction(targetDir) {
			t.Errorf("force %v: the next sync did not link the folder: %v", force, err)
		}
	}
}

// --- Copy mode tests ---

func TestSyncAgents_CopyMode_NewFiles(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	os.WriteFile(filepath.Join(sourceDir, "tutor.md"), []byte("# Tutor"), 0644)

	agents := []resource.DiscoveredResource{
		{FlatName: "tutor.md", AbsPath: filepath.Join(sourceDir, "tutor.md")},
	}

	result, err := SyncAgents(agents, sourceDir, targetDir, "copy", false, false)
	if err != nil {
		t.Fatalf("SyncAgents copy: %v", err)
	}

	if len(result.Linked) != 1 {
		t.Errorf("expected 1 linked (new copy), got %d", len(result.Linked))
	}

	// Verify it's a real file, not a symlink
	info, _ := os.Lstat(filepath.Join(targetDir, "tutor.md"))
	if info.Mode()&os.ModeSymlink != 0 {
		t.Error("copy mode should create real files, not symlinks")
	}

	data, _ := os.ReadFile(filepath.Join(targetDir, "tutor.md"))
	if string(data) != "# Tutor" {
		t.Errorf("content = %q", string(data))
	}
}

func TestSyncAgents_CopyMode_SameContent(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	os.WriteFile(filepath.Join(sourceDir, "tutor.md"), []byte("# Same"), 0644)
	os.WriteFile(filepath.Join(targetDir, "tutor.md"), []byte("# Same"), 0644)

	agents := []resource.DiscoveredResource{
		{FlatName: "tutor.md", AbsPath: filepath.Join(sourceDir, "tutor.md")},
	}

	result, err := SyncAgents(agents, sourceDir, targetDir, "copy", false, false)
	if err != nil {
		t.Fatalf("SyncAgents copy: %v", err)
	}

	if len(result.Linked) != 1 {
		t.Errorf("expected 1 linked (same content), got %d", len(result.Linked))
	}
	if len(result.Updated) != 0 {
		t.Errorf("expected 0 updated, got %d", len(result.Updated))
	}
}

func TestSyncAgents_CopyMode_DifferentContent(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	agents := []resource.DiscoveredResource{
		{FlatName: "tutor.md", AbsPath: filepath.Join(sourceDir, "tutor.md")},
	}
	os.WriteFile(filepath.Join(sourceDir, "tutor.md"), []byte("# Old"), 0644)
	if _, err := SyncAgents(agents, sourceDir, targetDir, "copy", false, false); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(sourceDir, "tutor.md"), []byte("# New"), 0644)

	result, err := SyncAgents(agents, sourceDir, targetDir, "copy", false, false)
	if err != nil {
		t.Fatalf("SyncAgents copy: %v", err)
	}

	if len(result.Updated) != 1 {
		t.Errorf("expected 1 updated, got %d", len(result.Updated))
	}

	data, _ := os.ReadFile(filepath.Join(targetDir, "tutor.md"))
	if string(data) != "# New" {
		t.Errorf("content = %q, want %q", string(data), "# New")
	}
}

// copyModeFixture syncs the named agents into a fresh target in copy mode.
func copyModeFixture(t *testing.T, names ...string) (sourceDir, targetDir string, agents []resource.DiscoveredResource) {
	t.Helper()
	sourceDir = t.TempDir()
	targetDir = t.TempDir()
	for _, name := range names {
		src := filepath.Join(sourceDir, name)
		os.WriteFile(src, []byte("# "+name), 0644)
		agents = append(agents, resource.DiscoveredResource{FlatName: name, AbsPath: src})
	}
	if _, err := SyncAgents(agents, sourceDir, targetDir, "copy", false, false); err != nil {
		t.Fatal(err)
	}
	return sourceDir, targetDir, agents
}

func TestPruneOrphanAgentCopies(t *testing.T) {
	_, targetDir, agents := copyModeFixture(t, "active.md", "orphan.md")
	os.WriteFile(filepath.Join(targetDir, "README.md"), []byte("# Readme"), 0644) // conventional, skip

	removed, err := PruneOrphanAgentCopies(targetDir, agents[:1], "", nil, false)
	if err != nil {
		t.Fatalf("PruneOrphanAgentCopies: %v", err)
	}

	if len(removed) != 1 || removed[0] != "orphan.md" {
		t.Errorf("expected [orphan.md] removed, got %v", removed)
	}

	// README.md should still exist
	if _, err := os.Stat(filepath.Join(targetDir, "README.md")); err != nil {
		t.Error("README.md should not be removed")
	}
}

// An agent file the user put in a copy-mode target was never copied by skillshare.
func TestPruneOrphanAgentCopies_KeepsUntrackedLocalFile(t *testing.T) {
	_, targetDir, _ := copyModeFixture(t, "active.md")
	mine := filepath.Join(targetDir, "mine.md")
	os.WriteFile(mine, []byte("# Mine"), 0644)

	removed, err := PruneOrphanAgentCopies(targetDir, nil, "", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 1 || removed[0] != "active.md" {
		t.Errorf("expected only the tracked copy removed, got %v", removed)
	}
	if _, err := os.Stat(mine); err != nil {
		t.Error("user's own agent file must be preserved")
	}
}

func TestPruneOrphanAgentCopies_KeepsEditedCopy(t *testing.T) {
	_, targetDir, _ := copyModeFixture(t, "orphan.md")
	edited := filepath.Join(targetDir, "orphan.md")
	os.WriteFile(edited, []byte("# Edited by hand"), 0644)

	if _, err := PruneOrphanAgentCopies(targetDir, nil, "", nil, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(edited); err != nil {
		t.Error("an edited copy must be preserved")
	}
}

// Copies made before tracking existed are adopted while their agent is still synced.
func TestSyncAgents_CopyAdoptsExistingCopies(t *testing.T) {
	sourceDir, targetDir, agents := copyModeFixture(t, "tutor.md")
	RemoveManifest(targetDir)

	if _, err := SyncAgents(agents, sourceDir, targetDir, "copy", false, false); err != nil {
		t.Fatal(err)
	}
	removed, err := PruneOrphanAgentCopies(targetDir, nil, "", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 1 {
		t.Errorf("expected the adopted copy pruned, got %v", removed)
	}
}

// A copy made before tracking, still identical to its agent, is a stale
// pre-transform output once the target emits a renamed file.
func TestPruneOrphanAgentCopies_RemovesUntrackedPreTransformCopy(t *testing.T) {
	sourceDir, agents, spec := agentTransformFixture(t)
	spec.OutputExt = "toml"
	targetDir := t.TempDir()
	stale := filepath.Join(targetDir, "tutor.md")
	os.WriteFile(stale, []byte("body"), 0644)
	mine := filepath.Join(targetDir, "other.md")
	os.WriteFile(mine, []byte("mine"), 0644)

	if _, err := SyncAgentsTransform(agents, sourceDir, targetDir, "", spec, false, false); err != nil {
		t.Fatal(err)
	}
	if _, err := PruneOrphanAgentCopies(targetDir, agents, "toml", nil, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("stale tutor.md should be pruned once the target emits tutor.toml")
	}
	if _, err := os.Stat(mine); err != nil {
		t.Error("an unrelated local file must be preserved")
	}
}

func TestPruneOrphanAgentCopies_ReportsRemoveFailure(t *testing.T) {
	skipUnlessPermissionsEnforced(t)
	_, targetDir, _ := copyModeFixture(t, "orphan.md")
	os.Chmod(targetDir, 0555)
	t.Cleanup(func() { os.Chmod(targetDir, 0755) })

	removed, err := PruneOrphanAgentCopies(targetDir, nil, "", nil, false)
	if err == nil {
		t.Error("expected an error for the failed removal")
	}
	if len(removed) != 0 {
		t.Errorf("failed removal reported as removed: %v", removed)
	}
}

// --- Dispatch tests ---

func TestSyncAgents_DefaultIsMerge(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	os.WriteFile(filepath.Join(sourceDir, "a.md"), []byte("# A"), 0644)

	agents := []resource.DiscoveredResource{
		{FlatName: "a.md", AbsPath: filepath.Join(sourceDir, "a.md")},
	}

	result, err := SyncAgents(agents, sourceDir, targetDir, "", false, false)
	if err != nil {
		t.Fatalf("SyncAgents default: %v", err)
	}

	if len(result.Linked) != 1 {
		t.Errorf("expected 1 linked, got %d", len(result.Linked))
	}

	// Should be a symlink (merge mode)
	info, _ := os.Lstat(filepath.Join(targetDir, "a.md"))
	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("default mode should create symlinks (merge)")
	}
}

func TestSyncAgents_MergeMode_NestedSameBasename_IsStable(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(sourceDir, "team-a"), 0o755); err != nil {
		t.Fatalf("mkdir team-a: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(sourceDir, "team-b"), 0o755); err != nil {
		t.Fatalf("mkdir team-b: %v", err)
	}

	teamAPath := filepath.Join(sourceDir, "team-a", "helper.md")
	teamBPath := filepath.Join(sourceDir, "team-b", "helper.md")
	if err := os.WriteFile(teamAPath, []byte("# Team A"), 0o644); err != nil {
		t.Fatalf("write team-a helper: %v", err)
	}
	if err := os.WriteFile(teamBPath, []byte("# Team B"), 0o644); err != nil {
		t.Fatalf("write team-b helper: %v", err)
	}

	agents, err := resource.AgentKind{}.Discover(sourceDir)
	if err != nil {
		t.Fatalf("discover agents: %v", err)
	}
	if len(agents) != 2 {
		t.Fatalf("expected 2 agents, got %d", len(agents))
	}

	first, err := SyncAgents(agents, sourceDir, targetDir, "merge", false, false)
	if err != nil {
		t.Fatalf("first sync: %v", err)
	}
	if len(first.Linked) != 2 {
		t.Fatalf("first sync: expected 2 linked, got %d", len(first.Linked))
	}
	if len(first.Updated) != 0 {
		t.Fatalf("first sync: expected 0 updated, got %d", len(first.Updated))
	}

	second, err := SyncAgents(agents, sourceDir, targetDir, "merge", false, false)
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if len(second.Linked) != 2 {
		t.Fatalf("second sync: expected 2 linked, got %d", len(second.Linked))
	}
	if len(second.Updated) != 0 {
		t.Fatalf("second sync: expected 0 updated, got %d", len(second.Updated))
	}

	linkA, err := os.Readlink(filepath.Join(targetDir, "team-a__helper.md"))
	if err != nil {
		t.Fatalf("readlink team-a target: %v", err)
	}
	// EvalSymlinks to handle macOS /var → /private/var alias.
	wantA, _ := filepath.EvalSymlinks(teamAPath)
	gotA, _ := filepath.EvalSymlinks(linkA)
	if gotA != wantA {
		t.Fatalf("team-a symlink = %q, want %q", linkA, teamAPath)
	}

	linkB, err := os.Readlink(filepath.Join(targetDir, "team-b__helper.md"))
	if err != nil {
		t.Fatalf("readlink team-b target: %v", err)
	}
	wantB, _ := filepath.EvalSymlinks(teamBPath)
	gotB, _ := filepath.EvalSymlinks(linkB)
	if gotB != wantB {
		t.Fatalf("team-b symlink = %q, want %q", linkB, teamBPath)
	}
}

func TestSyncAgents_MergeMode_ProjectUsesRelativeSymlink(t *testing.T) {
	projectRoot := t.TempDir()
	sourceDir := filepath.Join(projectRoot, ".skillshare", "agents")
	targetDir := filepath.Join(projectRoot, ".claude", "agents")
	if err := os.MkdirAll(sourceDir, 0755); err != nil {
		t.Fatal(err)
	}

	srcFile := filepath.Join(sourceDir, "reviewer.md")
	if err := os.WriteFile(srcFile, []byte("# Reviewer"), 0644); err != nil {
		t.Fatal(err)
	}

	agents := []resource.DiscoveredResource{
		{FlatName: "reviewer.md", AbsPath: srcFile},
	}

	if _, err := SyncAgents(agents, sourceDir, targetDir, "merge", false, false, projectRoot); err != nil {
		t.Fatalf("SyncAgents merge: %v", err)
	}

	link, err := os.Readlink(filepath.Join(targetDir, "reviewer.md"))
	if err != nil {
		t.Fatalf("readlink: %v", err)
	}
	if filepath.IsAbs(link) {
		t.Fatalf("expected project agent symlink to be relative, got %q", link)
	}
}

func TestSyncAgents_SymlinkMode_ProjectUsesRelativeSymlink(t *testing.T) {
	projectRoot := t.TempDir()
	sourceDir := filepath.Join(projectRoot, ".skillshare", "agents")
	targetDir := filepath.Join(projectRoot, ".claude", "agents")
	if err := os.MkdirAll(sourceDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sourceDir, "reviewer.md"), []byte("# Reviewer"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := SyncAgents(nil, sourceDir, targetDir, "symlink", false, false, projectRoot); err != nil {
		t.Fatalf("SyncAgents symlink: %v", err)
	}

	link, err := os.Readlink(targetDir)
	if err != nil {
		t.Fatalf("readlink: %v", err)
	}
	if filepath.IsAbs(link) {
		t.Fatalf("expected project agent directory symlink to be relative, got %q", link)
	}
}

func TestSyncAgents_MergeMode_ReformatsProjectAgentSymlink(t *testing.T) {
	projectRoot := t.TempDir()
	sourceDir := filepath.Join(projectRoot, ".skillshare", "agents")
	targetDir := filepath.Join(projectRoot, ".claude", "agents")
	if err := os.MkdirAll(sourceDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		t.Fatal(err)
	}

	srcFile := filepath.Join(sourceDir, "reviewer.md")
	if err := os.WriteFile(srcFile, []byte("# Reviewer"), 0644); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(targetDir, "reviewer.md")
	if err := os.Symlink(srcFile, linkPath); err != nil {
		t.Fatal(err)
	}

	agents := []resource.DiscoveredResource{
		{FlatName: "reviewer.md", AbsPath: srcFile},
	}

	result, err := SyncAgents(agents, sourceDir, targetDir, "merge", false, false, projectRoot)
	if err != nil {
		t.Fatalf("SyncAgents merge: %v", err)
	}
	if len(result.Updated) != 1 {
		t.Fatalf("expected reformat to count as updated, got %#v", result)
	}

	link, err := os.Readlink(linkPath)
	if err != nil {
		t.Fatalf("readlink: %v", err)
	}
	if filepath.IsAbs(link) {
		t.Fatalf("expected reformatted project agent symlink to be relative, got %q", link)
	}
}

// TestSyncAgents_MergeMode_StableWhenSourceResolvesThroughSymlink reproduces the
// macOS /var → /private/var case on any platform: the project paths are expressed
// through a symlinked ancestor, while discovery records the agent's real
// (EvalSymlinks'd) AbsPath. A stable relative link must not be re-counted as
// "updated" on the second sync. Regression test for the agent-sync idempotency
// failure on macOS CI.
func TestSyncAgents_MergeMode_StableWhenSourceResolvesThroughSymlink(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.MkdirAll(real, 0755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(base, "alias")
	if err := os.Symlink(real, alias); err != nil {
		t.Fatal(err)
	}

	projectRoot := alias
	sourceDir := filepath.Join(alias, ".skillshare", "agents")
	targetDir := filepath.Join(alias, ".claude", "agents")
	if err := os.MkdirAll(sourceDir, 0755); err != nil {
		t.Fatal(err)
	}
	srcFile := filepath.Join(sourceDir, "reviewer.md")
	if err := os.WriteFile(srcFile, []byte("# Reviewer"), 0644); err != nil {
		t.Fatal(err)
	}

	// AbsPath mirrors real discovery, which resolves symlinked ancestors.
	realSrc, err := filepath.EvalSymlinks(srcFile)
	if err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{
		{FlatName: "reviewer.md", AbsPath: realSrc},
	}

	first, err := SyncAgents(agents, sourceDir, targetDir, "merge", false, false, projectRoot)
	if err != nil {
		t.Fatalf("first sync: %v", err)
	}
	if len(first.Updated) != 0 {
		t.Fatalf("first sync should not update, got %#v", first)
	}

	second, err := SyncAgents(agents, sourceDir, targetDir, "merge", false, false, projectRoot)
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	if len(second.Updated) != 0 {
		t.Fatalf("second sync should be stable (0 updated), got %#v", second)
	}
	if len(second.Linked) != 1 {
		t.Fatalf("second sync should re-link existing agent, got %#v", second)
	}
}

func TestPullAgents_DryRun(t *testing.T) {
	targetDir := t.TempDir()
	os.WriteFile(filepath.Join(targetDir, "agent.md"), []byte("# Agent"), 0644)

	collectDir := t.TempDir()
	agents, err := FindLocalAgents(targetDir, collectDir)
	if err != nil {
		t.Fatalf("FindLocalAgents: %v", err)
	}

	result, err := PullAgents(agents, collectDir, PullOptions{DryRun: true})
	if err != nil {
		t.Fatalf("PullAgents dry-run: %v", err)
	}

	if len(result.Pulled) != 1 {
		t.Fatalf("expected 1 collected in dry-run, got %d", len(result.Pulled))
	}

	// File should NOT exist (dry-run)
	if _, err := os.Stat(filepath.Join(collectDir, "agent.md")); err == nil {
		t.Error("file should not exist in dry-run")
	}
}

// agentTransformFixture creates source agent tutor.md and returns it with an
// uppercasing spec, so any write-through to the source is visible.
func agentTransformFixture(t *testing.T) (string, []resource.DiscoveredResource, *ExtensionSpec) {
	t.Helper()
	sourceDir := t.TempDir()
	src := filepath.Join(sourceDir, "tutor.md")
	if err := os.WriteFile(src, []byte("body"), 0644); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", RelPath: "tutor.md", AbsPath: src}}
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, Dir: sourceDir, Name: "upper"}
	return sourceDir, agents, spec
}

func assertSourceUntouched(t *testing.T, sourceDir string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(sourceDir, "tutor.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "body" {
		t.Errorf("source agent overwritten: %q", data)
	}
}

func TestSyncAgentsTransform_ReplacesLeftoverFileSymlink(t *testing.T) {
	sourceDir, agents, spec := agentTransformFixture(t)
	targetDir := t.TempDir()
	// Left over from merge mode.
	if err := os.Symlink(agents[0].AbsPath, filepath.Join(targetDir, "tutor.md")); err != nil {
		t.Fatal(err)
	}

	if _, err := SyncAgentsTransform(agents, sourceDir, targetDir, "", spec, false, false); err != nil {
		t.Fatal(err)
	}
	assertSourceUntouched(t, sourceDir)
}

func TestSyncAgentsTransform_ReplacesLeftoverDirSymlink(t *testing.T) {
	sourceDir, agents, spec := agentTransformFixture(t)
	targetDir := filepath.Join(t.TempDir(), "agents")
	// Left over from symlink mode.
	if err := os.Symlink(sourceDir, targetDir); err != nil {
		t.Fatal(err)
	}

	if _, err := SyncAgentsTransform(agents, sourceDir, targetDir, "", spec, false, false); err != nil {
		t.Fatal(err)
	}
	assertSourceUntouched(t, sourceDir)
}

func TestSyncAgentsTransform_FailureRemovesStaleOutput(t *testing.T) {
	sourceDir, agents, spec := agentTransformFixture(t)
	targetDir := t.TempDir()
	if _, err := SyncAgentsTransform(agents, sourceDir, targetDir, "", spec, false, false); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(targetDir, "tutor.md")
	if _, err := os.Stat(stale); err != nil {
		t.Fatal(err)
	}
	failing := &ExtensionSpec{Run: []string{"false"}, Dir: sourceDir, Name: "fail"}

	if _, err := SyncAgentsTransform(agents, sourceDir, targetDir, "", failing, false, false); err == nil {
		t.Fatal("expected conversion error")
	}
	if _, err := os.Lstat(stale); !os.IsNotExist(err) {
		t.Error("an agent that fails to convert must not keep its old output")
	}
}

func TestSyncAgentsTransform_FailureRemovesLeftoverSourceLink(t *testing.T) {
	sourceDir, agents, _ := agentTransformFixture(t)
	target := filepath.Join(t.TempDir(), "tutor.md")
	if err := os.Symlink(agents[0].AbsPath, target); err != nil {
		t.Skipf("file links unavailable: %v", err)
	}
	failing := &ExtensionSpec{Run: []string{"false"}, Dir: sourceDir, Name: "fail"}

	if _, err := SyncAgentsTransform(agents, sourceDir, filepath.Dir(target), "", failing, false, false); err == nil {
		t.Fatal("expected conversion error")
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Error("a link to the source would leave the unconverted agent active")
	}
	assertSourceUntouched(t, sourceDir)
}

// A failed conversion has nothing to put in place of the user's file, so the
// file stays, with --force too (#1474).
func TestSyncAgentsTransform_FailureKeepsUserFile(t *testing.T) {
	tests := []struct {
		name, outputExt string
		setup           func(t *testing.T, sourceDir, target string, agents []resource.DiscoveredResource, spec *ExtensionSpec)
	}{
		{"never synced", "", func(t *testing.T, _, target string, _ []resource.DiscoveredResource, _ *ExtensionSpec) {
			mustWrite(t, target, "my own")
		}},
		{"never synced, output_ext", "txt", func(t *testing.T, _, target string, _ []resource.DiscoveredResource, _ *ExtensionSpec) {
			mustWrite(t, target, "my own")
		}},
		{"edited output", "", func(t *testing.T, sourceDir, target string, agents []resource.DiscoveredResource, spec *ExtensionSpec) {
			if _, err := SyncAgentsTransform(agents, sourceDir, filepath.Dir(target), "", spec, false, false); err != nil {
				t.Fatal(err)
			}
			mustWrite(t, target, "my own")
		}},
		{"link to another folder", "", func(t *testing.T, _, target string, _ []resource.DiscoveredResource, _ *ExtensionSpec) {
			other := filepath.Join(t.TempDir(), "dotfiles.md")
			mustWrite(t, other, "my own")
			if err := os.Symlink(other, target); err != nil {
				t.Skipf("file links unavailable: %v", err)
			}
		}},
	}
	for _, tt := range tests {
		for _, force := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, force=%v", tt.name, force), func(t *testing.T) {
				sourceDir, agents, spec := agentTransformFixture(t)
				spec.OutputExt = tt.outputExt
				target := filepath.Join(t.TempDir(), ApplyOutputExt("tutor.md", tt.outputExt))
				tt.setup(t, sourceDir, target, agents, spec)
				failing := &ExtensionSpec{Run: []string{"false"}, Dir: sourceDir, Name: "fail", OutputExt: tt.outputExt}

				if _, err := SyncAgentsTransform(agents, sourceDir, filepath.Dir(target), "", failing, false, force); err == nil {
					t.Fatal("expected conversion error")
				}
				data, err := os.ReadFile(target)
				if err != nil || string(data) != "my own" {
					t.Errorf("user's file = %q, %v; want it kept", data, err)
				}
				assertSourceUntouched(t, sourceDir)
			})
		}
	}
}

// A conversion that works replaces a link to another folder, and never writes
// through it.
func TestSyncAgentsTransform_ReplacesForeignLinkNotItsFile(t *testing.T) {
	sourceDir, agents, spec := agentTransformFixture(t)
	other := filepath.Join(t.TempDir(), "dotfiles.md")
	mustWrite(t, other, "BODY") // same as the output, so the link is not taken for one
	target := filepath.Join(t.TempDir(), "tutor.md")
	if err := os.Symlink(other, target); err != nil {
		t.Skipf("file links unavailable: %v", err)
	}

	if _, err := SyncAgentsTransform(agents, sourceDir, filepath.Dir(target), "", spec, false, false); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(target); err != nil || !info.Mode().IsRegular() {
		t.Errorf("target = %v, %v; want a regular file", info, err)
	}
	if data, _ := os.ReadFile(other); string(data) != "BODY" {
		t.Errorf("linked file changed to %q", data)
	}
}

// On a disk that ignores case, the prune after a rename that only changes case
// deleted the output just written.
func TestSyncAgentsTransform_FollowsARenameThatOnlyChangesCase(t *testing.T) {
	sourceDir, agents, spec := agentTransformFixture(t)
	targetDir := t.TempDir()
	agents[0].FlatName = "Tutor.md"
	if _, err := SyncAgentsTransform(agents, sourceDir, targetDir, "", spec, false, false); err != nil {
		t.Fatal(err)
	}
	agents[0].FlatName = "tutor.md"
	target := filepath.Join(targetDir, "tutor.md")
	if _, err := os.Lstat(target); os.IsNotExist(err) {
		if err := os.Link(filepath.Join(targetDir, "Tutor.md"), target); err != nil {
			t.Skipf("hard links unavailable: %v", err)
		}
	}

	if _, err := SyncAgentsTransform(agents, sourceDir, targetDir, "", spec, false, false); err != nil {
		t.Fatal(err)
	}
	removed, err := PruneOrphanAgentCopies(targetDir, agents, spec.OutputExt, nil, false)

	if err != nil || len(removed) > 0 {
		t.Errorf("removed %v, %v; want the output kept", removed, err)
	}
}

func TestPruneOrphanAgentCopies_PrunesTransformedOrphans(t *testing.T) {
	sourceDir, agents, spec := agentTransformFixture(t)
	spec.OutputExt = "toml"
	targetDir := t.TempDir()
	if _, err := SyncAgentsTransform(agents, sourceDir, targetDir, "", spec, false, false); err != nil {
		t.Fatal(err)
	}
	orphan := filepath.Join(targetDir, "tutor.toml")

	if _, err := PruneOrphanAgentCopies(targetDir, nil, "toml", nil, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(orphan); !os.IsNotExist(err) {
		t.Error("orphan tutor.toml should be pruned")
	}
}

// An agent's name can hold the user's own file: a link to it, as a dotfiles
// manager makes, or the file itself. Sync replaced both without --force.
func TestSyncAgents_KeepsTheUsersEntryUnlessForced(t *testing.T) {
	for _, mode := range []string{"merge", "copy", "merge without file links"} {
		for _, entry := range []string{"link", "link to the same content", "file"} {
			t.Run(mode+"/"+entry, func(t *testing.T) {
				sourceDir, targetDir := t.TempDir(), t.TempDir()
				src, mine := filepath.Join(sourceDir, "tutor.md"), filepath.Join(t.TempDir(), "tutor.md")
				target := filepath.Join(targetDir, "tutor.md")
				mustWrite(t, src, "# Tutor")
				mustWrite(t, mine, "# Mine")
				if entry == "link to the same content" {
					mustWrite(t, mine, "# Tutor")
				}
				if entry == "file" {
					mustWrite(t, target, "# Mine")
				} else if err := os.Symlink(mine, target); err != nil {
					t.Skipf("file links unavailable: %v", err)
				}
				syncMode, _, noLinks := strings.Cut(mode, " ")
				if noLinks {
					t.Cleanup(SetFileLinksForTest(false))
				}
				agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: src}}
				before, _ := os.Lstat(target)

				result, err := SyncAgents(agents, sourceDir, targetDir, syncMode, false, false)
				if err != nil {
					t.Fatal(err)
				}
				after, err := os.Lstat(target)
				if err != nil || !os.SameFile(before, after) || !slices.Equal(result.Skipped, []string{"tutor.md"}) {
					t.Fatalf("entry replaced (%v, %v); result %+v", after, err, result)
				}

				if _, err := SyncAgents(agents, sourceDir, targetDir, syncMode, false, true); err != nil {
					t.Fatal(err)
				}
				if got, _ := os.ReadFile(target); string(got) != "# Tutor" {
					t.Errorf("--force left %q", got)
				}
				if got, _ := os.ReadFile(mine); entry == "link" && string(got) != "# Mine" {
					t.Errorf("--force wrote through the link: %q", got)
				}
			})
		}
	}
}

// Links sync made itself, or that lead nowhere, are still replaced.
func TestSyncAgents_ReplacesLinksThatAreNotTheUsers(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		for _, entry := range []string{"link to another agent", "broken link", "link to itself", "link to the file the source links to"} {
			t.Run(mode+"/"+entry, func(t *testing.T) {
				sourceDir, targetDir, outside := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "tutor.md")
				src, dest := filepath.Join(sourceDir, "tutor.md"), filepath.Join(sourceDir, "other.md")
				mustWrite(t, dest, "# Other")
				switch entry {
				case "broken link":
					dest = outside
					mustWrite(t, src, "# Tutor")
				case "link to itself":
					dest = filepath.Join(targetDir, "tutor.md")
					mustWrite(t, src, "# Tutor")
				case "link to the file the source links to":
					dest = outside
					mustWrite(t, outside, "# Tutor")
					if err := os.Symlink(outside, src); err != nil {
						t.Skipf("file links unavailable: %v", err)
					}
				default:
					mustWrite(t, src, "# Tutor")
				}
				target := filepath.Join(targetDir, "tutor.md")
				if err := os.Symlink(dest, target); err != nil {
					t.Skipf("file links unavailable: %v", err)
				}
				agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: src}}

				result, err := SyncAgents(agents, sourceDir, targetDir, mode, false, false)
				if err != nil {
					t.Fatal(err)
				}
				if got, _ := os.ReadFile(target); string(got) != "# Tutor" || len(result.Skipped) > 0 {
					t.Errorf("content = %q, result %+v", got, result)
				}
				if copied := !utils.IsSymlinkOrJunction(target); copied != (mode == "copy") {
					t.Errorf("copied = %v in %s mode", copied, mode)
				}
			})
		}
	}
}

// A copy the user replaced with a link to a file of the same content was taken
// for the copy, and removed with its agent.
func TestPruneOrphanAgentCopies_KeepsLinkToTheSameContent(t *testing.T) {
	_, targetDir, _ := copyModeFixture(t, "tutor.md")
	mine, target := filepath.Join(t.TempDir(), "tutor.md"), filepath.Join(targetDir, "tutor.md")
	mustWrite(t, mine, "# tutor.md")
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(mine, target); err != nil {
		t.Skipf("file links unavailable: %v", err)
	}

	removed, err := PruneOrphanAgentCopies(targetDir, nil, "", nil, false)

	if err != nil || len(removed) > 0 || !utils.IsSymlinkOrJunction(target) {
		t.Errorf("removed %v, %v; want the link kept", removed, err)
	}
}

// Symlink mode replaced the user's link to an agents folder of their own.
func TestSyncAgents_SymlinkMode_KeepsLinkToAnotherFolder(t *testing.T) {
	sourceDir, mine, targetDir := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "agents")
	if err := os.Symlink(mine, targetDir); err != nil {
		t.Skipf("links unavailable: %v", err)
	}

	result, err := SyncAgents(nil, sourceDir, targetDir, "symlink", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if !utils.SameDir(targetDir, mine) || !slices.Equal(result.Skipped, []string{"(directory)"}) {
		t.Fatalf("link replaced; result %+v", result)
	}
	if got := AgentsFolderChange(targetDir, sourceDir); got != ForeignAgentLinkReason {
		t.Errorf("diff reason = %q", got)
	}

	if _, err := SyncAgents(nil, sourceDir, targetDir, "symlink", false, true); err != nil {
		t.Fatal(err)
	}
	if !utils.SameDir(targetDir, sourceDir) {
		t.Error("--force did not link the folder to the source")
	}
}

// A project's link names the agent in the source also when that is itself a link,
// so it is still skillshare's when the agent leads to another file later. A link
// the user put there since is kept.
func TestSyncAgents_FollowsAnAgentThatLeadsToAnotherFile(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			sourceDir, targetDir := filepath.Join(root, ".skillshare", "agents"), filepath.Join(root, ".claude", "agents")
			src, target := filepath.Join(sourceDir, "tutor.md"), filepath.Join(targetDir, "tutor.md")
			lead := func(link, name string) {
				t.Helper()
				file := filepath.Join(root, "docs", name)
				os.MkdirAll(filepath.Dir(file), 0o755)
				os.MkdirAll(filepath.Dir(link), 0o755)
				mustWrite(t, file, name)
				os.Remove(link)
				if err := os.Symlink(file, link); err != nil {
					t.Skipf("file links unavailable: %v", err)
				}
			}
			agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: src}}
			sync := func(mode string) *AgentSyncResult {
				t.Helper()
				result, err := SyncAgents(agents, sourceDir, targetDir, mode, false, false, root)
				if err != nil {
					t.Fatal(err)
				}
				return result
			}
			lead(src, "v1.md")
			sync("merge")
			if got, _ := os.Readlink(target); filepath.ToSlash(got) != "../../.skillshare/agents/tutor.md" {
				t.Errorf("the target's link names %s, want the agent in the source", got)
			}

			lead(src, "v2.md")
			result := sync(mode)
			if got, _ := os.ReadFile(target); string(got) != "v2.md" {
				t.Errorf("target holds %q, want v2.md; result %+v", got, result)
			}

			lead(target, "mine.md")
			lead(src, "v3.md")
			if result := sync(mode); !slices.Equal(result.Skipped, []string{"tutor.md"}) {
				t.Errorf("the user's link was not kept: %+v", result)
			}
		})
	}
}

// The user can link the same file from the source and from the target. Sync must
// not turn the target's link into its own, which a later prune would remove.
func TestSyncAgents_LeavesALinkToTheFileTheAgentAlsoLinksTo(t *testing.T) {
	for _, relative := range []bool{true, false} {
		t.Run(fmt.Sprintf("relative %v", relative), func(t *testing.T) {
			root := t.TempDir()
			sourceDir, targetDir := filepath.Join(root, ".skillshare", "agents"), filepath.Join(root, ".claude", "agents")
			src, target := filepath.Join(sourceDir, "tutor.md"), filepath.Join(targetDir, "tutor.md")
			file := filepath.Join(root, "docs", "Tutor.md") // the case differs from the agent's name
			os.MkdirAll(filepath.Dir(file), 0o755)
			mustWrite(t, file, "mine")
			dest := file
			if relative {
				dest = filepath.Join("..", "..", "docs", "Tutor.md")
			}
			for _, link := range []string{src, target} {
				os.MkdirAll(filepath.Dir(link), 0o755)
				if err := os.Symlink(dest, link); err != nil {
					t.Skipf("file links unavailable: %v", err)
				}
			}
			agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: src}}
			result, err := SyncAgents(agents, sourceDir, targetDir, "merge", false, false, root)
			if err != nil || len(result.Linked) != 1 {
				t.Fatalf("result = %+v, %v; want the link left as it is", result, err)
			}
			if _, err := PruneOrphanAgentLinks(targetDir, sourceDir, nil, nil, false); err != nil {
				t.Fatal(err)
			}
			if got, _ := os.Readlink(target); got != dest {
				t.Errorf("link names %q, want %q", got, dest)
			}
		})
	}
}

// Where the disk ignores case, a link made before such a rename still leads to the
// agent. Two links to one file stand in for that here.
func TestSyncAgents_LinkTakesANameThatOnlyChangedCase(t *testing.T) {
	root := t.TempDir()
	sourceDir, targetDir := filepath.Join(root, "agents"), filepath.Join(root, "target")
	os.MkdirAll(sourceDir, 0o755)
	os.MkdirAll(targetDir, 0o755)
	file := filepath.Join(root, "file.md")
	mustWrite(t, file, "x")
	for _, name := range []string{"Tutor.md", "tutor.md"} {
		if err := os.Symlink(file, filepath.Join(sourceDir, name)); err != nil && !os.IsExist(err) {
			t.Skipf("file links unavailable: %v", err)
		}
	}
	target := filepath.Join(targetDir, "tutor.md")
	if err := os.Symlink(filepath.Join(sourceDir, "Tutor.md"), target); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: filepath.Join(sourceDir, "tutor.md")}}
	if _, err := SyncAgents(agents, sourceDir, targetDir, "merge", false, false); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.Readlink(target); filepath.Base(got) != "tutor.md" {
		t.Errorf("link names %q, want the agent's new name", got)
	}
}

// A record moves only from a name no agent has to one without a record.
func TestCopyTracker_CaseRenameLeavesOtherRecords(t *testing.T) {
	targetDir := t.TempDir()
	mustWrite(t, filepath.Join(targetDir, "tutor.md"), "x")
	if err := os.Link(filepath.Join(targetDir, "tutor.md"), filepath.Join(targetDir, "Tutor.md")); err != nil && !os.IsExist(err) {
		t.Skipf("hard links unavailable: %v", err)
	}
	for _, tt := range []struct {
		name    string
		agents  []string
		records map[string]string
	}{
		{"another agent's record", []string{"Tutor.md", "tutor.md"}, map[string]string{"tutor.md": "a"}},
		{"a record under the new name", []string{"tutor.md"}, map[string]string{"Tutor.md": "old", "tutor.md": "a"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var agents []resource.DiscoveredResource
			for _, name := range tt.agents {
				agents = append(agents, resource.DiscoveredResource{FlatName: name})
			}
			if got := AgentNameOf(targetDir, "tutor.md", agents); got != "tutor.md" {
				t.Errorf("tutor.md belongs to %s", got)
			}
			for range 20 { // the names are visited in random order
				copies := loadCopyTracker(targetDir)
				copies.m.Managed = maps.Clone(tt.records)
				copies.followCaseRenames(agents, "", true)
				if !maps.Equal(copies.m.Managed, tt.records) {
					t.Fatalf("records = %v, want %v", copies.m.Managed, tt.records)
				}
			}
		})
	}
}

// Where the disk ignores case, a renamed agent's copy is found under both names.
// Two hard links stand in for that here.
func TestSyncAgents_FollowsARenameThatOnlyChangesCase(t *testing.T) {
	for _, tt := range []struct {
		name, mode string
		fileLinks  bool
	}{{"copy", "copy", true}, {"merge without file links", "merge", false}, {"copies made without file links", "merge", true}} {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(SetFileLinksForTest(false))
			sourceDir, targetDir := t.TempDir(), t.TempDir()
			src, target := filepath.Join(sourceDir, "tutor.md"), filepath.Join(targetDir, "tutor.md")
			old := []resource.DiscoveredResource{{FlatName: "Tutor.md", AbsPath: filepath.Join(sourceDir, "Tutor.md")}}
			mustWrite(t, old[0].AbsPath, "# Old")
			if _, err := SyncAgents(old, sourceDir, targetDir, tt.mode, false, false); err != nil {
				t.Fatal(err)
			}
			SetFileLinksForTest(tt.fileLinks)
			os.Remove(old[0].AbsPath)
			mustWrite(t, src, "# New")
			if _, err := os.Lstat(target); os.IsNotExist(err) {
				if err := os.Link(filepath.Join(targetDir, "Tutor.md"), target); err != nil {
					t.Skipf("hard links unavailable: %v", err)
				}
			}
			agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: src}}
			lists := func(name string) bool {
				entries, _ := os.ReadDir(targetDir)
				return slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.Name() == name })
			}

			if action := AgentCopyActions(tt.mode, targetDir, agents)(agents[0]); action != "update" && action != "relink" {
				t.Errorf("diff says %q, want the copy replaced", action)
			}
			for _, dryRun := range []bool{true, false} {
				result, err := SyncAgents(agents, sourceDir, targetDir, tt.mode, dryRun, false)
				if err != nil {
					t.Fatal(err)
				}
				prune := func() ([]string, error) { return PruneOrphanAgentCopies(targetDir, agents, "", nil, dryRun) }
				if tt.mode == "merge" {
					prune = func() ([]string, error) {
						return PruneOrphanAgentLinks(targetDir, sourceDir, agents, nil, dryRun)
					}
				}
				removed, err := prune()
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Updated) != 1 || len(removed) > 0 {
					t.Errorf("dry run %t: result %+v, removed %v", dryRun, result, removed)
				}
				if m, _ := ReadManifest(targetDir); dryRun && m.Managed["Tutor.md"] == "" {
					t.Errorf("the dry run changed the manifest: %v", m.Managed)
				}
				if dryRun && !lists("Tutor.md") {
					t.Error("the dry run renamed the target's file")
				}
			}
			if got, _ := os.ReadFile(target); string(got) != "# New" {
				t.Errorf("target holds %q, want the new content", got)
			}
			if !lists("tutor.md") {
				t.Error("the target's file did not take the new name")
			}
		})
	}
}

// The link of an agent that is itself a link leads to the same file under both
// names, so sync leaves it, and the prune after it must not take it for a leftover.
func TestPruneOrphanAgentLinks_KeepsALinkRenamedOnlyInCase(t *testing.T) {
	sourceDir, targetDir := t.TempDir(), t.TempDir()
	src, old := filepath.Join(sourceDir, "tutor.md"), filepath.Join(targetDir, "Tutor.md")
	mustWrite(t, src, "# Tutor")
	if err := os.Symlink(src, old); err != nil {
		t.Skipf("file links unavailable: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(targetDir, "tutor.md")); os.IsNotExist(err) {
		if err := os.Link(old, filepath.Join(targetDir, "tutor.md")); err != nil {
			t.Skipf("hard links to links unavailable: %v", err)
		}
	}
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: src}}

	removed, err := PruneOrphanAgentLinks(targetDir, sourceDir, agents, nil, false)

	if err != nil || len(removed) > 0 {
		t.Errorf("removed %v, %v; want the link kept", removed, err)
	}
}

// On a disk that tells case apart, a file of the user's is not the copy whose
// name differs only in case.
func TestSyncAgents_CopyMode_KeepsAFileThatDiffersInCase(t *testing.T) {
	sourceDir, targetDir, _ := copyModeFixture(t, "Tutor.md")
	src, target := filepath.Join(sourceDir, "tutor.md"), filepath.Join(targetDir, "tutor.md")
	if _, err := os.Lstat(target); err == nil {
		t.Skip("the disk ignores case")
	}
	mustWrite(t, src, "# New")
	mustWrite(t, target, "# Mine")
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: src}}

	result, err := SyncAgents(agents, sourceDir, targetDir, "copy", false, false)

	if got, _ := os.ReadFile(target); err != nil || string(got) != "# Mine" {
		t.Errorf("target holds %q, %v; result %+v", got, err, result)
	}
}

// A dry run records nothing, and a sync that cannot record its copies fails.
func TestSyncAgents_CopyMode_ReportsWhatItCannotRecord(t *testing.T) {
	sourceDir, targetDir := t.TempDir(), t.TempDir()
	src := filepath.Join(sourceDir, "tutor.md")
	mustWrite(t, src, "# Tutor")
	mustWrite(t, filepath.Join(targetDir, "tutor.md"), "# Tutor")
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: src}}
	manifest := filepath.Join(targetDir, ManifestFile)

	if _, err := SyncAgents(agents, sourceDir, targetDir, "copy", true, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(manifest); err == nil {
		t.Error("the dry run wrote a manifest")
	}

	os.MkdirAll(filepath.Join(manifest, "in the way"), 0o755)
	if result, err := SyncAgents(agents, sourceDir, targetDir, "copy", false, false); err == nil || result != nil {
		t.Errorf("result = %+v, %v; want only an error", result, err)
	}
}

// A sync that failed on a later agent left the copies it had made unrecorded, so
// the next one took them for the user's own.
func TestSyncAgents_RecordsCopiesMadeBeforeAFailure(t *testing.T) {
	for _, mode := range []string{"copy", "merge"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "merge" {
				t.Cleanup(SetFileLinksForTest(false))
			}
			sourceDir, targetDir := t.TempDir(), t.TempDir()
			src := filepath.Join(sourceDir, "tutor.md")
			mustWrite(t, src, "# Old")
			agents := []resource.DiscoveredResource{
				{FlatName: "tutor.md", AbsPath: src},
				{FlatName: "gone.md", AbsPath: filepath.Join(sourceDir, "gone.md")},
			}
			if _, err := SyncAgents(agents, sourceDir, targetDir, mode, false, false); err == nil {
				t.Fatal("expected the missing source to fail")
			}
			mustWrite(t, src, "# New")

			result, err := SyncAgents(agents[:1], sourceDir, targetDir, mode, false, false)

			if got, _ := os.ReadFile(filepath.Join(targetDir, "tutor.md")); err != nil || string(got) != "# New" {
				t.Errorf("target holds %q, %v; result %+v", got, err, result)
			}
		})
	}
}

// Once the user put a link of their own in place of a copy, the name is theirs,
// also when they later replace the link with a file.
func TestSyncAgents_ForgetsTheCopyTheUserReplaced(t *testing.T) {
	for _, mode := range []string{"copy", "merge"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "merge" {
				t.Cleanup(SetFileLinksForTest(false))
			}
			sourceDir, targetDir := t.TempDir(), t.TempDir()
			src, target, mine := filepath.Join(sourceDir, "tutor.md"), filepath.Join(targetDir, "tutor.md"), filepath.Join(t.TempDir(), "mine.md")
			mustWrite(t, src, "# Old")
			mustWrite(t, mine, "# Mine")
			agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: src}}
			sync := func() *AgentSyncResult {
				t.Helper()
				result, err := SyncAgents(agents, sourceDir, targetDir, mode, false, false)
				if err != nil {
					t.Fatal(err)
				}
				return result
			}
			sync()
			os.Remove(target)
			if err := os.Symlink(mine, target); err != nil {
				t.Skipf("file links unavailable: %v", err)
			}
			sync()
			os.Remove(target)
			mustWrite(t, target, "# Old") // the content the forgotten copy had
			mustWrite(t, src, "# New")

			if result := sync(); !slices.Equal(result.Skipped, []string{"tutor.md"}) {
				t.Errorf("the user's file was not kept: %+v", result)
			}
		})
	}
}

// A link to a file that this user may not reach now is still the user's.
func TestSyncAgents_KeepsLinkToAFolderItMayNotRead(t *testing.T) {
	sourceDir, targetDir, locked := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "locked")
	src, target, mine := filepath.Join(sourceDir, "tutor.md"), filepath.Join(targetDir, "tutor.md"), filepath.Join(locked, "tutor.md")
	mustWrite(t, src, "# Tutor")
	os.Mkdir(locked, 0o755)
	mustWrite(t, mine, "# Mine")
	if err := os.Symlink(mine, target); err != nil {
		t.Skipf("file links unavailable: %v", err)
	}
	os.Chmod(locked, 0)
	t.Cleanup(func() { os.Chmod(locked, 0o755) })
	if _, err := os.Stat(mine); err == nil {
		t.Skip("this user may read every folder")
	}
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", AbsPath: src}}

	result, err := SyncAgents(agents, sourceDir, targetDir, "merge", false, false)

	if err != nil || !slices.Equal(result.Skipped, []string{"tutor.md"}) {
		t.Errorf("result = %+v, %v; want the link kept", result, err)
	}
}

func TestPruneOrphanAgents_KeepsConvertedExtra(t *testing.T) {
	src, target := setupExtrasTest(t, map[string]string{"guide.txt": "Follow workflow."})
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, OutputExt: "md"}
	if _, err := syncExtraDir(src, target, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}

	if _, orphans := ExtensionOutputStatus(target, spec, nil); len(orphans) != 0 {
		t.Errorf("extension diff reported orphans: %v", orphans)
	}
	agentsDir := t.TempDir()
	for _, dryRun := range []bool{true, false} {
		if removed, err := PruneOrphanAgentLinks(target, agentsDir, nil, nil, dryRun); err != nil || len(removed) != 0 {
			t.Errorf("merge (dryRun=%t): removed %v, err %v", dryRun, removed, err)
		}
		if removed, err := PruneOrphanAgentCopies(target, nil, "", nil, dryRun); err != nil || len(removed) != 0 {
			t.Errorf("copy (dryRun=%t): removed %v, err %v", dryRun, removed, err)
		}
	}
	if !loadCopyTracker(target).owns("guide.md") {
		t.Error("converted extra should remain present and tracked")
	}

	path := filepath.Join(agentsDir, "guide.md")
	if err := os.WriteFile(path, []byte("FOLLOW WORKFLOW."), 0644); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "guide.md", AbsPath: path}}
	for _, dryRun := range []bool{true, false} {
		if removed, err := PruneOrphanAgentCopies(target, agents, "toml", nil, dryRun); err != nil || len(removed) != 0 {
			t.Errorf("identical source (dryRun=%t): removed %v, err %v", dryRun, removed, err)
		}
	}
}

// A copy that stands in for an extra's link is the extra's too.
func TestPruneOrphanAgents_KeepsCopyOfAnExtra(t *testing.T) {
	defer SetFileLinksForTest(false)()
	src, target := setupExtrasTest(t, map[string]string{"guide.md": "guide"})
	if _, err := syncExtraDir(src, target, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	if removed, err := PruneOrphanAgentCopies(target, nil, "", nil, false); err != nil || len(removed) != 0 {
		t.Errorf("removed %v, err %v", removed, err)
	}
	if removed, err := PruneOrphanAgentLinks(target, t.TempDir(), nil, nil, false); err != nil || len(removed) != 0 {
		t.Errorf("merge: removed %v, err %v", removed, err)
	}
}

func TestPruneOrphanAgents_AfterExtraTakeover(t *testing.T) {
	for _, tc := range []struct{ name, mode, content string }{
		{"copy", "copy", "Agent"},
		{"identical", "copy", "GUIDE"},
		{"link", "merge", "Agent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, target := setupExtrasTest(t, map[string]string{"guide.txt": "guide"})
			spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, OutputExt: "md"}
			if _, err := syncExtraDir(src, target, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{}); err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(target, "guide.md")
			if tc.mode == "merge" {
				if err := os.Remove(output); err != nil {
					t.Fatal(err)
				}
			}
			dir := t.TempDir()
			path := filepath.Join(dir, "guide.md")
			if err := os.WriteFile(path, []byte(tc.content), 0644); err != nil {
				t.Fatal(err)
			}
			agents := []resource.DiscoveredResource{{FlatName: "guide.md", AbsPath: path}}
			if _, err := SyncAgents(agents, dir, target, tc.mode, false, false); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			var err error
			if tc.mode == "merge" {
				_, err = PruneOrphanAgentLinks(target, dir, nil, nil, false)
			} else {
				_, err = PruneOrphanAgentCopies(target, nil, "", nil, false)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := os.Lstat(output); !os.IsNotExist(err) {
				t.Errorf("expected orphaned agent to be removed, got %v", err)
			}
		})
	}
}

func TestExtensionOutputStatus_IgnoresMatchingExtra(t *testing.T) {
	src, target := setupExtrasTest(t, map[string]string{"guide.txt": "guide"})
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, OutputExt: "md"}
	if _, err := syncExtraDir(src, target, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "guide.md", AbsPath: filepath.Join(src, "guide.txt")}}
	if synced, _ := ExtensionOutputStatus(target, spec, agents); synced[0] {
		t.Error("converted extra satisfied a missing agent output")
	}
}

func TestPruneOrphanAgents_MergeCopyTakesOverIdenticalExtra(t *testing.T) {
	src, target := setupExtrasTest(t, map[string]string{"guide.txt": "guide"})
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, OutputExt: "md"}
	if _, err := syncExtraDir(src, target, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "guide.md")
	if err := os.WriteFile(path, []byte("GUIDE"), 0644); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "guide.md", AbsPath: path}}
	if _, err := syncAgentsMergeCopy(agents, dir, target, false, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if removed, err := PruneOrphanAgentLinks(target, dir, nil, nil, false); err != nil || len(removed) != 1 {
		t.Errorf("expected orphaned agent removal, got %v, err %v", removed, err)
	}
}

// A folder of the user's where an agent's file belongs stays, and the other
// agents still sync. The dry run counts the same, also with --force.
func TestSyncAgents_FolderInPlaceOfAnAgent(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		for _, links := range []bool{true, false} {
			if links && !CanCreateFileLink() {
				continue
			}
			t.Run(fmt.Sprintf("%s, links %v", mode, links), func(t *testing.T) {
				defer SetFileLinksForTest(links)()
				sourceDir, targetDir := t.TempDir(), t.TempDir()
				var agents []resource.DiscoveredResource
				for _, name := range []string{"a.md", "b.md", "empty.md"} {
					mustWrite(t, filepath.Join(sourceDir, name), name)
					agents = append(agents, resource.DiscoveredResource{FlatName: name, RelPath: name, AbsPath: filepath.Join(sourceDir, name)})
				}
				mine := filepath.Join(targetDir, "a.md", "mine.txt")
				for _, dir := range []string{"a.md", "empty.md"} {
					if err := os.Mkdir(filepath.Join(targetDir, dir), 0755); err != nil {
						t.Fatal(err)
					}
				}
				mustWrite(t, mine, "")
				if got, err := SyncAgents(agents, sourceDir, targetDir, mode, true, false); err != nil || !slices.Equal(got.Skipped, []string{"a.md", "empty.md"}) {
					t.Errorf("without force: %+v, %v", got, err)
				}
				// --force replaces a folder only when it is empty.
				for _, dryRun := range []bool{true, false} {
					got, err := SyncAgents(agents, sourceDir, targetDir, mode, dryRun, true)
					if err != nil || !slices.Equal(got.Skipped, []string{"a.md"}) || !slices.Equal(got.Linked, []string{"b.md"}) || !slices.Equal(got.Updated, []string{"empty.md"}) {
						t.Errorf("dry run %v: %+v, %v", dryRun, got, err)
					}
				}
				if got := readFile(t, filepath.Join(targetDir, "empty.md")); got != "empty.md" {
					t.Errorf("empty.md = %q", got)
				}
				if _, err := os.Stat(mine); err != nil {
					t.Error(err)
				}
				// The run says why, and not that --force would replace the folder.
				run := RunAgentSync([]AgentTarget{{Name: "claude", Path: targetDir, Config: config.ResourceTargetConfig{Mode: mode}}}, agents,
					AgentRunOptions{Source: sourceDir, Force: true, ResolveExtension: func(string) (*ExtensionSpec, error) { return nil, nil }})[0]
				if len(run.Skipped) != 0 || !slices.Contains(run.Warnings, "claude: a.md: "+FolderBlocksReason) {
					t.Errorf("run: %+v", run)
				}
			})
		}
	}
}

func TestSyncAgentsTransform_FolderInPlaceOfAnAgent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no cat")
	}
	sourceDir, targetDir := t.TempDir(), t.TempDir()
	var agents []resource.DiscoveredResource
	for _, name := range []string{"a.md", "empty.md"} {
		mustWrite(t, filepath.Join(sourceDir, name), name)
		agents = append(agents, resource.DiscoveredResource{FlatName: name, RelPath: name, AbsPath: filepath.Join(sourceDir, name)})
		if err := os.Mkdir(filepath.Join(targetDir, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite(t, filepath.Join(targetDir, "a.md", "mine.txt"), "")
	for _, dryRun := range []bool{true, false} {
		got, err := SyncAgentsTransform(agents, sourceDir, targetDir, "copy", &ExtensionSpec{Run: []string{"cat"}}, dryRun, false)
		if err == nil || err.Error() != "a.md: "+FolderBlocksReason || !slices.Equal(got.Linked, []string{"empty.md"}) {
			t.Errorf("dry run %v: %+v, %v", dryRun, got, err)
		}
	}
	if got := readFile(t, filepath.Join(targetDir, "empty.md")); got != "empty.md" {
		t.Errorf("empty.md = %q", got)
	}
}
