//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

const (
	skillsExcludedWarning = "exclude filter removes every skill the include filter selects, so this target gets no skills"
	agentsExcludedWarning = "agents exclude filter removes every agent the include filter selects, so this target gets no agents"
)

// #1242: an include list with exclude ["*"] syncs nothing, for a target and a
// projects entry alike, and sync and doctor now say so.
func TestFilter_ExcludeRemovingEveryIncludedSkillIsReported(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("handoff", map[string]string{"SKILL.md": "---\nname: handoff\n---\n# Handoff"})
	sb.CreateSkill("tdd", map[string]string{"SKILL.md": "---\nname: tdd\n---\n# TDD"})
	createAgentSource(t, sb, map[string]string{"tutor.md": "# Tutor"})
	claudeAgents := createAgentTarget(t, sb, "claude")
	app := filepath.Join(sb.Home, "app")
	if err := os.MkdirAll(app, 0755); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
      mode: copy
      include: [handoff, tdd]
      exclude: ["*"]
    agents:
      path: ` + claudeAgents + `
      include: [tutor, tutr]
      exclude: [tutor]
projects:
  ` + app + `:
    targets: [claude]
    skills: { mode: copy, include: [tdd], exclude: ["*"] }
`)

	sync := sb.RunCLI("sync")
	sync.AssertSuccess(t)
	if n := strings.Count(sync.Output(), skillsExcludedWarning); n != 2 || !strings.Contains(sync.Output(), "claude: "+skillsExcludedWarning) {
		t.Errorf("sync reported the skills warning %d times, want once for claude and once for the project:\n%s", n, sync.Output())
	}
	agents := sb.RunCLI("sync", "agents")
	agents.AssertSuccess(t)
	for _, want := range []string{`claude: agents include filter "tutr" matches no agent in the source`, "claude: " + agentsExcludedWarning} {
		if !strings.Contains(agents.Output(), want) {
			t.Errorf("sync agents output lacks %q:\n%s", want, agents.Output())
		}
	}

	// project sync runs the projects entry through the shared target executor.
	project := sb.RunCLI("project", "sync", "app", "--dry-run")
	project.AssertSuccess(t)
	if !strings.Contains(project.Output(), "app@claude: "+skillsExcludedWarning) {
		t.Errorf("project sync output lacks the warning:\n%s", project.Output())
	}

	doctor := sb.RunCLI("doctor", "--json")
	doctor.AssertSuccess(t)
	var skillChecks, agentChecks int
	for _, c := range parseDoctorJSON(t, doctor.Stdout).Checks {
		switch {
		case strings.HasPrefix(c.Name, "skills_filter_") && c.Status == "warning" && strings.Contains(c.Message, skillsExcludedWarning):
			skillChecks++
		case c.Name == "agents_filter_claude" && c.Status == "warning":
			if !strings.Contains(c.Message, `"tutr" matches no agent`) || !strings.Contains(c.Message, "removes every agent") {
				t.Errorf("agents_filter_claude message = %q, want both agent warnings", c.Message)
			}
			agentChecks++
		}
	}
	if skillChecks != 2 || agentChecks != 1 {
		t.Errorf("doctor --json: %d skills_filter and %d agents_filter warnings, want 2 and 1\n%s", skillChecks, agentChecks, doctor.Stdout)
	}

	if text := sb.RunCLI("doctor"); !strings.Contains(text.Output(), skillsExcludedWarning) {
		t.Errorf("doctor output lacks the warning:\n%s", text.Output())
	}
}

func TestFilter_ProjectModeReportsExcludeRemovingEveryIncludedSkill(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectRoot, "keep-me", map[string]string{"SKILL.md": "# Keep"})
	sb.WriteProjectConfig(projectRoot, `targets:
  - name: claude
    include: [keep-me]
    exclude: ["*"]
`)

	sync := sb.RunCLIInDir(projectRoot, "sync", "-p")
	sync.AssertSuccess(t)
	if !strings.Contains(sync.Output(), "claude: "+skillsExcludedWarning) {
		t.Errorf("sync -p output lacks the warning:\n%s", sync.Output())
	}

	if doctor := sb.RunCLIInDir(projectRoot, "doctor", "-p"); !strings.Contains(doctor.Output(), skillsExcludedWarning) {
		t.Errorf("doctor -p output lacks the warning:\n%s", doctor.Output())
	}
}

// An empty source is a complete one: doctor reports the include that matches
// nothing, as sync does.
func TestFilter_DoctorReportsUnmatchedIncludeWithEmptySource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
      include: [x]
`)

	doctor := sb.RunCLI("doctor", "--json")
	doctor.AssertSuccess(t)
	for _, c := range parseDoctorJSON(t, doctor.Stdout).Checks {
		if c.Name == "skills_filter_claude" && c.Status == "warning" && strings.Contains(c.Message, `include filter "x" matches no skill`) {
			return
		}
	}
	t.Fatalf("doctor --json has no skills_filter_claude warning:\n%s", doctor.Stdout)
}
