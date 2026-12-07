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
)

const (
	skillsExcludedWarning = "exclude filter removes every skill the include filter selects, so this target gets no skills"
	agentsExcludedWarning = "agents exclude filter removes every agent the include filter selects, so this target gets no agents"
)

// #1242: an include list with an exclude that removes everything it selects
// syncs nothing, for a target and a projects entry alike, and sync and doctor now say so.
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
      exclude: ["[ht]*"]
    agents:
      path: ` + claudeAgents + `
      include: [tutor, tutr]
      exclude: [tutor]
projects:
  ` + app + `:
    targets: [claude]
    skills: { mode: copy, include: [tdd], exclude: ["t*"] }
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
    exclude: ["k*"]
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

// filterFixture writes a global config whose claude target gets no skill and
// whose agent include names no agent.
func filterFixture(t *testing.T) *testutil.Sandbox {
	t.Helper()
	sb := testutil.NewSandbox(t)
	t.Cleanup(sb.Cleanup)
	sb.CreateSkill("tdd", map[string]string{"SKILL.md": "---\nname: tdd\n---\n# TDD"})
	createAgentSource(t, sb, map[string]string{"tutor.md": "# Tutor"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
      include: [tdd]
      exclude: ["t*"]
    agents:
      path: ` + createAgentTarget(t, sb, "claude") + `
      include: [tutr]
`)
	return sb
}

const agentsUnmatchedWarning = `agents include filter "tutr" matches no agent in the source`

// filterJSON parses one JSON document from a run's stdout.
func filterJSON(t *testing.T, r *testutil.Result) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal([]byte(r.Stdout), &v); err != nil {
		t.Fatalf("invalid JSON (%v): stdout=%s stderr=%s", err, r.Stdout, r.Stderr)
	}
	return v
}

// targetWarnings returns the field list of the entry named claude in rows.
func targetWarnings(t *testing.T, rows any, field string) []string {
	t.Helper()
	list, _ := rows.([]any)
	for _, row := range list {
		entry, _ := row.(map[string]any)
		if entry["name"] != "claude" {
			continue
		}
		var out []string
		values, _ := entry[field].([]any)
		for _, v := range values {
			out = append(out, v.(string))
		}
		return out
	}
	t.Fatalf("no claude entry in %v", rows)
	return nil
}

func containsPart(list []string, part string) bool {
	return slices.ContainsFunc(list, func(s string) bool { return strings.Contains(s, part) })
}

func TestFilter_SyncJSONCarriesTargetWarnings(t *testing.T) {
	sb := filterFixture(t)

	skills := filterJSON(t, sb.RunCLI("sync", "-g", "--json"))
	if w := targetWarnings(t, skills["details"], "warnings"); !containsPart(w, skillsExcludedWarning) {
		t.Errorf("sync --json details warnings = %q, want the exclude warning", w)
	}

	agents := sb.RunCLI("sync", "-g", "agents", "--json")
	agents.AssertSuccess(t)
	if w := targetWarnings(t, filterJSON(t, agents)["agents"], "warnings"); !containsPart(w, agentsUnmatchedWarning) {
		t.Errorf("sync agents --json warnings = %q, want the unmatched agent include", w)
	}

	all := filterJSON(t, sb.RunCLI("sync", "-g", "--all", "--json"))
	if w := targetWarnings(t, all["agents"], "warnings"); !containsPart(w, agentsUnmatchedWarning) {
		t.Errorf("sync --all --json agents warnings = %q, want the unmatched agent include", w)
	}
}

func TestFilter_ProjectSyncJSONCarriesTargetWarnings(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	sb.CreateProjectSkill(projectRoot, "keep-me", map[string]string{"SKILL.md": "# Keep"})
	agentsDir := filepath.Join(projectRoot, ".skillshare", "agents")
	if err := os.MkdirAll(agentsDir, 0755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(agentsDir, "tutor.md"), []byte("# Tutor"), 0644)
	sb.WriteProjectConfig(projectRoot, `targets:
  - name: claude
    skills:
      include: [keep-me]
      exclude: ["k*"]
    agents:
      include: [tutr]
`)

	skills := filterJSON(t, sb.RunCLIInDir(projectRoot, "sync", "-p", "--json"))
	if w := targetWarnings(t, skills["details"], "warnings"); !containsPart(w, skillsExcludedWarning) {
		t.Errorf("sync -p --json details warnings = %q, want the exclude warning", w)
	}
	agents := sb.RunCLIInDir(projectRoot, "sync", "-p", "agents", "--json")
	agents.AssertSuccess(t)
	if w := targetWarnings(t, filterJSON(t, agents)["agents"], "warnings"); !containsPart(w, agentsUnmatchedWarning) {
		t.Errorf("sync -p agents --json warnings = %q, want the unmatched agent include", w)
	}

	status := sb.RunCLIInDir(projectRoot, "status", "-p")
	for _, want := range []string{"claude: " + skillsExcludedWarning, "claude: " + agentsUnmatchedWarning} {
		if !strings.Contains(status.Output(), want) {
			t.Errorf("status -p lacks %q:\n%s", want, status.Output())
		}
	}
	js := filterJSON(t, sb.RunCLIInDir(projectRoot, "status", "-p", "--json"))
	if w := targetWarnings(t, js["targets"], "filter_warnings"); !containsPart(w, skillsExcludedWarning) {
		t.Errorf("status -p --json filter_warnings = %q", w)
	}
	if w := targetWarnings(t, js["agents"].(map[string]any)["targets"], "filter_warnings"); !containsPart(w, `include filter "tutr" matches no agent`) {
		t.Errorf("status -p --json agents filter_warnings = %q", w)
	}
}

func TestFilter_StatusReportsFilterWarnings(t *testing.T) {
	sb := filterFixture(t)

	text := sb.RunCLI("status", "-g")
	text.AssertSuccess(t)
	for _, want := range []string{"claude: " + skillsExcludedWarning, "claude: " + agentsUnmatchedWarning} {
		if !strings.Contains(text.Output(), want) {
			t.Errorf("status lacks %q:\n%s", want, text.Output())
		}
	}

	js := filterJSON(t, sb.RunCLI("status", "-g", "--json"))
	if w := targetWarnings(t, js["targets"], "filter_warnings"); !containsPart(w, skillsExcludedWarning) {
		t.Errorf("status --json filter_warnings = %q, want the exclude warning", w)
	}
	if w := targetWarnings(t, js["agents"].(map[string]any)["targets"], "filter_warnings"); !containsPart(w, `include filter "tutr" matches no agent`) {
		t.Errorf("status --json agents filter_warnings = %q, want the unmatched agent include", w)
	}
}

const starExcludeError = `exclude "*" removes everything include selects`

func TestFilter_IncludeWithStarExcludeIsAConfigError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("tdd", map[string]string{"SKILL.md": "---\nname: tdd\n---\n# TDD"})
	config := `source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
      include: [tdd]
`
	sb.WriteConfig(config)

	edit := sb.RunCLI("target", "claude", "--add-exclude", "*", "-g")
	edit.AssertFailure(t)
	edit.AssertAnyOutputContains(t, starExcludeError)
	if got := sb.ReadFile(sb.ConfigPath); got != config {
		t.Errorf("target --add-exclude * wrote the config:\n%s", got)
	}

	sb.WriteConfig(config + "      exclude: [\"*\"]\n")
	sync := sb.RunCLI("sync", "-g")
	sync.AssertFailure(t)
	sync.AssertAnyOutputContains(t, "invalid config: skills: "+starExcludeError)

	status := sb.RunCLI("status", "-g")
	status.AssertSuccess(t)
	status.AssertOutputContains(t, "claude: invalid config, sync skips this target: skills: "+starExcludeError)

	doctor := sb.RunCLI("doctor", "-g")
	doctor.AssertOutputContains(t, "invalid include/exclude config: "+starExcludeError)

	list := sb.RunCLI("target", "list", "--json", "-g")
	list.AssertSuccess(t)
	list.AssertOutputContains(t, "removes everything include selects")
}

func TestFilter_ProjectTargetRejectsIncludeWithStarExclude(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	sb.WriteProjectConfig(projectRoot, `targets:
  - name: claude
    agents:
      exclude: ["*"]
`)
	edit := sb.RunCLIInDir(projectRoot, "target", "claude", "--add-agent-include", "tutor", "-p")
	edit.AssertFailure(t)
	edit.AssertAnyOutputContains(t, starExcludeError)
}

func TestFilter_TurningSkillsOnChecksKeptFilters(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
      enabled: false
      include: [tdd]
      exclude: ["*"]
`)
	on := sb.RunCLI("target", "claude", "--skills", "true", "-g")
	on.AssertFailure(t)
	on.AssertAnyOutputContains(t, starExcludeError)
}
