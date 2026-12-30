package main

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/search"
	"skillshare/internal/testutil"
)

// A hub entry can name one skill of a larger repository. Installing it copied
// the whole repository into a folder with the entry's name.
func TestSearchInstall_OnlyTheNamedSkill(t *testing.T) {
	repo := t.TempDir()
	for dir, name := range map[string]string{"skills/pdf": "pdf", "skills/docx": "docx", "old/docx": "docx"} {
		if err := os.MkdirAll(filepath.Join(repo, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, dir, "SKILL.md"), []byte("---\nname: "+name+"\ndescription: "+dir+"\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	testutil.RunGit(t, repo, "init", "-q")
	testutil.RunGit(t, repo, "add", "-A")
	testutil.RunGit(t, repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "skills")

	whole := t.TempDir()
	if err := os.WriteFile(filepath.Join(whole, "SKILL.md"), []byte("---\nname: whole\ndescription: d\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, whole, "init", "-q")
	testutil.RunGit(t, whole, "add", "-A")
	testutil.RunGit(t, whole, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "skill")

	url := "file://" + filepath.ToSlash(repo)
	for _, tc := range []struct{ label, source, skill, subdir string }{
		{"by name", url, "pdf", "skills/pdf"},
		{"by name in another case", url, "PDF", "skills/pdf"},
		{"by path", url, "old/docx", "old/docx"},
		{"below a folder of the repository", url + "//skills", "docx", "skills/docx"},
		{"its own folder", url + "//skills/pdf", "pdf", "skills/pdf"},
		{"its own folder under another name", url + "//skills/pdf", "pdf-tools", "skills/pdf"},
		{"a repository that is one skill", "file://" + filepath.ToSlash(whole), "other", "."},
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
			from, subdir := repo, tc.subdir
			if subdir == "." {
				from, subdir = whole, ""
			}
			want, err := os.ReadFile(filepath.Join(from, subdir, "SKILL.md"))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(want) {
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
