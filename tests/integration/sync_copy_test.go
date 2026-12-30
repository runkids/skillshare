//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"skillshare/internal/sync"
	"skillshare/internal/testutil"
)

// --- basic copy mode ---

func TestSync_CopyMode_CopiesSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill-a", map[string]string{
		"SKILL.md": "---\nname: skill-a\n---\n# Skill A",
	})
	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
`)

	result := sb.RunCLI("sync")
	result.AssertSuccess(t)

	copied := filepath.Join(targetPath, "skill-a")
	if !sb.FileExists(filepath.Join(copied, "SKILL.md")) {
		t.Error("skill-a should be copied to target")
	}
	if sb.IsSymlink(copied) {
		t.Error("skill-a should be a real directory, not a symlink")
	}

	// Manifest should exist
	manifestPath := filepath.Join(targetPath, sync.ManifestFile)
	if !sb.FileExists(manifestPath) {
		t.Error("manifest file should exist")
	}

	// Verify manifest content
	var manifest sync.Manifest
	data, _ := os.ReadFile(manifestPath)
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("failed to parse manifest: %v", err)
	}
	if _, ok := manifest.Managed["skill-a"]; !ok {
		t.Error("manifest should contain skill-a")
	}
}

func TestSync_CopyMode_IgnoresConfiguredArtifacts(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	skillDir := sb.CreateSkill("skill-a", map[string]string{
		"SKILL.md": "---\nname: skill-a\n---\n# Skill A",
	})
	if err := os.MkdirAll(filepath.Join(skillDir, "scripts", "__pycache__"), 0755); err != nil {
		t.Fatalf("failed to create __pycache__: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "scripts", "__pycache__", "tool.pyc"), []byte("cache"), 0644); err != nil {
		t.Fatalf("failed to write pyc: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(skillDir, "tmp"), 0755); err != nil {
		t.Fatalf("failed to create tmp: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "tmp", "note.txt"), []byte("temporary"), 0644); err != nil {
		t.Fatalf("failed to write tmp file: %v", err)
	}

	targetPath := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
ignore:
  - tmp/
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
`)

	result := sb.RunCLI("sync")
	result.AssertSuccess(t)

	if sb.FileExists(filepath.Join(targetPath, "skill-a", "scripts", "__pycache__", "tool.pyc")) {
		t.Error("__pycache__ artifact should not be copied")
	}
	if sb.FileExists(filepath.Join(targetPath, "skill-a", "tmp", "note.txt")) {
		t.Error("configured ignored directory should not be copied")
	}
}

func TestSync_CopyMode_UpdatesChanged(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	skillDir := sb.CreateSkill("skill-a", map[string]string{
		"SKILL.md": "# Original",
	})
	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
`)

	// First sync
	sb.RunCLI("sync").AssertSuccess(t)

	// Modify source skill
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Modified"), 0644)

	// Second sync — should update
	result := sb.RunCLI("sync")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "updated")

	// Verify target has new content
	got := sb.ReadFile(filepath.Join(targetPath, "skill-a", "SKILL.md"))
	if got != "# Modified" {
		t.Errorf("target content should be updated, got: %s", got)
	}
}

func TestSync_CopyMode_EditedTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	src := sb.CreateSkill("one", map[string]string{"SKILL.md": "# Original"})
	target := sb.CreateTarget("claude")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + target + "\n    mode: copy\n")
	sb.RunCLI("sync").AssertSuccess(t)
	file := filepath.Join(target, "one", "SKILL.md")
	if err := os.WriteFile(file, []byte("# Local"), 0644); err != nil {
		t.Fatal(err)
	}
	diff := sb.RunCLI("diff", "--json")
	diff.AssertAnyOutputContains(t, "edited copy")
	diff.AssertAnyOutputContains(t, `"action": "skip"`)
	plain := sb.RunCLI("diff", "--no-tui")
	plain.AssertAnyOutputContains(t, "protected copies")
	plain.AssertOutputNotContains(t, "to sync")
	if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("# New source version"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"sync", "--dry-run"}, {"sync", "--json"}, {"sync"}} {
		r := sb.RunCLI(args...)
		r.AssertSuccess(t)
		r.AssertAnyOutputContains(t, "kept local: one")
		if got := sb.ReadFile(file); got != "# Local" {
			t.Fatalf("lost target edit: %q", got)
		}
	}
	sb.RunCLI("sync", "--force").AssertSuccess(t)
	if got := sb.ReadFile(file); got != "# New source version" {
		t.Fatalf("force left %q", got)
	}
}

func TestSync_CopyMode_EditedRename(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	target := prefixedFixture(t, sb)
	writeNamingConfig(sb, target, "flat", "copy")
	sb.RunCLI("sync").AssertSuccess(t)
	sb.WriteFile(filepath.Join(target, "_emil-design__skills__prototype", "SKILL.md"), "# Local")
	writeNamingConfig(sb, target, "prefixed", "copy")
	sb.RunCLI("diff", "--no-tui").AssertAnyOutputContains(t, "keep edited copy")
	sb.RunCLI("sync").AssertSuccess(t)
	if got := sb.ReadFile(filepath.Join(target, "emil-design-prototype", "SKILL.md")); got != "# Local" {
		t.Fatalf("renamed copy overwritten: %q", got)
	}
}

func TestSync_CopyMode_PrefixedEdit(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	target := prefixedFixture(t, sb)
	writeNamingConfig(sb, target, "prefixed", "copy")
	sb.RunCLI("sync").AssertSuccess(t)
	sb.RunCLI("diff", "--json").AssertOutputNotContains(t, "edited copy")
	src := filepath.Join(sb.SourcePath, "_emil-design/skills/prototype/SKILL.md")
	dst := filepath.Join(target, "emil-design-prototype", "SKILL.md")
	original := sb.ReadFile(dst)
	sb.WriteFile(src, sb.ReadFile(src)+" updated")
	sb.RunCLI("sync").AssertSuccess(t)
	if got := sb.ReadFile(dst); got != original+" updated" {
		t.Fatalf("clean prefixed copy did not update: %q", got)
	}
	sb.WriteFile(dst, original+" local")
	sb.WriteFile(src, sb.ReadFile(src)+" again")
	sb.RunCLI("sync").AssertAnyOutputContains(t, "kept local: emil-design-prototype")
	if got := sb.ReadFile(dst); got != original+" local" {
		t.Fatalf("edited prefixed copy overwritten: %q", got)
	}
}

func TestSync_CopyMode_ForceOverwrites(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill-a", map[string]string{
		"SKILL.md": "# Source",
	})
	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
`)

	// First sync
	sb.RunCLI("sync").AssertSuccess(t)

	// Force sync — should overwrite even though unchanged
	result := sb.RunCLI("sync", "--force")
	result.AssertSuccess(t)
	// With force, unchanged skills show as updated (not skipped)
	result.AssertOutputContains(t, "updated")
	result.AssertOutputNotContains(t, "up to date")
}

func TestSync_CopyMode_ReplacesNonDirectoryManagedEntry(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill-a", map[string]string{
		"SKILL.md": "# Source",
	})
	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
`)

	// First sync creates managed directory + manifest
	sb.RunCLI("sync").AssertSuccess(t)

	// Replace managed directory with a regular file
	os.RemoveAll(filepath.Join(targetPath, "skill-a"))
	os.WriteFile(filepath.Join(targetPath, "skill-a"), []byte("not-a-dir"), 0644)

	// Sync should repair the invalid entry
	result := sb.RunCLI("sync")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "updated")

	skillPath := filepath.Join(targetPath, "skill-a")
	info, err := os.Stat(skillPath)
	if err != nil {
		t.Fatalf("skill should exist after repair: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("skill should be restored as a directory")
	}
	if !sb.FileExists(filepath.Join(skillPath, "SKILL.md")) {
		t.Error("restored directory should contain SKILL.md")
	}
}

func TestSync_CopyMode_PreservesLocalSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("shared-skill", map[string]string{
		"SKILL.md": "# Shared",
	})
	targetPath := sb.CreateTarget("claude")

	// Place a local skill directly in target
	localDir := filepath.Join(targetPath, "local-only")
	os.MkdirAll(localDir, 0755)
	os.WriteFile(filepath.Join(localDir, "SKILL.md"), []byte("# Local"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
`)

	result := sb.RunCLI("sync")
	result.AssertSuccess(t)

	// Local skill should be preserved
	if !sb.FileExists(filepath.Join(localDir, "SKILL.md")) {
		t.Error("local skill should be preserved")
	}
}

func TestSync_CopyMode_NestedSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateNestedSkill("_team/frontend/ui", map[string]string{
		"SKILL.md": "# UI Skill",
	})
	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
`)

	result := sb.RunCLI("sync")
	result.AssertSuccess(t)

	// Should use flat name
	flatDir := filepath.Join(targetPath, "_team__frontend__ui")
	if !sb.FileExists(filepath.Join(flatDir, "SKILL.md")) {
		t.Error("nested skill should be copied with flat name")
	}
	if sb.IsSymlink(flatDir) {
		t.Error("should be a real copy, not symlink")
	}
}

func TestSync_CopyMode_SymlinkedDirectoryInSkill(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink behavior differs on Windows")
	}

	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	skillDir := sb.CreateSkill("ui-ux-pro-max", map[string]string{
		"SKILL.md": "# UI UX Pro Max",
	})
	realData := filepath.Join(skillDir, "real-data")
	if err := os.MkdirAll(realData, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(realData, "payload.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real-data", filepath.Join(skillDir, "data")); err != nil {
		t.Skipf("symlink not supported in this environment: %v", err)
	}

	targetPath := sb.CreateTarget("copilot")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  copilot:
    path: ` + targetPath + `
    mode: copy
`)

	result := sb.RunCLI("sync")
	result.AssertSuccess(t)

	copiedDataPath := filepath.Join(targetPath, "ui-ux-pro-max", "data")
	if sb.IsSymlink(copiedDataPath) {
		t.Error("copy mode should materialize symlinked directories as real directories")
	}
	if !sb.FileExists(filepath.Join(copiedDataPath, "payload.txt")) {
		t.Error("symlinked directory content should be copied")
	}

	// Regression check: checksum path should also succeed on subsequent sync.
	sb.RunCLI("sync").AssertSuccess(t)
}

func TestSync_CopyMode_Pruning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill-a", map[string]string{"SKILL.md": "# A"})
	sb.CreateSkill("skill-b", map[string]string{"SKILL.md": "# B"})
	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
`)

	// First sync
	sb.RunCLI("sync").AssertSuccess(t)

	// Remove skill-b from source
	os.RemoveAll(filepath.Join(sb.SourcePath, "skill-b"))

	// Second sync — should prune skill-b
	result := sb.RunCLI("sync")
	result.AssertSuccess(t)

	if sb.FileExists(filepath.Join(targetPath, "skill-b")) {
		t.Error("skill-b should be pruned from target")
	}
	if !sb.FileExists(filepath.Join(targetPath, "skill-a", "SKILL.md")) {
		t.Error("skill-a should remain")
	}

	// Manifest should not contain skill-b
	var manifest sync.Manifest
	data, _ := os.ReadFile(filepath.Join(targetPath, sync.ManifestFile))
	json.Unmarshal(data, &manifest)
	if _, ok := manifest.Managed["skill-b"]; ok {
		t.Error("manifest should not contain pruned skill-b")
	}
}

func TestSync_CopyMode_IncludeExclude(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("team-alpha", map[string]string{"SKILL.md": "# Alpha"})
	sb.CreateSkill("team-beta", map[string]string{"SKILL.md": "# Beta"})
	sb.CreateSkill("personal", map[string]string{"SKILL.md": "# Personal"})
	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
    include:
      - "team-*"
`)

	result := sb.RunCLI("sync")
	result.AssertSuccess(t)

	if !sb.FileExists(filepath.Join(targetPath, "team-alpha", "SKILL.md")) {
		t.Error("team-alpha should be copied")
	}
	if !sb.FileExists(filepath.Join(targetPath, "team-beta", "SKILL.md")) {
		t.Error("team-beta should be copied")
	}
	if sb.FileExists(filepath.Join(targetPath, "personal")) {
		t.Error("personal should NOT be copied (excluded by include filter)")
	}
}

func TestSync_CopyMode_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill-a", map[string]string{"SKILL.md": "# A"})
	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
`)

	result := sb.RunCLI("sync", "--dry-run")
	result.AssertSuccess(t)

	// Should not actually copy
	if sb.FileExists(filepath.Join(targetPath, "skill-a")) {
		t.Error("dry run should not copy files")
	}

	// Manifest should not be created
	if sb.FileExists(filepath.Join(targetPath, sync.ManifestFile)) {
		t.Error("dry run should not create manifest")
	}
}

// --- mode conversion ---

func TestSync_ModeConversion_MergeToCopy(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill-a", map[string]string{"SKILL.md": "# A"})
	targetPath := sb.CreateTarget("claude")

	// Start with merge mode
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: merge
`)
	sb.RunCLI("sync").AssertSuccess(t)

	// Verify it's a symlink
	if !sb.IsSymlink(filepath.Join(targetPath, "skill-a")) {
		t.Fatal("merge mode should create symlink")
	}

	// Switch to copy mode
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
`)
	result := sb.RunCLI("sync")
	result.AssertSuccess(t)

	// Should now be a real copy, not symlink
	skillPath := filepath.Join(targetPath, "skill-a")
	if sb.IsSymlink(skillPath) {
		t.Error("should be a real copy after conversion")
	}
	if !sb.FileExists(filepath.Join(skillPath, "SKILL.md")) {
		t.Error("skill content should exist")
	}
	if !sb.FileExists(filepath.Join(targetPath, sync.ManifestFile)) {
		t.Error("manifest should be created")
	}
}

func TestSync_ModeConversion_CopyToMerge(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill-a", map[string]string{"SKILL.md": "# A"})
	targetPath := sb.CreateTarget("claude")

	// Start with copy mode
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
`)
	sb.RunCLI("sync").AssertSuccess(t)

	// Switch to merge mode with force (to replace copied dirs with symlinks)
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: merge
`)
	result := sb.RunCLI("sync", "--force")
	result.AssertSuccess(t)

	// Should now be a symlink
	if !sb.IsSymlink(filepath.Join(targetPath, "skill-a")) {
		t.Error("should be a symlink after copy→merge conversion with --force")
	}
	// Manifest should exist with merge-mode value ("symlink") replacing copy-mode checksum
	m, err := sync.ReadManifest(targetPath)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := m.Managed["skill-a"]; !ok {
		t.Error("manifest should contain skill-a after copy→merge conversion")
	} else if v != "symlink" {
		t.Errorf("manifest value should be 'symlink' after conversion, got %q", v)
	}
}

// --- mtime cache ---

func TestSync_CopyMode_MtimeCache(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill-a", map[string]string{
		"SKILL.md": "# Skill A",
	})
	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: copy
`)

	// First sync — copies skill
	result := sb.RunCLI("sync")
	result.AssertSuccess(t)

	// Verify manifest has mtimes
	var manifest sync.Manifest
	data, _ := os.ReadFile(filepath.Join(targetPath, sync.ManifestFile))
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("failed to parse manifest: %v", err)
	}
	if manifest.Mtimes == nil {
		t.Fatal("manifest should have Mtimes map")
	}
	if _, ok := manifest.Mtimes["skill-a"]; !ok {
		t.Fatal("manifest should have mtime for skill-a")
	}
	if manifest.Mtimes["skill-a"] == 0 {
		t.Fatal("mtime should be non-zero")
	}

	// Second sync without changes — should skip via mtime fast-path
	result2 := sb.RunCLI("sync")
	result2.AssertSuccess(t)
	result2.AssertOutputContains(t, "up to date")

	// A local manifest still caches the new stamp when only file times change.
	stamp := time.Unix(1700000000, 0)
	if err := os.Chtimes(filepath.Join(sb.SourcePath, "skill-a", "SKILL.md"), stamp, stamp); err != nil {
		t.Fatal(err)
	}
	sb.RunCLI("sync").AssertSuccess(t)
	after, err := sync.ReadManifest(targetPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := after.Mtimes["skill-a"]; got == 0 || got == manifest.Mtimes["skill-a"] {
		t.Fatal("local manifest did not refresh the cached stamp")
	}
}

// --- project mode copy ---

// Issue 1431: with SKILL.md the newest file, a deleted or renamed reference went
// unnoticed: diff reported a clean target and the agent kept the old file.
func TestSync_CopyMode_FollowsDeletedAndRenamedFiles(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	target := sb.CreateTarget("claude")
	src := sb.CreateSkill("notes", map[string]string{"SKILL.md": "# Notes"})
	if err := os.Mkdir(filepath.Join(src, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	older := time.Now().Add(-time.Hour)
	for _, name := range []string{"a.md", "b.md"} {
		file := filepath.Join(src, "references", name)
		sb.WriteFile(file, name)
		if err := os.Chtimes(file, older, older); err != nil {
			t.Fatal(err)
		}
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\nmode: copy\ntargets:\n  claude:\n    path: " + target + "\n")
	sb.RunCLI("sync").AssertSuccess(t)

	if err := os.Remove(filepath.Join(src, "references", "a.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(src, "references", "b.md"), filepath.Join(src, "references", "c.md")); err != nil {
		t.Fatal(err)
	}

	sb.RunCLI("diff", "--json").AssertOutputContains(t, `"synced": false`)
	sb.RunCLI("sync").AssertSuccess(t)
	copied := filepath.Join(target, "notes", "references")
	if sb.FileExists(filepath.Join(copied, "a.md")) || sb.FileExists(filepath.Join(copied, "b.md")) || !sb.FileExists(filepath.Join(copied, "c.md")) {
		t.Error("the copy does not match the source's files")
	}
	sb.RunCLI("diff", "--json").AssertOutputContains(t, `"synced": true`)
}

// Issue 1783: chmod changes neither the contents nor the file times, so a script
// made executable in the source stayed as it was in the copy.
func TestSync_CopyMode_FollowsExecutableBit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows files have no executable bit")
	}
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	target := sb.CreateTarget("claude")
	src := sb.CreateSkill("one", map[string]string{"SKILL.md": "# One", "run.sh": "#!/bin/sh\n"})
	sb.WriteConfig("source: " + sb.SourcePath + "\nmode: copy\ntargets:\n  claude:\n    path: " + target + "\n")
	sb.RunCLI("sync").AssertSuccess(t)

	copied := filepath.Join(target, "one", "run.sh")
	for _, mode := range []os.FileMode{0o755, 0o644} {
		if err := os.Chmod(filepath.Join(src, "run.sh"), mode); err != nil {
			t.Fatal(err)
		}
		sb.RunCLI("diff", "--json").AssertOutputContains(t, sync.ExecutableChangedReason)
		sb.RunCLI("sync").AssertSuccess(t)
		if info, err := os.Stat(copied); err != nil || info.Mode().Perm()&0o111 != mode&0o111 {
			t.Fatalf("source is %v, copy is %v, %v", mode, info, err)
		}
		sb.RunCLI("diff", "--json").AssertOutputContains(t, `"synced": true`)
	}

	// A filesystem that shows every file as executable: the recorded source
	// stamp keeps this copy up to date.
	if err := os.Chmod(copied, 0o755); err != nil {
		t.Fatal(err)
	}
	sb.RunCLI("diff", "--json").AssertOutputContains(t, `"synced": true`)
}

func TestSync_CopyMode_TrackedManifestKeepsLocalChmod(t *testing.T) {
	for _, variant := range []string{"regular", "linked", "naming"} {
		t.Run(variant, func(t *testing.T) {
			if runtime.GOOS == "windows" {
				t.Skip("Windows files have no executable bit")
			}
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			target := sb.CreateTarget("claude")
			src := sb.CreateSkill("one", map[string]string{"SKILL.md": "---\nname: one\ndescription: Test\n---\n# One", "run.sh": "#!/bin/sh\n"})
			sb.WriteConfig("source: " + sb.SourcePath + "\nmode: copy\ntargets:\n  claude:\n    path: " + target + "\n")
			if err := os.Chmod(filepath.Join(src, "run.sh"), 0755); err != nil {
				t.Fatal(err)
			}
			sb.RunCLI("sync").AssertSuccess(t)
			testutil.RunGit(t, target, "init")
			testutil.RunGit(t, target, "add", "-f", sync.ManifestFile)
			if variant == "linked" {
				if err := os.Symlink("SKILL.md", filepath.Join(src, "AGENTS.md")); err != nil {
					t.Skip(err)
				}
			}
			script := filepath.Join(target, "one", "run.sh")
			if err := os.Chmod(script, 0644); err != nil {
				t.Fatal(err)
			}
			if variant == "naming" {
				sb.WriteConfig("source: " + sb.SourcePath + "\nmode: copy\ntarget_naming: standard\ntargets:\n  claude:\n    path: " + target + "\n")
			} else {
				sb.WriteFile(filepath.Join(src, "SKILL.md"), "# Changed")
			}
			sb.RunCLI("diff", "--json").AssertOutputContains(t, sync.EditedCopyReason)
			sb.RunCLI("sync").AssertSuccess(t)
			if info, err := os.Stat(script); err != nil || info.Mode().Perm()&0111 != 0 {
				t.Fatal("sync granted execute permission")
			}
		})
	}
}

// Where sync cannot record a new source stamp, a copy on a filesystem that shows
// every file as executable must not be updated on every sync.
func TestSync_CopyMode_ExecutableBitNotKeptByTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows files have no executable bit")
	}
	for name, prepare := range map[string]func(t *testing.T, src, target string){
		"link in the skill": func(t *testing.T, src, _ string) {
			if err := os.Symlink("SKILL.md", filepath.Join(src, "AGENTS.md")); err != nil {
				t.Fatal(err)
			}
		},
		"manifest tracked in Git": func(t *testing.T, src, target string) {
			testutil.RunGit(t, target, "init")
			testutil.RunGit(t, target, "add", "-f", sync.ManifestFile)
			stamp := time.Unix(1700000000, 0)
			if err := os.Chtimes(filepath.Join(src, "SKILL.md"), stamp, stamp); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			target := sb.CreateTarget("claude")
			src := sb.CreateSkill("one", map[string]string{"SKILL.md": "# One", "run.sh": "#!/bin/sh\n"})
			sb.WriteConfig("source: " + sb.SourcePath + "\nmode: copy\ntargets:\n  claude:\n    path: " + target + "\n")
			sb.RunCLI("sync").AssertSuccess(t)
			prepare(t, src, target)
			sb.RunCLI("sync").AssertSuccess(t)

			for round := 1; round <= 3; round++ {
				files, err := filepath.Glob(filepath.Join(target, "one", "*"))
				if err != nil || len(files) < 2 {
					t.Fatalf("copied files: %v, %v", files, err)
				}
				for _, file := range files {
					if err := os.Chmod(file, 0o777); err != nil {
						t.Fatal(err)
					}
				}
				sb.RunCLI("diff", "--json").AssertOutputContains(t, `"synced": true`)
				sb.RunCLI("sync").AssertOutputContains(t, "1 up to date")
			}
		})
	}
}

func TestSync_CopyMode_Project(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectRoot, "my-skill", map[string]string{
		"SKILL.md": "# My Skill",
	})

	// Override project config to use copy mode
	sb.WriteProjectConfig(projectRoot, `targets:
  - name: claude
    mode: copy
`)

	result := sb.RunCLIInDir(projectRoot, "sync", "-p")
	result.AssertSuccess(t)

	copied := filepath.Join(projectRoot, ".claude", "skills", "my-skill")
	if !sb.FileExists(filepath.Join(copied, "SKILL.md")) {
		t.Error("skill should be copied in project mode")
	}
	if sb.IsSymlink(copied) {
		t.Error("should be a real copy, not symlink")
	}
}

func TestSync_ProjectUnchangedManifest(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("claude")
			sb.WriteProjectConfig(root, "targets:\n  - name: claude\n    mode: "+mode+"\n")
			sb.CreateProjectSkill(root, "alpha", map[string]string{"SKILL.md": "# Alpha"})
			sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)
			path := filepath.Join(root, ".claude", "skills", sync.ManifestFile)
			before := sb.ReadFile(path)
			stamp := time.Unix(1700000000, 0)
			if err := os.Chtimes(path, stamp, stamp); err != nil {
				t.Fatal(err)
			}

			sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)
			if after := sb.ReadFile(path); after != before {
				t.Errorf("unchanged sync modified manifest:\n%s\nwas:\n%s", after, before)
			}
			if info, err := os.Stat(path); err != nil || !info.ModTime().Equal(stamp) {
				t.Errorf("unchanged sync rewrote manifest: %v, %v", info, err)
			}
		})
	}
}

func TestSync_CopyTrackedManifestAcrossClones(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	testutil.RunGit(t, root, "init")
	sb.WriteProjectConfig(root, "targets:\n  - name: claude\n    mode: copy\n")
	sb.CreateProjectSkill(root, "beta", map[string]string{"SKILL.md": "# Beta"})
	source := sb.CreateProjectSkill(root, "alpha", map[string]string{"SKILL.md": "# Alpha"})
	stamp := time.Unix(1700000000, 0)
	if err := os.Chtimes(filepath.Join(source, "SKILL.md"), stamp, stamp); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)
	testutil.RunGit(t, root, "add", "-f", ".skillshare/config.yaml", ".skillshare/skills", ".claude/skills")
	testutil.ConfigureGitUser(t, root)
	testutil.RunGit(t, root, "commit", "-m", "Commit managed copies")

	clone := filepath.Join(sb.Root, "clone")
	testutil.RunGit(t, sb.Root, "clone", root, clone)
	target := filepath.Join(clone, ".claude", "skills")
	for _, args := range [][]string{{"sync", "-p"}, {"sync", "-p", "--force"}} {
		sb.RunCLIInDir(clone, args...).AssertSuccess(t)
		if diff := testutil.RunGit(t, clone, "diff", "--", ".claude/skills"); diff != "" {
			t.Errorf("%v dirtied unchanged copies:\n%s", args, diff)
		}
	}

	dir := sb.CreateProjectSkill(clone, "alpha", map[string]string{"SKILL.md": "# Updated"})
	sb.RunCLIInDir(clone, "sync", "-p").AssertSuccess(t)
	if got := sb.ReadFile(filepath.Join(target, "alpha", "SKILL.md")); got != "# Updated" {
		t.Fatalf("copy after update: %q", got)
	}
	if err := os.Rename(dir, filepath.Join(clone, "retired")); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(clone, "sync", "-p").AssertSuccess(t)
	if _, err := os.Stat(filepath.Join(target, "alpha")); !os.IsNotExist(err) {
		t.Errorf("expected retired copy to be pruned, stat: %v", err)
	}
}
