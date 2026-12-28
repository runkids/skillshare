//go:build !online

package integration

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestSkillTargets_OnlySyncsToMatchingTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("claude-skill", map[string]string{
		"SKILL.md": "---\nname: claude-skill\ntargets: [claude]\n---\n# Claude only",
	})
	sb.CreateSkill("universal-skill", map[string]string{
		"SKILL.md": "---\nname: universal-skill\n---\n# Universal",
	})

	claudePath := sb.CreateTarget("claude")
	cursorPath := sb.CreateTarget("cursor")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  cursor:
    path: ` + cursorPath + `
`)

	result := sb.RunCLI("sync")
	result.AssertSuccess(t)

	// claude-skill should only be in claude target
	if !sb.IsSymlink(filepath.Join(claudePath, "claude-skill")) {
		t.Error("claude-skill should be synced to claude target")
	}
	if sb.FileExists(filepath.Join(cursorPath, "claude-skill")) {
		t.Error("claude-skill should NOT be synced to cursor target")
	}

	// universal-skill (no targets field) should be in both
	if !sb.IsSymlink(filepath.Join(claudePath, "universal-skill")) {
		t.Error("universal-skill should be synced to claude target")
	}
	if !sb.IsSymlink(filepath.Join(cursorPath, "universal-skill")) {
		t.Error("universal-skill should be synced to cursor target")
	}
}

func TestSkillTargets_CrossModeMatching(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// Skill declares "claude" (global name), target is configured as "claude"
	// but skill should also match if target were "claude" (project name)
	sb.CreateSkill("cross-skill", map[string]string{
		"SKILL.md": "---\nname: cross-skill\ntargets: [claude]\n---\n# Cross",
	})

	projectRoot := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectRoot, "cross-skill", map[string]string{
		"SKILL.md": "---\nname: cross-skill\ntargets: [claude]\n---\n# Cross",
	})

	result := sb.RunCLIInDir(projectRoot, "sync", "-p")
	result.AssertSuccess(t)

	// claude target path
	targetPath := filepath.Join(projectRoot, ".claude", "skills")
	if !sb.IsSymlink(filepath.Join(targetPath, "cross-skill")) {
		t.Error("skill with targets: [claude] should match claude target")
	}
}

func TestSkillTargets_DoctorNoDriftWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("claude-only", map[string]string{
		"SKILL.md": "---\nname: claude-only\ntargets: [claude]\n---\n# Claude only",
	})
	sb.CreateSkill("universal", map[string]string{
		"SKILL.md": "---\nname: universal\n---\n# Universal",
	})

	claudePath := sb.CreateTarget("claude")
	cursorPath := sb.CreateTarget("cursor")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  cursor:
    path: ` + cursorPath + `
`)

	sb.RunCLI("sync").AssertSuccess(t)

	// Doctor should NOT warn about drift — cursor correctly has 1 skill (not 2)
	result := sb.RunCLI("doctor")
	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "not synced")
}

func TestSkillTargets_StatusNoDriftWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("claude-only", map[string]string{
		"SKILL.md": "---\nname: claude-only\ntargets: [claude]\n---\n# Claude only",
	})
	sb.CreateSkill("universal", map[string]string{
		"SKILL.md": "---\nname: universal\n---\n# Universal",
	})

	claudePath := sb.CreateTarget("claude")
	cursorPath := sb.CreateTarget("cursor")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  cursor:
    path: ` + cursorPath + `
`)

	sb.RunCLI("sync").AssertSuccess(t)

	// Status should NOT warn about drift
	result := sb.RunCLI("status")
	result.AssertSuccess(t)
	result.AssertOutputNotContains(t, "not synced")
}

func TestSkillTargets_PrunesWhenTargetRestricted(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	// First sync with universal skill
	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\n---\n# Universal",
	})
	claudePath := sb.CreateTarget("claude")
	cursorPath := sb.CreateTarget("cursor")

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + claudePath + `
  cursor:
    path: ` + cursorPath + `
`)

	sb.RunCLI("sync").AssertSuccess(t)
	if !sb.IsSymlink(filepath.Join(cursorPath, "my-skill")) {
		t.Fatal("my-skill should be in cursor after first sync")
	}

	// Update SKILL.md to restrict to claude only
	sb.CreateSkill("my-skill", map[string]string{
		"SKILL.md": "---\nname: my-skill\ntargets: [claude]\n---\n# Claude only now",
	})

	sb.RunCLI("sync").AssertSuccess(t)
	if !sb.IsSymlink(filepath.Join(claudePath, "my-skill")) {
		t.Error("my-skill should still be in claude")
	}
	if sb.FileExists(filepath.Join(cursorPath, "my-skill")) {
		t.Error("my-skill should be pruned from cursor after adding targets restriction")
	}
}

func TestSkillTargets_GlobalCursorMuse(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	names := []string{"cursor", "muse"}
	for _, name := range names {
		content := "---\ntargets: [" + name + "]\n---\n# " + name
		sb.CreateSkill("s-"+name, map[string]string{"SKILL.md": content})
		createAgentSource(t, sb, map[string]string{name + ".md": content})
	}
	cfg := "source: " + sb.SourcePath + "\ntargets:\n"
	for _, target := range names {
		base := filepath.Join(sb.Home, target)
		cfg += "  " + target + ":\n    skills:\n      path: " + filepath.Join(base, "skills") +
			"\n    agents:\n      path: " + filepath.Join(base, "agents") + "\n"
	}
	sb.WriteConfig(cfg)
	sb.RunCLI("sync").AssertSuccess(t)
	sb.RunCLI("sync", "agents").AssertSuccess(t)
	for _, target := range names {
		for _, name := range names {
			for _, rel := range []string{"skills/s-" + name, "agents/" + name + ".md"} {
				if sb.FileExists(filepath.Join(sb.Home, target, rel)) != (target == name) {
					t.Errorf("unexpected delivery of %s to %s", rel, target)
				}
			}
		}
	}
}

func TestSkillTargets_SharedProjectPathSurvivesPrune(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	root := sb.SetupProjectDir("universal")
	sb.CreateProjectSkill(root, "cursor-only", map[string]string{
		"SKILL.md": "---\ntargets: [cursor]\n---\n# Cursor",
	})
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)
	if !sb.IsSymlink(filepath.Join(root, ".agents", "skills", "cursor-only")) {
		t.Error("expected cursor skill in the shared project folder after prune")
	}
}

func TestSyncFrontmatterTargetGuard(t *testing.T) {
	for _, mode := range []string{"copy", "merge"} {
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			var cfg string
			for _, tool := range []string{"claude", "cursor"} {
				dir := filepath.Join(sb.Home, tool)
				cfg += "  " + tool + ":\n    skills:\n      path: " + filepath.Join(dir, "skills") + "\n      mode: " + mode + "\n    agents:\n      path: " + filepath.Join(dir, "agents") + "\n      mode: " + mode + "\n"
			}
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n" + cfg)
			write := func(name, fields string) {
				content := "---\nname: " + name + "\n" + fields + "\n---\n# Test"
				sb.WriteFile(filepath.Join(sb.SourcePath, name, "SKILL.md"), content)
				sb.WriteFile(filepath.Join(filepath.Dir(sb.SourcePath), "agents", name+".md"), content)
			}
			write("only", "targets: cursor")
			write("shared", "description: shared")
			write("nested", "targets: [cursor]\nmetadata:\n  targets: claude")
			write("wild", "targets: [\"*\"]")
			run := func(warnings ...string) {
				for _, args := range [][]string{{"sync", "--json"}, {"sync", "agents", "--json"}} {
					r := sb.RunCLI(args...)
					r.AssertSuccess(t)
					for _, warning := range warnings {
						r.AssertOutputContains(t, warning)
					}
					if !json.Valid([]byte(r.Stdout)) {
						t.Fatalf("invalid JSON: %s", r.Stdout)
					}
				}
			}
			check := func(tool, name string, want bool) {
				for _, path := range []string{filepath.Join(sb.Home, tool, "skills", name, "SKILL.md"), filepath.Join(sb.Home, tool, "agents", name+".md")} {
					if got := sb.FileExists(path); got != want {
						t.Errorf("%s exists = %v, want %v", path, got, want)
					}
				}
			}
			run("wild", "wildcard")
			check("cursor", "only", true)
			check("claude", "only", false)
			check("claude", "nested", true)
			check("cursor", "nested", false)
			check("claude", "wild", false)
			check("cursor", "wild", false)
			write("only", "description: Use when: testing\ntargets: [cursor]")
			write("broken", "description: Use when: testing\ntargets: [claude]")
			write("ok", "description: healthy")
			write("shared", "targets: cursor")
			sb.WriteFile(filepath.Join(sb.SourcePath, "team", "shared", "SKILL.md"), "---\nname: shared\ntargets: ['*']\n---\n")
			run("broken", "invalid frontmatter targets")
			check("claude", "shared", false)
			check("cursor", "only", true)
			check("claude", "only", false)
			for _, tool := range []string{"claude", "cursor"} {
				check(tool, "broken", false)
				check(tool, "ok", true)
			}
			if mode == "copy" {
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n" + strings.ReplaceAll(cfg, "mode: copy", "mode: merge"))
				run("invalid frontmatter targets")
				check("cursor", "only", true)
			}
		})
	}
}
