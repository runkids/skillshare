package sync

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestFindLegacyTargetEntry_InPlaceSkipsSkillRead(t *testing.T) {
	target := t.TempDir()
	skill := createTempSkill(t, t.TempDir(), "notes", "notes")
	if err := os.Mkdir(filepath.Join(target, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := &Manifest{Managed: map[string]string{"notes": "sum"}, Naming: map[string]string{"notes": "flat"}}
	fd, err := unix.InotifyInit1(unix.IN_NONBLOCK)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)
	if _, err := unix.InotifyAddWatch(fd, filepath.Join(skill.SourcePath, "SKILL.md"), unix.IN_ACCESS); err != nil {
		t.Fatal(err)
	}
	resolved := ResolvedTargetSkill{Skill: skill, TargetName: "notes"}
	if legacy, err := findLegacyTargetEntry("copy", target, resolved, nil, manifest); err != nil || legacy.name != "" {
		t.Fatalf("unexpected legacy entry %v, err %v", legacy, err)
	}
	if n, err := unix.Read(fd, make([]byte, 4096)); n > 0 {
		t.Fatal("legacy lookup read SKILL.md for an in-place skill")
	} else if err != unix.EAGAIN {
		t.Fatalf("watch read: %v", err)
	}
}
