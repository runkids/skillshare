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

	// Several named skills take the same batch path.
	result := sb.RunCLI("update", "alpha", "beta", "--skip-audit", "--json")
	result.AssertSuccess(t)
	result.AssertOutputContains(t, `"up_to_date": 2`)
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

// The same upstream skill installed into two folders is two skills: both get
// the update, whether --all finds them or they are named.
func TestUpdate_UpdatesEveryCopyOfASkill(t *testing.T) {
	for name, args := range map[string][]string{"all": {"--all"}, "named": {"one/alpha", "two/alpha"}} {
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			setupGlobalConfig(sb)
			remote, work := setupGroupedSkills(t, sb, "alpha")
			for _, group := range []string{"one", "two"} {
				sb.RunCLI("install", "file://"+remote+"//skills/alpha", "--into", group, "--force", "--skip-audit").AssertSuccess(t)
			}
			writeGroupedSkill(t, work, "alpha", "v2")
			gitAddCommit(t, work, "v2")
			gitPush(t, work)

			sb.RunCLI(append([]string{"update", "--skip-audit"}, args...)...).AssertSuccess(t)
			for _, group := range []string{"one", "two"} {
				if got := sb.ReadFile(filepath.Join(sb.SourcePath, group, "alpha", "SKILL.md")); !strings.Contains(got, "v2") {
					t.Errorf("%s/alpha was not updated: %q", group, got)
				}
			}
		})
	}
}

// A skill that is its own Git checkout is pulled, not replaced by a copy from
// the shared fetch.
func TestUpdate_NamedCheckoutIsPulled(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	setupGroupedSkills(t, sb, "alpha")
	remote, work := filepath.Join(sb.Root, "solo.git"), filepath.Join(sb.Root, "solo-work")
	gitInit(t, remote, true)
	gitClone(t, remote, work)
	publish := func(version string) {
		sb.WriteFile(filepath.Join(work, "SKILL.md"), "---\nname: solo\n---\n# "+version+"\n")
		gitAddCommit(t, work, version)
		gitPush(t, work)
	}
	publish("v1")
	sb.RunCLI("install", "file://"+remote, "--name", "solo", "--skip-audit").AssertSuccess(t)
	solo := filepath.Join(sb.SourcePath, "solo")
	if err := os.RemoveAll(solo); err != nil {
		t.Fatal(err)
	}
	gitClone(t, remote, solo)
	publish("v2")

	sb.RunCLI("update", "solo", "alpha", "--skip-audit").AssertSuccess(t)
	if got := sb.ReadFile(filepath.Join(solo, "SKILL.md")); !strings.Contains(got, "v2") {
		t.Errorf("checkout was not updated: %q", got)
	}
	if !sb.FileExists(filepath.Join(solo, ".git", "HEAD")) {
		t.Error("the checkout's repository was replaced by a copy")
	}
}

// A glob matches install records, which outlive a folder deleted by hand.
func TestUpdate_GlobLeavesDeletedSkillDeleted(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	setupGroupedSkills(t, sb, "alpha", "beta")
	if err := os.RemoveAll(filepath.Join(sb.SourcePath, "beta")); err != nil {
		t.Fatal(err)
	}

	sb.RunCLI("update", "*a", "--skip-audit").AssertSuccess(t)
	if sb.FileExists(filepath.Join(sb.SourcePath, "beta", "SKILL.md")) {
		t.Error("update brought back a deleted skill")
	}
}

// A skill installed from a whole repository is a plain copy. Updating it by
// name, or installing it again from the config, must not leave a .git folder:
// commit and push stop at a repository inside the skills folder.
func TestWholeRepoSkill_StaysAPlainCopy(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)
	project := sb.SetupProjectDir("claude")
	remote, work := filepath.Join(sb.Root, "solo.git"), filepath.Join(sb.Root, "solo-work")
	gitInit(t, remote, true)
	gitClone(t, remote, work)
	publish := func(version string) {
		sb.WriteFile(filepath.Join(work, "SKILL.md"), "---\nname: solo\n---\n# "+version+"\n")
		gitAddCommit(t, work, version)
		gitPush(t, work)
	}
	assertCopy := func(step, dir, version string) {
		t.Helper()
		if got := sb.ReadFile(filepath.Join(dir, "SKILL.md")); !strings.Contains(got, version) {
			t.Errorf("%s: SKILL.md = %q, want %s", step, got, version)
		}
		if sb.FileExists(filepath.Join(dir, ".git")) {
			t.Errorf("%s: left a .git folder in the skill", step)
		}
	}

	publish("v1")
	global, local := filepath.Join(sb.SourcePath, "solo"), filepath.Join(project, ".skillshare", "skills", "solo")
	sb.RunCLI("install", "file://"+remote, "--name", "solo", "--skip-audit").AssertSuccess(t)
	sb.RunCLIInDir(project, "install", "file://"+remote, "--name", "solo", "--skip-audit", "-p").AssertSuccess(t)
	gitInit(t, sb.SourcePath, false)

	// The second update starts from what the first left behind.
	for _, version := range []string{"v2", "v3"} {
		publish(version)
		sb.RunCLI("update", "solo", "--skip-audit").AssertSuccess(t)
		assertCopy("update to "+version, global, version)
	}
	sb.RunCLI("commit", "-m", "update solo").AssertSuccess(t)

	if err := os.RemoveAll(local); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(project, "install", "--skip-audit", "-p").AssertSuccess(t)
	assertCopy("install from config", local, "v1")
}

// The config install of a repository that holds more skills copies all of it.
// Updating the root skill by name reduces it to SKILL.md, as a discovery
// install leaves it.
func TestUpdate_ConfigInstalledRootSkillIsReducedToItsFile(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	remote, work := filepath.Join(sb.Root, "suite"), filepath.Join(sb.Root, "suite-work")
	gitInit(t, remote, true)
	gitClone(t, remote, work)
	sb.WriteFile(filepath.Join(work, "SKILL.md"), "---\nname: suite\n---\n# v1\n")
	sb.WriteFile(filepath.Join(work, "skills", "child", "SKILL.md"), "---\nname: child\n---\n# child\n")
	gitAddCommit(t, work, "v1")
	gitPush(t, work)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", "file://"+remote, "-s", "suite", "--skip-audit", "-p").AssertSuccess(t)
	dir := filepath.Join(project, ".skillshare", "skills", "suite")
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(project, "install", "--skip-audit", "-p").AssertSuccess(t)
	if !sb.FileExists(filepath.Join(dir, "skills", "child", "SKILL.md")) {
		t.Fatal("the config install no longer copies the whole repository; this test needs another setup")
	}
	sb.RunCLIInDir(project, "update", "suite", "--skip-audit", "-p").AssertSuccess(t)
	if sb.FileExists(filepath.Join(dir, "skills", "child", "SKILL.md")) {
		t.Error("the update kept the other skills of the repository")
	}
}
