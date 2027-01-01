//go:build !online

package integration

import (
	"path/filepath"
	"testing"

	"skillshare/internal/testutil"
)

func TestFreebuffTarget(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.RunCLI("init", "--no-copy", "--no-git", "--no-skill", "--targets", "freebuff", "-g").AssertSuccess(t)
	sb.CreateSkill("plain", map[string]string{"SKILL.md": "---\nname: plain\ndescription: Example\n---\n# Plain"})
	sb.RunCLI("sync", "-g").AssertSuccess(t)
	if !sb.IsSymlink(filepath.Join(sb.Home, ".agents", "skills", "plain")) {
		t.Error("expected Freebuff skill in ~/.agents/skills")
	}
	if sb.FileExists(filepath.Join(sb.Home, ".claude", "skills", "plain")) {
		t.Error("Freebuff should not write to the secondary scan directory")
	}

	root := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(root, "target", "add", "freebuff", "-p").AssertSuccess(t)
	sb.RunCLIInDir(root, "target", "freebuff", "-p").AssertOutputContains(t, filepath.Join(".agents", "skills"))
}
