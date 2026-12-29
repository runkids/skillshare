package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
)

func TestDetachSkillsTarget_ReadOnlyTargetPreservesSource(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("POSIX directory write permissions are bypassed on Windows or as root")
	}

	root := t.TempDir()
	source := filepath.Join(root, "source")
	skillDir := filepath.Join(source, "alpha")
	target := filepath.Join(root, "target")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}

	const want = "---\nname: alpha\n---\n# Important skill\n"
	srcFile := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(srcFile, []byte(want), 0644); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(target, "alpha")
	if err := os.Symlink(skillDir, linkPath); err != nil {
		t.Fatal(err)
	}

	if err := os.Chmod(target, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(target, 0755) })

	if _, err := ssync.DetachSkillsTarget(target, ssync.DetachOptions{Source: source}); err == nil {
		t.Fatal("DetachSkillsTarget on read-only target returned nil, want error")
	}

	got, err := os.ReadFile(srcFile)
	if err != nil {
		t.Fatalf("read source file: %v", err)
	}
	if string(got) != want {
		t.Fatalf("source skill file was corrupted: got %q, want %q", got, want)
	}
	if info, err := os.Lstat(linkPath); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink should remain when removal fails: info=%v err=%v", info, err)
	}
}

func TestUnlinkTarget_ReadOnlyManifestPreservesSource(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("POSIX directory write permissions are bypassed on Windows or as root")
	}

	root := t.TempDir()
	source := filepath.Join(root, "source")
	skillDir := filepath.Join(source, "alpha")
	target := filepath.Join(root, "target")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}

	const want = "---\nname: alpha\n---\n# Important skill\n"
	srcFile := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(srcFile, []byte(want), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, ssync.ManifestFile), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(skillDir, filepath.Join(target, "alpha")); err != nil {
		t.Fatal(err)
	}

	if err := os.Chmod(target, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(target, 0755) })

	cfgTarget := config.TargetConfig{Path: target, Mode: "merge"}
	if _, err := unlinkTarget(cfgTarget, source, false); err == nil {
		t.Fatal("unlinkTarget on read-only target returned nil, want error")
	}

	got, err := os.ReadFile(srcFile)
	if err != nil {
		t.Fatalf("read source file: %v", err)
	}
	if string(got) != want {
		t.Fatalf("source skill file was corrupted: got %q, want %q", got, want)
	}
}
