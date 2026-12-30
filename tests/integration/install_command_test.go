//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

// putCLI installs a fake CLI named name that writes the skill into the home it is given.
func putCLI(t *testing.T, sb *testutil.Sandbox, name, skill, body string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake CLI is a shell script")
	}
	bin := filepath.Join(sb.Home, "fake-bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\nset -e\necho run >> '" + filepath.Join(sb.Home, "runs") + "'\n"
	if skill == "" {
		script += "echo 'unknown command' >&2\nexit 2\n"
	} else {
		script += "d=\"$HOME/.claude/skills/" + skill + "\"\nmkdir -p \"$d\"\ncat > \"$d/SKILL.md\" <<'X'\n---\nname: " + skill + "\ndescription: demo\n---\n" + body + "\nX\n"
	}
	if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func cliRuns(sb *testutil.Sandbox) int {
	data, _ := os.ReadFile(filepath.Join(sb.Home, "runs"))
	return strings.Count(string(data), "run")
}

func TestInstallFromCommand_UpdateRunsItAgain(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	putCLI(t, sb, "demo", "demo-skill", "v1")

	sb.RunCLI("install", "-g", "--from-command", "demo skills add", "--dry-run").AssertSuccess(t)
	if cliRuns(sb) != 0 {
		t.Fatal("a preview ran the command")
	}
	sb.RunCLI("install", "-g", "command:demo skills add").AssertFailure(t)
	if cliRuns(sb) != 0 {
		t.Fatal("a source string ran a command nobody approved")
	}
	sb.RunCLI("install", "-g", "--from-command", "demo skills add").AssertSuccess(t)

	skill := filepath.Join(sb.SourcePath, "demo-skill", "SKILL.md")
	entry := install.LoadMetadataOrNew(sb.SourcePath).GetByPath("demo-skill")
	if entry == nil || entry.Source != install.CommandSource("demo skills add", "demo-skill") {
		t.Fatalf("recorded %+v", entry)
	}

	putCLI(t, sb, "demo", "demo-skill", "v2")
	before := cliRuns(sb)
	sb.RunCLI("check", "-g", "--json").AssertSuccess(t)
	if cliRuns(sb) != before {
		t.Fatal("check ran the command")
	}
	sb.RunCLI("update", "-g", "--all").AssertSuccess(t)
	if data, _ := os.ReadFile(skill); !strings.Contains(string(data), "v2") {
		t.Fatalf("not updated: %s", data)
	}

	// A renamed command keeps the copy, shows the CLI's message and names the way out.
	putCLI(t, sb, "demo", "", "")
	failed := sb.RunCLI("update", "-g", "demo-skill")
	failed.AssertFailure(t)
	failed.AssertAnyOutputContains(t, "unknown command")
	failed.AssertAnyOutputContains(t, "--from-command")
	if data, _ := os.ReadFile(skill); !strings.Contains(string(data), "v2") {
		t.Fatal("a failed command changed the installed copy")
	}

	putCLI(t, sb, "demo", "demo-skill", "v3")
	sb.RunCLI("install", "-g", "--from-command", "demo agent add").AssertSuccess(t)
	entry = install.LoadMetadataOrNew(sb.SourcePath).GetByPath("demo-skill")
	if entry.Source != install.CommandSource("demo agent add", "demo-skill") {
		t.Fatalf("not re-pointed: %q", entry.Source)
	}
}

func TestUpdate_UnapprovedCommandIsSkipped(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	putCLI(t, sb, "demo", "demo-skill", "v1")
	sb.RunCLI("install", "-g", "--from-command", "demo skills add").AssertSuccess(t)

	// Another machine has the record, not the approval.
	matches, _ := filepath.Glob(filepath.Join(sb.Home, ".local", "state", "skillshare", "approved-commands.json"))
	if len(matches) != 1 {
		t.Fatal("the approval is not in the state folder")
	}
	if err := os.Remove(matches[0]); err != nil {
		t.Fatal(err)
	}
	before := cliRuns(sb)
	for _, which := range []string{"--all", "demo-skill"} {
		result := sb.RunCLI("update", "-g", which, "--json")
		result.AssertSuccess(t)
		if cliRuns(sb) != before {
			t.Fatal("ran a command that is not approved")
		}
		var out struct {
			Skipped int `json:"skipped"`
		}
		if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil || out.Skipped != 1 {
			t.Fatalf("%s: skipped %d, %v: %s", which, out.Skipped, err, result.Stdout)
		}
	}
}

func TestUpdate_KnownCLISkillWithoutRecordIsNamed(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	sb.CreateSkill("rex", map[string]string{"SKILL.md": "---\nname: rex\n---\nold"})
	putCLI(t, sb, "rex", "rex", "new")

	result := sb.RunCLI("update", "-g", "--all")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "provided by Rex")
	if cliRuns(sb) != 0 {
		t.Fatal("ran a command without asking")
	}

	// Naming the command is the consent, and the old copy stays in the trash.
	sb.RunCLI("install", "-g", "--from-command", "rex skill setup").AssertSuccess(t)
	if data, _ := os.ReadFile(filepath.Join(sb.SourcePath, "rex", "SKILL.md")); !strings.Contains(string(data), "new") {
		t.Fatalf("not replaced: %s", data)
	}
	sb.RunCLI("trash", "list", "-g", "--no-tui").AssertAnyOutputContains(t, "rex")
}

func TestInstallFromCommand_ProjectConfigNeedsLocalApproval(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	putCLI(t, sb, "demo", "demo-skill", "v1")
	sb.RunCLIInDir(root, "install", "-p", "--from-command", "demo skills add").AssertSuccess(t)
	config, _ := os.ReadFile(filepath.Join(root, ".skillshare", "config.yaml"))
	if !strings.Contains(string(config), "command:demo skills add") {
		t.Fatalf("the command is not in the project config:\n%s", config)
	}

	// A teammate's checkout: no copy, no approval.
	_ = os.RemoveAll(filepath.Join(root, ".skillshare", "skills", "demo-skill"))
	_ = os.Remove(filepath.Join(sb.Home, ".local", "state", "skillshare", "approved-commands.json"))
	before := cliRuns(sb)
	sb.RunCLIInDir(root, "install", "-p").AssertAnyOutputContains(t, "not approved on this machine")
	if cliRuns(sb) != before {
		t.Fatal("a project config ran a command nobody approved here")
	}
}

func TestInstallFromConfig_DryRunDoesNotRunTheCommand(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	putCLI(t, sb, "demo", "demo-skill", "v1")
	sb.RunCLI("install", "-g", "--from-command", "demo skills add").AssertSuccess(t)
	if err := os.RemoveAll(filepath.Join(sb.SourcePath, "demo-skill")); err != nil {
		t.Fatal(err)
	}
	sb.RunCLI("install", "-g", "--dry-run").AssertSuccess(t)
	if n := cliRuns(sb); n != 1 {
		t.Fatalf("%d runs, want only the install", n)
	}
}

func TestUpdate_FailedCommandNamesTheSameFolderAndName(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	putCLI(t, sb, "demo", "demo-skill", "v1")
	sb.RunCLI("install", "-g", "--from-command", "demo skills add", "--into", "tools", "--name", "mine").AssertSuccess(t)
	putCLI(t, sb, "demo", "", "")
	failed := sb.RunCLI("update", "-g", "tools/mine")
	failed.AssertFailure(t)
	failed.AssertAnyOutputContains(t, "-s demo-skill --name mine --into tools")

	putCLI(t, sb, "demo", "demo-skill", "v2")
	sb.RunCLI("install", "-g", "--from-command", "demo setup", "-s", "demo-skill", "--name", "mine", "--into", "tools").AssertSuccess(t)
	data, _ := os.ReadFile(filepath.Join(sb.SourcePath, "tools", "mine", "SKILL.md"))
	if entry := install.LoadMetadataOrNew(sb.SourcePath).GetByPath("tools/mine"); !strings.Contains(string(data), "v2") || entry == nil || !strings.Contains(entry.Source, "demo setup") {
		t.Fatalf("not taken over: %s, %+v", data, entry)
	}
}

func TestUninstall_PrintsACommandThatReinstallsTheSkill(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	putCLI(t, sb, "demo", "demo-skill", "v1")
	sb.RunCLI("install", "-g", "--from-command", "demo skills add", "--into", "tools", "--name", "mine").AssertSuccess(t)

	removed := sb.RunCLI("uninstall", "-g", "tools/mine", "--force")
	removed.AssertSuccess(t)
	removed.AssertAnyOutputContains(t, "skillshare install --from-command 'demo skills add' --skill demo-skill --name mine --into tools")
	sb.RunCLI("install", "-g", "--from-command", "demo skills add", "--skill", "demo-skill", "--name", "mine", "--into", "tools").AssertSuccess(t)
	if _, err := os.Stat(filepath.Join(sb.SourcePath, "tools", "mine", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}

func TestInstallFromCommand_WithdrawsApprovalsNothingUses(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	putCLI(t, sb, "demo", "demo-skill", "v1")
	refused := func(command string) {
		t.Helper()
		sb.RunCLI("install", "-g", "command:"+command, "--name", "again").AssertFailure(t)
	}
	sb.RunCLI("install", "-g", "--from-command", "demo old add").AssertSuccess(t)
	sb.RunCLI("install", "-g", "--from-command", "demo new add").AssertSuccess(t)
	refused("demo old add") // the new command took over its only skill

	putCLI(t, sb, "broken", "", "")
	sb.RunCLI("install", "-g", "--from-command", "broken add").AssertFailure(t)
	putCLI(t, sb, "broken", "other-skill", "v1")
	refused("broken add") // it never provided a skill

	putCLI(t, sb, "demo", "demo-skill", "v2")
	sb.RunCLI("update", "-g", "demo-skill").AssertSuccess(t) // the one in use still runs unasked
	data, _ := os.ReadFile(filepath.Join(sb.SourcePath, "demo-skill", "SKILL.md"))
	if !strings.Contains(string(data), "v2") {
		t.Fatalf("not updated: %s", data)
	}
}
