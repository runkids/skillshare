//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestGitignoreProject_InstallAddsEntry(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	sourceSkill := filepath.Join(projectRoot, "vendor", "ext")
	os.MkdirAll(sourceSkill, 0755)
	os.WriteFile(filepath.Join(sourceSkill, "SKILL.md"), []byte("---\nname: ext\n---\n# E"), 0644)

	sb.RunCLIInDir(projectRoot, "install", "./vendor/ext", "-p").AssertSuccess(t)

	gitignore := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"))
	if !strings.Contains(gitignore, "skills/ext/") {
		t.Errorf("gitignore should contain skills/ext/, got:\n%s", gitignore)
	}
	if !strings.Contains(gitignore, "BEGIN SKILLSHARE MANAGED") {
		t.Error("gitignore should contain marker block")
	}
}

func TestGitignoreProject_UninstallRemovesEntry(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// Create remote skill with meta in centralized store
	sb.CreateProjectSkill(projectRoot, "removable", map[string]string{
		"SKILL.md": "# Removable",
	})
	skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
	metaStore := `{"version":1,"entries":{"removable":{"source":"org/removable","type":"github"}}}`
	os.WriteFile(filepath.Join(skillsDir, install.MetadataFileName), []byte(metaStore), 0644)

	// Write gitignore with the entry
	sb.WriteFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"),
		"# BEGIN SKILLSHARE MANAGED - DO NOT EDIT\nskills/removable/\n# END SKILLSHARE MANAGED\n")

	sb.WriteProjectConfig(projectRoot, `targets:
  - claude
skills:
  - name: removable
    source: org/removable
`)

	sb.RunCLIInDir(projectRoot, "uninstall", "removable", "--force", "-p").AssertSuccess(t)

	gitignore := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"))
	if strings.Contains(gitignore, "skills/removable/") {
		t.Errorf("gitignore should not contain removed entry, got:\n%s", gitignore)
	}
}

func TestGitignoreProject_PreservesUserEntries(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// Write gitignore with user entries
	sb.WriteFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"),
		"# my custom rule\n*.tmp\n")

	sourceSkill := filepath.Join(projectRoot, "vendor", "ext2")
	os.MkdirAll(sourceSkill, 0755)
	os.WriteFile(filepath.Join(sourceSkill, "SKILL.md"), []byte("---\nname: ext2\n---\n# E"), 0644)

	sb.RunCLIInDir(projectRoot, "install", "./vendor/ext2", "-p").AssertSuccess(t)

	gitignore := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", ".gitignore"))
	if !strings.Contains(gitignore, "*.tmp") {
		t.Error("user entries should be preserved")
	}
	if !strings.Contains(gitignore, "skills/ext2/") {
		t.Error("new entry should be added")
	}
}

// With a local config, a skill can be listed on this machine and come with the
// project from Git: `install -p` takes the committed copy as it is.
func TestGitignoreProject_InstallLeavesCommittedCopy(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	repo, project := filepath.Join(sb.Root, "up"), filepath.Join(sb.Root, "project")
	sb.WriteFile(filepath.Join(repo, "demo", "SKILL.md"), "---\nname: demo\n---\n# one")
	git(repo, "init", "-q")
	git(repo, "add", "-A")
	git(repo, "-c", "user.name=t", "-c", "user.email=t@e.st", "commit", "-qm", "one")
	sb.WriteFile(filepath.Join(project, "README.md"), "# P")
	sb.RunCLIInDir(project, "init", "-p", "--targets", "claude", "--config", "local").AssertSuccess(t)
	result := sb.RunCLIInDir(project, "install", "file://"+repo+"//demo", "-p")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, "commit .skillshare/skills/demo")
	git(project, "init", "-q")
	git(project, "add", "-A")
	skills := filepath.Join(project, ".skillshare", "skills")

	// A pull brought a teammate's version, then the record goes, as in a new clone.
	sb.WriteFile(filepath.Join(skills, "demo", "SKILL.md"), "---\nname: demo\n---\n# two")
	git(repo, "-c", "user.name=t", "-c", "user.email=t@e.st", "commit", "-qm", "two", "--allow-empty")
	lock := filepath.Join(project, ".skillshare", "skills.lock.json")
	head, err := exec.Command("git", "-C", repo, "rev-parse", "HEAD", "HEAD~1").Output()
	if err != nil {
		t.Fatal(err)
	}
	commits := strings.Fields(string(head))
	sb.WriteFile(lock, strings.ReplaceAll(sb.ReadFile(lock), commits[1], commits[0]))
	for _, state := range []string{"older record", "no record"} {
		if state == "no record" {
			if err := os.Remove(filepath.Join(skills, ".metadata.json")); err != nil {
				t.Fatal(err)
			}
		}

		result := sb.RunCLIInDir(project, "install", "-p")

		result.AssertSuccess(t)
		result.AssertOutputContains(t, "its files are committed")
		if got := sb.ReadFile(filepath.Join(skills, "demo", "SKILL.md")); !strings.Contains(got, "# two") {
			t.Errorf("%s: the committed copy was replaced:\n%s", state, got)
		}
	}
}

// A script reads the warning from the JSON answer.
func TestGitignoreProject_JSONWarnsAboutUnreachableSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	repo, project := filepath.Join(sb.Root, "up"), filepath.Join(sb.Root, "project")
	sb.WriteFile(filepath.Join(repo, "demo", "SKILL.md"), "---\nname: demo\n---\n# D")
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@e.st", "commit", "-qm", "one"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	sb.WriteFile(filepath.Join(project, "README.md"), "# P")
	sb.RunCLIInDir(project, "init", "-p", "--targets", "claude").AssertSuccess(t)

	result := sb.RunCLIInDir(project, "install", "file://"+repo+"//demo", "-p", "--json")

	result.AssertSuccess(t)
	var answer struct{ Warnings []string }
	if err := json.Unmarshal([]byte(result.Stdout), &answer); err != nil {
		t.Fatalf("%v\n%s", err, result.Stdout)
	}
	if got := strings.Join(answer.Warnings, "\n"); !strings.Contains(got, "at a path of this machine") {
		t.Errorf("warnings = %q", got)
	}
}

// A teammate has neither the folder a skill was installed from nor, with a
// local config, the config that lists it, so its files must reach Git.
func TestGitignoreProject_TeammateGetsInstalledSkill(t *testing.T) {
	for name, extra := range map[string][]string{
		"folder of this machine": nil,
		"local config":           {"--config", "local"},
	} {
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			project := filepath.Join(sb.Root, "project")
			sb.WriteFile(filepath.Join(sb.Root, "ext", "SKILL.md"), "---\nname: ext\n---\n# E")
			sb.WriteFile(filepath.Join(project, "README.md"), "# P")
			sb.RunCLIInDir(project, append([]string{"init", "-p", "--targets", "claude"}, extra...)...).AssertSuccess(t)

			result := sb.RunCLIInDir(project, "install", filepath.Join(sb.Root, "ext"), "-p")
			result.AssertSuccess(t)
			result.AssertOutputContains(t, "commit .skillshare/skills/ext")

			for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}} {
				cmd := exec.Command("git", args...)
				cmd.Dir = project
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, out)
				}
			}
			cmd := exec.Command("git", "ls-files", ".skillshare/skills")
			cmd.Dir = project
			out, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(string(out)); got != ".skillshare/skills/ext/SKILL.md" {
				t.Errorf("files teammates get = %q", got)
			}
		})
	}
}

func TestGitignoreProject_PluginInstallOrder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	testutil.RunGit(t, root, "init", "-q")
	sb.WriteFile(filepath.Join(root, "pack/plugin.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"papers","version":"1.0.0","description":"Write notes"}`)
	for _, dir := range []string{"pack/skills/notes", "diary"} {
		sb.WriteFile(filepath.Join(root, dir, "SKILL.md"), "---\nname: "+filepath.Base(dir)+"\ndescription: Notes\n---\nOriginal\n")
	}
	run := func(args ...string) {
		t.Helper()
		sb.RunCLIInDir(root, append(args, "-p", "--json")...).AssertSuccess(t)
	}
	check := func(want string) {
		t.Helper()
		if got := testutil.RunGit(t, root, "status", "--porcelain", "--untracked-files=all", "--", ".skillshare/skills"); got != want {
			t.Errorf("git status = %q, want %q", got, want)
		}
	}
	run("plugin", "unpack", "./pack", "--all-skills", "--no-mcp", "--into", "tools[1]")
	check("")
	run("sync")

	run("install", "./diary")
	run("sync")
	check("")
	const other = ".skillshare/skills/tools1/notes/SKILL.md"
	sb.WriteFile(filepath.Join(root, other), "# Local")
	check("?? " + other)
	const notes = ".skillshare/skills/tools[1]/notes/SKILL.md"
	sb.WriteFile(filepath.Join(root, notes), "---\nname: notes\ndescription: Notes\n---\nMine\n")
	run("plugin", "remove", "papers")
	check("?? " + other + "\n?? " + notes)
	run("install", "./diary", "--force")
	check("?? " + other + "\n?? " + notes)
	cfg, err := config.LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, skill := range cfg.Skills {
		if skill.FullName() == "tools[1]/notes" {
			t.Errorf("released skill still declared: %+v", skill)
		}
	}
}

func TestGitignoreProject_LocalConfigSharesPluginSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Join(sb.Root, "project")
	sb.WriteFile(filepath.Join(root, "pack/plugin.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"papers","version":"1.0.0","description":"Write notes"}`)
	sb.WriteFile(filepath.Join(root, "pack/skills/notes/SKILL.md"), "---\nname: notes\ndescription: Notes\n---\nOriginal\n")
	testutil.RunGit(t, root, "init", "-q")
	sb.RunCLIInDir(root, "init", "-p", "--config", "local", "--targets", "claude").AssertSuccess(t)
	sb.RunCLIInDir(root, "plugin", "unpack", "./pack", "-p", "--all-skills", "--no-mcp", "--into", "tools").AssertSuccess(t)
	if got := testutil.RunGit(t, root, "status", "--porcelain", "--untracked-files=all", "--", ".skillshare/skills"); got != "?? .skillshare/skills/tools/notes/SKILL.md" {
		t.Errorf("want only the unpacked skill visible, got %q", got)
	}
}

func TestGitignoreProject_PluginSourcePortability(t *testing.T) {
	for _, location := range []string{"inside", "outside"} {
		t.Run(location, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("claude")
			testutil.RunGit(t, root, "init", "-q")
			pack := filepath.Join(root, "pack")
			if location == "outside" {
				pack = t.TempDir()
			}
			sb.WriteFile(filepath.Join(pack, "plugin.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"papers","version":"1.0.0","description":"Write notes"}`)
			sb.WriteFile(filepath.Join(pack, "skills/notes/SKILL.md"), "---\nname: notes\ndescription: Notes\n---\nOriginal\n")
			sb.RunCLIInDir(root, "plugin", "unpack", pack, "-p", "--all-skills", "--no-mcp").AssertSuccess(t)
			const rel = ".skillshare/skills/notes/SKILL.md"
			if location == "outside" {
				if got := testutil.RunGit(t, root, "status", "--porcelain", "--untracked-files=all", "--", ".skillshare/skills"); got != "?? "+rel {
					t.Fatalf("want the non-portable copy visible, got %q", got)
				}
				return
			}
			testutil.RunGit(t, root, "add", "pack", ".skillshare")
			testutil.RunGit(t, root, "-c", "user.name=test", "-c", "user.email=t@example.org", "commit", "-qm", "project")
			clone := filepath.Join(t.TempDir(), "clone")
			testutil.RunGit(t, root, "clone", "-q", root, clone)
			if _, err := os.Stat(filepath.Join(clone, rel)); !os.IsNotExist(err) {
				t.Fatalf("expected no copied skill before restore: %v", err)
			}
			if err := os.Rename(pack, pack+"-away"); err != nil {
				t.Fatal(err)
			}
			sb.RunCLIInDir(clone, "plugin", "update", "--all", "-p").AssertSuccess(t)
			if _, err := os.Stat(filepath.Join(clone, rel)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGitignoreProject_CommittedPluginSkillsStayVisible(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	testutil.RunGit(t, root, "init", "-q")
	sb.WriteFile(filepath.Join(root, "pack/plugin.json"), `{"$schema":"https://agent-plugins.org/schemas/1.0.0/plugin.schema.json","name":"papers","version":"1.0.0","description":"Write notes"}`)
	sb.WriteFile(filepath.Join(root, "pack/skills/notes/SKILL.md"), "---\nname: notes\ndescription: Notes\n---\nOriginal\n")
	sb.RunCLIInDir(root, "plugin", "unpack", "./pack", "-p", "--all-skills", "--no-mcp").AssertSuccess(t)
	// Versions up to v0.39.0 added no rule, so the skill was committed.
	if err := os.Remove(filepath.Join(root, ".skillshare/.gitignore")); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, root, "add", ".skillshare/skills/notes")

	sb.WriteFile(filepath.Join(root, "pack/skills/notes/extra.md"), "More\n")
	sb.RunCLIInDir(root, "plugin", "update", "papers", "-p").AssertSuccess(t)
	const extra = ".skillshare/skills/notes/extra.md"
	if got := testutil.RunGit(t, root, "status", "--porcelain", "--", extra); got != "?? "+extra {
		t.Errorf("git status = %q, want the new file of a committed skill visible", got)
	}
}
