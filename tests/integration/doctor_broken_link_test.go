//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// Sync cannot use such a target, so doctor must not pass it.
func TestDoctor_ReportsBrokenTargetLinks(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("demo", map[string]string{"SKILL.md": "---\nname: demo\n---\n"})
	sb.WriteFile(filepath.Join(filepath.Dir(sb.ConfigPath), "agents", "a.md"), "# A\n")
	gone, link := filepath.Join(sb.Root, "gone"), filepath.Join(sb.Root, "link")
	if err := os.Symlink(gone, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  mine:\n    skills:\n      path: " + filepath.Join(link, "skills") + "\n    agents:\n      path: " + link + "\n")

	result := sb.RunCLI("doctor", "--json")

	result.AssertFailure(t)
	found := 0
	for _, c := range parseDoctorJSON(t, result.Stdout).Checks {
		text := c.Message + strings.Join(c.Details, " ")
		if (c.Name == "targets" || c.Name == "agent_target_mine") && c.Status == "error" && strings.Contains(text, "is a broken link") && strings.Contains(text, gone) {
			found++
		}
	}
	if found != 2 {
		t.Fatalf("want the skills and agents folders reported, got %d in:\n%s", found, result.Stdout)
	}
}
