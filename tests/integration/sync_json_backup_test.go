//go:build !online

package integration

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

const (
	backupSharedText = "---\nname: review\ndescription: Review\n---\nshared"
	backupLocalText  = "---\nname: review\ndescription: Review\n---\nwritten by hand"
)

// setupJSONBackup makes a skill and an agent that both exist in the source and,
// with other text, as real files in claude. It returns the project directory in
// project mode, the backup directory, and the two local files.
func setupJSONBackup(t *testing.T, sb *testutil.Sandbox, project bool) (dir, backups, skill, agent string) {
	t.Helper()
	if project {
		dir = sb.SetupProjectDir("claude")
		sb.CreateProjectSkill(dir, "review", map[string]string{"SKILL.md": backupSharedText})
		sb.WriteFile(filepath.Join(dir, ".skillshare", "agents", "review.md"), backupSharedText)
		backups = filepath.Join(dir, ".skillshare", "backups")
		skill = filepath.Join(dir, ".claude", "skills", "review", "SKILL.md")
		agent = filepath.Join(dir, ".claude", "agents", "review.md")
	} else {
		dir = sb.Home
		sb.CreateSkill("review", map[string]string{"SKILL.md": backupSharedText})
		createAgentSource(t, sb, map[string]string{"review.md": backupSharedText})
		skills, agents := sb.CreateTarget("claude"), createAgentTarget(t, sb, "claude")
		sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    skills:\n      path: " + skills + "\n    agents:\n      path: " + agents + "\n")
		backups = filepath.Join(sb.Home, ".local", "share", "skillshare", "backups")
		skill = filepath.Join(skills, "review", "SKILL.md")
		agent = filepath.Join(agents, "review.md")
	}
	sb.WriteFile(skill, backupLocalText)
	sb.WriteFile(agent, backupLocalText)
	return dir, backups, skill, agent
}

// A forced sync replaces local files, so --json must save them first, as text output does (#1458).
func TestSync_JSONForceBacksUpLocalFiles(t *testing.T) {
	tests := []struct {
		name          string
		project       bool
		args          []string
		skill, agents bool // which snapshots must hold the local text
	}{
		{"global skills", false, []string{"sync", "-g"}, true, true},
		{"global agents", false, []string{"sync", "agents", "-g"}, false, true},
		{"global all", false, []string{"sync", "--all", "-g"}, true, true},
		{"project agents", true, []string{"sync", "agents", "-p"}, false, true},
		{"project all", true, []string{"sync", "--all", "-p"}, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			dir, backups, _, _ := setupJSONBackup(t, sb, tt.project)

			preview := sb.RunCLIInDir(dir, append(tt.args, "--force", "--json", "--dry-run")...)
			preview.AssertSuccess(t)
			if got, _ := filepath.Glob(filepath.Join(backups, "*")); len(got) > 0 {
				t.Fatalf("a dry run made backups: %v", got)
			}

			result := sb.RunCLIInDir(dir, append(tt.args, "--force", "--json")...)
			result.AssertSuccess(t)
			if !json.Valid([]byte(result.Stdout)) {
				t.Fatalf("stdout is not JSON:\n%s", result.Stdout)
			}
			for entry, want := range map[string]bool{
				filepath.Join("claude", "review", "SKILL.md"): tt.skill,
				filepath.Join("claude-agents", "review.md"):   tt.agents,
			} {
				got, _ := filepath.Glob(filepath.Join(backups, "*", entry))
				if (len(got) == 1) != want {
					t.Errorf("snapshots of %s = %v, want one: %v", entry, got, want)
				}
				for _, path := range got {
					if text := sb.ReadFile(path); text != backupLocalText {
						t.Errorf("%s holds %q, want the local text", path, text)
					}
				}
			}
		})
	}
}

// Force replaces local files, so a target without a backup is left alone and
// reported as failed. A plain sync keeps local files and only warns (#1987).
func TestSync_FailedBackup(t *testing.T) {
	tests := []struct {
		name          string
		project       bool
		args          []string
		skill, agents bool // which local files a forced sync must keep
	}{
		{"global skills", false, []string{"sync", "-g"}, true, true},
		{"global agents", false, []string{"sync", "agents", "-g"}, false, true},
		{"global all", false, []string{"sync", "--all", "-g"}, true, true},
		{"project agents", true, []string{"sync", "agents", "-p"}, false, true},
		{"project all", true, []string{"sync", "--all", "-p"}, false, true},
	}
	for _, tt := range tests {
		for _, jsonOutput := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s json=%v", tt.name, jsonOutput), func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				dir, backups, skill, agent := setupJSONBackup(t, sb, tt.project)
				if err := os.RemoveAll(backups); err != nil {
					t.Fatal(err)
				}
				sb.WriteFile(backups, "a file where the backup folder belongs")
				args := tt.args
				if jsonOutput {
					args = append(args, "--json")
				}

				plain := sb.RunCLIInDir(dir, args...)
				plain.AssertSuccess(t)
				if jsonOutput {
					var out struct {
						Warnings []string `json:"warnings"`
					}
					if err := json.Unmarshal([]byte(plain.Stdout), &out); err != nil {
						t.Fatalf("parse JSON: %v\n%s", err, plain.Stdout)
					}
					if !strings.Contains(strings.Join(out.Warnings, "\n"), "backup failed for claude-agents") {
						t.Errorf("warnings = %q, want the failed backup of claude-agents", out.Warnings)
					}
				}

				forced := sb.RunCLIInDir(dir, append(args, "--force")...)
				forced.AssertFailure(t)
				forced.AssertAnyOutputContains(t, "backup failed and force replaces local files")
				if jsonOutput && !json.Valid([]byte(forced.Stdout)) {
					t.Errorf("stdout is not JSON:\n%s", forced.Stdout)
				}
				for path, keep := range map[string]bool{skill: tt.skill, agent: tt.agents} {
					if keep && sb.ReadFile(path) != backupLocalText {
						t.Errorf("%s was replaced without a backup", path)
					}
				}
			})
		}
	}
}

func TestSync_ForcePreviewDetectsUnreadableBackup(t *testing.T) {
	for _, kind := range []string{"skills", "agents"} {
		t.Run(kind, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			dir, backups, skill, agent := setupJSONBackup(t, sb, false)
			args := []string{"sync", "-g", "--force"}
			local := skill
			folder := filepath.Dir(filepath.Dir(skill))
			if kind == "agents" {
				args = append(args, "agents")
				local = agent
				folder = filepath.Dir(agent)
			}
			blocked := filepath.Join(folder, "unreadable.txt")
			sb.WriteFile(blocked, "local")
			if err := os.Chmod(blocked, 0); err != nil {
				t.Fatal(err)
			}
			defer os.Chmod(blocked, 0600)
			if _, err := os.ReadFile(blocked); !os.IsPermission(err) {
				t.Skip("requires a user without permission to read the file")
			}
			before := treeSnapshot(t, backups)
			for _, flags := range [][]string{{"--dry-run"}, {"--dry-run", "--json"}, {"--json"}} {
				result := sb.RunCLIInDir(dir, append(args, flags...)...)
				result.AssertFailure(t)
				result.AssertAnyOutputContains(t, "backup failed and force replaces local files")
				if flags[0] == "--dry-run" {
					assertTreeUnchanged(t, before, backups)
				}
				if sb.ReadFile(local) != backupLocalText {
					t.Fatal("sync replaced local file without a backup")
				}
			}
		})
	}
}
