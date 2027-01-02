//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/oplog"
	"skillshare/internal/testutil"
)

// agentTeam is a project with the tracked agent repo _org and the agent solo,
// committed, and what two teammates do with it.
type agentTeam struct {
	*testing.T
	sb        *testutil.Sandbox
	org, solo string // upstream repositories
	ann, bob  string // clones of the project
}

func newAgentTeam(t *testing.T) *agentTeam {
	t.Helper()
	sb := testutil.NewSandbox(t)
	t.Cleanup(sb.Cleanup)
	sb.WriteConfig(`source: ` + sb.SourcePath + "\ntargets: {}\n")
	a := &agentTeam{T: t, sb: sb, org: filepath.Join(sb.Home, "org"), solo: filepath.Join(sb.Home, "solo-repo"), bob: filepath.Join(sb.Root, "bob")}
	sb.WriteFile(filepath.Join(a.org, "reviewer.md"), "# Reviewer\n")
	sb.WriteFile(filepath.Join(a.solo, "agents", "solo.md"), "# Solo\n")
	initGitRepo(t, a.org)
	initGitRepo(t, a.solo)
	a.ann = sb.SetupProjectDir("claude")
	a.run(a.ann, "install", "file://"+a.org, "-p", "--track", "--kind", "agent")
	a.run(a.ann, "install", "file://"+a.solo, "-p", "--kind", "agent", "--all")
	initGitRepo(t, a.ann)
	return a
}

func (a *agentTeam) run(dir string, args ...string) *testutil.Result {
	a.Helper()
	res := a.sb.RunCLIInDir(dir, args...)
	res.AssertSuccess(a.T)
	return res
}

func (a *agentTeam) commit(dir string) {
	a.Helper()
	testutil.RunGit(a.T, dir, "add", "-A")
	testutil.RunGit(a.T, dir, "commit", "-qm", "change")
}

func (a *agentTeam) clone() {
	a.Helper()
	testutil.RunGit(a.T, "", "clone", "-q", a.ann, a.bob)
	testutil.ConfigureGitUser(a.T, a.bob)
}

func (a *agentTeam) pull() {
	a.Helper()
	testutil.RunGit(a.T, a.bob, "pull", "-q")
}

func (a *agentTeam) clean(dir string) {
	a.Helper()
	if got := testutil.RunGit(a.T, dir, "status", "--porcelain"); got != "" {
		a.Errorf("git status of %s:\n%s", filepath.Base(dir), got)
	}
}

func (a *agentTeam) file(dir string, path ...string) string {
	return filepath.Join(append([]string{dir, ".skillshare"}, path...)...)
}

func (a *agentTeam) config(dir string) string { return a.sb.ReadFile(a.file(dir, "config.yaml")) }

// change writes text to file of an upstream repository.
func (a *agentTeam) change(repo, file, text string) {
	a.Helper()
	a.sb.WriteFile(filepath.Join(repo, file), text)
	a.commit(repo)
}

// dropList saves the config as a release does that does not know agents:.
func (a *agentTeam) dropList(dir string) {
	a.Helper()
	before, rest, found := strings.Cut(a.config(dir), "agents:\n")
	if !found {
		a.Fatalf("no agents: in %s", a.config(dir))
	}
	for strings.HasPrefix(rest, " ") {
		_, rest, _ = strings.Cut(rest, "\n")
	}
	a.sb.WriteFile(a.file(dir, "config.yaml"), before+rest)
	a.commit(dir)
}

// A fresh clone gets the tracked agent repo, and its single agent can be checked
// and updated, at the versions the team uses (#1743).
func TestProjectAgents_TeammateFollowsTheTeam(t *testing.T) {
	a := newAgentTeam(t)
	a.change(a.org, "reviewer.md", "# Reviewer 2\n") // newer than the lock
	a.clone()
	a.run(a.bob, "check", "agents", "-p").AssertAnyOutputContains(t, "solo")
	a.run(a.bob, "install", "-p", "--dry-run").AssertAnyOutputContains(t, "would install agent")
	if a.sb.FileExists(a.file(a.bob, "agents", "_org")) {
		t.Fatal("a dry run installed the repo")
	}
	a.run(a.bob, "install", "-p")
	reviewer := a.file(a.bob, "agents", "_org", "reviewer.md")
	if got := a.sb.ReadFile(reviewer); got != "# Reviewer\n" {
		t.Errorf("reviewer = %q, want the locked version", got)
	}
	a.clean(a.bob)

	a.change(a.solo, "agents/solo.md", "# Solo 2\n")
	a.run(a.ann, "update", "agents", "--all", "-p")
	a.commit(a.ann)
	a.pull()
	a.sb.RunCLIInDir(a.bob, "install", "-p", "--frozen").AssertFailure(t)
	a.run(a.bob, "check", "agents", "solo", "-p").AssertAnyOutputContains(t, "up to date")
	a.run(a.bob, "install", "-p")
	if got := a.sb.ReadFile(reviewer); got != "# Reviewer 2\n" {
		t.Errorf("reviewer = %q, want the version ann updated to", got)
	}
	a.run(a.bob, "install", "-p", "--frozen")
	a.clean(a.bob)

	a.change(a.solo, "agents/solo.md", "# Solo 3\n")
	a.run(a.bob, "update", "agents", "solo", "-p")
	if got := a.sb.ReadFile(a.file(a.bob, "agents", "solo.md")); got != "# Solo 3\n" {
		t.Errorf("solo = %q, want bob's update", got)
	}
}

func TestProjectAgents_ForceRestoresLocalEdit(t *testing.T) {
	a := newAgentTeam(t)
	edited := a.file(a.ann, "agents", "solo.md")
	a.sb.WriteFile(edited, "# Local edit\n")
	a.run(a.ann, "update", "agents", "solo", "-p", "--force", "--dry-run", "--json").AssertOutputContains(t, "would discard local changes")
	if got := a.sb.ReadFile(edited); got != "# Local edit\n" {
		t.Fatalf("preview changed the agent: %q", got)
	}
	a.run(a.ann, "update", "agents", "solo", "-p", "--force")
	if got := a.sb.ReadFile(edited); got != "# Solo\n" {
		t.Fatalf("force kept the edit: %q", got)
	}
	entries, err := oplog.Read(a.file(a.ann, "config.yaml"), oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 || entries[0].Command != "update" || entries[0].Args["force"] != true {
		t.Fatalf("force update log = %+v, err = %v", entries, err)
	}
	a.clean(a.ann)
}

// What a teammate edited and committed is not upstream's text: an update asks.
func TestProjectAgents_TeamEditsAreNotOverwritten(t *testing.T) {
	a := newAgentTeam(t)
	edited := a.file(a.ann, "agents", "solo.md")
	a.sb.WriteFile(edited, "# Solo\nours\n")
	a.commit(a.ann)
	a.clone()
	a.change(a.solo, "agents/solo.md", "# Solo 2\n")
	a.run(a.bob, "update", "agents", "--all", "-p").AssertAnyOutputContains(t, "--merge")
	if got := a.sb.ReadFile(a.file(a.bob, "agents", "solo.md")); got != "# Solo\nours\n" {
		t.Errorf("solo = %q, want the team's edit kept", got)
	}
}

// An agent the team removed does not return from a clone that still has it.
func TestProjectAgents_RemovedAgentsStayRemoved(t *testing.T) {
	a := newAgentTeam(t)
	a.clone()
	a.run(a.bob, "install", "-p")
	a.run(a.ann, "uninstall", "agents", "_org", "solo", "-p", "--force")
	if cfg := a.config(a.ann); strings.Contains(cfg, "agents:") {
		t.Errorf("config = %s, want no agents", cfg)
	}
	if a.sb.FileExists(a.file(a.ann, "agents.lock.json")) {
		t.Error("agents.lock.json is still there")
	}
	a.commit(a.ann)
	a.pull()
	before := a.config(a.bob)
	a.run(a.bob, "install", "-p").AssertAnyOutputContains(t, "Installed here but not in config.yaml: _org")
	a.run(a.bob, "update", "agents", "--all", "-p")
	a.run(a.bob, "sync", "agents", "-p")
	if got := a.config(a.bob); got != before {
		t.Errorf("config = %s, want it as pulled", got)
	}
}

// A release that does not know agents: drops the list when it saves the config.
func TestProjectAgents_DroppedListReturns(t *testing.T) {
	a := newAgentTeam(t)
	want := []string{"name: _org", "name: solo"}
	a.dropList(a.ann)
	a.clone()

	a.run(a.bob, "install", "-p", "--dry-run").AssertAnyOutputContains(t, "Would add to agents: in config.yaml: _org, solo")
	a.sb.RunCLIInDir(a.bob, "install", "-p", "--frozen").AssertAnyOutputContains(t, "this project has: _org, solo")
	testutil.RunGit(t, a.bob, "checkout", "-q", ".")
	a.run(a.bob, "install", "-p").AssertAnyOutputContains(t, "Added to agents: in config.yaml: _org, solo")
	a.run(a.ann, "update", "agents", "--all", "-p")
	for _, dir := range []string{a.bob, a.ann} {
		for _, name := range want {
			if !strings.Contains(a.config(dir), name) {
				t.Errorf("config of %s = %s, want %s", filepath.Base(dir), a.config(dir), name)
			}
		}
	}
	if !a.sb.FileExists(a.file(a.bob, "agents", "_org", "reviewer.md")) {
		t.Error("the repo is not back in a fresh clone")
	}
}

// Without the list and the lock, as an older release leaves a project, nobody
// can tell where the repo came from: say so instead of keeping quiet.
func TestProjectAgents_NamesARepoWithoutASource(t *testing.T) {
	a := newAgentTeam(t)
	if err := os.Remove(a.file(a.ann, "agents.lock.json")); err != nil {
		t.Fatal(err)
	}
	a.dropList(a.ann)
	a.clone()
	a.run(a.bob, "install", "-p").AssertAnyOutputContains(t, "Not installed: _org")
	a.sb.RunCLIInDir(a.bob, "doctor", "-p").AssertAnyOutputContains(t, "Not installed: _org")
	a.run(a.bob, "uninstall", "agents", "_org", "-p", "--force")
	if got := a.sb.ReadFile(a.file(a.bob, "agents", ".gitignore")); strings.Contains(got, "_org") {
		t.Errorf(".gitignore = %q, want _org gone", got)
	}
	a.run(a.bob, "install", "-p").AssertOutputNotContains(t, "_org")
}

// A fresh clone can remove an agent repo it never installed.
func TestProjectAgents_UninstallWithoutACopy(t *testing.T) {
	a := newAgentTeam(t)
	a.clone()
	a.run(a.bob, "uninstall", "agents", "_org", "-p", "--dry-run")
	a.clean(a.bob)
	a.run(a.bob, "uninstall", "agents", "_org", "-p", "--force")
	if cfg := a.config(a.bob); strings.Contains(cfg, "_org") || !strings.Contains(cfg, "solo") {
		t.Errorf("config = %s, want only solo", cfg)
	}
}

func TestProjectAgents_TrashRestoreListsThemAgain(t *testing.T) {
	a := newAgentTeam(t)
	a.run(a.ann, "uninstall", "agents", "--all", "-p", "--force")
	a.run(a.ann, "trash", "agents", "restore", "_org", "-p")
	a.run(a.ann, "trash", "agents", "restore", "solo", "-p")
	a.clean(a.ann) // the config and the lock are as they were
}

// Agents moved by hand keep their entries and pins, under the new names.
func TestProjectAgents_FollowsHandMoves(t *testing.T) {
	a := newAgentTeam(t)
	group := a.file(a.ann, "agents", "team")
	if err := os.MkdirAll(group, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"_org", "solo.md"} {
		if err := os.Rename(a.file(a.ann, "agents", name), filepath.Join(group, name)); err != nil {
			t.Fatal(err)
		}
	}
	a.run(a.ann, "install", "-p").AssertAnyOutputContains(t, "Installed 0 agents, 2 skipped")
	a.commit(a.ann)
	a.clone()
	a.run(a.bob, "install", "-p")
	a.run(a.bob, "install", "-p", "--frozen")
	if !a.sb.FileExists(a.file(a.bob, "agents", "team", "_org", "reviewer.md")) || a.sb.FileExists(a.file(a.bob, "agents", "_org")) {
		t.Errorf("config = %s, want _org only below team", a.config(a.bob))
	}
	a.clean(a.bob)
}

// --frozen accepts nothing but the locked commit without edits.
func TestProjectAgents_Frozen(t *testing.T) {
	a := newAgentTeam(t)
	a.clone()
	// solo.md came with the clone, so the project's own commit says its version.
	out := a.run(a.bob, "install", "-p", "--frozen", "--json").Stdout
	if !strings.Contains(out, `"_org"`) || strings.Contains(out, `"solo"`) {
		t.Errorf("--frozen --json = %s, want _org checked and solo not", out)
	}
	a.clean(a.bob)
	a.run(a.bob, "install", "-p", "--frozen").AssertAnyOutputContains(t, "skillshare sync agents")
	reviewer := a.file(a.bob, "agents", "_org", "reviewer.md")
	a.sb.WriteFile(reviewer, "# Mine\n")
	res := a.sb.RunCLIInDir(a.bob, "install", "-p", "--frozen")
	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "check agents --group _org -p")
	if got := a.sb.ReadFile(reviewer); got != "# Mine\n" {
		t.Errorf("reviewer = %q, want the edit kept", got)
	}
	a.sb.WriteFile(a.file(a.bob, "config.yaml"), a.config(a.bob)+"skills:\n  - name: tdd\n    source: github.com/o/tdd\n")
	a.sb.RunCLIInDir(a.bob, "install", "-p", "--frozen").AssertAnyOutputContains(t, "1 of 2 (1 skill, 1 agent)")
	testutil.RunGit(t, a.bob, "checkout", "-q", ".")
	testutil.RunGit(t, filepath.Dir(reviewer), "checkout", "-q", ".")
	valid := a.config(a.bob)
	a.sb.WriteFile(a.file(a.bob, "config.yaml"), strings.Replace(valid, "agents:\n", "agents:\n  - name: ../evil\n    source: github.com/o/r/evil.md\n", 1))
	a.sb.RunCLIInDir(a.bob, "install", "-p", "--frozen").AssertFailure(t)
	res = a.sb.RunCLIInDir(a.bob, "install", "-p", "--frozen", "--json")
	res.AssertFailure(t)
	if !strings.Contains(res.Stdout, `"install_failed"`) {
		t.Errorf("--frozen --json = %s, want ../evil refused", res.Stdout)
	}
	a.sb.WriteFile(a.file(a.bob, "config.yaml"), strings.Replace(valid, "file://"+a.org, "file://"+a.org+"-fork", 1))
	for _, args := range [][]string{{"install", "-p", "--frozen"}, {"install", "-p"}} {
		// install -p has a second agent that is fine, so only the output tells.
		a.sb.RunCLIInDir(a.bob, args...).AssertAnyOutputContains(t, "--track --kind agent --name _org --force")
	}
	if diff := testutil.RunGit(t, a.bob, "diff", "--", ".skillshare/agents.lock.json"); diff != "" {
		t.Errorf("a refused repo changed the team's lock:\n%s", diff)
	}
	if err := os.RemoveAll(a.file(a.bob, "agents", "_org")); err != nil {
		t.Fatal(err)
	}
	res = a.sb.RunCLIInDir(a.bob, "install", "-p", "--frozen")
	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "source differs from the lock")
	res.AssertOutputNotContains(t, "update -p") // it knows no agents
	a.sb.WriteFile(a.file(a.bob, "config.yaml"), valid)
	if err := os.Remove(a.file(a.bob, "agents.lock.json")); err != nil {
		t.Fatal(err)
	}
	a.sb.RunCLIInDir(a.bob, "install", "-p", "--frozen").AssertFailure(t)
	a.run(a.bob, "uninstall", "agents", "_org", "-p", "--force")
	a.run(a.bob, "install", "-p", "--frozen").AssertAnyOutputContains(t, "Nothing to verify")
}

// Following a hand move writes the records, the config and the lock together,
// whatever becomes of the command that noticed it.
func TestProjectAgents_HandMoveOutlivesAFailedCommand(t *testing.T) {
	a := newAgentTeam(t)
	if err := os.Mkdir(a.file(a.ann, "agents", "grp"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"_org", "solo.md"} {
		if err := os.Rename(a.file(a.ann, "agents", name), a.file(a.ann, "agents", "grp", name)); err != nil {
			t.Fatal(err)
		}
	}
	res := a.sb.RunCLIInDir(a.ann, "update", "agents", "nosuch", "-p")
	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "solo → grp/solo")
	a.run(a.ann, "install", "-p").AssertOutputNotContains(t, "not in config.yaml")
	for _, name := range []string{"_org", "solo.md"} {
		if a.sb.FileExists(a.file(a.ann, "agents", name)) {
			t.Errorf("%s is back at its old place", name)
		}
	}
	a.run(a.ann, "install", "-p", "--frozen")
}

// Unreadable agents stop what brings agents, not the install of a skill.
func TestProjectAgents_BrokenLockDoesNotStopSkills(t *testing.T) {
	a := newAgentTeam(t)
	skills := filepath.Join(a.sb.Home, "skill-repo")
	a.sb.WriteFile(filepath.Join(skills, "tdd", "SKILL.md"), "---\nname: tdd\n---\n# TDD\n")
	initGitRepo(t, skills)
	a.sb.WriteFile(a.file(a.ann, "agents.lock.json"), "{\n<<<<<<< HEAD\n")
	a.run(a.ann, "install", "file://"+skills, "-p", "--all")
	res := a.sb.RunCLIInDir(a.ann, "install", "file://"+a.solo, "-p", "--all")
	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "invalid agents.lock.json")
	// Asked for an agent by name, it stops before it changes anything.
	a.sb.WriteFile(filepath.Join(a.solo, "agents", "late.md"), "# Late\n")
	a.commit(a.solo)
	a.sb.RunCLIInDir(a.ann, "install", "file://"+a.solo, "-p", "-a", "late").AssertFailure(t)
	if a.sb.FileExists(a.file(a.ann, "agents", "late.md")) {
		t.Error("late was installed although it cannot be recorded")
	}
}

// The advice for a repo whose source a teammate changed replaces it in place.
func TestProjectAgents_SwitchedSourceAdvice(t *testing.T) {
	for _, deleted := range []bool{false, true} { // by hand, instead of the advice
		a := newAgentTeam(t)
		a.clone()
		a.run(a.bob, "install", "-p")
		fork := filepath.Join(a.sb.Home, "fork")
		a.sb.WriteFile(filepath.Join(fork, "reviewer.md"), "# Fork\n")
		initGitRepo(t, fork)
		a.run(a.ann, "uninstall", "agents", "_org", "-p", "--force")
		a.run(a.ann, "install", "file://"+fork, "-p", "--track", "--kind", "agent", "--name", "_org")
		a.commit(a.ann)
		a.pull()
		if deleted {
			if err := os.RemoveAll(a.file(a.bob, "agents", "_org")); err != nil {
				t.Fatal(err)
			}
			a.run(a.bob, "install", "-p")
			a.clean(a.bob) // config.yaml still names the fork
			continue
		}
		res := a.sb.RunCLIInDir(a.bob, "install", "-p")
		advice := "--track --kind agent --name _org --force"
		res.AssertAnyOutputContains(t, advice)
		a.run(a.bob, append([]string{"install", "file://" + fork, "-p"}, strings.Fields(advice)...)...)
		if got := a.sb.ReadFile(a.file(a.bob, "agents", "_org", "reviewer.md")); got != "# Fork\n" {
			t.Errorf("reviewer = %q, want the fork's", got)
		}
		a.clean(a.bob)
	}
}

func TestProjectAgents_UpdateReportsLocalOverrideCollision(t *testing.T) {
	a := newAgentTeam(t)
	repo := a.file(a.ann, "agents", "_org")
	head := testutil.RunGit(t, repo, "rev-parse", "HEAD")
	local := filepath.Join(repo, ".agentignore.local")
	a.sb.WriteFile(local, "mine\n")
	a.change(a.org, ".agentignore.local", "upstream\n")

	res := a.sb.RunCLIInDir(a.ann, "update", "agents", "--all", "-p", "--json")
	res.AssertFailure(t)
	res.AssertOutputContains(t, `"status": "failed"`)
	res.AssertOutputContains(t, ".agentignore.local")
	if got := testutil.RunGit(t, repo, "rev-parse", "HEAD"); got != head || a.sb.ReadFile(local) != "mine\n" {
		t.Error("a refused update changed the checkout")
	}
}
