package opencode

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Version asks an OpenCode CLI for its version, in the environment env (nil for this
// process's own). ConfigKey reads the answer.
func Version(bin string, env []string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	path, err := exec.LookPath(bin)
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" && strings.EqualFold(filepath.Ext(path), ".cmd") {
		path, err = npmExecutable(path)
		if err != nil {
			return "", err
		}
	}
	cmd := exec.CommandContext(ctx, path, "--version")
	cmd.Env = env
	cmd.WaitDelay = 100 * time.Millisecond
	output, err := cmd.Output()
	if ctx.Err() != nil {
		return "", errors.New("OpenCode did not report its version in time")
	}
	return string(output), err
}
