package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/search"
)

// Picking a skill in the search declares it in the project again, also when an
// old copy that the config no longer lists is still there.
func TestBatchInstallFromSearch_DeclaresAPickedSkillAgain(t *testing.T) {
	project, repo := t.TempDir(), filepath.Join(t.TempDir(), "team")
	for _, dir := range []string{filepath.Join(repo, "demo"), filepath.Join(project, ".skillshare", "skills")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, "demo", "SKILL.md"), []byte("---\nname: demo\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	initGitRepoForTest(t, repo)
	picked := []search.SearchResult{{Name: "demo", Source: "file://" + repo + "//demo"}}

	for _, step := range []string{"first install", "after a teammate removed it"} {
		if err := (&config.ProjectConfig{}).Save(project); err != nil {
			t.Fatal(err)
		}
		output := captureStdoutStderr(t, func() {
			if err := batchInstallFromSearchWithProgress(picked, modeProject, project); err != nil {
				t.Fatal(err)
			}
		})
		if !strings.Contains(output, "lists demo at a path of this machine") {
			t.Errorf("%s: output does not say that teammates cannot install it:\n%s", step, output)
		}
		cfg, err := config.LoadProject(project)
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.Skills) != 1 || cfg.Skills[0].Name != "demo" {
			t.Errorf("%s: declared %+v, want demo", step, cfg.Skills)
		}
	}

	gitignore := filepath.Join(project, ".skillshare", ".gitignore")
	if err := os.Remove(gitignore); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(gitignore, 0o755); err != nil {
		t.Fatal(err)
	}
	output := captureStdoutStderr(t, func() {
		_ = batchInstallFromSearchWithProgress(picked, modeProject, project)
	})
	if !strings.Contains(output, "Failed to update the project config") {
		t.Errorf("output does not say that the config was not updated:\n%s", output)
	}
}

// So does the search that installs a single result.
func TestInstallFromSearchResultProject_SaysWhatToCommit(t *testing.T) {
	project, source := t.TempDir(), filepath.Join(t.TempDir(), "demo")
	for _, dir := range []string{source, filepath.Join(project, ".skillshare", "skills")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(source, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := (&config.ProjectConfig{}).Save(project); err != nil {
		t.Fatal(err)
	}

	output := captureStdoutStderr(t, func() {
		if err := installFromSearchResultProject(search.SearchResult{Name: "demo", Source: source}, project); err != nil {
			t.Fatal(err)
		}
	})

	if !strings.Contains(output, "commit .skillshare/skills/demo") {
		t.Errorf("output does not name the folder to commit:\n%s", output)
	}
}
