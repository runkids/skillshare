package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIgnoredSkillWarningRootScope(t *testing.T) {
	root := initTestRepo(t)
	skills := filepath.Join(root, "skills")
	for _, dir := range []string{filepath.Join(skills, "tool"), filepath.Join(root, "extras")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"SKILL.md", "a.tmp", "b.tmp", "c.tmp", "d.tmp", "e.tmp", "f.tmp"} {
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	disabled := filepath.Join(skills, "tool", ".git.disabled")
	if err := os.Mkdir(disabled, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(disabled, "HEAD"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("*.tmp\n.git.disabled\n"), 0644); err != nil {
		t.Fatal(err)
	}
	warning := strings.Join(IgnoredSkillWarnings(root, skills), "")
	if strings.Contains(warning, ".git.disabled") || strings.Contains(warning, "extras") || strings.Count(warning, "skills/tool/") != 5 || !strings.Contains(warning, "…") {
		t.Fatalf("unexpected warning: %q", warning)
	}
}
