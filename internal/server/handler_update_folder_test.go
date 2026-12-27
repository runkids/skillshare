package server

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
)

// folderInstallServer has the local folder pack installed with the skills
// alpha and beta, and beta changed in its source since.
func folderInstallServer(t *testing.T) (s *Server, folder string) {
	t.Helper()
	s, src := newTestServer(t)
	source := filepath.Join(t.TempDir(), "pack")
	folder = filepath.Join(src, "pack")
	write := func(path, content string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"alpha", "beta"} {
		write(filepath.Join(source, name, "SKILL.md"), "# Original")
	}
	parsed, err := install.ParseSource(source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := install.Install(parsed, folder, install.InstallOptions{SourceDir: src, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}
	if err := s.reloadSkillsStore(); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(source, "beta", "SKILL.md"), "# Changed")
	return s, folder
}

func TestUpdate_FolderInstallKeepsAnAddedSkill(t *testing.T) {
	updates := map[string]func(s *Server, force bool) updateResultItem{
		"one": func(s *Server, force bool) updateResultItem { return s.updateSingle("pack", force, true) },
		"selected": func(s *Server, force bool) updateResultItem {
			return s.newSkillBatch([]string{"pack"}, force, true, false, nil).update("pack")
		},
		"all": func(s *Server, force bool) updateResultItem { return s.updateAll(force, true, false)[0] },
	}
	for name, update := range updates {
		t.Run(name, func(t *testing.T) {
			s, folder := folderInstallServer(t)
			mine := filepath.Join(folder, "mine", "SKILL.md")
			if err := os.MkdirAll(filepath.Dir(mine), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(mine, []byte("# Mine"), 0o644); err != nil {
				t.Fatal(err)
			}

			for _, force := range []bool{false, true} {
				got := update(s, force)
				if _, err := os.Stat(mine); err != nil {
					t.Fatalf("force=%v deleted the added skill", force)
				}
				if got.Action == "updated" || !strings.Contains(got.Message, "pack/mine") || strings.Contains(got.Message, "try force") {
					t.Errorf("force=%v: got %+v, want a refusal that names pack/mine and offers no force", force, got)
				}
			}

			if err := os.RemoveAll(filepath.Dir(mine)); err != nil {
				t.Fatal(err)
			}
			if got := update(s, false); got.Action != "updated" {
				t.Errorf("unchanged folder: got %+v, want updated", got)
			}
		})
	}
}

// A repository's skills share one fetch, which does not know folders of skills.
func TestUpdateAll_UpdatesRepositoryFolder(t *testing.T) {
	s, src := newTestServer(t)
	repo := t.TempDir()
	initGitRepo(t, repo)
	commit := func(body string) {
		for _, name := range []string{"one", "deep/pack/alpha", "deep/pack/beta"} {
			file := filepath.Join(repo, name, "SKILL.md")
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		runGit(t, repo, "add", ".")
		runGit(t, repo, "commit", "-m", body)
	}
	commit("# First")
	for name, subdir := range map[string]string{"one": "one", "pack": "deep/pack"} {
		source, err := install.ParseSource("file://" + repo + "//" + subdir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := install.Install(source, filepath.Join(src, name), install.InstallOptions{SourceDir: src, SkipAudit: true}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.reloadSkillsStore(); err != nil {
		t.Fatal(err)
	}
	commit("# Second")

	for _, item := range s.updateAll(false, true, false) {
		if item.Action != "updated" {
			t.Errorf("got %+v, want updated", item)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(src, "pack", "alpha", "SKILL.md")); string(got) != "# Second" {
		t.Errorf("alpha = %q, want the new version", got)
	}
}

func TestUpdateAll_SkipsChangedPackButVisitsNestedInstalls(t *testing.T) {
	for _, nested := range []bool{false, true} {
		for _, stream := range []bool{false, true} {
			s, folder := folderInstallServer(t)
			upstream := s.skillsStore.GetByPath("pack").Source
			if nested {
				solo := filepath.Join(t.TempDir(), "solo")
				addSkill(t, filepath.Dir(solo), "solo")
				source, err := install.ParseSource(solo)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := install.Install(source, filepath.Join(folder, "solo"), install.InstallOptions{SourceDir: s.skillsSource()}); err != nil {
					t.Fatal(err)
				}
				if err := s.reloadSkillsStore(); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(solo, "SKILL.md"), []byte("# New solo"), 0644); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Remove(filepath.Join(upstream, "alpha", "SKILL.md")); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest("POST", "/api/update", strings.NewReader(`{"all":true,"force":true}`))
			if stream {
				req = httptest.NewRequest("GET", "/api/update/stream?force=true", nil)
			}
			rr := httptest.NewRecorder()
			s.handler.ServeHTTP(rr, req)
			if !strings.Contains(rr.Body.String(), `"action":"skipped"`) {
				t.Errorf("nested=%v stream=%v: %s", nested, stream, rr.Body)
			}
			for file, want := range map[string]string{"alpha": "# Original", "beta": "# Original", "solo": "# New solo"} {
				if file == "solo" && !nested {
					continue
				}
				if got, err := os.ReadFile(filepath.Join(folder, file, "SKILL.md")); err != nil || string(got) != want {
					t.Errorf("nested=%v stream=%v %s=%q, %v", nested, stream, file, got, err)
				}
			}
		}
	}
}
