package main

import (
	"path/filepath"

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
	return filepath.Abs(config.ExpandPath(path))
}

func extraTargetPathMatches(mode runMode, cwd, left, right string) bool {
	return canonicalExtraTargetPath(mode, cwd, left) == canonicalExtraTargetPath(mode, cwd, right)
}
