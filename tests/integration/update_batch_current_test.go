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

type updateCounts struct {
	Updated  int `json:"updated"`
	UpToDate int `json:"up_to_date"`
	Skipped  int `json:"skipped"`
}

func runUpdateAllJSON(t *testing.T, sb *testutil.Sandbox, extra ...string) updateCounts {
	t.Helper()
	args := append([]string{"update", "--all", "--skip-audit", "--json"}, extra...)
	result := sb.RunCLI(args...)
	result.AssertSuccess(t)
	var counts updateCounts
	if err := json.Unmarshal([]byte(result.Stdout), &counts); err != nil {
		t.Fatalf("parse update JSON: %v\n%s", err, result.Stdout)
	}
	return counts
}

// setupGroupedSkills pushes skills/<name> for each name to a bare repo and
// installs them, returning the work clone used to push later changes.
func setupGroupedSkills(t *testing.T, sb *testutil.Sandbox, names ...string) (remote, work string) {
	t.Helper()
	remote = filepath.Join(sb.Root, "grouped.git")
	work = filepath.Join(sb.Root, "grouped-work")
	gitInit(t, remote, true)
	gitClone(t, remote, work)
	for _, name := range names {
		writeGroupedSkill(t, work, name, "v1")
	}
	gitAddCommit(t, work, "add skills")
	gitPush(t, work)
	for _, name := range names {
		sb.RunCLI("install", "file://"+remote+"//skills/"+name, "--skip-audit").AssertSuccess(t)
	}
	return remote, work
}

func writeGroupedSkill(t *testing.T, work, name, marker string) {
	t.Helper()
	dir := filepath.Join(work, "skills", name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	body := "---\nname: " + name + "\n---\n# " + name + " " + marker + "\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

// update --all used to reinstall every grouped skill on every run because its
// "already current" check read sidecars that no longer exist.
func TestUpdateAll_UnchangedGroupedSkillsAreUpToDate(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	_, work := setupGroupedSkills(t, sb, "alpha", "beta")

	if got := runUpdateAllJSON(t, sb); got.Updated != 0 || got.UpToDate != 2 {
		t.Fatalf("unchanged upstream: got %+v, want 0 updated and 2 up to date", got)
	}
	for _, name := range []string{"alpha", "beta"} {
		if _, err := os.Stat(filepath.Join(sb.SourcePath, name, install.MetaFileName)); !os.IsNotExist(err) {
			t.Fatalf("%s: update must not write a sidecar, stat err=%v", name, err)
		}
	}

	writeGroupedSkill(t, work, "alpha", "v2")
	gitAddCommit(t, work, "change alpha")
	gitPush(t, work)

	if got := runUpdateAllJSON(t, sb); got.Updated != 1 || got.UpToDate != 1 {
		t.Fatalf("one skill changed: got %+v, want 1 updated and 1 up to date", got)
	}
	if data := sb.ReadFile(filepath.Join(sb.SourcePath, "alpha", "SKILL.md")); !strings.Contains(data, "alpha v2") {
		t.Fatalf("alpha not updated:\n%s", data)
	}

	if got := runUpdateAllJSON(t, sb, "--force"); got.Updated != 2 || got.UpToDate != 0 {
		t.Fatalf("--force: got %+v, want 2 updated", got)
	}
}

// Project mode shares the batch path; unchanged skills must stay up to date
// there too.
func TestUpdateProject_UnchangedGroupedSkillsAreUpToDate(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	remote := filepath.Join(sb.Root, "project-grouped.git")
	work := filepath.Join(sb.Root, "project-grouped-work")
	gitInit(t, remote, true)
	gitClone(t, remote, work)
	for _, name := range []string{"alpha", "beta"} {
		writeGroupedSkill(t, work, name, "v1")
	}
	gitAddCommit(t, work, "add skills")
	gitPush(t, work)
	for _, name := range []string{"alpha", "beta"} {
		sb.RunCLIInDir(projectRoot, "install", "file://"+remote+"//skills/"+name, "-p", "--skip-audit").AssertSuccess(t)
	}

	result := sb.RunCLIInDir(projectRoot, "update", "--all", "-p", "--skip-audit", "--json")
	result.AssertSuccess(t)
	var got updateCounts
	if err := json.Unmarshal([]byte(result.Stdout), &got); err != nil {
		t.Fatalf("parse update JSON: %v\n%s", err, result.Stdout)
	}
	if got.Updated != 0 || got.UpToDate != 2 {
		t.Fatalf("project mode, unchanged upstream: got %+v, want 0 updated and 2 up to date", got)
	}

	// Several skills named in project mode take the same batch path.
	result = sb.RunCLIInDir(projectRoot, "update", "alpha", "beta", "-p", "--skip-audit", "--json")
	result.AssertSuccess(t)
	got = updateCounts{}
	if err := json.Unmarshal([]byte(result.Stdout), &got); err != nil {
		t.Fatalf("parse update JSON: %v\n%s", err, result.Stdout)
	}
	if got.Updated != 0 || got.UpToDate != 2 {
		t.Fatalf("project mode, named skills: got %+v, want 0 updated and 2 up to date", got)
	}

	skills := filepath.Join(projectRoot, ".skillshare", "skills")
	writeSkill(t, skills, "alpha", "alpha", "my edit")
	result = sb.RunCLIInDir(projectRoot, "update", "*a", "-p", "--skip-audit", "--json")
	result.AssertSuccess(t)
	if data := sb.ReadFile(filepath.Join(skills, "alpha", "SKILL.md")); !strings.Contains(data, "my edit") {
		t.Errorf("glob overwrote local edit: %s", data)
	}
	got = updateCounts{}
	if err := json.Unmarshal([]byte(result.Stdout), &got); err != nil {
		t.Fatalf("parse update JSON: %v\n%s", err, result.Stdout)
	}
	if got.Skipped != 1 || got.UpToDate != 1 || got.Updated != 0 {
		t.Errorf("project glob: got %+v, want one skipped and one up to date", got)
	}
}

// A project lock pins each skill's commit. An upstream commit that leaves a
// skill's folder alone must not move its pin, since the files did not change.
func TestUpdateProject_TreeMatchKeepsLockPin(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")

	remote := filepath.Join(sb.Root, "pinned-grouped.git")
	work := filepath.Join(sb.Root, "pinned-grouped-work")
	gitInit(t, remote, true)
	gitClone(t, remote, work)
	for _, name := range []string{"alpha", "beta"} {
		writeGroupedSkill(t, work, name, "v1")
	}
	gitAddCommit(t, work, "add skills")
	gitPush(t, work)
	for _, name := range []string{"alpha", "beta"} {
		sb.RunCLIInDir(projectRoot, "install", "file://"+remote+"//skills/"+name, "-p", "--skip-audit").AssertSuccess(t)
	}
	lockPath := filepath.Join(projectRoot, ".skillshare", install.LockFileName)
	before, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatalf("project install wrote no lock: %v", err)
	}

	writeGroupedSkill(t, work, "unrelated", "v1")
	gitAddCommit(t, work, "add an unrelated skill")
	gitPush(t, work)

	result := sb.RunCLIInDir(projectRoot, "update", "--all", "-p", "--skip-audit", "--json")
	result.AssertSuccess(t)
	var got updateCounts
	if err := json.Unmarshal([]byte(result.Stdout), &got); err != nil {
		t.Fatalf("parse update JSON: %v\n%s", err, result.Stdout)
	}
	if got.Updated != 0 || got.UpToDate != 2 {
		t.Fatalf("unrelated upstream commit: got %+v, want 0 updated and 2 up to date", got)
	}
	if after, _ := os.ReadFile(lockPath); string(after) != string(before) {
		t.Fatalf("lock changed on an unrelated upstream commit:\nbefore: %s\nafter:  %s", before, after)
	}
}

// A skills source under version control must not change when an update
// brings nothing new (#1041). A single installed skill takes the one-skill
// path, which reinstalls instead of skipping.
func TestUpdate_NothingNewKeepsMetadata(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	_, work := setupGroupedSkills(t, sb, "alpha")
	metaPath := filepath.Join(sb.SourcePath, install.MetadataFileName)
	before := sb.ReadFile(metaPath)
	assertUnchanged := func(step string) {
		t.Helper()
		if after := sb.ReadFile(metaPath); after != before {
			t.Fatalf("%s rewrote metadata:\nbefore: %s\nafter:  %s", step, before, after)
		}
	}

	runUpdateAllJSON(t, sb)
	assertUnchanged("update --all, unchanged upstream")

	// A commit that adds no skill: one that did would move the upstream
	// baseline, which is recorded in the metadata.
	if err := os.WriteFile(filepath.Join(work, "README.md"), []byte("# unrelated\n"), 0644); err != nil {
		t.Fatal(err)
	}
	gitAddCommit(t, work, "add an unrelated file")
	gitPush(t, work)
	runUpdateAllJSON(t, sb)
	assertUnchanged("update --all, unrelated upstream commit")

	sb.RunCLI("update", "alpha", "--force", "--skip-audit").AssertSuccess(t)
	assertUnchanged("update --force")
}

func ensureRootCheckout(t *testing.T, sb *testutil.Sandbox, name, upstream, dir string) {
	t.Helper()
	if !install.IsGitRepo(dir) {
		clone := filepath.Join(sb.Root, name+"-clone")
		gitClone(t, upstream, clone)
		if err := os.Rename(filepath.Join(clone, ".git"), filepath.Join(dir, ".git")); err != nil {
			t.Fatal(err)
		}
	}
}

func TestUpdateBatchRootSkillsMerge(t *testing.T) {
	for _, args := range [][]string{{"--all"}, {"a", "b"}, {"[ab]"}} {
		t.Run(args[0], func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			setupGlobalConfig(sb)
			for _, name := range []string{"a", "b"} {
				upstream := filepath.Join(sb.Root, name+".git")
				gitInit(t, upstream, false)
				file := filepath.Join(upstream, "SKILL.md")
				body := "---\nname: " + name + "\n---\n"
				sb.WriteFile(file, body+"v1")
				sb.WriteFile(filepath.Join(upstream, "notes.md"), "original")
				gitAddCommit(t, upstream, "initial")
				sb.RunCLI("install", "file://"+upstream, "-g", "--name", name, "--skip-audit").AssertSuccess(t)
				if name == "a" {
					dir := filepath.Join(sb.SourcePath, name)
					ensureRootCheckout(t, sb, name, upstream, dir)
					sb.WriteFile(filepath.Join(dir, "notes.md"), "local")
				}
				sb.WriteFile(file, body+"v2")
				gitAddCommit(t, upstream, "advance")
			}
			result := sb.RunCLI(append(append([]string{"update"}, args...), "--merge", "-g")...)
			if !install.IsGitRepo(filepath.Join(sb.SourcePath, "a")) {
				t.Error("a lost .git")
			}
			if got := readSourceFile(t, sb, "a/notes.md"); got != "local" {
				t.Errorf("notes = %q, want local", got)
			}
			for _, name := range []string{"a", "b"} {
				if got := readSourceFile(t, sb, name+"/SKILL.md"); !strings.HasSuffix(got, "v2") {
					t.Errorf("%s: want v2, got %q", name, got)
				}
			}
			result.AssertSuccess(t)
		})
	}
}

func TestUpdateBatchRootSkills(t *testing.T) {
	for _, tc := range []struct {
		name            string
		args            []string
		checkout, dirty bool
	}{
		{"names", []string{"a", "b", "-g"}, true, false},
		{"glob", []string{"[ab]", "-g"}, true, false},
		{"project", []string{"[ab]", "-p"}, true, false},
		{"names_dirty_copy", []string{"a", "b", "-g"}, false, true},
		{"glob_dirty_copy", []string{"[ab]", "-g"}, false, true},
		{"names_dirty_checkout", []string{"a", "b", "-g"}, true, true},
		{"glob_dirty_checkout", []string{"[ab]", "-g"}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			scope := tc.args[len(tc.args)-1]
			cwd, src := sb.Root, sb.SourcePath
			if scope == "-p" {
				cwd = sb.SetupProjectDir("claude")
				src = filepath.Join(cwd, ".skillshare", "skills")
			} else {
				setupGlobalConfig(sb)
			}
			for _, name := range []string{"a", "b"} {
				upstream := filepath.Join(sb.Root, name+".git")
				gitInit(t, upstream, false)
				body := "---\nname: " + name + "\n---\n"
				file := filepath.Join(upstream, "SKILL.md")
				sb.WriteFile(file, body+"v1")
				gitAddCommit(t, upstream, "initial")
				sb.RunCLIInDir(cwd, "install", "file://"+upstream, scope, "--name", name, "--skip-audit").AssertSuccess(t)
				dir := filepath.Join(src, name)
				if tc.checkout {
					ensureRootCheckout(t, sb, name, upstream, dir)
				}
				if install.IsGitRepo(dir) != tc.checkout {
					t.Fatal("unexpected install layout")
				}
				if tc.dirty && name == "a" {
					sb.WriteFile(filepath.Join(dir, "SKILL.md"), body+"local")
				}
				sb.WriteFile(file, body+"v2")
				gitAddCommit(t, upstream, "advance")
			}
			result := sb.RunCLIInDir(cwd, append([]string{"update"}, tc.args...)...)
			for _, name := range []string{"a", "b"} {
				dir := filepath.Join(src, name)
				if tc.checkout && !install.IsGitRepo(dir) {
					t.Errorf("%s lost .git", name)
				}
				want := "v2"
				if tc.dirty && name == "a" {
					want = "local"
				}
				if got := sb.ReadFile(filepath.Join(dir, "SKILL.md")); !strings.HasSuffix(got, want) {
					t.Errorf("%s: want %s, got %q", name, want, got)
				}
			}
			result.AssertSuccess(t)
		})
	}
}

func TestUpdate_GroupedSkillsKeepRecordedSourceSpelling(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	remote, work := setupGroupedSkills(t, sb, "a", "b")
	sources := map[string]string{
		"a": "file://" + remote + "/.//skills/a",
		"b": "file://" + remote + "/.//skills/b",
	}
	store, err := install.LoadMetadata(sb.SourcePath)
	if err != nil {
		t.Fatal(err)
	}
	for name, source := range sources {
		store.GetByPath(name).Source = source
		writeGroupedSkill(t, work, name, "v2")
	}
	if err := store.Save(sb.SourcePath); err != nil {
		t.Fatal(err)
	}
	gitAddCommit(t, work, "update both skills")
	gitPush(t, work)

	sb.RunCLI("update", "a", "b", "-g").AssertSuccess(t)
	store, err = install.LoadMetadata(sb.SourcePath)
	if err != nil {
		t.Fatal(err)
	}
	for name, source := range sources {
		if data := sb.ReadFile(filepath.Join(sb.SourcePath, name, "SKILL.md")); !strings.Contains(data, name+" v2") {
			t.Errorf("%s not updated: %s", name, data)
		}
		if got := store.GetByPath(name).Source; got != source {
			t.Errorf("%s recorded source = %q, want %q", name, got, source)
		}
	}
}
