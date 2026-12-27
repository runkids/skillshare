//go:build !online

package integration

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// A followed link is the user's own checkout, so update --all must leave it
// alone even with --force, which would otherwise reset their local changes.
func TestUpdateAll_FollowSourceLinks_SkipsFollowedCheckout(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	checkout := filepath.Join(sb.Root, "code", "dev-skills")
	sb.WriteFile(filepath.Join(checkout, "foo", "SKILL.md"), "---\nname: foo\n---\n# foo")
	testutil.RunGit(t, checkout, "init", "-q")
	testutil.ConfigureGitUser(t, checkout)
	testutil.RunGit(t, checkout, "add", "-A")
	testutil.RunGit(t, checkout, "commit", "-qm", "init")
	edited := filepath.Join(checkout, "foo", "SKILL.md")
	sb.WriteFile(edited, "---\nname: foo\n---\n# foo, local edit")
	sb.CreateSymlink(checkout, filepath.Join(sb.SourcePath, "_dev-skills"))
	sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")

	result := sb.RunCLI("update", "--all", "--force", "--skip-audit")
	result.AssertSuccess(t)
	result.AssertAnyOutputContains(t, "_dev-skills: followed source link, not updated by --all")

	data, err := os.ReadFile(edited)
	if err != nil || string(data) != "---\nname: foo\n---\n# foo, local edit" {
		t.Fatalf("local edit was lost: %q, %v", data, err)
	}
}

// Issue #1990: a Git checkout linked under a name without a leading "_" must
// still be accepted by explicit `update <name>` and listed by `check`.
func TestUpdateAndCheck_FollowSourceLinks_UnprefixedCheckout(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(fmt.Sprintf("project=%t", project), func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()

			var projectRoot string
			if project {
				projectRoot = sb.SetupProjectDir("claude")
			} else {
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			}

			remote := testutil.SetupBareRemoteRepo(t, sb.Root)
			testutil.SeedRemoteBranch(t, sb.Root, remote, "main", map[string]string{
				"foo/SKILL.md": "---\nname: foo\n---\n# Initial\n",
			})
			checkout := filepath.Join(sb.Root, "code", "dev-skills")
			testutil.RunGit(t, "", "clone", remote, checkout)
			before := testutil.RunGit(t, checkout, "rev-parse", "HEAD")

			// Advance upstream remote by one commit.
			seed := filepath.Join(sb.Root, "seed-main")
			sb.WriteFile(filepath.Join(seed, "foo", "SKILL.md"), "---\nname: foo\n---\n# Updated\n")
			testutil.RunGit(t, seed, "add", "-A")
			testutil.RunGit(t, seed, "commit", "-qm", "advance remote")
			testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
			afterRemote := testutil.RunGit(t, seed, "rev-parse", "HEAD")

			runCLI := func(args ...string) *testutil.Result {
				if project {
					return sb.RunCLIInDir(projectRoot, append(args, "-p")...)
				}
				return sb.RunCLI(args...)
			}

			// 1. Link under a custom name without "_" and enable following.
			runCLI("link", checkout, "--name", "devskills", "--enable").AssertSuccess(t)

			// 2. update --all skips the checkout and suggests `skillshare update devskills`.
			allRes := runCLI("update", "--all")
			allRes.AssertSuccess(t)
			allRes.AssertAnyOutputContains(t, "devskills: followed source link, not updated by --all")
			allRes.AssertAnyOutputContains(t, "skillshare update devskills")
			if got := testutil.RunGit(t, checkout, "rev-parse", "HEAD"); got != before {
				t.Fatalf("update --all moved HEAD to %s, want %s", got, before)
			}

			// 3. check (both all and filtered) lists devskills as behind by 1.
			type checkPayload struct {
				TrackedRepos []struct {
					Name   string `json:"name"`
					Status string `json:"status"`
					Behind int    `json:"behind"`
				} `json:"tracked_repos"`
			}
			for _, args := range [][]string{{"check", "--json"}, {"check", "devskills", "--json"}} {
				chk := runCLI(args...)
				chk.AssertSuccess(t)
				var payload checkPayload
				if err := json.Unmarshal([]byte(chk.Stdout), &payload); err != nil {
					t.Fatalf("%v invalid JSON: %v\n%s", args, err, chk.Stdout)
				}
				if len(payload.TrackedRepos) != 1 || payload.TrackedRepos[0].Name != "devskills" || payload.TrackedRepos[0].Status != "behind" || payload.TrackedRepos[0].Behind != 1 {
					t.Fatalf("%v got %+v, want devskills behind by 1", args, payload.TrackedRepos)
				}
			}

			// A second checkout with the default prefix must not shadow the exact name.
			other := filepath.Join(sb.Root, "other", "devskills")
			testutil.RunGit(t, "", "clone", remote, other)
			testutil.RunGit(t, other, "reset", "--hard", before)
			runCLI("link", other).AssertSuccess(t)
			runCLI("check", "devskills", "--json").AssertSuccess(t)

			// 4. Running the suggested command pulls the checkout.
			upd := runCLI("update", "devskills")
			upd.AssertSuccess(t)
			if got := testutil.RunGit(t, other, "rev-parse", "HEAD"); got != before {
				t.Fatalf("update devskills moved _devskills to %s, want %s", got, before)
			}
			if got := testutil.RunGit(t, checkout, "rev-parse", "HEAD"); got != afterRemote {
				t.Fatalf("update devskills HEAD = %s, want %s\n%s", got, afterRemote, upd.Output())
			}
			if got := sb.ReadFile(filepath.Join(checkout, "foo", "SKILL.md")); !strings.Contains(got, "# Updated") {
				t.Fatalf("checkout file not updated: %q", got)
			}

			// 5. check now reports devskills up to date.
			chkAfter := runCLI("check", "devskills", "--json")
			chkAfter.AssertSuccess(t)
			var afterPayload checkPayload
			if err := json.Unmarshal([]byte(chkAfter.Stdout), &afterPayload); err != nil {
				t.Fatalf("check after update invalid JSON: %v\n%s", err, chkAfter.Stdout)
			}
			if len(afterPayload.TrackedRepos) != 1 || afterPayload.TrackedRepos[0].Name != "devskills" || afterPayload.TrackedRepos[0].Status != "up_to_date" {
				t.Fatalf("check after update got %+v, want up_to_date", afterPayload.TrackedRepos)
			}
		})
	}
}
