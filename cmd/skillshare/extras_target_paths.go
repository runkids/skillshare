package main

import (
	"path/filepath"
	"runtime"
	"syscall"

	"skillshare/internal/config"
)

func canonicalExtraTargetPath(mode runMode, cwd, path string) string {
	if path == "" {
		return ""
	}
	if mode == modeProject {
		return filepath.Clean(resolveProjectPath(cwd, path))
	}
	if abs, err := storedExtraTargetPath(mode, path); err == nil {
		return abs
	}
	return filepath.Clean(config.ExpandPath(path))
}

func storedExtraTargetPath(mode runMode, path string) (string, error) {
	if mode == modeProject || path == "" {
		return path, nil
	}
	path = config.ExpandPath(path)
	if runtime.GOOS == "windows" || filepath.IsAbs(path) {
		return filepath.Abs(path)
	}
	// os.Getwd may preserve a symlink in PWD, making .. select the wrong parent.
	dir, err := syscall.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, path), nil
}

func extraTargetPathMatches(mode runMode, cwd, left, right string) bool {
	return canonicalExtraTargetPath(mode, cwd, left) == canonicalExtraTargetPath(mode, cwd, right)
}
