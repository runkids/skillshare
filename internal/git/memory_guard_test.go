package git

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestMemoryGuardChecksConfiguredFiles(t *testing.T) {
	dir := t.TempDir()
	gitExec(t, dir, "init")
	cfg := &config.Config{GitRoot: "extras", Sources: config.GlobalSources{Extras: dir},
		Targets: map[string]config.TargetConfig{"team": {Instructions: &config.TargetInstructionsConfig{Path: filepath.Join(dir, "policy.txt")}}},
		Extras:  []config.ExtraConfig{{Name: "personal", File: "team.md", Targets: []config.ExtraTargetConfig{{As: "CLAUDE.md"}}}}}
	token := "gh" + "p_" + strings.Repeat("a1B2", 9)
	paths := []string{"policy.txt", "personal/team.md", ".goosehints", ".CLAUDE.md", "memory/" + token + ".md"}
	if os.Symlink(dir+"/book", filepath.Join(dir, "memory-link")) == nil {
		cfg.Extras = append(cfg.Extras, config.ExtraConfig{Name: "memory", Source: filepath.Join(dir, "memory-link")})
		paths = append(paths, "book/current.md")
	}
	for _, rel := range paths {
		name := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(token), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(err error) {
		t.Helper()
		var secret *MemorySecretError
		if !errors.As(err, &secret) || len(secret.Paths) != len(paths) || strings.Contains(err.Error(), token) {
			t.Errorf("did not safely flag all %d paths", len(paths))
		}
	}
	check(CheckMemoryChanges(dir, cfg))
	gitExec(t, dir, "add", "-A")
	for _, rel := range paths {
		if err := os.WriteFile(filepath.Join(dir, rel), []byte("clean"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check(CheckMemoryIndex(dir, cfg))
}
