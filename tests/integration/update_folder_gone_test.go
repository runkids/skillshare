//go:build !online

package integration

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// Regression for #2003: with several items to update, a repo whose only tracked
// folder upstream renamed was counted as skipped, and nothing named the folder.
func TestUpdateAll_ReportsARemovedTrackedFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)

	const skill = "---\nname: guide\ndescription: Write notes\n---\n# Guide\n"
	install := func(name string) (seed string) {
		t.Helper()
		root := filepath.Join(sb.Root, name)
		remote := testutil.SetupBareRemoteRepo(t, root)
		testutil.SeedRemoteBranch(t, root, remote, "main", map[string]string{"skills/" + name + "/SKILL.md": strings.ReplaceAll(skill, "guide", name)})
		sb.RunCLI("install", "file://"+remote+"//skills", "--track", "--name", name).AssertSuccess(t)
		return filepath.Join(root, "seed-main")
	}
	moved, other := install("moved"), install("other")
	testutil.RunGit(t, moved, "mv", "skills", "packs")
	testutil.RunGit(t, moved, "commit", "-m", "move")
	testutil.RunGit(t, moved, "push", "origin", "HEAD:main")

	const want = "upstream no longer has skills"
	for _, args := range [][]string{{"update", "--all"}, {"update", "--all", "--force"}} {
		testutil.RunGit(t, other, "commit", "--allow-empty", "-m", "next")
		testutil.RunGit(t, other, "push", "origin", "HEAD:main")
		r := sb.RunCLI(args...)
		r.AssertFailure(t)
		r.AssertAnyOutputContains(t, "_moved: update refused: "+want)
		r.AssertAnyOutputContains(t, "--track --force")
		r.AssertAnyOutputContains(t, "1 tracked repo refused")
		if got, upstream := testutil.RunGit(t, filepath.Join(sb.SourcePath, "_other"), "rev-parse", "HEAD"), testutil.RunGit(t, other, "rev-parse", "HEAD"); got != upstream {
			t.Errorf("%v: the other repo was not updated", args)
		}
		if !sb.FileExists(filepath.Join(sb.SourcePath, "_moved", "skills", "moved", "SKILL.md")) {
			t.Fatalf("%v: the installed skill is gone", args)
		}
	}

	r := sb.RunCLI("update", "--all", "--json")
	r.AssertFailure(t)
	var out struct {
		Items []struct{ Name, Status, Error string }
	}
	if err := json.Unmarshal([]byte(r.Stdout), &out); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, r.Stdout)
	}
	found := false
	for _, item := range out.Items {
		found = found || item.Name == "_moved" && item.Status == "failed" && strings.Contains(item.Error, want)
	}
	if !found {
		t.Errorf("--json does not report the folder: %s", r.Stdout)
	}

	// The command that the message suggests replaces the installed version.
	remote := strings.TrimSpace(testutil.RunGit(t, moved, "remote", "get-url", "origin"))
	sb.RunCLI("install", "file://"+strings.TrimPrefix(remote, "file://")+"//packs", "--track", "--force", "--name", "moved").AssertSuccess(t)
	if !sb.FileExists(filepath.Join(sb.SourcePath, "_moved", "packs", "moved", "SKILL.md")) {
		t.Error("the new folder was not installed")
	}
}
