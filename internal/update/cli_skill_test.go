package update

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
)

func TestFindCLISkillsLeavesLinkedCheckoutsAlone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake CLI is a shell script")
	}
	src, checkout, bin := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := os.WriteFile(filepath.Join(bin, "rex"), []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", checkout).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if err := os.Symlink(checkout, filepath.Join(src, "mine")); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(checkout, "rex"), filepath.Join(src, "tools", "rex")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: rex\n---\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	follow := sourcewalk.NewFollow(src, nil)
	found, err := FindCLISkills(src, install.LoadMetadataOrNew(src), sourcewalk.Options{Follow: follow})
	if err != nil || len(found) != 1 || found[0].Path != "tools/rex" {
		t.Fatalf("found %+v, %v; want only tools/rex", found, err)
	}
}
