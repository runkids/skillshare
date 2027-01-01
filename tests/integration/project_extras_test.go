//go:build !online

package integration

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// projectExtrasSandbox declares <home>/work/app with the extras block given,
// and puts an AGENTS.md in the project's default extras source.
func projectExtrasSandbox(t *testing.T, project string) (*testutil.Sandbox, string, string) {
	t.Helper()
	sb := testutil.NewSandbox(t)
	extras := filepath.Join(filepath.Dir(sb.SourcePath), "extras")
	sb.WriteFile(filepath.Join(extras, "projects", "app", "AGENTS.md"), "# App instructions")
	root := filepath.Join(sb.Home, "work", "app")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nprojects:\n  " + root + ":\n" + project)
	return sb, extras, root
}

func assertLinkInto(t *testing.T, path, wantPrefix string) {
	t.Helper()
	dest, err := os.Readlink(path)
	if err != nil {
		t.Fatalf("%s is not a link: %v", path, err)
	}
	if !strings.HasPrefix(dest, wantPrefix) {
		t.Fatalf("%s links to %s, want a path under %s", path, dest, wantPrefix)
	}
}

// A project extra with no source or targets reads extras/projects/<name>/ and
// writes into the project root; a relative source resolves against the extras
// source and a relative target path against the project root. A project that
// declares only extras still gets them.
func TestProjectExtras_SyncResolvesAgainstTheProject(t *testing.T) {
	sb, extras, root := projectExtrasSandbox(t, "    extras:\n"+
		"      - name: instructions\n        file: AGENTS.md\n"+
		"      - name: rules\n        source: shared-rules\n        targets:\n          - path: .claude/rules\n")
	defer sb.Cleanup()
	sb.WriteFile(filepath.Join(extras, "shared-rules", "style.md"), "# Style")

	sb.RunCLI("sync", "extras").AssertSuccess(t)

	assertLinkInto(t, filepath.Join(root, "AGENTS.md"), filepath.Join(extras, "projects", "app"))
	assertLinkInto(t, filepath.Join(root, ".claude", "rules", "style.md"), filepath.Join(extras, "shared-rules"))
}

// sync --all syncs project extras too, and a declared project whose folder is
// missing gets none: sync never creates the folder.
func TestProjectExtras_MissingFolderIsSkipped(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()
	gone := filepath.Join(sb.Home, "work", "gone")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nprojects:\n" +
		"  " + root + ":\n    extras:\n      - name: instructions\n        file: AGENTS.md\n" +
		"  " + gone + ":\n    extras:\n      - name: instructions\n        file: AGENTS.md\n")

	sb.RunCLI("sync", "--all").AssertSuccess(t)

	assertLinkInto(t, filepath.Join(root, "AGENTS.md"), filepath.Dir(sb.SourcePath))
	if _, err := os.Stat(gone); !os.IsNotExist(err) {
		t.Fatalf("sync created the missing project folder %s (err %v)", gone, err)
	}
}

// project show lists the project's extras with where each one writes.
func TestProjectExtras_ShowListsThem(t *testing.T) {
	sb, _, _ := projectExtrasSandbox(t, "    targets: [claude]\n    skills: {}\n    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()

	result := sb.RunCLI("project", "show", "app")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "instructions")
	result.AssertOutputContains(t, "AGENTS.md")
}

func TestProjectExtras_RemoveLocalOverrideClearsOnlyAddedTarget(t *testing.T) {
	sb, extras, root := projectExtrasSandbox(t, "    targets: [claude]\n    skills: {}\n    extras:\n      - name: rules\n        targets:\n          - path: .claude/rules\n")
	defer sb.Cleanup()
	source := filepath.Join(extras, "projects", "app")
	sb.WriteFile(filepath.Join(source, "guide.md"), "guide")
	sb.RunCLI("project", "localize", "app").AssertSuccess(t)
	sb.RunCLI("extras", "app@rules", "--add-target", ".cursor/rules", "-g").AssertSuccess(t)
	sb.RunCLI("project", "sync", "app").AssertSuccess(t)

	shared := filepath.Join(root, ".claude", "rules")
	local := filepath.Join(root, ".cursor", "rules")
	for _, flag := range []string{"--dry-run", "--yes"} {
		r := sb.RunCLI("project", "remove", "app", flag, "--json")
		r.AssertSuccess(t)
		removed, _ := projectJSON(t, r)["detach"].(map[string]any)["removed"].([]any)
		if !slices.Contains(removed, any(local)) || slices.Contains(removed, any(shared)) {
			t.Fatalf("%s removed = %v, want only the local rules target removed", flag, removed)
		}
		assertLinkInto(t, filepath.Join(shared, "guide.md"), source)
		if flag == "--dry-run" {
			assertLinkInto(t, filepath.Join(local, "guide.md"), source)
		}
	}
	if _, err := os.Lstat(filepath.Join(local, "guide.md")); !os.IsNotExist(err) {
		t.Fatalf("project remove left the local rules link (err %v)", err)
	}
}

// project remove takes the project's extras out of its folder.
func TestProjectExtras_RemoveRestoresTheirTargets(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    targets: [claude]\n    skills: {}\n    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()
	sb.RunCLI("sync", "--all").AssertSuccess(t)
	assertLinkInto(t, filepath.Join(root, "AGENTS.md"), filepath.Dir(sb.SourcePath))

	sb.RunCLI("project", "remove", "app", "--yes").AssertSuccess(t)

	if _, err := os.Lstat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("project remove left AGENTS.md in the project (err %v)", err)
	}
}

func TestProjectExtras_RemoveAfterRenameRestoresTheirTargets(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    targets: [claude]\n    skills: {}\n    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()
	path := filepath.Join(root, "AGENTS.md")
	sb.WriteFile(path, "personal")
	sb.RunCLI("sync", "extras", "--force").AssertSuccess(t)
	assertLinkInto(t, path, filepath.Dir(sb.SourcePath))

	sb.RunCLI("project", "edit", "app", "--name", "journal").AssertSuccess(t)
	sb.RunCLI("project", "remove", "journal", "--yes").AssertSuccess(t)

	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("expected a restored regular file, got %v", info.Mode())
	}
	if data := sb.ReadFile(path); data != "personal" {
		t.Fatalf("restored AGENTS.md = %q, want personal", data)
	}
}

// A directory extra with an extension and no mode syncs as copy, so removing
// the project clears the generated files and their manifest the same way.
func TestProjectExtras_RemoveClearsExtensionOutputWithoutMode(t *testing.T) {
	sb, extras, root := projectExtrasSandbox(t, "    targets: [claude]\n    skills: {}\n    extras:\n      - name: cmds\n        source: cmds\n        targets:\n          - path: out\n            extension: upper\n")
	defer sb.Cleanup()
	extDir := filepath.Join(sb.Home, ".config", "skillshare", "extensions", "upper")
	sb.WriteFile(filepath.Join(extDir, "extension.yaml"), "run: [\"tr\", \"a-z\", \"A-Z\"]\noutput_ext: toml\n")
	sb.WriteFile(filepath.Join(extras, "cmds", "hello.md"), "body")
	sb.RunCLI("sync", "--all").AssertSuccess(t)
	if _, err := os.Stat(filepath.Join(root, "out", "hello.toml")); err != nil {
		t.Fatalf("sync did not generate the output: %v", err)
	}

	res := sb.RunCLI("project", "remove", "app", "--yes")
	res.AssertSuccess(t)

	if entries, _ := os.ReadDir(filepath.Join(root, "out")); len(entries) != 0 {
		t.Fatalf("project remove left %v in the target\n%s", entries, res.Output())
	}
}

// With git_exclude on, the project's extras are kept out of git status.
func TestProjectExtras_GitExcludeCoversThem(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    git_exclude: true\n    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()
	testutil.RunGit(t, root, "init", "-q")

	sb.RunCLI("sync", "--all").AssertSuccess(t)
	assertLinkInto(t, filepath.Join(root, "AGENTS.md"), filepath.Dir(sb.SourcePath))

	if got := testutil.RunGit(t, root, "status", "--porcelain", "--untracked-files=all"); got != "" {
		t.Fatalf("git status after sync:\n%s\nwant it clean", got)
	}
}

// A project extra whose relative target leaves the project folder is refused.
func TestProjectExtras_TargetOutsideTheProjectIsRefused(t *testing.T) {
	sb, _, _ := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n        targets:\n          - path: ../other\n")
	defer sb.Cleanup()

	result := sb.RunCLI("sync", "extras")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "../other")
}

// project localize copies the extras to this machine's declaration, which
// then replaces the config.yaml one, with the rest of the project.
func TestProjectExtras_LocalizeCarriesThem(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    targets: [claude]\n    skills: {}\n    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()

	sb.RunCLI("project", "localize", "app").AssertSuccess(t)

	r := sb.RunCLI("project", "show", "app", "--json")
	r.AssertSuccess(t)
	p := projectJSON(t, r)["project"].(map[string]any)
	if extras, _ := p["extras"].([]any); p["origin"] != "local" || len(extras) != 1 {
		t.Fatalf("after localize: origin %v, extras %v; want local with one extra", p["origin"], p["extras"])
	}
	sb.RunCLI("sync", "--all").AssertSuccess(t)
	assertLinkInto(t, filepath.Join(root, "AGENTS.md"), filepath.Dir(sb.SourcePath))
}

// Symlink mode would replace the project folder itself with a link, so a
// project extra cannot use it on the folder.
func TestProjectExtras_SymlinkOnTheFolderIsRefused(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    extras:\n      - name: rules\n        targets:\n          - path: .\n            mode: symlink\n")
	defer sb.Cleanup()
	sb.WriteFile(filepath.Join(root, "README.md"), "# App")

	result := sb.RunCLI("sync", "extras", "--force")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "symlink")
	if _, err := os.Stat(filepath.Join(root, "README.md")); err != nil {
		t.Fatalf("project file gone after sync: %v", err)
	}
}

// A project extra and a top-level extra that would both own one file are
// refused, as two top-level extras are.
func TestProjectExtras_ConflictWithATopLevelExtraIsRefused(t *testing.T) {
	sb, extras, root := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()
	sb.WriteFile(filepath.Join(extras, "team", "AGENTS.md"), "# Team")
	data, _ := os.ReadFile(sb.ConfigPath)
	sb.WriteConfig(string(data) + "extras:\n  - name: team\n    file: AGENTS.md\n    targets:\n      - path: " + root + "\n")

	result := sb.RunCLI("sync", "extras")

	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "shared file")
}

// pull syncs the extras a config declares only inside projects.
func TestProjectExtras_PullSyncsThem(t *testing.T) {
	requireWorkingGit(t)
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	base := filepath.Dir(sb.ConfigPath)
	root := filepath.Join(sb.Home, "work", "app")
	grMkdir(t, root)
	grMkdir(t, filepath.Join(base, "skills"))
	sb.WriteConfig("git_root: root\nsources:\n  skills: " + filepath.Join(base, "skills") + "\ntargets: {}\nprojects:\n  " + root +
		":\n    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	bareRepo := testutil.SetupBareRemoteRepo(t, t.TempDir())
	testutil.RunGit(t, base, "init")
	testutil.ConfigureGitUser(t, base)
	grWrite(t, filepath.Join(base, ".gitignore"), "config.yaml\n")
	testutil.RunGit(t, base, "add", "-A")
	testutil.RunGit(t, base, "commit", "-m", "initial")
	testutil.RunGit(t, base, "branch", "-M", "main")
	testutil.RunGit(t, base, "remote", "add", "origin", bareRepo)
	testutil.RunGit(t, base, "push", "-u", "origin", "main")
	testutil.RunGit(t, bareRepo, "symbolic-ref", "HEAD", "refs/heads/main")
	other := filepath.Join(t.TempDir(), "other")
	testutil.RunGit(t, "", "clone", "-b", "main", bareRepo, other)
	testutil.ConfigureGitUser(t, other)
	grWrite(t, filepath.Join(other, "extras", "projects", "app", "AGENTS.md"), "# App\n")
	testutil.RunGit(t, other, "add", "-A")
	testutil.RunGit(t, other, "commit", "-m", "add instructions")
	testutil.RunGit(t, other, "push", "origin", "main")

	sb.RunCLI("pull").AssertSuccess(t)

	assertLinkInto(t, filepath.Join(root, "AGENTS.md"), filepath.Join(base, "extras", "projects", "app"))
}

// project remove --dry-run lists the extras files it would take out, and
// leaves them.
func TestProjectExtras_RemoveDryRunListsThem(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    targets: [claude]\n    skills: {}\n    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()
	sb.RunCLI("sync", "--all").AssertSuccess(t)

	r := sb.RunCLI("project", "remove", "app", "--dry-run", "--json")

	r.AssertSuccess(t)
	removed, _ := projectJSON(t, r)["detach"].(map[string]any)["removed"].([]any)
	if !slices.Contains(removed, any(filepath.Join(root, "AGENTS.md"))) {
		t.Fatalf("dry run removed = %v, want %s", removed, filepath.Join(root, "AGENTS.md"))
	}
	assertLinkInto(t, filepath.Join(root, "AGENTS.md"), filepath.Dir(sb.SourcePath))
}

// A single-file extra links only its file, so symlink mode on the folder is
// fine there.
func TestProjectExtras_SingleFileSymlinkOnTheFolderSyncs(t *testing.T) {
	sb, extras, root := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n        targets:\n          - path: .\n            mode: symlink\n            as: CLAUDE.md\n")
	defer sb.Cleanup()

	sb.RunCLI("sync", "extras").AssertSuccess(t)

	assertLinkInto(t, filepath.Join(root, "CLAUDE.md"), filepath.Join(extras, "projects", "app"))
}

// project sync syncs the project's extras, also for a project that declares
// nothing else, and reports them.
func TestProjectExtras_ProjectSyncSyncsThem(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()

	r := sb.RunCLI("project", "sync", "app", "--json")

	r.AssertSuccess(t)
	assertLinkInto(t, filepath.Join(root, "AGENTS.md"), filepath.Dir(sb.SourcePath))
	extras, _ := projectJSON(t, r)["sync"].(map[string]any)["extras"].([]any)
	if len(extras) != 1 || extras[0].(map[string]any)["name"] != "app@instructions" {
		t.Fatalf("sync extras = %v, want app@instructions", extras)
	}
}

// project edit --sync syncs the project's extras with its skills, and the
// saved declaration gains no empty targets list.
func TestProjectExtras_EditSyncSyncsThem(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    targets: [claude]\n    skills: {}\n    extras:\n      - name: instructions\n        source: projects/app\n        file: AGENTS.md\n")
	defer sb.Cleanup()

	r := sb.RunCLI("project", "edit", "app", "--name", "web", "--sync")

	r.AssertSuccess(t)
	r.AssertOutputContains(t, "web@instructions")
	assertLinkInto(t, filepath.Join(root, "AGENTS.md"), filepath.Dir(sb.SourcePath))
	if data, _ := os.ReadFile(sb.ConfigPath); strings.Contains(string(data), "targets: []") {
		t.Fatalf("saved config has an empty targets list:\n%s", data)
	}
}

// project sync warns when a project extra's source folder is missing.
func TestProjectExtras_ProjectSyncWarnsOnMissingSource(t *testing.T) {
	sb, _, _ := projectExtrasSandbox(t, "    extras:\n      - name: rules\n        source: missing\n")
	defer sb.Cleanup()

	r := sb.RunCLI("project", "sync", "app")

	r.AssertSuccess(t)
	r.AssertOutputContains(t, "app@rules")
	r.AssertAnyOutputContains(t, "does not exist")
}

// A top-level extra whose source folder holds a project extra's source would
// deliver that project's files too, so sync and extras init refuse it.
func TestProjectExtras_TopLevelSourceHoldingThemIsRefused(t *testing.T) {
	sb, extras, _ := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()
	elsewhere := filepath.Join(sb.Home, "elsewhere")

	init := sb.RunCLI("extras", "init", "projects", "--target", elsewhere)

	init.AssertFailure(t)
	init.AssertAnyOutputContains(t, "app@instructions")
	data, _ := os.ReadFile(sb.ConfigPath)
	sb.WriteConfig(string(data) + "extras:\n  - name: projects\n    targets:\n      - path: " + elsewhere + "\n")
	sb.WriteFile(filepath.Join(extras, "projects", "notes.md"), "# Notes")
	r := sb.RunCLI("sync", "extras")
	r.AssertFailure(t)
	r.AssertAnyOutputContains(t, "app@instructions")
	if _, err := os.Lstat(filepath.Join(elsewhere, "app")); !os.IsNotExist(err) {
		t.Fatalf("sync delivered the project's source into %s (err %v)", elsewhere, err)
	}
}

// extras list includes a project's extras, named <project>@<extra>, with the
// project in --json.
func TestProjectExtras_ExtrasListShowsThem(t *testing.T) {
	sb, _, _ := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()

	r := sb.RunCLI("extras", "list", "--json")

	r.AssertSuccess(t)
	r.AssertOutputContains(t, `"name": "app@instructions"`)
	r.AssertOutputContains(t, `"project": "app"`)
}

// extras init creates a directory extra inside a project. Its targets are
// relative to the project folder, its source is its own folder, and sync
// delivers it.
func TestProjectExtras_InitCreatesADirectoryExtra(t *testing.T) {
	sb, extras, root := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()

	sb.RunCLI("extras", "init", "app@rules", "--target", ".claude/rules").AssertSuccess(t)

	data, _ := os.ReadFile(sb.ConfigPath)
	if !strings.Contains(string(data), "source: projects/app/rules") || !strings.Contains(string(data), "path: .claude/rules") {
		t.Fatalf("config.yaml:\n%s", data)
	}
	sb.WriteFile(filepath.Join(extras, "projects", "app", "rules", "style.md"), "# Style")
	sb.RunCLI("sync", "extras").AssertSuccess(t)
	assertLinkInto(t, filepath.Join(root, ".claude", "rules", "style.md"), filepath.Join(extras, "projects", "app", "rules"))
}

// A single-file extra with no target delivers to the folder and keeps the
// project's default source.
func TestProjectExtras_InitFileExtraDefaultsToTheFolder(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    targets: []\n")
	defer sb.Cleanup()

	sb.RunCLI("extras", "init", "app@instructions", "--file", "AGENTS.md").AssertSuccess(t)

	data, _ := os.ReadFile(sb.ConfigPath)
	if strings.Contains(string(data), "projects/app") || strings.Contains(string(data), "path:") {
		t.Fatalf("config.yaml has more than name and file:\n%s", data)
	}
	sb.RunCLI("sync", "extras").AssertSuccess(t)
	assertLinkInto(t, filepath.Join(root, "AGENTS.md"), filepath.Dir(sb.SourcePath))
}

// A target outside the project folder is refused and names the folder.
func TestProjectExtras_InitTargetOutsideTheFolderIsRefused(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    targets: []\n")
	defer sb.Cleanup()
	before, _ := os.ReadFile(sb.ConfigPath)

	for _, target := range []string{"../elsewhere", filepath.Join(sb.Home, "elsewhere")} {
		r := sb.RunCLI("extras", "init", "app@rules", "--target", target)
		r.AssertFailure(t)
		r.AssertAnyOutputContains(t, root)
	}
	if after, _ := os.ReadFile(sb.ConfigPath); string(after) != string(before) {
		t.Fatalf("a refused init changed config.yaml:\n%s", after)
	}
}

// A project extra name is refused in project mode, given or detected from
// .skillshare/, and says to use -g.
func TestProjectExtras_ProjectModeRefusesTheName(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()
	sb.WriteFile(filepath.Join(root, ".skillshare", "config.yaml"), "targets: []\n")

	for _, args := range [][]string{
		{"extras", "remove", "app@instructions", "--force"},
		{"extras", "app@instructions", "--mode", "copy"},
		{"extras", "init", "app@rules", "--target", "."},
	} {
		r := sb.RunCLIInDir(root, args...)
		r.AssertFailure(t)
		r.AssertAnyOutputContains(t, "-g")
	}
	r := sb.RunCLI("extras", "remove", "app@instructions", "--force", "-p")
	r.AssertFailure(t)
	r.AssertAnyOutputContains(t, "-g")
}

func TestProjectExtras_UnknownProjectIsReported(t *testing.T) {
	sb, _, _ := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()

	r := sb.RunCLI("extras", "remove", "nope@x", "--force")

	r.AssertFailure(t)
	r.AssertAnyOutputContains(t, "project not found")
}

// remove drops the declaration and leaves the delivered file; --prune takes
// it out too.
func TestProjectExtras_RemovePruneOrNot(t *testing.T) {
	for _, prune := range []bool{false, true} {
		name := "keeps"
		args := []string{"extras", "remove", "app@instructions", "--force"}
		if prune {
			name, args = "prunes", append(args, "--prune")
		}
		t.Run(name, func(t *testing.T) {
			sb, _, root := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n")
			defer sb.Cleanup()
			sb.RunCLI("sync", "extras").AssertSuccess(t)

			sb.RunCLI(args...).AssertSuccess(t)

			if data, _ := os.ReadFile(sb.ConfigPath); strings.Contains(string(data), "instructions") {
				t.Fatalf("extra still declared:\n%s", data)
			}
			if _, err := os.Lstat(filepath.Join(root, "AGENTS.md")); (err == nil) == prune {
				t.Fatalf("prune=%v but AGENTS.md present = %v", prune, err == nil)
			}
		})
	}
}

// An extension target implies copy mode, so removing the extra with --prune
// clears the generated files and their manifest.
func TestProjectExtras_RemovePruneClearsExtensionOutput(t *testing.T) {
	sb, extras, root := projectExtrasSandbox(t, "    extras:\n      - name: cmds\n        source: cmds\n        targets:\n          - path: out\n            extension: upper\n")
	defer sb.Cleanup()
	extDir := filepath.Join(sb.Home, ".config", "skillshare", "extensions", "upper")
	sb.WriteFile(filepath.Join(extDir, "extension.yaml"), "run: [\"tr\", \"a-z\", \"A-Z\"]\noutput_ext: toml\n")
	sb.WriteFile(filepath.Join(extras, "cmds", "hello.md"), "body")
	sb.RunCLI("sync", "extras").AssertSuccess(t)
	if _, err := os.Stat(filepath.Join(root, "out", "hello.toml")); err != nil {
		t.Fatalf("sync did not generate the output: %v", err)
	}

	r := sb.RunCLI("extras", "remove", "app@cmds", "--force", "--prune")

	r.AssertSuccess(t)
	if entries, _ := os.ReadDir(filepath.Join(root, "out")); len(entries) != 0 {
		t.Fatalf("prune left %v in the target\n%s", entries, r.Output())
	}
}

// --add-target and --remove-target take paths relative to the folder. The
// last target cannot go, and a path outside the folder is refused.
func TestProjectExtras_TargetsAreEditedInTheFolder(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()

	sb.RunCLI("extras", "app@instructions", "--add-target", "docs").AssertSuccess(t)
	sb.RunCLI("sync", "extras").AssertSuccess(t)
	assertLinkInto(t, filepath.Join(root, "docs", "AGENTS.md"), filepath.Dir(sb.SourcePath))
	assertLinkInto(t, filepath.Join(root, "AGENTS.md"), filepath.Dir(sb.SourcePath))

	sb.RunCLI("extras", "app@instructions", "--remove-target", "docs", "--prune").AssertSuccess(t)
	if _, err := os.Lstat(filepath.Join(root, "docs", "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("--prune left docs/AGENTS.md (err %v)", err)
	}
	last := sb.RunCLI("extras", "app@instructions", "--remove-target", ".")
	last.AssertFailure(t)
	last.AssertAnyOutputContains(t, "remove the extra")
	outside := sb.RunCLI("extras", "app@instructions", "--add-target", "../x")
	outside.AssertFailure(t)
	outside.AssertAnyOutputContains(t, root)
}

// --mode and --flatten change the target a project extra has by default.
func TestProjectExtras_ModeAndFlatten(t *testing.T) {
	sb, _, _ := projectExtrasSandbox(t, "    extras:\n      - name: rules\n        source: rules\n        targets:\n          - path: out\n")
	defer sb.Cleanup()

	sb.RunCLI("extras", "app@rules", "--mode", "copy").AssertSuccess(t)
	sb.RunCLI("extras", "app@rules", "--flatten").AssertSuccess(t)

	data, _ := os.ReadFile(sb.ConfigPath)
	if !strings.Contains(string(data), "mode: copy") || !strings.Contains(string(data), "flatten: true") {
		t.Fatalf("config.yaml:\n%s", data)
	}
}

// An edit of a machine-local project is saved in this machine's registry and
// leaves config.yaml as it was.
func TestProjectExtras_EditOfALocalProjectLeavesConfigYAML(t *testing.T) {
	sb, _, _ := projectExtrasSandbox(t, "    targets: [claude]\n    skills: {}\n    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()
	sb.RunCLI("project", "localize", "app").AssertSuccess(t)
	before, _ := os.ReadFile(sb.ConfigPath)

	sb.RunCLI("extras", "init", "app@rules", "--target", "rules").AssertSuccess(t)

	if after, _ := os.ReadFile(sb.ConfigPath); string(after) != string(before) {
		t.Fatalf("config.yaml changed:\n%s", after)
	}
	r := sb.RunCLI("project", "show", "app", "--json")
	if extras, _ := projectJSON(t, r)["project"].(map[string]any)["extras"].([]any); len(extras) != 2 {
		t.Fatalf("project extras = %v, want 2", extras)
	}
}

// A project whose folder is gone can still have its extras edited.
func TestProjectExtras_MissingFolderCanBeEdited(t *testing.T) {
	sb, _, root := projectExtrasSandbox(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n")
	defer sb.Cleanup()
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}

	sb.RunCLI("extras", "remove", "app@instructions", "--force", "--prune").AssertSuccess(t)

	if data, _ := os.ReadFile(sb.ConfigPath); strings.Contains(string(data), "instructions") {
		t.Fatalf("extra still declared:\n%s", data)
	}
}

// collect pulls files a target holds into the extra's own source.
func TestProjectExtras_CollectUsesTheProjectFolder(t *testing.T) {
	sb, extras, root := projectExtrasSandbox(t, "    extras:\n      - name: rules\n        source: rules\n        targets:\n          - path: out\n")
	defer sb.Cleanup()
	sb.WriteFile(filepath.Join(root, "out", "mine.md"), "# Mine")

	sb.RunCLI("extras", "collect", "app@rules").AssertSuccess(t)

	if _, err := os.Stat(filepath.Join(extras, "rules", "mine.md")); err != nil {
		t.Fatalf("file not collected: %v", err)
	}
}

// sharedImportSandbox declares the same import twice: as a top-level extra and
// as an extra of the project, both reading TEAM.md into the project's CLAUDE.md.
func sharedImportSandbox(t *testing.T) (*testutil.Sandbox, string) {
	t.Helper()
	sb, extras, root := projectExtrasSandbox(t, "")
	team := filepath.Join(extras, "team")
	sb.WriteFile(filepath.Join(team, "TEAM.md"), "# Team")
	target := "        file: TEAM.md\n        source: " + team + "\n        targets:\n          - path: %s\n            as: CLAUDE.md\n            mode: import\n"
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: team\n" +
		strings.Replace(fmt.Sprintf(target, root), "        ", "    ", -1) +
		"projects:\n  " + root + ":\n    extras:\n      - name: team\n" + fmt.Sprintf(target, "."))
	sb.RunCLI("sync", "extras").AssertSuccess(t)
	if data, err := os.ReadFile(filepath.Join(root, "CLAUDE.md")); err != nil || !strings.Contains(string(data), "TEAM.md") {
		t.Fatalf("CLAUDE.md after sync: %q, %v", data, err)
	}
	return sb, root
}

// Clearing a project's extras leaves what a top-level extra still delivers to
// the same place.
func TestProjectExtras_PruneKeepsWhatATopLevelExtraStillDelivers(t *testing.T) {
	for name, args := range map[string][]string{
		"extras remove":  {"extras", "remove", "app@team", "--force", "--prune"},
		"project remove": {"project", "remove", "app", "--yes"},
	} {
		t.Run(name, func(t *testing.T) {
			sb, root := sharedImportSandbox(t)
			defer sb.Cleanup()

			sb.RunCLI(args...).AssertSuccess(t)

			if data, _ := os.ReadFile(filepath.Join(root, "CLAUDE.md")); !strings.Contains(string(data), "TEAM.md") {
				t.Fatalf("CLAUDE.md lost the import the top-level extra still delivers: %q", data)
			}
		})
	}
}

func TestProjectExtras_GitExcludePreservesMatchingLocalFile(t *testing.T) {
	sb, extras, root := projectExtrasSandbox(t, "    git_exclude: true\n    extras:\n      - name: rules\n        source: projects/app/rules\n        targets:\n          - path: .claude/rules\n            mode: merge\n")
	defer sb.Cleanup()
	testutil.RunGit(t, root, "init", "-q")
	src := filepath.Join(extras, "projects", "app", "rules")
	dst := filepath.Join(root, ".claude", "rules")
	sb.WriteFile(filepath.Join(src, "own.md"), "same")
	sb.WriteFile(filepath.Join(src, "new.md"), "delivered")
	local := filepath.Join(dst, "own.md")
	sb.WriteFile(local, "same")

	sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
	assertLinkInto(t, filepath.Join(dst, "new.md"), src)
	sb.WriteFile(local, "same\nDraft")
	if got := gitStatus(t, root); got != "?? .claude/rules/own.md" {
		t.Fatalf("git status after local edit: %q, want only own.md visible", got)
	}
}

func TestDiffProject_ExtraTargetsAreInSyncAfterSync(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	sb.WriteFile(filepath.Join(root, ".skillshare", "extras", "guide", "GUIDE.md"), "# Guide")
	sb.WriteFile(filepath.Join(root, ".skillshare", "extras", "rules", "a.md"), "# A")
	sb.WriteProjectConfig(root, `targets:
  - claude
extras:
  - name: guide
    file: GUIDE.md
    targets:
      - path: .claude/linked
        mode: symlink
      - path: .claude/imported
        mode: import
      - path: ~/linked
        mode: symlink
  - name: rules
    targets:
      - path: .claude/rules
      - path: ~/rules
`)
	sb.RunCLIInDir(root, "sync", "extras", "-p").AssertSuccess(t)

	result := sb.RunCLIInDir(root, "diff", "-p", "--json")
	result.AssertSuccess(t)
	var diff struct {
		Extras []struct {
			Target string
			Synced bool
		}
	}
	if err := json.Unmarshal([]byte(result.Stdout), &diff); err != nil {
		t.Fatal(err)
	}
	var synced []string
	for _, e := range diff.Extras {
		if e.Synced {
			synced = append(synced, e.Target)
		}
	}
	want := []string{".claude/linked", ".claude/imported", "~/linked", ".claude/rules", "~/rules"}
	if !slices.Equal(synced, want) {
		t.Errorf("in sync: %q, want %q\n%s", synced, want, result.Stdout)
	}
}
