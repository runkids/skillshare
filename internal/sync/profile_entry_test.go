package sync

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/utils"
)

func TestDirChecksumWithRewrittenName(t *testing.T) {
	root := t.TempDir()
	skill := filepath.Join(root, "source")
	target := filepath.Join(root, "target")
	if err := os.MkdirAll(skill, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: demo\n---\nbody\n"
	if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "SKILL.md"), []byte("---\nname: repo-demo\n---\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := DirChecksumWithRewrittenName(skill, "repo-demo", DefaultFileIgnorePatterns())
	if err != nil {
		t.Fatal(err)
	}
	want, err := DirChecksumWithIgnore(target, DefaultFileIgnorePatterns())
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("rewritten checksum mismatch: got %s want %s", got, want)
	}
	if err := os.WriteFile(filepath.Join(target, "SKILL.md"), []byte("---\nname: repo-demo\n---\nedited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := DirChecksumWithIgnore(target, DefaultFileIgnorePatterns())
	if err != nil {
		t.Fatal(err)
	}
	if changed == got {
		t.Fatal("edited target retained generated checksum")
	}
}

func TestDirChecksumWithRewrittenNameMatchesWriterLayouts(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "spaced key", source: "---\nname : demo\nsummary: text\n---\nbody\n"},
		{name: "quoted key", source: "---\n\"name\": demo\n---\nbody\n"},
		{name: "flow mapping", source: "---\n{name: demo, summary: text}\n---\nbody\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			source := filepath.Join(root, "source")
			target := filepath.Join(root, "target")
			if err := os.MkdirAll(source, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(target, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(source, "SKILL.md"), []byte(tt.source), 0o644); err != nil {
				t.Fatal(err)
			}
			rewritten, err := utils.WithFrontmatterValue(tt.source, "name", "repo-demo")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(target, "SKILL.md"), []byte(rewritten), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := DirChecksumWithRewrittenName(source, "repo-demo", DefaultFileIgnorePatterns())
			if err != nil {
				t.Fatal(err)
			}
			want, err := DirChecksumWithIgnore(target, DefaultFileIgnorePatterns())
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatalf("rewritten checksum mismatch: got %s want %s", got, want)
			}
		})
	}
}
