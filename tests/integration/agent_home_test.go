//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/testutil"
)

// A config written before the variable was followed names the default folder. Sync moves to
// the folder Claude reads and leaves what is in the old one.
func TestSync_ClaudeFollowsConfigDirVariable(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("review", map[string]string{"SKILL.md": "---\nname: review\ndescription: Folder variable\n---\n# Review\n"})
	old := filepath.Join(sb.Home, ".claude", "skills")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    skills:\n      path: " + old + "\n")
	sb.RunCLI("sync", "-g").AssertSuccess(t)
	moved := filepath.Join(sb.Home, ".config", "claude")
	if err := os.MkdirAll(moved, 0755); err != nil {
		t.Fatal(err)
	}

	sb.RunCLIEnv(map[string]string{"CLAUDE_CONFIG_DIR": moved}, "sync", "-g").AssertSuccess(t)

	for _, dir := range []string{filepath.Join(moved, "skills"), old} {
		if !sb.FileExists(filepath.Join(dir, "review", "SKILL.md")) {
			t.Errorf("%s has no review skill", dir)
		}
	}
}
