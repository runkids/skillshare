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
	sb.WriteFile(filepath.Join(filepath.Dir(sb.ConfigPath), "extras", "rules", "a.md"), "# A\n")
	extras := "extras:\n  - name: rules\n    targets:\n      - path: " + link + "\n        flatten: true\n      - path: " + filepath.Join(link, "sub", "rules") + "\n"
	sb.WriteFile(filepath.Join(filepath.Dir(sb.ConfigPath), "extras", "one", "F.md"), "# F\n")
	extras += "  - name: one\n    file: F.md\n    targets:\n      - path: " + link + "\n        mode: symlink\n"
	sb.WriteConfig("source: " + sb.SourcePath + "\n" + extras + "targets:\n  mine:\n    skills:\n      path: " + filepath.Join(link, "skills") + "\n    agents:\n      path: " + link + "\n")

	result := sb.RunCLI("doctor", "--json")

	result.AssertFailure(t)
	found := 0
	for _, c := range parseDoctorJSON(t, result.Stdout).Checks {
		if c.Status != "error" {
			continue
		}
		want := link + " leads to " + gone + ", which does not exist; remove the link, or restore that folder if you made the link yourself"
		found += strings.Count(c.Message+strings.Join(c.Details, " "), want)
	}
	if found != 5 {
		t.Fatalf("want the skills, agents and three extras folders reported, got %d in:\n%s", found, result.Stdout)
	}
}

// Symlink mode writes the target's own link, so a broken one there is not in the way.
func TestDoctor_SymlinkModeAllowsItsOwnBrokenLink(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("demo", map[string]string{"SKILL.md": "---\nname: demo\n---\n"})
	sb.WriteFile(filepath.Join(filepath.Dir(sb.ConfigPath), "agents", "a.md"), "# A\n")
	skills, agents := filepath.Join(sb.Root, "skills-link"), filepath.Join(sb.Root, "agents-link")
	for _, link := range []string{skills, agents} {
		if err := os.Symlink(filepath.Join(sb.Root, "gone"), link); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  mine:\n    skills:\n      path: " + skills + "\n      mode: symlink\n    agents:\n      path: " + agents + "\n      mode: symlink\n")

	result := sb.RunCLI("doctor", "--json")

	if strings.Contains(result.Stdout, "is a broken link") || !strings.Contains(result.Stdout, "symlink points to wrong location") {
		t.Errorf("doctor reported a link that sync replaces:\n%s", result.Stdout)
	}
	sb.RunCLI("sync", "agents").AssertSuccess(t)
}
