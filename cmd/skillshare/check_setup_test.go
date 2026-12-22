package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestCheckFilteredSetupWarnings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config.yaml"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	cfg := &config.Config{Source: filepath.Join(home, "skills")}
	dest := filepath.Join(cfg.Source, "_editor")
	if err := os.MkdirAll(dest, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "SKILL.md"), []byte("# Editor"), 0600); err != nil {
		t.Fatal(err)
	}
	initGitRepoForTest(t, dest)
	runGit(t, dest, "remote", "add", "origin", "file://"+dest)
	digest := strings.Repeat("a", 64)
	cfg.TrackedSetups = map[string]config.TrackedSetup{"_other": {Digest: digest}, "_editor": {Digest: digest}}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	out := captureStdout(t, func() {
		if err := runCheckCommand([]string{"-g", "--json", "_editor"}); err != nil {
			t.Fatal(err)
		}
	})
	if strings.Contains(out, "_other") || !strings.Contains(out, "_editor: reviewed hook snapshot is missing") {
		t.Fatal(out)
	}
}
