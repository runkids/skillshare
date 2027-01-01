//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

// addPendingTrackedRepo clones a tracked repo into sourceDir/rel and pushes one
// more commit to its remote, so an update changes my-skill/SKILL.md.
func addPendingTrackedRepo(t *testing.T, sb *testutil.Sandbox, sourceDir, rel string) string {
	t.Helper()
	repoPath := filepath.Join(sourceDir, filepath.FromSlash(rel))
	remoteDir := filepath.Join(t.TempDir(), "remote.git")
	run(t, "", "git", "init", "--bare", remoteDir)
	run(t, sb.Root, "git", "clone", remoteDir, repoPath)
	sb.WriteFile(filepath.Join(repoPath, "my-skill", "SKILL.md"), "---\nname: my-skill\n---\n# Clean")
	run(t, repoPath, "git", "add", "-A")
	run(t, repoPath, "git", "commit", "-m", "init")
	run(t, repoPath, "git", "push", "origin", "HEAD")

	workDir := filepath.Join(t.TempDir(), "work")
	run(t, sb.Root, "git", "clone", remoteDir, workDir)
	sb.WriteFile(filepath.Join(workDir, "my-skill", "SKILL.md"), "---\nname: my-skill\n---\n# Updated clean")
	run(t, workDir, "git", "add", "-A")
	run(t, workDir, "git", "commit", "-m", "update")
	run(t, workDir, "git", "push", "origin", "HEAD")
	return repoPath
}

// `update org/team` for a repo installed with --into org (org/_team) must
// update that repo, never a top-level _team that sits next to it.
func assertShorthandUpdatesNestedRepo(t *testing.T, sb *testutil.Sandbox, sourceDir string, update func(name string) *testutil.Result) {
	t.Helper()
	nested := addPendingTrackedRepo(t, sb, sourceDir, "org/_team")
	top := addPendingTrackedRepo(t, sb, sourceDir, "_team")

	update("org/team").AssertSuccess(t)

	if got := sb.ReadFile(filepath.Join(nested, "my-skill", "SKILL.md")); !strings.Contains(got, "Updated clean") {
		t.Errorf("org/_team was not updated, got %q", got)
	}
	if got := sb.ReadFile(filepath.Join(top, "my-skill", "SKILL.md")); strings.Contains(got, "Updated clean") {
		t.Errorf("top-level _team was updated by the org/team shorthand")
	}
}

func TestUpdate_ShorthandIntoRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)

	assertShorthandUpdatesNestedRepo(t, sb, sb.SourcePath, func(name string) *testutil.Result {
		return sb.RunCLI("update", name)
	})
}

func TestUpdateProject_ShorthandIntoRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	assertShorthandUpdatesNestedRepo(t, sb, filepath.Join(projectRoot, ".skillshare", "skills"), func(name string) *testutil.Result {
		return sb.RunCLIInDir(projectRoot, "update", name, "-p")
	})
}

// A skill at org/team is what `update org/team -p` names; the shorthand must
// not send it to the org/_team checkout beside it.
func TestUpdateProject_ExistingSkillBeatsShorthand(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	source := filepath.Join(projectRoot, ".skillshare", "skills")
	addPendingTrackedRepo(t, sb, source, "org/_team")
	writeProjectMeta(t, sb.CreateProjectSkill(projectRoot, "org/team", map[string]string{"SKILL.md": "# Team"}))

	result := sb.RunCLIInDir(projectRoot, "update", "org/team", "--dry-run", "-p")

	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "_team")
}

// `update team/` names the same item as `update team`: both the skill and the
// _team repo match, so it is ambiguous either way.
func TestUpdate_TrailingSlashKeepsAmbiguity(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	addPendingTrackedRepo(t, sb, sb.SourcePath, "_team")
	writeMeta(t, sb.CreateSkill("team", map[string]string{"SKILL.md": "# Team"}))

	result := sb.RunCLI("update", "team/")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "matches multiple items")
}

func TestUpdate_ExplicitRoot(t *testing.T) {
	for _, scope := range []string{"-g", "-p"} {
		t.Run(scope, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			setupGlobalConfig(sb)
			dir := sb.SetupProjectDir("claude")
			source := sb.SourcePath
			if scope == "-p" {
				source = filepath.Join(dir, ".skillshare", "skills")
			}
			runCLI := func(args ...string) *testutil.Result {
				return sb.RunCLIInDir(dir, append(args, scope)...)
			}
			checks := func(name, want string) {
				t.Helper()
				result := runCLI("check", name, "--json")
				result.AssertSuccess(t)
				var out struct {
					TrackedRepos []struct{ Name string } `json:"tracked_repos"`
					Skills       []struct{ Name string } `json:"skills"`
				}
				if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
					t.Fatal(err)
				}
				if got := append(out.TrackedRepos, out.Skills...); len(got) != 1 || got[0].Name != want {
					t.Errorf("check %s checked %v, want %s", name, got, want)
				}
			}
			for _, group := range []string{"root", "team"} {
				writeSkill(t, dir, filepath.Join(group, "notes"), "notes", "Notes")
			}
			runCLI("install", "./team/notes", "--into", "team").AssertSuccess(t)
			for _, name := range []string{".//notes", "././notes"} {
				result := runCLI("check", name)
				result.AssertFailure(t)
				result.AssertAnyOutputContains(t, "not found as tracked repo or skill with metadata")
				if scope == "-g" {
					runCLI("update", name, "--dry-run").AssertFailure(t)
				}
			}
			repo := addPendingTrackedRepo(t, sb, source, "_notes")
			checks("./notes", "_notes")
			runCLI("update", "./notes", "--dry-run").AssertSuccess(t)
			runCLI("install", "./root/notes").AssertSuccess(t)
			for _, name := range []string{"notes", "notes/"} {
				result := runCLI("check", name)
				result.AssertFailure(t)
				result.AssertAnyOutputContains(t, "matches multiple items")
				result.AssertAnyOutputContains(t, "  - ./notes")
			}
			t.Run("check", func(t *testing.T) {
				checks("./notes", "notes")
				checks("./_notes", "_notes")
			})
			t.Run("update", func(t *testing.T) {
				sb.WriteFile(filepath.Join(dir, "root", "notes", "news"), "changed")
				runCLI("update", "./notes").AssertSuccess(t)
				if got := sb.ReadFile(filepath.Join(repo, "my-skill", "SKILL.md")); strings.Contains(got, "Updated clean") {
					t.Error("./notes updated _notes")
				}
				news := filepath.Join(source, "notes", "news")
				if !sb.FileExists(news) {
					t.Fatal("./notes did not update the root skill")
				}
				if got := sb.ReadFile(news); got != "changed" {
					t.Errorf("root news = %q", got)
				}
			})
		})
	}
}

func TestUpdate_RootHints(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	dir := t.TempDir()
	cli := func(args ...string) *testutil.Result {
		return sb.RunCLIInDir(dir, append(args, "-g")...)
	}
	_, work := setupGroupedSkills(t, sb, "notes")
	writeGroupedSkill(t, work, "notes", "v2")
	gitAddCommit(t, work, "upstream v2")
	gitPush(t, work)
	writeSkill(t, dir, "team/notes", "notes", "Notes")
	cli("check", "./notes").AssertAnyOutputContains(t, "skillshare update notes")
	cli("install", "./team/notes", "--into", "team").AssertSuccess(t)
	sb.WriteFile(filepath.Join(dir, "team", "notes", "news"), "team")

	t.Run("upstream", func(t *testing.T) {
		result := cli("check", "./notes")
		result.AssertSuccess(t)
		_, tail, found := strings.Cut(result.Output(), "skillshare update ")
		if !found {
			t.Fatalf("missing update suggestion: %s", result.Output())
		}
		cli("update", strings.Fields(tail)[0]).AssertSuccess(t)
		if !strings.Contains(readSourceFile(t, sb, "notes/SKILL.md"), "v2") ||
			sb.FileExists(filepath.Join(sb.SourcePath, "team", "notes", "news")) {
			t.Fatal("suggested update should change only root notes")
		}
	})
	t.Run("edited", func(t *testing.T) {
		cli("update", "./notes", "--force").AssertSuccess(t)
		sb.WriteFile(filepath.Join(sb.SourcePath, "notes", "SKILL.md"), "# Edited")
		cli("check", "./notes").AssertAnyOutputContains(t, "skillshare check ./notes --diff")
		result := cli("update", "./notes")
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "skillshare check ./notes --diff")
		result.AssertAnyOutputContains(t, "skillshare update ./notes --merge")
		result.AssertAnyOutputContains(t, "skillshare update ./notes --force")
		cli("check", "./notes", "--diff").AssertAnyOutputContains(t, "skillshare update ./notes --force")
	})
	t.Run("tracked", func(t *testing.T) {
		repo := addPendingTrackedRepo(t, sb, sb.SourcePath, "_docs")
		addPendingTrackedRepo(t, sb, sb.SourcePath, "team/_docs")
		cli("check", "./_docs").AssertAnyOutputContains(t, "skillshare update ./_docs")
		sb.WriteFile(filepath.Join(repo, "my-skill", "SKILL.md"), "# Edited")
		cli("check", "./_docs").AssertAnyOutputContains(t, "skillshare update ./_docs")
		cli("update", "./_docs").AssertAnyOutputContains(t, "skillshare update ./_docs --force")
	})
}

// The name in the advice updates the folder, though team/pack has the same name.
func TestUpdateAll_FolderAdviceNamesRoot(t *testing.T) {
	for _, mode := range []string{"-g", "-p"} {
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			setupGlobalConfig(sb)
			root, source := sb.SetupProjectDir("claude"), sb.SourcePath
			if mode == "-p" {
				source = filepath.Join(root, ".skillshare", "skills")
			}
			run := func(args ...string) *testutil.Result { return sb.RunCLIInDir(root, append(args, mode)...) }
			for _, name := range []string{"alpha", "beta"} {
				writeSkill(t, root, filepath.Join("pack", name), name, "Original.\n")
			}
			run("install", "./pack").AssertSuccess(t)
			run("install", "./pack", "--into", "team").AssertSuccess(t)
			run("uninstall", "pack/alpha", "-f").AssertSuccess(t)

			result := run("update", "--all")
			result.AssertSuccess(t)
			result.AssertAnyOutputContains(t, "'skillshare update ./pack "+mode+"' replaces it")
			run("update", "./pack").AssertSuccess(t)
			if !sb.FileExists(filepath.Join(source, "pack", "alpha", "SKILL.md")) {
				t.Error("the suggested command did not update pack")
			}
		})
	}
}

// A repository's folder gets its advice later, once the repository is fetched.
func TestUpdateAll_RepositoryFolderAdviceNamesRoot(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	repo := createMultiSkillGitRepo(t, sb, "repo", []string{"deep/pack/alpha", "deep/pack/beta"})
	root := sb.SetupProjectDir("claude")
	sb.WriteProjectConfig(root, "targets:\n  - claude\nskills:\n  - name: pack\n    source: file://"+repo+"//deep/pack\n")
	sb.RunCLIInDir(root, "install", "-p").AssertSuccess(t)
	writeSkill(t, root, "pack", "pack", "Another pack.\n")
	sb.RunCLIInDir(root, "install", "./pack", "--into", "team", "-p").AssertSuccess(t)
	if err := os.RemoveAll(filepath.Join(repo, "deep", "pack", "alpha")); err != nil {
		t.Fatal(err)
	}
	gitAddCommit(t, repo, "second")

	result := sb.RunCLIInDir(root, "update", "--all", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "its source no longer has pack/alpha; 'skillshare update ./pack -p' replaces it")
}

func TestUninstall_ExplicitRoot(t *testing.T) {
	for _, mode := range []string{"-g", "-p"} {
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			setupGlobalConfig(sb)
			root, source := sb.SetupProjectDir("claude"), sb.SourcePath
			if mode == "-p" {
				source = filepath.Join(root, ".skillshare", "skills")
			}
			run := func(args ...string) *testutil.Result { return sb.RunCLIInDir(root, append(args, mode)...) }
			writeSkill(t, root, "notes", "notes", "Notes")
			run("install", "./notes").AssertSuccess(t)
			run("install", "./notes", "--into", "team").AssertSuccess(t)

			run("uninstall", "./notes", "-f").AssertSuccess(t)
			store := install.LoadMetadataOrNew(source)
			if sb.FileExists(filepath.Join(source, "notes")) || store.GetExact("notes") != nil {
				t.Error("./notes or its record is still there")
			}
			run("uninstall", "./notes", "-f").AssertFailure(t)
			if !sb.FileExists(filepath.Join(source, "team", "notes", "SKILL.md")) {
				t.Error("./notes removed team/notes")
			}
			run("trash", "restore", "notes").AssertSuccess(t)
			if !sb.FileExists(filepath.Join(source, "notes", "SKILL.md")) {
				t.Fatal("notes was not restored")
			}
			if err := os.Mkdir(filepath.Join(source, "moved"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(filepath.Join(source, "notes"), filepath.Join(source, "moved", "notes")); err != nil {
				t.Fatal(err)
			}
			run("uninstall", "./notes", "-f").AssertFailure(t)
			if !sb.FileExists(filepath.Join(source, "moved", "notes", "SKILL.md")) {
				t.Error("./notes removed the copy moved into a folder")
			}
		})
	}
}
