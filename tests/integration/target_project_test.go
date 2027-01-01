//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/sync"
	"skillshare/internal/testutil"
)

func TestTargetProject_AddKnownTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(projectRoot, "target", "add", "cursor", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Added target")

	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "cursor") {
		t.Error("config should contain cursor")
	}
}

func TestTargetProject_AddCustomTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	projectCWD := projectRoot
	if runtime.GOOS != "windows" {
		projectCWD = filepath.Join(sb.Root, "project-alias")
		sb.CreateSymlink(projectRoot, projectCWD)
	}

	result := sb.RunCLIInDir(projectCWD, "target", "add", "my-ide", ".my-ide/skills/", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Added target")
	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "my-ide") || !strings.Contains(cfg, ".my-ide/skills") {
		t.Fatalf("custom target was not persisted: %s", cfg)
	}
}

func TestTargetProject_AddDuplicate_Error(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(projectRoot, "target", "add", "claude", "-p")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "already exists")
}

func TestTargetProject_RemoveTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude", "cursor")

	result := sb.RunCLIInDir(projectRoot, "target", "remove", "cursor", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Removed 1 target")

	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if strings.Contains(cfg, "cursor") {
		t.Error("cursor should be removed from config")
	}
}

func TestTargetProject_RemoveAll(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude", "cursor")

	result := sb.RunCLIInDir(projectRoot, "target", "remove", "--all", "-p")
	result.AssertSuccess(t)
}

func TestTargetProject_List(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude", "cursor")

	result := sb.RunCLIInDir(projectRoot, "target", "list", "-p")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "claude")
	result.AssertOutputContains(t, "cursor")
	result.AssertOutputContains(t, "merge")
}

func TestTargetProject_Info(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(projectRoot, "target", "claude", "-p")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "claude")
	result.AssertOutputContains(t, "merge")
}

func TestTargetProject_SetMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(projectRoot, "target", "claude", "--mode", "symlink", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Changed claude mode")

	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "symlink") {
		t.Error("config should contain symlink mode")
	}

	// Verify info shows symlink mode
	info := sb.RunCLIInDir(projectRoot, "target", "claude", "-p")
	info.AssertSuccess(t)
	info.AssertOutputContains(t, "symlink")
}

func TestTargetProject_SetMode_InvalidMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(projectRoot, "target", "claude", "--mode", "invalid", "-p")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "invalid mode")
}

func TestTargetProject_ListShowsMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// Set mode to symlink
	sb.RunCLIInDir(projectRoot, "target", "claude", "--mode", "symlink", "-p")

	result := sb.RunCLIInDir(projectRoot, "target", "list", "-p")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "symlink")
}

func TestTargetProject_SyncSymlinkMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// Create a skill
	sb.CreateProjectSkill(projectRoot, "test-skill", map[string]string{
		"SKILL.md": "---\nname: test-skill\n---\n# Test",
	})

	// Set mode to symlink
	sb.RunCLIInDir(projectRoot, "target", "claude", "--mode", "symlink", "-p")

	// Sync
	result := sb.RunCLIInDir(projectRoot, "sync", "-p")
	result.AssertSuccess(t)

	// Verify the target is a symlink to .skillshare/skills
	targetPath := filepath.Join(projectRoot, ".claude", "skills")
	info, err := os.Lstat(targetPath)
	if err != nil {
		t.Fatalf("target path should exist: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("target should be a symlink in symlink mode")
	}
}

func TestTargetProject_RemoveNotFound_Error(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(projectRoot, "target", "remove", "nonexistent", "-p")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not found")
}

func TestTargetProject_RemoveDryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude", "cursor")

	result := sb.RunCLIInDir(projectRoot, "target", "remove", "cursor", "--dry-run", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Dry run")

	// Config unchanged
	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "cursor") {
		t.Error("dry-run should not remove target from config")
	}
}

func TestTargetProject_RemoveCopyMode_CleansManifest(t *testing.T) {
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

	// Sync to create copies + manifest
	sb.RunCLIInDir(projectRoot, "sync", "-p").AssertSuccess(t)

	targetPath := filepath.Join(projectRoot, ".claude", "skills")
	manifestPath := filepath.Join(targetPath, sync.ManifestFile)
	if !sb.FileExists(manifestPath) {
		t.Fatal("manifest should exist after copy sync")
	}

	// Remove target
	result := sb.RunCLIInDir(projectRoot, "target", "remove", "claude", "-p")
	result.AssertSuccess(t)

	// Manifest should be cleaned up
	if sb.FileExists(manifestPath) {
		t.Error("manifest should be removed after target remove")
	}
}

func TestTargetProject_AddUnderPrefixedNamingUsesCopyMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	cfgPath := filepath.Join(projectRoot, ".skillshare", "config.yaml")
	sb.WriteFile(cfgPath, "target_naming: prefixed\n"+sb.ReadFile(cfgPath))

	sb.RunCLIInDir(projectRoot, "target", "add", "cursor", "-p").AssertSuccess(t)
	// A project target defaults to merge, which prefixed naming cannot sync.
	sb.RunCLIInDir(projectRoot, "sync", "-p").AssertOutputNotContains(t, "cursor    invalid config")
}

func TestTargetProject_RemoveWarnsWhenAnotherToolReadsTheCopies(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// goose also reads the project's .claude/skills, where removing claude copies the skills back.
	projectRoot := sb.SetupProjectDir("claude", "goose")
	sb.CreateProjectSkill(projectRoot, "alpha", map[string]string{"SKILL.md": "---\nname: alpha\n---\n# Alpha"})
	sb.RunCLIInDir(projectRoot, "sync", "-p").AssertSuccess(t)

	result := sb.RunCLIInDir(projectRoot, "target", "remove", "claude", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "goose also reads .claude/skills, where the skills left behind no longer follow your source")
}

func TestTargetProject_RemoveCopyModeWarnsWhenAnotherToolReadsTheCopies(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Copy mode leaves its copies in place, where goose still reads them.
	projectRoot := sb.SetupProjectDir()
	sb.WriteProjectConfig(projectRoot, "targets:\n  - name: claude\n    skills:\n      mode: copy\n  - goose\n")
	sb.CreateProjectSkill(projectRoot, "alpha", map[string]string{"SKILL.md": "---\nname: alpha\n---\n# Alpha"})
	sb.RunCLIInDir(projectRoot, "sync", "-p").AssertSuccess(t)

	result := sb.RunCLIInDir(projectRoot, "target", "remove", "claude", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "goose also reads .claude/skills")
}

func TestTargetProject_RemoveDryRunPreviewsTheCopiesWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude", "goose")
	sb.CreateProjectSkill(projectRoot, "alpha", map[string]string{"SKILL.md": "---\nname: alpha\n---\n# Alpha"})
	sb.RunCLIInDir(projectRoot, "sync", "-p").AssertSuccess(t)

	result := sb.RunCLIInDir(projectRoot, "target", "remove", "claude", "-p", "--dry-run")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "goose also reads .claude/skills")
}

func TestTargetProject_RemoveAllOmitsRemovedReader(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	root := sb.SetupProjectDir("claude", "cursor")
	sb.CreateProjectSkill(root, "alpha", map[string]string{"SKILL.md": "# Alpha"})
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)

	result := sb.RunCLIInDir(root, "target", "remove", "--all", "-p")
	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "also reads")
}

func TestTargetProject_RemoveAllWarnsAboutFailedReader(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	root := sb.SetupProjectDir("claude", "cursor")
	sb.CreateProjectSkill(root, "alpha", map[string]string{"SKILL.md": "# Alpha"})
	beta := sb.CreateProjectSkill(root, "beta", map[string]string{"SKILL.md": "# Beta"})
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)

	// Only cursor still links to the skill that cannot be copied.
	if err := os.Remove(filepath.Join(root, ".claude", "skills", "beta")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "missing"), filepath.Join(beta, "broken")); err != nil {
		t.Fatal(err)
	}
	result := sb.RunCLIInDir(root, "target", "remove", "--all", "-p")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "broken")
	result.AssertAnyOutputContains(t, "cursor also reads .claude/skills")
}

func TestTargetProject_RemoveSharedSkills(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("cursor", "codex")
			sb.WriteProjectConfig(root, `targets:
  - name: cursor
    mode: `+mode+`
  - name: codex
    mode: `+mode+`
`)
			sb.CreateProjectSkill(root, "notes", map[string]string{"SKILL.md": "# Notes"})
			sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)

			preview := sb.RunCLIInDir(root, "target", "remove", "cursor", "-p", "--dry-run")
			preview.AssertSuccess(t)
			preview.AssertAnyOutputContains(t, "skills kept, codex uses the same folder")
			removed := sb.RunCLIInDir(root, "target", "remove", "cursor", "-p")
			removed.AssertSuccess(t)
			removed.AssertAnyOutputContains(t, "skills kept, codex uses the same folder")

			cfg := sb.ReadFile(filepath.Join(root, ".skillshare", "config.yaml"))
			if strings.Contains(cfg, "cursor") || !strings.Contains(cfg, "codex") {
				t.Fatal("expected only codex to remain in project config")
			}
			skills := filepath.Join(root, ".agents", "skills")
			notes := filepath.Join(skills, "notes")
			if mode == "merge" {
				if !sb.IsSymlink(notes) {
					t.Fatal("removing cursor should preserve the shared notes link")
				}
			} else if !sb.FileExists(filepath.Join(skills, sync.ManifestFile)) {
				t.Fatal("removing cursor should preserve the shared copy manifest")
			}
			if got := sb.ReadFile(filepath.Join(notes, "SKILL.md")); got != "# Notes" {
				t.Fatalf("shared skill after removal got %q", got)
			}

			sb.WriteFile(filepath.Join(root, ".skillshare", "skills", "notes", "SKILL.md"), "# Revised notes")
			sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)
			if got := sb.ReadFile(filepath.Join(notes, "SKILL.md")); got != "# Revised notes" {
				t.Fatalf("remaining target got %q", got)
			}

			sb.RunCLIInDir(root, "target", "remove", "codex", "-p").AssertSuccess(t)
			if sb.IsSymlink(notes) || sb.FileExists(filepath.Join(skills, sync.ManifestFile)) {
				t.Fatal("removing the last target should detach the folder")
			}
		})
	}
}

func TestTargetProject_RemoveDetachesAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	source := filepath.Join(root, ".skillshare", "agents", "reviewer.md")
	link := filepath.Join(root, ".claude", "agents", "reviewer.md")
	const original = "---\nname: reviewer\ndescription: Review notes\n---\nOriginal\n"
	// Project sync writes relative links to the physical source.
	if err := os.Symlink(t.TempDir(), filepath.Dir(source)); err != nil {
		t.Fatal(err)
	}
	sb.WriteFile(source, original)
	sb.RunCLIInDir(root, "sync", "agents", "-p").AssertSuccess(t)
	preview := sb.RunCLIInDir(root, "target", "remove", "claude", "-p", "--dry-run")
	preview.AssertSuccess(t)
	preview.AssertOutputContains(t, "would detach agents")
	if !sb.IsSymlink(link) {
		t.Fatal("expected agent link after preview")
	}
	sb.RunCLIInDir(root, "target", "remove", "claude", "-p").AssertSuccess(t)
	sb.WriteFile(source, original+"revision\n")
	if sb.IsSymlink(link) || sb.ReadFile(link) != original {
		t.Fatal("removed target still follows agent source")
	}
}

func TestTargetProject_RemoveFailedSaveKeepsAgentLinks(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	sb.WriteFile(filepath.Join(root, ".skillshare", "agents", "reviewer.md"), "---\nname: reviewer\ndescription: Review notes\n---\n")
	sb.RunCLIInDir(root, "sync", "agents", "-p").AssertSuccess(t)
	link := filepath.Join(root, ".claude", "agents", "reviewer.md")
	want := sb.SymlinkTarget(link)
	// A project config that leads out of the project is read, never written.
	config := filepath.Join(root, ".skillshare", "config.yaml")
	outside := filepath.Join(t.TempDir(), "config.yaml")
	sb.WriteFile(outside, sb.ReadFile(config))
	if err := os.Remove(config); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, config); err != nil {
		t.Fatal(err)
	}

	sb.RunCLIInDir(root, "target", "remove", "claude", "-p").AssertFailure(t)

	if !sb.IsSymlink(link) || sb.SymlinkTarget(link) != want {
		t.Fatal("failed save left the agent detached")
	}
}

func TestTargetProject_RemoveAgentFailure(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude", "codex")
	sb.CreateProjectSkill(root, "alpha", map[string]string{"SKILL.md": "---\nname: alpha\n---\n# Alpha"})
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)
	brokenAgentFolder(t, filepath.Join(root, ".skillshare", "agents"), filepath.Join(root, ".claude", "agents"))
	sb.RunCLIInDir(root, "target", "remove", "--all", "-p").AssertFailure(t)
	if !sb.IsSymlink(filepath.Join(root, ".claude", "skills", "alpha")) {
		t.Error("failed removal detached Claude skills")
	}
	cfg := sb.ReadFile(filepath.Join(root, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "claude") || strings.Contains(cfg, "codex") {
		t.Errorf("expected only Claude to remain configured, got %s", cfg)
	}
}
