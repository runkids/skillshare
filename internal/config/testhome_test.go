package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/testutil"
)

// setHome points the user home at dir. Windows reads USERPROFILE, not HOME.
func setHome(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	// ~/.config moves with HOME only while XDG_CONFIG_HOME, which CI runners may set, is unset.
	t.Setenv("XDG_CONFIG_HOME", "")
}

// TestMain keeps the developer's own tool folders out of the tests: these variables, and
// a machine-wide Crush config, would move targets. testutil unsets the tools' folder variables.
func TestMain(m *testing.M) {
	for _, env := range []string{"CRUSH_SKILLS_DIR", "CRUSH_GLOBAL_CONFIG", "CRUSH_GLOBAL_DATA"} {
		os.Unsetenv(env)
	}
	crushSystemConfig = filepath.Join(os.TempDir(), "skillshare-test-no-crush", "crush.json")
	os.Exit(m.Run())
}

// absPath gives a slash-form fixture path the volume it needs to be absolute
// on Windows.
func absPath(p string) string {
	return filepath.VolumeName(os.TempDir()) + filepath.FromSlash(p)
}

// A variable missing from testutil's list would let tests write to a developer's own files.
func TestToolConfigDirs_AreUnsetForTests(t *testing.T) {
	for name, rule := range toolConfigDirs {
		if !slices.Contains(testutil.ToolFolderEnv, rule.env) {
			t.Errorf("%s: add %s to testutil.ToolFolderEnv", name, rule.env)
		}
	}
}
