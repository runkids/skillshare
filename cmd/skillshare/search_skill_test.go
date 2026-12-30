package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/search"
	"skillshare/internal/testutil"
)

// skillRepo commits one skill per folder, each with the name it maps to.
func skillRepo(t *testing.T, skills map[string]string) string {
	t.Helper()
	repo := t.TempDir()
	for dir, name := range skills {
		if err := os.MkdirAll(filepath.Join(repo, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, dir, "SKILL.md"), []byte("---\nname: "+name+"\ndescription: "+dir+"\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	testutil.RunGit(t, repo, "init", "-q")
	commitAll(t, repo)
	return repo
}

func commitAll(t *testing.T, repo string) {
	t.Helper()
	testutil.RunGit(t, repo, "add", "-A")
	testutil.RunGit(t, repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "skills")
}

// A hub entry can name one skill of a larger repository. Installing it copied
// the whole repository into a folder with the entry's name.
func TestSearchInstall_OnlyTheNamedSkill(t *testing.T) {
	repo := skillRepo(t, map[string]string{"skills/pdf": "pdf", "skills/docx": "docx", "old/docx": "docx"})
	whole := skillRepo(t, map[string]string{"": "whole"})
	flat := skillRepo(t, map[string]string{"docx": "docx", "other/docx": "docx"})

	url := "file://" + filepath.ToSlash(repo)
	for _, tc := range []struct{ label, source, skill, subdir string }{
		{"by name", url, "pdf", "skills/pdf"},
		{"by name in another case", url, "PDF", "skills/pdf"},
		{"by path", url, "old/docx", "old/docx"},
		{"below a folder of the repository", url + "//skills", "docx", "skills/docx"},
		{"its own folder", url + "//skills/pdf", "pdf", "skills/pdf"},
		{"its own folder under another name", url + "//skills/pdf", "pdf-tools", "skills/pdf"},
		{"a repository that is one skill", "file://" + filepath.ToSlash(whole), "other", "."},
		{"a top-level folder with a shared name", "file://" + filepath.ToSlash(flat), "docx", "docx"},
		{"a folder with only another skill", url + "//old", "pdf", ""},
		{"a name two skills share", url, "docx", ""},
		{"a skill that is gone", url, "xlsx", ""},
		{"only part of a name", url, "pd", ""},
	} {
		run := func(t *testing.T, project bool, pick func(root string) error) {
			root := t.TempDir()
			testutil.SetIsolatedXDG(t, root)
			t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
			skills := filepath.Join(root, "skills")
			if project {
				skills = filepath.Join(root, ".skillshare", "skills")
				if err := os.MkdirAll(skills, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := (&config.ProjectConfig{}).Save(root); err != nil {
					t.Fatal(err)
				}
			} else if err := (&config.Config{Source: skills, Targets: map[string]config.TargetConfig{}}).Save(); err != nil {
				t.Fatal(err)
			}
			err := pick(root)
			dest := filepath.Join(skills, "picked")
			if tc.subdir == "" {
				if _, statErr := os.Stat(dest); err == nil || !os.IsNotExist(statErr) {
					t.Fatalf("err = %v, folder: %v, want nothing installed", err, statErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join(dest, "SKILL.md"))
			if err != nil {
				t.Fatal(err)
			}
			from, subdir := strings.TrimPrefix(tc.source, "file://"), tc.subdir
			from, _, _ = strings.Cut(from, "//")
			if subdir == "." {
				subdir = ""
			}
			want, err := os.ReadFile(filepath.Join(from, subdir, "SKILL.md"))
			if err != nil {
				t.Fatal(err)
			}
			// Git for Windows checks out text files with CRLF.
			if strings.ReplaceAll(string(got), "\r\n", "\n") != string(want) {
				t.Errorf("installed %q, want %q", got, want)
			}
			// Update finds the skill again through its record.
			if entry := install.LoadMetadataOrNew(skills).GetExact("picked"); entry == nil || entry.Subdir != subdir {
				t.Errorf("record = %+v, want subdir %q", entry, subdir)
			}
		}
		pick := search.SearchResult{Name: "picked", Source: tc.source, Skill: tc.skill}
		t.Run(tc.label+"/global", func(t *testing.T) {
			run(t, false, func(root string) error { return batchInstallFromSearch([]search.SearchResult{pick}, modeGlobal, root) })
		})
		t.Run(tc.label+"/project", func(t *testing.T) {
			run(t, true, func(root string) error { return batchInstallFromSearch([]search.SearchResult{pick}, modeProject, root) })
		})
		t.Run(tc.label+"/several", func(t *testing.T) {
			other := search.SearchResult{Name: "other", Source: url + "//skills/pdf", Skill: "pdf"}
			run(t, false, func(root string) error {
				return batchInstallFromSearch([]search.SearchResult{pick, other}, modeGlobal, root)
			})
		})
	}
}

// The path in the advice must not also be a name, which install -s tries first.
func TestNamedSkill_AdvicePath(t *testing.T) {
	skills := []install.SkillInfo{{Name: "docx", Path: "docx"}, {Name: "docx", Path: "other/docx"}}
	_, err := namedSkill(skills, "DOCX", "o/r")
	if err == nil || !strings.HasSuffix(err.Error(), "skillshare install o/r -s other/docx") {
		t.Errorf("err = %v", err)
	}
}

// Update keeps only SKILL.md of a skill at the root of a repository with skills
// below it, so installing the files beside it would lose them later. A folder of
// a repository, or a local one, keeps all of its files.
func TestInstallSearchPick_RootSkillInstallsWhatUpdateKeeps(t *testing.T) {
	repo := skillRepo(t, map[string]string{"": "root", "skills/child": "child", "kit": "kit", "kit/skills/child": "child"})
	for _, f := range []string{"run.sh", "kit/run.sh"} {
		if err := os.WriteFile(filepath.Join(repo, f), []byte("echo hi\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	commitAll(t, repo)
	url := "file://" + filepath.ToSlash(repo)
	payload := testutil.ZIP(t, map[string]string{"SKILL.md": "# root", "run.sh": "echo hi", "skills/child/SKILL.md": "# child"})
	for _, tc := range []struct {
		source, skill string
		whole         bool
	}{
		{testutil.ServeZIP(t, &payload) + "/pack.zip", ".", false},
		{url, filepath.Base(repo), false},
		{url, ".", false},
		{url + "//kit", "kit", true},
		{filepath.Join(repo, "kit"), "kit", true},
	} {
		source, err := install.ParseSource(tc.source)
		if err != nil {
			t.Fatal(err)
		}
		skills := t.TempDir()
		opts := install.InstallOptions{SourceDir: skills}
		dest := filepath.Join(skills, "picked")
		if _, err := installSearchPick(source, dest, tc.skill, opts); err != nil {
			t.Fatal(err)
		}
		for f, want := range map[string]bool{"SKILL.md": true, "run.sh": tc.whole, "skills/child/SKILL.md": tc.whole} {
			if _, err := os.Stat(filepath.Join(dest, f)); (err == nil) != want {
				t.Errorf("%s: %s installed = %v, want %v", tc.source, f, err == nil, want)
			}
		}
	}
}

func TestInstallSearchPick_WarnsSkippedSubmodule(t *testing.T) {
	repo := skillRepo(t, map[string]string{"skills/pdf": "pdf", "skills/docx": "docx"})
	modules := "[submodule \"v\"]\n\tpath = skills/pdf/vendor\n\turl = https://example.com/v.git\n"
	if err := os.WriteFile(filepath.Join(repo, ".gitmodules"), []byte(modules), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, repo, "add", "-A")
	testutil.RunGit(t, repo, "update-index", "--add", "--cacheinfo", "160000,"+strings.Repeat("1", 40)+",skills/pdf/vendor")
	testutil.RunGit(t, repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "submodule")
	if got := strings.Join(pickFrom(t, repo, "pdf").Warnings, "\n"); !strings.Contains(got, `skipped git submodule "skills/pdf/vendor"`) {
		t.Errorf("warnings = %q", got)
	}
}

func pickFrom(t *testing.T, repo, skill string) *install.InstallResult {
	t.Helper()
	source, err := install.ParseSource("file://" + filepath.ToSlash(repo))
	if err != nil {
		t.Fatal(err)
	}
	skills := t.TempDir()
	result, err := installSearchPick(source, filepath.Join(skills, "picked"), skill, install.InstallOptions{SourceDir: skills})
	if err != nil {
		t.Fatal(err)
	}
	return result
}
