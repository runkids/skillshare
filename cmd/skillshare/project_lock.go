package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/projects"
	"skillshare/internal/ui"
)

// projectLockWait is long enough for another install to finish a slow clone.
var projectLockWait = time.Minute

const projectLockNote = "Waiting for another skillshare command to finish changing this project"

// lockProject takes projects.LockProject for a command, and says when it waits.
func lockProject(root string) (release func(), warning string, err error) {
	return lockProjectPath(config.ProjectConfigPath(root), func() { ui.Note(projectLockNote) })
}

func lockProjectPath(configPath string, onWait func()) (release func(), warning string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), projectLockWait)
	defer cancel()
	return projects.LockProject(ctx, configPath, onWait)
}

// lockProjectChange is lockProject for a command without a place for warnings
// in its --json output: there the wait and the warning go to stderr. A preview
// takes no lock, unless it regenerates a missing gitignored config.
func lockProjectChange(root string, dryRun, jsonOutput bool) (release func(), err error) {
	if dryRun && !regeneratesProjectConfig(root) {
		return func() {}, nil
	}
	note, warn := ui.Note, func(text string) { ui.Warning("%s", text) }
	if jsonOutput {
		note = func(text string) { fmt.Fprintln(os.Stderr, text) }
		warn = func(text string) { fmt.Fprintln(os.Stderr, "Warning: "+text) }
	}
	release, warning, err := lockProjectPath(config.ProjectConfigPath(root), func() { note(projectLockNote) })
	if err != nil {
		return nil, err
	}
	if warning != "" {
		warn(warning)
	}
	return release, nil
}

// logBusyAgentOp logs an agent command that gave up on the lock, before it
// knew which agents it would change.
func logBusyAgentOp(root, op string, start time.Time, cmdErr error) {
	e := oplog.NewEntry(op, statusFromErr(cmdErr), time.Since(start))
	e.Args = map[string]any{"resource_kind": "agent"}
	e.Message = cmdErr.Error()
	oplog.WriteWithLimit(config.ProjectConfigPath(root), oplog.OpsFile, e, logMaxEntries()) //nolint:errcheck
}
