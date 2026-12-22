package main

import (
	"os"
	"path/filepath"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"strings"
	"testing"
)

func setupReviewRepo(t *testing.T) (*config.Config, *install.Source, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config.yaml"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	repo := filepath.Join(home, "editor")
	for name, body := range map[string]string{"SKILL.md": "# Editor", "hooks/hooks.json": `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"node \"${PLUGIN_ROOT}/hooks/check.js\"","timeout":60}]}]}}`, "hooks/check.js": "// new"} {
		path := filepath.Join(repo, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	initGitRepoForTest(t, repo)
	cfg := &config.Config{Source: filepath.Join(home, "skills"), Targets: map[string]config.TargetConfig{"claude": {}}}
	if err := os.MkdirAll(cfg.Source, 0700); err != nil {
		t.Fatal(err)
	}
	src, err := install.ParseSource("https://github.com/example/editor/tree/feature/editor")
	if err != nil {
		t.Fatal(err)
	}
	src.CloneURL = "file://" + repo
	return cfg, src, repo
}
func TestSetupReviewFileChanges(t *testing.T) {
	cfg, src, repo := setupReviewRepo(t)
	src = &install.Source{Type: install.SourceTypeGitHTTPS, Raw: src.CloneURL, CloneURL: src.CloneURL}
	digest := strings.Repeat("a", 64)
	cfg.TrackedSetups = map[string]config.TrackedSetup{"_editor": {Parts: []string{"hooks@claude"}, Digest: digest}}
	old := filepath.Join(config.StateDir(), "tracked-hooks", digest, "hooks")
	if err := os.MkdirAll(old, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "check.js"), []byte("// old"), 0600); err != nil {
		t.Fatal(err)
	}
	out := captureStdout(t, func() {
		if _, err := handleTrackedRepoInstall(src, cfg, install.InstallOptions{Name: filepath.Base(repo), SetupParts: "*", DryRun: true}); err != nil {
			t.Fatal(err)
		}
	})
	if !strings.Contains(out, "~ hooks/check.js") {
		t.Fatal(out)
	}
}
func TestSetupReviewSlashBranch(t *testing.T) {
	cfg, src, repo := setupReviewRepo(t)
	runGit(t, repo, "branch", "feature/editor")
	if _, err := handleTrackedRepoInstall(src, cfg, install.InstallOptions{Kind: "skill", Name: "editor", SetupParts: "*", DryRun: true}); err != nil {
		t.Fatal(err)
	}
}
