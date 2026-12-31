//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// Discovery skips a folder it cannot read. No command may take that for
// deleted skills or agents, and each names the folder.
func TestSync_UnreadableSourceFolder(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("root, and Windows, read directories regardless of mode")
	}
	for name, perm := range map[string]os.FileMode{"merge": 0, "copy": 0, "merge listable": 0444, "copy listable": 0444} {
		mode, _, _ := strings.Cut(name, " ")
		t.Run(name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			agents := filepath.Join(filepath.Dir(sb.SourcePath), "agents")
			target := filepath.Join(sb.Root, "target")
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    skills:\n      path: " + target + "/skills\n      mode: " + mode +
				"\n    agents:\n      path: " + target + "/agents\n      mode: " + mode + "\n")
			sb.WriteFile(filepath.Join(sb.SourcePath, "one", "SKILL.md"), "---\nname: one\ndescription: demo\n---\n")
			sb.WriteFile(filepath.Join(agents, "top.md"), "agent\n")
			sb.RunCLI("sync", "--all", "-g").AssertSuccess(t)
			for _, dir := range []string{sb.SourcePath, agents} {
				if err := os.Chmod(dir, perm); err != nil {
					t.Fatal(err)
				}
				defer os.Chmod(dir, 0755) //nolint:errcheck
			}

			diff := sb.RunCLI("diff", "--no-tui", "-g")
			diff.AssertSuccess(t)
			diff.AssertOutputContains(t, "Unreadable source folder  kept 1 skill from "+sb.SourcePath+", which cannot be read")
			diff.AssertOutputContains(t, "with a source folder that cannot be read")
			diff.AssertOutputNotContains(t, "to sync")
			sb.RunCLI("diff", "--json", "-g").AssertOutputContains(t, `"synced": true`)
			sync := sb.RunCLI("sync", "--all", "--force", "-g")
			sync.AssertSuccess(t)
			sync.AssertAnyOutputContains(t, "the folder cannot be read, so the ones synced before are kept")
			doctor := sb.RunCLI("doctor", "-g")
			doctor.AssertAnyOutputContains(t, "Source       cannot be read")
			doctor.AssertAnyOutputContains(t, "Agents       cannot be read")
			if mode == "merge" {
				doctor.AssertAnyOutputContains(t, "kept 1 skill from "+sb.SourcePath)
			}
			for _, name := range []string{"skills/one", "agents/top.md"} {
				if _, err := os.Lstat(filepath.Join(target, name)); err != nil {
					t.Error(err)
				}
			}
		})
	}
}

func TestSyncAgents_SourceIsAFile(t *testing.T) {
	for _, scope := range []string{"-g", "-p"} {
		t.Run(scope, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			dir, agents := sb.Root, filepath.Join(filepath.Dir(sb.SourcePath), "agents")
			target := filepath.Join(sb.Root, "target")
			agentTarget := "    agents:\n      path: " + target + "\n      mode: copy\n"
			if scope == "-p" {
				dir = sb.SetupProjectDir()
				agents = filepath.Join(dir, ".skillshare", "agents")
				sb.WriteProjectConfig(dir, "targets:\n  - name: claude\n"+agentTarget)
			} else {
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n" + agentTarget)
			}
			sb.WriteFile(filepath.Join(agents, "top.md"), "agent\n")
			sb.RunCLIInDir(dir, "sync", "agents", scope).AssertSuccess(t)
			if err := os.RemoveAll(agents); err != nil {
				t.Fatal(err)
			}
			sb.WriteFile(agents, "not a folder\n")

			diff := sb.RunCLIInDir(dir, "diff", "agents", "--no-tui", scope)
			diff.AssertAnyOutputContains(t, "source is not a directory")
			diff.AssertOutputNotContains(t, "Orphan")
			res := sb.RunCLIInDir(dir, "sync", "agents", scope)
			res.AssertFailure(t)
			res.AssertAnyOutputContains(t, "source is not a directory")
			all := sb.RunCLIInDir(dir, "sync", "--all", "--json", scope)
			all.AssertFailure(t)
			all.AssertOutputContains(t, "source is not a directory")
			if _, err := os.Stat(filepath.Join(target, "top.md")); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestSyncAll_AgentsSourceIsAFileWithoutAgentTargets(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  mine:\n    skills:\n      path: " + filepath.Join(sb.Root, "mine") + "\n")
	sb.WriteFile(filepath.Join(filepath.Dir(sb.SourcePath), "agents"), "not a folder\n")
	sb.RunCLI("sync", "--all", "-g").AssertSuccess(t)
}
