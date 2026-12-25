//go:build !online && !windows

package integration

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

// In global mode the records are the list of skills to install, so an
// interrupted install must keep those of the skills it left out.
func TestInstallGlobal_FromConfig_InterruptKeepsRecords(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	vendor := filepath.Join(sb.Root, "vendor")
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

	interruptInstall(t, sb, sb.Root, "-g", filepath.Join(vendor, "b", "asset"))

	store := install.LoadMetadataOrNew(sb.SourcePath)
	for _, name := range names {
		if store.Get(name) == nil {
			t.Errorf("lost the record of %s", name)
		}
	}
	if entry := store.Get("a"); entry != nil && entry.LocallyModified(filepath.Join(sb.SourcePath, "a"), nil) {
		t.Error("the record of a describes the copy it replaced")
	}
}

// The project config is shared, so skills an interrupted reinstall left out
// must stay declared.
func TestInstallProject_FromConfig_InterruptKeepsConfig(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	declared := "targets: [claude]\nskills:\n"
	for _, name := range []string{"a", "b", "c"} {
		sb.WriteFile(filepath.Join(root, "vendor", name, "SKILL.md"), "---\nname: "+name+"\n---\n# Skill\n")
		declared += "  - name: " + name + "\n    source: ./vendor/" + name + "\n"
	}
	configFile := filepath.Join(root, ".skillshare", "config.yaml")
	sb.WriteFile(configFile, declared)
	sb.RunCLIInDir(root, "install", "-p").AssertSuccess(t)
	for _, name := range []string{"a", "b", "c"} {
		if err := os.RemoveAll(filepath.Join(root, ".skillshare", "skills", name)); err != nil {
			t.Fatal(err)
		}
	}

	interruptInstall(t, sb, root, "-p", filepath.Join(root, "vendor", "b", "asset"))

	if got := sb.ReadFile(configFile); !strings.Contains(got, "name: c") {
		t.Errorf("config lost c:\n%s", got)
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
