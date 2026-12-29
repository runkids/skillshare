package trash

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestMoveToTrash(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")
	srcDir := filepath.Join(tmpDir, "source", "my-skill")

	// Create source skill
	os.MkdirAll(srcDir, 0755)
	os.WriteFile(filepath.Join(srcDir, "SKILL.md"), []byte("# Test"), 0644)

	trashPath, err := MoveToTrash(srcDir, "my-skill", trashBase)
	if err != nil {
		t.Fatalf("MoveToTrash failed: %v", err)
	}

	// Source should be gone
	if _, err := os.Stat(srcDir); !os.IsNotExist(err) {
		t.Error("source should be removed after MoveToTrash")
	}

	// Trash should contain the skill
	if _, err := os.Stat(filepath.Join(trashPath, "SKILL.md")); err != nil {
		t.Error("trashed skill should contain SKILL.md")
	}

	// Trash path should be under trashBase
	if rel, err := filepath.Rel(trashBase, trashPath); err != nil || rel == "" {
		t.Error("trash path should be under trashBase")
	}
}

func TestMoveToTrashLongNameMetadata(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		time.Sleep(123456789 * time.Nanosecond)
		name := strings.Repeat("a", 220)
		root := t.TempDir()
		src := filepath.Join(root, name)
		if err := os.Mkdir(src, 0755); err != nil {
			t.Fatal(err)
		}
		entry, err := MoveToTrash(src, name, filepath.Join(root, "trash"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(MetadataFile(entry), []byte("{}"), 0644); err != nil {
			t.Fatal(err)
		}
	})
}

func TestMoveToTrashSameSecond(t *testing.T) {
	// Freeze the clock so both removals see exactly the same timestamp.
	synctest.Test(t, func(t *testing.T) {
		root := t.TempDir()
		base := filepath.Join(root, "trash")
		agentBase := filepath.Join(base, "agents")
		agent := filepath.Join(root, "notes.md")
		src := filepath.Join(root, "notes")
		for _, version := range []string{"first", "second"} {
			if err := os.Mkdir(src, 0755); err != nil {
				t.Fatal(err)
			}
			for _, file := range []string{"SKILL.md", version + ".md"} {
				if err := os.WriteFile(filepath.Join(src, file), []byte(version), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := MoveToTrash(src, "notes", base); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(agent, []byte(version), 0644); err != nil {
				t.Fatal(err)
			}
			if _, err := MoveAgentToTrash(agent, "", "notes", agentBase); err != nil {
				t.Fatal(err)
			}
		}

		items := List(base)
		if len(items) != 2 || !items[0].Date.After(items[1].Date) {
			t.Fatalf("expected two entries newest first, got %+v", items)
		}
		for _, version := range []string{"second", "first"} {
			entry := FindByName(base, "notes")
			if entry == nil {
				t.Fatalf("missing %s version", version)
			}
			dest := t.TempDir()
			if err := Restore(entry, dest); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(dest, "notes")
			files, err := os.ReadDir(dir)
			if err != nil || len(files) != 2 {
				t.Fatalf("restored %s files = %v, err = %v", version, files, err)
			}
			for _, file := range []string{"SKILL.md", version + ".md"} {
				if data, err := os.ReadFile(filepath.Join(dir, file)); err != nil || string(data) != version {
					t.Fatalf("%s version of %s = %q, err = %v", version, file, data, err)
				}
			}

			agentEntry := FindByName(agentBase, "notes")
			if agentEntry == nil {
				t.Fatalf("missing %s agent", version)
			}
			if err := RestoreAgent(agentEntry, dest); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(filepath.Join(dest, "notes.md")); err != nil || string(data) != version {
				t.Fatalf("%s agent = %q, err = %v", version, data, err)
			}
		}
	})
}

// List skips the skills trash's reserved agents folder, which a skill group
// can also be named.
func TestMoveToTrashSameSecondInAgentsGroup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		root := t.TempDir()
		src := filepath.Join(root, "notes")
		for _, version := range []string{"first", "second"} {
			if err := os.Mkdir(src, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte(version), 0644); err != nil {
				t.Fatal(err)
			}
			path, err := MoveToTrash(src, "agents/notes", filepath.Join(root, "trash"))
			if err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(filepath.Join(path, "SKILL.md")); err != nil || string(data) != version {
				t.Fatalf("trashed %s = %q, err = %v", version, data, err)
			}
		}
	})
}

func TestCopyToTrashSameSecond(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		base := filepath.Join(t.TempDir(), "trash")
		src := filepath.Join(t.TempDir(), "notes")
		if err := os.Mkdir(src, 0755); err != nil {
			t.Fatal(err)
		}
		for _, version := range []string{"first", "second"} {
			if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte(version), 0644); err != nil {
				t.Fatal(err)
			}
			path, err := CopyToTrash(src, "team/notes", base)
			if err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(filepath.Join(path, "SKILL.md")); err != nil || string(data) != version {
				t.Fatalf("copy of %s = %q, err = %v", version, data, err)
			}
		}
		if items := List(base); len(items) != 2 {
			t.Fatalf("expected two entries, got %+v", items)
		}
	})
}

func TestMoveToTrashRemovalOrder(t *testing.T) {
	for _, tc := range []struct {
		name string
		want string
	}{
		{"Gap", "third"},
		{"DST", "second"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				base := t.TempDir()
				src := filepath.Join(t.TempDir(), "notes")
				remove := func(version string) string {
					t.Helper()
					if err := os.Mkdir(src, 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte(version), 0644); err != nil {
						t.Fatal(err)
					}
					path, err := MoveToTrash(src, "notes", base)
					if err != nil {
						t.Fatal(err)
					}
					return path
				}

				if tc.name == "Gap" {
					first := remove("first")
					remove("second")
					if err := Delete(first); err != nil {
						t.Fatal(err)
					}
					remove("third")
				} else {
					loc, err := time.LoadLocation("America/Los_Angeles")
					if err != nil {
						t.Fatal(err)
					}
					old := time.Local
					time.Local = loc
					defer func() { time.Local = old }()
					// One second before 01:59:59 PDT rolls back to 01:00:00 PST.
					time.Sleep(time.Until(time.Date(2025, 11, 2, 8, 59, 59, 0, time.UTC)))
					remove("first")
					time.Sleep(time.Second)
					remove("second")
				}

				entry := FindByName(base, "notes")
				if entry == nil {
					t.Fatal("missing notes")
				}
				dest := t.TempDir()
				if err := Restore(entry, dest); err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(filepath.Join(dest, "notes", "SKILL.md"))
				if err != nil {
					t.Fatal(err)
				}
				if string(data) != tc.want {
					t.Fatalf("restored %q, want %q", data, tc.want)
				}
			})
		})
	}
}

func TestMoveToTrashOccupiedCopyDestination(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "notes")
	if err := os.Mkdir(src, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}

	// Another removal claims the destination after the initial check.
	_, err := moveToTrash(src, "notes", filepath.Join(root, "trash"), func(_, dst string) error {
		if err := os.Mkdir(dst, 0755); err != nil {
			t.Fatal(err)
		}
		return os.ErrExist
	})
	if err == nil {
		t.Fatal("copy fallback merged into an occupied destination")
	}
	if _, err := os.Stat(filepath.Join(src, "SKILL.md")); err != nil {
		t.Fatalf("source should remain intact: %v", err)
	}
}

func TestList(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	// Create two trashed items
	os.MkdirAll(filepath.Join(trashBase, "skill-a_2026-01-01_10-00-00"), 0755)
	os.WriteFile(filepath.Join(trashBase, "skill-a_2026-01-01_10-00-00", "SKILL.md"), []byte("a"), 0644)
	os.MkdirAll(filepath.Join(trashBase, "skill-b_2026-01-02_10-00-00"), 0755)
	os.WriteFile(filepath.Join(trashBase, "skill-b_2026-01-02_10-00-00", "SKILL.md"), []byte("b"), 0644)

	items := List(trashBase)
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	// Newest first
	if items[0].Name != "skill-b" {
		t.Errorf("expected newest first, got %s", items[0].Name)
	}
	if items[1].Name != "skill-a" {
		t.Errorf("expected skill-a second, got %s", items[1].Name)
	}
}

func TestList_Empty(t *testing.T) {
	items := List("/nonexistent/path")
	if len(items) != 0 {
		t.Errorf("expected 0 items for nonexistent path, got %d", len(items))
	}
}

func TestList_SkillNameWithUnderscore(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	// Tracked repo with _ prefix
	os.MkdirAll(filepath.Join(trashBase, "_team-repo_2026-01-01_10-00-00"), 0755)

	items := List(trashBase)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Name != "_team-repo" {
		t.Errorf("expected _team-repo, got %s", items[0].Name)
	}
}

func TestCleanup(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	// Create an old item (8 days ago)
	old := time.Now().Add(-8 * 24 * time.Hour).Format("2006-01-02_15-04-05")
	os.MkdirAll(filepath.Join(trashBase, "old-skill_"+old), 0755)

	// Create a recent item (1 day ago)
	recent := time.Now().Add(-1 * 24 * time.Hour).Format("2006-01-02_15-04-05")
	os.MkdirAll(filepath.Join(trashBase, "new-skill_"+recent), 0755)

	removed, err := Cleanup(trashBase, 7*24*time.Hour)
	if err != nil {
		t.Fatalf("Cleanup failed: %v", err)
	}

	if removed != 1 {
		t.Errorf("expected 1 removed, got %d", removed)
	}

	items := List(trashBase)
	if len(items) != 1 {
		t.Fatalf("expected 1 item remaining, got %d", len(items))
	}
	if items[0].Name != "new-skill" {
		t.Errorf("expected new-skill to remain, got %s", items[0].Name)
	}
}

func TestDelete_RemovesSavedMetadata(t *testing.T) {
	entry := filepath.Join(t.TempDir(), "foo_2026-01-01_00-00-00")
	os.MkdirAll(entry, 0755)
	os.WriteFile(MetadataFile(entry), []byte("{}"), 0644)

	if err := Delete(entry); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(MetadataFile(entry)); !os.IsNotExist(err) {
		t.Errorf("saved metadata should be gone, got %v", err)
	}
}

func TestTotalSize(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	os.MkdirAll(filepath.Join(trashBase, "skill_2026-01-01_10-00-00"), 0755)
	os.WriteFile(filepath.Join(trashBase, "skill_2026-01-01_10-00-00", "SKILL.md"), []byte("hello"), 0644)

	size := TotalSize(trashBase)
	if size != 5 {
		t.Errorf("expected size 5, got %d", size)
	}
}

func TestFindByName(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	os.MkdirAll(filepath.Join(trashBase, "my-skill_2026-01-01_10-00-00"), 0755)
	os.MkdirAll(filepath.Join(trashBase, "my-skill_2026-01-02_10-00-00"), 0755)
	os.MkdirAll(filepath.Join(trashBase, "other_2026-01-01_10-00-00"), 0755)

	// Should return the newest match
	entry := FindByName(trashBase, "my-skill")
	if entry == nil {
		t.Fatal("expected to find my-skill")
	}
	if entry.Timestamp != "2026-01-02_10-00-00" {
		t.Errorf("expected newest entry, got %s", entry.Timestamp)
	}

	// Not found
	if FindByName(trashBase, "nonexistent") != nil {
		t.Error("expected nil for nonexistent skill")
	}
}

func TestRestore(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")
	destDir := filepath.Join(tmpDir, "skills")
	os.MkdirAll(destDir, 0755)

	// Trash a skill first
	srcDir := filepath.Join(tmpDir, "src", "restore-me")
	os.MkdirAll(srcDir, 0755)
	os.WriteFile(filepath.Join(srcDir, "SKILL.md"), []byte("# Restore"), 0644)
	MoveToTrash(srcDir, "restore-me", trashBase)

	entry := FindByName(trashBase, "restore-me")
	if entry == nil {
		t.Fatal("expected to find restore-me in trash")
	}

	if err := Restore(entry, destDir); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}

	// Should be back in dest
	restored := filepath.Join(destDir, "restore-me", "SKILL.md")
	if _, err := os.Stat(restored); err != nil {
		t.Error("restored skill should contain SKILL.md")
	}

	// Trash entry should be gone
	if FindByName(trashBase, "restore-me") != nil {
		t.Error("trash entry should be removed after restore")
	}
}

func TestRestore_AlreadyExists(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")
	destDir := filepath.Join(tmpDir, "skills")

	// Create existing skill in dest
	os.MkdirAll(filepath.Join(destDir, "conflict"), 0755)

	// Create trash entry
	os.MkdirAll(filepath.Join(trashBase, "conflict_2026-01-01_10-00-00"), 0755)

	entry := FindByName(trashBase, "conflict")
	if entry == nil {
		t.Fatal("expected to find conflict in trash")
	}

	err := Restore(entry, destDir)
	if err == nil {
		t.Error("expected error when dest already exists")
	}
}

func TestMoveToTrash_NestedName(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")
	srcDir := filepath.Join(tmpDir, "source", "org", "_team-skills")

	os.MkdirAll(srcDir, 0755)
	os.WriteFile(filepath.Join(srcDir, "README.md"), []byte("# Team"), 0644)

	trashPath, err := MoveToTrash(srcDir, "org/_team-skills", trashBase)
	if err != nil {
		t.Fatalf("MoveToTrash failed: %v", err)
	}

	if _, err := os.Stat(srcDir); !os.IsNotExist(err) {
		t.Error("source should be removed after MoveToTrash")
	}

	if _, err := os.Stat(filepath.Join(trashPath, "README.md")); err != nil {
		t.Error("trashed repo should contain README.md")
	}

	// Trash path should be nested under trashBase/org/
	rel, err := filepath.Rel(trashBase, trashPath)
	if err != nil || strings.HasPrefix(rel, "..") {
		t.Errorf("trash path should be under trashBase, rel=%q err=%v", rel, err)
	}
	if dir := filepath.Dir(rel); dir != "org" {
		t.Errorf("expected parent dir 'org', got %q", dir)
	}
}

func TestList_NestedEntries(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	// Flat entry
	os.MkdirAll(filepath.Join(trashBase, "skill-a_2026-01-01_10-00-00"), 0755)
	// Nested entry
	os.MkdirAll(filepath.Join(trashBase, "org", "_team-skills_2026-01-02_10-00-00"), 0755)

	items := List(trashBase)
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	// Newest first
	if items[0].Name != "org/_team-skills" {
		t.Errorf("expected 'org/_team-skills', got %q", items[0].Name)
	}
	if items[1].Name != "skill-a" {
		t.Errorf("expected 'skill-a', got %q", items[1].Name)
	}
}

func TestList_SkipsReservedAgentTrashSubtree(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	os.MkdirAll(filepath.Join(trashBase, "skill-a_2026-01-01_10-00-00"), 0755)
	os.MkdirAll(filepath.Join(trashBase, "agents", "demo", "code-archaeologist_2026-01-02_10-00-00"), 0755)

	items := List(trashBase)
	if len(items) != 1 {
		t.Fatalf("expected only skill trash items, got %d", len(items))
	}
	if items[0].Name != "skill-a" {
		t.Fatalf("expected only skill-a, got %q", items[0].Name)
	}
}

func TestFindByName_NestedName(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	os.MkdirAll(filepath.Join(trashBase, "org", "_team-skills_2026-01-01_10-00-00"), 0755)

	entry := FindByName(trashBase, "org/_team-skills")
	if entry == nil {
		t.Fatal("expected to find org/_team-skills")
	}
	if entry.Name != "org/_team-skills" {
		t.Errorf("expected Name 'org/_team-skills', got %q", entry.Name)
	}
}

func TestFindByName_SkipsReservedAgentTrashSubtree(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	os.MkdirAll(filepath.Join(trashBase, "agents", "demo", "code-archaeologist_2026-01-01_10-00-00"), 0755)

	if entry := FindByName(trashBase, "agents/demo/code-archaeologist"); entry != nil {
		t.Fatalf("expected reserved agent subtree to be ignored, got %q", entry.Name)
	}
}

func TestRestore_NestedName(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")
	destDir := filepath.Join(tmpDir, "skills")
	// Note: destDir/org/ does NOT exist yet — Restore should create it

	srcDir := filepath.Join(tmpDir, "src", "org", "_team-skills")
	os.MkdirAll(srcDir, 0755)
	os.WriteFile(filepath.Join(srcDir, "README.md"), []byte("# Team"), 0644)
	MoveToTrash(srcDir, "org/_team-skills", trashBase)

	entry := FindByName(trashBase, "org/_team-skills")
	if entry == nil {
		t.Fatal("expected to find org/_team-skills in trash")
	}

	if err := Restore(entry, destDir); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}

	restored := filepath.Join(destDir, "org", "_team-skills", "README.md")
	if _, err := os.Stat(restored); err != nil {
		t.Error("restored repo should contain README.md at nested path")
	}

	if FindByName(trashBase, "org/_team-skills") != nil {
		t.Error("trash entry should be removed after restore")
	}
}

func TestCleanup_NestedEntry(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	// Create an expired nested entry (8 days ago)
	old := time.Now().Add(-8 * 24 * time.Hour).Format("2006-01-02_15-04-05")
	os.MkdirAll(filepath.Join(trashBase, "org", "_team-skills_"+old), 0755)

	removed, err := Cleanup(trashBase, 7*24*time.Hour)
	if err != nil {
		t.Fatalf("Cleanup failed: %v", err)
	}
	if removed != 1 {
		t.Errorf("expected 1 removed, got %d", removed)
	}

	// Empty parent dir should also be cleaned
	if _, err := os.Stat(filepath.Join(trashBase, "org")); !os.IsNotExist(err) {
		t.Error("expected empty parent dir 'org' to be cleaned up")
	}
}

func TestCleanEmptyParents_MultiLevel(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	// Create a 3-level nested empty structure: trash/a/b/c/
	deepDir := filepath.Join(trashBase, "a", "b", "c")
	os.MkdirAll(deepDir, 0755)

	// cleanEmptyParents starts from Dir(path), so pass a child of deepDir
	os.Remove(deepDir) // remove c/ first (simulating the item being deleted)
	cleanEmptyParents(deepDir, trashBase)

	// All empty dirs should be removed
	if _, err := os.Stat(filepath.Join(trashBase, "a")); !os.IsNotExist(err) {
		t.Error("expected all empty parent dirs to be removed")
	}
	// trashBase itself should survive
	if _, err := os.Stat(trashBase); os.IsNotExist(err) {
		t.Error("trashBase should not be removed")
	}
}

func TestCleanEmptyParents_StopsAtNonEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	// Create: trash/org/keep.txt and trash/org/sub/ (empty)
	orgDir := filepath.Join(trashBase, "org")
	subDir := filepath.Join(orgDir, "sub")
	os.MkdirAll(subDir, 0755)
	os.WriteFile(filepath.Join(orgDir, "keep.txt"), []byte("keep"), 0644)

	// Remove sub/ then clean parents — org/ has keep.txt so should survive
	os.Remove(subDir)
	cleanEmptyParents(subDir, trashBase)

	if _, err := os.Stat(subDir); !os.IsNotExist(err) {
		t.Error("expected empty sub/ to stay removed")
	}
	if _, err := os.Stat(orgDir); os.IsNotExist(err) {
		t.Error("expected org/ to survive (has keep.txt)")
	}
}

func TestCleanEmptyParents_StopsAtBoundary(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")

	// Create: trash/level1/ (empty)
	level1 := filepath.Join(trashBase, "level1")
	os.MkdirAll(level1, 0755)

	// Remove level1 then call cleanEmptyParents
	os.Remove(level1)
	cleanEmptyParents(level1, trashBase)

	// trashBase should survive
	if _, err := os.Stat(trashBase); os.IsNotExist(err) {
		t.Error("trashBase should not be removed")
	}
}

// Issue 1464: a group named like a trash entry was taken for one, so cleanup
// read the date in its name and deleted what had just been trashed.
func TestCleanup_KeepsNewEntryInDatedGroup(t *testing.T) {
	for _, group := range []string{"release_2020-10-15_08-30-00", "release_2020-10-15_08-30-00" + groupSuffix, "release_2020-10-15_08-30-00~", "release_2020-10-15", "backup" + groupSuffix} {
		t.Run(group, func(t *testing.T) {
			base, dest := t.TempDir(), t.TempDir()
			name := "org/" + group + "/notes"
			src := filepath.Join(t.TempDir(), "notes")
			if err := os.MkdirAll(src, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "new.md"), []byte("my work"), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := MoveToTrash(src, name, base); err != nil {
				t.Fatal(err)
			}

			if removed, err := Cleanup(base, 0); err != nil || removed != 0 {
				t.Fatalf("cleanup removed %d (%v), want the new entry kept", removed, err)
			}
			entry := FindByName(base, name)
			if entry == nil {
				t.Fatalf("%s not listed, got %+v", name, List(base))
			}
			if err := Restore(entry, dest); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(name), "new.md")); err != nil {
				t.Error("restore did not bring the file back to its group")
			}
		})
	}
}

// An entry trashed before groups got a suffix has its group's literal name on
// disk, also when that name ends in something after the date.
func TestList_OlderEntryKeepsItsGroupName(t *testing.T) {
	base := t.TempDir()
	const name = "release_2020-10-15_08-30-00~/notes"
	if err := os.MkdirAll(filepath.Join(base, filepath.FromSlash(name)+"_"+time.Now().Format("2006-01-02_15-04-05")), 0o755); err != nil {
		t.Fatal(err)
	}
	if FindByName(base, name) == nil {
		t.Errorf("%s not listed, got %+v", name, List(base))
	}
}

// A group folder trashed as a whole is one entry, dated by its last timestamp.
func TestList_WholeDatedGroupIsOneEntry(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(t.TempDir(), "group")
	if err := os.MkdirAll(filepath.Join(src, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := MoveToTrash(src, "release_2020-10-15_08-30-00", base); err != nil {
		t.Fatal(err)
	}
	if items := List(base); len(items) != 1 || items[0].Name != "release_2020-10-15_08-30-00" || items[0].Date.Year() == 2020 {
		t.Errorf("items = %+v, want the group once, dated today", items)
	}
}

// Agents share the layout.
func TestCleanup_KeepsNewAgentInDatedGroup(t *testing.T) {
	base := t.TempDir()
	file := filepath.Join(t.TempDir(), "helper.md")
	if err := os.WriteFile(file, []byte("# helper"), 0o644); err != nil {
		t.Fatal(err)
	}
	name := "release_2020-10-15_08-30-00/helper"
	if _, err := MoveAgentToTrash(file, "", name, base); err != nil {
		t.Fatal(err)
	}
	if removed, err := Cleanup(base, 0); err != nil || removed != 0 || FindByName(base, name) == nil {
		t.Errorf("removed %d (%v), entries %+v; want the agent kept", removed, err, List(base))
	}
}

func TestParseTrashName(t *testing.T) {
	tests := []struct {
		input    string
		wantName string
		wantTS   string
	}{
		{"my-skill_2026-01-01_10-00-00", "my-skill", "2026-01-01_10-00-00"},
		{"_team-repo_2026-01-01_10-00-00", "_team-repo", "2026-01-01_10-00-00"},
		{"a_b_c_2026-12-31_23-59-59", "a_b_c", "2026-12-31_23-59-59"},
		{"short", "", ""},            // too short
		{"no-timestamp_abc", "", ""}, // invalid timestamp
	}

	for _, tt := range tests {
		name, ts := parseTrashName(tt.input)
		if name != tt.wantName || ts != tt.wantTS {
			t.Errorf("parseTrashName(%q) = (%q, %q), want (%q, %q)",
				tt.input, name, ts, tt.wantName, tt.wantTS)
		}
	}
}

// A folder init replaced with a link came from a tool. Restoring it would
// plant it in the source as a new nested skill, so restore refuses it.
func TestRestore_RefusesFolderReplacedByInit(t *testing.T) {
	base := t.TempDir()
	copyDir := filepath.Join(t.TempDir(), "alpha")
	if err := os.MkdirAll(copyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := MoveToTrash(copyDir, "alpha", filepath.Join(base, ReplacedByInitDir, "claude")); err != nil {
		t.Fatal(err)
	}
	entry := FindByName(base, ReplacedByInitDir+"/claude/alpha")
	if entry == nil {
		t.Fatalf("entry not listed: %+v", List(base))
	}
	source := t.TempDir()

	err := Restore(entry, source)

	if err == nil || !strings.Contains(err.Error(), entry.Path) {
		t.Fatalf("want a refusal naming the trash copy, got %v", err)
	}
	if left, _ := os.ReadDir(source); len(left) != 0 {
		t.Errorf("restore wrote into the source: %v", left)
	}
}

func TestMoveToTrash_MissingSource(t *testing.T) {
	base := t.TempDir()
	if _, err := MoveToTrash(filepath.Join(base, "missing"), "missing", base); err == nil {
		t.Fatal("expected missing source error")
	}
	if entries := List(base); len(entries) != 0 {
		t.Fatalf("unexpected trash: %v", entries)
	}
}

// Regression for #1984: names hold local time but were read as UTC, so west of
// UTC an item looked hours older and was removed for good too early.
func TestCleanup_ReadsNamesAsLocalTime(t *testing.T) {
	old := time.Local
	t.Cleanup(func() { time.Local = old })
	for _, zone := range []*time.Location{time.FixedZone("west", -8*3600), time.UTC, time.FixedZone("east", 9*3600)} {
		t.Run(zone.String(), func(t *testing.T) {
			time.Local = zone
			base := t.TempDir()
			stamp := func(age time.Duration) string { return time.Now().Add(-age).Format("2006-01-02_15-04-05") }
			for _, name := range []string{"kept_" + stamp(7*24*time.Hour-time.Hour), "expired_" + stamp(7*24*time.Hour+time.Hour)} {
				if err := os.MkdirAll(filepath.Join(base, name), 0755); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := Cleanup(base, 0); err != nil {
				t.Fatal(err)
			}
			items := List(base)
			if len(items) != 1 || items[0].Name != "kept" {
				t.Fatalf("want only the item younger than 7 days, got %+v", items)
			}
		})
	}
}

// The state folder and the trash can be on different disks, such as a project's own trash.
func TestRestore_PluginCopy(t *testing.T) {
	for name, state := range map[string]string{"same disk": t.TempDir(), "another disk": "/dev/shm"} {
		t.Run(name, func(t *testing.T) {
			if _, err := os.Stat(state); err != nil {
				t.Skip(err)
			}
			state, err := os.MkdirTemp(state, "state")
			if err != nil {
				t.Skip(err)
			}
			t.Cleanup(func() { os.RemoveAll(state) })
			t.Setenv("XDG_STATE_HOME", state)
			copyName, base := "skillshare-demo-0123456789abcdef", t.TempDir()
			src := filepath.Join(t.TempDir(), copyName)
			if err := os.MkdirAll(src, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "a.md"), []byte("a"), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "run.sh"), []byte("a"), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("a.md", filepath.Join(src, "alias.md")); err != nil {
				t.Skip(err)
			}
			entryName := PluginCopyName("0123456789abcdef", copyName)
			for range 2 { // the second one finds the copy in place
				if _, err := CopyToTrash(src, entryName, base); err != nil {
					t.Fatal(err)
				}
			}
			dir := filepath.Join(PluginCopiesDir(), "0123456789abcdef")
			if name == "another disk" && runtime.GOOS != "windows" && os.Geteuid() != 0 {
				// A restore that stops half way leaves nothing that would block the next one.
				locked := filepath.Join(FindByName(base, entryName).Path, "run.sh")
				if err := os.Chmod(locked, 0); err != nil {
					t.Fatal(err)
				}
				if err := Restore(FindByName(base, entryName), base); err == nil {
					t.Fatal("restored a copy with a file it cannot read")
				}
				if _, err := os.Lstat(filepath.Join(dir, copyName)); !os.IsNotExist(err) {
					t.Fatalf("half a copy stayed: %v", err)
				}
				if err := os.Chmod(locked, 0755); err != nil {
					t.Fatal(err)
				}
			}
			if err := Restore(FindByName(base, entryName), filepath.Join(base, "source")); err != nil {
				t.Fatal(err)
			}
			if text, err := os.Readlink(filepath.Join(dir, copyName, "alias.md")); err != nil || text != "a.md" {
				t.Fatalf("link not kept: %q %v", text, err)
			}
			private := []string{PluginCopiesDir(), dir}
			if name == "another disk" { // a rename keeps the mode the copy had
				private = append(private, filepath.Join(dir, copyName))
			}
			for _, path := range private {
				if info, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0700 {
					t.Fatalf("state folder %s: %v %v", path, info, err)
				}
			}
			if info, err := os.Stat(filepath.Join(dir, copyName, "run.sh")); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0755 {
				t.Fatalf("script: %v %v", info, err)
			}
			if err := Restore(FindByName(base, entryName), base); err == nil || !strings.Contains(err.Error(), "already in place") {
				t.Fatalf("second restore: %v", err)
			}
		})
	}
}
