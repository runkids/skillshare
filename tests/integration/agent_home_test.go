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

// The added line names the folder sync uses, not the default the variable moves.
func TestTargetAdd_NamesTheVariablesFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	moved, own := filepath.Join(sb.Home, "cc"), filepath.Join(sb.Home, ".claude", "skills")
	for _, dir := range []string{moved, own} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	result := sb.RunCLIEnv(map[string]string{"CLAUDE_CONFIG_DIR": moved}, "target", "add", "claude", own, "-g")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Added target claude -> ~/cc/skills")
}

// Before the variable was followed, a link from the folder Claude reads to the one sync
// filled made the skills show up. In symlink mode that link still counts as in place.
func TestSync_SymlinkModeKeepsALinkBetweenTheFolders(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("review", map[string]string{"SKILL.md": "---\nname: review\ndescription: Folder variable\n---\n# Review\n"})
	old, moved := filepath.Join(sb.Home, ".claude", "skills"), filepath.Join(sb.Home, "cc", "skills")
	sb.WriteConfig("source: " + sb.SourcePath + "\nmode: symlink\ntargets:\n  claude: {}\n")
	sb.RunCLI("sync", "-g").AssertSuccess(t)
	if err := os.MkdirAll(filepath.Dir(moved), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(old, moved); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"CLAUDE_CONFIG_DIR": filepath.Dir(moved)}

	sb.RunCLIEnv(env, "sync", "-g").AssertSuccess(t)

	if dest, err := os.Readlink(moved); err != nil || dest != old {
		t.Errorf("the link leads to %q (%v), want %q", dest, err, old)
	}
	sb.RunCLIEnv(env, "diff", "-g").AssertOutputNotContains(t, "different location")
	sb.RunCLIEnv(env, "doctor", "-g").AssertOutputNotContains(t, "wrong location")
}
