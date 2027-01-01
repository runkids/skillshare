//go:build !online

package integration

import (
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// Sync refuses a config with an unknown mode, yet doctor passed Config and
// exited 0. Doctor must report the same refusal and fail (#1850).
func TestDoctor_ReportsConfigSyncRefuses(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("demo", map[string]string{"SKILL.md": "---\nname: demo\ndescription: d\n---\n# Demo"})
	claude := sb.CreateTarget("claude")
	sb.WriteConfig(`mode: mrge
source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + claude + `
`)

	sync := sb.RunCLI("sync", "-g")
	sync.AssertFailure(t)
	sync.AssertAnyOutputContains(t, `invalid global sync mode "mrge"`)

	doctor := sb.RunCLI("doctor", "-g", "--json")
	doctor.AssertFailure(t)
	out := parseDoctorJSON(t, doctor.Stdout)
	c := doctorCheckNamed(t, out, "config_sync")
	if c.Status != "error" || !strings.Contains(strings.Join(c.Details, "\n"), `invalid global sync mode "mrge"`) {
		t.Fatalf("config_sync check = %+v, want an error naming the invalid mode", c)
	}

	text := sb.RunCLI("doctor", "-g")
	text.AssertFailure(t)
	text.AssertOutputContains(t, "sync refuses this config")
	text.AssertAnyOutputContains(t, `invalid global sync mode "mrge"`)
}

func TestDoctor_ReportsTargetWithoutPath(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("demo", map[string]string{"SKILL.md": "---\nname: demo\ndescription: d\n---\n# Demo"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.CreateTarget("claude") + `
  mine:
    skills:
      mode: merge
`)

	sync := sb.RunCLI("sync", "-g")
	sync.AssertFailure(t)
	sync.AssertAnyOutputContains(t, "missing path")

	doctor := sb.RunCLI("doctor", "-g", "--json")
	doctor.AssertFailure(t)
	out := parseDoctorJSON(t, doctor.Stdout)
	c := doctorCheckNamed(t, out, "config_sync")
	if c.Status != "error" || !strings.Contains(strings.Join(c.Details, "\n"), "mine: missing path") {
		t.Fatalf("config_sync check = %+v, want an error naming the target without a path", c)
	}
}

func TestDoctor_ReportsTargetThatIsSourceFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	sb.CreateSkill("demo", map[string]string{"SKILL.md": "---\nname: demo\ndescription: d\n---\n# Demo"})
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    skills:
      path: ` + sb.SourcePath + `
`)

	sync := sb.RunCLI("sync", "-g")
	sync.AssertFailure(t)
	sync.AssertAnyOutputContains(t, "is the same folder as the source")

	doctor := sb.RunCLI("doctor", "-g")
	doctor.AssertFailure(t)
	doctor.AssertAnyOutputContains(t, "is the same folder as the source")
	jsonResult := sb.RunCLI("doctor", "-g", "--json")
	jsonResult.AssertFailure(t)
	check := doctorCheckNamed(t, parseDoctorJSON(t, jsonResult.Stdout), "targets")
	if check.Status != "error" || !strings.Contains(strings.Join(check.Details, "\n"), "is the same folder as the source") {
		t.Fatalf("targets check = %+v, want an error naming the source overlap", check)
	}
}
