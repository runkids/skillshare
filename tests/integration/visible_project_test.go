//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestSyncProject_VisibleDirectoryAfterRename(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(root, "demo", map[string]string{"SKILL.md": "# Demo"})
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)

	link := filepath.Join(root, ".claude", "skills", "demo", "SKILL.md")
	if _, err := os.ReadFile(link); err != nil {
		t.Fatalf("initial target is unreadable: %v", err)
	}
	if err := os.Rename(filepath.Join(root, ".skillshare"), filepath.Join(root, "skillshare")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(link); !os.IsNotExist(err) {
		t.Fatalf("expected old target link to break after rename, got %v", err)
	}

	// Auto-detection must find the visible config and sync must repair old links.
	sb.RunCLIInDir(root, "sync").AssertSuccess(t)
	body, err := os.ReadFile(link)
	if err != nil || string(body) != "# Demo" {
		t.Fatalf("target was not repaired: body=%q err=%v", body, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".skillshare")); !os.IsNotExist(err) {
		t.Fatalf("sync recreated the hidden project directory: %v", err)
	}
}

func TestSyncProject_VisibleSymlinksAfterRename(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Join(sb.Root, "project")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(root, "init", "-p", "--targets", "claude", "--mode", "symlink").AssertSuccess(t)
	sb.CreateProjectSkill(root, "demo", map[string]string{"SKILL.md": "# Demo"})
	sb.RunCLIInDir(root, "extras", "init", "rules", "-p", "--target", ".claude/rules", "--mode", "symlink").AssertSuccess(t)
	if err := os.WriteFile(filepath.Join(root, ".skillshare/extras/rules/guide.md"), []byte("guide"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(root, "sync", "-p", "--all").AssertSuccess(t)
	if err := os.Rename(filepath.Join(root, ".skillshare"), filepath.Join(root, "skillshare")); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)
	sb.RunCLIInDir(root, "sync", "extras", "-p").AssertSuccess(t)
	for path, want := range map[string]string{"skills/demo/SKILL.md": "# Demo", "rules/guide.md": "guide"} {
		if got, err := os.ReadFile(filepath.Join(root, ".claude", path)); err != nil || string(got) != want {
			t.Errorf("%s = %q, err=%v", path, got, err)
		}
	}
}

func TestSyncProject_VisibleFileAfterRename(t *testing.T) {
	for _, mode := range []string{"append", "prepend", "import"} {
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("claude")
			target := filepath.Join(root, ".claude", "CLAUDE.md")
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				t.Fatal(err)
			}
			write := func(path, body string) {
				t.Helper()
				if err := os.WriteFile(path, []byte(body), 0644); err != nil {
					t.Fatal(err)
				}
			}
			read := func() string {
				t.Helper()
				data, err := os.ReadFile(target)
				if err != nil {
					t.Fatal(err)
				}
				return string(data)
			}
			write(target, "personal\n")
			sb.RunCLIInDir(root, "extras", "init", "prompts", "--file", "note.md", "--as", "CLAUDE.md", "--target", ".claude", "--mode", mode, "-p").AssertSuccess(t)
			source := "extras/prompts/note.md"
			write(filepath.Join(root, ".skillshare", source), "original\n")
			sb.RunCLIInDir(root, "sync", "extras", "-p").AssertSuccess(t)
			if err := os.Rename(filepath.Join(root, ".skillshare"), filepath.Join(root, "skillshare")); err != nil {
				t.Fatal(err)
			}
			write(filepath.Join(root, "skillshare", source), "revised\n")
			for range 2 {
				sb.RunCLIInDir(root, "sync", "extras", "-p").AssertSuccess(t)
				got := read()
				if strings.Contains(got, ".skillshare") || strings.Contains(got, "original") || strings.Count(got, "skillshare/"+source) != 1 || (mode != "import" && strings.Count(got, "revised") != 1) {
					t.Fatalf("after sync: %q", got)
				}
			}
			sb.RunCLIInDir(root, "extras", "remove", "prompts", "-p", "--force").AssertSuccess(t)
			if got := read(); got != "personal\n" {
				t.Fatalf("after remove: %q", got)
			}
		})
	}
}
