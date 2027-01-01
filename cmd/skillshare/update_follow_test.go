package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestUpdateFollowedCheckoutResolution(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "skills")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	cfg := &config.Config{Source: source, FollowSourceLinks: true}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	checkout := t.TempDir()
	if err := os.Symlink(checkout, filepath.Join(source, "_dev-skills")); err != nil {
		t.Fatal(err)
	}
	setupUpdatableSkill(t, source, "_dev-skills/child")
	testutil.RunGit(t, checkout, "init")
	testutil.RunGit(t, checkout, "add", ".")
	testutil.RunGit(t, checkout, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "seed")
	for _, name := range []string{"_dev-skills", "_dev-*", "_dev-skills/child"} {
		t.Run(name, func(t *testing.T) {
			output := captureStdoutStderr(t, func() {
				if err := cmdUpdate([]string{"-g", "--dry-run", name}); err != nil {
					t.Errorf("explicit update failed: %v", err)
				}
			})
			if strings.Contains(output, "not found") || !strings.Contains(output, "Dry run") {
				t.Fatalf("explicit update did not resolve %s: %s", name, output)
			}
		})
	}
	output := captureStdoutStderr(t, func() {
		if err := cmdUpdate([]string{"-g", "--all", "--dry-run"}); err != nil {
			t.Errorf("update --all: %v", err)
		}
	})
	if !strings.Contains(output, "_dev-skills: followed source link, not updated by --all") || strings.Contains(output, "would run git pull") {
		t.Fatalf("--all did not skip followed checkout: %s", output)
	}
}

func TestUpdateAllSkipsFollowedCheckoutWithMetadata(t *testing.T) {
	for _, gitFile := range []bool{false, true} {
		for _, project := range []bool{false, true} {
			for _, force := range []bool{false, true} {
				t.Run(fmt.Sprintf("gitFile=%t/project=%t/force=%t", gitFile, project, force), func(t *testing.T) {
					root := t.TempDir()
					testutil.SetIsolatedXDG(t, root)
					t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
					source := filepath.Join(root, "skills")
					cfg := &config.Config{Source: source, FollowSourceLinks: true}
					if err := cfg.Save(); err != nil {
						t.Fatal(err)
					}
					if project {
						projectCfg := &config.ProjectConfig{Sources: config.ProjectSources{Skills: source}, FollowSourceLinks: true}
						if err := projectCfg.Save(root); err != nil {
							t.Fatal(err)
						}
					}
					if err := os.MkdirAll(source, 0755); err != nil {
						t.Fatal(err)
					}
					remote := testutil.SetupBareRemoteRepo(t, root)
					testutil.SeedRemoteBranch(t, root, remote, "main", map[string]string{"SKILL.md": "# Safe skill\n", "notes.txt": "original\n"})
					checkout := filepath.Join(root, "checkout")
					testutil.RunGit(t, "", "clone", remote, checkout)
					if gitFile {
						primary := checkout
						checkout = filepath.Join(root, "worktree")
						testutil.RunGit(t, primary, "worktree", "add", "-b", "followed", checkout)
						testutil.RunGit(t, checkout, "branch", "--set-upstream-to=origin/main")
					}
					before := testutil.RunGit(t, checkout, "rev-parse", "HEAD")
					seed := filepath.Join(root, "seed-main")
					if err := os.WriteFile(filepath.Join(seed, "SKILL.md"), []byte("# Updated skill\n"), 0644); err != nil {
						t.Fatal(err)
					}
					testutil.RunGit(t, seed, "add", ".")
					testutil.RunGit(t, seed, "commit", "-m", "advance remote")
					testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
					if err := os.WriteFile(filepath.Join(checkout, "notes.txt"), []byte("local edit\n"), 0644); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(checkout, filepath.Join(source, "_dev-skills")); err != nil {
						t.Fatal(err)
					}
					store := install.LoadMetadataOrNew(source)
					store.Set("_dev-skills", &install.MetadataEntry{Source: "file://" + remote, Tracked: true})
					if err := store.Save(source); err != nil {
						t.Fatal(err)
					}
					args := []string{"--all"}
					if force {
						args = append(args, "--force")
					}
					output := captureStdoutStderr(t, func() {
						var err error
						if project {
							_, err = cmdUpdateProject(args, root)
						} else {
							err = cmdUpdate(append([]string{"-g"}, args...))
						}
						if err != nil {
							t.Errorf("update --all: %v", err)
						}
					})
					if !strings.Contains(output, "_dev-skills: followed source link, not updated by --all") {
						t.Fatalf("skip warning missing: %s", output)
					}
					if got := testutil.RunGit(t, checkout, "rev-parse", "HEAD"); got != before {
						t.Fatalf("HEAD changed: %s", got)
					}
					if got := testutil.RunGit(t, checkout, "rev-parse", "origin/main"); got != before {
						t.Fatalf("checkout fetched: %s", got)
					}
					if data, err := os.ReadFile(filepath.Join(checkout, "notes.txt")); err != nil || string(data) != "local edit\n" {
						t.Fatalf("dirty file changed: %q %v", data, err)
					}
				})
			}
		}
	}
}

// A followed checkout linked under a name without the "_" prefix must be
// skipped too: its root SKILL.md plus a metadata source would otherwise make
// --all treat it as a regular skill and pull the user's own checkout.
func TestUpdateAllSkipsFollowedCheckoutWithoutPrefix(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(fmt.Sprintf("project=%t", project), func(t *testing.T) {
			root := t.TempDir()
			testutil.SetIsolatedXDG(t, root)
			t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
			source := filepath.Join(root, "skills")
			cfg := &config.Config{Source: source, FollowSourceLinks: true}
			if err := cfg.Save(); err != nil {
				t.Fatal(err)
			}
			if project {
				projectCfg := &config.ProjectConfig{Sources: config.ProjectSources{Skills: source}, FollowSourceLinks: true}
				if err := projectCfg.Save(root); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.MkdirAll(source, 0755); err != nil {
				t.Fatal(err)
			}
			remote := testutil.SetupBareRemoteRepo(t, root)
			testutil.SeedRemoteBranch(t, root, remote, "main", map[string]string{"SKILL.md": "# Safe skill\n"})
			checkout := filepath.Join(root, "checkout")
			testutil.RunGit(t, "", "clone", remote, checkout)
			before := testutil.RunGit(t, checkout, "rev-parse", "HEAD")
			seed := filepath.Join(root, "seed-main")
			if err := os.WriteFile(filepath.Join(seed, "SKILL.md"), []byte("# Updated skill\n"), 0644); err != nil {
				t.Fatal(err)
			}
			testutil.RunGit(t, seed, "add", ".")
			testutil.RunGit(t, seed, "commit", "-m", "advance remote")
			testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
			if err := os.Symlink(checkout, filepath.Join(source, "dev-skills")); err != nil {
				t.Fatal(err)
			}
			store := install.LoadMetadataOrNew(source)
			store.Set("dev-skills", &install.MetadataEntry{Source: "file://" + remote})
			if err := store.Save(source); err != nil {
				t.Fatal(err)
			}
			output := captureStdoutStderr(t, func() {
				var err error
				if project {
					_, err = cmdUpdateProject([]string{"--all", "--force"}, root)
				} else {
					err = cmdUpdate([]string{"-g", "--all", "--force"})
				}
				if err != nil {
					t.Errorf("update --all: %v", err)
				}
			})
			if !strings.Contains(output, "dev-skills: followed source link, not updated by --all") {
				t.Fatalf("skip warning missing: %s", output)
			}
			if got := testutil.RunGit(t, checkout, "rev-parse", "HEAD"); got != before {
				t.Fatalf("HEAD changed: %s", got)
			}
		})
	}
}

func TestUpdateFollowedCheckoutWithoutPrefix(t *testing.T) {
	for _, project := range []bool{false, true} {
		for _, withMeta := range []bool{false, true} {
			t.Run(fmt.Sprintf("project=%t/withMeta=%t", project, withMeta), func(t *testing.T) {
				root := t.TempDir()
				testutil.SetIsolatedXDG(t, root)
				t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
				source := filepath.Join(root, "skills")
				cfg := &config.Config{Source: source, FollowSourceLinks: true}
				if err := cfg.Save(); err != nil {
					t.Fatal(err)
				}
				if project {
					projectCfg := &config.ProjectConfig{Sources: config.ProjectSources{Skills: source}, FollowSourceLinks: true}
					if err := projectCfg.Save(root); err != nil {
						t.Fatal(err)
					}
				}
				if err := os.MkdirAll(source, 0755); err != nil {
					t.Fatal(err)
				}

				remote := testutil.SetupBareRemoteRepo(t, root)
				seedFiles := map[string]string{"foo/SKILL.md": "---\nname: foo\n---\n# Initial\n"}
				if withMeta {
					seedFiles["SKILL.md"] = "---\nname: devskills\n---\n# Initial root\n"
				}
				testutil.SeedRemoteBranch(t, root, remote, "main", seedFiles)
				checkout := filepath.Join(root, "checkout")
				testutil.RunGit(t, "", "clone", remote, checkout)
				before := testutil.RunGit(t, checkout, "rev-parse", "HEAD")

				seed := filepath.Join(root, "seed-main")
				if err := os.WriteFile(filepath.Join(seed, "foo", "SKILL.md"), []byte("---\nname: foo\n---\n# Updated\n"), 0644); err != nil {
					t.Fatal(err)
				}
				testutil.RunGit(t, seed, "add", ".")
				testutil.RunGit(t, seed, "commit", "-m", "advance remote")
				testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
				afterRemote := testutil.RunGit(t, seed, "rev-parse", "HEAD")

				link := filepath.Join(source, "devskills")
				if err := os.Symlink(checkout, link); err != nil {
					t.Fatal(err)
				}
				if withMeta {
					store := install.LoadMetadataOrNew(source)
					store.Set("devskills", &install.MetadataEntry{Source: "file://" + remote})
					if err := store.Save(source); err != nil {
						t.Fatal(err)
					}
				}

				runUpdate := func(args ...string) (string, error) {
					var err error
					out := captureStdoutStderr(t, func() {
						if project {
							_, err = cmdUpdateProject(args, root)
						} else {
							err = cmdUpdate(append([]string{"-g"}, args...))
						}
					})
					return out, err
				}

				// --all must still skip the followed checkout and point to explicit update.
				out, err := runUpdate("--all")
				if err != nil {
					t.Fatalf("update --all: %v\n%s", err, out)
				}
				if !strings.Contains(out, "devskills: followed source link, not updated by --all") {
					t.Fatalf("skip warning missing: %s", out)
				}
				if got := testutil.RunGit(t, checkout, "rev-parse", "HEAD"); got != before {
					t.Fatalf("HEAD changed during --all: %s", got)
				}

				// Dirty checkout is refused without --force and local edit is kept.
				dirtyFile := filepath.Join(checkout, "foo", "SKILL.md")
				if err := os.WriteFile(dirtyFile, []byte("---\nname: foo\n---\n# Local edit\n"), 0644); err != nil {
					t.Fatal(err)
				}
				if out, err := runUpdate("devskills"); err == nil {
					t.Fatalf("dirty update unexpectedly succeeded:\n%s", out)
				}
				if data, err := os.ReadFile(dirtyFile); err != nil || !strings.Contains(string(data), "# Local edit") {
					t.Fatalf("local edit lost: %q, %v", data, err)
				}
				testutil.RunGit(t, checkout, "checkout", "--", "foo/SKILL.md")

				// Explicit update (even with trailing slash) pulls the followed checkout.
				out, err = runUpdate("devskills/")
				if err != nil {
					t.Fatalf("explicit update failed: %v\n%s", err, out)
				}
				if got := testutil.RunGit(t, checkout, "rev-parse", "HEAD"); got != afterRemote {
					t.Fatalf("HEAD = %s, want %s\n%s", got, afterRemote, out)
				}
				if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
					t.Fatalf("source link was replaced: %v", err)
				}
			})
		}
	}
}

func TestUpdateFollowedCheckoutWithoutPrefix_GlobChildAndGuards(t *testing.T) {
	root := t.TempDir()
	testutil.SetIsolatedXDG(t, root)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	source := filepath.Join(root, "skills")
	cfg := &config.Config{Source: source, FollowSourceLinks: true}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}

	// Linked git worktree (.git is a file) without "_" prefix.
	primary := filepath.Join(root, "primary")
	if err := os.MkdirAll(primary, 0755); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, primary, "init")
	if err := os.WriteFile(filepath.Join(primary, "README.md"), []byte("hi\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, primary, "add", ".")
	testutil.RunGit(t, primary, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "seed")
	worktree := filepath.Join(root, "wt-dev")
	testutil.RunGit(t, primary, "worktree", "add", "-b", "wt", worktree)

	if err := os.Symlink(worktree, filepath.Join(source, "devskills")); err != nil {
		t.Fatal(err)
	}
	setupUpdatableSkill(t, source, "devskills/child")
	testutil.RunGit(t, worktree, "add", ".")
	testutil.RunGit(t, worktree, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "add child")

	// Plain non-symlink git directory without "_" must remain a group, not a repo.
	plainRepo := filepath.Join(source, "plainrepo")
	if err := os.MkdirAll(filepath.Join(plainRepo, ".git"), 0755); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"devskills", "dev*", "devskills/child"} {
		t.Run(name, func(t *testing.T) {
			out := captureStdoutStderr(t, func() {
				if err := cmdUpdate([]string{"-g", "--dry-run", name}); err != nil {
					t.Errorf("explicit update failed: %v", err)
				}
			})
			if strings.Contains(out, "not found") || !strings.Contains(out, "Dry run") {
				t.Fatalf("explicit update did not resolve %s: %s", name, out)
			}
		})
	}

	// Plain non-symlink git dir is still treated as a group (no updatable skills in group).
	var plainErr error
	plainOut := captureStdoutStderr(t, func() {
		plainErr = cmdUpdate([]string{"-g", "--dry-run", "plainrepo"})
	})
	if plainErr == nil || !strings.Contains(plainOut, "no updatable skills in group") {
		t.Fatalf("plain non-symlink git dir should stay a group: err=%v out=%s", plainErr, plainOut)
	}

	// With follow_source_links disabled, unprefixed linked checkout is not followed.
	cfg.FollowSourceLinks = false
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	var disabledErr error
	disabledOut := captureStdoutStderr(t, func() {
		disabledErr = cmdUpdate([]string{"-g", "--dry-run", "devskills"})
	})
	if disabledErr == nil {
		t.Fatalf("update unexpectedly succeeded with follow_source_links disabled:\n%s", disabledOut)
	}
}
