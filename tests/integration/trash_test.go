//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestTrash_List_Empty(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("trash", "list")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "empty")
}

func TestTrash_List_ShowsItems(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("list-skill", map[string]string{"SKILL.md": "# List"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Uninstall to populate trash
	sb.RunCLI("uninstall", "list-skill", "--force")

	result := sb.RunCLI("trash", "list")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "list-skill")
	result.AssertAnyOutputContains(t, "1 item")
}

func TestTrash_Restore_Success(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("restore-me", map[string]string{"SKILL.md": "# Restore Me"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Uninstall
	sb.RunCLI("uninstall", "restore-me", "--force")

	// Verify gone from source
	if sb.FileExists(filepath.Join(sb.SourcePath, "restore-me")) {
		t.Fatal("skill should be in trash, not source")
	}

	// Restore
	result := sb.RunCLI("trash", "restore", "restore-me")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "✓ Restore")

	// Should be back in source
	if !sb.FileExists(filepath.Join(sb.SourcePath, "restore-me", "SKILL.md")) {
		t.Error("skill should be restored to source")
	}

	// Trash should be empty now
	trashDir := filepath.Join(sb.Home, ".local", "share", "skillshare", "trash")
	entries, _ := os.ReadDir(trashDir)
	if len(entries) != 0 {
		t.Errorf("trash should be empty after restore, has %d entries", len(entries))
	}
}

// Regression for #679: a remote install restored from the trash keeps its
// source instead of coming back as a local skill.
func TestTrash_Restore_KeepsRemoteSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)
	repoPath := filepath.Join(sb.Root, "remote")
	os.MkdirAll(filepath.Join(repoPath, "skills", "remote-skill"), 0755)
	os.WriteFile(filepath.Join(repoPath, "skills", "remote-skill", "SKILL.md"), []byte("---\nname: remote-skill\n---\n# Remote"), 0644)
	initGitRepo(t, repoPath)
	sb.RunCLI("install", "file://"+repoPath+"//skills/remote-skill").AssertSuccess(t)

	sb.RunCLI("uninstall", "remote-skill", "--force").AssertSuccess(t)
	sb.RunCLI("trash", "restore", "remote-skill").AssertSuccess(t)

	meta := sb.ReadFile(filepath.Join(sb.SourcePath, ".metadata.json"))
	if !strings.Contains(meta, repoPath) {
		t.Errorf("restored skill should keep its source:\n%s", meta)
	}
}

// Project mode also records a remote skill in config.yaml and .gitignore,
// which uninstall drops; restore puts them back.
func TestTrash_Restore_ProjectKeepsConfigAndGitignore(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	repoPath := filepath.Join(sb.Root, "remote")
	os.MkdirAll(filepath.Join(repoPath, "skills", "remote-skill"), 0755)
	os.WriteFile(filepath.Join(repoPath, "skills", "remote-skill", "SKILL.md"), []byte("---\nname: remote-skill\n---\n# Remote"), 0644)
	initGitRepo(t, repoPath)
	sb.RunCLIInDir(projectRoot, "install", "-p", "file://"+repoPath+"//skills/remote-skill").AssertSuccess(t)

	sb.RunCLIInDir(projectRoot, "uninstall", "-p", "remote-skill", "--force").AssertSuccess(t)
	sb.RunCLIInDir(projectRoot, "trash", "restore", "-p", "remote-skill").AssertSuccess(t)

	if cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml")); !strings.Contains(cfg, "name: remote-skill") {
		t.Errorf("config.yaml should declare the restored skill:\n%s", cfg)
	}
	if ignore := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", ".gitignore")); !strings.Contains(ignore, "skills/remote-skill/") {
		t.Errorf(".gitignore should ignore the restored skill:\n%s", ignore)
	}
}

func TestTrash_Restore_NotFound(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("trash", "restore", "nonexistent")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not found in trash")
}

func TestTrash_Delete_Success(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("del-me", map[string]string{"SKILL.md": "# Delete"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Uninstall to populate trash
	sb.RunCLI("uninstall", "del-me", "--force")

	// Verify in trash
	listResult := sb.RunCLI("trash", "list")
	listResult.AssertAnyOutputContains(t, "del-me")

	// Delete permanently
	result := sb.RunCLI("trash", "delete", "del-me")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Permanently deleted")

	// Trash should be empty
	listResult2 := sb.RunCLI("trash", "list")
	listResult2.AssertAnyOutputContains(t, "empty")
}

func TestTrash_Delete_NotFound(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("trash", "delete", "nonexistent")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "not found in trash")
}

func TestTrash_Empty_WithItems(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("empty-a", map[string]string{"SKILL.md": "# A"})
	sb.CreateSkill("empty-b", map[string]string{"SKILL.md": "# B"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	sb.RunCLI("uninstall", "empty-a", "--force")
	sb.RunCLI("uninstall", "empty-b", "--force")

	// Pipe "y" to confirm
	result := sb.RunCLIWithInput("y\n", "trash", "empty")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Emptied trash")
	result.AssertAnyOutputContains(t, "2 item")

	// Trash should be empty
	listResult := sb.RunCLI("trash", "list")
	listResult.AssertAnyOutputContains(t, "empty")
}

func TestTrash_Empty_ForceSkipsConfirm(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("force-a", map[string]string{"SKILL.md": "# A"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)
	sb.RunCLI("uninstall", "force-a", "--force")

	// No input: without --force the confirmation would cancel.
	result := sb.RunCLI("trash", "empty", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Emptied trash: 1 item")
}

func TestTrash_Empty_AlreadyEmpty(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	result := sb.RunCLI("trash", "empty")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "already empty")
}

func TestTrash_List_NoTUI_Flag(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("notui-skill", map[string]string{"SKILL.md": "# NoTUI"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)

	// Uninstall to populate trash
	sb.RunCLI("uninstall", "notui-skill", "--force")

	// --no-tui should be accepted and produce plain text output
	result := sb.RunCLI("trash", "list", "--no-tui")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "notui-skill")
	result.AssertAnyOutputContains(t, "1 item")
}

func TestTrash_Help(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	result := sb.RunCLI("trash", "--help")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "restore")
	result.AssertAnyOutputContains(t, "list")
	result.AssertAnyOutputContains(t, "delete")
	result.AssertAnyOutputContains(t, "empty")
}

// Regression for #1658: without the .gitignore line that uninstall removed, the
// next push committed the restored repo as an empty submodule.
func TestTrash_Restore_IgnoresTheTrackedRepoAgain(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets: {}
`)
	repoPath := filepath.Join(sb.Root, "team")
	sb.WriteFile(filepath.Join(repoPath, "one", "SKILL.md"), "---\nname: one\n---\n# One")
	initGitRepo(t, repoPath)
	sb.RunCLI("install", "file://"+repoPath, "--track", "--name", "_team").AssertSuccess(t)
	ignore := filepath.Join(sb.SourcePath, ".gitignore")
	if !strings.Contains(sb.ReadFile(ignore), "_team/") {
		t.Fatalf("install did not ignore the repo:\n%s", sb.ReadFile(ignore))
	}

	sb.RunCLI("uninstall", "_team", "--force").AssertSuccess(t)
	sb.RunCLI("trash", "restore", "_team").AssertSuccess(t)

	if got := sb.ReadFile(ignore); !strings.Contains(got, "_team/") {
		t.Errorf("the restored repo is not ignored:\n%s", got)
	}
}

// trashedSkillAndAgent uninstalls a skill and an agent with the given names, so
// both kinds of trash hold one entry.
func trashedSkillAndAgent(t *testing.T, skill, agent string) *testutil.Sandbox {
	t.Helper()
	sb := testutil.NewSandbox(t)
	t.Cleanup(sb.Cleanup)
	sb.CreateSkill(skill, map[string]string{"SKILL.md": "# Skill"})
	createAgentSource(t, sb, map[string]string{agent + ".md": "# Agent"})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	sb.RunCLI("uninstall", "-g", skill, "--force").AssertSuccess(t)
	sb.RunCLI("uninstall", "-g", "agents", agent, "--force").AssertSuccess(t)
	return sb
}

func TestTrash_All_RestoresAnAgent(t *testing.T) {
	sb := trashedSkillAndAgent(t, "notes", "tutor")

	result := sb.RunCLI("trash", "--all", "restore", "tutor")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "skillshare sync agents")
	if !sb.FileExists(filepath.Join(filepath.Dir(sb.SourcePath), "agents", "tutor.md")) {
		t.Error("the agent should be back in the agents source")
	}
}

func TestTrash_All_DeletesAnAgent(t *testing.T) {
	sb := trashedSkillAndAgent(t, "notes", "tutor")

	sb.RunCLI("trash", "--all", "delete", "tutor").AssertSuccess(t)
	sb.RunCLI("trash", "agents", "list", "--no-tui").AssertAnyOutputContains(t, "Trash is empty")
	sb.RunCLI("trash", "list", "--no-tui").AssertAnyOutputContains(t, "notes")
}

func TestTrash_All_RefusesANameOfBothKinds(t *testing.T) {
	sb := trashedSkillAndAgent(t, "tutor", "tutor")

	for _, action := range []string{"restore", "delete"} {
		result := sb.RunCLI("trash", "--all", action, "tutor")
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "'trash skills' or 'trash agents'")
	}
	sb.RunCLI("trash", "--all", "list", "--no-tui").AssertAnyOutputContains(t, "2 items")

	sb.RunCLI("trash", "agents", "delete", "tutor").AssertSuccess(t)
	sb.RunCLI("trash", "--all", "restore", "tutor").AssertSuccess(t)
	if !sb.FileExists(filepath.Join(sb.SourcePath, "tutor", "SKILL.md")) {
		t.Error("the skill should be back once only it has the name")
	}
}

func TestTrash_All_EmptiesBothKinds(t *testing.T) {
	sb := trashedSkillAndAgent(t, "notes", "tutor")

	result := sb.RunCLIWithInput("n\n", "trash", "--all", "empty")
	result.AssertAnyOutputContains(t, "2 items (1 skill, 1 agent)")
	sb.RunCLI("trash", "--all", "list", "--no-tui").AssertAnyOutputContains(t, "2 items")

	result = sb.RunCLI("trash", "--all", "empty", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Emptied trash: 2 items")
	sb.RunCLI("trash", "--all", "list", "--no-tui").AssertAnyOutputContains(t, "Trash is empty")
}

func TestTrash_Empty_KeepsAgentsWithoutAll(t *testing.T) {
	sb := trashedSkillAndAgent(t, "notes", "tutor")

	result := sb.RunCLI("trash", "empty", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Emptied trash: 1 item")
	sb.RunCLI("trash", "agents", "list", "--no-tui").AssertAnyOutputContains(t, "tutor")
}

func TestTrash_All_EmptyNamesOnlyTheKindsItHolds(t *testing.T) {
	sb := trashedSkillAndAgent(t, "notes", "tutor")
	sb.RunCLI("trash", "delete", "notes").AssertSuccess(t)

	result := sb.RunCLIWithInput("n\n", "trash", "--all", "empty")
	result.AssertAnyOutputContains(t, "1 item (1 agent)")
}

func TestTrash_All_EmptyNamesOnlySkills(t *testing.T) {
	sb := trashedSkillAndAgent(t, "notes", "tutor")
	sb.RunCLI("trash", "agents", "delete", "tutor").AssertSuccess(t)

	result := sb.RunCLIWithInput("n\n", "trash", "--all", "empty")
	result.AssertAnyOutputContains(t, "1 item (1 skill)")
	result = sb.RunCLIWithInput("n\n", "trash", "empty")
	result.AssertAnyOutputContains(t, "delete 1 item from trash")
}

func TestTrash_All_NameInNeitherTrash(t *testing.T) {
	sb := trashedSkillAndAgent(t, "notes", "tutor")

	for _, action := range []string{"restore", "delete"} {
		result := sb.RunCLI("trash", "--all", action, "missing")
		result.AssertExitCode(t, 1)
		result.AssertAnyOutputContains(t, "'missing' not found in trash")
	}
}

func TestTrash_All_RefusesANamedKindToo(t *testing.T) {
	sb := trashedSkillAndAgent(t, "notes", "tutor")

	for _, args := range [][]string{
		{"trash", "agents", "empty", "--all", "--force"},
		{"trash", "skills", "--all", "empty", "--force"},
		{"trash", "agents", "--all", "delete", "notes"},
		{"trash", "agents", "--all", "rm", "notes"},
		{"trash", "agents", "--all", "restore", "notes"},
	} {
		result := sb.RunCLI(args...)
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "not both")
	}
	sb.RunCLI("trash", "agents", "--all", "list", "--no-tui").AssertAnyOutputContains(t, "2 items")
}

func TestTrash_All_ProjectMode(t *testing.T) {
	sb := trashedSkillAndAgent(t, "global-notes", "global-tutor")
	project := sb.SetupProjectDir("claude")
	agent := filepath.Join(project, ".skillshare", "agents", "tutor.md")
	sb.WriteFile(agent, "# Agent")
	sb.RunCLIInDir(project, "uninstall", "-p", "agents", "tutor", "--force").AssertSuccess(t)

	list := sb.RunCLIInDir(project, "trash", "list", "agents", "-p", "--no-tui")
	list.AssertSuccess(t)
	list.AssertAnyOutputContains(t, "tutor")
	list.AssertOutputNotContains(t, "global-tutor")

	sb.RunCLIInDir(project, "trash", "-p", "--all", "restore", "tutor").AssertSuccess(t)
	if !sb.FileExists(agent) {
		t.Error("the agent should be back in the project")
	}
	sb.RunCLIInDir(project, "uninstall", "-p", "agents", "tutor", "--force").AssertSuccess(t)
	result := sb.RunCLIInDir(project, "trash", "-p", "--all", "empty", "--force")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Emptied trash: 1 item")
	sb.RunCLI("trash", "-g", "--all", "list", "--no-tui").AssertAnyOutputContains(t, "2 items")
}

func TestTrash_All_RestoresTheNewestVersion(t *testing.T) {
	sb := trashedSkillAndAgent(t, "notes", "tutor")
	sb.CreateSkill("notes", map[string]string{"SKILL.md": "# Newer"})
	sb.RunCLI("uninstall", "-g", "notes", "--force").AssertSuccess(t)

	sb.RunCLI("trash", "--all", "restore", "notes").AssertSuccess(t)
	if got := sb.ReadFile(filepath.Join(sb.SourcePath, "notes", "SKILL.md")); got != "# Newer" {
		t.Errorf("restored %q, want the newest version", got)
	}
}

// trash.FindByName matches a name in another Unicode form. The command must use
// it, with and without --all.
func TestTrash_FindsANameInAnotherUnicodeForm(t *testing.T) {
	for _, args := range [][]string{{"trash"}, {"trash", "--all"}} {
		sb := trashedSkillAndAgent(t, "cafe\u0301", "tutor")

		sb.RunCLI(append(args, "restore", "caf\u00e9")...).AssertSuccess(t)
		if !sb.FileExists(filepath.Join(sb.SourcePath, "cafe\u0301", "SKILL.md")) {
			t.Errorf("%v: the skill should be back", args)
		}
	}
}

func TestTrash_List_KindAfterSubcommand(t *testing.T) {
	sb := trashedSkillAndAgent(t, "notes", "tutor")

	for _, args := range [][]string{
		{"trash", "list", "agents", "--no-tui"},
		{"trash", "ls", "agents", "--no-tui"},
		{"trash", "list", "--no-tui", "agents"},
	} {
		result := sb.RunCLI(args...)
		result.AssertSuccess(t)
		result.AssertAnyOutputContains(t, "tutor")
		result.AssertOutputNotContains(t, "notes")
		result.AssertOutputNotContains(t, "Trash is empty")
	}

	result := sb.RunCLI("trash", "list", "skills", "--no-tui")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "notes")
	result.AssertOutputNotContains(t, "tutor")

	result = sb.RunCLI("trash", "list", "agents", "--all", "--no-tui")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "2 items")
}

func TestTrash_List_RejectsUnexpectedArgs(t *testing.T) {
	sb := trashedSkillAndAgent(t, "notes", "tutor")

	cases := []struct {
		args []string
		want string
	}{
		{[]string{"trash", "list", "nonsense"}, "unexpected argument: nonsense"},
		{[]string{"trash", "list", "agents", "extra"}, "unexpected argument: extra"},
		{[]string{"trash", "agents", "list", "skills"}, "unexpected argument: skills"},
		{[]string{"trash", "list", "--bogus"}, "unknown option: --bogus"},
		{[]string{"trash", "list", "--", "agents"}, "unknown option: --"},
	}
	for _, tc := range cases {
		result := sb.RunCLI(tc.args...)
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, tc.want)
	}
}
