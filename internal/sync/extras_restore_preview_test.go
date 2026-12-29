package sync

import (
	"os"
	"path/filepath"
	"testing"
)

// The preview must match what RestoreExtraTarget then leaves behind.
func TestPreviewRestoreExtraTarget_MatchesRestore(t *testing.T) {
	for _, mode := range []string{"import", "symlink", "copy"} {
		t.Run(mode, func(t *testing.T) {
			src, tgt := setupExtraFileTest(t, "# agents\n")
			target := filepath.Join(tgt, "CLAUDE.md")
			os.WriteFile(target, []byte("mine\n"), 0644)
			f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", mode)
			if _, err := SyncExtraFile(f, false, ""); err != nil {
				t.Fatal(err)
			}

			p := PreviewRestoreExtraTarget(f)
			if _, err := RestoreExtraTarget(f); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, target); p.Kind != RestoreKindContent || p.Content != got || p.Drift {
				t.Errorf("preview = %+v, restored %q", p, got)
			}
		})
	}
}

func TestPreviewRestoreExtraTarget_NoFileBefore(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents\n")
	f := NewExtraFile(src, "AGENTS.md", tgt, "", "symlink")
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}

	if p := PreviewRestoreExtraTarget(f); p.Kind != RestoreKindDelete || p.RecordedAt.IsZero() {
		t.Errorf("preview = %+v, want delete with the attach time", p)
	}
}

func TestPreviewRestoreExtraTarget_PreservesUnmanagedFile(t *testing.T) {
	for _, tc := range []struct {
		name, content string
		syncFirst     bool
	}{
		{"different", "mine", false},
		{"identical before sync", "shared", false},
		{"identical after sync", "shared", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, tgt := setupExtraFileTest(t, "shared")
			f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "copy")
			writeFile(t, f.Target, tc.content)
			if tc.syncFirst {
				if _, err := SyncExtraFile(f, false, ""); err != nil {
					t.Fatal(err)
				}
			}
			p := PreviewRestoreExtraTarget(f)
			changed, err := RestoreExtraTarget(f)
			if err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, f.Target); p.Kind != RestoreKindContent || p.Content != tc.content || p.Drift || changed != tc.syncFirst || got != tc.content {
				t.Fatalf("preview=%+v, restore changed=%v, actual=%q", p, changed, got)
			}
		})
	}
}

func TestPreviewDetachDistinguishesSiblingProjectFromRename(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	base := t.TempDir()
	project := func(name string) ExtraFile {
		root := filepath.Join(base, name)
		writeFile(t, filepath.Join(root, ".skillshare", "config.yaml"), "targets: []")
		f := NewExtraFile(filepath.Join(root, "src"), "memo.md", root, "", "copy")
		writeFile(t, f.Source, "Shared")
		return f
	}
	first := project("first")
	writeFile(t, first.Target, "Original")
	if _, err := SyncExtraFile(first, false, filepath.Dir(first.Target)); err != nil {
		t.Fatal(err)
	}
	held := filepath.Join(base, "held")
	if err := os.Rename(first.Target, held); err != nil {
		t.Fatal(err)
	}
	second := project("second")
	writeFile(t, second.Target, "Shared")
	if _, err := PreviewDetach(second, nil); err != nil {
		t.Fatalf("a separate project still exists: %v", err)
	}
	if err := os.Rename(held, first.Target); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(base, "elsewhere")
	if err := os.Rename(filepath.Dir(first.Target), moved); err != nil {
		t.Fatal(err)
	}
	if _, err := PreviewDetach(NewExtraFile(filepath.Join(moved, "src"), "memo.md", moved, "", "copy"), nil); err == nil {
		t.Fatal("renamed project should trigger a possible backup warning")
	}
}
