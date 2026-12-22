//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/testutil"
)

func TestCollect_SpecificTarget_OnlyThat(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")
	codexPath := sb.CreateTarget("codex")

	// Create local skills in both targets
	os.MkdirAll(filepath.Join(claudePath, "claude-skill"), 0755)
	os.WriteFile(filepath.Join(claudePath, "claude-skill", "SKILL.md"), []byte("# Claude"), 0644)
	os.MkdirAll(filepath.Join(codexPath, "codex-skill"), 0755)
	os.WriteFile(filepath.Join(codexPath, "codex-skill", "SKILL.md"), []byte("# Codex"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  codex:
    path: ` + codexPath + `
`)

	result := sb.RunCLI("collect", "claude", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "claude-skill")
	result.AssertOutputNotContains(t, "codex-skill")
}

func TestCollect_All_FromAllTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")
	codexPath := sb.CreateTarget("codex")

	// Create local skills in both targets
	os.MkdirAll(filepath.Join(claudePath, "claude-skill"), 0755)
	os.WriteFile(filepath.Join(claudePath, "claude-skill", "SKILL.md"), []byte("# Claude"), 0644)
	os.MkdirAll(filepath.Join(codexPath, "codex-skill"), 0755)
	os.WriteFile(filepath.Join(codexPath, "codex-skill", "SKILL.md"), []byte("# Codex"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  codex:
    path: ` + codexPath + `
`)

	result := sb.RunCLI("collect", "--all", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "claude-skill")
	result.AssertOutputContains(t, "codex-skill")
}

func TestCollect_NoLocalSkills_ShowsMessage(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("shared-skill", map[string]string{"SKILL.md": "# Shared"})
	targetPath := sb.CreateTarget("claude")

	// Create only symlinked skill (not local)
	os.Symlink(filepath.Join(sb.SourcePath, "shared-skill"), filepath.Join(targetPath, "shared-skill"))

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLI("collect")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "No local skills")
}

func TestCollect_TargetNotFound_ReturnsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("collect", "nonexistent")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not found")
}

func TestCollect_CopiesToSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")

	// Create local skill
	localSkillPath := filepath.Join(targetPath, "new-skill")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# New Skill Content"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	// Run with force to skip confirmation
	result := sb.RunCLIWithInput("y\n", "collect", "--force")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "copied to source")

	// Verify skill was copied to source
	copiedSkillPath := filepath.Join(sb.SourcePath, "new-skill", "SKILL.md")
	if !sb.FileExists(copiedSkillPath) {
		t.Error("skill should be copied to source")
	}
}

func TestCollect_ExistsInSource_Skips(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create skill in source first
	sb.CreateSkill("existing-skill", map[string]string{"SKILL.md": "# Source Version"})

	targetPath := sb.CreateTarget("claude")

	// Create same skill in target (local copy)
	localSkillPath := filepath.Join(targetPath, "existing-skill")
	os.MkdirAll(localSkillPath, 0755)
	os.WriteFile(filepath.Join(localSkillPath, "SKILL.md"), []byte("# Target Version"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLIWithInput("y\n", "collect")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "skipped")
}

func TestCollect_MultipleTargets_RequiresAllOrName(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")
	codexPath := sb.CreateTarget("codex")

	// Create local skills in both targets
	os.MkdirAll(filepath.Join(claudePath, "skill1"), 0755)
	os.WriteFile(filepath.Join(claudePath, "skill1", "SKILL.md"), []byte("# 1"), 0644)
	os.MkdirAll(filepath.Join(codexPath, "skill2"), 0755)
	os.WriteFile(filepath.Join(codexPath, "skill2", "SKILL.md"), []byte("# 2"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  codex:
    path: ` + codexPath + `
`)

	// Without specifying target or --all
	result := sb.RunCLI("collect")

	// Should ask to specify target
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Specify a target")
}

func TestCollect_GlobalCopyMode_InheritedTarget_SkipsManaged(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")

	// Copy-mode managed skill
	managedSkill := filepath.Join(targetPath, "managed-skill")
	os.MkdirAll(managedSkill, 0755)
	os.WriteFile(filepath.Join(managedSkill, "SKILL.md"), []byte("# Managed"), 0644)

	// Truly local skill
	localSkill := filepath.Join(targetPath, "local-skill")
	os.MkdirAll(localSkill, 0755)
	os.WriteFile(filepath.Join(localSkill, "SKILL.md"), []byte("# Local"), 0644)

	writeManifest(t, targetPath, map[string]string{"managed-skill": "abc123"})

	// Global mode: copy, target omits mode (inherits copy)
	sb.WriteConfig(`source: ` + sb.SourcePath + `
mode: copy
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLI("collect", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "local-skill")
	result.AssertOutputNotContains(t, "managed-skill")
}

// writeManifest writes a .skillshare-manifest.json to the target directory.
func writeManifest(t *testing.T, targetPath string, managed map[string]string) {
	t.Helper()
	m := map[string]any{
		"managed":    managed,
		"updated_at": "2026-01-01T00:00:00Z",
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(targetPath, ".skillshare-manifest.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
}

// Automation reads the exit status and JSON: an unreadable target and a failed
// copy must both show there, while the readable target is still collected (#1487).
func TestCollect_JSONReportsFailuresAndCollectsTheRest(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")
	os.RemoveAll(claudePath)
	os.WriteFile(claudePath, []byte("not a folder"), 0644)
	codexPath := sb.CreateTarget("codex")
	for _, name := range []string{"broken", "good"} {
		os.MkdirAll(filepath.Join(codexPath, name), 0755)
		os.WriteFile(filepath.Join(codexPath, name, "SKILL.md"), []byte("# "+name), 0644)
	}
	os.Symlink("missing.md", filepath.Join(codexPath, "broken", "reference.md"))
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  codex:
    path: ` + codexPath + `
`)

	result := sb.RunCLI("collect", "--all", "--json")

	result.AssertExitCode(t, 1)
	var out struct {
		Pulled     []string          `json:"pulled"`
		Failed     map[string]string `json:"failed"`
		ScanErrors map[string]string `json:"scan_errors"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, result.Stdout)
	}
	if len(out.Pulled) != 1 || out.Pulled[0] != "good" || out.Failed["broken"] == "" || out.ScanErrors["claude"] == "" {
		t.Errorf("unexpected result: %+v", out)
	}
}

func TestCollectAgents_UnreadableTargetFailsPreview(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	agentsPath := filepath.Join(sb.Home, "claude-agents")
	os.WriteFile(agentsPath, []byte("not a folder"), 0644)
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + agentsPath + `
`)

	jsonResult := sb.RunCLI("collect", "agents", "claude", "--dry-run", "--json")
	jsonResult.AssertExitCode(t, 1)
	jsonResult.AssertOutputContains(t, `"scan_errors"`)

	text := sb.RunCLI("collect", "agents", "claude", "--dry-run")
	text.AssertExitCode(t, 1)
	text.AssertOutputNotContains(t, "No local agents found")
}

// Declining the prompt does not make an unreadable target readable.
func TestCollect_DeclinedStillFailsOnUnreadableTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")
	os.RemoveAll(claudePath)
	os.WriteFile(claudePath, []byte("not a folder"), 0644)
	codexPath := sb.CreateTarget("codex")
	os.MkdirAll(filepath.Join(codexPath, "good"), 0755)
	os.WriteFile(filepath.Join(codexPath, "good", "SKILL.md"), []byte("# good"), 0644)
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  codex:
    path: ` + codexPath + `
`)

	sb.RunCLIWithInput("n\n", "collect", "--all").AssertExitCode(t, 1)
}

func TestCollectProject_FailedItemCanBeRetried(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	project := sb.SetupProjectDir("claude")
	skill := filepath.Join(project, ".claude", "skills", "notes")
	os.MkdirAll(skill, 0755)
	os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("# notes"), 0644)
	os.Symlink("supporting.md", filepath.Join(skill, "reference.md"))

	sb.RunCLIInDirWithInput(project, "y\n", "collect", "claude", "-p").AssertExitCode(t, 1)

	os.WriteFile(filepath.Join(skill, "supporting.md"), []byte("now present"), 0644)
	sb.RunCLIInDirWithInput(project, "y\n", "collect", "claude", "-p").AssertSuccess(t)
	if data, _ := os.ReadFile(filepath.Join(project, ".skillshare", "skills", "notes", "reference.md")); string(data) != "now present" {
		t.Errorf("retry left the skill incomplete: reference.md = %q", data)
	}
}

func TestCollectProject_UnreadableTargetIsInJSON(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	project := sb.SetupProjectDir("claude")
	target := filepath.Join(project, ".claude", "skills")
	os.RemoveAll(target)
	os.WriteFile(target, []byte("not a folder"), 0644)

	result := sb.RunCLIInDir(project, "collect", "claude", "-p", "--json")

	result.AssertExitCode(t, 1)
	result.AssertOutputContains(t, `"scan_errors"`)
}

func TestCollect_PendingCopyToMerge(t *testing.T) {
	for _, scope := range []string{"-p", "-g"} {
		for _, force := range []bool{false, true} {
			name := scope
			if force {
				name += "/force"
			}
			t.Run(name, func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				configPath := sb.ConfigPath
				dir, source := sb.Home, sb.SourcePath
				if scope == "-p" {
					dir = sb.SetupProjectDir("claude")
					configPath = filepath.Join(dir, ".skillshare", "config.yaml")
					source = filepath.Join(dir, ".skillshare", "skills")
				} else {
					target := sb.CreateTarget("claude")
					sb.WriteConfig("source: " + source + "\ntargets:\n  claude:\n    path: " + target + "\n")
				}
				sb.RunCLIInDir(dir, "target", "claude", "--mode", "copy", scope).AssertSuccess(t)
				notes := filepath.Join(source, "notes", "SKILL.md")
				sb.WriteFile(notes, "# old")
				config := sb.ReadFile(configPath)
				sb.WriteFile(configPath, config+"\nignore: ['!.DS_Store']\n")
				sb.WriteFile(filepath.Join(source, "notes", ".DS_Store"), "included")
				sb.WriteFile(filepath.Join(source, "team", "diary", "SKILL.md"), "# diary")
				sb.RunCLIInDir(dir, "sync", scope).AssertSuccess(t)
				target := filepath.Join(dir, ".claude", "skills")
				sb.ReadFile(filepath.Join(target, "notes", ".DS_Store"))
				for _, skill := range []string{"notes", "team__diary"} {
					sb.ReadFile(filepath.Join(target, skill, "SKILL.md"))
				}
				sb.WriteFile(configPath, config)
				sb.WriteFile(notes, "# newer")
				sb.WriteFile(filepath.Join(target, "own", "SKILL.md"), "# own")
				sb.RunCLIInDir(dir, "target", "claude", "--mode", "merge", scope).AssertSuccess(t)
				args := []string{"collect", "claude", scope, "--json"}
				if force {
					args = append(args, "--force")
				}
				result := sb.RunCLIInDir(dir, args...)
				result.AssertSuccess(t)
				var out struct {
					Pulled []string `json:"pulled"`
				}
				if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
					t.Fatal(err)
				}
				if len(out.Pulled) != 1 || out.Pulled[0] != "own" {
					t.Errorf("want only own, got %s", result.Stdout)
				}
				if _, err := os.Stat(filepath.Join(source, "team__diary")); !os.IsNotExist(err) {
					t.Errorf("expected no flattened duplicate, stat error = %v", err)
				}
				if got := sb.ReadFile(notes); got != "# newer" {
					t.Errorf("notes = %q", got)
				}
			})
		}
	}
}
