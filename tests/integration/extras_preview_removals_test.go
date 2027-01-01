//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// Deleting a file from an extra's source makes the next sync remove its link.
// Every preview says so, and the sync then removes just that (#1434).
func TestExtras_PreviewsAnnounceRemovals(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	source := filepath.Join(root, ".skillshare", "extras", "notes")
	sb.WriteFile(filepath.Join(source, "keep.md"), "keep")
	sb.WriteFile(filepath.Join(source, "drop.md"), "drop")
	sb.WriteProjectConfig(root, `targets:
  - claude
extras:
  - name: notes
    targets:
      - path: .claude/notes
`)
	sb.RunCLIInDir(root, "sync", "extras", "-p").AssertSuccess(t)
	if err := os.Remove(filepath.Join(source, "drop.md")); err != nil {
		t.Fatal(err)
	}

	for _, preview := range []struct {
		args []string
		want string
	}{
		{[]string{"diff", "-p", "--no-tui"}, "- drop.md  orphaned file"},
		{[]string{"diff", "-p", "--json"}, `"action": "remove"`},
		{[]string{"sync", "extras", "-p", "--dry-run"}, "1 pruned"},
		{[]string{"sync", "extras", "-p", "--dry-run", "--json"}, `"pruned": 1`},
		{[]string{"sync", "--all", "-p", "--dry-run"}, "1 pruned"},
	} {
		result := sb.RunCLIInDir(root, preview.args...)
		result.AssertSuccess(t)
		if !strings.Contains(result.Stdout, preview.want) {
			t.Errorf("%s does not say %q:\n%s", strings.Join(preview.args, " "), preview.want, result.Stdout)
		}
	}
	link := filepath.Join(root, ".claude", "notes", "drop.md")
	if _, err := os.Lstat(link); err != nil {
		t.Fatalf("a preview removed the link: %v", err)
	}

	sb.RunCLIInDir(root, "sync", "extras", "-p", "--json").AssertOutputContains(t, `"pruned": 1`)
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Errorf("sync kept the link: %v", err)
	}
	if !sb.FileExists(filepath.Join(root, ".claude", "notes", "keep.md")) {
		t.Error("sync removed keep.md")
	}
}
