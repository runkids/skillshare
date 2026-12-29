//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/testutil"
	"skillshare/internal/utils"
)

func TestUninstall_FollowedLinkRootSkillRefusedBeforeDirtyPreflight(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	checkout := filepath.Join(sb.Root, "code", "dev-skills")
	gitInit(t, checkout, false)
	sb.WriteFile(filepath.Join(checkout, "SKILL.md"), "---\nname: dev\n---\n# dev")
	sb.CreateSymlink(checkout, filepath.Join(sb.SourcePath, "dev"))
	sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")
	result := sb.RunCLI("uninstall", "dev")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "dev is the linked folder itself; use unlink to remove the link")
	if strings.Contains(result.Stdout+result.Stderr, "--force") {
		t.Fatalf("dirty preflight ran before the linked-root guard:\n%s%s", result.Stdout, result.Stderr)
	}
	if !sb.FileExists(filepath.Join(checkout, "SKILL.md")) {
		t.Fatal("target touched")
	}
}

func TestUninstall_FollowedLinkRootSkillRefused(t *testing.T) {
	for _, args := range [][]string{{"dev"}, {"--all"}, {"dev", "--json"}, {"dev", "--dry-run"}, {"dev", "--dry-run", "--json"}} {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			checkout := filepath.Join(sb.Root, "code", "dev-skills")
			sb.WriteFile(filepath.Join(checkout, "SKILL.md"), "---\nname: dev\n---\n# dev")
			sb.WriteFile(filepath.Join(checkout, "child", "SKILL.md"), "---\nname: child\n---\n# child")
			link := filepath.Join(sb.SourcePath, "dev")
			sb.CreateSymlink(checkout, link)
			sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")
			result := sb.RunCLI(append([]string{"uninstall", "--force"}, args...)...)
			result.AssertFailure(t)
			result.AssertAnyOutputContains(t, "dev is the linked folder itself; use unlink to remove the link")
			if slices.Contains(args, "--dry-run") && slices.Contains(args, "--json") {
				var output struct {
					Error   string   `json:"error"`
					Removed []string `json:"removed"`
				}
				if err := json.Unmarshal([]byte(result.Stdout), &output); err != nil {
					t.Fatalf("decode dry-run refusal: %v: %s", err, result.Stdout)
				}
				if output.Error != "dev is the linked folder itself; use unlink to remove the link" || len(output.Removed) != 0 {
					t.Fatalf("dry run claimed root skill removal: %+v", output)
				}
			}
			if !utils.IsSymlinkOrJunction(link) {
				t.Fatal("link was removed")
			}
			for _, rel := range []string{"SKILL.md", "child/SKILL.md"} {
				if !sb.FileExists(filepath.Join(link, filepath.FromSlash(rel))) {
					t.Fatalf("skill disappeared through link: %s", rel)
				}
			}
			sb.RunCLI("unlink", "dev").AssertSuccess(t)
			if utils.IsSymlinkOrJunction(link) || !sb.FileExists(filepath.Join(checkout, "SKILL.md")) {
				t.Fatal("unlink did not remove only the link")
			}
		})
	}
}

func TestUninstall_NestedSkillBelowFollowedSourceLink(t *testing.T) {
	for _, follow := range []bool{true, false} {
		sb := testutil.NewSandbox(t)
		checkout := filepath.Join(sb.Root, "code", "dev-skills")
		sb.WriteFile(filepath.Join(checkout, "foo", "SKILL.md"), "---\nname: foo\n---\n# foo")
		sb.WriteFile(filepath.Join(checkout, "bar", "SKILL.md"), "---\nname: bar\n---\n# bar")
		link := filepath.Join(sb.SourcePath, "_dev-skills")
		sb.CreateSymlink(checkout, link)
		cfg := "source: " + sb.SourcePath + "\ntargets: {}\n"
		if follow {
			cfg += "follow_source_links: true\n"
		}
		sb.WriteConfig(cfg)

		result := sb.RunCLI("uninstall", "_dev-skills/foo", "--force")
		if follow {
			result.AssertSuccess(t)
			if _, err := os.Stat(filepath.Join(checkout, "foo")); !os.IsNotExist(err) {
				t.Errorf("follow on: checkout foo still present: %v", err)
			}
		} else {
			result.AssertFailure(t)
			if _, err := os.Stat(filepath.Join(checkout, "foo", "SKILL.md")); err != nil {
				t.Errorf("follow off: checkout foo touched: %v", err)
			}
		}
		if !sb.IsSymlink(link) {
			t.Errorf("follow=%v: the link itself was removed", follow)
		}
		if _, err := os.Stat(filepath.Join(checkout, "bar", "SKILL.md")); err != nil {
			t.Errorf("follow=%v: sibling skill touched: %v", follow, err)
		}
		sb.Cleanup()
	}
}

func TestInstall_ReplacesSkillBelowFollowedSourceLink(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	checkout := filepath.Join(sb.Root, "code", "dev-skills")
	sb.WriteFile(filepath.Join(checkout, "foo", "SKILL.md"), "---\nname: foo\n---\n# old")
	sb.WriteFile(filepath.Join(checkout, "foo", "old.md"), "old")
	link := filepath.Join(sb.SourcePath, "dev")
	sb.CreateSymlink(checkout, link)
	sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")
	upstream := filepath.Join(sb.Root, "upstream", "foo")
	sb.WriteFile(filepath.Join(upstream, "SKILL.md"), "---\nname: foo\n---\n# new")

	sb.RunCLI("install", upstream, "--into", "dev", "--force").AssertSuccess(t)

	if got := sb.ReadFile(filepath.Join(checkout, "foo", "SKILL.md")); got != "---\nname: foo\n---\n# new" {
		t.Errorf("checkout skill = %q, want the new content", got)
	}
	if sb.FileExists(filepath.Join(checkout, "foo", "old.md")) {
		t.Error("old content survived the replacement")
	}
	if !sb.IsSymlink(link) {
		t.Error("the link itself was replaced")
	}
}

// --group on the link would move every skill out of the user's checkout,
// while uninstalling the link by name removes only the link entry.
func TestUninstall_GroupOnFollowedSourceLinkIsRefused(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	checkout := filepath.Join(sb.Root, "code", "dev-skills")
	sb.WriteFile(filepath.Join(checkout, "foo", "SKILL.md"), "---\nname: foo\n---\n# foo")
	link := filepath.Join(sb.SourcePath, "_dev-skills")
	sb.CreateSymlink(checkout, link)
	sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")

	result := sb.RunCLI("uninstall", "--group", "_dev-skills", "--force")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "followed source link")
	if _, err := os.Stat(filepath.Join(checkout, "foo", "SKILL.md")); err != nil {
		t.Errorf("checkout skill touched: %v", err)
	}
	if !sb.IsSymlink(link) {
		t.Error("the link itself was removed")
	}
}

func TestUninstall_BatchSkipsFollowedLinkRootSkillAndRemovesRest(t *testing.T) {
	const linkedRefusal = "_solo is the linked folder itself; use unlink to remove the link"

	t.Run("all_force", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		solo := filepath.Join(sb.Root, "dev", "solo")
		sb.WriteFile(filepath.Join(solo, "SKILL.md"), "---\nname: solo\n---\n# solo")
		sb.WriteFile(filepath.Join(solo, "child", "SKILL.md"), "---\nname: child\n---\n# child")
		link := filepath.Join(sb.SourcePath, "_solo")
		sb.CreateSymlink(solo, link)
		sb.CreateSkill("one", map[string]string{"SKILL.md": "---\nname: one\n---\n# one"})
		sb.CreateSkill("two", map[string]string{"SKILL.md": "---\nname: two\n---\n# two"})
		sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")

		result := sb.RunCLI("uninstall", "--all", "--force")
		result.AssertSuccess(t)
		result.AssertAnyOutputContains(t, "Skipping "+linkedRefusal)
		if !utils.IsSymlinkOrJunction(link) {
			t.Fatal("linked skill link was removed")
		}
		if !sb.FileExists(filepath.Join(solo, "SKILL.md")) || !sb.FileExists(filepath.Join(solo, "child", "SKILL.md")) {
			t.Fatal("linked skill checkout was touched")
		}
		for _, name := range []string{"one", "two"} {
			if sb.FileExists(filepath.Join(sb.SourcePath, name)) {
				t.Fatalf("skill %s was not uninstalled", name)
			}
		}
	})

	t.Run("multiple_names", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		solo := filepath.Join(sb.Root, "dev", "solo")
		sb.WriteFile(filepath.Join(solo, "SKILL.md"), "---\nname: solo\n---\n# solo")
		link := filepath.Join(sb.SourcePath, "_solo")
		sb.CreateSymlink(solo, link)
		sb.CreateSkill("one", map[string]string{"SKILL.md": "---\nname: one\n---\n# one"})
		sb.CreateSkill("keep", map[string]string{"SKILL.md": "---\nname: keep\n---\n# keep"})
		sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")

		result := sb.RunCLI("uninstall", "one", "_solo", "--force")
		result.AssertSuccess(t)
		result.AssertAnyOutputContains(t, "Skipping "+linkedRefusal)
		if sb.FileExists(filepath.Join(sb.SourcePath, "one")) {
			t.Fatal("one was not uninstalled")
		}
		if !utils.IsSymlinkOrJunction(link) || !sb.FileExists(filepath.Join(solo, "SKILL.md")) {
			t.Fatal("linked skill was touched")
		}
		if !sb.FileExists(filepath.Join(sb.SourcePath, "keep", "SKILL.md")) {
			t.Fatal("unrelated skill keep was removed")
		}
	})

	t.Run("glob_and_json", func(t *testing.T) {
		for _, args := range [][]string{
			{"--all", "--json"},
			{"--all", "--dry-run", "--json"},
			{"*", "--json"},
		} {
			t.Run(strings.Join(args, "_"), func(t *testing.T) {
				sb := testutil.NewSandbox(t)
				defer sb.Cleanup()
				solo := filepath.Join(sb.Root, "dev", "solo")
				sb.WriteFile(filepath.Join(solo, "SKILL.md"), "---\nname: solo\n---\n# solo")
				link := filepath.Join(sb.SourcePath, "_solo")
				sb.CreateSymlink(solo, link)
				sb.CreateSkill("one", map[string]string{"SKILL.md": "---\nname: one\n---\n# one"})
				sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")

				result := sb.RunCLI(append([]string{"uninstall"}, args...)...)
				result.AssertSuccess(t)
				var output struct {
					Removed []string `json:"removed"`
					Failed  []string `json:"failed"`
					DryRun  bool     `json:"dry_run"`
					Error   string   `json:"error"`
				}
				if err := json.Unmarshal([]byte(result.Stdout), &output); err != nil {
					t.Fatalf("decode json output: %v\n%s", err, result.Stdout)
				}
				if !slices.Equal(output.Removed, []string{"one"}) {
					t.Fatalf("removed = %v, want [one]", output.Removed)
				}
				if !slices.Equal(output.Failed, []string{linkedRefusal}) {
					t.Fatalf("failed = %v, want [%q]", output.Failed, linkedRefusal)
				}
				if output.Error != "" {
					t.Fatalf("unexpected error = %q", output.Error)
				}
				dryRun := slices.Contains(args, "--dry-run")
				if output.DryRun != dryRun {
					t.Fatalf("dry_run = %v, want %v", output.DryRun, dryRun)
				}
				if sb.FileExists(filepath.Join(sb.SourcePath, "one")) != dryRun {
					t.Fatalf("one existence = %v, want %v (dryRun=%v)", sb.FileExists(filepath.Join(sb.SourcePath, "one")), dryRun, dryRun)
				}
				if !utils.IsSymlinkOrJunction(link) || !sb.FileExists(filepath.Join(solo, "SKILL.md")) {
					t.Fatal("linked skill was touched")
				}
			})
		}
	})

	t.Run("all_linked_roots_still_fails", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		for _, name := range []string{"_a", "_b"} {
			dir := filepath.Join(sb.Root, "dev", name)
			sb.WriteFile(filepath.Join(dir, "SKILL.md"), "---\nname: "+name+"\n---\n# "+name)
			sb.CreateSymlink(dir, filepath.Join(sb.SourcePath, name))
		}
		sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")

		result := sb.RunCLI("uninstall", "--all", "--json")
		result.AssertFailure(t)
		var output struct {
			Removed []string `json:"removed"`
			Failed  []string `json:"failed"`
			Error   string   `json:"error"`
		}
		if err := json.Unmarshal([]byte(result.Stdout), &output); err != nil {
			t.Fatalf("decode json output: %v\n%s", err, result.Stdout)
		}
		if len(output.Removed) != 0 || len(output.Failed) != 2 || output.Error == "" {
			t.Fatalf("unexpected all-linked refusal: %+v", output)
		}
	})

	t.Run("dirty_linked_root_skipped_without_force_prompt", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		solo := filepath.Join(sb.Root, "dev", "solo")
		gitInit(t, solo, false)
		sb.WriteFile(filepath.Join(solo, "SKILL.md"), "---\nname: solo\n---\n# solo")
		link := filepath.Join(sb.SourcePath, "_solo")
		sb.CreateSymlink(solo, link)
		sb.CreateSkill("one", map[string]string{"SKILL.md": "---\nname: one\n---\n# one"})
		sb.WriteConfig("source: " + sb.SourcePath + "\nfollow_source_links: true\ntargets: {}\n")

		result := sb.RunCLIWithInput("y\n", "uninstall", "--all")
		result.AssertSuccess(t)
		result.AssertAnyOutputContains(t, "Skipping "+linkedRefusal)
		if strings.Contains(result.Stdout+result.Stderr, "--force") {
			t.Fatalf("dirty preflight ran on linked root skill:\n%s%s", result.Stdout, result.Stderr)
		}
		if sb.FileExists(filepath.Join(sb.SourcePath, "one")) {
			t.Fatal("one was not uninstalled")
		}
		if !utils.IsSymlinkOrJunction(link) || !sb.FileExists(filepath.Join(solo, "SKILL.md")) {
			t.Fatal("linked skill was touched")
		}
	})

	t.Run("project_mode", func(t *testing.T) {
		sb := testutil.NewSandbox(t)
		defer sb.Cleanup()
		projectRoot := sb.SetupProjectDir("claude")
		solo := filepath.Join(sb.Root, "dev", "solo")
		sb.WriteFile(filepath.Join(solo, "SKILL.md"), "---\nname: solo\n---\n# solo")
		skillsDir := filepath.Join(projectRoot, ".skillshare", "skills")
		link := filepath.Join(skillsDir, "_solo")
		sb.CreateSymlink(solo, link)
		sb.CreateProjectSkill(projectRoot, "one", map[string]string{"SKILL.md": "---\nname: one\n---\n# one"})
		sb.WriteFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"), "follow_source_links: true\ntargets:\n  - claude\n")

		result := sb.RunCLIInDir(projectRoot, "uninstall", "--all", "--force", "-p")
		result.AssertSuccess(t)
		result.AssertAnyOutputContains(t, "Skipping "+linkedRefusal)
		if sb.FileExists(filepath.Join(skillsDir, "one")) {
			t.Fatal("project skill one was not uninstalled")
		}
		if !utils.IsSymlinkOrJunction(link) || !sb.FileExists(filepath.Join(solo, "SKILL.md")) {
			t.Fatal("project linked skill was touched")
		}
	})
}
