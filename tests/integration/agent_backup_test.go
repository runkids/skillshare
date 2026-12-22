//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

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

func TestBackup_All_BacksUpSkillsAndAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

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
	sb.WriteFile(filepath.Join(claudeSkills, "local-skill", "SKILL.md"), "# Local skill")
	sb.WriteFile(filepath.Join(claudeAgents, "local-helper.md"), "# Local helper")
	backupDir := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")

	preview := sb.RunCLI("backup", "--all", "--dry-run", "-g")
	preview.AssertSuccess(t)
	preview.AssertRowContains(t, "claude-agents", "would back up")
	if entries := sb.ListDir(backupDir); len(entries) != 0 {
		t.Fatalf("dry run created backup entries: %v", entries)
	}

	sb.RunCLI("backup", "--all", "-g").AssertSuccess(t)
	skills, _ := filepath.Glob(filepath.Join(backupDir, "*", "claude", "local-skill", "SKILL.md"))
	if len(skills) != 1 {
		t.Fatalf("expected one skills backup, found %v", skills)
	}
	snapshot := filepath.Dir(filepath.Dir(filepath.Dir(skills[0])))
	if _, err := os.Stat(filepath.Join(snapshot, "claude-agents", "local-helper.md")); err != nil {
		t.Errorf("expected the agent backup in the same snapshot: %v", err)
	}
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
	assertLatestBackupLogStatus(t, sb, "error")
	agents, _ := filepath.Glob(filepath.Join(sb.Home, ".local", "share", "skillshare", "backups", "*", "claude-agents", "local-helper.md"))
	if len(agents) != 1 {
		t.Errorf("expected the agent backup despite the skills failure, found %v", agents)
	}
}

func TestBackup_All_SavesBothCollidingEntries(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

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
	skills := sb.CreateTarget("claude-agents")
	sb.RunCLI("target", "add", "claude-agents", skills, "-g").AssertSuccess(t)
	sb.WriteFile(filepath.Join(skills, "local-skill", "SKILL.md"), "# Local skill")
	sb.WriteFile(filepath.Join(claudeAgents, "local-helper.md"), "# Local helper")

	sb.RunCLI("backup", "--all", "-g").AssertSuccess(t)
	list := sb.RunCLI("backup", "--list", "-g")
	list.AssertSuccess(t)
	list.AssertAnyOutputContains(t, "claude-agents")
	list.AssertOutputNotContains(t, "claude-agents.skills")
	list.AssertAnyOutputContains(t, "claude agents")
	sb.RunCLI("restore", "agents", "claude", "--force", "-g").AssertSuccess(t)
	sb.RunCLI("restore", "claude-agents", "--force", "-g").AssertSuccess(t)
	if !sb.FileExists(filepath.Join(skills, "local-skill", "SKILL.md")) || !sb.FileExists(filepath.Join(claudeAgents, "local-helper.md")) {
		t.Fatal("restore mixed up skills and agents")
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
	projectBackups, _ := filepath.Glob(filepath.Join(projectDir, ".skillshare", "backups", "*", "*"))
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

func assertLatestBackupLogStatus(t *testing.T, sb *testutil.Sandbox, wantStatus string) {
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
	if entry.Cmd != "backup" || entry.Status != wantStatus {
		t.Fatalf("oplog entry = %+v, want cmd=backup status=%s", entry, wantStatus)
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
		assertLatestBackupLogStatus(t, sb, "error")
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
		assertLatestBackupLogStatus(t, sb, "error")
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

func TestRestore_Agents_SkipsAnotherAccountsSkills(t *testing.T) {
	for _, kind := range []string{"current", "legacy"} {
		t.Run(kind, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			agents := filepath.Join(sb.Home, ".claude", "agents")
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    skills:\n      path: " + sb.CreateTarget("claude") + "\n    agents:\n      path: " + agents + "\n")
			account := filepath.Join(sb.Home, ".claude-agents")
			sb.RunCLI("target", "add", "claude-agents", "--agent", "claude", "--config-dir", account, "-g").AssertSuccess(t)
			skill := filepath.Join(account, "skills", "notes", "SKILL.md")
			root := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")
			const ts = "2025-01-02_00-00-00"
			if kind == "current" {
				sb.WriteFile(skill, "# Notes")
				sb.RunCLI("backup", "claude-agents", "-g").AssertSuccess(t)
				if err := os.Remove(skill); err != nil {
					t.Fatal(err)
				}
			} else {
				sb.WriteFile(filepath.Join(root, ts, "claude-agents", "notes", "SKILL.md"), "# Notes")
				sb.RunCLI("restore", "agents", "claude", "--from", ts, "--force", "-g").AssertFailure(t)
			}
			result := sb.RunCLI("restore", "agents", "claude", "-g")
			result.AssertFailure(t)
			result.AssertAnyOutputContains(t, "no backup found")
			if sb.FileExists(filepath.Join(agents, "notes")) {
				t.Fatal("skills restored into agents")
			}
			sb.RunCLI("restore", "claude-agents", "--force", "-g").AssertSuccess(t)
			if !sb.FileExists(skill) {
				t.Fatal("missing restored skill")
			}
			if kind == "legacy" {
				sb.WriteFile(filepath.Join(root, "2025-01-01_00-00-00", "claude-agents", "helper.md"), "# Helper")
				sb.RunCLI("restore", "agents", "claude", "--force", "-g").AssertSuccess(t)
				if !sb.FileExists(filepath.Join(agents, "helper.md")) {
					t.Fatal("missing older agent")
				}
			}
		})
	}
}
