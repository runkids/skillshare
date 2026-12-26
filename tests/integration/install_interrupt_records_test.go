//go:build !online && !windows

package integration

import (
	"context"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

// globalSkillsToReinstall records a, b and c in global mode, then deletes their
// folders and changes their sources, as on a machine that only has the records.
func globalSkillsToReinstall(t *testing.T) (sb *testutil.Sandbox, vendor string) {
	t.Helper()
	sb = testutil.NewSandbox(t)
	t.Cleanup(sb.Cleanup)
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	vendor = filepath.Join(sb.Root, "vendor")
	names := []string{"a", "b", "c"}
	for _, name := range names {
		file := filepath.Join(vendor, name, "SKILL.md")
		sb.WriteFile(file, "---\nname: "+name+"\n---\n# Old\n")
		sb.RunCLI("install", filepath.Dir(file), "-g").AssertSuccess(t)
	}
	for _, name := range names { // the next install would drop a record without its folder
		if err := os.RemoveAll(filepath.Join(sb.SourcePath, name)); err != nil {
			t.Fatal(err)
		}
		sb.WriteFile(filepath.Join(vendor, name, "SKILL.md"), "---\nname: "+name+"\n---\n# New\n")
	}
	return sb, vendor
}

// checkGlobalRecords checks that a, b and c are all still recorded and that
// the record of a describes the copy just installed.
func checkGlobalRecords(t *testing.T, sb *testutil.Sandbox) {
	t.Helper()
	store := install.LoadMetadataOrNew(sb.SourcePath)
	for _, name := range []string{"a", "b", "c"} {
		if store.Get(name) == nil {
			t.Errorf("lost the record of %s", name)
		}
	}
	hashes, err := install.ComputeFileHashes(filepath.Join(sb.SourcePath, "a"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if entry := store.Get("a"); entry != nil && !maps.Equal(entry.FileHashes, hashes) {
		t.Error("the record of a describes the copy it replaced")
	}
}

// In global mode the records are the list of skills to install, so an install
// that leaves some out must keep theirs.
func TestInstallGlobal_FromConfig_InterruptKeepsRecords(t *testing.T) {
	sb, vendor := globalSkillsToReinstall(t)
	interruptInstall(t, sb, sb.Root, "-g", filepath.Join(vendor, "b", "asset"))
	checkGlobalRecords(t, sb)

	// Nor does installing something else drop them.
	other := filepath.Join(sb.Root, "other")
	sb.WriteFile(filepath.Join(other, "SKILL.md"), "---\nname: other\n---\n# Skill\n")
	sb.RunCLI("install", other, "-g").AssertSuccess(t)
	checkGlobalRecords(t, sb)
}

// A process stopped while it clones saves nothing on its way out.
func TestInstallGlobal_FromConfig_KilledCloneKeepsRecords(t *testing.T) {
	sb, _ := globalSkillsToReinstall(t)
	store := install.LoadMetadataOrNew(sb.SourcePath)
	store.Get("c").Source = "https://example.invalid/c.git" // cloned before a and b are copied
	if err := store.Save(sb.SourcePath); err != nil {
		t.Fatal(err)
	}
	git := filepath.Join(sb.Root, "bin", "git")
	sb.WriteFile(git, "#!/bin/sh\nkill -9 $PPID\n")
	if err := os.Chmod(git, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), sb.BinaryPath, "install", "-g")
	cmd.Env = append(os.Environ(), "HOME="+sb.Home, "SKILLSHARE_CONFIG="+sb.ConfigPath, "PATH="+filepath.Dir(git)+":"+os.Getenv("PATH"))
	if output, err := cmd.CombinedOutput(); cmd.ProcessState.Exited() {
		t.Fatalf("not killed: %v, output: %s", err, output)
	}

	other := filepath.Join(sb.Root, "other")
	sb.WriteFile(filepath.Join(other, "SKILL.md"), "---\nname: other\n---\n# Skill\n")
	sb.RunCLI("install", other, "-g").AssertSuccess(t)

	if got := install.LoadMetadataOrNew(sb.SourcePath).List(); !slices.Equal(got, []string{"a", "b", "c", "other"}) {
		t.Errorf("records = %v, want a, b, c and other", got)
	}
}

func TestInstallGlobal_FromConfig_FailedSourceKeepsRecord(t *testing.T) {
	sb, vendor := globalSkillsToReinstall(t)
	away := vendor + "-away"
	if err := os.Rename(filepath.Join(vendor, "c"), away); err != nil {
		t.Fatal(err)
	}
	// Dropping a record without a source makes reconcile write the store.
	store := install.LoadMetadataOrNew(sb.SourcePath)
	store.Set("sourceless", &install.MetadataEntry{})
	if err := store.Save(sb.SourcePath); err != nil {
		t.Fatal(err)
	}
	sb.RunCLI("install", "-g").AssertOutputContains(t, "failed")
	checkGlobalRecords(t, sb)

	// Once the source is back, the same command installs it.
	if err := os.Rename(away, filepath.Join(vendor, "c")); err != nil {
		t.Fatal(err)
	}
	sb.RunCLI("install", "-g").AssertSuccess(t)
	if !sb.FileExists(filepath.Join(sb.SourcePath, "c", "SKILL.md")) {
		t.Error("c was not installed once its source was back")
	}
}

// A preview ends like the install it stands for, in global mode too.
func TestInstallGlobal_FromConfig_DryRunFailsWhenEverySourceIsGone(t *testing.T) {
	sb, vendor := globalSkillsToReinstall(t)
	if err := os.RemoveAll(vendor); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"install", "-g", "--dry-run"}, {"install", "-g"}} {
		sb.RunCLI(args...).AssertFailure(t)
	}
}

// projectSkillsToReinstall installs a, b and c in project mode, then deletes
// their folders. It returns the project root and its config file.
func projectSkillsToReinstall(t *testing.T) (sb *testutil.Sandbox, root, configFile string) {
	t.Helper()
	sb = testutil.NewSandbox(t)
	t.Cleanup(sb.Cleanup)
	root = sb.SetupProjectDir("claude")
	declared := "targets: [claude]\nskills:\n"
	names := []string{"a", "b", "c"}
	for _, name := range names {
		sb.WriteFile(filepath.Join(root, "vendor", name, "SKILL.md"), "---\nname: "+name+"\n---\n# Skill\n")
		declared += "  - name: " + name + "\n    source: ./vendor/" + name + "\n"
	}
	configFile = filepath.Join(root, ".skillshare", "config.yaml")
	sb.WriteFile(configFile, declared)
	sb.RunCLIInDir(root, "install", "-p").AssertSuccess(t)
	for _, name := range names {
		if err := os.RemoveAll(filepath.Join(root, ".skillshare", "skills", name)); err != nil {
			t.Fatal(err)
		}
	}
	return sb, root, configFile
}

// The project config is shared, so skills a reinstall left out must stay
// declared.
func TestInstallProject_FromConfig_InterruptKeepsConfig(t *testing.T) {
	sb, root, configFile := projectSkillsToReinstall(t)
	interruptInstall(t, sb, root, "-p", filepath.Join(root, "vendor", "b", "asset"))
	if got := sb.ReadFile(configFile); !strings.Contains(got, "name: c") {
		t.Errorf("config lost c:\n%s", got)
	}
}

func TestInstallProject_FromConfig_FailedSourceKeepsConfig(t *testing.T) {
	sb, root, configFile := projectSkillsToReinstall(t)
	if err := os.RemoveAll(filepath.Join(root, "vendor", "c")); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(root, "install", "-p").AssertOutputContains(t, "1 failed")
	if got := sb.ReadFile(configFile); !strings.Contains(got, "name: c") {
		t.Errorf("config lost c:\n%s", got)
	}
}

func TestInstallProject_FromConfig_UnreachableRepoKeepsConfig(t *testing.T) {
	sb, root, configFile := projectSkillsToReinstall(t)
	remote := testutil.SetupBareRemoteRepo(t, sb.Root)
	testutil.SeedRemoteBranch(t, sb.Root, remote, "main", map[string]string{"s/SKILL.md": "---\nname: s\n---\n# Skill\n"})
	sb.WriteFile(configFile, sb.ReadFile(configFile)+"  - name: _team\n    source: file://"+remote+"\n    tracked: true\n")
	sb.RunCLIInDir(root, "install", "-p").AssertSuccess(t)
	skills := filepath.Join(root, ".skillshare", "skills")
	for _, dir := range []string{remote, filepath.Join(skills, "_team"), filepath.Join(skills, "a")} {
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
	}
	sb.RunCLIInDir(root, "install", "-p").AssertOutputContains(t, "1 failed")
	if got := sb.ReadFile(configFile); !strings.Contains(got, "name: _team") || !strings.Contains(got, "tracked: true") {
		t.Errorf("config lost _team:\n%s", got)
	}
}

// Installing or moving another skill must not drop those still to install.
func TestInstallFromConfig_LaterCommandsKeepFailedSkill(t *testing.T) {
	for _, mode := range []string{"-g", "-p"} {
		for _, later := range []string{"install", "move"} {
			t.Run(mode+"_"+later, func(t *testing.T) {
				var sb *testutil.Sandbox
				var root, vendor, list string
				if mode == "-g" {
					sb, vendor = globalSkillsToReinstall(t)
					root, list = sb.Root, filepath.Join(sb.SourcePath, install.MetadataFileName)
				} else {
					sb, root, list = projectSkillsToReinstall(t)
					vendor = filepath.Join(root, "vendor")
				}
				// Nothing can be installed, so no reconcile runs either.
				away := vendor + "-away"
				if err := os.Rename(vendor, away); err != nil {
					t.Fatal(err)
				}
				sb.RunCLIInDir(root, "install", mode)
				sb.WriteFile(filepath.Join(root, "other", "SKILL.md"), "---\nname: other\n---\n# Skill\n")
				sb.RunCLIInDir(root, "install", filepath.Join(root, "other"), mode).AssertSuccess(t)
				if later == "move" {
					sb.RunCLIInDir(root, "move", "other", "moved", mode).AssertSuccess(t)
				}
				got := sb.ReadFile(list)
				for _, name := range []string{"a", "b", "c"} {
					if !strings.Contains(got, filepath.Join("vendor", name)) {
						t.Errorf("lost %s:\n%s", name, got)
					}
				}
			})
		}
	}
}

func TestInstallProject_Frozen_FailedSkillKeepsRecord(t *testing.T) {
	sb, root, configFile := projectSkillsToReinstall(t)
	before := sb.ReadFile(configFile)
	if err := os.RemoveAll(filepath.Join(root, "vendor", "c")); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(root, "install", "-p", "--frozen").AssertFailure(t)
	store := install.LoadMetadataOrNew(filepath.Join(root, ".skillshare", "skills"))
	if !store.Has("a") || !store.Has("c") {
		t.Errorf("records = %v, want a and c", store.List())
	}
	if after := sb.ReadFile(configFile); after != before {
		t.Errorf("config changed:\n%s", after)
	}
}

// interruptInstall interrupts an install from config while it copies pipe.
func interruptInstall(t *testing.T, sb *testutil.Sandbox, dir, mode, pipe string) {
	t.Helper()
	if err := syscall.Mkfifo(pipe, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, sb.BinaryPath, "install", mode)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HOME="+sb.Home, "SKILLSHARE_CONFIG="+sb.ConfigPath, "PWD="+dir)
	var output strings.Builder
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	for {
		writer, err := os.OpenFile(pipe, os.O_WRONLY|syscall.O_NONBLOCK, 0)
		if err == nil {
			_ = cmd.Process.Signal(os.Interrupt)
			time.Sleep(100 * time.Millisecond)
			writer.Close()
			break
		}
		if ctx.Err() != nil {
			_ = cmd.Wait()
			t.Fatalf("copy never started: %s", output.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := cmd.Wait(); err == nil || !strings.Contains(output.String(), "install interrupted") {
		t.Fatalf("exit: %v, output: %s", err, output.String())
	}
}
