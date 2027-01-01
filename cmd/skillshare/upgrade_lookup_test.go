package main

import (
	"errors"
	"testing"

	versionpkg "skillshare/internal/version"
)

func TestUpgradeCLIBinaryFailsWhenTheLookupFails(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	oldVersion, oldPath, oldFetch := version, upgradeExecPath, fetchLatestVersion
	t.Cleanup(func() { version, upgradeExecPath, fetchLatestVersion = oldVersion, oldPath, oldFetch })
	version = "1.0.0"
	binary := t.TempDir() + "/skillshare"
	upgradeExecPath = func() (string, error) { return binary, nil }
	offline := errors.New("network error")
	fetchLatestVersion = func(versionpkg.InstallMethod) (string, error) { return "", offline }

	var err error
	captureStdout(t, func() { _, err = upgradeCLIBinary(false, true) })
	if !errors.Is(err, offline) {
		t.Fatalf("upgradeCLIBinary error = %v, want the lookup failure", err)
	}
}
