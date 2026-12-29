//go:build !online

package integration

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/testutil"
	"skillshare/internal/trash"
)

func TestUninstall_JSONBatchFailureReasons(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	for _, name := range []string{"_a", "_b", "_broken"} {
		makeDirtyRepo(t, filepath.Join(sb.SourcePath, name))
	}
	sb.WriteFile(filepath.Join(sb.SourcePath, "_broken", ".git", "index"), "corrupt")
	for _, name := range []string{"_repo/x", "_repo/y"} {
		sb.CreateSkill(name, map[string]string{"SKILL.md": "# Child"})
	}
	initGitRepo(t, filepath.Join(sb.SourcePath, "_repo"))

	check := func(t *testing.T, args []string, reasons ...string) {
		t.Helper()
		result := sb.RunCLIEnv(sb.MachineEnv(), append([]string{"uninstall", "-g", "--json", "gone"}, args...)...)
		result.AssertFailure(t)
		msg, _ := parseJSON(t, result.Stdout)["error"].(string)
		for _, reason := range append(reasons, "gone: skill 'gone' not found") {
			if !strings.Contains(msg, reason) {
				t.Errorf("missing %q in error %q", reason, msg)
			}
		}
	}

	t.Run("dirty", func(t *testing.T) {
		check(t, []string{"_a", "_b"}, "_a: uncommitted changes", "_b: uncommitted changes")
	})
	t.Run("nested dry run", func(t *testing.T) {
		check(t, []string{"_repo/x", "_repo/y", "--dry-run"},
			"_repo/x: inside a tracked repo", "_repo/y: inside a tracked repo")
	})
	t.Run("dry run ignores nested git state", func(t *testing.T) {
		makeDirtyRepo(t, filepath.Join(sb.SourcePath, "group", "_dirty"))
		result := sb.RunCLIEnv(sb.MachineEnv(), "uninstall", "-g", "--json", "--dry-run", "group", "_repo/x")
		result.AssertFailure(t)
		msg, _ := parseJSON(t, result.Stdout)["error"].(string)
		if !strings.Contains(msg, "_repo/x: inside a tracked repo") || strings.Contains(msg, "group") {
			t.Fatalf("unexpected dry-run error: %q", msg)
		}
	})
	t.Run("mixed preflight", func(t *testing.T) {
		check(t, []string{"_repo/x", "_a", "_broken"},
			"_repo/x: inside a tracked repo", "_a: uncommitted changes", "_broken: failed to check git status")
	})
	t.Run("move failure", func(t *testing.T) {
		sb.CreateSkill("plain", map[string]string{"SKILL.md": "# Plain"})
		trashDir := filepath.Join(sb.Home, ".local/share/skillshare/trash")
		if err := os.Remove(trashDir); err != nil {
			t.Fatal(err)
		}
		sb.WriteFile(trashDir, "blocked")
		check(t, []string{"_a", "plain"}, "_a: uncommitted changes", "plain: failed to move to trash")
	})
}

func TestUninstall_ExistingSkill_Removes(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create existing skill in source
	sb.CreateSkill("my-skill", map[string]string{"SKILL.md": "# My Skill"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Uninstall with --force to skip confirmation
	result := sb.RunCLI("uninstall", "my-skill", "--force")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Uninstall ")
	result.AssertOutputContains(t, "my-skill")

	// Verify skill was removed
	skillPath := filepath.Join(sb.SourcePath, "my-skill")
	if sb.FileExists(skillPath) {
		t.Error("skill should be removed after uninstall")
	}
}

func TestUninstall_NotFound_Errors(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "nonexistent-skill", "--force")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not found")
}

func TestUninstall_DryRun_NoChanges(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create existing skill in source
	sb.CreateSkill("dry-run-skill", map[string]string{"SKILL.md": "# Dry Run"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "dry-run-skill", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "dry-run")
	result.AssertOutputContains(t, "would move to trash")

	// Verify skill was NOT removed
	skillPath := filepath.Join(sb.SourcePath, "dry-run-skill")
	if !sb.FileExists(skillPath) {
		t.Error("skill should not be removed in dry-run mode")
	}
}

func TestUninstall_Help_ShowsUsage(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("uninstall", "--help")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Usage  skillshare")
	result.AssertOutputContains(t, "--force")
	result.AssertOutputContains(t, "--dry-run")
}

func TestUninstall_NoArgs_ShowsHelp(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "skill name or --group is required")
}

func TestUninstall_NestedSkill_ResolvesByBasename(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create nested skill in organizational folder
	sb.CreateSkill("frontend/react/react-best-practices", map[string]string{
		"SKILL.md": "# React Best Practices",
	})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Uninstall by short name (basename only)
	result := sb.RunCLI("uninstall", "react-best-practices", "--force")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Uninstall ")

	// Verify nested skill was removed
	skillPath := filepath.Join(sb.SourcePath, "frontend", "react", "react-best-practices")
	if sb.FileExists(skillPath) {
		t.Error("nested skill should be removed after uninstall by basename")
	}
}

func TestUninstall_NestedSkill_FullPathAlsoWorks(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("backend/go-patterns", map[string]string{
		"SKILL.md": "# Go Patterns",
	})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Uninstall by full nested path
	result := sb.RunCLI("uninstall", "backend/go-patterns", "--force")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "✓ Uninstall ")
}

func TestUninstall_ShowsMetadata(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create skill with metadata in centralized store (simulating installed skill)
	sb.CreateSkill("meta-skill", map[string]string{
		"SKILL.md": "# Meta Skill",
	})
	metaStore := install.NewMetadataStore()
	metaStore.Set("meta-skill", &install.MetadataEntry{
		Source: "github.com/user/repo",
		Type:   "github",
	})
	metaStore.Save(sb.SourcePath)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "meta-skill", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "github.com/user/repo")
}

// --- Multi-skill tests ---

func TestUninstall_MultipleSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "# Alpha"})
	sb.CreateSkill("beta", map[string]string{"SKILL.md": "# Beta"})
	sb.CreateSkill("gamma", map[string]string{"SKILL.md": "# Gamma"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "alpha", "beta", "gamma", "-f")
	result.AssertSuccess(t)

	for _, name := range []string{"alpha", "beta", "gamma"} {
		if sb.FileExists(filepath.Join(sb.SourcePath, name)) {
			t.Errorf("skill %s should be removed", name)
		}
	}
}

func TestUninstall_MultipleSkills_PartialNotFound(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("exists-a", map[string]string{"SKILL.md": "# A"})
	sb.CreateSkill("exists-b", map[string]string{"SKILL.md": "# B"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "exists-a", "nonexistent", "exists-b", "-f")
	result.AssertSuccess(t) // partial success = exit 0
	result.AssertAnyOutputContains(t, "not found")

	if sb.FileExists(filepath.Join(sb.SourcePath, "exists-a")) {
		t.Error("exists-a should be removed")
	}
	if sb.FileExists(filepath.Join(sb.SourcePath, "exists-b")) {
		t.Error("exists-b should be removed")
	}
}

func TestUninstall_MultipleSkills_AllNotFound(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "x", "y", "z", "-f")
	result.AssertFailure(t)
}

func TestUninstall_MultipleSkills_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("dry-a", map[string]string{"SKILL.md": "# A"})
	sb.CreateSkill("dry-b", map[string]string{"SKILL.md": "# B"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "dry-a", "dry-b", "-n")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "would move to trash")

	// Both should still exist
	if !sb.FileExists(filepath.Join(sb.SourcePath, "dry-a")) {
		t.Error("dry-a should not be removed in dry-run")
	}
	if !sb.FileExists(filepath.Join(sb.SourcePath, "dry-b")) {
		t.Error("dry-b should not be removed in dry-run")
	}
}

// --- Group tests ---

func TestUninstall_Group(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("frontend/skill-a", map[string]string{"SKILL.md": "# A"})
	sb.CreateSkill("frontend/skill-b", map[string]string{"SKILL.md": "# B"})
	sb.CreateSkill("backend/skill-c", map[string]string{"SKILL.md": "# C"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "--group", "frontend", "-f")
	result.AssertSuccess(t)

	if sb.FileExists(filepath.Join(sb.SourcePath, "frontend", "skill-a")) {
		t.Error("frontend/skill-a should be removed")
	}
	if sb.FileExists(filepath.Join(sb.SourcePath, "frontend", "skill-b")) {
		t.Error("frontend/skill-b should be removed")
	}
	// backend should be untouched
	if !sb.FileExists(filepath.Join(sb.SourcePath, "backend", "skill-c")) {
		t.Error("backend/skill-c should NOT be removed")
	}
}

func TestUninstall_Group_PrefixMatch(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("frontend/react/hooks", map[string]string{"SKILL.md": "# Hooks"})
	sb.CreateSkill("frontend/vue/composables", map[string]string{"SKILL.md": "# Composables"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "--group", "frontend", "-f")
	result.AssertSuccess(t)

	if sb.FileExists(filepath.Join(sb.SourcePath, "frontend", "react", "hooks")) {
		t.Error("frontend/react/hooks should be removed via prefix match")
	}
	if sb.FileExists(filepath.Join(sb.SourcePath, "frontend", "vue", "composables")) {
		t.Error("frontend/vue/composables should be removed via prefix match")
	}
}

func TestUninstall_Group_NotFound(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "--group", "nonexistent", "-f")
	result.AssertFailure(t)
}

func TestUninstall_Group_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("frontend/dry-skill", map[string]string{"SKILL.md": "# Dry"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "--group", "frontend", "-n")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "would move to trash")

	if !sb.FileExists(filepath.Join(sb.SourcePath, "frontend", "dry-skill")) {
		t.Error("dry-run should not remove skills")
	}
}

// --- Mixed tests ---

func TestUninstall_Mixed(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("standalone", map[string]string{"SKILL.md": "# Standalone"})
	sb.CreateSkill("frontend/react-hooks", map[string]string{"SKILL.md": "# Hooks"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "standalone", "-G", "frontend", "-f")
	result.AssertSuccess(t)

	if sb.FileExists(filepath.Join(sb.SourcePath, "standalone")) {
		t.Error("standalone should be removed")
	}
	if sb.FileExists(filepath.Join(sb.SourcePath, "frontend", "react-hooks")) {
		t.Error("frontend/react-hooks should be removed via group")
	}
}

func TestUninstall_Mixed_Dedup(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("frontend/my-skill", map[string]string{"SKILL.md": "# My Skill"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Specify the same skill by name AND by group — should only uninstall once
	result := sb.RunCLI("uninstall", "frontend/my-skill", "-G", "frontend", "-f")
	result.AssertSuccess(t)

	if sb.FileExists(filepath.Join(sb.SourcePath, "frontend", "my-skill")) {
		t.Error("skill should be removed")
	}
}

// TestUninstall_GroupDir_RemovesConfigEntries verifies that uninstalling a group
// directory (not --group flag, but a directory name) removes all member skills
// from the config.yaml skills manifest.
func TestUninstall_GroupDir_RemovesConfigEntries(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("mygroup/skill-a", map[string]string{"SKILL.md": "# A"})
	sb.CreateSkill("mygroup/skill-b", map[string]string{"SKILL.md": "# B"})
	sb.CreateSkill("other/skill-c", map[string]string{"SKILL.md": "# C"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)
	// Write metadata directly to .metadata.json
	store := install.NewMetadataStore()
	store.Set("skill-a", &install.MetadataEntry{Source: "github.com/org/repo/skill-a", Group: "mygroup"})
	store.Set("skill-b", &install.MetadataEntry{Source: "github.com/org/repo/skill-b", Group: "mygroup"})
	store.Set("skill-c", &install.MetadataEntry{Source: "github.com/org/repo/skill-c", Group: "other"})
	store.Save(sb.SourcePath)

	result := sb.RunCLI("uninstall", "mygroup", "-f")
	result.AssertSuccess(t)

	// Group directory should be removed from disk
	if sb.FileExists(filepath.Join(sb.SourcePath, "mygroup")) {
		t.Error("mygroup directory should be removed")
	}

	// Metadata should no longer contain mygroup skills
	store, err := install.LoadMetadata(sb.SourcePath)
	if err != nil {
		t.Fatalf("load metadata: %v", err)
	}
	if store.Has("skill-a") {
		t.Error("metadata should not contain skill-a after group uninstall")
	}
	if store.Has("skill-b") {
		t.Error("metadata should not contain skill-b after group uninstall")
	}
	// other group should be untouched
	if !store.Has("skill-c") {
		t.Error("metadata should still contain skill-c from other group")
	}
}

func TestUninstall_MultipleGroupDirs_UsesGroupCopy(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("fix-review/checklist", map[string]string{"SKILL.md": "# Checklist"})
	sb.CreateSkill("security/audit", map[string]string{"SKILL.md": "# Audit"})
	sb.CreateSkill("other/keep", map[string]string{"SKILL.md": "# Keep"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "fix-review", "security/", "--force")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "group, 1 skill")
	result.AssertAnyOutputContains(t, "Uninstalled 2 groups")
	result.AssertAnyOutputContains(t, "fix-review")
	result.AssertAnyOutputContains(t, "security")

	if sb.FileExists(filepath.Join(sb.SourcePath, "fix-review")) {
		t.Error("fix-review group should be removed")
	}
	if sb.FileExists(filepath.Join(sb.SourcePath, "security")) {
		t.Error("security group should be removed")
	}
	if !sb.FileExists(filepath.Join(sb.SourcePath, "other", "keep")) {
		t.Error("other/keep should NOT be removed")
	}
}

func TestUninstall_GroupDirWithTrailingSlash_RemovesConfigEntries(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("security/scan", map[string]string{"SKILL.md": "# Scan"})
	sb.CreateSkill("security/hardening", map[string]string{"SKILL.md": "# Hardening"})
	sb.CreateSkill("other/keep", map[string]string{"SKILL.md": "# Keep"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)
	// Write metadata directly to .metadata.json
	store := install.NewMetadataStore()
	store.Set("scan", &install.MetadataEntry{Source: "github.com/org/repo/scan", Group: "security"})
	store.Set("hardening", &install.MetadataEntry{Source: "github.com/org/repo/hardening", Group: "security"})
	store.Set("keep", &install.MetadataEntry{Source: "github.com/org/repo/keep", Group: "other"})
	store.Save(sb.SourcePath)

	result := sb.RunCLI("uninstall", "security/", "-f")
	result.AssertSuccess(t)

	store, err := install.LoadMetadata(sb.SourcePath)
	if err != nil {
		t.Fatalf("load metadata: %v", err)
	}
	if store.Has("scan") {
		t.Error("metadata should not contain scan after security/ uninstall")
	}
	if store.Has("hardening") {
		t.Error("metadata should not contain hardening after security/ uninstall")
	}
	if !store.Has("keep") {
		t.Error("metadata should still contain keep from other group")
	}
}

// --- --all tests ---

func TestUninstall_AllFlag(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "# Alpha"})
	sb.CreateSkill("beta", map[string]string{"SKILL.md": "# Beta"})
	sb.CreateSkill("gamma", map[string]string{"SKILL.md": "# Gamma"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
skills:
  - name: alpha
    source: github.com/org/alpha
  - name: beta
    source: github.com/org/beta
  - name: gamma
    source: github.com/org/gamma
`)

	for _, name := range []string{"red/one", "blue/one", "blue/two", "blue/pkg", "blue/pkg/sub", "green/three"} {
		sb.CreateSkill(name, map[string]string{"SKILL.md": "# Skill"})
	}
	sb.RunCLI("disable", "one", "-g").AssertSuccess(t)
	sb.RunCLI("disable", "gamma", "-g").AssertSuccess(t)
	sb.CreateSkill("blue/local", map[string]string{"SKILL.md": "# Local"})
	sb.WriteFile(filepath.Join(sb.SourcePath, ".skillignore.local"), "blue/local/\n")
	result := sb.RunCLI("uninstall", "--all", "--force", "--json")
	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "blue/pkg/sub")

	for _, name := range []string{"alpha", "beta", "blue/two", "blue/pkg", "green"} {
		if sb.FileExists(filepath.Join(sb.SourcePath, name)) {
			t.Errorf("skill %s should be removed after --all", name)
		}
	}

	for _, name := range []string{"gamma", "red/one", "blue/one", "blue/local"} {
		if !sb.FileExists(filepath.Join(sb.SourcePath, name, "SKILL.md")) {
			t.Errorf("disabled %s was removed", name)
		}
	}
	store, err := install.LoadMetadata(sb.SourcePath)
	if err != nil {
		t.Fatalf("load metadata: %v", err)
	}
	if store.Has("alpha") || store.Has("beta") || !store.Has("gamma") {
		t.Error("only gamma should remain in metadata")
	}
}

func TestUninstall_AllProject(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	projectSource := filepath.Join(projectRoot, ".skillshare", "skills")

	sb.CreateProjectSkill(projectRoot, "skill-a", map[string]string{"SKILL.md": "# A"})
	sb.CreateProjectSkill(projectRoot, "skill-b", map[string]string{"SKILL.md": "# B"})

	sb.WriteProjectConfig(projectRoot, `skills:
  - name: skill-a
    source: github.com/org/a
  - name: skill-b
    source: github.com/org/b
targets: []
`)

	sb.CreateProjectSkill(projectRoot, "red/one", map[string]string{"SKILL.md": "# One"})
	sb.CreateProjectSkill(projectRoot, "red/two", map[string]string{"SKILL.md": "# Two"})
	sb.CreateProjectSkill(projectRoot, "blue/one", map[string]string{"SKILL.md": "# One"})
	sb.RunCLIInDir(projectRoot, "disable", "one", "-p").AssertSuccess(t)

	result := sb.RunCLIInDir(projectRoot, "uninstall", "--all", "--force", "-p")
	result.AssertSuccess(t)

	for _, name := range []string{"skill-a", "skill-b", "red/two"} {
		if sb.FileExists(filepath.Join(projectSource, name)) {
			t.Errorf("skill %s should be removed after --all in project mode", name)
		}
	}
	for _, name := range []string{"red/one", "blue/one"} {
		if !sb.FileExists(filepath.Join(projectSource, name, "SKILL.md")) {
			t.Errorf("disabled %s was removed", name)
		}
	}
	repeat := sb.RunCLIInDir(projectRoot, "uninstall", "--all", "--json", "-p")
	repeat.AssertFailure(t)
	repeat.AssertAnyOutputContains(t, "no skills to uninstall (--all keeps disabled skills)")
}

func TestUninstall_AllSelection(t *testing.T) {
	for _, tc := range []struct {
		name, ignore, repoIgnore   string
		links, repos, keep, remove []string
	}{
		{name: "disabled parent", ignore: "pkg/\n!pkg/child/\n", keep: []string{"pkg", "pkg/disabled"}, remove: []string{"pkg/child"}},
		{name: "linked roots", ignore: "dev/\ngroup/one/\n", links: []string{"dev", "group"}, repos: []string{"group/_team"}, keep: []string{"dev", "group/one", "group/two", "group/_team/tool"}},
		{name: "tracked repos", ignore: "_mixed/one/\n_parked/one/\n", repos: []string{"_mixed", "_parked"}, keep: []string{"_mixed/one", "_mixed/two", "_parked/one"}},
		{name: "nested checkout", ignore: "_drafts/_team/one/\n", repos: []string{"_drafts/_team"}, keep: []string{"_drafts/_team/one", "_drafts/_team/two"}},
		{name: "repo ignore", repoIgnore: "fixture/\n", repos: []string{"_team"}, remove: []string{"_team/fixture", "_team/two"}},
		{name: "plain underscore folder", ignore: "_drafts/one/\n", keep: []string{"_drafts/one"}, remove: []string{"_drafts/two"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")
			for _, link := range tc.links {
				target := filepath.Join(sb.Root, "code", link)
				if err := os.MkdirAll(target, 0755); err != nil {
					t.Fatal(err)
				}
				sb.CreateSymlink(target, filepath.Join(sb.SourcePath, link))
			}
			for _, repo := range tc.repos {
				gitInit(t, filepath.Join(sb.SourcePath, repo), false)
				if tc.repoIgnore != "" {
					sb.WriteFile(filepath.Join(sb.SourcePath, repo, ".skillignore"), tc.repoIgnore)
				}
			}
			remove := append(tc.remove, "active")
			for _, name := range append(tc.keep, remove...) {
				sb.CreateSkill(name, map[string]string{"SKILL.md": "# " + name})
			}
			sb.WriteFile(filepath.Join(sb.SourcePath, ".skillignore"), tc.ignore)
			sb.RunCLI("uninstall", "--all", "--force", "--json", "-g").AssertSuccess(t)
			for _, name := range tc.keep {
				if !sb.FileExists(filepath.Join(sb.SourcePath, name, "SKILL.md")) {
					t.Errorf("lost %s", name)
				}
			}
			for _, name := range remove {
				if sb.FileExists(filepath.Join(sb.SourcePath, name)) {
					t.Errorf("%s remains", name)
				}
			}
		})
	}
}

func TestUninstall_AllMutualExclusion(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// --all + skill names
	result := sb.RunCLI("uninstall", "--all", "skill-a")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "--all cannot be used with skill names")

	// --all + --group
	result = sb.RunCLI("uninstall", "--all", "--group", "frontend")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "--all cannot be used with --group")
}

func TestUninstall_AllDryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("dry-all-a", map[string]string{"SKILL.md": "# A"})
	sb.CreateSkill("dry-all-b", map[string]string{"SKILL.md": "# B"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "--all", "-n")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "would move to trash")

	// Skills should NOT be removed
	if !sb.FileExists(filepath.Join(sb.SourcePath, "dry-all-a")) {
		t.Error("dry-all-a should not be removed in dry-run")
	}
	if !sb.FileExists(filepath.Join(sb.SourcePath, "dry-all-b")) {
		t.Error("dry-all-b should not be removed in dry-run")
	}
}

func TestUninstall_ShellGlobDetection(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Simulate what happens when shell expands * in a Go project directory
	result := sb.RunCLI("uninstall", "README.md", "go.mod", "go.sum", "cmd", "internal", "--force")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "--all")
}

// TestUninstall_BatchSkipsDirtyTrackedRepo verifies that --all skips dirty
// tracked repos, prints a skip summary, and still removes clean skills.
func TestUninstall_BatchSkipsDirtyTrackedRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create a tracked repo with uncommitted changes (dirty)
	dirtyRepoPath := filepath.Join(sb.SourcePath, "_dirty-repo")
	os.MkdirAll(dirtyRepoPath, 0755)
	os.WriteFile(filepath.Join(dirtyRepoPath, "SKILL.md"), []byte("# Dirty"), 0644)
	initGitRepo(t, dirtyRepoPath)
	// Add an untracked file to make it dirty
	os.WriteFile(filepath.Join(dirtyRepoPath, "uncommitted.txt"), []byte("dirty"), 0644)

	// Create 2 normal skills
	sb.CreateSkill("clean-a", map[string]string{"SKILL.md": "# A"})
	sb.CreateSkill("clean-b", map[string]string{"SKILL.md": "# B"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLIWithInput("y\n", "uninstall", "--all")
	result.AssertSuccess(t)

	// Dirty repo should still exist
	if !sb.FileExists(dirtyRepoPath) {
		t.Error("dirty tracked repo should NOT be removed")
	}

	// Clean skills should be removed
	if sb.FileExists(filepath.Join(sb.SourcePath, "clean-a")) {
		t.Error("clean-a should be removed")
	}
	if sb.FileExists(filepath.Join(sb.SourcePath, "clean-b")) {
		t.Error("clean-b should be removed")
	}

	// Skip summary should appear
	result.AssertAnyOutputContains(t, "skipped")
	result.AssertAnyOutputContains(t, "remaining")
}

func TestUninstall_SkillInsideTrackedRepoIsRefused(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	repoPath := filepath.Join(sb.SourcePath, "_team")
	skillPath := filepath.Join(repoPath, "foo")
	os.MkdirAll(skillPath, 0755)
	os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("# Foo"), 0644)
	initGitRepo(t, repoPath)
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "_team/foo", "--force")
	result.AssertAnyOutputContains(t, "uninstall the repo instead")
	if !sb.FileExists(skillPath) {
		t.Error("a skill inside a tracked repo must stay in the repo's checkout")
	}
}

// makeUnreadableTrackedRepo creates a tracked repo whose `git status` fails
// because its .git directory is empty.
func makeUnreadableTrackedRepo(t *testing.T, sb *testutil.Sandbox, name string) string {
	t.Helper()
	repoPath := filepath.Join(sb.SourcePath, name)
	if err := os.MkdirAll(filepath.Join(repoPath, ".git"), 0755); err != nil {
		t.Fatalf("failed to create fake .git dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repoPath, "SKILL.md"), []byte("# Broken"), 0644); err != nil {
		t.Fatal(err)
	}
	return repoPath
}

func TestUninstall_TrackedRepo_GitStatusErrorBlocksUninstall(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	repoPath := makeUnreadableTrackedRepo(t, sb, "_broken-repo")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLIWithInput("y\n", "uninstall", "_broken-repo")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "failed to check git status")

	if !sb.FileExists(repoPath) {
		t.Error("tracked repo must stay in place when git status cannot be read")
	}
}

func TestUninstall_BatchGitStatusErrorFailsRepoAndKeepsCleanSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	repoPath := makeUnreadableTrackedRepo(t, sb, "_broken-repo")
	sb.CreateSkill("clean-a", map[string]string{"SKILL.md": "# A"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "--all", "--json")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "failed to check git status")

	if !sb.FileExists(repoPath) {
		t.Error("tracked repo must stay in place when git status cannot be read")
	}
	if sb.FileExists(filepath.Join(sb.SourcePath, "clean-a")) {
		t.Error("clean-a should still be removed")
	}
}

// A bare name that resolves to a nested skill prunes that skill's metadata,
// under its full-path key or a legacy basename key.
func TestUninstall_NestedSkillByBasename_PrunesMetadata(t *testing.T) {
	for _, key := range []string{"frontend/foo", "foo"} {
		t.Run(key, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()

			sb.CreateSkill("frontend/foo", map[string]string{"SKILL.md": "# Foo"})
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			store := install.NewMetadataStore()
			store.Set(key, &install.MetadataEntry{Source: "github.com/org/repo/foo", Group: "frontend"})
			store.Save(sb.SourcePath)

			sb.RunCLI("uninstall", "foo", "-f").AssertSuccess(t)

			store, err := install.LoadMetadata(sb.SourcePath)
			if err != nil {
				t.Fatalf("load metadata: %v", err)
			}
			if store.Has(key) {
				t.Errorf("metadata entry %q should be pruned", key)
			}
		})
	}
}

// A top-level skill and a grouped skill may share a basename: uninstalling
// one keeps the other's metadata and target overrides.
func TestUninstall_SameBasename_KeepsOtherSkillMetadata(t *testing.T) {
	for remove, keep := range map[string]string{"foo": "frontend/foo", "frontend/foo": "foo"} {
		t.Run(remove, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()

			sb.CreateSkill("foo", map[string]string{"SKILL.md": "# Foo"})
			sb.CreateSkill("frontend/foo", map[string]string{"SKILL.md": "# Nested foo"})
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			store := install.NewMetadataStore()
			store.Set("foo", &install.MetadataEntry{Source: "github.com/org/repo/foo"})
			store.Set("frontend/foo", &install.MetadataEntry{Source: "github.com/org/other/foo", Group: "frontend"})
			store.SetTargetOverride("foo", []string{"claude"})
			store.SetTargetOverride("frontend/foo", []string{"cursor"})
			store.Save(sb.SourcePath)

			sb.RunCLI("uninstall", remove, "-f").AssertSuccess(t)

			store, err := install.LoadMetadata(sb.SourcePath)
			if err != nil {
				t.Fatalf("load metadata: %v", err)
			}
			if store.Has(remove) || !store.Has(keep) {
				t.Errorf("expected only %q to remain, got %v", keep, store.List())
			}
			if _, ok := store.TargetOverrides[keep]; !ok || len(store.TargetOverrides) != 1 {
				t.Errorf("expected only the override of %q to remain, got %v", keep, store.TargetOverrides)
			}
		})
	}
}

func TestUninstall_DeclarationOutput(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	store := install.NewMetadataStore()
	for _, name := range []string{"_team", "org/_other", "_one", "_two"} {
		store.Set(name, &install.MetadataEntry{Source: "https://example.invalid/unreachable.git", Tracked: true})
	}
	if err := store.Save(sb.SourcePath); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) *testutil.Result { return sb.RunCLIEnv(sb.MachineEnv(), args...) }
	dry := run("uninstall", "_team", "--dry-run", "-g")
	dry.AssertSuccess(t)
	dry.AssertOutputContains(t, "would remove record")
	if strings.Contains(dry.Output(), "reinstall with") || strings.Contains(dry.Output(), "would move to trash") {
		t.Fatal(dry.Output())
	}
	removed := run("uninstall", "_team", "--force", "-g")
	removed.AssertSuccess(t)
	removed.AssertOutputContains(t, "Removed record _team (nothing moved)")
	if strings.Contains(removed.Output(), "trash restore") {
		t.Fatal(removed.Output())
	}
	sb.CreateSkill("plain", map[string]string{"SKILL.md": "# plain"})
	for _, dryRun := range []bool{true, false} {
		args := []string{"uninstall", "other", "plain", "--json", "-g"}
		if dryRun {
			args = append(args, "--dry-run")
		}
		result := run(args...)
		result.AssertSuccess(t)
		var body struct {
			Removed, Failed []string
			RecordOnly      []string `json:"record_only"`
			DryRun          bool     `json:"dry_run"`
		}
		if err := json.Unmarshal([]byte(result.Stdout), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Removed) != 2 || body.Removed[0] != "org/_other" || body.Removed[1] != "plain" || len(body.Failed) != 0 || len(body.RecordOnly) != 1 || body.RecordOnly[0] != "org/_other" || body.DryRun != dryRun {
			t.Fatalf("wrong mixed-batch JSON: %s", result.Stdout)
		}
		logs, err := oplog.Read(sb.ConfigPath, oplog.OpsFile, 1)
		if err != nil || len(logs) != 1 {
			t.Fatalf("read uninstall log: %v %v", logs, err)
		}
		records, ok := logs[0].Args["record_only"].([]any)
		if !ok || len(records) != 1 || records[0] != "org/_other" || (logs[0].Args["dry_run"] == true) != dryRun {
			t.Fatalf("wrong mixed-batch log: %+v", logs[0])
		}
	}
	confirm := run("uninstall", "_one", "_two", "-g")
	confirm.AssertSuccess(t)
	confirm.AssertOutputContains(t, "Nothing on disk is deleted")
	if strings.Contains(confirm.Output(), "moved to trash") {
		t.Fatal(confirm.Output())
	}
	batch := run("uninstall", "_one", "_two", "--force", "-g")
	batch.AssertSuccess(t)
	if strings.Contains(batch.Output(), "trash list") || strings.Contains(batch.Output(), "moved to trash") {
		t.Fatal(batch.Output())
	}

}

func TestUninstall_JSONResolutionFailures(t *testing.T) {
	for _, mixed := range []bool{false, true} {
		for _, dryRun := range []bool{false, true} {
			t.Run(fmt.Sprintf("mixed=%t/dryRun=%t", mixed, dryRun), func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
				store := install.NewMetadataStore()
				for _, name := range []string{"a/_team", "b/_team", "_valid"} {
					store.Set(name, &install.MetadataEntry{Source: "https://example.invalid/unreachable.git", Tracked: true})
				}
				if err := store.Save(sb.SourcePath); err != nil {
					t.Fatal(err)
				}
				args := []string{"uninstall", "team", "--json", "-g"}
				if mixed {
					args = append(args, "_valid")
				}
				if dryRun {
					args = append(args, "--dry-run")
				}
				result := sb.RunCLIEnv(sb.MachineEnv(), args...)
				if mixed {
					result.AssertSuccess(t) // existing partial-success exit policy
				} else {
					result.AssertFailure(t)
				}
				var body struct {
					Removed, Failed []string
					DryRun          bool `json:"dry_run"`
				}
				if err := json.Unmarshal([]byte(result.Stdout), &body); err != nil {
					t.Fatal(err)
				}
				if len(body.Failed) != 1 || !strings.Contains(body.Failed[0], "team: multiple tracked repositories match: team") || !strings.Contains(body.Failed[0], "use the full path") || body.DryRun != dryRun {
					t.Fatalf("resolution failure lost: %s", result.Stdout)
				}
				if mixed && (len(body.Removed) != 1 || body.Removed[0] != "_valid") {
					t.Fatalf("valid result lost: %s", result.Stdout)
				}
				loaded, err := install.LoadMetadata(sb.SourcePath)
				if err != nil || !loaded.Has("a/_team") || !loaded.Has("b/_team") || loaded.Has("_valid") != (!mixed || dryRun) {
					t.Fatalf("wrong persisted removals: %+v, %v", loaded, err)
				}
			})
		}
	}
}

func TestUninstall_DeclarationWithUnreachableSource(t *testing.T) {
	for _, occupied := range []bool{false, true} {
		t.Run(map[bool]string{false: "absent", true: "occupied"}[occupied], func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			store := install.NewMetadataStore()
			store.Set("_team", &install.MetadataEntry{Source: "file:///nonexistent/team.git", Tracked: true})
			store.AuditAccepted = map[string][]string{"_team": {"accepted"}, "_team/child": {"accepted-child"}}
			if err := store.Save(sb.SourcePath); err != nil {
				t.Fatal(err)
			}
			if occupied {
				sb.CreateSkill("_team", map[string]string{"SKILL.md": "# occupant\n"})
			}
			sb.WriteFile(filepath.Join(sb.SourcePath, ".gitignore"), "_team/\n")
			run := func(args ...string) *testutil.Result { return sb.RunCLIEnv(sb.MachineEnv(), args...) }
			name := "team"
			if occupied {
				name = "_team"
			}
			result := run("uninstall", name, "--json", "-g")
			result.AssertSuccess(t)
			var body struct{ Removed []string }
			if err := json.Unmarshal([]byte(result.Stdout), &body); err != nil {
				t.Fatal(err)
			}
			if len(body.Removed) != 1 || body.Removed[0] != "_team" {
				t.Fatalf("wrong JSON: %s", result.Stdout)
			}
			loaded, err := install.LoadMetadata(sb.SourcePath)
			if err != nil || loaded.Has("_team") || len(loaded.AuditAccepted) != 0 {
				t.Fatalf("record not forgotten: %+v,%v", loaded, err)
			}
			if occupied && sb.ReadFile(filepath.Join(sb.SourcePath, "_team", "SKILL.md")) != "# occupant\n" {
				t.Fatal("occupant changed")
			}
			if sb.ReadFile(filepath.Join(sb.SourcePath, ".gitignore")) != "_team/\n" {
				t.Fatal("gitignore changed")
			}
			if len(trash.List(filepath.Join(sb.Home, ".local/share/skillshare/trash"))) != 0 {
				t.Fatal("declaration moved to trash")
			}
			run("install", "-g").AssertSuccess(t)
			if !occupied && sb.FileExists(filepath.Join(sb.SourcePath, "_team")) {
				t.Fatal("forgotten declaration restored")
			}
		})
	}
}

func writeUninstallPack(t *testing.T, root string) {
	t.Helper()
	for _, name := range []string{"alpha", "beta"} {
		writeSkill(t, root, filepath.Join("pack", name), name, "Original.")
	}
}

func TestUninstall_GroupInstalledFolderSkipsDirtyRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	writeUninstallPack(t, sb.Root)
	sb.RunCLIInDir(sb.Root, "install", "./pack", "--into", "team", "-g").AssertSuccess(t)
	pack := filepath.Join(sb.SourcePath, "team", "pack")
	writeSkill(t, pack, "_up", "up", "Original.")
	repo := filepath.Join(pack, "_up")
	initGitRepo(t, repo)
	edit := filepath.Join(repo, "uncommitted.txt")
	sb.WriteFile(edit, "dirty")

	sb.RunCLIWithInput("y\n", "uninstall", "--group", "team", "-g").AssertSuccess(t)
	if !sb.FileExists(edit) || sb.FileExists(filepath.Join(pack, "alpha")) {
		t.Fatal("expected group removal to preserve dirty checkout and remove alpha")
	}
	assertUninstallPackRecord(t, sb.SourcePath, true)
}

func assertUninstallPackRecord(t *testing.T, source string, want bool) {
	t.Helper()
	store, err := install.LoadMetadata(source)
	if err != nil {
		t.Fatal(err)
	}
	if got := store.GetExact("team/pack") != nil; got != want {
		t.Errorf("team/pack record present = %v, want %v", got, want)
	}
}

// A record can outlive its folder, for example when its source fails. Naming
// it removes the record, and never another skill that shares its last name.
func TestUninstall_RecordOfSkillWithoutFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	sb.CreateNestedSkill("web/gone", map[string]string{"SKILL.md": "# other\n"})
	store := install.NewMetadataStore()
	store.Set("gone", &install.MetadataEntry{Source: "/nonexistent/gone"})
	store.Set("web/gone", &install.MetadataEntry{Source: "/nonexistent/web", Group: "web"})
	store.AuditAccepted = map[string][]string{"gone": {"accepted"}}
	if err := store.Save(sb.SourcePath); err != nil {
		t.Fatal(err)
	}

	dry := sb.RunCLI("uninstall", "gone", "-g", "--dry-run")
	dry.AssertSuccess(t)
	dry.AssertOutputContains(t, "would remove record")
	removed := sb.RunCLI("uninstall", "gone", "-g", "--force")
	removed.AssertSuccess(t)
	removed.AssertOutputContains(t, "Removed record gone (nothing moved)")

	loaded, err := install.LoadMetadata(sb.SourcePath)
	if err != nil || loaded.Has("gone") || !loaded.Has("web/gone") || len(loaded.AuditAccepted) != 0 {
		t.Fatalf("records after uninstall: %+v, %v", loaded, err)
	}
	if !sb.FileExists(filepath.Join(sb.SourcePath, "web", "gone", "SKILL.md")) {
		t.Error("removed another skill of the same name")
	}
}

// Naming a record without a folder must not fall through to something else
// that the same name could mean.
func TestUninstall_RecordWithoutFolderResolution(t *testing.T) {
	record := func(source string) *install.MetadataEntry { return &install.MetadataEntry{Source: source} }
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, sb *testutil.Sandbox, store *install.MetadataStore)
		args  []string
		want  string   // part of the output
		kept  []string // records that stay
	}{
		{
			name: "tracked_declaration",
			setup: func(t *testing.T, sb *testutil.Sandbox, store *install.MetadataStore) {
				store.Set("gone", record("/nonexistent/gone"))
				store.Set("_gone", &install.MetadataEntry{Source: "file:///nonexistent/gone.git", Tracked: true})
			},
			args: []string{"gone"}, want: "Removed record gone ", kept: []string{"_gone"},
		},
		{
			name: "tracked_checkout",
			setup: func(t *testing.T, sb *testutil.Sandbox, store *install.MetadataStore) {
				store.Set("gone", record("/nonexistent/gone"))
				store.Set("_gone", &install.MetadataEntry{Source: "file:///nonexistent/gone.git", Tracked: true})
				repo := sb.CreateSkill("_gone", map[string]string{"SKILL.md": "# repo\n"})
				testutil.RunGit(t, repo, "init")
			},
			args: []string{"gone"}, want: "Removed record gone ", kept: []string{"_gone"},
		},
		{
			name: "copy_moved_by_hand",
			setup: func(t *testing.T, sb *testutil.Sandbox, store *install.MetadataStore) {
				movedSkillRecord(t, sb, store, "web/gone")
			},
			args: []string{"gone", "--dry-run"}, want: "would move to trash", kept: []string{"gone"},
		},
		{
			name: "copy_moved_by_hand_beside_repo",
			setup: func(t *testing.T, sb *testutil.Sandbox, store *install.MetadataStore) {
				movedSkillRecord(t, sb, store, "web/gone")
				testutil.RunGit(t, sb.CreateSkill("_gone", map[string]string{"SKILL.md": "# repo\n"}), "init")
			},
			args: []string{"gone", "--dry-run"}, want: "web/gone", kept: []string{"gone"},
		},
		{
			name: "same_files_inside_repo",
			setup: func(t *testing.T, sb *testutil.Sandbox, store *install.MetadataStore) {
				movedSkillRecord(t, sb, store, "_team/gone")
				testutil.RunGit(t, filepath.Join(sb.SourcePath, "_team"), "init")
			},
			args: []string{"gone"}, want: "Removed record gone ",
		},
		{
			name: "copy_moved_by_hand_beside_another_skill",
			setup: func(t *testing.T, sb *testutil.Sandbox, store *install.MetadataStore) {
				movedSkillRecord(t, sb, store, "web/gone")
				sb.CreateNestedSkill("api/gone", map[string]string{"SKILL.md": "# other\n"})
			},
			args: []string{"gone", "--dry-run"}, want: "web/gone", kept: []string{"gone"},
		},
		{
			name: "two_copies",
			setup: func(t *testing.T, sb *testutil.Sandbox, store *install.MetadataStore) {
				movedSkillRecord(t, sb, store, "web/gone", "api/gone")
			},
			args: []string{"gone"}, want: "matches multiple skills", kept: []string{"gone"},
		},
		{
			name: "ambiguous_repo_shorthand",
			setup: func(t *testing.T, sb *testutil.Sandbox, store *install.MetadataStore) {
				store.Set("gone", record("/nonexistent/gone"))
				for _, group := range []string{"a", "b"} {
					store.Set(group+"/_gone", &install.MetadataEntry{Source: "file:///nonexistent/gone.git", Tracked: true, Group: group})
				}
			},
			args: []string{"gone"}, want: "Removed record gone ", kept: []string{"a/_gone", "b/_gone"},
		},
		{
			name: "unavailable_source_link",
			setup: func(t *testing.T, sb *testutil.Sandbox, store *install.MetadataStore) {
				if err := os.Symlink(filepath.Join(sb.Root, "unmounted"), filepath.Join(sb.SourcePath, "ext")); err != nil {
					t.Skip(err)
				}
				store.Set("ext/gone", record("/nonexistent/gone"))
			},
			args: []string{"ext/gone"}, want: "not found", kept: []string{"ext/gone"},
		},
		{
			name: "unavailable_nested_link",
			setup: func(t *testing.T, sb *testutil.Sandbox, store *install.MetadataStore) {
				if err := os.MkdirAll(filepath.Join(sb.SourcePath, "web"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(sb.Root, "unmounted"), filepath.Join(sb.SourcePath, "web", "ext")); err != nil {
					t.Skip(err)
				}
				store.Set("web/ext/deep/gone", record("/nonexistent/gone"))
			},
			args: []string{"web/ext/deep/gone"}, want: "not found", kept: []string{"web/ext/deep/gone"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			store := install.NewMetadataStore()
			tc.setup(t, sb, store)
			if err := store.Save(sb.SourcePath); err != nil {
				t.Fatal(err)
			}
			sb.RunCLI(append([]string{"uninstall", "-g", "--force"}, tc.args...)...).AssertAnyOutputContains(t, tc.want)
			if got := install.LoadMetadataOrNew(sb.SourcePath).List(); !slices.Equal(got, tc.kept) {
				t.Errorf("records = %v, want %v", got, tc.kept)
			}
		})
	}
}

// movedSkillRecord records the skill gone, whose folder now is at each of to.
func movedSkillRecord(t *testing.T, sb *testutil.Sandbox, store *install.MetadataStore, to ...string) {
	t.Helper()
	for _, rel := range to {
		hashes, err := install.ComputeFileHashes(sb.CreateNestedSkill(rel, map[string]string{"SKILL.md": "# gone\n"}), nil)
		if err != nil {
			t.Fatal(err)
		}
		store.Set("gone", &install.MetadataEntry{Source: "/nonexistent/gone", FileHashes: hashes})
	}
}

// Uninstalling a skill that has no folder must not take those below its path.
func TestUninstall_RecordLeavesSkillsBelow(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	store := install.NewMetadataStore()
	store.Set("web", &install.MetadataEntry{Source: "/nonexistent/web"})
	store.Set("web/kid", &install.MetadataEntry{Source: "/nonexistent/kid", Group: "web"})
	store.AuditAccepted = map[string][]string{"web": {"x"}, "web/kid": {"y"}}
	if err := store.Save(sb.SourcePath); err != nil {
		t.Fatal(err)
	}

	sb.RunCLI("uninstall", "web", "-g", "--force").AssertSuccess(t)

	got := install.LoadMetadataOrNew(sb.SourcePath)
	if !slices.Equal(got.List(), []string{"web/kid"}) || len(got.AuditAccepted) != 1 {
		t.Errorf("records = %v, accepted = %v; want only web/kid", got.List(), got.AuditAccepted)
	}
}

// A project skill that cannot be installed here, or was not yet, can still be
// taken out of the config.
func TestUninstallProject_SkillWithoutFolder(t *testing.T) {
	const declared = "targets: [claude]\nskills:\n" +
		"  - name: web\n    source: https://example.com/web\n" +
		"  - name: kid\n    group: web\n    source: https://example.com/kid\n" +
		"  - name: _team\n    source: https://example.com/team.git\n    tracked: true\n"
	for _, tc := range []struct {
		name, arg, full string
		recorded        bool
	}{
		{"plain_never_installed", "web", "web", false},
		{"plain_recorded", "web", "web", true},
		{"nested", "web/kid", "web/kid", false},
		{"tracked_never_installed", "team", "_team", false},
		{"tracked_recorded", "_team", "_team", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("claude")
			configFile := filepath.Join(root, ".skillshare", "config.yaml")
			sb.WriteFile(configFile, declared)
			source := filepath.Join(root, ".skillshare", "skills")
			if err := install.UpdateGitIgnoreBatch(filepath.Dir(source), []string{"skills/" + tc.full}); err != nil {
				t.Fatal(err)
			}
			if tc.recorded {
				store := install.NewMetadataStore()
				store.Set(tc.full, &install.MetadataEntry{Source: "https://example.com/" + tc.full, Tracked: tc.full == "_team"})
				if err := store.Save(source); err != nil {
					t.Fatal(err)
				}
			}

			pins := map[string]install.LockEntry{}
			for _, name := range []string{"web", "web/kid", "_team"} {
				pins[name] = install.LockEntry{Source: "https://example.com/" + name, Commit: strings.Repeat("a", 40)}
			}
			if err := (&install.Lock{Skills: pins}).Save(filepath.Dir(source)); err != nil {
				t.Fatal(err)
			}

			dry := sb.RunCLIInDir(root, "uninstall", tc.arg, "-p", "--dry-run")
			dry.AssertSuccess(t)
			dry.AssertOutputContains(t, "would remove from the project config")
			if got := sb.ReadFile(configFile); got != declared {
				t.Fatalf("dry run changed the config:\n%s", got)
			}
			sb.RunCLIInDir(root, "uninstall", tc.arg, "-p", "--force").AssertSuccess(t)

			got := sb.ReadFile(configFile)
			for _, name := range []string{"web", "kid", "_team"} {
				if has := strings.Contains(got, "name: "+name+"\n"); has == (name == filepath.Base(tc.full)) {
					t.Errorf("config lists %s = %v:\n%s", name, has, got)
				}
			}
			if names := install.LoadMetadataOrNew(source).List(); len(names) != 0 {
				t.Errorf("records = %v, want none", names)
			}
			lock, err := install.LoadLock(filepath.Dir(source))
			if _, pinned := lock.Skills[tc.full]; err != nil || pinned || len(lock.Skills) != 2 {
				t.Errorf("pins = %v, %v; want all but %s", lock.Skills, err, tc.full)
			}
			if ignored := sb.ReadFile(filepath.Join(root, ".skillshare", ".gitignore")); strings.Contains(ignored, "skills/"+tc.full+"/") {
				t.Errorf("still ignored:\n%s", ignored)
			}
		})
	}
}

// A fresh clone has no skills folder at all.
func TestUninstallProject_FreshCloneWithoutSkillsFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	configFile := filepath.Join(root, ".skillshare", "config.yaml")
	sb.WriteFile(configFile, "targets: [claude]\nskills:\n  - name: web\n    source: https://example.com/web\n")
	if err := os.RemoveAll(filepath.Join(root, ".skillshare", "skills")); err != nil {
		t.Fatal(err)
	}

	sb.RunCLIInDir(root, "uninstall", "web", "-p", "--force").AssertSuccess(t)

	if got := sb.ReadFile(configFile); strings.Contains(got, "web") {
		t.Errorf("config still lists web:\n%s", got)
	}
}

// A skills folder on a drive that is not mounted may still hold the skills.
func TestUninstallProject_UnavailableSkillsFolderKeepsConfig(t *testing.T) {
	const declared = "targets: [claude]\nskills:\n  - name: web\n    source: https://example.com/web\n" +
		"  - name: _team\n    source: https://example.com/team.git\n    tracked: true\n"
	for _, name := range []string{"web", "_team"} {
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("claude")
			configFile := filepath.Join(root, ".skillshare", "config.yaml")
			sb.WriteFile(configFile, declared)
			source := filepath.Join(root, ".skillshare", "skills")
			if err := os.RemoveAll(source); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(sb.Root, "unmounted"), source); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}

			sb.RunCLIInDir(root, "uninstall", name, "-p", "--dry-run").AssertFailure(t)
			sb.RunCLIInDir(root, "uninstall", name, "-p", "--force").AssertFailure(t)

			if got := sb.ReadFile(configFile); got != declared {
				t.Errorf("config changed:\n%s", got)
			}
		})
	}
}

// Naming a folder must leave no record of a repo the same name could mean.
func TestUninstallProject_FolderBesideDeclaredRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	sb.WriteFile(filepath.Join(root, ".skillshare", "config.yaml"), "targets: [claude]\nskills:\n  - name: _team\n    source: https://example.com/team.git\n    tracked: true\n")
	folder := sb.CreateProjectSkill(root, "team", map[string]string{"SKILL.md": "# team\n"})

	sb.RunCLIInDir(root, "uninstall", "team", "-p", "--force").AssertSuccess(t)

	names := install.LoadMetadataOrNew(filepath.Join(root, ".skillshare", "skills")).List()
	if sb.FileExists(folder) || len(names) != 0 {
		t.Errorf("folder still there = %v, records = %v; want neither", sb.FileExists(folder), names)
	}
	if got := sb.ReadFile(filepath.Join(root, ".skillshare", "config.yaml")); !strings.Contains(got, "_team") {
		t.Errorf("config lost _team:\n%s", got)
	}
}

// A folder at the path of a declared repo goes to trash with its entry.
func TestUninstallProject_FolderAtRepoPath(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	folder := sb.CreateProjectSkill(root, "_team", map[string]string{"SKILL.md": "# not a checkout\n"})
	store := install.NewMetadataStore()
	store.Set("_team", &install.MetadataEntry{Source: "https://example.com/team.git", Tracked: true})
	if err := store.Save(filepath.Join(root, ".skillshare", "skills")); err != nil {
		t.Fatal(err)
	}

	sb.RunCLIInDir(root, "uninstall", "_team", "-p", "--force").AssertSuccess(t)

	if sb.FileExists(folder) {
		t.Error("the folder is still there")
	}
}

// Uninstalling a skill that was moved by hand must not leave the record or
// config entry that would install it again.
func TestUninstall_MovedSkillStaysUninstalled(t *testing.T) {
	for _, mode := range []string{"-g", "-p"} {
		for _, name := range []string{"foo", "web/foo", "web"} {
			t.Run(mode+"_"+strings.ReplaceAll(name, "/", "_"), func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
				root, source := sb.Root, sb.SourcePath
				if mode == "-p" {
					root = sb.SetupProjectDir("claude")
					source = filepath.Join(root, ".skillshare", "skills")
				}
				vendor := filepath.Join(sb.Root, "vendor", "foo")
				sb.WriteFile(filepath.Join(vendor, "SKILL.md"), "---\nname: foo\n---\n# Skill\n")
				sb.RunCLIInDir(root, "install", vendor, mode).AssertSuccess(t)
				if err := os.MkdirAll(filepath.Join(source, "web"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(filepath.Join(source, "foo"), filepath.Join(source, "web", "foo")); err != nil {
					t.Fatal(err)
				}

				sb.RunCLIInDir(root, "uninstall", name, mode, "--force").AssertSuccess(t)
				sb.RunCLIInDir(root, "install", mode)

				if sb.FileExists(filepath.Join(source, "foo")) || sb.FileExists(filepath.Join(source, "web", "foo")) {
					t.Error("the uninstalled skill was installed again")
				}
			})
		}
	}
}
