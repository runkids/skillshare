//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"skillshare/internal/testutil"
)

func TestBackup_Agents_ExplicitTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectDir := setupProjectWithAgents(t, sb)
	sb.WriteConfig(agentExtensionConfig(sb, createAgentTarget(t, sb, "claude"), `
  mytool:
    path: `+sb.CreateTarget("mytool")+`
`))
	sb.WriteProjectConfig(projectDir, `targets:
  - claude
  - name: mytool
    path: .mytool/skills
`)

	for _, args := range [][]string{{"missing"}, {"--target", "missing"}, {"missing", "--dry-run"}} {
		global := sb.RunCLI(append([]string{"backup", "agents"}, args...)...)
		project := sb.RunCLIInDir(projectDir, append([]string{"backup", "-p", "agents"}, args...)...)
		for _, result := range []*testutil.Result{global, project} {
			result.AssertExitCode(t, 1)
			result.AssertAnyOutputContains(t, "target 'missing' not found")
		}
	}

	for _, result := range []*testutil.Result{
		sb.RunCLI("backup", "agents", "mytool"),
		sb.RunCLIInDir(projectDir, "backup", "-p", "agents", "mytool"),
		sb.RunCLI("backup", "agents", "claude"),
		sb.RunCLIInDir(projectDir, "backup", "-p", "agents", "claude"),
	} {
		result.AssertSuccess(t)
		result.AssertAnyOutputContains(t, "Nothing to back up")
		result.AssertOutputNotContains(t, "skillshare restore")
	}
}

func TestBackup_Agents_CreatesBackup(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	createAgentSource(t, sb, map[string]string{
		"tutor.md": "# Tutor agent",
	})
	claudeAgents := createAgentTarget(t, sb, "claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + claudeAgents + `
`)

	sb.RunCLI("sync", "agents").AssertSuccess(t)
	// Create the local agent after sync so its automatic backup cannot be
	// mistaken for this explicit backup when the commands cross a second.
	// Synced agents remain symlinks and are not backed up (issue #252).
	sb.WriteFile(filepath.Join(claudeAgents, "local-helper.md"), "# Local helper")

	result := sb.RunCLI("backup", "agents")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "claude-agents")

	backups, _ := filepath.Glob(filepath.Join(sb.Home, ".local", "share", "skillshare", "backups", "*", "claude-agents", "local-helper.md"))
	if len(backups) != 1 {
		t.Fatalf("expected local-helper.md in one backup, found %v", backups)
	}
}

func TestBackup_Agents_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	createAgentSource(t, sb, map[string]string{
		"tutor.md": "# Tutor agent",
	})
	claudeAgents := createAgentTarget(t, sb, "claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + claudeAgents + `
`)

	sb.RunCLI("sync", "agents")

	result := sb.RunCLI("backup", "agents", "--dry-run")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Dry run")
	result.AssertOutputNotContains(t, "skillshare restore")
}

func TestBackup_Agents_RestoreRoundTrip(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	createAgentSource(t, sb, map[string]string{
		"tutor.md": "# Tutor agent",
	})
	claudeAgents := createAgentTarget(t, sb, "claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
    agents:
      path: ` + claudeAgents + `
`)

	// A local agent that only exists in the target — this is what a backup
	// protects. Synced agents are symlinks into the source and are recreated
	// by `sync`, so they are deliberately not backed up (issue #252).
	localPath := filepath.Join(claudeAgents, "local-helper.md")
	sb.WriteFile(localPath, "# Local helper")

	// Sync then backup
	sb.RunCLI("sync", "agents")
	sb.RunCLI("backup", "agents")

	// Verify symlink exists
	linkPath := filepath.Join(claudeAgents, "tutor.md")
	if _, err := os.Lstat(linkPath); err != nil {
		t.Fatalf("expected agent symlink at %s", linkPath)
	}

	// Delete the local agent from target
	if err := os.Remove(localPath); err != nil {
		t.Fatalf("remove local agent: %v", err)
	}

	// Restore
	result := sb.RunCLI("restore", "agents", "claude", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Restored")

	if _, err := os.Stat(localPath); err != nil {
		t.Fatalf("expected restored agent at %s: %v", localPath, err)
	}
}

func TestBackup_Default_DoesNotBackupAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\n---\n# Content",
	})
	claudeSkills := sb.CreateTarget("claude")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + claudeSkills + `
`)

	// Default backup should only backup skills, not mention agents
	result := sb.RunCLI("backup")
	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "agent")
}

func setupClaudeBackupTargets(t *testing.T, sb *testutil.Sandbox) (string, string) {
	t.Helper()
	claudeSkills := sb.CreateTarget("claude")
	claudeAgents := createAgentTarget(t, sb, "claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + claudeSkills + `
    agents:
      path: ` + claudeAgents + `
`)
	return claudeSkills, claudeAgents
}

func TestBackup_All_BacksUpSkillsAndAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	project := setupProjectWithAgents(t, sb)
	claudeSkills, claudeAgents := setupClaudeBackupTargets(t, sb)
	sb.WriteFile(filepath.Join(claudeSkills, "local-skill", "SKILL.md"), "# Local skill")
	sb.WriteFile(filepath.Join(claudeAgents, ".skillshare-manifest.json"), "{}")
	empty := sb.RunCLI("backup", "--all", "--dry-run", "-g")
	empty.AssertSuccess(t)
	empty.AssertRowContains(t, "claude-agents", "nothing to back up")

	sb.WriteFile(filepath.Join(claudeAgents, "local-helper.md"), "# Local helper")
	backupDir := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")

	preview := sb.RunCLI("backup", "--all", "--dry-run", "-g")
	preview.AssertSuccess(t)
	preview.AssertRowContains(t, "claude-agents", "would back up")
	if entries := sb.ListDir(backupDir); len(entries) != 0 {
		t.Fatalf("dry run created backup entries: %v", entries)
	}

	// Without a flag, --all still uses the global backup directory from a project.
	both := sb.RunCLIInDir(project, "backup", "--all")
	both.AssertSuccess(t)
	both.AssertAnyOutputContains(t, "skillshare restore <target> -g")
	both.AssertAnyOutputContains(t, "skillshare restore agents <target> -g")
	skills, _ := filepath.Glob(filepath.Join(backupDir, "*", "claude", "local-skill", "SKILL.md"))
	if len(skills) != 1 {
		t.Fatalf("expected one skills backup, found %v", skills)
	}
	snapshot := filepath.Dir(filepath.Dir(filepath.Dir(skills[0])))
	if _, err := os.Stat(filepath.Join(snapshot, "claude-agents", "local-helper.md")); err != nil {
		t.Errorf("expected the agent backup in the same snapshot: %v", err)
	}
	previewRestore := sb.RunCLIInDir(project, "restore", "agents", "claude", "-g", "--dry-run")
	previewRestore.AssertSuccess(t)
	previewRestore.AssertAnyOutputContains(t, "Would restore claude-agents from the latest backup, "+filepath.Base(snapshot))
}

func TestBackup_All_StillBacksUpAgentsWhenSkillsFail(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	claudeSkills := filepath.Join(sb.Home, ".claude", "skills")
	claudeAgents := createAgentTarget(t, sb, "claude")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + claudeSkills + `
    agents:
      path: ` + claudeAgents + `
`)
	sb.WriteFile(claudeSkills, "no longer a directory")
	sb.WriteFile(filepath.Join(claudeAgents, "local-helper.md"), "# Local helper")

	sb.RunCLI("backup", "--all", "-g").AssertFailure(t)
	assertBackupCommandStatus(t, sb, "backup", "error")
	agents, _ := filepath.Glob(filepath.Join(sb.Home, ".local", "share", "skillshare", "backups", "*", "claude-agents", "local-helper.md"))
	if len(agents) != 1 {
		t.Errorf("expected the agent backup despite the skills failure, found %v", agents)
	}
}

func TestBackup_All_RejectsCollidingEntryNames(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	_, claudeAgents := setupClaudeBackupTargets(t, sb)
	skills := sb.CreateTarget("claude-agents")
	sb.RunCLI("target", "add", "claude-agents", skills, "-g").AssertSuccess(t)
	sb.WriteFile(filepath.Join(skills, "local-skill", "SKILL.md"), "# Local skill")
	sb.WriteFile(filepath.Join(claudeAgents, "local-helper.md"), "# Local helper")

	result := sb.RunCLI("backup", "--all", "-g")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, `backup entry "claude-agents" conflicts`)
	if entries := sb.ListDir(filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")); len(entries) != 0 {
		t.Errorf("backup wrote entries despite the conflict: %v", entries)
	}
}

func TestBackup_All_ProjectMode_BacksUpOnlyProjectAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectDir := setupProjectWithAgents(t, sb)
	sb.WriteFile(filepath.Join(projectDir, ".claude", "agents", "local-helper.md"), "# Local helper")
	sb.WriteFile(filepath.Join(projectDir, ".claude", "skills", "local-skill", "SKILL.md"), "# Local skill")
	globalTarget := sb.CreateTarget("claude")
	sb.WriteFile(filepath.Join(globalTarget, "local-skill", "SKILL.md"), "# Global skill")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + globalTarget + "\n")

	sb.RunCLIInDir(projectDir, "backup", "--all", "-p").AssertSuccess(t)
	projectBackups, _ := filepath.Glob(filepath.Join(projectDir, ".skillshare", "backups", "*", "[^.]*"))
	if len(projectBackups) != 1 || filepath.Base(projectBackups[0]) != "claude-agents" {
		t.Errorf("expected only the project agent backup, found %v", projectBackups)
	}
	if entries := sb.ListDir(filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")); len(entries) != 0 {
		t.Errorf("project backup created global entries: %v", entries)
	}
	log := sb.RunCLIInDir(projectDir, "log", "-p", "--cmd", "backup", "--json")
	log.AssertSuccess(t)
	log.AssertOutputContains(t, `"cmd":"backup"`)
}

func TestBackup_Agents_ProjectMode_CreatesBackup(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectDir := setupProjectWithAgents(t, sb)

	// Local agent — synced agents are symlinks and are not backed up (#252),
	// so without local content there is nothing to snapshot.
	sb.WriteFile(
		filepath.Join(projectDir, ".claude", "agents", "local-helper.md"),
		"# Local helper",
	)

	// Sync agents first
	result := sb.RunCLIInDir(projectDir, "sync", "-p", "agents")
	result.AssertSuccess(t)

	// Backup project agents
	result = sb.RunCLIInDir(projectDir, "backup", "-p", "agents")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Backed up agents of 1 target")
	result.AssertAnyOutputContains(t, "skillshare restore agents <target> -p")
	result.AssertOutputNotContains(t, "skillshare restore <target>")

	// Verify backup was created under .skillshare/backups/
	backupDir := filepath.Join(projectDir, ".skillshare", "backups")
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		t.Fatalf("expected backup dir at %s: %v", backupDir, err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one backup timestamp directory")
	}
}

func TestBackup_Agents_ProjectMode_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectDir := setupProjectWithAgents(t, sb)
	sb.RunCLIInDir(projectDir, "sync", "-p", "agents")

	result := sb.RunCLIInDir(projectDir, "backup", "-p", "agents", "--dry-run")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Dry run")

	// Backup dir should NOT exist
	backupDir := filepath.Join(projectDir, ".skillshare", "backups")
	if _, err := os.Stat(backupDir); !os.IsNotExist(err) {
		t.Fatal("backup dir should not exist in dry run mode")
	}
}

func TestBackup_Agents_ProjectMode_RestoreRoundTrip(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectDir := setupProjectWithAgents(t, sb)

	// A local agent that only exists in the target — this is what a backup
	// protects. Synced agents are symlinks into the source and are recreated
	// by `sync`, so they are deliberately not backed up (issue #252).
	claudeAgents := filepath.Join(projectDir, ".claude", "agents")
	localPath := filepath.Join(claudeAgents, "local-helper.md")
	sb.WriteFile(localPath, "# Local helper")

	// Sync → backup
	sb.RunCLIInDir(projectDir, "sync", "-p", "agents")
	sb.RunCLIInDir(projectDir, "backup", "-p", "agents")

	// Verify agent symlink exists
	linkPath := filepath.Join(claudeAgents, "tutor.md")
	if _, err := os.Lstat(linkPath); err != nil {
		t.Fatalf("expected agent symlink at %s", linkPath)
	}

	// Delete the local agent from target
	if err := os.Remove(localPath); err != nil {
		t.Fatalf("remove local agent: %v", err)
	}

	// Restore
	result := sb.RunCLIInDir(projectDir, "restore", "-p", "agents", "claude", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Restored")

	// Verify the local agent is back
	if _, err := os.Stat(localPath); err != nil {
		t.Fatalf("expected restored agent at %s: %v", localPath, err)
	}
}

func TestRestore_Agents_SkillsProjectModeRejected(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")

	// Skills restore in project mode should still be rejected
	result := sb.RunCLI("restore", "-p", "claude")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not supported in project mode")
}

func assertBackupCommandStatus(t *testing.T, sb *testutil.Sandbox, cmd, wantStatus string) {
	t.Helper()
	logRes := sb.RunCLI("log", "-g", "--json")
	logRes.AssertSuccess(t)
	line := strings.TrimSpace(strings.SplitN(strings.TrimSpace(logRes.Stdout), "\n", 2)[0])
	if line == "" {
		t.Fatal("expected at least one oplog entry")
	}
	var entry struct {
		Cmd     string `json:"cmd"`
		Status  string `json:"status"`
		Message string `json:"msg"`
	}
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		t.Fatalf("unmarshal oplog line %q: %v", line, err)
	}
	if entry.Cmd != cmd || entry.Status != wantStatus {
		t.Fatalf("oplog entry = %+v, want cmd=%s status=%s", entry, cmd, wantStatus)
	}
	if wantStatus == "error" && entry.Message == "" {
		t.Fatalf("expected non-empty error message in oplog entry %+v", entry)
	}
}

func TestBackup_FailsAndLogsErrorWhenBackupDirObstructed(t *testing.T) {
	t.Run("global_skills", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()

		targetPath := sb.CreateTarget("claude")
		sb.WriteFile(filepath.Join(targetPath, "local-skill", "SKILL.md"), "# Local")
		sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + targetPath + "\n")

		// Obstruct the backup directory with a regular file.
		obstruct := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")
		if err := os.RemoveAll(obstruct); err != nil {
			t.Fatalf("remove pre-created backups dir: %v", err)
		}
		sb.WriteFile(obstruct, "reserved")

		res := sb.RunCLI("backup", "claude", "-g")
		res.AssertFailure(t)
		res.AssertAnyOutputContains(t, "1 failed")
		assertBackupCommandStatus(t, sb, "backup", "error")
	})

	t.Run("global_agents", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()

		claudeAgents := createAgentTarget(t, sb, "claude")
		sb.WriteFile(filepath.Join(claudeAgents, "notes.md"), "notes")
		sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    skills:\n      path: " + sb.CreateTarget("claude") + "\n    agents:\n      path: " + claudeAgents + "\n")

		obstruct := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")
		if err := os.RemoveAll(obstruct); err != nil {
			t.Fatalf("remove pre-created backups dir: %v", err)
		}
		sb.WriteFile(obstruct, "reserved")

		res := sb.RunCLI("backup", "agents", "claude", "-g")
		res.AssertFailure(t)
		res.AssertAnyOutputContains(t, "1 failed")
		assertBackupCommandStatus(t, sb, "backup", "error")
	})

	t.Run("project_agents", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()

		projectDir := setupProjectWithAgents(t, sb)
		sb.WriteFile(filepath.Join(projectDir, ".claude", "agents", "notes.md"), "notes")
		obstruct := filepath.Join(projectDir, ".skillshare", "backups")
		if err := os.RemoveAll(obstruct); err != nil {
			t.Fatalf("remove pre-created project backups dir: %v", err)
		}
		sb.WriteFile(obstruct, "reserved")

		res := sb.RunCLIInDir(projectDir, "backup", "agents", "claude", "-p")
		res.AssertFailure(t)
		res.AssertAnyOutputContains(t, "1 failed")
	})
}

func TestRestore_All_Scope(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	project := setupProjectWithAgents(t, sb)
	skills, agents := setupClaudeBackupTargets(t, sb)
	skill := filepath.Join(skills, "local", "SKILL.md")
	agent := filepath.Join(agents, "helper.md")
	local := filepath.Join(project, ".claude", "agents", "helper.md")
	sb.WriteFile(skill, "# Skill")
	sb.WriteFile(agent, "# Global")
	sb.WriteFile(local, "# Project")
	sb.RunCLI("backup", "--all", "claude", "-g").AssertSuccess(t)
	sb.RunCLIInDir(project, "backup", "--all", "claude", "-p").AssertSuccess(t)
	for _, path := range []string{skill, agent, local} {
		sb.WriteFile(path, "# Changed")
	}

	sb.RunCLIInDir(project, "restore", "--all", "claude", "-p", "--force").AssertSuccess(t)
	if got := sb.ReadFile(local); got != "# Project" {
		t.Errorf("project agent after project restore = %q", got)
	}
	if sb.ReadFile(skill) != "# Changed" || sb.ReadFile(agent) != "# Changed" {
		t.Error("project restore changed global files")
	}

	preview := sb.RunCLIInDir(project, "restore", "--all", "claude", "-g", "--dry-run", "--force")
	preview.AssertSuccess(t)
	preview.AssertAnyOutputContains(t, "Would restore claude ")
	preview.AssertAnyOutputContains(t, "Would restore claude-agents")
	if strings.Count(preview.Stdout, "nothing was written") != 1 {
		t.Errorf("expected one dry run footer: %s", preview.Stdout)
	}
	if sb.ReadFile(skill) != "# Changed" || sb.ReadFile(agent) != "# Changed" {
		t.Error("dry run changed global files")
	}

	sb.RunCLIInDir(project, "restore", "--all", "claude", "-g", "--force").AssertSuccess(t)
	if sb.ReadFile(skill) != "# Skill" || sb.ReadFile(agent) != "# Global" {
		t.Error("global restore did not restore both skills and agents")
	}

	const timestamp = "2024-01-01_12-00-00"
	snapshot := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups", timestamp)
	sb.WriteFile(filepath.Join(snapshot, "claude", "local", "SKILL.md"), "# Earlier skill")
	sb.WriteFile(filepath.Join(snapshot, "claude-agents", "helper.md"), "# Earlier agent")
	sb.RunCLIInDir(project, "restore", "--all", "claude", "-g", "--from", timestamp, "--force").AssertSuccess(t)
	if sb.ReadFile(skill) != "# Earlier skill" || sb.ReadFile(agent) != "# Earlier agent" {
		t.Error("global restore did not use the requested snapshot for both resources")
	}
}

func TestRestore_All_NoAgents(t *testing.T) {
	for _, name := range []string{"codex", "claude"} {
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			skills := sb.CreateTarget(name)
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  " + name + ":\n    path: " + skills + "\n")
			const ts = "2024-01-01_12-00-00"
			sb.WriteFile(filepath.Join(sb.Home, ".local", "share", "skillshare", "backups", ts, name, "local", "SKILL.md"), "# Saved")
			skill := filepath.Join(skills, "local", "SKILL.md")
			for _, extra := range [][]string{nil, {"--from", ts}} {
				sb.WriteFile(skill, "# Changed")
				args := append([]string{"restore", "--all", name, "-g", "--force"}, extra...)
				preview := sb.RunCLI(append(args, "--dry-run")...)
				preview.AssertSuccess(t)
				preview.AssertAnyOutputContains(t, "nothing to restore")
				result := sb.RunCLI(args...)
				result.AssertSuccess(t)
				result.AssertAnyOutputContains(t, "nothing to restore")
				if sb.ReadFile(skill) != "# Saved" {
					t.Error("skills were not restored")
				}
				assertBackupCommandStatus(t, sb, "restore", "ok")
			}
			sb.RunCLI("restore", "agents", name, "-g", "--force").AssertFailure(t)
		})
	}
}

// A target whose skills are all synced links has only its agents backed up.
func TestRestore_All_NoSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	_, agents := setupClaudeBackupTargets(t, sb)
	agent := filepath.Join(agents, "helper.md")
	sb.WriteFile(agent, "# Changed")

	none := sb.RunCLI("restore", "--all", "claude", "-g", "--force")
	none.AssertFailure(t)
	none.AssertAnyOutputContains(t, "no backup found for target 'claude'")

	const ts = "2024-01-01_12-00-00"
	sb.WriteFile(filepath.Join(sb.Home, ".local", "share", "skillshare", "backups", ts, "claude-agents", "helper.md"), "# Saved")
	for _, extra := range [][]string{nil, {"--from", ts}} {
		sb.WriteFile(agent, "# Changed")
		args := append([]string{"restore", "--all", "claude", "-g", "--force"}, extra...)
		preview := sb.RunCLI(append(args, "--dry-run")...)
		preview.AssertSuccess(t)
		preview.AssertAnyOutputContains(t, "Skills for claude: nothing to restore")
		preview.AssertAnyOutputContains(t, "Would restore claude-agents")
		result := sb.RunCLI(args...)
		result.AssertSuccess(t)
		result.AssertAnyOutputContains(t, "Skills for claude: nothing to restore")
		if sb.ReadFile(agent) != "# Saved" {
			t.Error("agents were not restored")
		}
		assertBackupCommandStatus(t, sb, "restore", "ok")
	}
	sb.RunCLI("restore", "claude", "-g", "--force").AssertFailure(t)
	sb.RunCLI("restore", "--all", "claude", "-g", "--force", "--from", "2023-01-01_12-00-00").AssertFailure(t)
}

func TestRestore_All_Collision(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	skills, agents := setupClaudeBackupTargets(t, sb)
	other := sb.CreateTarget("claude-agents")
	sb.RunCLI("target", "add", "claude-agents", other, "-g").AssertSuccess(t)
	skill := filepath.Join(skills, "local", "SKILL.md")
	agent := filepath.Join(agents, "helper.md")
	sb.WriteFile(skill, "# Saved")
	sb.WriteFile(agent, "# Keep")
	sb.WriteFile(filepath.Join(other, "other", "SKILL.md"), "# Other")
	sb.RunCLI("backup", "-g").AssertSuccess(t)
	dropBackupRecords(t, sb)
	sb.WriteFile(skill, "# Changed")
	for _, extra := range [][]string{{"--dry-run"}, nil} {
		result := sb.RunCLI(append([]string{"restore", "--all", "claude", "-g", "--force"}, extra...)...)
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "conflicts with skills target")
	}
	assertBackupCommandStatus(t, sb, "restore", "error")
	if sb.ReadFile(skill) != "# Saved" || sb.ReadFile(agent) != "# Keep" {
		t.Error("expected only skills to be restored")
	}
}

// dropBackupRecords turns every backup into one made before backups said what they hold.
func dropBackupRecords(t *testing.T, sb *testutil.Sandbox) {
	t.Helper()
	records, _ := filepath.Glob(filepath.Join(sb.Home, ".local", "share", "skillshare", "backups", "*", ".*.origin.json"))
	if len(records) == 0 {
		t.Fatal("no backup has a record")
	}
	for _, path := range records {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
}

// Regression for #1451: the agents of claude and the skills of a target named
// claude-agents are saved under one name.
func TestRestore_SharedBackupName(t *testing.T) {
	setup := func(t *testing.T) (sb *testutil.Sandbox, skill, agent string) {
		sb = testutil.NewSandbox(t)
		t.Cleanup(sb.Cleanup)
		_, agents := setupClaudeBackupTargets(t, sb)
		other := sb.CreateTarget("claude-agents")
		sb.RunCLI("target", "add", "claude-agents", other, "-g").AssertSuccess(t)
		skill, agent = filepath.Join(other, "mine", "SKILL.md"), filepath.Join(agents, "writer.md")
		sb.WriteFile(skill, "# Skill")
		sb.WriteFile(agent, "# Agent")
		return sb, skill, agent
	}

	t.Run("agents backup is not used for skills", func(t *testing.T) {
		sb, skill, _ := setup(t)
		sb.RunCLI("backup", "agents", "claude", "-g").AssertSuccess(t)
		for _, args := range [][]string{{"claude-agents", "--dry-run"}, {"claude-agents"}, {"--all", "claude-agents"}} {
			result := sb.RunCLI(append([]string{"restore", "-g", "--force", "--yes"}, args...)...)
			result.AssertFailure(t)
			result.AssertAnyOutputContains(t, "no backup found")
		}
		snapshots, _ := filepath.Glob(filepath.Join(sb.Home, ".local", "share", "skillshare", "backups", "*", "claude-agents"))
		if len(snapshots) != 1 {
			t.Fatalf("snapshots = %v, want one", snapshots)
		}
		stamp := filepath.Base(filepath.Dir(snapshots[0]))
		result := sb.RunCLI("restore", "claude-agents", "-g", "--force", "--yes", "--from", stamp)
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "holds the agents of claude, not the skills of claude-agents")
		if got := sb.ReadFile(skill); got != "# Skill" {
			t.Errorf("skill = %q", got)
		}
	})

	t.Run("skills backup is not used for agents after its target is removed", func(t *testing.T) {
		sb, _, agent := setup(t)
		sb.RunCLI("backup", "claude-agents", "-g").AssertSuccess(t)
		sb.RunCLI("target", "remove", "claude-agents", "-g").AssertSuccess(t)
		result := sb.RunCLI("restore", "agents", "claude", "-g", "--force", "--yes")
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "no backup found")
		if got := sb.ReadFile(agent); got != "# Agent" {
			t.Errorf("agent = %q", got)
		}
		sb.RunCLI("backup", "--list", "-g").AssertAnyOutputContains(t, "claude-agents (skills)")
	})

	t.Run("backup from an older version is refused in both directions", func(t *testing.T) {
		sb, skill, agent := setup(t)
		sb.RunCLI("backup", "agents", "claude", "-g").AssertSuccess(t)
		dropBackupRecords(t, sb)
		for _, args := range [][]string{{"claude-agents"}, {"claude-agents", "--dry-run"}, {"agents", "claude"}} {
			result := sb.RunCLI(append([]string{"restore"}, append(args, "-g", "--force", "--yes")...)...)
			result.AssertFailure(t)
			result.AssertAnyOutputContains(t, "does not say which of them it holds")
		}
		if sb.ReadFile(skill) != "# Skill" || sb.ReadFile(agent) != "# Agent" {
			t.Error("a refused restore changed files")
		}
	})
}

// Every command that saves agents has to say so, or its backup cannot be restored.
func TestRestore_AgentsSavedByOtherCommands(t *testing.T) {
	t.Run("target remove", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		skills, agents := setupClaudeBackupTargets(t, sb)
		agent := filepath.Join(agents, "writer.md")
		sb.WriteFile(agent, "# Saved")
		sb.RunCLI("target", "remove", "claude", "-g").AssertSuccess(t)
		sb.RunCLI("target", "add", "claude", skills, "-g").AssertSuccess(t)
		sb.WriteFile(agent, "# Changed")
		sb.RunCLI("restore", "agents", "claude", "-g", "--force").AssertSuccess(t)
		if got := sb.ReadFile(agent); got != "# Saved" {
			t.Errorf("agent = %q, want the saved one", got)
		}
	})
	t.Run("sync agents in a project", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		project := setupProjectWithAgents(t, sb)
		agent := filepath.Join(project, ".claude", "agents", "local.md")
		sb.WriteFile(agent, "# Saved")
		sb.RunCLIInDir(project, "sync", "agents", "-p").AssertSuccess(t)
		sb.WriteFile(agent, "# Changed")
		sb.RunCLIInDir(project, "restore", "agents", "claude", "-p", "--force").AssertSuccess(t)
		if got := sb.ReadFile(agent); got != "# Saved" {
			t.Errorf("agent = %q, want the saved one", got)
		}
	})
}

// A target without an agents folder has no agents backup to be confused with.
func TestRestore_OldBackupOfPlainAgentsName(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	for _, name := range []string{"work", "work-agents"} {
		sb.RunCLI("target", "add", name, sb.CreateTarget(name), "-g").AssertSuccess(t)
	}
	skill := filepath.Join(sb.Home, ".work-agents", "skills", "mine", "SKILL.md")
	sb.WriteFile(skill, "# Saved")
	sb.RunCLI("backup", "work-agents", "-g").AssertSuccess(t)
	dropBackupRecords(t, sb)
	sb.WriteFile(skill, "# Changed")
	sb.RunCLI("restore", "work-agents", "-g", "--force").AssertSuccess(t)
	if got := sb.ReadFile(skill); got != "# Saved" {
		t.Errorf("skill = %q, want the saved one", got)
	}
}

// Regression for #1451: a project name used again for another folder.
func TestRestore_FromAnotherFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	one, two := filepath.Join(sb.Home, "one"), filepath.Join(sb.Home, "two")
	sb.WriteFile(filepath.Join(one, ".claude", "agents", "one.md"), "# One")
	twoAgent := filepath.Join(two, ".claude", "agents", "two.md")
	sb.WriteFile(twoAgent, "# Two")
	sb.RunCLI("project", "add", one, "--name", "app", "--target", "claude", "--agents").AssertSuccess(t)
	sb.RunCLI("backup", "agents", "app@claude", "-g").AssertSuccess(t)
	sb.RunCLI("project", "edit", "app", "--name", "old").AssertSuccess(t)
	sb.RunCLI("project", "add", two, "--name", "app", "--target", "claude", "--agents").AssertSuccess(t)

	restore := []string{"restore", "--all", "app@claude", "-g", "--force"}
	refused := sb.RunCLI(restore...)
	refused.AssertFailure(t)
	refused.AssertAnyOutputContains(t, filepath.Join("one", ".claude", "agents"))
	refused.AssertAnyOutputContains(t, "--yes")
	preview := sb.RunCLI(append(restore, "--dry-run")...)
	preview.AssertSuccess(t)
	preview.AssertAnyOutputContains(t, "was made from another folder")
	if got := sb.ReadFile(twoAgent); got != "# Two" {
		t.Fatalf("two.md = %q before the restore was confirmed", got)
	}

	sb.RunCLI(append(restore, "-y")...).AssertSuccess(t)
	if got := sb.ListDir(filepath.Dir(twoAgent)); len(got) != 1 || got[0] != "one.md" {
		t.Errorf("confirmed restore left %v, want one.md", got)
	}
}

func TestRestore_TargetPathChanged(t *testing.T) {
	t.Run("skills", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		one, two := filepath.Join(sb.Home, "one"), filepath.Join(sb.Home, "two")
		sb.WriteFile(filepath.Join(one, "a", "SKILL.md"), "# One")
		sb.WriteFile(filepath.Join(two, "b", "SKILL.md"), "# Two")
		config := func(path string) {
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  work:\n    skills:\n      path: " + path + "\n")
		}
		config(one)
		sb.RunCLI("backup", "work", "-g").AssertSuccess(t)
		config(two)
		sb.RunCLI("restore", "work", "-g", "--force").AssertFailure(t)
		if got := sb.ListDir(two); len(got) != 1 || got[0] != "b" {
			t.Fatalf("the refused restore left %v", got)
		}
		sb.RunCLI("restore", "work", "-g", "--force", "--yes").AssertSuccess(t)
		if got := sb.ListDir(two); len(got) != 1 || got[0] != "a" {
			t.Errorf("the confirmed restore left %v, want a", got)
		}
	})
	t.Run("project agents", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		project := setupProjectWithAgents(t, sb)
		sb.WriteFile(filepath.Join(project, ".claude", "agents", "local.md"), "# Saved")
		sb.RunCLIInDir(project, "backup", "agents", "claude", "-p").AssertSuccess(t)
		config := filepath.Join(project, ".skillshare", "config.yaml")
		sb.WriteFile(config, strings.ReplaceAll(sb.ReadFile(config), ".claude/agents", ".claude/other"))
		sb.WriteFile(filepath.Join(project, ".claude", "other", "mine.md"), "# Mine")
		restore := []string{"restore", "agents", "claude", "-p", "--force"}
		sb.RunCLIInDir(project, restore...).AssertFailure(t)
		sb.RunCLIInDir(project, append(restore, "--yes")...).AssertSuccess(t)
		if got := sb.ListDir(filepath.Join(project, ".claude", "other")); len(got) != 1 || got[0] != "local.md" {
			t.Errorf("the confirmed restore left %v, want local.md", got)
		}
	})
}

func TestRestore_Agents_DryRun(t *testing.T) {
	for _, mode := range []string{"-g", "-p"} {
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()

			dir, backups, _, local := setupJSONBackup(t, sb, mode == "-p")

			preview := func(flags ...string) *testutil.Result {
				args := []string{"restore", "agents", "claude", mode, "--dry-run"}
				return sb.RunCLIInDir(dir, append(args, flags...)...)
			}
			result := preview("--force")
			result.AssertFailure(t)
			result.AssertAnyOutputContains(t, "no backup found for target 'claude-agents'")

			const older = "2025-01-01_00-00-00"
			const latest = "2025-01-02_00-00-00"
			for _, stamp := range []string{older, latest} {
				sb.WriteFile(filepath.Join(backups, stamp, "claude-agents", filepath.Base(local)), stamp)
			}
			past := time.Now().Add(-time.Hour)
			if err := os.Chtimes(filepath.Join(backups, older), past, past); err != nil {
				t.Fatal(err)
			}

			result = preview("--force", "--from", "2025-01-03_00-00-00")
			result.AssertFailure(t)
			result.AssertAnyOutputContains(t, "backup not found")
			result = preview()
			result.AssertSuccess(t)
			result.AssertAnyOutputContains(t, "restore needs --force")
			result.AssertAnyOutputContains(t, "Would restore claude-agents from the latest backup, "+latest)

			result = preview("--force")
			result.AssertSuccess(t)
			result.AssertAnyOutputContains(t, "Would restore claude-agents from the latest backup, "+latest)
			result = preview("--force", "--from", older)
			result.AssertSuccess(t)
			result.AssertAnyOutputContains(t, "Would restore claude-agents from backup "+older)
			if got := sb.ReadFile(local); got != backupLocalText {
				t.Fatalf("preview changed local agent to %q", got)
			}
		})
	}
}

func TestBackup_Agents_ProjectMode_DeleteAndOplogScope(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectDir := setupProjectWithAgents(t, sb)
	sb.WriteFile(
		filepath.Join(projectDir, ".claude", "agents", "local-helper.md"),
		"# Local project agent",
	)

	// Create a project agent backup using auto-resolved project scope.
	result := sb.RunCLIInDir(projectDir, "backup", "agents", "claude")
	result.AssertSuccess(t)

	projectBackupRoot := filepath.Join(projectDir, ".skillshare", "backups")
	entries, err := os.ReadDir(projectBackupRoot)
	if err != nil {
		t.Fatalf("read project backup dir %s: %v", projectBackupRoot, err)
	}
	var stamp string
	for _, entry := range entries {
		if entry.IsDir() {
			stamp = entry.Name()
			break
		}
	}
	if stamp == "" {
		t.Fatalf("expected a project backup timestamp directory in %s, got entries %v", projectBackupRoot, entries)
	}

	// Seed a global backup with the exact same timestamp to ensure --delete
	// targets the project scope rather than the global snapshot.
	globalSnapshotFile := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups", stamp, "claude", "notes", "SKILL.md")
	sb.WriteFile(globalSnapshotFile, "# Global skill backup")

	// Verify dry-run preview selects the project agent snapshot, not the global one.
	dryRun := sb.RunCLIInDir(projectDir, "backup", "agents", "--delete", stamp, "--dry-run")
	dryRun.AssertSuccess(t)
	dryRun.AssertAnyOutputContains(t, "claude-agents")

	// Delete the listed project agent snapshot.
	del := sb.RunCLIInDir(projectDir, "backup", "agents", "--delete", stamp)
	del.AssertSuccess(t)
	del.AssertAnyOutputContains(t, "Deleted backup "+stamp)

	// Project snapshot must be gone; global snapshot with the same timestamp must survive.
	if _, err := os.Stat(filepath.Join(projectBackupRoot, stamp)); !os.IsNotExist(err) {
		t.Fatalf("expected project backup %s to be deleted, stat err=%v", stamp, err)
	}
	if _, err := os.Stat(globalSnapshotFile); err != nil {
		t.Fatalf("expected global backup %s to remain intact: %v", globalSnapshotFile, err)
	}

	// Project oplog should record both backup creation and deletion, while global oplog has neither.
	projLog := sb.RunCLIInDir(projectDir, "log", "-p", "--cmd", "backup", "--json")
	projLog.AssertSuccess(t)
	projLog.AssertAnyOutputContains(t, `"cmd":"backup"`)
	projLog.AssertAnyOutputContains(t, `"action":"delete"`)

	globalLog := sb.RunCLIInDir(projectDir, "log", "-g", "--cmd", "backup", "--json")
	globalLog.AssertSuccess(t)
	globalLog.AssertOutputNotContains(t, stamp)
	globalLog.AssertOutputNotContains(t, `"target":"claude"`)
}
