package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/sync"
	"skillshare/internal/testutil"
)

func TestBackupFilesRestoreConfigGitExclude(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Join(sb.Home, "app")
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Skipf("git init: %v %s", err, out)
	}
	dir := filepath.Join(root, ".claude", "skills")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, sync.ManifestFile), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	current := "source: " + sb.SourcePath + "\nprojects:\n  " + root + ":\n    targets: [claude]\n    skills: {}\n    git_exclude: false\n"
	sb.WriteConfig(current)
	if err := sync.BackupContent(sb.ConfigPath, []byte(strings.Replace(current, "git_exclude: false", "git_exclude: true", 1)), sync.BackupReasonEdit); err != nil {
		t.Fatal(err)
	}
	versions, err := sync.FileBackupVersions(sb.ConfigPath)
	if err != nil || len(versions) != 1 {
		t.Fatalf("versions: %v, %v", versions, err)
	}
	if err := backupFilesRestore(nil, sb.ConfigPath, versions[0].ID, false, false); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, ".git", "info", "exclude"))
	if err != nil || !strings.Contains(string(got), "/.claude/skills/"+sync.ManifestFile) {
		t.Fatalf("exclude after restore: %q, %v", got, err)
	}
}
