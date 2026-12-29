package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"skillshare/internal/check/checktest"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestURLBranchKey_RoundTrip(t *testing.T) {
	tests := []struct {
		url    string
		branch string
	}{
		{"https://github.com/owner/repo", "develop"},
		{"https://github.com/owner/repo", ""},
		{"git@github.com:org/repo.git", ""},
		{"git@github.com:org/repo.git", "feature"},
		{"https://gitlab.com/group/subgroup/project.git", "main"},
		{"file:///tmp/repo.git", "dev"},
	}

	for _, tt := range tests {
		key := urlBranchKey(tt.url, tt.branch)
		gotURL, gotBranch := splitURLBranch(key)
		if gotURL != tt.url {
			t.Errorf("urlBranchKey(%q, %q) → splitURLBranch: URL = %q, want %q", tt.url, tt.branch, gotURL, tt.url)
		}
		if gotBranch != tt.branch {
			t.Errorf("urlBranchKey(%q, %q) → splitURLBranch: Branch = %q, want %q", tt.url, tt.branch, gotBranch, tt.branch)
		}
	}
}

func TestSplitURLBranch_SSHURLWithoutBranch(t *testing.T) {
	// Regression: "@" in SSH URLs must not be confused with the separator.
	url, branch := splitURLBranch("git@github.com:org/repo.git")
	if url != "git@github.com:org/repo.git" {
		t.Errorf("URL = %q, want full SSH URL", url)
	}
	if branch != "" {
		t.Errorf("Branch = %q, want empty", branch)
	}
}

func TestCheckFollowedCheckoutResolution(t *testing.T) {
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
			if err := os.Symlink(checkout, filepath.Join(source, "_dev-skills")); err != nil {
				t.Fatal(err)
			}
			for _, names := range [][]string{nil, {"_dev-skills"}} {
				output := captureStdoutStderr(t, func() {
					var err error
					if project {
						err = cmdCheckProject(root, &checkOptions{names: names, json: true})
					} else {
						err = cmdCheck(append([]string{"-g", "--json"}, names...))
					}
					if err != nil {
						t.Errorf("check: %v", err)
					}
				})
				var result checkOutput
				if err := json.Unmarshal([]byte(output), &result); err != nil {
					t.Fatalf("invalid check output: %v: %s", err, output)
				}
				if len(result.TrackedRepos) != 1 || result.TrackedRepos[0].Name != "_dev-skills" || result.TrackedRepos[0].Status != "up_to_date" {
					t.Fatalf("check %v did not resolve followed checkout: %s", names, output)
				}
			}
		})
	}
}

func TestCheckFollowedCheckoutWithoutPrefix(t *testing.T) {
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
				seedFiles := map[string]string{"foo/SKILL.md": "# Safe skill\n"}
				if withMeta {
					seedFiles["SKILL.md"] = "# Root skill\n"
				}
				testutil.SeedRemoteBranch(t, root, remote, "main", seedFiles)
				checkout := filepath.Join(root, "checkout")
				testutil.RunGit(t, "", "clone", remote, checkout)

				// Advance remote by one commit so check reports behind=1.
				seed := filepath.Join(root, "seed-main")
				if err := os.WriteFile(filepath.Join(seed, "foo", "SKILL.md"), []byte("# Updated skill\n"), 0644); err != nil {
					t.Fatal(err)
				}
				testutil.RunGit(t, seed, "add", ".")
				testutil.RunGit(t, seed, "commit", "-m", "advance remote")
				testutil.RunGit(t, seed, "push", "origin", "HEAD:main")

				if err := os.Symlink(checkout, filepath.Join(source, "devskills")); err != nil {
					t.Fatal(err)
				}
				// Plain non-symlink git dir without "_" must NOT appear in check.
				if err := os.MkdirAll(filepath.Join(source, "plainrepo", ".git"), 0755); err != nil {
					t.Fatal(err)
				}
				if withMeta {
					store := install.LoadMetadataOrNew(source)
					store.Set("devskills", &install.MetadataEntry{Source: "file://" + remote})
					if err := store.Save(source); err != nil {
						t.Fatal(err)
					}
				}

				for _, names := range [][]string{nil, {"devskills"}} {
					output := captureStdoutStderr(t, func() {
						var err error
						if project {
							err = cmdCheckProject(root, &checkOptions{names: names, json: true})
						} else {
							err = cmdCheck(append([]string{"-g", "--json"}, names...))
						}
						if err != nil {
							t.Errorf("check %v: %v", names, err)
						}
					})
					var result checkOutput
					if err := json.Unmarshal([]byte(output), &result); err != nil {
						t.Fatalf("invalid check output: %v: %s", err, output)
					}
					if len(result.TrackedRepos) != 1 || result.TrackedRepos[0].Name != "devskills" || result.TrackedRepos[0].Status != "behind" || result.TrackedRepos[0].Behind != 1 {
						t.Fatalf("check %v did not resolve unprefixed followed checkout: %s", names, output)
					}
					if len(result.Skills) != 0 {
						t.Fatalf("check %v duplicated followed checkout as regular skill: %s", names, output)
					}
				}

				// With follow_source_links off, unprefixed linked checkout is not listed.
				if project {
					projectCfg := &config.ProjectConfig{Sources: config.ProjectSources{Skills: source}, FollowSourceLinks: false}
					if err := projectCfg.Save(root); err != nil {
						t.Fatal(err)
					}
				} else {
					cfg.FollowSourceLinks = false
					if err := cfg.Save(); err != nil {
						t.Fatal(err)
					}
				}
				disabledOut := captureStdoutStderr(t, func() {
					var err error
					if project {
						err = cmdCheckProject(root, &checkOptions{json: true})
					} else {
						err = cmdCheck([]string{"-g", "--json"})
					}
					if err != nil {
						t.Errorf("check disabled: %v", err)
					}
				})
				var disabledResult checkOutput
				if err := json.Unmarshal([]byte(disabledOut), &disabledResult); err != nil {
					t.Fatalf("invalid check output: %v: %s", err, disabledOut)
				}
				if len(disabledResult.TrackedRepos) != 0 {
					t.Fatalf("disabled follow_source_links still listed checkout: %s", disabledOut)
				}
			})
		}
	}
}

// wantCLISkills is what the CLI reports for checktest.Seed.
func wantCLISkills(versions map[string]string, names ...string) []checkSkillResult {
	statuses := map[string]string{
		"broken":  "error",
		"changed": "update_available",
		"current": "up_to_date",
		"doomed":  "stale",
		"notree":  "update_available",
		"plain":   "local",
		"same":    "up_to_date",
		"slash":   "up_to_date",
	}
	if len(names) == 0 {
		for name := range statuses {
			names = append(names, name)
		}
	}
	var want []checkSkillResult
	for _, name := range names {
		r := checkSkillResult{Name: name, Source: "src/" + name, Version: versions[name], Status: statuses[name]}
		if name == "current" || name == "plain" {
			r.InstalledAt = "2024-05-06"
		}
		if name == "broken" {
			r.Message = "git said: Could not read from remote repository."
		}
		want = append(want, r)
	}
	sort.Slice(want, func(i, j int) bool { return want[i].Name < want[j].Name })
	return want
}

func TestCheck_ResolvesEveryStatus(t *testing.T) {
	root := t.TempDir()
	testutil.SetIsolatedXDG(t, root)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	source := filepath.Join(root, "skills")
	if err := (&config.Config{Source: source}).Save(); err != nil {
		t.Fatal(err)
	}
	versions := checktest.Seed(t, root, source)

	runJSON := func(t *testing.T, args ...string) checkOutput {
		t.Helper()
		output := captureStdoutStderr(t, func() {
			err := cmdCheck(append([]string{"-g", "--json"}, args...))
			wantError := len(args) == 0 || (len(args) == 1 && args[0] == "broken")
			if (err != nil) != wantError {
				t.Errorf("check error = %v, want error: %t", err, wantError)
			}
		})
		var result checkOutput
		if err := json.Unmarshal([]byte(output), &result); err != nil {
			t.Fatalf("invalid check output: %v: %s", err, output)
		}
		return result
	}

	t.Run("all", func(t *testing.T) {
		result := runJSON(t)
		if result.NewSkills == nil {
			t.Error("new_skills must be an empty array, not null, when nothing is new")
		}
		if result.Skills[0].Name != "plain" {
			t.Errorf("skills without a remote must come first, got %+v", result.Skills[0])
		}
		sort.Slice(result.Skills, func(i, j int) bool { return result.Skills[i].Name < result.Skills[j].Name })
		if want := wantCLISkills(versions); !reflect.DeepEqual(result.Skills, want) {
			t.Errorf("skills:\n got %+v\nwant %+v", result.Skills, want)
		}
	})

	t.Run("filtered", func(t *testing.T) {
		result := runJSON(t, "doomed", "plain", "same", "current")
		if result.Skills[0].Name != "plain" {
			t.Errorf("skills without a remote must come first, got %+v", result.Skills[0])
		}
		sort.Slice(result.Skills, func(i, j int) bool { return result.Skills[i].Name < result.Skills[j].Name })
		if want := wantCLISkills(versions, "doomed", "plain", "same", "current"); !reflect.DeepEqual(result.Skills, want) {
			t.Errorf("skills:\n got %+v\nwant %+v", result.Skills, want)
		}
	})

	t.Run("failed filtered", func(t *testing.T) {
		result := runJSON(t, "broken")
		if len(result.Skills) != 1 || result.Skills[0].Status != "error" {
			t.Fatalf("expected failed skill, got %+v", result.Skills)
		}
	})

	t.Run("text", func(t *testing.T) {
		output := captureStdoutStderr(t, func() {
			if err := cmdCheck([]string{"-g"}); err == nil {
				t.Error("check must fail when a remote cannot be checked")
			}
		})
		const summary = "Updates available for 2 skills, 3 up to date, 1 local skipped, 1 stale, 1 failed to check"
		if !strings.Contains(output, summary) {
			t.Errorf("summary %q missing from:\n%s", summary, output)
		}
	})
}

func TestRenderCheckResults_ListsNewUpstreamSkills(t *testing.T) {
	newSkills := []checkNewSkill{
		{Name: "alpha", Source: "https://github.com/acme/tools.git", Path: "skills/alpha"},
		{Name: "tools", Source: "https://github.com/acme/tools.git", Path: "."},
	}
	skills := []checkSkillResult{{Name: "beta", Status: "up_to_date"}}
	output := captureStdoutStderr(t, func() {
		renderCheckResults(nil, skills, newSkills, false, nil, time.Now())
	})
	for _, want := range []string{
		"New upstream",
		"acme/tools · skills/alpha",
		"acme/tools · .",
		"1 skill up to date, 2 new upstream",
		"skillshare update --all --discover",
		"also install the 2 new skills",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q:\n%s", want, output)
		}
	}
}

func TestRenderCheckResults_LinkedRepo(t *testing.T) {
	const message = "not checked: no matching origin branch for feature"
	repos := []checkRepoResult{{Name: "_dev", Status: "local", Message: message}}
	output := captureStdoutStderr(t, func() { renderCheckResults(repos, nil, nil, false, nil, time.Now()) })
	if !strings.Contains(output, message) || !strings.Contains(output, "1 repo not checked") {
		t.Errorf("output: %s", output)
	}
	if err := checkResultsError(repos, nil, true); err != nil {
		t.Fatal(err)
	}
}

func TestRenderCheckResults_NoNewSkillsPrintsNoSection(t *testing.T) {
	output := captureStdoutStderr(t, func() {
		renderCheckResults(nil, []checkSkillResult{{Name: "beta", Status: "up_to_date"}}, nil, false, nil, time.Now())
	})
	if strings.Contains(output, "New upstream") || strings.Contains(output, "--discover") {
		t.Errorf("a check with nothing new mentions it:\n%s", output)
	}
}

func TestRenderCheckResults_StaleSummary(t *testing.T) {
	stale := checkSkillResult{Name: "gone", Status: "stale"}
	for _, tt := range []struct {
		name   string
		skills []checkSkillResult
		want   string
	}{
		{"alone", []checkSkillResult{stale}, "1 skill stale\n"},
		{"with an edited skill", []checkSkillResult{stale, {Name: "mine", Status: "modified"}}, "1 skill stale, 1 modified locally\n"},
		{"with a current skill", []checkSkillResult{stale, {Name: "ok", Status: "up_to_date"}}, "1 skill up to date, 1 stale\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			output := captureStdoutStderr(t, func() {
				renderCheckResults(nil, tt.skills, nil, false, nil, time.Now())
			})
			if !strings.Contains(output, tt.want) {
				t.Errorf("summary misses %q:\n%s", tt.want, output)
			}
		})
	}
}

func TestRenderCheckResults_DirtyRepoSummary(t *testing.T) {
	dirty := checkRepoResult{Name: "_team", Status: "dirty", Behind: 1}
	for _, tt := range []struct {
		name   string
		repos  []checkRepoResult
		skills []checkSkillResult
		want   string
	}{
		{"alone", []checkRepoResult{dirty}, nil, "! 1 repo with uncommitted changes\n"},
		{"with a linked repo", []checkRepoResult{dirty, {Name: "_dev", Status: "local"}}, nil, "! 1 repo with uncommitted changes, 1 repo not checked\n"},
		{"with a current skill", []checkRepoResult{dirty}, []checkSkillResult{{Name: "ok", Status: "up_to_date"}}, "! 1 skill up to date, 1 repo with uncommitted changes\n"},
		{"with an edited skill", []checkRepoResult{dirty}, []checkSkillResult{{Name: "mine", Status: "modified"}}, "! 1 skill modified locally, 1 repo with uncommitted changes\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			output := captureStdoutStderr(t, func() {
				renderCheckResults(tt.repos, tt.skills, nil, false, nil, time.Now())
			})
			if !strings.Contains(output, tt.want) {
				t.Errorf("summary misses %q:\n%s", tt.want, output)
			}
		})
	}
}
