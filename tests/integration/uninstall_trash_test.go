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

func TestUninstall_MovesToTrash(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("trash-me", map[string]string{"SKILL.md": "# Trash Me"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "trash-me", "--force")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "→ trash, kept 7 days")

	// Source should be gone
	if sb.FileExists(filepath.Join(sb.SourcePath, "trash-me")) {
		t.Error("skill should be removed from source")
	}

	// Trash directory should contain the skill
	trashDir := filepath.Join(sb.Home, ".local", "share", "skillshare", "trash")
	entries, err := os.ReadDir(trashDir)
	if err != nil {
		t.Fatalf("trash directory should exist: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 trash entry, got %d", len(entries))
	}

	// Trashed skill should contain SKILL.md
	trashedSkill := filepath.Join(trashDir, entries[0].Name(), "SKILL.md")
	if _, err := os.Stat(trashedSkill); err != nil {
		t.Error("trashed skill should contain SKILL.md")
	}
}

func TestUninstall_NestedSkillByShortNameMovesToTrash(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateNestedSkill("coding/_skill", map[string]string{"SKILL.md": "# Nested Skill"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "_skill", "--force")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "→ trash, kept 7 days")

	if sb.FileExists(filepath.Join(sb.SourcePath, "coding", "_skill")) {
		t.Error("nested skill should be removed from source")
	}

	trashGroup := filepath.Join(sb.Home, ".local", "share", "skillshare", "trash", "coding")
	entries, err := os.ReadDir(trashGroup)
	if err != nil {
		t.Fatalf("nested trash directory should exist: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 nested trash entry, got %d", len(entries))
	}

	trashedSkill := filepath.Join(trashGroup, entries[0].Name(), "SKILL.md")
	if _, err := os.Stat(trashedSkill); err != nil {
		t.Errorf("trashed nested skill should contain SKILL.md: %v", err)
	}
}

// Issue 1464: the undo command that uninstall printed failed, because the same
// uninstall had already expired the new entry by the date in its group's name.
func TestUninstall_DatedGroupCanBeRestored(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	const name = "release_2020-10-15_08-30-00/notes"
	dir := sb.CreateNestedSkill(name, map[string]string{"SKILL.md": "# Notes", "new.md": "my work"})

	sb.RunCLI("uninstall", name, "--force").AssertSuccess(t)
	sb.RunCLI("trash", "restore", name).AssertSuccess(t)
	if !sb.FileExists(filepath.Join(dir, "new.md")) {
		t.Error("restore did not bring the file back")
	}
}

func TestUninstall_WithMeta_PrintsReinstallHint(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("remote-skill", map[string]string{
		"SKILL.md": "# Remote Skill",
	})
	// Write metadata to centralized store
	metaStore := `{"version":1,"entries":{"remote-skill":{"source":"github.com/user/skills/remote-skill","type":"github","installed_at":"2026-01-15T10:30:00Z"}}}`
	os.WriteFile(filepath.Join(sb.SourcePath, install.MetadataFileName), []byte(metaStore), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "remote-skill", "--force")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "skillshare install github.com/user/skills/remote-skill  reinstall it later")
}

func TestUninstall_ReinstallPreservesSelection(t *testing.T) {
	for _, tc := range []struct {
		name, flags string
	}{
		{"custom", "--branch develop --name custom --into tools"},
		{"_custom", "--track --branch develop --name _custom --into tools"},
		{"skills", "--branch develop --name skills --into tools"},
		{"root", "--skill original-extractor --branch develop --name root --into tools"},
		{"collision", "--skill skills --branch develop --name collision --into tools"},
		{"duplicate", "--skill skills --branch develop --name duplicate --into tools"},
		{"shared", "--skill . --branch develop --name shared --into tools"},
		{"nested", "--skill pack --branch develop --name nested --into tools"},
		{"scoped", "--skill original-extractor --branch develop --name scoped --into tools"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			setupGlobalUninstall(sb)
			repo := filepath.Join(sb.Root, "upstream", "skills")
			folder := repo
			source := "file://" + filepath.ToSlash(repo)
			if tc.name == "scoped" {
				folder = filepath.Join(repo, "skills")
				sb.WriteFile(filepath.Join(repo, "original-extractor", "SKILL.md"), "# Outside")
				sb.WriteFile(filepath.Join(folder, "my-skills", "SKILL.md"), "# Inside")
			} else if tc.name == "nested" {
				folder = filepath.Join(repo, "pack")
				source += "//pack"
			}
			sb.WriteFile(filepath.Join(folder, "SKILL.md"), "---\nname: Original Extractor\n---\n# Original")
			switch tc.name {
			case "collision":
				sb.WriteFile(filepath.Join(repo, "original-extractor", "SKILL.md"), "# Other")
			case "duplicate":
				sb.WriteFile(filepath.Join(repo, "skill", "SKILL.md"), "---\nname: Original Extractor\n---\n# Other")
			case "shared":
				sb.WriteFile(filepath.Join(folder, "SKILL.md"), "# Original")
				sb.WriteFile(filepath.Join(repo, "other", "skills", "SKILL.md"), "# Other")
			case "root", "nested":
				sb.WriteFile(filepath.Join(folder, "child", "SKILL.md"), "# Child")
			}
			initGitRepo(t, repo)
			testutil.RunGit(t, repo, "branch", "develop")
			initial := tc.flags
			if tc.name == "scoped" {
				initial = "--skill skills --branch develop --name scoped --into tools"
			}
			sb.RunCLI(append([]string{"install", source}, strings.Fields(initial)...)...).AssertSuccess(t)
			if tc.name == "scoped" {
				source += "//skills"
			}
			for _, opt := range []string{"--dry-run", "--force"} {
				if opt == "--force" && strings.HasPrefix(tc.flags, "--skill ") {
					if tc.name == "root" {
						testutil.RunGit(t, repo, "checkout", "develop")
						sb.WriteFile(filepath.Join(folder, "SKILL.md"), "---\nname: renamed\n---\n# Updated")
						testutil.RunGit(t, repo, "commit", "-am", "Rename root skill")
						tc.flags = "--skill renamed --branch develop --name root --into tools"
					}
					sb.RunCLI("update", "tools/"+tc.name).AssertSuccess(t)
				}
				result := sb.RunCLI("uninstall", "tools/"+tc.name, opt)
				result.AssertSuccess(t)
				result.AssertOutputContains(t, " "+tc.flags)
			}
			sb.RunCLI(append([]string{"install", source}, strings.Fields(tc.flags)...)...).AssertSuccess(t)
			if sb.ReadFile(filepath.Join(sb.SourcePath, "tools", tc.name, "SKILL.md")) != sb.ReadFile(filepath.Join(folder, "SKILL.md")) {
				t.Fatal("reinstall did not restore the original skill at its original path")
			}
		})
	}
}

func TestUninstall_LocalSkill_NoReinstallHint(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Local skill without metadata
	sb.CreateSkill("local-skill", map[string]string{"SKILL.md": "# Local"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "local-skill", "--force")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "→ trash, kept 7 days")

	// Should NOT contain reinstall hint
	combined := result.Stdout + result.Stderr
	if strings.Contains(combined, "reinstall it later") {
		t.Error("local skill without meta should not show reinstall hint")
	}
}

func TestUninstall_DryRun_ShowsTrashPreview(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("preview-skill", map[string]string{
		"SKILL.md": "# Preview",
	})
	// Write metadata to centralized store
	metaStore := `{"version":1,"entries":{"preview-skill":{"source":"github.com/org/repo/preview-skill","type":"github","installed_at":"2026-01-15T10:30:00Z"}}}`
	os.WriteFile(filepath.Join(sb.SourcePath, install.MetadataFileName), []byte(metaStore), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("uninstall", "preview-skill", "--dry-run")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "would move to trash")
	result.AssertOutputContains(t, "reinstall with skillshare install github.com/org/repo/preview-skill")

	// Skill should still exist
	if !sb.FileExists(filepath.Join(sb.SourcePath, "preview-skill")) {
		t.Error("dry-run should not move skill to trash")
	}

	// Trash should be empty
	trashDir := filepath.Join(sb.Home, ".local", "share", "skillshare", "trash")
	entries, err := os.ReadDir(trashDir)
	if err == nil && len(entries) > 0 {
		t.Error("trash directory should be empty during dry-run")
	}
}
