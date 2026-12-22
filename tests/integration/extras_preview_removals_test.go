//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/testutil"
)

func TestExtras_PreviewMergeRemoval(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(root, "extras", "init", "notes", "--target", "~/notes", "-p").AssertSuccess(t)
	src := filepath.Join(root, ".skillshare", "extras", "notes")
	dst := filepath.Join(sb.Home, "notes")
	sb.WriteFile(filepath.Join(src, "keep.md"), "keep")
	sb.WriteFile(filepath.Join(src, "drop.md"), "drop")
	sb.RunCLIInDir(root, "sync", "extras", "-p").AssertSuccess(t)
	if err := os.Remove(filepath.Join(src, "drop.md")); err != nil {
		t.Fatal(err)
	}

	diff := sb.RunCLIInDir(root, "diff", "-p")
	diff.AssertSuccess(t)
	diff.AssertAnyOutputContains(t, "- drop.md")
	result := sb.RunCLIInDir(root, "diff", "-p", "--json")
	result.AssertSuccess(t)
	var report struct {
		Extras []struct {
			Target string
			Synced bool
			Items  []struct{ Action, File string }
		}
	}
	if err := json.Unmarshal([]byte(result.Stdout), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Extras) != 1 || report.Extras[0].Target != "~/notes" || report.Extras[0].Synced || len(report.Extras[0].Items) != 1 ||
		report.Extras[0].Items[0].Action != "remove" || report.Extras[0].Items[0].File != "drop.md" {
		t.Fatalf("unexpected diff: %s", result.Stdout)
	}

	preview := sb.RunCLIInDir(root, "sync", "extras", "-p", "--dry-run")
	preview.AssertSuccess(t)
	preview.AssertAnyOutputContains(t, "1 pruned")
	for _, dry := range []bool{true, false} {
		args := []string{"sync", "extras", "-p", "--json"}
		if dry {
			args = append(args, "--dry-run")
		}
		res := sb.RunCLIInDir(root, args...)
		res.AssertSuccess(t)
		res.AssertAnyOutputContains(t, `"pruned": 1`)
		drop := filepath.Join(dst, "drop.md")
		if dry {
			if !sb.IsSymlink(drop) {
				t.Fatal("dry run removed drop.md")
			}
		} else if _, err := os.Lstat(drop); !os.IsNotExist(err) {
			t.Fatalf("expected drop.md to be gone, got %v", err)
		}
		if !sb.IsSymlink(filepath.Join(dst, "keep.md")) {
			t.Fatal("missing keep.md link")
		}
	}

	if err := os.Remove(filepath.Join(src, "keep.md")); err != nil {
		t.Fatal(err)
	}
	last := sb.RunCLIInDir(root, "sync", "extras", "-p", "--dry-run")
	last.AssertSuccess(t)
	last.AssertAnyOutputContains(t, "1 pruned")
	if !sb.IsSymlink(filepath.Join(dst, "keep.md")) {
		t.Fatal("dry run removed keep.md")
	}
}

func TestExtras_PreviewSkipsAgentTargetRemovals(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	sb.WriteProjectConfig(root, `targets:
  - claude
extras:
  - name: agents
    targets:
      - path: .claude/agents
`)
	src := filepath.Join(root, ".skillshare", "extras", "agents", "drop.md")
	sb.WriteFile(src, "drop")
	sb.RunCLIInDir(root, "sync", "extras", "-p").AssertSuccess(t)
	if err := os.Remove(src); err != nil {
		t.Fatal(err)
	}
	sb.WriteFile(filepath.Join(root, ".skillshare", "agents", "demo.md"), "# Demo")
	diff := sb.RunCLIInDir(root, "diff", "-p", "--json")
	diff.AssertSuccess(t)
	diff.AssertOutputNotContains(t, `"file": "drop.md"`)
}
