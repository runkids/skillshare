//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	ssync "skillshare/internal/sync"
	"skillshare/internal/testutil"
)

func TestUnreadableManifest_IsReportedPerTarget(t *testing.T) {
	for _, mode := range []string{"copy", "merge"} {
		t.Run(mode, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.CreateSkill("alpha", map[string]string{"SKILL.md": "---\nname: alpha\n---\n"})
			broken, healthy := sb.CreateTarget("claude"), sb.CreateTarget("cursor")
			sb.WriteConfig("source: " + sb.SourcePath + "\nmode: " + mode + "\ntargets:\n  claude:\n    path: " + broken + "\n  cursor:\n    path: " + healthy + "\n")
			sb.RunCLI("sync").AssertSuccess(t)
			manifest := filepath.Join(broken, ssync.ManifestFile)
			if err := os.Remove(manifest); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(manifest, 0755); err != nil {
				t.Fatal(err)
			}
			sb.CreateSkill("beta", map[string]string{"SKILL.md": "---\nname: beta\n---\n"})

			diff := sb.RunCLI("diff", "--no-tui")
			diff.AssertSuccess(t)
			diff.AssertAnyOutputContains(t, "failed to read manifest")
			diff.AssertAnyOutputContains(t, "beta")
			doctor := sb.RunCLI("doctor")
			doctor.AssertAnyOutputContains(t, "failed to read manifest")
			doctor.AssertOutputNotContains(t, "Duplicate skills")
			skillsOff := sb.RunCLI("target", "claude", "--skills=false", "--dry-run")
			skillsOff.AssertFailure(t)
			if strings.Contains(skillsOff.Output(), "saved") {
				t.Errorf("a dry run says it saved: %s", skillsOff.Output())
			}
			collect := sb.RunCLI("collect", "claude", "--dry-run")
			collect.AssertAnyOutputContains(t, "failed to read manifest")
			collect.AssertOutputNotContains(t, "alpha")

			sb.RunCLI("target", "claude", "--mode", "symlink").AssertSuccess(t)
			sb.RunCLI("sync").AssertFailure(t)
			sb.RunCLI("doctor").AssertAnyOutputContains(t, "failed to read manifest")
		})
	}
}
