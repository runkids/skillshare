package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/search"
	"skillshare/internal/testutil"
)

// answerSkills answers each question about which skills to install with the
// skills at the next paths, and returns what each question offered.
func answerSkills(t *testing.T, answers ...[]string) *[][]string {
	t.Helper()
	asked := &[][]string{}
	old := askWhichSkills
	t.Cleanup(func() { askWhichSkills = old })
	askWhichSkills = func(skills []install.SkillInfo) ([]install.SkillInfo, error) {
		var offered []string
		var chosen []install.SkillInfo
		for _, s := range skills {
			offered = append(offered, s.Path)
			if len(answers) > len(*asked) && slices.Contains(answers[len(*asked)], s.Path) {
				chosen = append(chosen, s)
			}
		}
		slices.Sort(offered)
		*asked = append(*asked, offered)
		return chosen, nil
	}
	return asked
}

// searchHome is an empty home for installs from search, and its skills folder.
func searchHome(t *testing.T, mode runMode) (root, skills string) {
	t.Helper()
	root = t.TempDir()
	testutil.SetIsolatedXDG(t, root)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	skills = filepath.Join(root, "skills")
	if mode == modeProject {
		skills = filepath.Join(root, ".skillshare", "skills")
		if err := (&config.ProjectConfig{}).Save(root); err != nil {
			t.Fatal(err)
		}
	} else if err := (&config.Config{Source: skills, Targets: map[string]config.TargetConfig{}}).Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(skills, 0o755); err != nil {
		t.Fatal(err)
	}
	return root, skills
}

// skillFiles lists the installed SKILL.md files below dir.
func skillFiles(t *testing.T, dir string) string {
	t.Helper()
	var files []string
	if err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && d.Name() == "SKILL.md" {
			rel, _ := filepath.Rel(dir, filepath.Dir(p))
			files = append(files, filepath.ToSlash(rel))
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return strings.Join(files, " ")
}

// A result that names no skill copied the whole repository into one folder, and
// a later update left only its SKILL.md.
func TestSearchInstall_AsksWhichSkills(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "pack") // the skill at its root is named after it
	if err := os.Rename(skillRepo(t, map[string]string{"": "pack", "skills/a": "a", "skills/b": "b"}), repo); err != nil {
		t.Fatal(err)
	}
	pack := "file://" + filepath.ToSlash(repo)
	testutil.RunGit(t, repo, "branch", "feat/x")
	gitConfig := filepath.Join(t.TempDir(), "gitconfig")
	insteadOf := "[url \"" + pack + "\"]\n\tinsteadOf = https://git.example.com/o/pack.git\n"
	if err := os.WriteFile(gitConfig, []byte(insteadOf), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", gitConfig)
	branch := "https://git.example.com/o/pack/-/tree/feat/x"
	one := "file://" + filepath.ToSlash(skillRepo(t, map[string]string{"": "one"}))
	payload := testutil.ZIP(t, map[string]string{"SKILL.md": "---\nname: pack\n---\n", "skills/a/SKILL.md": "---\nname: a\n---\n", "skills/b/SKILL.md": "---\nname: b\n---\n"})
	zip := testutil.ServeZIP(t, &payload) + "/pack.zip"
	other := search.SearchResult{Name: "one", Source: one}

	for _, tc := range []struct {
		label, source string
		answers       [][]string // one per install
		want          string
		name          string // of the result, "pack" when empty
	}{
		{"some", pack, [][]string{{"skills/a"}}, "a", ""},
		{"all", pack, [][]string{{".", "skills/a", "skills/b"}}, "a b pack", ""},
		{"none", pack, [][]string{nil}, "", ""},
		{"the rest later", pack, [][]string{{"."}, {"skills/b"}}, "b pack", ""},
		{"the rest of a result named like the first", pack, [][]string{{"skills/a"}, {"skills/b"}}, "a b", "a"},
		{"a branch with a slash", branch, [][]string{{"skills/a"}, {"skills/b"}}, "a b", "a"},
		{"zip", zip, [][]string{{"."}, {"skills/b"}}, "b pack", ""},
	} {
		for _, mode := range []runMode{modeGlobal, modeProject} {
			for _, together := range []bool{false, true} {
				name := tc.label + "/global"
				if mode == modeProject {
					name = tc.label + "/project"
				}
				selected := []search.SearchResult{{Name: cmp.Or(tc.name, "pack"), Source: tc.source}}
				want := tc.want
				if together {
					name += "/with another"
					selected = append(selected, other)
					want = strings.Join(slices.Sorted(slices.Values(append(strings.Fields(want), "one"))), " ")
				}
				t.Run(name, func(t *testing.T) {
					root, skills := searchHome(t, mode)
					asked := answerSkills(t, tc.answers...)
					for range tc.answers {
						if err := batchInstallFromSearch(selected, mode, root); err != nil {
							t.Fatal(err)
						}
					}
					if len(*asked) != len(tc.answers) || !slices.Equal((*asked)[0], []string{".", "skills/a", "skills/b"}) {
						t.Errorf("asked %v", *asked)
					}
					if got := skillFiles(t, skills); got != want {
						t.Errorf("installed %q, want %q", got, want)
					}
					if mode == modeProject {
						cfg, err := config.LoadProject(root)
						if err != nil {
							t.Fatal(err)
						}
						var listed []string
						for _, s := range cfg.Skills {
							listed = append(listed, s.Name)
						}
						slices.Sort(listed)
						if got := strings.Join(listed, " "); got != want {
							t.Errorf("config lists %q, want %q", got, want)
						}
					}
				})
			}
		}
	}
}

// With nothing to choose, or a folder installed as a whole, there is no question.
func TestSearchInstall_AsksNothing(t *testing.T) {
	repo := skillRepo(t, map[string]string{"kit": "kit", "kit/child": "child"})
	one := "file://" + filepath.ToSlash(skillRepo(t, map[string]string{"": "one"}))
	payload := testutil.ZIP(t, map[string]string{"deep/x/SKILL.md": "---\nname: x\n---\n"})
	several := testutil.ZIP(t, map[string]string{"x/SKILL.md": "---\nname: x\n---\n", "y/SKILL.md": "---\nname: y\n---\n"})
	for _, tc := range []struct{ label, source, skill, want string }{
		{"one skill", one, "", "picked"},
		{"one skill in a ZIP", testutil.ServeZIP(t, &payload) + "/x.zip", "", "picked"},
		{"a skill of a ZIP by name", testutil.ServeZIP(t, &several) + "/xy.zip", "x", "picked"},
		{"a folder of a repository", "file://" + filepath.ToSlash(repo) + "//kit", "", "picked picked/child"},
		{"a local folder", filepath.Join(repo, "kit"), "", "picked picked/child"},
	} {
		for _, mode := range []runMode{modeGlobal, modeProject} {
			root, skills := searchHome(t, mode)
			asked := answerSkills(t)
			for range 2 { // the second time it is installed already
				if err := batchInstallFromSearch([]search.SearchResult{{Name: "picked", Source: tc.source, Skill: tc.skill}}, mode, root); err != nil {
					t.Errorf("%s: %v", tc.label, err)
				}
			}
			again := []search.SearchResult{{Name: "picked", Source: tc.source, Skill: tc.skill}, {Name: "picked", Source: tc.source, Skill: tc.skill}}
			if err := batchInstallFromSearch(again, mode, root); err != nil {
				t.Errorf("%s, several at once: %v", tc.label, err)
			}
			if len(*asked) != 0 {
				t.Errorf("%s: asked %v", tc.label, *asked)
			}
			if got := skillFiles(t, skills); got != tc.want {
				t.Errorf("%s: installed %q, want %q", tc.label, got, tc.want)
			}
		}
	}
}

// A folder that did not come from this source, or holds all of it, stays taken.
func TestSearchInstall_KeepsAnotherSkillOfThatName(t *testing.T) {
	pack := "file://" + filepath.ToSlash(skillRepo(t, map[string]string{"": "pack", "skills/a": "a"}))
	payload := testutil.ZIP(t, map[string]string{"SKILL.md": "---\nname: pack\n---\n", "skills/a/SKILL.md": "---\nname: a\n---\n"})
	zip := testutil.ServeZIP(t, &payload) + "/pack.zip"
	for label, entry := range map[string]*install.MetadataEntry{
		"no record":          nil,
		"the whole source":   {Source: pack, RepoURL: pack, Layout: install.LayoutDirectory},
		"another repository": {Source: "file:///other//pack", RepoURL: "file:///other", Subdir: "pack"},
		"a local folder":     {Source: "/x/pack", Type: "local-subdir", Subdir: "pack"},
	} {
		for _, source := range []string{pack, zip} {
			root, skills := searchHome(t, modeGlobal)
			if err := os.MkdirAll(filepath.Join(skills, "pack"), 0o755); err != nil {
				t.Fatal(err)
			}
			if entry != nil {
				store := install.LoadMetadataOrNew(skills)
				store.Set("pack", entry)
				if err := store.Save(skills); err != nil {
					t.Fatal(err)
				}
			}
			asked := answerSkills(t, []string{"skills/a"})
			if err := batchInstallFromSearch([]search.SearchResult{{Name: "pack", Source: source}}, modeGlobal, root); err != nil {
				t.Errorf("%s: %v", label, err)
			}
			if got := skillFiles(t, skills); len(*asked) != 0 || got != "" {
				t.Errorf("%s: asked %v, installed %q", label, *asked, got)
			}
		}
	}
}

// What the picker cannot offer is printed, with the command that does it.
func TestSearchInstall_SaysWhatIsLeft(t *testing.T) {
	repo := skillRepo(t, map[string]string{"skills/a": "a", "skills/b": "b"})
	for name, text := range map[string]string{
		"agents/rev.md": "---\nname: rev\n---\n",
		".gitmodules":   "[submodule \"v\"]\n\tpath = skills/a/vendor\n\turl = https://example.com/v.git\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(repo, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	testutil.RunGit(t, repo, "add", "-A")
	testutil.RunGit(t, repo, "update-index", "--add", "--cacheinfo", "160000,"+strings.Repeat("1", 40)+",skills/a/vendor")
	testutil.RunGit(t, repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "more")
	source := "file://" + filepath.ToSlash(repo)
	pick := search.SearchResult{Name: "pack", Source: source}
	command := "skillshare install " + shellArg(source)

	for mode, flag := range map[runMode]string{modeGlobal: " -g", modeProject: " -p"} {
		root, skills := searchHome(t, mode)
		if err := os.MkdirAll(filepath.Join(skills, "b"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(skills, "b", "mine.txt"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		answerSkills(t, []string{"skills/a"}, []string{"skills/b"}, []string{"skills/b"})
		var err error
		out := captureStdoutStderr(t, func() { err = batchInstallFromSearch([]search.SearchResult{pick}, mode, root) })
		for _, want := range []string{command + " --kind agent" + flag, `skipped git submodule "skills/a/vendor"`} {
			if err != nil || !strings.Contains(out, want) {
				t.Errorf("err = %v, output lacks %q:\n%s", err, want, out)
			}
		}
		if strings.Contains(out, "Options named above") {
			t.Errorf("options explained although none was named:\n%s", out)
		}
		// b is the user's own folder, so it is refused and the command fails.
		for _, selected := range [][]search.SearchResult{{pick}, {pick, {Name: "a", Source: source + "//skills/a"}}} {
			out = captureStdoutStderr(t, func() { err = batchInstallFromSearch(selected, mode, root) })
			if err == nil || !strings.Contains(out, "belong to: "+command+flag) {
				t.Errorf("%d results: err = %v, output:\n%s", len(selected), err, out)
			}
		}
	}
}

func TestSearchInstall_CountsOnlyWhatRanWithoutAsking(t *testing.T) {
	pack := "file://" + filepath.ToSlash(skillRepo(t, map[string]string{"skills/a": "a", "skills/b": "b"}))
	root, _ := searchHome(t, modeGlobal)
	answerSkills(t)
	out := captureStdoutStderr(t, func() {
		if err := batchInstallFromSearch([]search.SearchResult{{Name: "p", Source: pack}, {Name: "q", Source: pack}}, modeGlobal, root); err != nil {
			t.Error(err)
		}
	})
	if n := strings.Count(out, "No skills selected"); n != 2 || strings.Contains(out, "Installed") || strings.Contains(out, "No skills installed") {
		t.Errorf("output:\n%s", out)
	}
}

// Asking first must not change how a repository with one skill is installed.
func TestSearchInstall_KeepsLinksOfASingleSkill(t *testing.T) {
	repo := skillRepo(t, map[string]string{"": "one"})
	if err := os.Symlink("missing", filepath.Join(repo, "link")); err != nil {
		t.Skip("no symlinks:", err)
	}
	commitAll(t, repo)
	root, skills := searchHome(t, modeGlobal)
	if err := batchInstallFromSearch([]search.SearchResult{{Name: "one", Source: "file://" + filepath.ToSlash(repo)}}, modeGlobal, root); err != nil {
		t.Fatal(err)
	}
	if to, err := os.Readlink(filepath.Join(skills, "one", "link")); err != nil || to != "missing" {
		t.Errorf("link = %q, %v", to, err)
	}
}

func TestSearchInstall_CountsTwoSourcesOfOneName(t *testing.T) {
	root, _ := searchHome(t, modeGlobal)
	var selected []search.SearchResult
	for range 2 {
		selected = append(selected, search.SearchResult{Name: "n", Source: "file://" + filepath.ToSlash(skillRepo(t, map[string]string{"": "n"}))})
	}
	var err error
	out := captureStdoutStderr(t, func() { err = batchInstallFromSearch(selected, modeGlobal, root) })
	if err != nil || !strings.Contains(out, "Installed 1 skill, 1 skipped") {
		t.Errorf("err = %v, output:\n%s", err, out)
	}
}

func TestSearchInstall_ReportsAZIPWithoutSkills(t *testing.T) {
	payload := testutil.ZIP(t, map[string]string{"README.md": "hi"})
	root, _ := searchHome(t, modeGlobal)
	err := batchInstallFromSearch([]search.SearchResult{{Name: "n", Source: testutil.ServeZIP(t, &payload) + "/n.zip"}}, modeGlobal, root)
	if err == nil || !strings.Contains(err.Error(), "archive contains 0 skills") {
		t.Errorf("err = %v", err)
	}
}

// Like any global install, it drops the record of a skill whose folder is gone.
func TestSearchInstall_ReconcilesGlobalRecords(t *testing.T) {
	pack := "file://" + filepath.ToSlash(skillRepo(t, map[string]string{"skills/a": "a", "skills/b": "b"}))
	root, skills := searchHome(t, modeGlobal)
	store := install.LoadMetadataOrNew(skills)
	store.Set("gone", &install.MetadataEntry{Source: pack + "//skills/gone", RepoURL: pack, Subdir: "skills/gone"})
	if err := store.Save(skills); err != nil {
		t.Fatal(err)
	}
	answerSkills(t, []string{"skills/a"})
	if err := batchInstallFromSearch([]search.SearchResult{{Name: "pack", Source: pack}}, modeGlobal, root); err != nil {
		t.Fatal(err)
	}
	if got := install.LoadMetadataOrNew(skills).List(); !slices.Equal(got, []string{"a"}) {
		t.Errorf("records = %v, want only a", got)
	}
}

// A failed save ends the install with its reason and no further advice.
func TestSearchInstall_FailedSaveGivesItsReason(t *testing.T) {
	files := map[string]string{}
	var paths []string
	for i := range stoppedBatchSize {
		paths = append(paths, fmt.Sprintf("skills/a-%03d", i))
		files[paths[i]] = fmt.Sprintf("a-%03d", i)
	}
	repo := skillRepo(t, files)
	writeTestFile(t, filepath.Join(repo, "agents"), "helper.md", skillBody("helper"))
	commitAll(t, repo)
	pack := "file://" + filepath.ToSlash(repo)
	root, skills := searchHome(t, modeGlobal)
	answerSkills(t, paths)
	saved := failSecondSave(t, skills)
	var err error
	out := captureStdoutStderr(t, func() {
		err = batchInstallFromSearch([]search.SearchResult{{Name: "pack", Source: pack}}, modeGlobal, root)
	})
	if err == nil || !strings.Contains(err.Error(), "failed to save install metadata") || len(saved().Entries) == 0 {
		t.Errorf("err = %v, want the failed save", err)
	}
	if strings.Contains(out, "The source also has") {
		t.Errorf("offered agents after the stop:\n%s", out)
	}
}
