//go:build !online

package integration

import (
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func crossScopeCheck(t *testing.T, stdout string) doctorJSONCheck {
	t.Helper()
	for _, c := range parseDoctorJSON(t, stdout).Checks {
		if c.Name == "cross_scope_skill_names" {
			return c
		}
	}
	t.Fatalf("no cross_scope_skill_names check in:\n%s", stdout)
	return doctorJSONCheck{}
}

// A registered project gets team/review while ~/.claude/skills gets review.
// Both are named review and Claude reads both folders in that project.
func TestDoctor_CrossScopeNames_RegisteredProject(t *testing.T) {
	sb, _ := projectsSandbox(t, "    targets: [claude]\n    skills:\n      include: [team__*]\n")
	defer sb.Cleanup()
	sb.CreateSkill("review", map[string]string{"SKILL.md": "---\nname: review\n---\n# Personal review"})
	sb.CreateSkill("team/review", map[string]string{"SKILL.md": "---\nname: review\n---\n# Team review"})
	config := sb.ReadFile(sb.ConfigPath)
	sb.WriteConfig(strings.Replace(config, "targets: {}", "targets:\n  claude:\n    path: "+filepath.Join(sb.Home, ".claude", "skills")+"\n    exclude: [team__*]", 1))

	check := crossScopeCheck(t, sb.RunCLI("doctor", "--json").Stdout)

	if check.Status != "warning" || len(check.Details) != 1 || !strings.Contains(check.Details[0], "app@claude: project skill team/review and global skill review (claude) share the name review") {
		t.Fatalf("check = %+v", check)
	}
}

// A project-mode repo has its own review; the global source has another.
func TestDoctor_CrossScopeNames_ProjectMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("review", map[string]string{"SKILL.md": "---\nname: review\n---\n# Personal review"})
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + filepath.Join(sb.Home, ".claude", "skills") + "\n")
	root := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(root, "review", map[string]string{"SKILL.md": "---\nname: review\n---\n# Repo review"})

	check := crossScopeCheck(t, sb.RunCLIInDir(root, "doctor", "-p", "--json").Stdout)

	if check.Status != "warning" || len(check.Details) != 1 || !strings.Contains(check.Details[0], "claude: project skill review and global skill review (claude) share the name review") {
		t.Fatalf("check = %+v", check)
	}
}

// doctor -p reads the global config for this check and must not migrate it.
func TestDoctor_CrossScopeNames_ProjectModeLeavesGlobalConfig(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	legacy := "source: " + sb.SourcePath + "\ntargets: {}\nskills:\n  - name: old\n    source: github.com/acme/old\n"
	sb.WriteConfig(legacy)
	root := sb.SetupProjectDir("claude")

	sb.RunCLIInDir(root, "doctor", "-p", "--json")

	if got := sb.ReadFile(sb.ConfigPath); got != legacy {
		t.Fatalf("global config changed:\n%s", got)
	}
}
