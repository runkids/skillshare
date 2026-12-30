//go:build !online

package integration

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestDoctor_AllGood_PassesAll(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{
		"SKILL.md": "# Skill 1",
	})
	// The built-in skill, at a version no release will pass, so the check
	// stays clean online and offline.
	builtin := "---\nname: skillshare\nmetadata:\n  version: 999.0.0\n---\n"
	sb.CreateSkill("skillshare", map[string]string{"SKILL.md": builtin})

	// Write metadata to centralized store with correct file hashes so integrity check passes
	metaStore := fmt.Sprintf(`{"version":1,"entries":{`+
		`"skill1":{"source":"test","type":"local","installed_at":"2026-01-01T00:00:00Z","file_hashes":{"SKILL.md":"sha256:c90671f17f3b99f87d8fe1a542ee2d6829d2b2cfb7684d298e44c7591d8b0712"}},`+
		`"skillshare":{"source":"test","type":"local","installed_at":"2026-01-01T00:00:00Z","file_hashes":{"SKILL.md":"sha256:%x"}}}}`,
		sha256.Sum256([]byte(builtin)))
	os.WriteFile(filepath.Join(sb.SourcePath, install.MetadataFileName), []byte(metaStore), 0644)

	targetPath := sb.CreateTarget("claude")

	// Initialize git and commit to avoid warnings
	cmd := exec.Command("git", "init")
	cmd.Dir = sb.SourcePath
	if err := cmd.Run(); err != nil {
		t.Skip("git not available")
	}

	cmd = exec.Command("git", "config", "user.email", "test@test.com")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	cmd = exec.Command("git", "config", "user.name", "Test")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	cmd = exec.Command("git", "add", "-A")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	cmd = exec.Command("git", "commit", "-m", "initial")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	// Create synced state
	os.Symlink(filepath.Join(sb.SourcePath, "skill1"), filepath.Join(targetPath, "skill1"))
	os.Symlink(filepath.Join(sb.SourcePath, "skillshare"), filepath.Join(targetPath, "skillshare"))

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	// Pin the theme so doctor doesn't warn about no-TTY fallback in CI.
	result := sb.RunCLIEnv(map[string]string{"SKILLSHARE_THEME": "dark"}, "doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "All checks passed")
}

func TestDoctor_NoConfig_ShowsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.Remove(sb.ConfigPath)

	result := sb.RunCLI("doctor")

	result.AssertExitCode(t, 1)
	result.AssertOutputContains(t, "not found")
}

// The text form exits like --json, without another error line after the summary.
func TestDoctor_Errors_ExitNonZero(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")

	for _, mode := range []string{"-g", "-p"} {
		config := "source: " + sb.SourcePath + "\ntargets:\n  broken:\n    path: /nonexistent/path/skills\n"
		write := sb.WriteConfig
		if mode == "-p" {
			config = "targets:\n  - name: broken\n    path: /nonexistent/path/skills\n"
			write = func(content string) { sb.WriteProjectConfig(project, content) }
		}

		write(config)
		result := sb.RunCLIInDir(project, "doctor", mode)
		result.AssertExitCode(t, 1)
		result.AssertOutputContains(t, "✗ 1 error")
		result.AssertOutputNotContains(t, "doctor found")

		write("targets: [\n")
		result = sb.RunCLIInDir(project, "doctor", mode)
		result.AssertExitCode(t, 1)
		result.AssertOutputContains(t, "✗ config error")
	}

	result := sb.RunCLIInDir(t.TempDir(), "doctor", "-p")
	result.AssertExitCode(t, 1)
	result.AssertOutputContains(t, "project not initialized")
}

func TestDoctor_NoSource_ShowsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Remove source directory
	os.RemoveAll(sb.SourcePath)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor")

	result.AssertExitCode(t, 1)
	result.AssertRowContains(t, "Source", "not found")
}

func TestDoctor_ChecksSymlinkSupport(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Links")
}

func TestDoctor_ShowsSymlinkCompatHint(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")
	cursorPath := sb.CreateTarget("cursor")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
mode: merge
targets:
  claude:
    path: ` + claudePath + `
  cursor:
    path: ` + cursorPath + `
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Symlink compatibility")
	result.AssertOutputContains(t, "--mode copy")
}

func TestDoctor_NoSymlinkCompatHint_WhenAllCopy(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")
	codexPath := sb.CreateTarget("codex")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
    mode: copy
  codex:
    path: ` + codexPath + `
    mode: copy
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "Symlink compatibility")
}

func TestDoctor_NoSymlinkCompatHint_WhenNoKnownIncompatTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudePath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
mode: merge
targets:
  claude:
    path: ` + claudePath + `
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "Symlink compatibility")
}

func TestDoctor_TargetIssues_ShowsProblems(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Point to non-existent directory with non-existent parent
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  broken:
    path: /nonexistent/path/skills
`)

	result := sb.RunCLI("doctor")

	result.AssertExitCode(t, 1)
	result.AssertAnyOutputContains(t, "parent directory not found")
}

func TestDoctor_WrongSymlink_ShowsWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create wrong symlink
	wrongSource := filepath.Join(sb.Home, "wrong-source")
	os.MkdirAll(wrongSource, 0755)

	targetPath := filepath.Join(sb.Home, ".claude", "skills")
	os.MkdirAll(filepath.Dir(targetPath), 0755)
	os.Symlink(wrongSource, targetPath)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: symlink
`)

	result := sb.RunCLI("doctor")

	result.AssertExitCode(t, 1)
	result.AssertAnyOutputContains(t, "wrong location")
}

func TestDoctor_ShowsSkillCount(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{"SKILL.md": "# Skill 1"})
	sb.CreateSkill("skill2", map[string]string{"SKILL.md": "# Skill 2"})
	sb.CreateSkill("skill3", map[string]string{"SKILL.md": "# Skill 3"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "3 skills")
}

func TestDoctor_GitNotInitialized_ShowsWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Git")
	result.AssertOutputContains(t, "not initialized")
}

func TestDoctor_GitInitialized_ShowsSuccess(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Initialize git in source
	cmd := exec.Command("git", "init")
	cmd.Dir = sb.SourcePath
	if err := cmd.Run(); err != nil {
		t.Skip("git not available")
	}

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Git")
	result.AssertOutputContains(t, "initialized")
}

func TestDoctor_GitUncommittedChanges_ShowsWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Initialize git
	cmd := exec.Command("git", "init")
	cmd.Dir = sb.SourcePath
	if err := cmd.Run(); err != nil {
		t.Skip("git not available")
	}

	cmd = exec.Command("git", "config", "user.email", "test@test.com")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	cmd = exec.Command("git", "config", "user.name", "Test")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	// Create a skill (uncommitted)
	sb.CreateSkill("uncommitted", map[string]string{"SKILL.md": "# Uncommitted"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "uncommitted")
}

func TestDoctor_SkillWithoutSKILLmd_ShowsWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create a skill with SKILL.md
	sb.CreateSkill("valid-skill", map[string]string{"SKILL.md": "# Valid"})

	// Create a directory without SKILL.md
	invalidSkill := filepath.Join(sb.SourcePath, "invalid-skill")
	os.MkdirAll(invalidSkill, 0755)
	os.WriteFile(filepath.Join(invalidSkill, "README.md"), []byte("# No SKILL.md"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "without SKILL.md")
	result.AssertOutputContains(t, "invalid-skill")
}

func TestDoctor_GroupContainerWithoutSKILLmd_DoesNotWarn(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Group container directories (e.g. devops/, security/) may hold nested skills
	// and should not be treated as invalid top-level skills.
	sb.CreateNestedSkill("devops/deploy", map[string]string{"SKILL.md": "# Deploy"})
	sb.CreateNestedSkill("security/audit", map[string]string{"SKILL.md": "# Audit"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "without SKILL.md")
}

func TestDoctor_GroupWithOnlyDisabledSkills_DoesNotWarn(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Disabling every skill in a group leaves the folder a group, not a skill without SKILL.md.
	sb.CreateNestedSkill("video/intro", map[string]string{"SKILL.md": "# Intro"})
	sb.CreateNestedSkill("video/outro", map[string]string{"SKILL.md": "# Outro"})
	os.WriteFile(filepath.Join(sb.SourcePath, ".skillignore"), []byte("video/intro\nvideo/outro\n"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor", "--json")

	result.AssertSuccess(t)
	for _, c := range parseDoctorJSON(t, result.Stdout).Checks {
		if c.Name == "skills_validity" && c.Status != "pass" {
			t.Errorf("skills_validity = %s (%s), want pass", c.Status, c.Message)
		}
	}
}

func TestDoctor_BrokenSymlink_ShowsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	targetPath := sb.CreateTarget("claude")
	sb.CreateSkill("kept", map[string]string{"SKILL.md": "---\nname: kept\n---\n"})

	// A link into the source whose skill is gone: sync prunes it, so it is an error.
	brokenLink := filepath.Join(targetPath, "broken-skill")
	os.Symlink(filepath.Join(sb.SourcePath, "removed-skill"), brokenLink)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLI("doctor")

	result.AssertExitCode(t, 1)
	result.AssertAnyOutputContains(t, "broken symlink")
}

func TestDoctor_DuplicateSkills_ShowsWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create skill in source
	sb.CreateSkill("duplicate-skill", map[string]string{"SKILL.md": "# Source"})

	// Create target with local skill of same name (not symlink)
	// Use symlink mode - merge mode allows local skills by design
	targetPath := sb.CreateTarget("claude")
	localSkill := filepath.Join(targetPath, "duplicate-skill")
	os.MkdirAll(localSkill, 0755)
	os.WriteFile(filepath.Join(localSkill, "SKILL.md"), []byte("# Local"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
    mode: symlink
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Duplicate")
	result.AssertOutputContains(t, "duplicate-skill")
}

func TestDoctor_CopyModeManagedSkills_NoDuplicateWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("duplicate-skill", map[string]string{"SKILL.md": "# Source"})
	targetPath := sb.CreateTarget("copilot")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  copilot:
    path: ` + targetPath + `
    mode: copy
`)

	syncResult := sb.RunCLI("sync")
	syncResult.AssertSuccess(t)

	result := sb.RunCLI("doctor")
	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "Duplicate skills")
}

func TestDoctor_BackupExists_ShowsInfo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create backup directory
	backupDir := filepath.Join(filepath.Dir(sb.ConfigPath), "backups", "2026-01-16_12-00-00")
	os.MkdirAll(backupDir, 0755)
	os.WriteFile(filepath.Join(backupDir, "test"), []byte("backup"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Backup")
}

func TestDoctor_NoBackups_ShowsNone(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Backup")
	result.AssertOutputContains(t, "none")
}

func TestDoctor_ProjectMode_AutoDetectsProjectConfig(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectRoot, "project-skill", map[string]string{"SKILL.md": "# Project Skill"})

	result := sb.RunCLIInDir(projectRoot, "doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "(project)")
	result.AssertOutputContains(t, ".skillshare/config.yaml")
	result.AssertOutputContains(t, ".skillshare/skills")
	result.AssertOutputContains(t, "not used in project mode")
}

func TestDoctor_ProjectMode_WithFlagUsesProjectConfig(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectRoot, "project-skill", map[string]string{"SKILL.md": "# Project Skill"})

	result := sb.RunCLIInDir(projectRoot, "doctor", "-p")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "(project)")
	result.AssertOutputContains(t, ".skillshare/config.yaml")
	result.AssertOutputContains(t, ".skillshare/skills")
}

func TestDoctor_CustomTarget_NoUnknownWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	customPath := filepath.Join(sb.Home, ".custom-tool", "skills")
	os.MkdirAll(customPath, 0755)

	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\ntargets: [claude, custom-tool]\n---\n# My Skill",
	})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + sb.CreateTarget("claude") + `
  custom-tool:
    path: ` + customPath + `
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "unknown target")
}

func TestDoctor_CustomTarget_ProjectMode_NoUnknownWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	customPath := filepath.Join(sb.Home, ".custom-tool", "skills")
	os.MkdirAll(customPath, 0755)

	projectRoot := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectRoot, "my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\ntargets: [claude, custom-tool]\n---\n# My Skill",
	})
	sb.WriteProjectConfig(projectRoot, `targets:
  - claude
  - name: custom-tool
    path: `+customPath+`
`)

	result := sb.RunCLIInDir(projectRoot, "doctor", "-p")

	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "unknown target")
}

// --- JSON output tests ---

// doctorJSON mirrors the JSON structure emitted by `doctor --json`.
type doctorJSON struct {
	Checks  []doctorJSONCheck  `json:"checks"`
	Summary doctorJSONSummary  `json:"summary"`
	Version *doctorJSONVersion `json:"version,omitempty"`
}

type doctorJSONCheck struct {
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	Message     string   `json:"message"`
	Details     []string `json:"details,omitempty"`
	Suggestions []string `json:"suggestions,omitempty"`
}

type doctorJSONSummary struct {
	Total    int `json:"total"`
	Pass     int `json:"pass"`
	Warnings int `json:"warnings"`
	Errors   int `json:"errors"`
	Info     int `json:"info"`
}

type doctorJSONVersion struct {
	Current         string `json:"current"`
	Latest          string `json:"latest,omitempty"`
	UpdateAvailable bool   `json:"update_available"`
}

func parseDoctorJSON(t *testing.T, stdout string) doctorJSON {
	t.Helper()
	var out doctorJSON
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("failed to parse doctor JSON: %v\nraw output:\n%s", err, stdout)
	}
	return out
}

func TestDoctor_JSON_AllGood(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{
		"SKILL.md": "# Skill 1",
	})

	// Write metadata to centralized store with correct file hash so integrity check passes
	metaStore := `{"version":1,"entries":{"skill1":{"source":"test","type":"local","installed_at":"2026-01-01T00:00:00Z","file_hashes":{"SKILL.md":"sha256:c90671f17f3b99f87d8fe1a542ee2d6829d2b2cfb7684d298e44c7591d8b0712"}}}}`
	os.WriteFile(filepath.Join(sb.SourcePath, install.MetadataFileName), []byte(metaStore), 0644)

	targetPath := sb.CreateTarget("claude")

	// Initialize git and commit to avoid warnings
	cmd := exec.Command("git", "init")
	cmd.Dir = sb.SourcePath
	if err := cmd.Run(); err != nil {
		t.Skip("git not available")
	}

	cmd = exec.Command("git", "config", "user.email", "test@test.com")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	cmd = exec.Command("git", "config", "user.name", "Test")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	cmd = exec.Command("git", "add", "-A")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	cmd = exec.Command("git", "commit", "-m", "initial")
	cmd.Dir = sb.SourcePath
	cmd.Run()

	// Create synced symlink
	os.Symlink(filepath.Join(sb.SourcePath, "skill1"), filepath.Join(targetPath, "skill1"))

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLI("doctor", "--json")

	result.AssertSuccess(t)
	out := parseDoctorJSON(t, result.Stdout)
	if out.Summary.Errors != 0 {
		t.Errorf("expected 0 errors, got %d", out.Summary.Errors)
	}
	if out.Summary.Pass == 0 {
		t.Error("expected at least one passing check")
	}
	if out.Version == nil || out.Version.Current == "" {
		t.Error("expected non-empty version.current")
	}
}

func TestDoctor_JSON_WithErrors(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{"SKILL.md": "# Skill 1"})

	// Point target to non-existent path with non-existent parent
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  broken:
    path: /nonexistent/path/skills
`)

	result := sb.RunCLI("doctor", "--json")

	if result.ExitCode == 0 {
		t.Error("expected non-zero exit code when errors are present")
	}
	out := parseDoctorJSON(t, result.Stdout)
	if out.Summary.Errors == 0 {
		t.Error("expected summary.errors > 0")
	}
}

func TestDoctor_JSON_WithWarnings(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Create a directory without SKILL.md to trigger skills_validity warning
	invalidSkill := filepath.Join(sb.SourcePath, "no-skillmd")
	os.MkdirAll(invalidSkill, 0755)
	os.WriteFile(filepath.Join(invalidSkill, "README.md"), []byte("# No SKILL.md"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor", "--json")

	// Warnings don't cause failure
	result.AssertSuccess(t)
	out := parseDoctorJSON(t, result.Stdout)
	if out.Summary.Warnings == 0 {
		t.Error("expected summary.warnings > 0")
	}
}

func TestDoctor_SharedDiscoveryShowsSuggestion(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.MkdirAll(filepath.Join(sb.Home, ".agents", "skills"), 0755)
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  codex:
    path: ~/.codex/skills
  universal:
    path: ~/.agents/skills
`)

	result := sb.RunCLI("doctor")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "codex will see content from: universal")
	result.AssertOutputContains(t, "suggestion: Choose one authoritative route for codex")
	result.AssertOutputContains(t, "skillshare target remove <name> --global --dry-run")
}

func TestDoctor_JSON_SharedDiscoveryIncludesSuggestion(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	os.MkdirAll(filepath.Join(sb.Home, ".agents", "skills"), 0755)
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  codex:
    path: ~/.codex/skills
  universal:
    path: ~/.agents/skills
`)

	result := sb.RunCLI("doctor", "--json")

	result.AssertSuccess(t)
	out := parseDoctorJSON(t, result.Stdout)
	for _, check := range out.Checks {
		if check.Name != "cross_target_discovery" {
			continue
		}
		if len(check.Suggestions) == 0 {
			t.Fatalf("cross_target_discovery suggestions are empty: %+v", check)
		}
		suggestion := check.Suggestions[0]
		if !strings.Contains(suggestion, "authoritative route") {
			t.Fatalf("cross_target_discovery suggestion = %q, want authoritative route guidance", suggestion)
		}
		if !strings.Contains(suggestion, "skillshare target remove <name> --global --dry-run") {
			t.Fatalf("cross_target_discovery suggestion = %q, want target remove dry-run guidance", suggestion)
		}
		return
	}
	t.Fatal("missing cross_target_discovery check")
}

func TestDoctor_GlobalModeInsideProjectShowsGlobalTargetRemoveSuggestion(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	os.MkdirAll(filepath.Join(sb.Home, ".agents", "skills"), 0755)
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  codex:
    path: ~/.codex/skills
  universal:
    path: ~/.agents/skills
`)

	result := sb.RunCLIInDir(projectRoot, "doctor", "--global")

	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "(project)")
	result.AssertOutputContains(t, "skillshare target remove <name> --global --dry-run")
	result.AssertOutputNotContains(t, "skillshare target remove <name> --project --dry-run")
}

func TestDoctor_JSON_ProjectMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectRoot, "project-skill", map[string]string{"SKILL.md": "# Project Skill"})

	result := sb.RunCLIInDir(projectRoot, "doctor", "--json")

	result.AssertSuccess(t)
	out := parseDoctorJSON(t, result.Stdout)

	// Project mode should not include git_status check
	for _, c := range out.Checks {
		if c.Name == "git_status" {
			t.Error("expected no git_status check in project mode")
		}
	}
}

func TestDoctor_ProjectMode_CrossTargetDiscovery(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// cursor's runtime also reads the project's .claude/skills, which claude writes to.
	projectRoot := sb.SetupProjectDir("claude", "cursor")
	sb.CreateProjectSkill(projectRoot, "project-skill", map[string]string{"SKILL.md": "---\nname: project-skill\n---\n# Project Skill"})

	synced := sb.RunCLIInDir(projectRoot, "sync", "-p")
	synced.AssertSuccess(t)
	synced.AssertOutputContains(t, "2 targets share skill folders")

	result := sb.RunCLIInDir(projectRoot, "doctor", "-p", "--json")
	result.AssertSuccess(t)
	for _, check := range parseDoctorJSON(t, result.Stdout).Checks {
		if check.Name != "cross_target_discovery" {
			continue
		}
		if check.Status != "warning" || len(check.Details) == 0 || !strings.Contains(check.Details[0], "cursor") {
			t.Fatalf("cross_target_discovery = %+v, want a warning naming cursor", check)
		}
		return
	}
	t.Fatal("missing cross_target_discovery check")
}

func TestDoctor_JSON_HasBackupTrash(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{"SKILL.md": "# Skill 1"})
	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + targetPath + `
`)

	result := sb.RunCLI("doctor", "--json")

	result.AssertSuccess(t)
	out := parseDoctorJSON(t, result.Stdout)

	hasBackup := false
	hasTrash := false
	for _, c := range out.Checks {
		if c.Name == "backup" {
			hasBackup = true
		}
		if c.Name == "trash" {
			hasTrash = true
		}
	}
	if !hasBackup {
		t.Error("expected checks to contain an entry with name \"backup\"")
	}
	if !hasTrash {
		t.Error("expected checks to contain an entry with name \"trash\"")
	}
}

func TestDoctor_JSON_SkillignorePresent(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("visible-skill", map[string]string{"SKILL.md": "# Visible"})
	sb.CreateSkill("hidden-skill", map[string]string{"SKILL.md": "# Hidden"})

	// Create .skillignore that hides one skill
	os.WriteFile(filepath.Join(sb.SourcePath, ".skillignore"), []byte("hidden-skill\n"), 0644)

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor", "--json")

	result.AssertSuccess(t)
	out := parseDoctorJSON(t, result.Stdout)

	found := false
	for _, c := range out.Checks {
		if c.Name == "skillignore" {
			found = true
			if c.Status != "pass" {
				t.Errorf("expected skillignore status \"pass\", got %q", c.Status)
			}
			if c.Message == "" {
				t.Error("expected non-empty message for skillignore check")
			}
			// Message should mention patterns and ignored count
			if !strings.Contains(c.Message, "1 patterns") || !strings.Contains(c.Message, "1 skills ignored") {
				t.Errorf("expected message to mention pattern/ignored counts, got: %s", c.Message)
			}
			break
		}
	}
	if !found {
		t.Error("expected checks to contain an entry with name \"skillignore\"")
	}
}

func TestDoctor_JSON_SkillignoreAbsent(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill1", map[string]string{"SKILL.md": "# Skill 1"})

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("doctor", "--json")

	result.AssertSuccess(t)
	out := parseDoctorJSON(t, result.Stdout)

	found := false
	for _, c := range out.Checks {
		if c.Name == "skillignore" {
			found = true
			if c.Status != "info" {
				t.Errorf("expected skillignore status \"info\", got %q", c.Status)
			}
			if c.Message == "" {
				t.Error("expected non-empty message for skillignore check")
			}
			// Info count should be reflected in summary
			break
		}
	}
	if !found {
		t.Error("expected checks to contain an entry with name \"skillignore\"")
	}
	if out.Summary.Info == 0 {
		t.Error("expected summary.info > 0 when .skillignore is absent")
	}
}

// Regression for issue #251: doctor -p must resolve relative symlinks against
// the link's parent directory, not the current working directory.
func TestDoctorProject_RelativeSymlink_NoFalsePositives(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectDir := sb.SetupProjectDir()
	sb.CreateProjectSkill(projectDir, "my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\n---\n# Content",
	})
	sb.WriteProjectConfig(projectDir, `targets:
  - name: claude
    skills:
      path: .claude/skills
      mode: symlink
  - name: codex
    skills:
      path: .agents/skills
      mode: symlink
`)
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	sb.RunCLIInDir(projectDir, "sync", "-p").AssertSuccess(t)

	link := filepath.Join(projectDir, ".claude", "skills")
	if target := sb.SymlinkTarget(link); filepath.IsAbs(target) {
		t.Fatalf("expected relative symlink, got %q", target)
	}

	result := sb.RunCLIInDir(projectDir, "doctor", "-p")
	result.AssertSuccess(t)
	if out := result.Output(); strings.Contains(out, "wrong location") || strings.Contains(out, "Duplicate skills") {
		t.Errorf("doctor -p misreported valid relative symlinks:\n%s", out)
	}
}

func TestDoctor_CopyModeExternalSymlink_ChecksDuplicateSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("duplicate-skill", map[string]string{"SKILL.md": "# Source"})

	realTarget := sb.CreateTarget("real-copy-target")
	localSkill := filepath.Join(realTarget, "duplicate-skill")
	if err := os.MkdirAll(localSkill, 0755); err != nil {
		t.Fatal(err)
	}
	sb.WriteFile(filepath.Join(localSkill, "SKILL.md"), "# Local")

	linkedTarget := filepath.Join(sb.Home, "linked-copy-target")
	if err := os.Symlink(realTarget, linkedTarget); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  copilot:
    path: ` + linkedTarget + `
    mode: copy
`)

	result := sb.RunCLI("doctor", "-g")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Duplicate skills")
	result.AssertOutputContains(t, "duplicate-skill")
}

func TestDoctor_MergeMode_HiddenSourceSkill_NoSyncDrift(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("skill-a", map[string]string{"SKILL.md": "---\nname: skill-a\n---\n# A"})
	sb.CreateNestedSkill(".system/example", map[string]string{"SKILL.md": "---\nname: example\n---\n# Example"})
	targetPath := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
target_naming: flat
targets:
  claude:
    path: ` + targetPath + `
    mode: merge
`)

	sb.RunCLI("sync").AssertSuccess(t)

	result := sb.RunCLI("doctor")
	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "not synced")
}

func TestDoctorBundledReferencesCleanJSON(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("clean-reference", map[string]string{"SKILL.md": "---\nname: clean-reference\n---\n# Clean\n"})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	got := sb.RunCLI("doctor", "--json")
	checks := parseDoctorJSON(t, got.Stdout).Checks
	for _, check := range checks {
		if check.Name == "bundled_references" && check.Status == "pass" {
			return
		}
	}
	t.Fatalf("clean bundled references pass missing: %+v", checks)
}

// The dashboard asks doctor to print each check as it is found, so it can show
// checks while slower ones run; the full result must still follow.
func TestDoctor_JSON_StreamPrintsEachCheckBeforeResult(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("skill1", map[string]string{"SKILL.md": "# Skill 1"})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + sb.CreateTarget("claude") + "\n")

	stdout := sb.RunCLIEnv(map[string]string{"_SKILLSHARE_DOCTOR_STREAM": "1"}, "doctor", "--json").Stdout

	// A slow step streams a pending row first; its result follows when ready.
	var streamed, pending []string
	rest := stdout
	for strings.HasPrefix(rest, `{"check":`) {
		line, after, _ := strings.Cut(rest, "\n")
		var l struct{ Check doctorJSONCheck }
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			t.Fatalf("bad check line %q: %v", line, err)
		}
		if l.Check.Status == "pending" {
			pending = append(pending, l.Check.Name)
		} else {
			streamed = append(streamed, l.Check.Name)
		}
		rest = after
	}
	var final []string
	for _, c := range parseDoctorJSON(t, rest).Checks {
		final = append(final, c.Name)
	}
	// Git runs in the background, so its result streams whenever it is ready.
	notGit := func(name string) bool { return name == "git_status" }
	if !slices.Contains(streamed, "git_status") || !slices.Contains(final, "git_status") {
		t.Fatalf("git_status missing: streamed %v, result %v", streamed, final)
	}
	streamed, final = slices.DeleteFunc(streamed, notGit), slices.DeleteFunc(final, notGit)
	if strings.Join(streamed, ",") != strings.Join(final, ",") {
		t.Fatalf("streamed checks %v, want the result's checks %v", streamed, final)
	}
	if strings.Join(pending, ",") != "source,git_status" {
		t.Fatalf("pending rows %v, want the source scan and Git status", pending)
	}
}

// A skill installed twice from one repo path, once into a folder and once at
// the top level, is reported until the suggested disable leaves one copy (#1201).
func TestDoctor_DuplicateInstalls_ReportedUntilOneCopyIsLeft(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	installTDDTwice(t, sb)

	out := parseDoctorJSON(t, sb.RunCLI("doctor", "--json").Stdout)
	check := findDoctorCheck(t, out, "duplicate_installs")
	if check.Status != "warning" || !slices.Equal(check.Details, []string{"github.com/mattpocock/skills skills/tdd: matt-pocock/tdd, tdd"}) {
		t.Fatalf("duplicate_installs = %+v, want a warning naming both copies", check)
	}
	// The scope flag keeps the command on the source doctor checked, even run inside a project.
	if !slices.Equal(check.Suggestions, []string{"skillshare disable tdd --global"}) {
		t.Errorf("suggestions = %q, want the command that keeps the folder copy", check.Suggestions)
	}

	sb.RunCLI("disable", "tdd").AssertSuccess(t)

	out = parseDoctorJSON(t, sb.RunCLI("doctor", "--json").Stdout)
	if check := findDoctorCheck(t, out, "duplicate_installs"); check.Status != "pass" {
		t.Errorf("after disable, duplicate_installs = %+v, want pass", check)
	}
	list := sb.RunCLI("list", "--json", "--status", "all")
	list.AssertSuccess(t)
	var items []struct {
		RelPath  string `json:"relPath"`
		Disabled bool   `json:"disabled"`
	}
	if err := json.Unmarshal([]byte(list.Stdout), &items); err != nil {
		t.Fatalf("list --json: %v\n%s", err, list.Stdout)
	}
	disabled := map[string]bool{}
	for _, it := range items {
		disabled[it.RelPath] = it.Disabled
	}
	if want := map[string]bool{"tdd": true, "matt-pocock/tdd": false}; !maps.Equal(disabled, want) {
		t.Errorf("disabled = %v, want %v: only the top-level copy is disabled", disabled, want)
	}
}

func TestDoctorProject_DuplicateInstallsSuggestProjectDisable(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectDir := installTDDTwiceInProject(t, sb)

	out := parseDoctorJSON(t, sb.RunCLIInDir(projectDir, "doctor", "-p", "--json").Stdout)
	check := findDoctorCheck(t, out, "duplicate_installs")
	if check.Status != "warning" || !slices.Equal(check.Suggestions, []string{"skillshare disable tdd --project"}) {
		t.Errorf("duplicate_installs = %+v, want a warning suggesting the project-mode disable", check)
	}
}

func findDoctorCheck(t *testing.T, out doctorJSON, name string) doctorJSONCheck {
	t.Helper()
	for _, c := range out.Checks {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no %s check in %+v", name, out.Checks)
	return doctorJSONCheck{}
}

// installTDDTwice installs one repo skill twice: into matt-pocock/ and at the top level.
func installTDDTwice(t *testing.T, sb *testutil.Sandbox) {
	t.Helper()
	sb.CreateSkill("tdd", map[string]string{"SKILL.md": "# tdd"})
	sb.CreateNestedSkill("matt-pocock/tdd", map[string]string{"SKILL.md": "# tdd"})
	for _, rel := range []string{"tdd", "matt-pocock/tdd"} {
		writeListMeta(t, sb.SourcePath, rel, &install.MetadataEntry{
			Source: "github.com/mattpocock/skills/skills/tdd", RepoURL: "https://github.com/mattpocock/skills.git", Subdir: "skills/tdd",
		})
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
}

// installTDDTwiceInProject installs one repo skill twice in a project's source:
// into matt-pocock/ and at the top level. It returns the project root.
func installTDDTwiceInProject(t *testing.T, sb *testutil.Sandbox) string {
	t.Helper()
	projectDir := sb.SetupProjectDir("claude")
	src := filepath.Join(projectDir, ".skillshare", "skills")
	for _, rel := range []string{"tdd", "matt-pocock/tdd"} {
		if err := os.MkdirAll(filepath.Join(src, rel), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, rel, "SKILL.md"), []byte("# tdd"), 0o644); err != nil {
			t.Fatal(err)
		}
		writeListMeta(t, src, rel, &install.MetadataEntry{RepoURL: "https://github.com/mattpocock/skills.git", Subdir: "skills/tdd"})
	}
	return projectDir
}

func TestDoctor_ProjectReportsBrokenLockfile(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")
	for check, file := range map[string]string{"lockfile": install.LockFileName, "project_agents": install.AgentLockFileName} {
		path := filepath.Join(project, ".skillshare", file)
		sb.WriteFile(path, "{\n<<<<<<< HEAD\n")

		result := sb.RunCLIInDir(project, "doctor", "-p", "--json")

		result.AssertFailure(t)
		if !slices.ContainsFunc(parseDoctorJSON(t, result.Stdout).Checks, func(c doctorJSONCheck) bool {
			return c.Name == check && c.Status == "error" && strings.Contains(c.Message, "invalid "+file)
		}) {
			t.Errorf("no %s error in:\n%s", check, result.Stdout)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDoctor_UnknownGlobalKeys(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	target := sb.CreateTarget("claude")
	sb.CreateSkill("sample", map[string]string{"SKILL.md": "# Sample"})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    skills:\n      path: " + target + "\n      excludes: [private-*]\n")
	const key = "targets.claude.skills.excludes"
	for _, args := range [][]string{{"doctor", "-g"}, {"doctor", "-g", "--json"}, {"sync", "-g", "--dry-run"}, {"sync", "extras", "-g", "--dry-run"}} {
		r := sb.RunCLI(args...)
		r.AssertSuccess(t)
		r.AssertAnyOutputContains(t, key)
	}
	for _, kind := range []string{"", "agents", "extras", "--all"} {
		args := []string{"sync"}
		if kind != "" {
			args = append(args, kind)
		}
		r := sb.RunCLI(append(args, "-g", "--dry-run", "--json")...)
		r.AssertSuccess(t)
		var out struct {
			Warnings []string
		}
		if err := json.Unmarshal([]byte(r.Stdout), &out); err != nil || len(out.Warnings) != 1 || !strings.Contains(out.Warnings[0], key) {
			t.Errorf("%v: warnings %v, error %v", args, out.Warnings, err)
		}
	}
}
