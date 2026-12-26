package main

import (
	"os"
	"path/filepath"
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
		if err := batchInstallFromSearchWithProgress(picked, modeProject, project); err != nil {
			t.Fatal(err)
		}
		cfg, err := config.LoadProject(project)
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.Skills) != 1 || cfg.Skills[0].Name != "demo" {
			t.Errorf("%s: declared %+v, want demo", step, cfg.Skills)
		}
	}
}
