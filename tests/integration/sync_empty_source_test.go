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
				diff.AssertOutputContains(t, "sync --force "+scope)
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

// Agents and extras follow the same rule as skills, for a folder inside the
// source and for the whole source.
func TestSync_EmptySourceFolder_KeepsAgentsAndExtras(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		for _, scope := range []string{"-g", "-p"} {
			for _, kind := range []string{"agents", "extras"} {
				if kind == "extras" && mode == "copy" {
					continue // copy mode never prunes an extra
				}
				t.Run(kind+" "+mode+" "+scope, func(t *testing.T) {
					sb := testutil.NewSandbox(t)
					defer sb.Cleanup()
					dir := sb.Root
					target := filepath.Join(sb.Root, "target")
					agents, rules := filepath.Join(filepath.Dir(sb.SourcePath), "agents"), filepath.Join(sb.Root, "rules")
					rulesSource := rules
					if scope == "-p" {
						dir = sb.SetupProjectDir()
						agents, rules, rulesSource = filepath.Join(dir, ".skillshare", "agents"), filepath.Join(dir, "rules"), "rules"
						target = filepath.Join(dir, "target")
					}
					skills := filepath.Join(target, "skills")
					if err := os.MkdirAll(skills, 0755); err != nil {
						t.Fatal(err)
					}
					resources := "      path: " + skills + "\n"
					if kind == "agents" {
						resources += "    agents:\n      path: " + filepath.Join(target, "agents") + "\n      mode: " + mode + "\n"
					} else {
						resources += "extras:\n  - name: rules\n    source: " + rulesSource + "\n    targets:\n      - path: target/extras\n"
						if scope == "-g" {
							resources = strings.Replace(resources, "target/extras", filepath.Join(target, "extras"), 1)
						}
					}
					if scope == "-p" {
						sb.WriteProjectConfig(dir, "targets:\n  - name: claude\n    skills:\n"+resources)
					} else {
						sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    skills:\n" + resources)
					}
					source, top, nested := agents, "top.md", "NAS__one.md"
					if kind == "extras" {
						source, nested = rules, filepath.Join("NAS", "one.md")
					}
					for _, rel := range []string{"top.md", "NAS/one.md"} {
						sb.WriteFile(filepath.Join(source, rel), "---\nname: "+filepath.Base(rel)+"\ndescription: demo\n---\n")
					}
					run := func(args ...string) *testutil.Result {
						t.Helper()
						res := sb.RunCLIInDir(dir, append(args, scope)...)
						res.AssertSuccess(t)
						return res
					}
					has := func(name string) bool {
						_, err := os.Lstat(filepath.Join(target, kind, name))
						return err == nil
					}
					run("sync", kind)
					if !has(top) || !has(nested) {
						t.Fatal("setup: not synced")
					}

					mount, gone := filepath.Join(source, "NAS"), filepath.Join(sb.Root, "unmounted")
					if err := os.Rename(mount, gone); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(mount, 0755); err != nil {
						t.Fatal(err)
					}
					warning := " from " + mount + ", which is empty"
					run("sync", kind, "--dry-run").AssertAnyOutputContains(t, warning)
					run("sync", kind).AssertAnyOutputContains(t, warning)
					run("sync", kind, "--json").AssertOutputContains(t, warning)
					if !has(nested) {
						t.Fatal("not kept")
					}
					if kind == "agents" {
						run("diff", "--json").AssertOutputContains(t, `"synced": true`)
						diff := run("diff", "--no-tui")
						diff.AssertOutputNotContains(t, "NAS__one.md")
						diff.AssertOutputNotContains(t, "to sync")
						diff.AssertOutputContains(t, "Empty source folder  kept 1 agent"+warning)
						diff.AssertOutputContains(t, "sync agents --force "+scope)
					}

					if kind == "agents" && mode == "merge" {
						added := filepath.Join(source, "new.md")
						sb.WriteFile(added, "---\nname: new\ndescription: demo\n---\n")
						run("doctor").AssertAnyOutputContains(t, "drift (1/2 agents linked); kept 1 agent"+warning)
						if err := os.Remove(added); err != nil {
							t.Fatal(err)
						}
					}

					// The drive is back: the entries are still managed.
					if err := os.Remove(mount); err != nil {
						t.Fatal(err)
					}
					if err := os.Rename(gone, mount); err != nil {
						t.Fatal(err)
					}
					run("diff", "--no-tui").AssertOutputNotContains(t, "NAS__one.md")
					run("sync", kind).AssertOutputNotContains(t, "which is empty")

					// Deleted on purpose, folder included.
					if err := os.RemoveAll(mount); err != nil {
						t.Fatal(err)
					}
					run("sync", kind)
					if has(nested) || !has(top) {
						t.Errorf("after deleting the folder: nested=%v top=%v", has(nested), has(top))
					}

					// The whole source is empty: only --force removes.
					entries, err := os.ReadDir(source)
					if err != nil {
						t.Fatal(err)
					}
					for _, entry := range entries {
						if err := os.RemoveAll(filepath.Join(source, entry.Name())); err != nil {
							t.Fatal(err)
						}
					}
					kept := run("sync", kind)
					kept.AssertAnyOutputContains(t, " from "+source+", which is empty")
					kept.AssertOutputNotContains(t, "only removing ones synced before")
					if mode == "merge" {
						doctor := run("doctor")
						doctor.AssertAnyOutputContains(t, " from "+source+", which is empty")
						doctor.AssertOutputNotContains(t, "broken symlink")
						doctor.AssertOutputNotContains(t, "1 broken")
					}
					if !has(top) {
						t.Fatal("whole source empty: not kept")
					}
					// The command that the warning names.
					kept.AssertAnyOutputContains(t, "sync "+kind+" with --force to remove them")
					run("sync", kind, "--force")
					if has(top) {
						t.Error("--force left it")
					}
				})
			}
		}
	}
}

// Agents removed on purpose leave the targets with a plain sync.
func TestSync_EmptySourceFolder_AfterUninstallingAgents(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	dir := sb.SetupProjectDir()
	sb.WriteProjectConfig(dir, "targets:\n  - claude\n")
	for _, rel := range []string{"top.md", "team/one.md"} {
		sb.WriteFile(filepath.Join(dir, ".skillshare", "agents", rel), "---\nname: "+filepath.Base(rel)+"\ndescription: demo\n---\n")
	}
	for _, args := range [][]string{{"sync", "agents"}, {"uninstall", "agents", "team/one", "--force"}, {"sync", "agents"}} {
		sb.RunCLIInDir(dir, append(args, "-p")...).AssertSuccess(t)
	}
	target := filepath.Join(dir, ".claude", "agents")
	if _, err := os.Lstat(filepath.Join(target, "team__one.md")); !os.IsNotExist(err) {
		t.Errorf("the agent of a group is still there: %v", err)
	}
	for _, args := range [][]string{{"uninstall", "agents", "--all", "--force"}, {"sync", "agents"}} {
		sb.RunCLIInDir(dir, append(args, "-p")...).AssertSuccess(t)
	}
	if _, err := os.Lstat(filepath.Join(target, "top.md")); !os.IsNotExist(err) {
		t.Errorf("the last agent is still there: %v", err)
	}
}

// Deleting the last memory note leaves an empty folder that a plain sync keeps
// links for, so the output names the command that removes them.
func TestSync_EmptySourceFolder_AfterDeletingTheLastMemoryNote(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} { // copies of extras are never pruned
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			memory, target := filepath.Join(sb.Root, "notes"), filepath.Join(sb.Root, "target")
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: memory\n    source: " + memory + "\n    targets:\n      - path: " + target + "\n        mode: " + mode + "\n")
			project := filepath.Join(sb.Root, "project")
			sb.WriteFile(filepath.Join(project, ".skillshare", "config.yaml"), "targets: []\n")
			for _, note := range []string{"a.md", "b.md"} {
				sb.WriteFile(filepath.Join(memory, note), "# "+note+"\n")
			}
			sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
			remove := func(note, dir string) *testutil.Result {
				var shown struct {
					Version string `json:"version"`
				}
				show := sb.RunCLI("extras", "memory", "show", note, "--json", "-g")
				if err := json.Unmarshal([]byte(show.Stdout), &shown); err != nil {
					t.Fatalf("%v: %s", err, show.Stdout)
				}
				res := sb.RunCLIInDir(dir, "extras", "memory", "delete", note, "--version", shown.Version, "-g")
				res.AssertSuccess(t)
				return res
			}
			remove("a.md", project).AssertOutputNotContains(t, "--force")
			last := remove("b.md", project)
			if mode == "copy" {
				last.AssertOutputNotContains(t, "--force")
				return
			}
			// Without -g the command would sync the project it was run in.
			last.AssertAnyOutputContains(t, "skillshare sync extras --force -g")
			sb.RunCLIInDir(project, "sync", "extras", "--force", "-g").AssertSuccess(t)
			if _, err := os.Lstat(filepath.Join(target, "b.md")); !os.IsNotExist(err) {
				t.Errorf("still in the target: %v", err)
			}
		})
	}
}
