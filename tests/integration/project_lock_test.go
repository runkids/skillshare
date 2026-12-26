//go:build !online

package integration

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/projects"
	"skillshare/internal/testutil"
)

// setupRecordedProject is a project with an installed skill, an installed skill
// in the trash, a linked folder and an installed agent.
func setupRecordedProject(t *testing.T, sb *testutil.Sandbox) string {
	t.Helper()
	root := sb.SetupProjectDir("claude")
	for _, name := range []string{"alpha", "gone"} {
		writeSkill(t, root, "src/"+name, name, "Notes")
		sb.RunCLIInDir(root, "install", "./src/"+name, "-p").AssertSuccess(t)
	}
	sb.RunCLIInDir(root, "uninstall", "gone", "-p", "--force").AssertSuccess(t)
	writeSkill(t, root, "linked/own", "own", "Notes")
	sb.RunCLIInDir(root, "link", "./linked", "--name", "box", "-p").AssertSuccess(t)
	agents := filepath.Join(root, ".skillshare", "agents")
	sb.WriteFile(filepath.Join(agents, "helper.md"), "---\nname: helper\n---\n")
	return root
}

// Commands that change install records wait for each other in a project, and a
// preview does not.
func TestProjectLock_CommandsThatChangeRecordsWait(t *testing.T) {
	for _, tc := range []struct {
		args    []string
		preview bool // has --dry-run
	}{
		{[]string{"uninstall", "alpha", "--force"}, true},
		{[]string{"uninstall", "agents", "helper", "--force"}, true},
		{[]string{"update", "alpha"}, true},
		{[]string{"update", "agents", "--all"}, true},
		{[]string{"move", "alpha", "grp"}, true},
		{[]string{"trash", "restore", "gone"}, false},
		{[]string{"unlink", "box"}, false},
		{[]string{"link", "./src", "--name", "more"}, false},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := setupRecordedProject(t, sb)
			release, err := projects.LockConfig(context.Background(), config.ProjectConfigPath(root))
			if err != nil {
				t.Fatal(err)
			}
			defer release()
			args := append(tc.args, "-p")
			if tc.preview {
				sb.RunCLIInDir(root, append(args, "--dry-run")...).AssertSuccess(t)
			}
			done := make(chan *testutil.Result, 1)
			go func() { done <- sb.RunCLIInDir(root, args...) }()
			select {
			case result := <-done:
				t.Fatalf("ran while another command changed the project: %+v", result)
			case <-time.After(300 * time.Millisecond):
			}
			release()
			(<-done).AssertSuccess(t)
		})
	}
}

// An install that finishes while uninstall asks for confirmation keeps its
// record and its config entry.
func TestProjectLock_InstallDuringTheUninstallPromptIsKept(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	for _, name := range []string{"alpha", "beta"} {
		writeSkill(t, root, "src/"+name, name, "Notes")
	}
	sb.RunCLIInDir(root, "install", "./src/alpha", "-p").AssertSuccess(t)
	uninstall := exec.Command(sb.BinaryPath, "uninstall", "alpha", "-p")
	uninstall.Dir = root
	output := &projectPromptCapture{ready: make(chan struct{})}
	uninstall.Stdout, uninstall.Stderr = output, output
	input, err := uninstall.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := uninstall.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = uninstall.Process.Kill() })
	select {
	case <-output.ready:
	case <-time.After(10 * time.Second):
		t.Fatal("uninstall never asked:", output)
	}

	installed := make(chan *testutil.Result, 1)
	go func() { installed <- sb.RunCLIInDir(root, "install", "./src/beta", "-p") }()
	time.Sleep(500 * time.Millisecond) // long enough to finish when nothing holds it back
	if _, err := input.Write([]byte("y\n")); err != nil {
		t.Fatal(err)
	}
	if err := uninstall.Wait(); err != nil {
		t.Fatalf("uninstall: %v\n%s", err, output)
	}
	(<-installed).AssertSuccess(t)

	raw, err := os.ReadFile(config.ProjectConfigPath(root))
	if err != nil {
		t.Fatal(err)
	}
	if cfg := string(raw); !strings.Contains(cfg, "beta") || strings.Contains(cfg, "alpha") {
		t.Errorf("config = %s, want beta only", cfg)
	}
}
