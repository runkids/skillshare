package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateGitIgnore_NormalizesBackslashes(t *testing.T) {
	dir := t.TempDir()

	// Simulate Windows: filepath.Join("skills", "my-skill") → "skills\my-skill"
	entry := "skills\\my-skill"
	if err := UpdateGitIgnore(dir, entry); err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}

	got := string(content)
	if strings.Contains(got, `\`) {
		t.Errorf("gitignore contains backslash:\n%s", got)
	}
	if !strings.Contains(got, "skills/my-skill/") {
		t.Errorf("gitignore should contain skills/my-skill/, got:\n%s", got)
	}
}

func TestUpdateGitIgnore_CreatesFile(t *testing.T) {
	dir := t.TempDir()

	if err := UpdateGitIgnore(dir, "_team-skills"); err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(content)
	if !strings.Contains(got, gitignoreMarkerStart) {
		t.Error("expected marker start in .gitignore")
	}
	if !strings.Contains(got, gitignoreMarkerEnd) {
		t.Error("expected marker end in .gitignore")
	}
	if !strings.Contains(got, "_team-skills/") {
		t.Errorf("expected entry '_team-skills/' in .gitignore, got:\n%s", got)
	}
}

func TestUpdateGitIgnore_Idempotent(t *testing.T) {
	dir := t.TempDir()

	if err := UpdateGitIgnore(dir, "_team"); err != nil {
		t.Fatal(err)
	}
	if err := UpdateGitIgnore(dir, "_team"); err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	// Count occurrences of the entry
	count := strings.Count(string(content), "_team/")
	if count != 1 {
		t.Errorf("expected exactly 1 entry, got %d occurrences in:\n%s", count, string(content))
	}
}

func TestRemoveFromGitIgnore_NonExistent(t *testing.T) {
	dir := t.TempDir()
	// No .gitignore file exists
	removed, err := RemoveFromGitIgnore(dir, "something")
	if err != nil {
		t.Fatal(err)
	}
	if removed {
		t.Error("expected false when .gitignore doesn't exist")
	}
}

func TestRemoveFromGitIgnore_NotInBlock(t *testing.T) {
	dir := t.TempDir()
	// Create .gitignore with marker block but different entry
	if err := UpdateGitIgnore(dir, "_other-repo"); err != nil {
		t.Fatal(err)
	}

	removed, err := RemoveFromGitIgnore(dir, "_nonexistent")
	if err != nil {
		t.Fatal(err)
	}
	if removed {
		t.Error("expected false when entry is not in block")
	}
}

func TestGitignoreContains_Found(t *testing.T) {
	dir := t.TempDir()
	gi := filepath.Join(dir, ".gitignore")
	os.WriteFile(gi, []byte("node_modules/\n_team/\n"), 0644)

	found, err := GitignoreContains(gi, "_team/")
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Error("expected to find entry")
	}
}

func TestGitignoreContains_AnchoredEntry(t *testing.T) {
	gi := filepath.Join(t.TempDir(), ".gitignore")
	os.WriteFile(gi, []byte("/logs/\n/config.yaml\n"), 0644)

	found, err := GitignoreContains(gi, "config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Error("expected /config.yaml to count as config.yaml")
	}
}

// Older versions wrote unanchored entries; a leading slash names the same path.
func TestUpdateGitIgnore_AnchoredAndUnanchoredAreOneEntry(t *testing.T) {
	for _, tc := range []struct{ existing, add string }{
		{existing: "/logs/", add: "logs"},
		{existing: "logs/", add: "/logs"},
	} {
		t.Run(tc.existing, func(t *testing.T) {
			dir := t.TempDir()
			content := gitignoreMarkerStart + "\n" + tc.existing + "\n" + gitignoreMarkerEnd + "\n"
			os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(content), 0644)

			if err := UpdateGitIgnore(dir, tc.add); err != nil {
				t.Fatal(err)
			}
			if got, _ := os.ReadFile(filepath.Join(dir, ".gitignore")); string(got) != content {
				t.Errorf(".gitignore = %q; want it unchanged", got)
			}
		})
	}
}

func TestGitignoreContains_NotFound(t *testing.T) {
	dir := t.TempDir()
	gi := filepath.Join(dir, ".gitignore")
	os.WriteFile(gi, []byte("node_modules/\n"), 0644)

	found, err := GitignoreContains(gi, "_team/")
	if err != nil {
		t.Fatal(err)
	}
	if found {
		t.Error("expected not found")
	}
}

func TestGitignoreContains_NoFile(t *testing.T) {
	found, err := GitignoreContains(filepath.Join(t.TempDir(), ".gitignore"), "_team/")
	if err != nil {
		t.Fatal(err)
	}
	if found {
		t.Error("expected not found for non-existent file")
	}
}

func TestRemoveFromGitIgnore_NormalizesBackslashes(t *testing.T) {
	dir := t.TempDir()

	// First add with forward slashes
	if err := UpdateGitIgnore(dir, "skills/my-skill"); err != nil {
		t.Fatal(err)
	}

	// Remove with backslashes (simulating Windows)
	removed, err := RemoveFromGitIgnore(dir, "skills\\my-skill")
	if err != nil {
		t.Fatal(err)
	}
	if !removed {
		t.Error("expected entry to be removed")
	}

	content, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(content), "skills/my-skill") {
		t.Errorf("entry should have been removed, got:\n%s", string(content))
	}
}

// What a moved skill's line hid stays hidden, and nothing else becomes so.
func TestMoveGitIgnoreEntries_RenamesOnlyWhatWasIgnored(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("skills/own/\n"), 0644); err != nil { // the user's line
		t.Fatal(err)
	}
	if err := UpdateGitIgnoreBatch(dir, []string{"skills/a"}); err != nil {
		t.Fatal(err)
	}

	if err := MoveGitIgnoreEntries(dir, map[string]string{"skills/a": "skills/g/a", "skills/b": "skills/g/b", "skills/own": "skills/g/own"}); err != nil {
		t.Fatal(err)
	}

	for entry, want := range map[string]bool{"skills/a": false, "skills/g/a": true, "skills/g/b": false, "skills/own": true, "skills/g/own": false} {
		if got, err := GitignoreContains(filepath.Join(dir, ".gitignore"), entry); err != nil || got != want {
			t.Errorf("%s ignored = %v (%v), want %v", entry, got, err, want)
		}
	}
}

func TestMergeManagedGitignore(t *testing.T) {
	block := func(entries string) []byte {
		return []byte(gitignoreMarkerStart + "\n" + entries + gitignoreMarkerEnd + "\n")
	}
	base := block("_removed/\n")
	local := block("_shared/\n_one/\n")
	remote := block("_removed/\n_shared/\n_two/\n")
	merged, ok := MergeManagedGitignore(base, local, remote)
	if !ok || string(merged) != string(block("_shared/\n_one/\n_two/\n")) {
		t.Fatalf("expected unique additions and the removal to survive, got %q", merged)
	}
	for _, bad := range [][]byte{nil, []byte(gitignoreMarkerStart), append(local, local...)} {
		if _, ok := MergeManagedGitignore(base, bad, remote); ok {
			t.Errorf("unexpected merge for %q", bad)
		}
	}
}

func TestUpdateGitIgnoreLink_AnchoredWithoutTrailingSlash(t *testing.T) {
	dir := t.TempDir()

	if err := UpdateGitIgnoreLink(dir, "skills/_team"); err != nil {
		t.Fatal(err)
	}
	if err := UpdateGitIgnoreLink(dir, "skills/_team"); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	want := gitignoreMarkerStart + "\n/skills/_team\n" + gitignoreMarkerEnd + "\n"
	if got != want {
		t.Fatalf(".gitignore = %q, want %q", got, want)
	}

	removed, err := RemoveFromGitIgnore(dir, "skills/_team")
	if err != nil || !removed {
		t.Fatalf("RemoveFromGitIgnore = %v, %v; want true, nil", removed, err)
	}
	raw, _ = os.ReadFile(filepath.Join(dir, ".gitignore"))
	if strings.Contains(string(raw), "_team") {
		t.Fatalf("entry still present after removal:\n%s", raw)
	}
}

func TestUpdateGitIgnoreLink_UpgradesTrailingSlashEntry(t *testing.T) {
	dir := t.TempDir()
	if err := UpdateGitIgnore(dir, "skills/_team"); err != nil {
		t.Fatal(err)
	}
	if err := UpdateGitIgnoreLink(dir, "skills/_team"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	want := gitignoreMarkerStart + "\n/skills/_team\n" + gitignoreMarkerEnd + "\n"
	if string(raw) != want {
		t.Fatalf("trailing-slash entry not upgraded:\ngot:  %q\nwant: %q", string(raw), want)
	}
}

func TestUpdateGitIgnoreLink_EscapesLiteralNamesAndRoundTrips(t *testing.T) {
	names := []string{
		"skills/-my notes",
		"skills/trailing ",
		"skills/_dev [a]*? skills",
		"skills/#hash",
		"skills/!bang",
		"_root_link",
	}
	dir := t.TempDir()
	gi := filepath.Join(dir, ".gitignore")

	for _, rel := range names {
		if err := UpdateGitIgnoreLink(dir, rel); err != nil {
			t.Fatalf("UpdateGitIgnoreLink(%q): %v", rel, err)
		}
		// Idempotent on repeat call
		before, _ := os.ReadFile(gi)
		if err := UpdateGitIgnoreLink(dir, rel); err != nil {
			t.Fatalf("repeat UpdateGitIgnoreLink(%q): %v", rel, err)
		}
		after, _ := os.ReadFile(gi)
		if string(before) != string(after) {
			t.Fatalf("repeat call for %q changed .gitignore:\nbefore: %q\nafter:  %q", rel, before, after)
		}
		ok, err := GitignoreContains(gi, rel+"/")
		if err != nil || !ok {
			t.Fatalf("GitignoreContains(%q) = %v, %v; want true, nil", rel, ok, err)
		}
	}

	for _, rel := range names {
		removed, err := RemoveFromGitIgnore(dir, rel)
		if err != nil || !removed {
			t.Fatalf("RemoveFromGitIgnore(%q) = %v, %v; want true, nil", rel, removed, err)
		}
	}
	raw, _ := os.ReadFile(gi)
	want := gitignoreMarkerStart + "\n" + gitignoreMarkerEnd + "\n"
	if string(raw) != want {
		t.Fatalf("leftover entries after removing all links:\ngot:  %q\nwant: %q", string(raw), want)
	}
}

func TestUpdateGitIgnoreLinkRejectsLineBreaks(t *testing.T) {
	dir := t.TempDir()
	for _, entry := range []string{"skills/foo\nother", "skills/foo\rother"} {
		if err := UpdateGitIgnoreLink(dir, entry); err == nil {
			t.Errorf("accepted %q", entry)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); !os.IsNotExist(err) {
		t.Fatalf("unexpected write: %v", err)
	}
}

func TestUpdateGitIgnoreBatch_RepairsManagedGlob(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, ".gitignore")
	const raw = "skills/tools[1]/notes/"
	before := raw + "\n" + gitignoreMarkerStart + "\n" + raw + "\n" + gitignoreMarkerEnd + "\n"
	if err := os.WriteFile(file, []byte(before), 0644); err != nil {
		t.Fatal(err)
	}
	if err := UpdateGitIgnoreBatch(dir, []string{raw}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	want := raw + "\n" + gitignoreMarkerStart + "\n" + `skills/tools\[1\]/notes/` + "\n" + gitignoreMarkerEnd + "\n"
	if string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
