package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestDetectCLIDirectories_SkillsFirstThenByName(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, dir := range []string{".cursor", ".claude/skills/a", ".claude/skills/b", ".gemini/skills/c"} {
		os.MkdirAll(filepath.Join(home, dir), 0o755)
	}

	t.Setenv("GEMINI_CLI_HOME", "")
	if err := os.WriteFile(filepath.Join(home, ".gemini", "installation_id"), nil, 0600); err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, d := range detectCLIDirectories() {
		names = append(names, d.name)
	}

	want := []string{"claude", "gemini", "cursor", "universal"}
	if !slices.Equal(names, want) {
		t.Errorf("order = %v, want %v", names, want)
	}
}

func TestDetectCLIDirectories_DoesNotCreateFolders(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	os.MkdirAll(filepath.Join(home, ".cursor"), 0o755)

	detectCLIDirectories()

	if _, err := os.Stat(filepath.Join(home, ".cursor", "skills")); err == nil {
		t.Error("detection created ~/.cursor/skills")
	}
}

func TestNewInitPlan_DefaultsMatchPressingEnter(t *testing.T) {
	detected := []detectedDir{{name: "claude", path: "/x", skillCount: 1, hasSkills: true}, {name: "universal"}}

	p := newInitPlan(&initOptions{sourcePath: "/src"}, detected, "/home")

	if !slices.Equal(p.targets, []string{"claude", "universal"}) || !p.git || !p.skill || p.mode != "merge" || p.gitScope != "skills" {
		t.Errorf("plan = %+v, want every tool, git on (skills), skill on, merge", p)
	}
}

func TestNewInitPlan_FlagsOverrideDefaults(t *testing.T) {
	detected := []detectedDir{{name: "claude"}, {name: "universal"}}

	p := newInitPlan(&initOptions{sourcePath: "/src", noTargets: true, noGit: true, noSkill: true, mode: "copy"}, detected, "/home")

	if len(p.targets) != 0 || p.git || p.skill || p.mode != "copy" {
		t.Errorf("plan = %+v, want flags to win", p)
	}
}

func TestDefaultGitScope_RemoteVersionsEverything(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := &initPlan{base: filepath.Join(config.BaseDir(), "skills"), remoteURL: "git@example.com:me/skills.git"}

	if got := p.defaultGitScope(); got != "root" {
		t.Errorf("scope = %q, want root", got)
	}
}

func TestDefaultGitScope_CustomSourceKeepsSkillsScope(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := &initPlan{base: filepath.Join(t.TempDir(), "my-skills"), remoteURL: "git@example.com:me/skills.git"}

	if got := p.defaultGitScope(); got != "skills" {
		t.Errorf("scope = %q, want skills: the skillshare folder holds none of a custom source", got)
	}
}

func TestInspectRemote_FindsSkillsFolder(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "skills", "pdf"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "skills", "pdf", "SKILL.md"), []byte("# pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "init")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-m", "skills")

	r := inspectRemote(repo)

	if r.subdir != "skills" || !slices.Equal(r.names, []string{"pdf"}) {
		t.Errorf("subdir = %q, names = %v; want the skills/ folder and pdf", r.subdir, r.names)
	}
}

func TestInspectRemote_FindsSkillsFolderInDotfilesRepo(t *testing.T) {
	repo := t.TempDir()
	for _, rel := range []string{
		"README.md",
		filepath.Join("skills", "one", "SKILL.md"),
		filepath.Join("zsh", "rc"),
	} {
		full := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, repo, "init")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-m", "dotfiles")

	r := inspectRemote(repo)

	if r.subdir != "skills" || !slices.Equal(r.names, []string{"one"}) || r.skills != 1 {
		t.Errorf("subdir = %q, names = %v, skills = %d; want subdir=skills, names=[one], skills=1", r.subdir, r.names, r.skills)
	}

	// A directory named skills can itself be the skill, even in a dotfiles repo.
	runGit(t, repo, "mv", "skills/one/SKILL.md", "skills/SKILL.md")
	runGit(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-m", "single skill")
	if r := inspectRemote(repo); r.subdir != "" || r.skills != 1 {
		t.Fatalf("want one skill at the repository root, got subdir=%q skills=%d", r.subdir, r.skills)
	}
}

func TestInspectRemote_RootUsedWhenSkillsExistOutsideSkillsFolder(t *testing.T) {
	repo := t.TempDir()
	for _, rel := range []string{
		filepath.Join("skills", "one", "SKILL.md"),
		filepath.Join("other", "two", "SKILL.md"),
	} {
		full := filepath.Join(repo, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, repo, "init")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-m", "mixed skills")

	r := inspectRemote(repo)

	if r.subdir != "" || r.skills != 2 {
		t.Errorf("subdir = %q, skills = %d; want subdir=\"\" and skills=2 when skills exist outside skills/", r.subdir, r.skills)
	}
}

func TestInspectRemote_AnchoredConfigRuleMeansRootScope(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, "skills", "pdf"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "skills", "pdf", "SKILL.md"), []byte("# pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("/config.yaml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "init")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-m", "root scope")

	if r := inspectRemote(repo); !r.rootScope {
		t.Error("rootScope = false; want a repo ignoring /config.yaml read as the whole skillshare folder")
	}
}

func TestInspectRemote_FallbackBranchWhenDefaultUnborn(t *testing.T) {
	fileURL := func(p string) string {
		u := filepath.ToSlash(p)
		if !strings.HasPrefix(u, "/") {
			u = "/" + u
		}
		return "file://" + u
	}

	for _, branch := range []string{"master", "develop"} {
		t.Run(branch, func(t *testing.T) {
			bare := filepath.Join(t.TempDir(), "remote.git")
			runGit(t, filepath.Dir(bare), "init", "--bare", bare)
			// Bare repo HEAD points to an unborn default branch ("main").
			runGit(t, bare, "symbolic-ref", "HEAD", "refs/heads/main")

			src := t.TempDir()
			if err := os.MkdirAll(filepath.Join(src, "pdf"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "pdf", "SKILL.md"), []byte("---\nname: pdf\n---\n# pdf\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			runGit(t, src, "init")
			runGit(t, src, "checkout", "-b", branch)
			runGit(t, src, "add", ".")
			runGit(t, src, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-m", "skills")
			runGit(t, src, "remote", "add", "origin", bare)
			runGit(t, src, "push", "origin", branch)

			r := inspectRemote(fileURL(bare))
			if r.branch != branch {
				t.Fatalf("inspected branch = %q, want %q", r.branch, branch)
			}
			if !r.reachable || r.skills != 1 || !slices.Equal(r.names, []string{"pdf"}) {
				t.Fatalf("inspectRemote(%s) = reachable:%v skills:%d names:%v; want reachable:true skills:1 names:[pdf]", branch, r.reachable, r.skills, r.names)
			}
		})
	}

	t.Run("truly_empty_repo", func(t *testing.T) {
		bare := filepath.Join(t.TempDir(), "empty.git")
		runGit(t, filepath.Dir(bare), "init", "--bare", bare)
		runGit(t, bare, "symbolic-ref", "HEAD", "refs/heads/main")

		r := inspectRemote(fileURL(bare))
		if !r.reachable || r.skills != 0 || len(r.names) != 0 {
			t.Fatalf("inspectRemote(empty) = reachable:%v skills:%d names:%v; want reachable:true skills:0 names:[]", r.reachable, r.skills, r.names)
		}
	})
}

func TestSameNameAsRemote_ListsImportsTheRepoAlsoHas(t *testing.T) {
	p := &initPlan{
		pull:    true,
		remote:  &remoteRepo{names: []string{"pdf", "tdd"}},
		imports: []importedSkill{{name: "pdf"}, {name: "mine"}},
	}

	if got := p.sameNameAsRemote(); !slices.Equal(got, []string{"pdf"}) {
		t.Errorf("same = %v, want [pdf]", got)
	}
}

// The summary is redrawn in place by line count, so the note must also fit
// one 80-column row instead of wrapping.
func TestSummaryLines_PulledRepoSaysConfigIsNotPulled(t *testing.T) {
	has := func(p *initPlan) bool {
		return strings.Contains(strings.Join(summaryLines(p, "Ready to set up", ""), "\n"), notPulledNote)
	}
	remote := &remoteRepo{reachable: true, skills: 2}
	if !has(&initPlan{mode: "merge", git: true, remoteURL: "u", remote: remote, pull: true}) {
		t.Error("a pulled repo should say config.yaml is not pulled")
	}
	if has(&initPlan{mode: "merge", git: true, remoteURL: "u", remote: remote}) {
		t.Error("a linked-only remote brings nothing here, so there is nothing to say")
	}
	if row := fmt.Sprintf("  %-8s %s", "", notPulledNote); len(row) > 80 {
		t.Errorf("note row is %d columns, want at most 80", len(row))
	}
}

func TestSameTree_ComparesContent(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	write := func(dir, name, body string) {
		os.MkdirAll(filepath.Join(dir, name), 0o755)
		os.WriteFile(filepath.Join(dir, name, "SKILL.md"), []byte(body), 0o644)
	}
	write(src, "same", "x")
	write(dst, "same", "x")
	write(src, "edited", "x")
	write(dst, "edited", "y")

	if !sameTree(filepath.Join(src, "same"), filepath.Join(dst, "same")) {
		t.Error("identical folders should match")
	}
	if sameTree(filepath.Join(src, "edited"), filepath.Join(dst, "edited")) {
		t.Error("edited folders should not match")
	}
}

func TestDetectCLIDirectories_CrowUsesUniversal(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, dir := range []string{"skills", "crow"} {
		if err := os.MkdirAll(filepath.Join(home, ".agents", dir), 0o755); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, d := range detectCLIDirectories() {
			if d.name == "crow" {
				t.Fatal("Crow would sync the shared directory twice")
			}
			if d.name == "universal" {
				found = slices.Contains(d.via, "crow")
			}
		}
		if found != (dir == "crow") {
			t.Fatalf("after creating .agents/%s, detected Crow via universal = %t", dir, found)
		}
	}
}

func TestDetectCLIDirectories_OMPRequiresOwnInstall(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	piHome := filepath.Join(home, "pi-home")
	if err := os.MkdirAll(filepath.Join(piHome, "skills", "pi-skill"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PI_CODING_AGENT_DIR", piHome)
	for _, d := range detectCLIDirectories() {
		if d.name == "omp" {
			t.Fatalf("Pi-only home detected as OMP: %+v", d)
		}
	}
	if err := os.MkdirAll(filepath.Join(home, ".omp"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, d := range detectCLIDirectories() {
		if d.name == "omp" && d.path == filepath.Join(piHome, "skills") {
			return
		}
	}
	t.Fatal("installed OMP did not retain its environment-selected skills path")
}

func TestDetectCLIDirectories_PiRequiresOwnInstall(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	ompHome := filepath.Join(home, "omp-home")
	if err := os.MkdirAll(filepath.Join(ompHome, "skills", "omp-skill"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PI_CODING_AGENT_DIR", ompHome)
	found := func() string {
		for _, d := range detectCLIDirectories() {
			if d.name == "pi" {
				return d.path
			}
		}
		return ""
	}
	if got := found(); got != "" {
		t.Fatalf("OMP-only home detected as Pi: %s", got)
	}
	if err := os.MkdirAll(filepath.Join(home, ".pi", "agent"), 0755); err != nil {
		t.Fatal(err)
	}
	if got, want := found(), filepath.Join(ompHome, "skills"); got != want {
		t.Fatalf("installed Pi's skills path = %q, want %q", got, want)
	}
	// Pi creates the variable's folder when it first starts with it.
	fresh := filepath.Join(home, "fresh")
	t.Setenv("PI_CODING_AGENT_DIR", fresh)
	if got, want := found(), filepath.Join(fresh, "skills"); got != want {
		t.Fatalf("installed Pi's skills path before its folder exists = %q, want %q", got, want)
	}
}

func TestDiscover_OMPAccountAndPiOnly(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	account := filepath.Join(home, ".omp-work", "agent")
	if err := os.MkdirAll(account, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PI_CODING_AGENT_DIR", account)
	cfg := &config.Config{Targets: map[string]config.TargetConfig{"omp-work": {Agent: "omp", ConfigDir: account}}}
	for _, agent := range detectNewAgents(cfg) {
		if agent.name == "omp" {
			t.Fatal("Pi-only home offered as OMP by discover")
		}
	}
	if err := os.MkdirAll(filepath.Join(home, ".omp", "agent"), 0755); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".omp", "agent", "skills")
	found := false
	for _, agent := range detectNewAgents(cfg) {
		if agent.name == "omp" {
			found = true
			if agent.path != want {
				t.Fatalf("discover path = %q; want %q", agent.path, want)
			}
		}
	}
	if !found {
		t.Fatal("discover did not find installed OMP")
	}
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config.yaml"))
	if err := saveAddedAgents(cfg, []string{"omp"}, false, false, ""); err != nil {
		t.Fatal(err)
	}
	target := cfg.Targets["omp"]
	if target.SkillsConfig().Path != want {
		t.Fatalf("saved default = %q; want %q", target.SkillsConfig().Path, want)
	}
}

func TestDiscover_GeminiCLI(t *testing.T) {
	for _, tc := range []struct {
		name                                              string
		antigravity, skills, marker, binary, custom, want bool
	}{
		{name: "Antigravity only", antigravity: true},
		{name: "shared skills", antigravity: true, skills: true},
		{name: "skills alone", skills: true},
		{name: "Gemini before first run", binary: true, want: true},
		{name: "Gemini without skills or PATH", marker: true, want: true},
		{name: "different Gemini home", binary: true, custom: true},
		{name: "both tools", antigravity: true, skills: true, marker: true, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			t.Setenv("GEMINI_CLI_HOME", "")
			t.Setenv("PATH", home)
			if tc.custom {
				t.Setenv("GEMINI_CLI_HOME", t.TempDir())
			}
			mkdir := func(dir string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Join(home, ".gemini", dir), 0755); err != nil {
					t.Fatal(err)
				}
			}
			if tc.antigravity {
				for _, dir := range []string{"config/skills", "antigravity", "antigravity-cli"} {
					mkdir(dir)
				}
			}
			if tc.skills {
				mkdir("skills")
			}
			if tc.marker {
				mkdir("")
				if err := os.WriteFile(filepath.Join(home, ".gemini", "installation_id"), nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if tc.binary {
				name := "gemini"
				if runtime.GOOS == "windows" {
					name += ".exe"
				}
				if err := os.WriteFile(filepath.Join(home, name), nil, 0755); err != nil {
					t.Fatal(err)
				}
			}
			cfg := &config.Config{Targets: map[string]config.TargetConfig{}}
			if got := sliceHasName(detectNewAgents(cfg), "gemini", func(a agentInfo) string { return a.name }); got != tc.want {
				t.Errorf("discover gemini = %v, want %v", got, tc.want)
			}
			if got := sliceHasName(detectCLIDirectories(), "gemini", func(d detectedDir) string { return d.name }); got != tc.want {
				t.Errorf("init gemini = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestInspectRemote_PreservesRootIgnore(t *testing.T) {
	repo := t.TempDir()
	for _, name := range []string{"skills/public", "skills/private", "other/demo"} {
		dir := filepath.Join(repo, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, ".skillignore"), []byte("other/\nskills/private/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "init")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-m", "ignored skills")
	if r := inspectRemote(repo); r.subdir != "" || r.skills != 1 {
		t.Fatalf("want root with only public skill, got subdir=%q skills=%d", r.subdir, r.skills)
	}
}
