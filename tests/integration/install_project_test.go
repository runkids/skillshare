//go:build !online

package integration

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/projects"
	"skillshare/internal/testutil"
)

func TestInstall_GlobalLegacyRelativeRecord(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	writeSkill(t, sb.SourcePath, "alias", "notes", "from-a")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nskills:\n  - name: alias\n    source: ./notes\n")
	cwd := filepath.Join(sb.Home, "b")
	writeSkill(t, cwd, "notes", "notes", "from-b")
	sb.RunCLIInDir(cwd, "install", "./notes", "--update", "-g").AssertSuccess(t)
	if got := sb.ReadFile(filepath.Join(sb.SourcePath, "alias", "SKILL.md")); !strings.HasSuffix(got, "# from-a") {
		t.Errorf("update overwrote the legacy alias: %q", got)
	}
}

func TestInstall_ProjectLocalUpdateTildeRecord(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	cwd := sb.SetupProjectDir("claude")
	writeSkill(t, sb.Home, "notes", "notes", "home")
	sb.RunCLIInDir(cwd, "install", "~/notes", "--name", "alias", "-p").AssertSuccess(t)
	sb.RunCLIInDir(cwd, "install", filepath.Join(sb.Home, "notes"), "--update", "-p").AssertSuccess(t)
	if cfg := sb.ReadFile(filepath.Join(cwd, ".skillshare", "config.yaml")); !strings.Contains(cfg, "source: ~/notes\n") {
		t.Errorf("update lost the portable source: %s", cfg)
	}
}

func TestInstall_ProjectLocalUpdateTrailingSlash(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	cwd := sb.SetupProjectDir("claude")
	const source = "./vendor/slash/notes"
	writeSkill(t, cwd, source, "notes", "initial")
	sb.RunCLIInDir(cwd, "install", source, "--name", "alias", "--into", "slash", "-p").AssertSuccess(t)

	group := filepath.Join(cwd, ".skillshare", "skills", "slash")
	for _, path := range []string{source + "/", filepath.Join(cwd, source)} {
		writeSkill(t, cwd, source, "notes", path)
		sb.RunCLIInDir(cwd, "install", path, "--update", "--into", "slash", "-p").AssertSuccess(t)
		if got := sb.ReadFile(filepath.Join(group, "alias", "SKILL.md")); !strings.HasSuffix(got, "# "+path) {
			t.Errorf("update from %q left stale alias: %q", path, got)
		}
		if sb.FileExists(filepath.Join(group, "notes")) {
			t.Error("update created a duplicate installation")
		}
		if cfg := sb.ReadFile(filepath.Join(cwd, ".skillshare", "config.yaml")); !strings.Contains(cfg, source+"\n") {
			t.Errorf("update from %q changed the recorded source: %s", path, cfg)
		}
	}
}

func TestInstall_ProjectLocalUpdateLiteralTilde(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	cwd := sb.SetupProjectDir("claude")
	writeSkill(t, cwd, "./~/notes", "notes", "project")
	writeSkill(t, sb.Home, "notes", "notes", "home")
	sb.RunCLIInDir(cwd, "install", "./~/notes", "--name", "alias", "-p").AssertSuccess(t)
	sb.RunCLIInDir(cwd, "install", "~/notes", "--update", "-p").AssertSuccess(t)

	skills := filepath.Join(cwd, ".skillshare", "skills")
	for name, body := range map[string]string{"alias": "project", "notes": "home"} {
		if got := sb.ReadFile(filepath.Join(skills, name, "SKILL.md")); !strings.HasSuffix(got, "# "+body) {
			t.Errorf("expected %s to contain %s, got %q", name, body, got)
		}
	}
}

func TestInstallProject_LocalPath(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// Create a source skill to install from
	sourceSkill := filepath.Join(sb.Root, "external-skill")
	os.MkdirAll(sourceSkill, 0755)
	os.WriteFile(filepath.Join(sourceSkill, "SKILL.md"), []byte("---\nname: external-skill\n---\n# External"), 0644)

	result := sb.RunCLIInDir(projectRoot, "install", sourceSkill, "-p")
	result.AssertSuccess(t)

	// Skill name comes from directory name, not frontmatter
	if !sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "external-skill", "SKILL.md")) {
		t.Error("skill should be installed to .skillshare/skills/")
	}
}

// TestInstallProject_GitignoresMetadata follows #759: after init -p and an
// install, Git must treat the per-machine .metadata.json as ignored.
func TestInstallProject_GitignoresMetadata(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := filepath.Join(sb.Root, "project")
	os.MkdirAll(projectRoot, 0755)
	sb.WriteFile(filepath.Join(sb.Root, "external-skill", "SKILL.md"), "---\nname: external-skill\n---\n# External")

	sb.RunCLIInDir(projectRoot, "init", "-p", "--targets", "claude").AssertSuccess(t)
	sb.RunCLIInDir(projectRoot, "install", filepath.Join(sb.Root, "external-skill"), "-p").AssertSuccess(t)

	metadata := filepath.Join(".skillshare", "skills", install.MetadataFileName)
	if !sb.FileExists(filepath.Join(projectRoot, metadata)) {
		t.Fatalf("install should write %s", metadata)
	}
	testutil.RunGit(t, projectRoot, "init", "-q")
	if err := exec.Command("git", "-C", projectRoot, "check-ignore", "-q", metadata).Run(); err != nil {
		t.Errorf("%s should be gitignored (git check-ignore: %v)", metadata, err)
	}
}

func TestInstallProject_RelativeLocalPath_StaysRelative(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	sb.WriteFile(filepath.Join(projectRoot, "vendor", "team-skill", "SKILL.md"), "---\nname: team-skill\n---\n# Team")

	sb.RunCLIInDir(projectRoot, "install", "./vendor/team-skill", "-p").AssertSuccess(t)

	// The project config is committed and replayed on other machines, so a
	// relative source must not be rewritten to this machine's absolute path.
	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "source: ./vendor/team-skill") {
		t.Errorf("project config should keep the relative source, got:\n%s", cfg)
	}
}

func TestInstallProject_CurrentDirectoryRejected(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	os.WriteFile(filepath.Join(projectRoot, "SKILL.md"), []byte("---\nname: project-root\n---\n# Project"), 0644)

	result := sb.RunCLIInDir(projectRoot, "install", "./", "--name", "project-root", "-p", "--skip-audit")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "cannot install the project root into itself")
	result.AssertAnyOutputContains(t, "skillshare install ./my-skill -p")

	if sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "project-root")) {
		t.Fatal("project root install should not create a skill")
	}
}

func TestInstallProject_CustomName(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	sourceSkill := filepath.Join(sb.Root, "my-source")
	os.MkdirAll(sourceSkill, 0755)
	os.WriteFile(filepath.Join(sourceSkill, "SKILL.md"), []byte("---\nname: original\n---\n# S"), 0644)

	result := sb.RunCLIInDir(projectRoot, "install", sourceSkill, "--name", "custom", "-p")
	result.AssertSuccess(t)

	if !sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "custom", "SKILL.md")) {
		t.Error("skill should be installed with custom name")
	}
}

func TestInstallProject_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	sourceSkill := filepath.Join(sb.Root, "dry-skill")
	os.MkdirAll(sourceSkill, 0755)
	os.WriteFile(filepath.Join(sourceSkill, "SKILL.md"), []byte("---\nname: dry\n---\n# D"), 0644)

	result := sb.RunCLIInDir(projectRoot, "install", sourceSkill, "--dry-run", "-p")
	result.AssertSuccess(t)

	if sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "dry")) {
		t.Error("dry-run should not install skill")
	}
}

func TestInstallProject_TrackRequiresGitSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// --track with a non-git source should fail with git-related error
	result := sb.RunCLIInDir(projectRoot, "install", "/some/path", "--track", "-p")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "git repository source")
}

func TestInstallProject_FromConfig_SkipsExisting(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	// Create an already-installed skill
	sb.CreateProjectSkill(projectRoot, "already-here", map[string]string{
		"SKILL.md": "# Already",
	})

	// Write metadata entry so config-based install sees it
	skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
	store, err := install.LoadMetadata(skillsDir)
	if err != nil {
		t.Fatalf("failed to load metadata: %v", err)
	}
	store.Set("already-here", &install.MetadataEntry{
		Source: "someone/skills/already-here",
		Type:   "github",
	})
	if err := store.Save(skillsDir); err != nil {
		t.Fatalf("failed to save metadata: %v", err)
	}

	sb.WriteProjectConfig(projectRoot, `targets:
  - claude
skills:
  - name: already-here
    source: someone/skills/already-here
`)

	// install (no args) → should skip existing
	result := sb.RunCLIInDir(projectRoot, "install", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "skipped")
}

func TestInstallProject_FromConfig_EmptySkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(projectRoot, "install", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "No remote skills")
}

func TestInstallProject_NoSource_WithName_Errors(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(projectRoot, "install", "-p", "--name", "custom")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "require a source argument")
}

func TestInstallProject_NoSource_WithExclude_Errors(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	result := sb.RunCLIInDir(projectRoot, "install", "-p", "--exclude", "skip-me")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "require a source argument")
}

func TestInstallProject_AuditThresholdShortFlag_BlocksHighFinding(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	highPath := filepath.Join(sb.Root, "project-flag-high")
	os.MkdirAll(highPath, 0755)
	os.WriteFile(filepath.Join(highPath, "SKILL.md"),
		[]byte("---\nname: project-flag-high\n---\n# CI helper\nsudo apt-get install -y jq"), 0644)

	result := sb.RunCLIInDir(projectRoot, "install", highPath, "-p", "-T", "high")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "at/above HIGH")

	projectSkillPath := filepath.Join(projectRoot, ".skillshare", "skills", "project-flag-high", "SKILL.md")
	if sb.FileExists(projectSkillPath) {
		t.Error("project install should be blocked when -T high is set")
	}
}

// Regression for #280: config-driven `install -p` must not prune the skills:
// entries it just installed from config.yaml. Uses a subdir source so the
// skill is a plain copy (no .git) — the case the stale store cannot see.
func TestInstallProject_FromConfig_KeepsConfigSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	repoPath := filepath.Join(sb.Root, "cfg-src")
	os.MkdirAll(filepath.Join(repoPath, "skills", "cfg-skill"), 0755)
	os.WriteFile(filepath.Join(repoPath, "skills", "cfg-skill", "SKILL.md"), []byte("---\nname: cfg-skill\n---\n# Cfg"), 0644)
	initGitRepo(t, repoPath)

	sb.WriteProjectConfig(projectRoot, `targets:
  - claude
skills:
  - name: cfg-skill
    source: file://`+repoPath+`//skills/cfg-skill
`)

	sb.RunCLIInDir(projectRoot, "install", "-p").AssertSuccess(t)

	if !sb.FileExists(filepath.Join(projectRoot, ".skillshare", "skills", "cfg-skill", "SKILL.md")) {
		t.Fatal("skill should be installed from config")
	}
	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "name: cfg-skill") {
		t.Errorf("config.yaml lost the skills entry after install -p:\n%s", cfg)
	}
}

// Issue #858: installing a skill again from another source, after an uninstall
// or over the existing copy, must leave the new source in config.yaml and the
// lockfile, since those are what teammates install from.
func TestInstallProject_NewSource_ReplacesConfigSource(t *testing.T) {
	for _, viaUninstall := range []bool{true, false} {
		sb := testutil.NewSandbox(t)
		projectRoot := sb.SetupProjectDir("claude")
		oldRepo := createMultiSkillGitRepo(t, sb, "old-skills", []string{"dev-testy"})
		newRepo := createMultiSkillGitRepo(t, sb, "new-skills", []string{"dev-testy"})
		configPath := filepath.Join(projectRoot, ".skillshare", "config.yaml")

		sb.RunCLIInDir(projectRoot, "install", "file://"+oldRepo+"//dev-testy", "-p").AssertSuccess(t)
		reinstall := []string{"install", "file://" + newRepo, "-s", "dev-testy", "-p"}
		if viaUninstall {
			sb.RunCLIInDir(projectRoot, "uninstall", "dev-testy", "-p", "--force").AssertSuccess(t)
			if cfg := sb.ReadFile(configPath); strings.Contains(cfg, "dev-testy") {
				t.Errorf("uninstall left the skill in config.yaml:\n%s", cfg)
			}
		} else {
			reinstall = append(reinstall, "--force")
		}
		sb.RunCLIInDir(projectRoot, reinstall...).AssertSuccess(t)

		for _, file := range []string{configPath, filepath.Join(projectRoot, ".skillshare", "skills.lock.json")} {
			content := sb.ReadFile(file)
			if strings.Contains(content, oldRepo) || !strings.Contains(content, newRepo) {
				t.Errorf("viaUninstall=%v: %s should name only the new source:\n%s", viaUninstall, filepath.Base(file), content)
			}
		}
		sb.Cleanup()
	}
}

// On a fresh clone the config lists skills that are not installed yet. An
// install from a named source must not drop them from config.yaml.
func TestInstallProject_NamedSource_KeepsSkillsNotInstalledYet(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	repo := createMultiSkillGitRepo(t, sb, "team-skills", []string{"pending", "added"})
	sb.WriteProjectConfig(projectRoot, `targets:
  - claude
skills:
  - name: pending
    source: file://`+repo+`//pending
`)

	sb.RunCLIInDir(projectRoot, "install", "file://"+repo+"//added", "-p").AssertSuccess(t)

	cfg := sb.ReadFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"))
	if !strings.Contains(cfg, "name: pending") || !strings.Contains(cfg, "name: added") {
		t.Errorf("config.yaml should list both skills:\n%s", cfg)
	}
}

// Regression for #1735: after a teammate moved one skill and removed another,
// install -p wrote both old entries back into the shared files.
func TestInstallProject_KeepsWhatATeammateMovedOrRemoved(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	project := sb.SetupProjectDir("claude")
	repo, other := filepath.Join(sb.Root, "remote"), filepath.Join(sb.Root, "other")
	for _, dir := range []string{filepath.Join(repo, "one"), filepath.Join(repo, "two"), filepath.Join(other, "three")} {
		sb.WriteFile(filepath.Join(dir, "SKILL.md"), "---\nname: "+filepath.Base(dir)+"\n---\n")
	}
	initGitRepo(t, repo)
	initGitRepo(t, other)
	source := "file://" + repo + "//"
	sb.RunCLIInDir(project, "install", source+"one", "-p").AssertSuccess(t)
	sb.RunCLIInDir(project, "install", source+"two", "-p").AssertSuccess(t)

	// What the teammate committed: one moved to frontend/one, two removed.
	config := filepath.Join(project, ".skillshare", "config.yaml")
	lock := filepath.Join(project, ".skillshare", "skills.lock.json")
	sb.WriteFile(config, "targets:\n  - claude\nskills:\n  - name: one\n    source: "+source+"one\n    group: frontend\n")
	var pins struct {
		Version int                        `json:"version"`
		Skills  map[string]json.RawMessage `json:"skills"`
	}
	if err := json.Unmarshal([]byte(sb.ReadFile(lock)), &pins); err != nil {
		t.Fatal(err)
	}
	pins.Skills = map[string]json.RawMessage{"frontend/one": pins.Skills["one"]}
	data, err := json.Marshal(pins)
	if err != nil {
		t.Fatal(err)
	}
	sb.WriteFile(lock, string(data))

	assertShared := func(step string, want ...string) {
		t.Helper()
		cfg := sb.ReadFile(config)
		var got struct{ Skills map[string]any }
		if err := json.Unmarshal([]byte(sb.ReadFile(lock)), &got); err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(cfg, "source: "); n != len(want) || len(got.Skills) != len(want) {
			t.Errorf("%s: want only %v declared and pinned, got\n%s\n%v", step, want, cfg, got.Skills)
		}
		for _, name := range want {
			if _, ok := got.Skills[name]; !ok {
				t.Errorf("%s: %s is not pinned: %v", step, name, got.Skills)
			}
		}
	}
	edited := filepath.Join(project, ".skillshare", "skills", "one", "SKILL.md")
	original := sb.ReadFile(edited)
	sb.WriteFile(edited, "---\nname: one\n---\nmy edit\n")
	sb.WriteFile(filepath.Join(project, ".skillshare", "skills", ".skillignore.local"), "/one\n")
	preview := sb.RunCLIInDir(project, "install", "-p", "--dry-run")
	preview.AssertAnyOutputContains(t, "would move from one")
	preview.AssertAnyOutputContains(t, "not in config.yaml: two")
	preview.AssertOutputNotContains(t, "would clone")
	var plan struct{ Moved, Warnings []string }
	planned := sb.RunCLIInDir(project, "install", "-p", "--dry-run", "--json")
	if err := json.Unmarshal([]byte(planned.Stdout), &plan); err != nil || len(plan.Moved) != 1 || len(plan.Warnings) != 1 {
		t.Errorf("--json = %s, %v, want one move and its warning", planned.Stdout, err)
	}
	result := sb.RunCLIInDir(project, "install", "-p")
	result.AssertAnyOutputContains(t, "frontend/one becomes enabled")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "moved from one")
	result.AssertAnyOutputContains(t, "not in config.yaml: two")
	result.AssertAnyOutputContains(t, "skillshare uninstall two -p")
	assertShared("install -p", "frontend/one")
	if ignored := sb.ReadFile(filepath.Join(project, ".skillshare", ".gitignore")); !strings.Contains(ignored, "skills/frontend/one") {
		t.Errorf("Git does not ignore the new path:\n%s", ignored)
	}
	if sb.FileExists(filepath.Dir(edited)) {
		t.Error("the old copy of the moved skill stays")
	}
	edited = filepath.Join(project, ".skillshare", "skills", "frontend", "one", "SKILL.md")
	if body := sb.ReadFile(edited); !strings.Contains(body, "my edit") {
		t.Errorf("the edit did not move along:\n%s", body)
	}
	sb.WriteFile(edited, original)
	sb.RunCLIInDir(project, "install", "file://"+other+"//three", "-p").AssertSuccess(t)
	assertShared("install three", "frontend/one", "three")
	sb.RunCLIInDir(project, "update", "--all", "-p").AssertSuccess(t)
	assertShared("update --all", "frontend/one", "three")
	// Naming the source again is a wish to have the skill in the project.
	sb.RunCLIInDir(project, "install", source+"two", "-p", "--force").AssertSuccess(t)
	assertShared("install two --force", "frontend/one", "three", "two")
	sb.RunCLIInDir(project, "uninstall", "two", "-p", "--force").AssertSuccess(t)
	assertShared("uninstall", "frontend/one", "three")

	// Neither moving another skill nor bringing one back declares a leftover.
	for _, left := range []string{"tools", "tools/inner"} {
		sb.RunCLIInDir(project, "install", source+"two", "-p", "--force", "--into", left).AssertSuccess(t)
	}
	declared, _, found := strings.Cut(sb.ReadFile(config), "- name: two")
	if !found {
		t.Fatalf("two is not declared:\n%s", declared)
	}
	sb.WriteFile(config, strings.TrimRight(declared, " "))
	sb.RunCLIInDir(project, "move", "three", "moved", "-p").AssertSuccess(t)
	assertShared("move", "frontend/one", "moved/three")
	sb.RunCLIInDir(project, "uninstall", "moved/three", "-p", "--force").AssertSuccess(t)
	sb.RunCLIInDir(project, "trash", "restore", "moved/three", "-p").AssertSuccess(t)
	assertShared("trash restore", "frontend/one", "moved/three")
	dry := sb.RunCLIInDir(project, "install", "-p", "--dry-run")
	dry.AssertAnyOutputContains(t, "skillshare uninstall tools/inner/two tools/two -p")
	frozen := sb.RunCLIInDir(project, "install", "-p", "--frozen")
	frozen.AssertSuccess(t)
	frozen.AssertAnyOutputContains(t, "not in config.yaml: tools/inner/two, tools/two")
}

// --frozen checks the lock and changes no installed copy, a moved one included.
func TestInstallProject_FrozenLeavesTheOldPath(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")
	repo := createMultiSkillGitRepo(t, sb, "remote", []string{"one"})
	source := "file://" + repo + "//one"
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	lock := filepath.Join(project, ".skillshare", "skills.lock.json")
	sb.WriteFile(lock, strings.Replace(sb.ReadFile(lock), `"one": {`, `"web/one": {`, 1))
	sb.WriteFile(filepath.Join(project, ".skillshare", "config.yaml"), "targets:\n  - claude\nskills:\n  - name: one\n    source: "+source+"\n    group: web\n")

	result := sb.RunCLIInDir(project, "install", "-p", "--frozen")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "not in config.yaml: one")
	for _, name := range []string{"one", "web/one"} {
		if !sb.FileExists(filepath.Join(project, ".skillshare", "skills", filepath.FromSlash(name), "SKILL.md")) {
			t.Errorf("%s is missing", name)
		}
	}
}

// A team can move a skill and put another one at its old path.
func TestInstallProject_PreviewsASkillAtAPathThatGetsFree(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := sb.SetupProjectDir("claude")
	source := "file://" + createMultiSkillGitRepo(t, sb, "remote", []string{"one"}) + "//one"
	other := "file://" + createMultiSkillGitRepo(t, sb, "other", []string{"one"}) + "//one"
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	sb.WriteFile(filepath.Join(project, ".skillshare", "config.yaml"), "targets:\n  - claude\nskills:\n  - name: one\n    source: "+source+"\n    group: web\n  - name: one\n    source: "+other+"\n")

	preview := sb.RunCLIInDir(project, "install", "-p", "--dry-run")
	preview.AssertSuccess(t)
	preview.AssertAnyOutputContains(t, "would move from one")
	preview.AssertOutputNotContains(t, "already exists")
	result := sb.RunCLIInDir(project, "install", "-p")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "Installed 1 skill, 1 moved")
}

// A skill the config no longer lists comes back when the user installs it again:
// in a folder, and as a tracked repo, which has the record for the skills in it.
func TestInstallProject_DeclaresAgainWhatIsInstalledAgain(t *testing.T) {
	for name, args := range map[string][]string{
		"folder":  {"--into", "tools"},
		"tracked": {"--track", "--into", "tools"},
	} {
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			project := sb.SetupProjectDir("claude")
			repo := filepath.Join(sb.Root, "team")
			sb.WriteFile(filepath.Join(repo, "one", "SKILL.md"), "---\nname: one\n---\n")
			initGitRepo(t, repo)
			install := append([]string{"install", "file://" + repo, "-p", "--skip-audit"}, args...)
			sb.RunCLIInDir(project, install...).AssertSuccess(t)

			config := filepath.Join(project, ".skillshare", "config.yaml")
			declared := func() bool { return strings.Contains(sb.ReadFile(config), "source: file://"+repo) }
			for _, again := range [][]string{install, append(slices.Clone(install), "--force")} {
				sb.WriteFile(config, "targets:\n  - claude\n") // as a teammate left it
				sb.RunCLIInDir(project, "update", "--all", "-p").AssertSuccess(t)
				if declared() {
					t.Fatalf("an update declared it again:\n%s", sb.ReadFile(config))
				}
				sb.RunCLIInDir(project, again...).AssertSuccess(t)
				if !declared() {
					t.Errorf("%v did not declare it:\n%s", again, sb.ReadFile(config))
				}
			}
		})
	}
}

// Uninstalling a folder takes every skill in it, so install -p must not suggest
// that for a leftover that a teammate's skill is now in.
func TestInstallProject_SuggestsNoUninstallThatTakesAnotherSkill(t *testing.T) {
	for name, tc := range map[string]struct {
		below     string // a SKILL.md written by hand below the leftover
		declared  string // what the teammate's config lists
		linked    bool   // the skills folder is a link to another place
		locked    bool   // a folder below the leftover cannot be read
		tracked   bool   // the leftover is a tracked repo with skills of its own
		suggested bool
	}{
		"nothing below":   {suggested: true},
		"linked source":   {linked: true, suggested: true},
		"declared below":  {declared: "skills:\n  - name: other\n    source: SOURCE\n    group: tools\n"},
		"written by hand": {below: "mine"},
		"unreadable":      {locked: true},
		"tracked repo":    {tracked: true, suggested: true},
	} {
		t.Run(name, func(t *testing.T) {
			if tc.locked && (runtime.GOOS == "windows" || os.Geteuid() == 0) {
				t.Skip("needs a folder this user cannot read")
			}
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			project := sb.SetupProjectDir("claude")
			repo := filepath.Join(sb.Root, "remote")
			sb.WriteFile(filepath.Join(repo, "tools", "SKILL.md"), "---\nname: tools\n---\n")
			sb.WriteFile(filepath.Join(repo, "other", "SKILL.md"), "---\nname: other\n---\n")
			initGitRepo(t, repo)
			skills, leftover := filepath.Join(project, ".skillshare", "skills"), "tools"
			if tc.tracked {
				sb.RunCLIInDir(project, "install", "file://"+repo, "--track", "-p").AssertSuccess(t)
				repos, err := filepath.Glob(filepath.Join(skills, "_*"))
				if err != nil || len(repos) != 1 {
					t.Fatalf("tracked repos: %v, %v", repos, err)
				}
				leftover = filepath.Base(repos[0])
			} else {
				sb.RunCLIInDir(project, "install", "file://"+repo+"//tools", "-p").AssertSuccess(t)
			}
			declared := strings.ReplaceAll(tc.declared, "SOURCE", "file://"+repo+"//other")
			sb.WriteFile(filepath.Join(project, ".skillshare", "config.yaml"), "targets:\n  - claude\n"+declared)
			if tc.below != "" {
				sb.WriteFile(filepath.Join(skills, "tools", tc.below, "SKILL.md"), "---\nname: "+tc.below+"\n---\n")
			}
			if tc.linked {
				elsewhere := filepath.Join(sb.Root, "elsewhere")
				if err := os.Rename(skills, elsewhere); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(elsewhere, skills); err != nil {
					t.Fatal(err)
				}
			}
			if tc.locked {
				locked := filepath.Join(skills, "tools", "locked")
				if err := os.Mkdir(locked, 0o000); err != nil {
					t.Fatal(err)
				}
				defer os.Chmod(locked, 0o755) //nolint:errcheck
			}

			result := sb.RunCLIInDir(project, "install", "-p", "--dry-run")

			if tc.declared != "" {
				result.AssertFailure(t)
				result.AssertAnyOutputContains(t, "dest_is_skill")
			} else {
				result.AssertSuccess(t)
			}
			result.AssertAnyOutputContains(t, "not in config.yaml: "+leftover)
			if !tc.suggested {
				result.AssertAnyOutputContains(t, "tools also holds other skills")
			}
			if got := strings.Contains(result.Stdout+result.Stderr, "skillshare uninstall "+leftover); got != tc.suggested {
				t.Errorf("uninstall suggested = %v, want %v:\n%s", got, tc.suggested, result.Stdout+result.Stderr)
			}
		})
	}
}

// A teammate on v0.16 to v0.18 moves the list back to registry.yaml with most
// commands. Nobody removed a skill then.
func TestInstallProject_SuggestsNoUninstallBesideAnOldRegistry(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	project := sb.SetupProjectDir("claude")
	repo := filepath.Join(sb.Root, "remote")
	sb.WriteFile(filepath.Join(repo, "one", "SKILL.md"), "---\nname: one\n---\n")
	initGitRepo(t, repo)
	source := "file://" + repo + "//one"
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)
	sb.WriteFile(filepath.Join(project, ".skillshare", "config.yaml"), "targets:\n  - claude\n")
	sb.WriteFile(filepath.Join(project, ".skillshare", "registry.yaml"), "skills:\n  - name: one\n    source: "+source+"\n")

	result := sb.RunCLIInDir(project, "install", "-p")

	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "registry.yaml is here too")
	if out := result.Stdout + result.Stderr; strings.Contains(out, "skillshare uninstall") {
		t.Errorf("uninstall suggested:\n%s", out)
	}
}

// Installing an agent says nothing about a skill that has its name.
func TestInstallProject_AgentDoesNotDeclareASkillAgain(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	project := sb.SetupProjectDir("claude")
	repo := filepath.Join(sb.Root, "remote")
	sb.WriteFile(filepath.Join(repo, "helper", "SKILL.md"), "---\nname: helper\n---\n")
	initGitRepo(t, repo)
	agents := filepath.Join(sb.Root, "agents-repo")
	sb.WriteFile(filepath.Join(agents, "agents", "helper.md"), "---\nname: helper\n---\nx\n")
	initGitRepo(t, agents)
	sb.RunCLIInDir(project, "install", "file://"+repo+"//helper", "-p").AssertSuccess(t)
	config := filepath.Join(project, ".skillshare", "config.yaml")
	sb.WriteFile(config, "targets:\n  - claude\n") // as a teammate left it

	sb.RunCLIInDir(project, "install", "file://"+agents, "--kind", "agent", "-a", "helper", "-p").AssertSuccess(t)

	if got := sb.ReadFile(config); strings.Contains(got, "skills:") || !strings.Contains(got, "agents:\n  - name: helper") {
		t.Errorf("want only the agent declared:\n%s", got)
	}

	// Nor does an agent that comes with other skills, also when it is there already.
	sb.WriteFile(filepath.Join(agents, "skills", "other", "SKILL.md"), "---\nname: other\n---\n")
	run(t, agents, "git", "add", "-A")
	run(t, agents, "git", "commit", "-m", "a skill")
	sb.RunCLIInDir(project, "install", "file://"+agents, "--all", "-p").AssertSuccess(t)
	got := sb.ReadFile(config)
	if skills, _, _ := strings.Cut(got, "agents:"); strings.Contains(skills, "name: helper") || !strings.Contains(skills, "name: other") {
		t.Errorf("want only other declared as a skill:\n%s", got)
	}
}

// v0.16 to v0.18 listed a project's skills in registry.yaml. Upgrading keeps them
// declared, whichever command runs first.
func TestInstallProject_KeepsTheSkillsOfAnOldRegistry(t *testing.T) {
	for _, first := range []string{"install", "list", "uninstall"} {
		t.Run(first, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			project := sb.SetupProjectDir("claude")
			repo := filepath.Join(sb.Root, "remote")
			for _, name := range []string{"one", "two"} {
				sb.WriteFile(filepath.Join(repo, name, "SKILL.md"), "---\nname: "+name+"\n---\n")
				sb.WriteFile(filepath.Join(project, ".skillshare", "skills", name, "SKILL.md"), "---\nname: "+name+"\n---\n")
			}
			initGitRepo(t, repo)
			source := "file://" + repo + "//"
			registry := filepath.Join(project, ".skillshare", "registry.yaml")
			listed := "skills:\n  - name: one\n    source: " + source + "one\n  - name: two\n    source: " + source + "two\n"
			sb.WriteFile(registry, listed)
			want := []string{"name: one", "name: two"}
			args := []string{first, "-p"}
			if first == "uninstall" {
				args, want = []string{first, "two", "-p", "--force"}, want[:1]
			}

			sb.RunCLIInDir(project, args...).AssertSuccess(t)
			result := sb.RunCLIInDir(project, "install", "-p")

			result.AssertSuccess(t)
			result.AssertOutputNotContains(t, "not in config.yaml")
			config := sb.ReadFile(filepath.Join(project, ".skillshare", "config.yaml"))
			if strings.Count(config, "source: ") != len(want) {
				t.Errorf("want %v declared, got:\n%s", want, config)
			}
			for _, name := range want {
				if !strings.Contains(config, name) {
					t.Errorf("%s is not declared:\n%s", name, config)
				}
			}

			// The file comes back with an old commit: what was uninstalled stays away.
			sb.RunCLIInDir(project, "uninstall", "one", "-p", "--force").AssertSuccess(t)
			sb.WriteFile(registry, listed)
			sb.RunCLIInDir(project, "list", "-p").AssertSuccess(t)
			if config := sb.ReadFile(filepath.Join(project, ".skillshare", "config.yaml")); strings.Contains(config, "name: one") {
				t.Errorf("one was declared again:\n%s", config)
			}
		})
	}
}

func TestInstallProject_ConcurrentRecords(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Join(sb.Root, "project")
	names := []string{"alpha", "beta"}
	start := make(chan struct{})
	results := make(chan *testutil.Result, 2)
	for _, name := range names {
		writeSkill(t, root, name, name, "Notes")
	}
	sb.RunCLIInDir(root, "init", "-p", "--targets", "claude").AssertSuccess(t)
	for _, name := range names {
		go func() {
			<-start
			results <- sb.RunCLIInDir(root, "install", "./"+name, "-p", "--json")
		}()
	}
	close(start)
	a, b := <-results, <-results
	a.AssertSuccess(t)
	b.AssertSuccess(t)
	dir := filepath.Join(root, ".skillshare")
	records := map[string]string{
		"metadata": sb.ReadFile(filepath.Join(dir, "skills", install.MetadataFileName)),
		"config":   sb.ReadFile(filepath.Join(dir, "config.yaml")),
	}
	for _, cmd := range []string{"list", "check"} {
		result := sb.RunCLIInDir(root, cmd, "-p", "--json")
		result.AssertSuccess(t)
		records[cmd] = result.Stdout
	}
	ignore := sb.ReadFile(filepath.Join(dir, ".gitignore"))
	for _, name := range names {
		for view, content := range records {
			if !strings.Contains(content, "./"+name) {
				t.Errorf("%s missing source ./%s: %s", view, name, content)
			}
		}
		if !strings.Contains(ignore, "skills/"+name+"/") {
			t.Errorf("missing %s in %s", name, ignore)
		}
	}
}

func TestInstallProject_WaitsForConfigLock(t *testing.T) {
	for _, tc := range []struct {
		name   string
		dryRun bool
	}{
		{"install", false},
		{"dry run regenerates ignored config", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("claude")
			writeSkill(t, root, "alpha", "alpha", "Notes")
			args := []string{"install", "./alpha", "-p", "--json"}
			blockedPath := filepath.Join(root, ".skillshare", "skills", "alpha")
			path := config.ProjectConfigPath(root)
			if tc.dryRun {
				args = append(args, "--dry-run")
				blockedPath = path
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(filepath.Dir(path), ".gitignore"), []byte("config.yaml\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			release, err := projects.LockConfig(context.Background(), path)
			if err != nil {
				t.Fatal(err)
			}
			defer release()
			done := make(chan *testutil.Result, 1)
			go func() { done <- sb.RunCLIInDir(root, args...) }()
			select {
			case result := <-done:
				t.Fatalf("install exited while locked: %+v", result)
			case <-time.After(150 * time.Millisecond):
			}
			if sb.FileExists(blockedPath) {
				t.Errorf("created %s while locked", blockedPath)
			}
			release()
			(<-done).AssertSuccess(t)
		})
	}
}

// A preview that writes nothing answers at once and leaves no lock behind.
func TestInstallProject_PreviewDoesNotTakeTheLock(t *testing.T) {
	for _, tc := range []struct {
		name string
		init bool
		want string
	}{
		{"project", true, "nothing was written"},
		{"folder without a project", false, "project not initialized"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			state := filepath.Join(sb.Root, "state")
			t.Setenv("XDG_STATE_HOME", state)
			root := filepath.Join(sb.Root, "folder")
			if tc.init {
				root = sb.SetupProjectDir("claude")
			}
			writeSkill(t, root, "alpha", "alpha", "Notes")

			result := sb.RunCLIInDir(root, "install", "./alpha", "-p", "--dry-run")

			result.AssertAnyOutputContains(t, tc.want)
			if sb.FileExists(filepath.Join(state, "skillshare", "projects")) {
				t.Error("the preview took the lock")
			}
		})
	}
}

// A CI user often has no home folder it can write, where the lock would live.
func TestInstallProject_WorksWithoutAPlaceForTheLock(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	writeSkill(t, root, "alpha", "alpha", "Notes")
	blocked := filepath.Join(sb.Root, "blocked")
	sb.WriteFile(blocked, "")
	t.Setenv("XDG_STATE_HOME", blocked)

	installed := sb.RunCLIInDir(root, "install", "./alpha", "-p", "--json")
	installed.AssertSuccess(t)
	var out struct{ Skills, Warnings []string }
	if err := json.Unmarshal([]byte(installed.Stdout), &out); err != nil || len(out.Skills) != 1 ||
		len(out.Warnings) != 1 || !strings.Contains(out.Warnings[0], "not protected from another skillshare command") {
		t.Errorf("--json = %s, %v, want alpha and a warning", installed.Stdout, err)
	}
	frozen := sb.RunCLIInDir(root, "install", "-p", "--frozen")
	frozen.AssertSuccess(t)
	frozen.AssertAnyOutputContains(t, "not protected from another skillshare command")
}

func TestInstallProjectNestedAliasKeepsRelativeSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	app := sb.SetupProjectDir("claude")
	pack := filepath.Join(app, "vendor", "pack")
	if err := os.MkdirAll(filepath.Dir(pack), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(writeLocalPack(t, sb), pack); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(app, "install", "./vendor/pack/skills/notes", "--name", "alias", "-p").AssertSuccess(t)
	cfg := filepath.Join(app, ".skillshare", "config.yaml")
	sb.WriteFile(filepath.Join(pack, "skills", "notes", "SKILL.md"), "---\nname: notes\n---\nv2\n")
	sb.RunCLIInDir(app, "install", pack, "-s", "notes", "--update", "-p").AssertSuccess(t)
	if got := sb.ReadFile(cfg); !strings.Contains(got, "./vendor/pack/skills/notes") {
		t.Fatalf("relative source lost: %s", got)
	}
	if got := sb.ReadFile(filepath.Join(app, ".skillshare", "skills", "alias", "SKILL.md")); !strings.Contains(got, "v2") {
		t.Fatalf("alias not updated: %s", got)
	}
}
