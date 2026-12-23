package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/sourcewalk"
)

func leftoverCheck(t *testing.T, dirs ...string) *doctorResult {
	t.Helper()
	source := t.TempDir()
	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(source, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	result := &doctorResult{}
	checkLeftovers(source, sourcewalk.Options{}, true, result)
	return result
}

func TestCheckLeftovers_SilentWithoutLeftovers(t *testing.T) {
	if result := leftoverCheck(t, "notes"); len(result.checks) != 0 || result.warnings != 0 {
		t.Errorf("checks = %+v", result.checks)
	}
}

func TestCheckLeftovers_SuggestsUninstall(t *testing.T) {
	result := leftoverCheck(t, "group/notes", "group/.skillshare-notes.old.dnrfdebdvb94", ".skillshare-clone-dnrfdebdvb94")

	want := "skillshare uninstall .skillshare-clone-dnrfdebdvb94 group/.skillshare-notes.old.dnrfdebdvb94 --project"
	if len(result.checks) != 1 || strings.Join(result.checks[0].Suggestions, "\n") != want {
		t.Errorf("checks = %+v, want suggestion %q", result.checks, want)
	}
}

// Trashing the only copy of a skill is the wrong advice.
func TestCheckLeftovers_OnlyCopyIsNotOfferedForRemoval(t *testing.T) {
	result := leftoverCheck(t, "group/.skillshare-notes.old.dnrfdebdvb94")

	want := "Rename group/.skillshare-notes.old.dnrfdebdvb94 to group/notes to get the skill back"
	if len(result.checks) != 1 || strings.Join(result.checks[0].Suggestions, "\n") != want {
		t.Errorf("checks = %+v, want suggestion %q", result.checks, want)
	}
}
