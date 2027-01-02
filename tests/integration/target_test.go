//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestTargetAdd_ValidName_AddsTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	targetPath := filepath.Join(sb.Home, ".myapp", "skills")
	os.MkdirAll(targetPath, 0755)

	result := sb.RunCLIWithInput("y\n", "target", "add", "myapp", targetPath)

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Added target")
	result.AssertOutputContains(t, "skillshare sync")

	// Verify config was updated
	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "myapp") {
		t.Error("target should be added to config")
	}
}

func TestTargetAdd_NoninteractiveConfirmation(t *testing.T) {
	for _, scope := range []string{"-g", "-p"} {
		t.Run(scope, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			project := sb.SetupProjectDir("claude")
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			cfg := sb.ConfigPath
			if scope == "-p" {
				cfg = filepath.Join(project, ".skillshare", "config.yaml")
			}
			path := filepath.Join(sb.Home, "prompts")
			if err := os.Mkdir(path, 0755); err != nil {
				t.Fatal(err)
			}
			args := []string{"target", "add", "myapp", path, scope}
			before := sb.ReadFile(cfg)
			for _, answer := range []string{"", "n\n"} {
				result := sb.RunCLIInDirWithInput(project, answer, args...)
				result.AssertFailure(t)
				result.AssertAnyOutputContains(t, "path was not confirmed")
				if sb.ReadFile(cfg) != before {
					t.Fatal("declined confirmation changed the config")
				}
			}
			sb.RunCLIInDirWithInput(project, "y\n", args...).AssertSuccess(t)
			if !strings.Contains(sb.ReadFile(cfg), "myapp") {
				t.Fatal("confirmed target was not added")
			}
		})
	}
}

func TestTargetAdd_InvalidName_ReturnsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	targetPath := filepath.Join(sb.Home, ".test", "skills")

	// "add" is a reserved word
	result := sb.RunCLI("target", "add", "add", targetPath)

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "invalid")
}

func TestTargetAdd_AlreadyExists_ReturnsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLI("target", "add", "claude", targetPath)

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "already exists")
}

func TestTargetAdd_PathNotExists_ReturnsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Path that doesn't exist
	nonExistentPath := filepath.Join(sb.Home, ".nonexistent", "skills")

	result := sb.RunCLI("target", "add", "myapp", nonExistentPath)

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "does not exist")
}

func TestTargetRemove_DryRun_DoesNotRemove(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")
	localSkillPath := filepath.Join(targetPath, "local-skill")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Local"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLI("target", "remove", "claude", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Dry run")

	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "claude") {
		t.Error("dry-run should not remove target from config")
	}

	if !sb.FileExists(filepath.Join(localSkillPath, "SKILL.md")) {
		t.Error("dry-run should not unlink target contents")
	}
}

func TestTargetRemove_RejectsNameWithAll(t *testing.T) {
	for _, scope := range []string{"-g", "-p"} {
		t.Run(scope, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			project := sb.SetupProjectDir("claude", "cursor")
			cfg := filepath.Join(project, ".skillshare", "config.yaml")
			if scope == "-g" {
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + sb.CreateTarget("claude") +
					"\n  cursor:\n    path: " + sb.CreateTarget("cursor") + "\n    mode: copy\n")
				cfg = sb.ConfigPath
			}
			before := sb.ReadFile(cfg)
			for _, args := range [][]string{
				{"remove", "claude", "--all"},
				{"remove", "--all", "claud", "--dry-run"},
				{"rm", "-a", "cursor", "--force"},
				{"remove", "", "--all"},
			} {
				result := sb.RunCLIInDir(project, append([]string{"target", scope}, args...)...)
				result.AssertFailure(t)
				result.AssertAnyOutputContains(t, "--all cannot be used with a target name")
				if sb.ReadFile(cfg) != before {
					t.Fatalf("target %v changed the config", args)
				}
			}
		})
	}
}

func TestTargetRemove_All_RemovesAllTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")
	codexPath := sb.CreateTarget("codex")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  codex:
    path: ` + codexPath + `
`)

	result := sb.RunCLI("target", "remove", "--all")

	result.AssertSuccess(t)

	// Verify config has no targets
	configContent := sb.ReadFile(sb.ConfigPath)
	if strings.Contains(configContent, "claude") || strings.Contains(configContent, "codex") {
		t.Error("all targets should be removed")
	}
}

func TestTargetRemove_MergeMode_RemovesSymlinks(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{"SKILL.md": "# Skill 1"})
	sb.CreateSkill("skill2", map[string]string{"SKILL.md": "# Skill 2"})
	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	// Sync to create symlinks
	syncResult := sb.RunCLI("sync")
	syncResult.AssertSuccess(t)

	// Verify symlinks exist
	for _, name := range []string{"skill1", "skill2"} {
		link := filepath.Join(targetPath, name)
		info, err := os.Lstat(link)
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("expected symlink for %s after sync", name)
		}
	}

	// Remove target
	result := sb.RunCLI("target", "remove", "claude")
	result.AssertSuccess(t)

	// Verify symlinks are gone (replaced with real copies or removed)
	for _, name := range []string{"skill1", "skill2"} {
		link := filepath.Join(targetPath, name)
		info, err := os.Lstat(link)
		if err != nil {
			continue // removed entirely is also OK
		}
		if info.Mode()&os.ModeSymlink != 0 {
			t.Errorf("symlink for %s should be removed after target remove", name)
		}
	}

	// Verify config updated
	configContent := sb.ReadFile(sb.ConfigPath)
	if strings.Contains(configContent, "claude") {
		t.Error("target should be removed from config")
	}
}

// Codex and universal share ~/.agents/skills. Removing one must leave the links
// the other still syncs there, not turn them into copies it no longer manages.
func TestTargetRemove_SharedPath_KeepsOtherTargetsSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{"SKILL.md": "# Skill 1"})
	shared := sb.CreateTarget("agents")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  universal:
    path: ` + shared + `
  codex:
    path: ` + shared + `
`)
	sb.RunCLI("sync").AssertSuccess(t)

	preview := sb.RunCLI("target", "remove", "codex", "--dry-run")
	preview.AssertSuccess(t)
	preview.AssertOutputContains(t, "universal uses the same folder")

	sb.RunCLI("target", "remove", "codex").AssertSuccess(t)

	info, err := os.Lstat(filepath.Join(shared, "skill1"))
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("universal's link was not kept: %v", err)
	}
}

func TestTargetRemove_MergeMode_PreservesLocalSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("managed", map[string]string{"SKILL.md": "# Managed"})
	targetPath := sb.CreateTarget("claude")

	// Add a local (non-symlink) skill in the target
	localSkillPath := filepath.Join(targetPath, "local-skill")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Local"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	// Sync to create managed symlink
	syncResult := sb.RunCLI("sync")
	syncResult.AssertSuccess(t)

	// Remove target
	result := sb.RunCLI("target", "remove", "claude")
	result.AssertSuccess(t)

	// Local skill should still exist
	if !sb.FileExists(filepath.Join(localSkillPath, "SKILL.md")) {
		t.Error("local (non-symlink) skill should be preserved after target remove")
	}
}

func TestTargetRemove_NotFound_ReturnsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("target", "remove", "nonexistent")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not found")
}

func TestTargetList_ShowsAllTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")
	codexPath := sb.CreateTarget("codex")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  codex:
    path: ` + codexPath + `
`)

	result := sb.RunCLI("target", "list")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "claude")
	result.AssertOutputContains(t, "codex")
}

func TestTargetInfo_ShowsDetails(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLI("target", "claude")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "claude")
	result.AssertOutputContains(t, "Path      ")
	result.AssertOutputContains(t, "Mode      ")
}

func TestTargetInfo_CopyMode_ShowsManagedCount(t *testing.T) {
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

	sb.RunCLI("sync").AssertSuccess(t)

	result := sb.RunCLI("target", "claude")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "copy")
	result.AssertOutputContains(t, "2 managed")
}

func TestTargetInfo_CopyMode_ManagedCountMatchesDisk(t *testing.T) {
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

	sb.RunCLI("sync").AssertSuccess(t)

	// Delete one managed skill from disk
	os.RemoveAll(filepath.Join(targetPath, "skill-b"))

	// managed count should reflect actual disk state (1, not 2)
	result := sb.RunCLI("target", "claude")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "1 managed")
	result.AssertOutputNotContains(t, "2 managed")
}

func TestTargetInfo_CopyMode_ManagedCountIgnoresNonDirectory(t *testing.T) {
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

	sb.RunCLI("sync").AssertSuccess(t)

	// Replace one managed skill directory with a regular file
	os.RemoveAll(filepath.Join(targetPath, "skill-b"))
	os.WriteFile(filepath.Join(targetPath, "skill-b"), []byte("not-a-dir"), 0644)

	result := sb.RunCLI("target", "claude")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "1 managed")
	result.AssertOutputNotContains(t, "2 managed")
}

func TestTargetMode_SetsMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLI("target", "claude", "--mode", "symlink")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Changed")
	result.AssertOutputContains(t, "symlink")

	// Verify config was updated
	configContent := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(configContent, "symlink") {
		t.Error("mode should be updated in config")
	}
}

func TestTargetMode_InvalidMode_ReturnsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLI("target", "claude", "--mode", "invalid")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "invalid mode")
}

func TestTargetList_NoTUI_FallsBackToPlainText(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
`)

	result := sb.RunCLI("target", "list", "--no-tui")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "claude")
	result.AssertOutputContains(t, "merge · flat")
	result.AssertOutputContains(t, "merge")
}

func TestTarget_NoSubcommand_ShowsUsage(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("target")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "usage")
}

// A second account of an Agent: the target names the Agent and its other config directory,
// and skills land where that Agent looks for them there.
func TestTargetAdd_AgentConfigDir_SyncsIntoThatDirectory(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)
	sb.CreateSkill("hello", map[string]string{"SKILL.md": "---\nname: hello\n---\n# Hello"})
	dir := filepath.Join(sb.Home, ".claude-work")

	result := sb.RunCLI("target", "add", "claude-work", "--agent", "claude", "--config-dir", dir)
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "~/.claude-work/skills")
	if content := sb.ReadFile(sb.ConfigPath); !strings.Contains(content, "agent: claude") || strings.Contains(content, "path:") {
		t.Fatalf("config:\n%s", content)
	}

	sb.RunCLI("sync").AssertSuccess(t)
	if _, err := os.Stat(filepath.Join(dir, "skills", "hello", "SKILL.md")); err != nil {
		t.Fatalf("skill not synced into the config directory: %v", err)
	}

	sb.RunCLI("target", "add", "claude-other", "--agent", "cursor", "--config-dir", filepath.Join(sb.Home, ".x")).AssertFailure(t)
}

// --cli names a compatible executable for the account's plugin commands, such as omo for Pi.
func TestTargetAdd_AgentConfigDir_CLI(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)
	sb.RunCLI("target", "add", "omo", "--agent", "pi", "--config-dir", filepath.Join(sb.Home, ".omo", "agent"), "--cli", "omo").AssertSuccess(t)
	if content := sb.ReadFile(sb.ConfigPath); !strings.Contains(content, "cli: omo") {
		t.Fatalf("config:\n%s", content)
	}

	sb.RunCLI("target", "add", "omo-rel", "--agent", "pi", "--config-dir", filepath.Join(sb.Home, ".omo-rel"), "--cli", "bin/omo").AssertFailure(t)
}

// --data-dir is what a Muse account reads as $XDG_DATA_HOME/muse, so it gets plugins.
func TestTargetAdd_AgentConfigDir_MuseDataDir(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)
	dataDir := filepath.Join(sb.Home, ".local", "share", "muse-work", "muse")
	sb.RunCLI("target", "add", "muse-work", "--agent", "muse", "--config-dir", filepath.Join(sb.Home, ".muse-work", "muse"), "--data-dir", dataDir).AssertSuccess(t)
	if content := sb.ReadFile(sb.ConfigPath); !strings.Contains(content, "data_dir: "+dataDir) {
		t.Fatalf("config:\n%s", content)
	}

	sb.RunCLI("target", "add", "muse-x", "--agent", "muse", "--config-dir", filepath.Join(sb.Home, ".muse-x", "muse"), "--data-dir", filepath.Join(sb.Home, "data")).AssertFailure(t)
	sb.RunCLI("target", "add", "claude-x", "--agent", "claude", "--config-dir", filepath.Join(sb.Home, ".claude-x"), "--data-dir", filepath.Join(sb.Home, "d", "muse")).AssertFailure(t)
}

func TestTargetRemove_WarnsWhenAnotherToolReadsTheCopies(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// opencode also reads ~/.claude/skills, where removing claude copies the skills back.
	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "---\nname: alpha\n---\n# Alpha"})
	claude := filepath.Join(sb.Home, ".claude", "skills")
	opencode := filepath.Join(sb.Home, ".config", "opencode", "skills")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + claude + "\n  opencode:\n    path: " + opencode + "\n")
	sb.RunCLI("sync").AssertSuccess(t)

	result := sb.RunCLI("target", "remove", "claude")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "opencode also reads ~/.claude/skills, where the skills left behind no longer follow your source")
}

// A tool that could not be removed still reads the copies the others left.
func TestTargetRemove_AllWarnsAboutFailedReader(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "# Alpha"})
	beta := sb.CreateSkill("beta", map[string]string{"SKILL.md": "# Beta"})
	claude := filepath.Join(sb.Home, ".claude", "skills")
	opencode := filepath.Join(sb.Home, ".config", "opencode", "skills")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + claude + "\n  opencode:\n    path: " + opencode + "\n")
	sb.RunCLI("sync").AssertSuccess(t)

	// Only opencode still links to the skill that cannot be copied.
	if err := os.Remove(filepath.Join(claude, "beta")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(sb.Root, "missing"), filepath.Join(beta, "broken")); err != nil {
		t.Fatal(err)
	}
	result := sb.RunCLI("target", "remove", "--all")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "opencode also reads ~/.claude/skills")
}

// A target must stay removable when its folder cannot exist.
func TestTargetRemove_NothingToCopyBack(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	parent := filepath.Join(sb.Home, "tool")
	sb.WriteFile(parent, "")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + filepath.Join(parent, "skills") + "\n")

	preview := sb.RunCLI("target", "remove", "claude", "--dry-run")
	preview.AssertSuccess(t)
	preview.AssertAnyOutputContains(t, "remove from config")
	preview.AssertOutputNotContains(t, "restore contents")
	sb.RunCLI("target", "remove", "claude").AssertSuccess(t)
	if strings.Contains(sb.ReadFile(sb.ConfigPath), "claude") {
		t.Error("claude is still in the config")
	}
}

// A source on a drive that is not connected cannot be copied back, so its links
// are all the target has left: they go only with --force.
func TestTargetRemove_SourceNotAvailable(t *testing.T) {
	for _, tt := range []struct{ mode, scope, left string }{
		{"symlink", "-g", ""}, {"merge", "-g", ""}, {"symlink", "-p", ""}, {"merge", "-p", ""},
		{"symlink", "-g", "a file"}, {"merge", "-g", "a file"},
		{"merge", "-g", "an empty folder"}, {"merge", "-p", "an empty folder"},
	} {
		mode, scope := tt.mode, tt.scope
		t.Run(mode+" "+scope+" "+tt.left, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()

			cwd, source, configPath := sb.Root, sb.SourcePath, sb.ConfigPath
			skills := filepath.Join(sb.Home, "tool", "skills")
			if scope == "-p" {
				cwd = sb.SetupProjectDir("claude")
				source = filepath.Join(cwd, ".skillshare", "skills")
				configPath = filepath.Join(cwd, ".skillshare", "config.yaml")
				skills = filepath.Join(cwd, ".claude", "skills")
				sb.WriteFile(configPath, "targets:\n  - name: claude\n    skills:\n      mode: "+mode+"\n")
			} else {
				sb.WriteConfig("source: " + source + "\nmode: " + mode + "\ntargets:\n  claude:\n    path: " + skills + "\n")
			}
			sb.WriteFile(filepath.Join(source, "alpha", "SKILL.md"), "---\nname: alpha\n---\n# Alpha")
			run := func(args ...string) *testutil.Result { return sb.RunCLIInDir(cwd, append(args, scope)...) }
			run("sync").AssertSuccess(t)
			if err := os.Rename(source, filepath.Join(sb.Root, "unmounted")); err != nil {
				t.Fatal(err)
			}
			switch tt.left {
			case "a file":
				sb.WriteFile(source, "")
			case "an empty folder":
				if err := os.Mkdir(source, 0755); err != nil {
					t.Fatal(err)
				}
			}
			link := skills
			if mode == "merge" {
				link = filepath.Join(skills, "alpha")
			}
			linked := func() bool { _, err := os.Readlink(link); return err == nil }
			before := sb.ReadFile(configPath)

			preview := run("target", "remove", "claude", "--dry-run")
			preview.AssertSuccess(t)
			preview.AssertAnyOutputContains(t, "would not be removed")
			refused := run("target", "remove", "claude")
			refused.AssertFailure(t)
			refused.AssertAnyOutputContains(t, "--force")
			if !linked() || sb.ReadFile(configPath) != before {
				t.Fatal("a refused removal changed the target")
			}

			run("target", "remove", "claude", "--force", "--dry-run").AssertAnyOutputContains(t, "would remove its links")
			if !linked() {
				t.Fatal("dry run removed the link")
			}
			forced := run("target", "remove", "claude", "--force")
			forced.AssertSuccess(t)
			forced.AssertAnyOutputContains(t, "the skills there were not copied back")
			if linked() || strings.Contains(sb.ReadFile(configPath), "claude") {
				t.Error("--force left the link or the target")
			}
		})
	}
}

// Without a link into the source there is nothing to lose, manifest or not.
func TestTargetRemove_SourceNotAvailableWithoutLinks(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	skills := filepath.Join(sb.Home, "tool", "skills")
	own := filepath.Join(skills, "mine", "SKILL.md")
	sb.WriteFile(own, "# Mine")
	sb.WriteFile(filepath.Join(skills, ".skillshare-manifest.json"), `{"managed":{}}`)
	sb.WriteConfig("source: " + filepath.Join(sb.Root, "gone") + "\ntargets:\n  claude:\n    path: " + skills + "\n")

	sb.RunCLI("target", "remove", "claude").AssertSuccess(t)
	if got := sb.ReadFile(own); got != "# Mine" {
		t.Errorf("own skill changed: %q", got)
	}
}

// A link to the whole source says nothing about the skills that were there, so
// an empty source counts as a missing drive.
func TestTargetRemove_FolderLinkToAnEmptySource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	drive := filepath.Join(sb.Root, "mnt", "skills")
	if err := os.MkdirAll(drive, 0755); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(filepath.Dir(sb.SourcePath), "linked")
	if err := os.Symlink(drive, linked); err != nil {
		t.Fatal(err)
	}
	skills := filepath.Join(sb.Home, "claude-skills")
	for _, tt := range []struct {
		source string
		exit   int
	}{{drive, 1}, {linked, 1}, {linked + "/", 1}, {sb.SourcePath, 1}, {sb.SourcePath + "/", 1}} {
		sb.WriteConfig("source: " + tt.source + "\nmode: symlink\ntargets:\n  claude:\n    path: " + skills + "\n")
		_ = os.Remove(skills)
		if err := os.Symlink(tt.source, skills); err != nil {
			t.Fatal(err)
		}
		result := sb.RunCLI("target", "remove", "claude")
		result.AssertExitCode(t, tt.exit)
		info, err := os.Lstat(skills)
		if err != nil || info.IsDir() != (tt.exit == 0) {
			t.Errorf("%s: want the link kept or a folder in its place, got %v %v", tt.source, info, err)
		}
	}
}

// Uninstalling every skill leaves the source without skills on purpose, which
// is not the empty folder a missing drive leaves behind.
func TestTargetRemove_AfterUninstallingEverySkill(t *testing.T) {
	for _, mode := range []string{"merge", "symlink"} {
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()

			sb.CreateSkill("alpha", map[string]string{"SKILL.md": "---\nname: alpha\n---\n# Alpha"})
			sb.WriteConfig("source: " + sb.SourcePath + "\nmode: " + mode + "\ntargets:\n  claude:\n    path: " + filepath.Join(sb.Home, "claude-skills") + "\n")
			sb.RunCLI("sync").AssertSuccess(t)
			sb.RunCLI("uninstall", "alpha", "--force").AssertSuccess(t)

			sb.RunCLI("target", "remove", "claude").AssertSuccess(t)
		})
	}
}

func TestTargetRemove_AllKeepsTargetsOfAMissingSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	source := filepath.Join(sb.Root, "drive")
	linked, own := filepath.Join(sb.Home, "linked"), filepath.Join(sb.Home, "own")
	if err := os.Symlink(source, linked); err != nil {
		t.Fatal(err)
	}
	sb.WriteFile(filepath.Join(own, "mine", "SKILL.md"), "# Mine")
	sb.WriteConfig("source: " + source + "\ntargets:\n  linked:\n    path: " + linked + "\n  own:\n    path: " + own + "\n")

	sb.RunCLI("target", "remove", "--all").AssertFailure(t)
	cfg := sb.ReadFile(sb.ConfigPath)
	if !strings.Contains(cfg, "linked:") || strings.Contains(cfg, "own:") {
		t.Errorf("want only linked left in the config:\n%s", cfg)
	}
}

func TestTargetRemove_DryRunPreviewsTheCopiesWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "---\nname: alpha\n---\n# Alpha"})
	claude := filepath.Join(sb.Home, ".claude", "skills")
	opencode := filepath.Join(sb.Home, ".config", "opencode", "skills")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + claude + "\n  opencode:\n    path: " + opencode + "\n")
	sb.RunCLI("sync").AssertSuccess(t)

	result := sb.RunCLI("target", "remove", "claude", "--dry-run")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "opencode also reads ~/.claude/skills")
	if _, err := os.Lstat(filepath.Join(claude, "alpha")); err != nil {
		t.Fatalf("dry run changed the folder: %v", err)
	}
}

func TestTargetRemove_LinkedSkill(t *testing.T) {
	for _, scope := range []string{"global", "project", "symlink"} {
		t.Run(scope, func(t *testing.T) {
			sb, checkout := linkSandbox(t)
			defer sb.Cleanup()
			diary := filepath.Join(checkout, "foo")
			run := sb.RunCLI
			var target, source string
			files := map[string]string{"SKILL.md": "# Ordinary"}
			if scope == "project" {
				root := sb.SetupProjectDir("claude")
				target = filepath.Join(root, ".claude", "skills")
				source = filepath.Dir(sb.CreateProjectSkill(root, "ordinary", files))
				run = func(args ...string) *testutil.Result { return sb.RunCLIInDir(root, append(args, "-p")...) }
			} else {
				mode := "merge"
				if scope == "symlink" {
					mode = "symlink"
					target = filepath.Join(sb.Home, ".claude", "skills")
				} else {
					target = sb.CreateTarget("claude")
				}
				source = sb.SourcePath
				sb.CreateSkill("ordinary", files)
				sb.WriteConfig("source: " + source + "\ntargets:\n  claude:\n    path: " + target + "\n    mode: " + mode + "\n")
			}
			run("link", diary, "--name", "foo", "--enable").AssertSuccess(t)
			run("sync").AssertSuccess(t)
			if filepath.Separator == '/' {
				sb.WriteFile(filepath.Join(diary, "a", "b"), "one")
				sb.WriteFile(filepath.Join(diary, `a\b`), "two")
			}
			broken := filepath.Join(diary, "broken")
			if err := os.Symlink(filepath.Join(sb.Root, "missing"), broken); err != nil {
				t.Fatal(err)
			}
			failed := run("target", "remove", "claude")
			failed.AssertFailure(t)
			failed.AssertAnyOutputContains(t, "broken")
			links := []string{filepath.Join(target, "foo"), filepath.Join(target, "ordinary")}
			if scope == "symlink" {
				links = []string{target}
			}
			for _, path := range links {
				if !sb.IsSymlink(path) {
					t.Fatalf("%s link lost", path)
				}
			}
			if err := os.Remove(broken); err != nil {
				t.Fatal(err)
			}
			run("target", "remove", "claude").AssertSuccess(t)
			if sb.IsSymlink(target) {
				t.Fatal("folder still linked")
			}
			if filepath.Separator == '/' {
				if sb.ReadFile(filepath.Join(target, "foo", "a", "b")) != "one" || sb.ReadFile(filepath.Join(target, "foo", `a\b`)) != "two" {
					t.Fatal("distinct filenames collapsed")
				}
			}
			if !sb.IsSymlink(filepath.Join(source, "foo")) {
				t.Fatal("source link lost")
			}
			for _, name := range []string{"foo", "ordinary"} {
				path := filepath.Join(target, name)
				if sb.IsSymlink(path) || sb.ReadFile(filepath.Join(path, "SKILL.md")) != sb.ReadFile(filepath.Join(source, name, "SKILL.md")) {
					t.Fatalf("expected independent copy of %s", name)
				}
			}
		})
	}
}

func TestTargetRemove_ReadOnlyTarget_PreservesSource(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("POSIX directory write permissions are bypassed on Windows or as root")
	}

	t.Run("global", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()

		const skillContent = "---\nname: alpha\n---\n# Alpha content\n"
		const extraContent = "helper data\n"
		sb.CreateSkill("alpha", map[string]string{
			"SKILL.md":  skillContent,
			"helper.md": extraContent,
		})
		targetPath := sb.CreateTarget("claude")
		sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + targetPath + "\n")
		sb.RunCLI("sync").AssertSuccess(t)

		if err := os.Chmod(targetPath, 0555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(targetPath, 0755) })

		result := sb.RunCLI("target", "remove", "claude")
		result.AssertFailure(t)

		if got := sb.ReadFile(filepath.Join(sb.SourcePath, "alpha", "SKILL.md")); got != skillContent {
			t.Fatalf("source SKILL.md corrupted: got %q, want %q", got, skillContent)
		}
		if got := sb.ReadFile(filepath.Join(sb.SourcePath, "alpha", "helper.md")); got != extraContent {
			t.Fatalf("source helper.md corrupted: got %q, want %q", got, extraContent)
		}
		if !strings.Contains(sb.ReadFile(sb.ConfigPath), "claude") {
			t.Error("failed target removal should keep claude in config")
		}
		if !sb.IsSymlink(filepath.Join(targetPath, "alpha")) {
			t.Error("symlink should remain in read-only target")
		}
	})

	t.Run("project", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()

		projectRoot := sb.SetupProjectDir("claude")
		const skillContent = "---\nname: alpha\n---\n# Project alpha\n"
		sb.CreateProjectSkill(projectRoot, "alpha", map[string]string{
			"SKILL.md": skillContent,
		})
		sb.RunCLIInDir(projectRoot, "sync", "-p").AssertSuccess(t)

		targetPath := filepath.Join(projectRoot, ".claude", "skills")
		if err := os.Chmod(targetPath, 0555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(targetPath, 0755) })

		result := sb.RunCLIInDir(projectRoot, "target", "remove", "claude", "-p")
		result.AssertFailure(t)

		srcSkill := filepath.Join(projectRoot, ".skillshare", "skills", "alpha", "SKILL.md")
		if got := sb.ReadFile(srcSkill); got != skillContent {
			t.Fatalf("project source SKILL.md corrupted: got %q, want %q", got, skillContent)
		}
		cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
		if !strings.Contains(cfg, "claude") {
			t.Error("failed project target removal should keep claude in project config")
		}
	})
}

func TestTargetRemove_AgentsDecidedApartFromSkills(t *testing.T) {
	for _, tc := range []struct {
		name                                string
		shareSkills, shareAgents, skillsOff bool
	}{
		{"shared skills", true, false, false},
		{"shared agents", false, true, false},
		{"skills off", false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.CreateSkill("alpha", map[string]string{"SKILL.md": "# Alpha"})
			createAgentSource(t, sb, map[string]string{"reviewer.md": "original"})
			skills, otherSkills := sb.CreateTarget("claude"), sb.CreateTarget("codex")
			agents, otherAgents := createAgentTarget(t, sb, "claude"), createAgentTarget(t, sb, "codex")
			if tc.shareSkills {
				otherSkills = skills
			}
			if tc.shareAgents {
				otherAgents = agents
			}
			enabled := "true"
			if tc.skillsOff {
				enabled = "false"
			}
			sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + skills + `
      enabled: ` + enabled + `
    agents:
      path: ` + agents + `
  codex:
    skills:
      path: ` + otherSkills + `
    agents:
      path: ` + otherAgents + `
`)
			sb.RunCLI("sync").AssertSuccess(t)
			sb.RunCLI("sync", "agents").AssertSuccess(t)
			link := filepath.Join(agents, "reviewer.md")
			if !sb.IsSymlink(link) {
				t.Fatal("expected synced agent link")
			}
			preview := sb.RunCLI("target", "remove", "claude", "--dry-run")
			preview.AssertSuccess(t)
			result := sb.RunCLI("target", "remove", "claude")
			result.AssertSuccess(t)
			if tc.shareAgents {
				const kept = "agents kept, codex uses the same folder"
				preview.AssertOutputContains(t, kept)
				result.AssertOutputContains(t, kept)
			} else {
				preview.AssertOutputContains(t, "would detach agents")
				result.AssertOutputContains(t, "agents detached")
			}
			if sb.IsSymlink(link) != tc.shareAgents || sb.ReadFile(link) != "original" {
				t.Error("unexpected agent after removal")
			}
		})
	}
}

func TestTargetRemove_AgentFolderSymlink(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source := filepath.Join(createAgentSource(t, sb, map[string]string{"reviewer.md": "original"}), "reviewer.md")
	agents := createAgentTarget(t, sb, "claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + agents + `
      mode: symlink
`)
	sb.RunCLI("sync", "agents", "--force").AssertSuccess(t)
	if !sb.IsSymlink(agents) {
		t.Fatal("expected linked agents folder")
	}
	linked := filepath.Join(filepath.Dir(source), "team")
	if err := os.Symlink(filepath.Join(sb.Home, "missing"), linked); err != nil {
		t.Fatal(err)
	}
	failed := sb.RunCLI("target", "remove", "claude")
	failed.AssertFailure(t)
	failed.AssertOutputContains(t, "team")
	if !sb.IsSymlink(agents) {
		t.Fatal("failed copy must preserve the folder link")
	}
	if err := os.Mkdir(filepath.Join(sb.Home, "missing"), 0755); err != nil {
		t.Fatal(err)
	}
	sb.WriteFile(filepath.Join(linked, "nested.md"), "nested")
	sb.RunCLI("target", "remove", "claude").AssertSuccess(t)
	if sb.IsSymlink(agents) || sb.ReadFile(filepath.Join(agents, "reviewer.md")) != "original" || sb.ReadFile(source) != "original" {
		t.Fatal("expected restored agents folder and intact source")
	}
	if sb.IsSymlink(filepath.Join(agents, "team")) || sb.ReadFile(filepath.Join(agents, "team", "nested.md")) != "nested" {
		t.Fatal("expected linked subfolder restored as a directory")
	}
}

func TestTargetRemove_RegisteredProjectKeepsAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := t.TempDir()
	agents := filepath.Join(root, ".claude", "agents")
	createAgentSource(t, sb, map[string]string{"reviewer.md": "original"})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    skills:\n      path: " + sb.CreateTarget("claude") + "\n    agents:\n      path: " + agents + "\n")
	sb.RunCLI("project", "add", root, "--target", "claude", "--no-skills", "--agents").AssertSuccess(t)
	sb.RunCLI("sync", "agents").AssertSuccess(t)
	link := filepath.Join(agents, "reviewer.md")
	if !sb.IsSymlink(link) {
		t.Fatal("expected synced agent")
	}
	preview := sb.RunCLI("target", "remove", "claude", "--dry-run")
	preview.AssertSuccess(t)
	sb.RunCLI("target", "remove", "claude").AssertSuccess(t)
	if !sb.IsSymlink(link) {
		t.Error("registered project lost its agent link")
	}
	preview.AssertOutputContains(t, "agents kept")
}

func TestTargetRemove_AgentFailureKeepsSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "# Alpha"})
	skills := sb.CreateTarget("claude")
	source := createAgentSource(t, sb, nil)
	agents := filepath.Join(t.TempDir(), "agents")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    skills:\n      path: " + skills + "\n    agents:\n      path: " + agents + "\n      mode: symlink\n  codex:\n    skills:\n      path: " + skills + "\n")
	sb.RunCLI("sync").AssertSuccess(t)
	brokenAgentFolder(t, source, agents)
	sb.RunCLI("target", "remove", "--all").AssertFailure(t)
	if !strings.Contains(sb.ReadFile(sb.ConfigPath), "claude:") {
		t.Fatal("failed removal dropped the target from config")
	}
	if !sb.IsSymlink(filepath.Join(skills, "alpha")) {
		t.Fatal("failed removal detached skills")
	}
}

func TestTargetRemove_SkillsFailureKeepsAgentLinks(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "# Alpha"})
	source := createAgentSource(t, sb, map[string]string{"reviewer.md": "original"})
	shared, linked := createAgentTarget(t, sb, "claude"), createAgentTarget(t, sb, "gemini")
	// claude goes; codex and gemini stay, their skills step failing.
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n" +
		"  claude:\n    skills:\n      path: " + sb.CreateTarget("claude") + "\n      enabled: false\n    agents:\n      path: " + shared + "\n" +
		"  codex:\n    skills:\n      path: " + sb.CreateTarget("codex") + "\n    agents:\n      path: " + shared + "\n" +
		"  gemini:\n    skills:\n      path: " + sb.CreateTarget("gemini") + "\n    agents:\n      path: " + linked + "\n      mode: symlink\n")
	sb.RunCLI("sync").AssertSuccess(t)
	sb.RunCLI("sync", "agents", "--force").AssertSuccess(t)
	if err := os.Symlink("missing", filepath.Join(sb.SourcePath, "alpha", "broken")); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(shared, "reviewer.md")
	want := map[string]string{link: sb.SymlinkTarget(link), linked: source}

	sb.RunCLI("target", "remove", "--all").AssertFailure(t)

	for path, dest := range want {
		if !sb.IsSymlink(path) || sb.SymlinkTarget(path) != dest {
			t.Errorf("%s no longer links to %s", path, dest)
		}
	}
	for _, dir := range []string{shared, filepath.Dir(linked)} {
		if left, _ := filepath.Glob(filepath.Join(dir, ".agents-*")); len(left) > 0 {
			t.Errorf("staging left behind: %v", left)
		}
	}
}

func brokenAgentFolder(t *testing.T, source, folder string) {
	t.Helper()
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing", filepath.Join(source, "broken.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(source, folder); err != nil {
		t.Fatal(err)
	}
}
