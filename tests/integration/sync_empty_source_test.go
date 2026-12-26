//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// The mount point of a drive that is not connected stays behind as an empty
// folder: every command keeps the skills it held and names the folder.
func TestSync_EmptySourceFolder_KeepsItsSkills(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		for _, scope := range []string{"-g", "-p"} {
			t.Run(mode+" "+scope, func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				dir, source := sb.Root, sb.SourcePath
				target := filepath.Join(sb.Root, "target")
				targets := "targets:\n  - name: claude\n    skills:\n      path: " + target + "\n      mode: " + mode + "\n"
				if scope == "-p" {
					dir = sb.SetupProjectDir()
					source = filepath.Join(dir, ".skillshare", "skills")
					sb.WriteProjectConfig(dir, targets)
				} else {
					sb.WriteConfig("source: " + source + "\ntargets:\n  claude:\n    skills:\n      path: " + target + "\n      mode: " + mode + "\n")
				}
				mount := filepath.Join(source, "NAS")
				for _, rel := range []string{"top", "NAS/one"} {
					sb.WriteFile(filepath.Join(source, rel, "SKILL.md"), "---\nname: "+filepath.Base(rel)+"\ndescription: demo\n---\n")
				}
				run := func(args ...string) *testutil.Result {
					t.Helper()
					res := sb.RunCLIInDir(dir, append(args, scope)...)
					res.AssertSuccess(t)
					return res
				}
				run("sync")
				if err := os.RemoveAll(filepath.Join(mount, "one")); err != nil {
					t.Fatal(err)
				}

				warning := mount + ", which is empty"
				for _, args := range [][]string{{"diff", "--no-tui"}, {"sync", "--dry-run"}, {"sync"}} {
					run(args...).AssertAnyOutputContains(t, warning)
				}
				diff := run("diff", "--no-tui")
				diff.AssertOutputNotContains(t, "to sync")
				diff.AssertOutputContains(t, "Empty source folder  kept 1 skill from "+warning)
				run("diff", "--json").AssertOutputContains(t, `"synced": true`)
				var out struct {
					Details []struct {
						Warnings []string `json:"warnings"`
						Pruned   int      `json:"pruned"`
					} `json:"details"`
				}
				res := run("sync", "--json")
				if err := json.Unmarshal([]byte(res.Stdout), &out); err != nil {
					t.Fatalf("%v: %s", err, res.Stdout)
				}
				if len(out.Details) != 1 || out.Details[0].Pruned != 0 || !strings.Contains(strings.Join(out.Details[0].Warnings, ""), warning) {
					t.Errorf("sync --json: %+v", out.Details)
				}
				if mode == "merge" {
					doctor := run("doctor")
					doctor.AssertAnyOutputContains(t, warning)
					doctor.AssertOutputNotContains(t, "broken symlink(s)")
				}
				entry := filepath.Join(target, "NAS__one")
				if _, err := os.Lstat(entry); err != nil {
					t.Fatalf("not kept: %v", err)
				}

				// What the warning says to do when the skills were deleted on purpose.
				if err := os.Remove(mount); err != nil {
					t.Fatal(err)
				}
				run("sync").AssertOutputNotContains(t, "which is empty")
				if _, err := os.Lstat(entry); !os.IsNotExist(err) {
					t.Errorf("still there after its folder was deleted: %v", err)
				}
			})
		}
	}
}

// What was removed on purpose leaves the targets with the command that the
// output names, also when the removal leaves an empty folder behind.
func TestSync_EmptySourceFolder_AfterRemovalOnPurpose(t *testing.T) {
	for _, tt := range []struct{ name, remove, next string }{
		{"last skill of a linked folder", "uninstall _dev/one --force", "sync --force"},
		{"only link of the source", "unlink _dev", "sync"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			target, checkout := filepath.Join(sb.Root, "target"), filepath.Join(sb.Root, "checkout")
			sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets:\n  claude:\n    skills:\n      path: " + target + "\n")
			sb.WriteFile(filepath.Join(checkout, "one", "SKILL.md"), "---\nname: one\ndescription: demo\n---\n")
			if err := os.Symlink(checkout, filepath.Join(sb.SourcePath, "_dev")); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			sb.RunCLI("sync").AssertSuccess(t)
			entry := filepath.Join(target, "_dev__one")
			if _, err := os.Lstat(entry); err != nil {
				t.Fatal(err)
			}

			removed := sb.RunCLI(strings.Fields(tt.remove)...)
			removed.AssertSuccess(t)
			removed.AssertAnyOutputContains(t, "skillshare "+tt.next+" ")
			// Deleting the folder would break the link into the checkout.
			sb.RunCLI("sync", "--dry-run").AssertOutputNotContains(t, "delete that folder")
			sb.RunCLI(strings.Fields(tt.next)...).AssertSuccess(t)
			if _, err := os.Lstat(entry); !os.IsNotExist(err) {
				t.Errorf("still in the target: %v", err)
			}
		})
	}
}
