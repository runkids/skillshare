package main

import (
	"os"
	"path/filepath"
	"runtime"
	"skillshare/internal/config"
	"skillshare/internal/hooks"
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
	for name, body := range map[string]string{"SKILL.md": "# Editor", "hooks/hooks.json": `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"node \"${PLUGIN_ROOT}/hooks/check.js\"","timeout":60}]}]}}`, "hooks/check.js": "// old"} {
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
	if runtime.GOOS == "windows" {
		t.Skip("tracked hook commands require a POSIX shell")
	}
	cfg, src, repo := setupReviewRepo(t)
	digest, err := hooks.TrackedDigest(repo)
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(config.StateDir(), "tracked-hooks", digest)
	if err := hooks.PublishTrackedSnapshot(repo, old, digest); err != nil {
		t.Fatal(err)
	}
	cfg.TrackedSetups = map[string]config.TrackedSetup{"_editor": {Parts: []string{"hooks@claude"}, Digest: digest}}
	runGit(t, repo, "checkout", "-b", "feature/editor")
	if err := os.WriteFile(filepath.Join(repo, "hooks", "check.js"), []byte("// new"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "commit", "-am", "Update hook")
	runGit(t, repo, "checkout", "-")
	out := captureStdout(t, func() {
		if _, err := handleTrackedRepoInstall(src, cfg, install.InstallOptions{Kind: "skill", Name: "editor", SetupParts: "*", DryRun: true}); err != nil {
			t.Fatal(err)
		}
	})
	if !strings.Contains(out, "~ hooks/check.js") {
		t.Fatal(out)
	}
}
