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

// A skill installed from a repo and then edited by hand is reported by check
// and left alone by update until --force discards the edit (issue #621).
func TestUpdate_LocallyModifiedSkillNeedsForce(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	setupGroupedSkills(t, sb, "alpha", "beta")

	skillFile := filepath.Join(sb.SourcePath, "alpha", "SKILL.md")
	const edited = "---\nname: alpha\n---\n# my edit\n"
	if err := os.WriteFile(skillFile, []byte(edited), 0644); err != nil {
		t.Fatal(err)
	}
	assertContent := func(want string) {
		t.Helper()
		got, err := os.ReadFile(skillFile)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(got), "my edit") != strings.Contains(want, "my edit") {
			t.Fatalf("SKILL.md = %q", got)
		}
	}

	check := sb.RunCLI("check", "--json")
	check.AssertSuccess(t)
	var out struct {
		Skills []struct{ Name, Status string } `json:"skills"`
	}
	if err := json.Unmarshal([]byte(check.Stdout), &out); err != nil {
		t.Fatalf("parse check JSON: %v\n%s", err, check.Stdout)
	}
	statuses := map[string]string{}
	for _, s := range out.Skills {
		statuses[s.Name] = s.Status
	}
	if statuses["alpha"] != "modified" || statuses["beta"] != "up_to_date" {
		t.Fatalf("check statuses = %v, want alpha modified and beta up_to_date", statuses)
	}

	if got := runUpdateAllJSON(t, sb); got.Skipped != 1 || got.UpToDate != 1 {
		t.Fatalf("update --all: got %+v, want 1 skipped and 1 up to date", got)
	}
	assertContent(edited)

	sb.RunCLI("update", "alpha", "--skip-audit").AssertFailure(t)
	assertContent(edited)

	sb.RunCLI("update", "alpha", "--skip-audit", "--force").AssertSuccess(t)
	assertContent("v1")
}

// A skipped modified skill is counted once even when its repository then
// fails to fetch, and a dry run previews instead of failing.
func TestUpdate_LocallyModifiedSkillCountedOnceOnFetchFailure(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	remote, _ := setupGroupedSkills(t, sb, "alpha", "beta")

	if err := os.WriteFile(filepath.Join(sb.SourcePath, "alpha", "SKILL.md"), []byte("# my edit\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.RunCLI("update", "alpha", "--dry-run").AssertSuccess(t)

	if err := os.RemoveAll(remote); err != nil {
		t.Fatal(err)
	}
	result := sb.RunCLI("update", "--all", "--skip-audit", "--json")
	result.AssertExitCode(t, 1)
	if got := parseMergeJSON(t, result.Stdout); got.Skipped != 2 {
		t.Fatalf("update --all: got %+v, want 2 skipped", got)
	}
}

// update --all with a single modified skill takes the single-target path; it
// skips the skill like the batch path instead of failing the run.
func TestUpdateAll_SingleModifiedSkillIsSkipped(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	setupGroupedSkills(t, sb, "alpha")

	if err := os.WriteFile(filepath.Join(sb.SourcePath, "alpha", "SKILL.md"), []byte("# my edit\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := runUpdateAllJSON(t, sb); got.Skipped != 1 {
		t.Fatalf("update --all: got %+v, want 1 skipped", got)
	}
}

// Several skills named at once, or matched by a glob, are protected like the
// ones --all finds: edits stay until --merge or --force.
func TestUpdate_SeveralNamedSkillsKeepLocalEdits(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		args                   []string
		wantEdit, wantUpstream bool
		wantPreview            string
		wantOutput             string
	}{
		{"names", []string{"alpha", "beta"}, true, false, "alpha · would skip", "local changes since install"},
		{"glob", []string{"*a"}, true, false, "alpha · would skip", "local changes since install"},
		{"merge", []string{"alpha", "beta", "--merge"}, true, true, "alpha · would merge", "Updated 2"},
		{"force", []string{"alpha", "beta", "--force"}, false, true, "alpha · would reinstall", "Updated 2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			setupGlobalConfig(sb)
			_, work := setupGroupedSkills(t, sb, "alpha", "beta")
			alpha := filepath.Join(sb.SourcePath, "alpha", "SKILL.md")
			sb.WriteFile(alpha, "my edit\n"+sb.ReadFile(alpha))
			for _, name := range []string{"alpha", "beta"} {
				file := filepath.Join(work, "skills", name, "SKILL.md")
				sb.WriteFile(file, sb.ReadFile(file)+"\n\nupstream line\n")
			}
			gitAddCommit(t, work, "v2")
			gitPush(t, work)

			args := append([]string{"update", "--skip-audit"}, tc.args...)
			sb.RunCLI(append(args, "--dry-run")...).AssertOutputContains(t, tc.wantPreview)
			result := sb.RunCLI(args...)
			result.AssertSuccess(t)
			result.AssertAnyOutputContains(t, tc.wantOutput)

			got := sb.ReadFile(alpha)
			if strings.Contains(got, "my edit") != tc.wantEdit || strings.Contains(got, "upstream line") != tc.wantUpstream {
				t.Errorf("alpha = %q, want edit %v and upstream %v", got, tc.wantEdit, tc.wantUpstream)
			}
			if beta := sb.ReadFile(filepath.Join(sb.SourcePath, "beta", "SKILL.md")); !strings.Contains(beta, "upstream line") {
				t.Errorf("beta was not updated: %q", beta)
			}
		})
	}
}

// check --diff shows the edit against the version the skill was installed at,
// even after upstream has moved on.
func TestCheckDiff_ShowsChangesSinceInstall(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	_, work := setupGroupedSkills(t, sb, "alpha", "beta")
	writeGroupedSkill(t, work, "alpha", "v2")
	gitAddCommit(t, work, "upstream v2")
	gitPush(t, work)

	edited := "---\nname: alpha\n---\n# my edit\n"
	if err := os.WriteFile(filepath.Join(sb.SourcePath, "alpha", "SKILL.md"), []byte(edited), 0644); err != nil {
		t.Fatal(err)
	}

	result := sb.RunCLI("check", "alpha", "beta", "--diff")
	result.AssertSuccess(t)
	for _, want := range []string{"1 file changed since install", "modified SKILL.md", "- # alpha v1", "+ # my edit", "no local changes since install"} {
		if !strings.Contains(result.Stdout, want) {
			t.Errorf("check --diff output lacks %q:\n%s", want, result.Stdout)
		}
	}
	if strings.Contains(result.Stdout, "v2") {
		t.Errorf("check --diff compared with upstream HEAD instead of the installed version:\n%s", result.Stdout)
	}
}

func TestCheckDiffProject_ShowsChangesSinceInstall(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	remote := filepath.Join(sb.Root, "project-grouped.git")
	work := filepath.Join(sb.Root, "project-grouped-work")
	gitInit(t, remote, true)
	gitClone(t, remote, work)
	writeGroupedSkill(t, work, "alpha", "v1")
	gitAddCommit(t, work, "add skills")
	gitPush(t, work)
	sb.RunCLIInDir(projectRoot, "install", "file://"+remote+"//skills/alpha", "-p", "--skip-audit").AssertSuccess(t)

	skillFile := filepath.Join(projectRoot, ".skillshare", "skills", "alpha", "SKILL.md")
	if err := os.WriteFile(skillFile, []byte("---\nname: alpha\n---\n# my edit\n"), 0644); err != nil {
		t.Fatal(err)
	}

	result := sb.RunCLIInDir(projectRoot, "check", "alpha", "--diff", "-p")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "- # alpha v1")
	result.AssertOutputContains(t, "+ # my edit")
}

func TestCheckDiff_RejectsUnsupportedCombinations(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)

	for want, args := range map[string][]string{
		"cannot be combined with --json": {"check", "alpha", "--diff", "--json"},
		"needs a skill name or --group":  {"check", "--diff"},
		"compares skills only":           {"check", "agents", "alpha", "--diff"},
	} {
		result := sb.RunCLI(args...)
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, want)
	}
}

// Regression for #1626: a dry run of --all shows the skills it would skip for
// local edits, as one of a single skill does, and says upstream is not checked.
func TestUpdateAllDryRun_ShowsLocalEdits(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	setupGroupedSkills(t, sb, "alpha", "beta")
	sb.WriteFile(filepath.Join(sb.SourcePath, "alpha", "SKILL.md"), "# my edit\n")

	for _, tt := range []struct{ flag, alpha, beta string }{
		{"", "would skip — local changes since install", "would update if changed upstream"},
		{"--merge", "would merge upstream changes", "would update if changed upstream"},
		{"--force", "would reinstall", "would reinstall"},
	} {
		args := []string{"update", "--all", "--dry-run"}
		if tt.flag != "" {
			args = append(args, tt.flag)
		}
		r := sb.RunCLI(args...)
		r.AssertSuccess(t)
		r.AssertOutputContains(t, "Upstream was not checked")
		for name, want := range map[string]string{"alpha": tt.alpha, "beta": tt.beta} {
			row := ""
			for _, line := range strings.Split(r.Stdout, "\n") {
				if strings.Contains(line, name) {
					row = line
				}
			}
			if !strings.Contains(row, want) {
				t.Errorf("%s: %s = %q, want %q", strings.Join(args, " "), name, row, want)
			}
		}
	}

	r := sb.RunCLI("update", "--all", "--dry-run", "--json")
	r.AssertSuccess(t)
	r.AssertOutputContains(t, "local changes since install")
	if out := parseMergeJSON(t, r.Stdout); out.Skipped != len(out.Items) || out.item(t, "alpha").Status != "skipped" || out.item(t, "beta").Status != "skipped" {
		t.Errorf("dry run = %+v, want one skipped item per skill", out)
	}
}

func TestUpdate_ScopedSuggestions(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	target := sb.CreateTarget("claude")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + target + "\n")
	project := sb.SetupProjectDir("claude")
	repo := filepath.Join(sb.Root, "repo")
	const original = "---\nname: notes\ndescription: Notes\n---\nOriginal\n"
	sb.WriteFile(filepath.Join(repo, "notes", "SKILL.md"), original)
	initGitRepo(t, repo)
	run := func(args ...string) *testutil.Result {
		return sb.RunCLIInDir(project, args...)
	}
	global := filepath.Join(sb.SourcePath, "notes", "SKILL.md")
	local := filepath.Join(project, ".skillshare", "skills", "notes", "SKILL.md")
	for _, scope := range []string{"-g", "-p"} {
		run("install", "file://"+repo, "-s", "notes", scope).AssertSuccess(t)
	}
	sb.WriteFile(global, original+"Global edit")
	sb.WriteFile(local, original+"Project edit")
	for _, scope := range []string{"-g", "-p"} {
		run("target", "missing", scope).AssertAnyOutputContains(t, "skillshare target list "+scope)
		for _, name := range []string{"notes", "--all"} {
			result := run("update", name, scope)
			result.AssertAnyOutputContains(t, "skillshare check notes --diff "+scope)
			result.AssertAnyOutputContains(t, "skillshare update notes --merge "+scope)
			result.AssertAnyOutputContains(t, "skillshare update notes --force "+scope)
		}
		run("check", "notes", "--diff", scope).AssertAnyOutputContains(t, "skillshare update notes --force "+scope)
		run("check", scope).AssertAnyOutputContains(t, "skillshare check <name> --diff "+scope)
	}
	run("update", "notes", "--force", "-g").AssertSuccess(t)
	if sb.ReadFile(global) != original || sb.ReadFile(local) != original+"Project edit" {
		t.Fatal("the global reinstall should leave the project edit alone")
	}
	run("status", "-g").AssertAnyOutputContains(t, "skillshare sync -g")
	run("disable", "notes", "-g").AssertAnyOutputContains(t, "skillshare sync -g")
	run("target", "claude", "--mode", "copy", "-g").AssertAnyOutputContains(t, "skillshare sync -g")
}

func TestUpdate_LocalPathEditsNeedForce(t *testing.T) {
	for _, scope := range []string{"-g", "-p"} {
		t.Run(scope, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			setupGlobalConfig(sb)
			project := sb.SetupProjectDir("claude")
			run := func(args ...string) *testutil.Result {
				return sb.RunCLIInDir(project, append(args, scope)...)
			}
			source := filepath.Join(project, "pack", "notes", "SKILL.md")
			const original = "---\nname: notes\ndescription: Notes\n---\nOriginal\n"
			sb.WriteFile(source, original)
			run("install", "./pack", "-s", "notes").AssertSuccess(t)
			dest := filepath.Join(sb.SourcePath, "notes", "SKILL.md")
			if scope == "-p" {
				dest = filepath.Join(project, ".skillshare", "skills", "notes", "SKILL.md")
			}
			sb.WriteFile(dest, original+"Draft\n")
			run("check", "notes", "--json").AssertOutputContains(t, "modified")
			run("check", "notes", "--diff").AssertOutputContains(t, "SKILL.md")
			run("update", "--all", "--dry-run").AssertOutputContains(t, "local changes since install")
			run("update", "--all").AssertSuccess(t)
			sb.WriteFile(source, original+"New\n")
			run("update", "notes").AssertFailure(t)
			run("update", "notes", "--merge").AssertFailure(t)
			run("install", "./pack", "-s", "notes", "--update", "--dry-run").AssertFailure(t)
			run("install", "./pack", "-s", "notes", "--update").AssertFailure(t)
			if got, err := os.ReadFile(dest); err != nil || string(got) != original+"Draft\n" {
				t.Fatalf("lost edits: %q, %v", got, err)
			}
			run("update", "notes", "--force").AssertSuccess(t)
			if got, err := os.ReadFile(dest); err != nil || string(got) != original+"New\n" {
				t.Fatalf("force did not replace edits: %q, %v", got, err)
			}
			sb.WriteFile(source, original)
			run("update", "--all").AssertSuccess(t)
			if got, err := os.ReadFile(dest); err != nil || string(got) != original {
				t.Fatalf("clean update failed: %q, %v", got, err)
			}
		})
	}
}
