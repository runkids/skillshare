package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/projects"
)

func TestLockProjectInstall_SaysItWaitsAndGivesUp(t *testing.T) {
	defer func(wait time.Duration) { projectInstallWait = wait }(projectInstallWait)
	projectInstallWait = 50 * time.Millisecond
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	held, err := projects.LockConfig(context.Background(), config.ProjectConfigPath(root))
	if err != nil {
		t.Fatal(err)
	}
	defer held()

	out := captureStdout(t, func() { _, _, err = lockProjectInstall(root) })

	if !strings.Contains(out, "Waiting for another install") {
		t.Errorf("printed %q, want it to say why nothing happens", out)
	}
	if err == nil || !strings.Contains(err.Error(), "another skillshare process is still installing into this project") {
		t.Errorf("err = %v, want it to name the other install", err)
	}
}

// Without a home folder the state directory is a relative path, so the lock
// would end up among the project's own files.
func TestLockProjectInstall_LeavesNoLockInTheProject(t *testing.T) {
	for _, name := range []string{"HOME", "USERPROFILE", "LOCALAPPDATA", "XDG_STATE_HOME"} {
		t.Setenv(name, "")
	}
	root := t.TempDir()
	t.Chdir(root)

	release, warning, err := lockProjectInstall(root)

	if err != nil || warning == "" {
		t.Fatalf("warning = %q, err = %v, want a warning only", warning, err)
	}
	release()
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Errorf("left in the project: %v, %v", entries, err)
	}
}
