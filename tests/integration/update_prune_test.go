//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

// setupMultiSkillRepo creates a bare remote with two skills under skills/,
// installs both via CLI, then deletes one skill from the remote and pushes.
// Returns (remoteBare, keepName, deletedName).
func setupMultiSkillRepo(t *testing.T, sb *testutil.Sandbox) (string, string, string) {
	t.Helper()

	remoteRepo := filepath.Join(sb.Root, "multi-skill.git")
	workClone := filepath.Join(sb.Root, "work-multi")
	gitInit(t, remoteRepo, true)
	gitClone(t, remoteRepo, workClone)

	// Two skills in the repo
	os.MkdirAll(filepath.Join(workClone, "skills", "keep-skill"), 0755)
	os.WriteFile(filepath.Join(workClone, "skills", "keep-skill", "SKILL.md"),
		[]byte("---\nname: keep-skill\n---\n# Keep"), 0644)
	os.MkdirAll(filepath.Join(workClone, "skills", "stale-skill"), 0755)
	os.WriteFile(filepath.Join(workClone, "skills", "stale-skill", "SKILL.md"),
		[]byte("---\nname: stale-skill\n---\n# Stale"), 0644)
	gitAddCommit(t, workClone, "add two skills")
	gitPush(t, workClone)

	// Install both skills via CLI
	installResult := sb.RunCLI("install", "file://"+remoteRepo+"//skills/keep-skill", "--skip-audit")
	installResult.AssertSuccess(t)
	installResult2 := sb.RunCLI("install", "file://"+remoteRepo+"//skills/stale-skill", "--skip-audit")
	installResult2.AssertSuccess(t)

	// Delete the stale skill from remote and push
	os.RemoveAll(filepath.Join(workClone, "skills", "stale-skill"))
	os.WriteFile(filepath.Join(workClone, "skills", "keep-skill", "SKILL.md"),
		[]byte("---\nname: keep-skill\n---\n# Keep v2"), 0644)
	gitAddCommit(t, workClone, "remove stale-skill, update keep-skill")
	gitPush(t, workClone)

	return remoteRepo, "keep-skill", "stale-skill"
}

func TestUpdate_Prune_RemovesStaleSkill(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)

	_, keepName, staleName := setupMultiSkillRepo(t, sb)

	// Verify both skills exist
	if _, err := os.Stat(filepath.Join(sb.SourcePath, keepName)); err != nil {
		t.Fatalf("keep-skill should exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sb.SourcePath, staleName)); err != nil {
		t.Fatalf("stale-skill should exist before prune: %v", err)
	}

	// update --all --prune --skip-audit
	result := sb.RunCLI("update", "--all", "--prune", "--skip-audit")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "pruned")
	result.AssertAnyOutputContains(t, staleName)

	// stale-skill should be removed (moved to trash)
	if _, err := os.Stat(filepath.Join(sb.SourcePath, staleName)); !os.IsNotExist(err) {
		t.Error("stale-skill should have been removed from source")
	}

	// keep-skill should still exist and be updated
	keepContent := sb.ReadFile(filepath.Join(sb.SourcePath, keepName, "SKILL.md"))
	if keepContent == "" {
		t.Fatal("keep-skill should still exist after prune")
	}
}

// A pruned skill's folder goes when it is left empty; sync would take it for
// the mount point of a drive that is not connected and keep the skill's link.
func TestUpdate_Prune_RemovesTheFolderItEmpties(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)

	repo, work := filepath.Join(sb.Root, "group.git"), filepath.Join(sb.Root, "work-group")
	gitInit(t, repo, true)
	gitClone(t, repo, work)
	for _, name := range []string{"keep-skill", "stale-skill"} {
		sb.WriteFile(filepath.Join(work, "skills", name, "SKILL.md"), "---\nname: "+name+"\n---\n")
	}
	gitAddCommit(t, work, "add two skills")
	gitPush(t, work)
	sb.RunCLI("install", "file://"+repo+"//skills/keep-skill", "--skip-audit").AssertSuccess(t)
	sb.RunCLI("install", "file://"+repo+"//skills/stale-skill", "--into", "team/tools", "--skip-audit", "--force").AssertSuccess(t)
	if err := os.RemoveAll(filepath.Join(work, "skills", "stale-skill")); err != nil {
		t.Fatal(err)
	}
	gitAddCommit(t, work, "remove stale-skill")
	gitPush(t, work)

	sb.RunCLI("update", "--all", "--prune", "--skip-audit").AssertSuccess(t)

	if _, err := os.Stat(filepath.Join(sb.SourcePath, "team")); !os.IsNotExist(err) {
		t.Errorf("empty folder left behind: %v", err)
	}
}

func TestUpdate_StaleWarning_NoPruneFlag(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)

	_, _, staleName := setupMultiSkillRepo(t, sb)

	// update --all (without --prune) --skip-audit
	result := sb.RunCLI("update", "--all", "--skip-audit")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "stale")
	result.AssertAnyOutputContains(t, "--prune")
	result.AssertAnyOutputContains(t, staleName)

	// stale-skill should still exist (not pruned)
	if _, err := os.Stat(filepath.Join(sb.SourcePath, staleName)); err != nil {
		t.Error("stale-skill should still exist without --prune flag")
	}
}

// Another skill of the same name is not the installed one, so a skill deleted
// upstream is stale and keeps its files, however its path was typed (#2001).
func TestUpdate_StaleSkillIsNotReplacedByNamesake(t *testing.T) {
	for _, tt := range []struct {
		name, installed string
		others          []string
	}{
		{"one namesake", "frontend/lint", []string{"backend/lint"}},
		{"two namesakes", "frontend/lint", []string{"backend/lint", "infra/lint"}},
		{"installed by a short path", "lint", []string{"backend/lint"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			setupGlobalConfig(sb)

			remote, work := filepath.Join(sb.Root, "names.git"), filepath.Join(sb.Root, "names-work")
			gitInit(t, remote, true)
			gitClone(t, remote, work)
			write := func(path string) {
				sb.WriteFile(filepath.Join(work, path, "SKILL.md"), "---\nname: lint\ndescription: Lint code\n---\n"+path)
			}
			write("frontend/lint")
			gitAddCommit(t, work, "add the skill")
			gitPush(t, work)
			sb.RunCLI("install", "file://"+remote+"//"+tt.installed, "--skip-audit").AssertSuccess(t)

			os.RemoveAll(filepath.Join(work, "frontend"))
			for _, other := range tt.others {
				write(other)
			}
			gitAddCommit(t, work, "replace the skill")
			gitPush(t, work)

			for _, arg := range []string{"lint", "--all"} {
				result := sb.RunCLI("update", arg, "--skip-audit")
				result.AssertSuccess(t)
				result.AssertAnyOutputContains(t, "stale")
				if got := sb.ReadFile(filepath.Join(sb.SourcePath, "lint", "SKILL.md")); !strings.HasSuffix(got, "frontend/lint") {
					t.Fatalf("update %s replaced the skill with %q", arg, got)
				}
			}
		})
	}
}

// TestUpdate_Prune_AllStale verifies that when ALL skills from a repo are
// deleted upstream, --prune removes them all without panic or error.
func TestUpdate_Prune_AllStale(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)

	remoteRepo := filepath.Join(sb.Root, "all-stale.git")
	workClone := filepath.Join(sb.Root, "all-stale-work")
	gitInit(t, remoteRepo, true)
	gitClone(t, remoteRepo, workClone)

	// Two skills, both will be deleted
	for _, name := range []string{"alpha", "beta"} {
		os.MkdirAll(filepath.Join(workClone, "skills", name), 0755)
		os.WriteFile(filepath.Join(workClone, "skills", name, "SKILL.md"),
			[]byte("---\nname: "+name+"\n---\n# "+name), 0644)
	}
	gitAddCommit(t, workClone, "add two skills")
	gitPush(t, workClone)

	// Install both
	for _, name := range []string{"alpha", "beta"} {
		r := sb.RunCLI("install", "file://"+remoteRepo+"//skills/"+name, "--skip-audit")
		r.AssertSuccess(t)
	}

	// Delete ALL skills from remote
	os.RemoveAll(filepath.Join(workClone, "skills", "alpha"))
	os.RemoveAll(filepath.Join(workClone, "skills", "beta"))
	os.MkdirAll(filepath.Join(workClone, "skills"), 0755) // keep dir so git tracks it
	os.WriteFile(filepath.Join(workClone, "skills", ".gitkeep"), []byte(""), 0644)
	gitAddCommit(t, workClone, "remove all skills")
	gitPush(t, workClone)

	result := sb.RunCLI("update", "--all", "--prune", "--skip-audit")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "pruned")

	// Both should be gone
	for _, name := range []string{"alpha", "beta"} {
		if _, err := os.Stat(filepath.Join(sb.SourcePath, name)); !os.IsNotExist(err) {
			t.Errorf("%s should have been pruned", name)
		}
	}

	// Registry should not contain either
	regPath := filepath.Join(sb.SourcePath, "registry.yaml")
	if _, err := os.Stat(regPath); err == nil {
		regContent := sb.ReadFile(regPath)
		for _, name := range []string{"alpha", "beta"} {
			if contains(regContent, name) {
				t.Errorf("registry should not contain pruned skill %q", name)
			}
		}
	}
}

// TestUpdate_Prune_StandaloneSkill verifies Phase 3 stale detection for
// standalone skills (not grouped by repo URL).
func TestUpdate_Prune_StandaloneSkill(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)

	remoteRepo := filepath.Join(sb.Root, "standalone.git")
	workClone := filepath.Join(sb.Root, "standalone-work")
	gitInit(t, remoteRepo, true)
	gitClone(t, remoteRepo, workClone)

	// Single skill in a unique subdir
	os.MkdirAll(filepath.Join(workClone, "my-skill"), 0755)
	os.WriteFile(filepath.Join(workClone, "my-skill", "SKILL.md"),
		[]byte("---\nname: my-skill\n---\n# My Skill"), 0644)
	gitAddCommit(t, workClone, "add skill")
	gitPush(t, workClone)

	r := sb.RunCLI("install", "file://"+remoteRepo+"//my-skill", "--skip-audit")
	r.AssertSuccess(t)

	// Delete skill from remote
	os.RemoveAll(filepath.Join(workClone, "my-skill"))
	os.WriteFile(filepath.Join(workClone, ".gitkeep"), []byte(""), 0644)
	gitAddCommit(t, workClone, "remove skill")
	gitPush(t, workClone)

	// Without --prune: should warn
	result := sb.RunCLI("update", "--all", "--skip-audit")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "stale")

	// With --prune: should remove
	result2 := sb.RunCLI("update", "--all", "--prune", "--skip-audit")
	result2.AssertSuccess(t)
	result2.AssertAnyOutputContains(t, "pruned")

	if _, err := os.Stat(filepath.Join(sb.SourcePath, "my-skill")); !os.IsNotExist(err) {
		t.Error("standalone stale skill should have been pruned")
	}
}

// TestUpdate_Prune_NestedIntoSkill verifies that skills installed with --into
// (nested under a group directory) are correctly pruned and cleaned from registry.
func TestUpdate_Prune_NestedIntoSkill(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)

	remoteRepo := filepath.Join(sb.Root, "nested.git")
	workClone := filepath.Join(sb.Root, "nested-work")
	gitInit(t, remoteRepo, true)
	gitClone(t, remoteRepo, workClone)

	// Two skills
	for _, name := range []string{"keep-nested", "stale-nested"} {
		os.MkdirAll(filepath.Join(workClone, "skills", name), 0755)
		os.WriteFile(filepath.Join(workClone, "skills", name, "SKILL.md"),
			[]byte("---\nname: "+name+"\n---\n# "+name), 0644)
	}
	gitAddCommit(t, workClone, "add skills")
	gitPush(t, workClone)

	// Install both into a group directory
	for _, name := range []string{"keep-nested", "stale-nested"} {
		r := sb.RunCLI("install", "file://"+remoteRepo+"//skills/"+name, "--into", "mygroup", "--skip-audit")
		r.AssertSuccess(t)
	}

	// Verify nested install: skills should be under mygroup/
	if _, err := os.Stat(filepath.Join(sb.SourcePath, "mygroup", "stale-nested")); err != nil {
		t.Fatalf("nested skill should exist: %v", err)
	}

	// Delete stale-nested from remote, update keep-nested
	os.RemoveAll(filepath.Join(workClone, "skills", "stale-nested"))
	os.WriteFile(filepath.Join(workClone, "skills", "keep-nested", "SKILL.md"),
		[]byte("---\nname: keep-nested\n---\n# keep-nested v2"), 0644)
	gitAddCommit(t, workClone, "remove stale-nested")
	gitPush(t, workClone)

	result := sb.RunCLI("update", "--all", "--prune", "--skip-audit")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "pruned")
	result.AssertAnyOutputContains(t, "stale-nested")

	// stale-nested should be gone
	if _, err := os.Stat(filepath.Join(sb.SourcePath, "mygroup", "stale-nested")); !os.IsNotExist(err) {
		t.Error("nested stale skill should have been pruned")
	}

	// keep-nested should still exist
	if _, err := os.Stat(filepath.Join(sb.SourcePath, "mygroup", "keep-nested")); err != nil {
		t.Error("keep-nested should still exist after prune")
	}

	// Registry should not contain stale-nested
	regPath := filepath.Join(sb.SourcePath, "registry.yaml")
	if _, err := os.Stat(regPath); err == nil {
		regContent := sb.ReadFile(regPath)
		if contains(regContent, "stale-nested") {
			t.Error("registry should not contain pruned nested skill")
		}
		if !contains(regContent, "keep-nested") {
			t.Error("registry should still contain keep-nested")
		}
	}
}

// writeMetaForRepo writes metadata matching a repo-installed skill to the centralized store.
func writeMetaForRepo(t *testing.T, skillDir, repoURL, subdir string) {
	t.Helper()
	sourceDir := findSourceRoot(skillDir)
	rel, _ := filepath.Rel(sourceDir, skillDir)

	store, err := install.LoadMetadata(sourceDir)
	if err != nil {
		t.Fatalf("writeMetaForRepo: load: %v", err)
	}
	store.Set(rel, &install.MetadataEntry{
		Source:  repoURL + "//" + subdir,
		Type:    "github",
		RepoURL: repoURL,
		Subdir:  subdir,
		Version: "abc123",
	})
	if err := store.Save(sourceDir); err != nil {
		t.Fatalf("writeMetaForRepo: save: %v", err)
	}
}

func TestUpdate_PruneFailure(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	_, work := setupGroupedSkills(t, sb, "stale", "kept")
	if err := os.RemoveAll(filepath.Join(work, "skills", "stale")); err != nil {
		t.Fatal(err)
	}
	sb.WriteFile(filepath.Join(work, ".gitkeep"), "")
	gitAddCommit(t, work, "remove stale skill")
	gitPush(t, work)
	trash := filepath.Join(sb.Home, ".local", "share", "skillshare", "trash")
	if err := os.Rename(trash, trash+"-old"); err != nil {
		t.Fatal(err)
	}
	sb.WriteFile(trash, "blocked")

	for _, target := range []string{"stale", "--all"} {
		t.Run(target, func(t *testing.T) {
			result := sb.RunCLI("update", target, "--prune", "--json")
			result.AssertExitCode(t, 1)
			out := parseMergeJSON(t, result.Stdout)
			if item := out.item(t, "stale"); out.Skipped != 1 || item.Status != "failed" || item.Error == "" {
				t.Fatalf("expected prune failure: %+v", out)
			}
		})
	}
}
