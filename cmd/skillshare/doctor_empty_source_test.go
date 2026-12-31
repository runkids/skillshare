package main

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
)

// Only a merge sync removes links, and never a hidden one it did not make, so
// doctor must not offer --force for the others.
func TestDoctor_EmptySourceFolderByMode(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	for name, dir := range map[string]string{"gone.md": source, ".hidden": t.TempDir()} {
		if err := os.Symlink(filepath.Join(dir, name), filepath.Join(target, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	for mode, want := range map[string][2]int{"": {1, 1}, "copy": {2, 0}} {
		errs, warns := extraTargetFindings(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{Path: target, Mode: mode}, source, target, "", nil)
		if got := [2]int{len(errs), len(warns)}; got != want {
			t.Errorf("extras, mode %q: errors %q, warnings %q", mode, errs, warns)
		}
	}
	for mode, want := range map[string]string{
		"merge": "Agent target claude: kept 1 agent from " + source + ", which is empty: if its drive is not connected, connect it and sync again; if you deleted the agents on purpose, sync agents with --force to remove them here too",
		"copy":  "Agent target claude: [copy] 0/0 linked, 1 broken",
	} {
		result := &doctorResult{}
		checkAgentTargetInline("claude", "", config.TargetConfig{Agents: &config.ResourceTargetConfig{Path: target, Mode: mode}}, nil, source, nil, result, func(_, _, _ string) {})
		if len(result.checks) != 1 || result.checks[0].Message != want {
			t.Errorf("agents, mode %s: %+v", mode, result.checks)
		}
	}
}

// diff leaves flattened targets out, so doctor said OK while sync skipped a link.
func TestDoctor_FlattenedExtraWithTheUsersLinkIsNotOK(t *testing.T) {
	source, target, other := t.TempDir(), t.TempDir(), t.TempDir()
	writeTestFile(t, filepath.Join(source, "sub"), "a.md", "# A")
	writeTestFile(t, other, "own.md", "# Own")
	link := filepath.Join(target, "a.md")
	for dest, want := range map[string]int{filepath.Join(other, "own.md"): 1, filepath.Join(source, "sub", "a.md"): 0} {
		os.Remove(link)
		if err := os.Symlink(dest, link); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		_, warns := extraTargetFindings(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{Path: target, Flatten: true}, source, target, "", nil)
		if len(warns) != want {
			t.Errorf("link to %s: warnings %q, want %d", dest, warns, want)
		}
	}
}

// Sync never makes the folder of a target with no files, so doctor must not ask for it.
func TestDoctor_FlattenedExtraWithoutFilesIsOK(t *testing.T) {
	target := config.ExtraTargetConfig{Path: filepath.Join(t.TempDir(), "missing"), Flatten: true}
	if _, warns := extraTargetFindings(config.ExtraConfig{Name: "rules"}, target, t.TempDir(), target.Path, "", nil); len(warns) != 0 {
		t.Errorf("warnings %q, want none", warns)
	}
}

// Extras that share a folder see the same leftover, and only the first removes it.
func TestDoctor_ExtrasSharingAFolderReportARemovalOnce(t *testing.T) {
	target, previewed := t.TempDir(), map[string]bool{}
	warnings := 0
	for _, name := range []string{"a", "b"} {
		source := t.TempDir()
		writeTestFile(t, filepath.Join(source, "sub"), name+".md", name)
		writeTestFile(t, filepath.Join(target, "sub"), "unrelated.md", "")
		if err := os.Symlink(filepath.Join(source, "sub", name+".md"), filepath.Join(target, "sub", name+".md")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		if name == "a" {
			if err := os.Symlink(filepath.Join(source, "sub", "drop.md"), filepath.Join(target, "sub", "drop.md")); err != nil {
				t.Fatal(err)
			}
		}
		_, warns := extraTargetFindings(config.ExtraConfig{Name: name}, config.ExtraTargetConfig{Path: target}, source, target, "", previewed)
		warnings += len(warns)
	}
	if warnings != 1 {
		t.Errorf("got %d warnings, want 1", warnings)
	}
}
