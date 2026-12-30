package sync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncExtraFile_PrependKeepsContentAndIsIdempotent(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# team\nrule one\n")
	target := filepath.Join(tgt, ".cursorrules")
	os.WriteFile(target, []byte("# Mine\nkeep me\n"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, ".cursorrules", "prepend")

	for i := 0; i < 2; i++ {
		if _, err := SyncExtraFile(f, false, ""); err != nil {
			t.Fatal(err)
		}
	}
	got := readFile(t, target)
	body := "# team\nrule one"
	want := contentBlockBegin(filepath.Join(src, "AGENTS.md"), body) + "\n" + body + "\n" + contentBlockEnd + "\n\n# Mine\nkeep me\n"
	if got != want {
		t.Fatalf("content =\n%s\nwant\n%s", got, want)
	}
	if got := ExtraFileStatus(f); got != "synced" {
		t.Errorf("status = %q, want synced", got)
	}
}

func TestSyncExtraFile_AppendReplacesBlockWhenSourceChanges(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "v1")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "append")
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(readFile(t, target), "# Mine\n\n"+contentBlockBegin(filepath.Join(src, "AGENTS.md"), "v1")) {
		t.Fatalf("append should put the block after the content:\n%s", readFile(t, target))
	}

	os.WriteFile(filepath.Join(src, "AGENTS.md"), []byte("v2\n"), 0644)
	if got := ExtraFileStatus(f); got != "drift" {
		t.Errorf("status after source change = %q, want drift", got)
	}
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	want := "# Mine\n\n" + contentBlockBegin(filepath.Join(src, "AGENTS.md"), "v2") + "\nv2\n" + contentBlockEnd + "\n"
	if got := readFile(t, target); got != want {
		t.Fatalf("content =\n%s\nwant\n%s", got, want)
	}
}

func TestSyncExtraFile_EditedBlockIsRefused(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	target := filepath.Join(tgt, "CLAUDE.md")
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend")
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(readFile(t, target), "\nrule\n", "\nrule, edited by hand\n", 1)
	os.WriteFile(target, []byte(edited), 0644)

	if got := ExtraFileStatus(f); got != "modified" {
		t.Errorf("status = %q, want modified", got)
	}
	if _, err := SyncExtraFile(f, false, ""); err == nil || !strings.Contains(err.Error(), "edited") {
		t.Fatalf("err = %v, want a refusal naming the hand edit", err)
	}
	if got := readFile(t, target); got != edited {
		t.Fatal("a refused sync must leave the file alone")
	}
}

// Collect keeps the hand edit: the block body becomes the source and the block
// is rewritten with a matching hash; the rest of the file is untouched.
func TestCollectBackExtraFile_BlockWritesTheEditToTheSource(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "append")
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(target, []byte(strings.Replace(readFile(t, target), "\nrule\n", "\nrule, edited\n", 1)), 0644)

	if err := CollectBackExtraFile(f, ""); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(src, "AGENTS.md")); got != "rule, edited\n" {
		t.Fatalf("source = %q, want the edit", got)
	}
	if got := ExtraFileStatus(f); got != "synced" {
		t.Errorf("status = %q, want synced", got)
	}
	if got := readFile(t, target); !strings.HasPrefix(got, "# Mine\n\n") {
		t.Fatalf("own content must stay:\n%s", got)
	}
}

// Reapply keeps the source: the block is rewritten and the rest of the file stays.
func TestReapplyExtraFile_BlockRewritesOnlyTheBlock(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend")
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	synced := readFile(t, target)
	os.WriteFile(target, []byte(strings.Replace(synced, "\nrule\n", "\nrule, edited\n", 1)+"# Added below\n"), 0644)

	if err := ReapplyExtraFile(f, ""); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); got != synced+"# Added below\n" {
		t.Fatalf("content =\n%s\nwant the synced block with the lines added outside it kept", got)
	}
}

func TestRestoreExtraTarget_BlocksShareAFileAndLeaveWhenRemoved(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "team")
	os.WriteFile(filepath.Join(src, "TEAM.md"), []byte("more"), 0644)
	target := filepath.Join(tgt, "CLAUDE.md")
	a := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend")
	b := NewExtraFile(src, "TEAM.md", tgt, "CLAUDE.md", "append")
	if _, err := SyncExtraFile(a, false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncExtraFile(b, false, ""); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); strings.Count(got, contentBlockEnd) != 2 {
		t.Fatalf("both blocks should be in the file:\n%s", got)
	}

	if _, err := RestoreExtraTarget(a); err != nil {
		t.Fatal(err)
	}
	want := contentBlockBegin(filepath.Join(src, "TEAM.md"), "more") + "\nmore\n" + contentBlockEnd + "\n"
	if got := readFile(t, target); got != want {
		t.Fatalf("after removing a =\n%s\nwant\n%s", got, want)
	}
	if _, err := RestoreExtraTarget(b); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Fatal("a file skillshare created should be deleted once its last block is gone")
	}
}

// Switching a block target to symlink records the restore point from the file
// as it is then, which must not include the block this extra had put there.
func TestSyncExtraFile_SwitchingBlockToLinkKeepsBlockOutOfRestorePoint(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "team")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	if _, err := SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend"), false, ""); err != nil {
		t.Fatal(err)
	}
	linked := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "symlink")
	if _, err := SyncExtraFile(linked, false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreExtraTarget(linked); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); got != "# Mine\n" {
		t.Fatalf("restored =\n%s\nwant the file without the block", got)
	}
}

func TestRestoreExtraTarget_EditedBlockIsKeptAsDrift(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend")
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(readFile(t, target), "\nrule\n", "\nrule, edited\n", 1)
	os.WriteFile(target, []byte(edited), 0644)

	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); got != "# Mine\n" {
		t.Fatalf("restored =\n%s\nwant only the user's lines", got)
	}
	if got := driftBackups(t, target); len(got) != 1 || got[0] != edited {
		t.Fatalf("drift backups = %q, want the edited file", got)
	}
}

// A source that quotes a marker inside a code fence must round-trip: the
// fence is tracked inside the block too, so the quoted marker is text.
func TestSyncExtraFile_BlockWithFencedMarkerExampleStaysSynced(t *testing.T) {
	body := "Blocks look like:\n\n```md\n<!-- skillshare:extra src=\"x\" sha256=0123456789abcdef -->\nbody\n" + contentBlockEnd + "\n```\n"
	src, tgt := setupExtraFileTest(t, body)
	target := filepath.Join(tgt, "CLAUDE.md")
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "append")
	for i := 0; i < 2; i++ {
		if _, err := SyncExtraFile(f, false, ""); err != nil {
			t.Fatal(err)
		}
	}
	if got := ExtraFileStatus(f); got != "synced" {
		t.Errorf("status = %q, want synced", got)
	}
	if got := readFile(t, target); strings.Count(got, contentBlockEnd) != 2 {
		t.Fatalf("the quoted end marker must stay inside the one block:\n%s", got)
	}
}

// Switching copy → prepend: the copy skillshare wrote is not the user's
// content, so the file is rebuilt from the attach-time base plus the block.
func TestSyncExtraFile_SwitchingCopyToPrependRebuildsFromBase(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	if _, err := SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "copy"), false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend"), false, ""); err != nil {
		t.Fatal(err)
	}
	want := contentBlockBegin(filepath.Join(src, "AGENTS.md"), "rule") + "\nrule\n" + contentBlockEnd + "\n\n# Mine\n"
	if got := readFile(t, target); got != want {
		t.Fatalf("content =\n%s\nwant the base with one block, not the copy as well\n%s", got, want)
	}
}

func TestSyncExtraFile_SwitchingImportToAppendDropsTheImportLine(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	imported := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")
	if _, err := SyncExtraFile(imported, false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "append"), false, ""); err != nil {
		t.Fatal(err)
	}
	got := readFile(t, target)
	if imported.hasImport(got) {
		t.Fatalf("the @ line must go when the block takes its place:\n%s", got)
	}
	if !strings.HasPrefix(got, "# Mine\n") || strings.Count(got, contentBlockEnd) != 1 {
		t.Fatalf("content =\n%s\nwant the user's lines then one block", got)
	}
}

func TestSyncExtraFile_SwitchingBlockToImportRefusesAnEdit(t *testing.T) {
	for _, placement := range []string{"prepend", "append"} {
		t.Run(placement, func(t *testing.T) {
			src, tgt := setupExtraFileTest(t, "rule")
			target := filepath.Join(tgt, "CLAUDE.md")
			os.WriteFile(target, []byte("# Mine\n"), 0644)
			if _, err := SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", placement), false, ""); err != nil {
				t.Fatal(err)
			}
			edited := strings.Replace(readFile(t, target), "\nrule\n", "\nrule, edited\n", 1)
			os.WriteFile(target, []byte(edited), 0644)

			imported := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")
			for _, preview := range []bool{true, false} {
				if _, err := SyncExtraFile(imported, preview, ""); err == nil || !strings.Contains(err.Error(), "edited by hand") {
					t.Fatalf("preview=%v: expected edit protection, got %v", preview, err)
				}
				if readFile(t, target) != edited || len(driftBackups(t, target)) != 0 {
					t.Fatal("refused switch changed the file or made a backup")
				}
			}
			if err := os.WriteFile(target, []byte(strings.Replace(edited, "rule, edited", "rule", 1)), 0644); err != nil {
				t.Fatal(err)
			}
			if _, err := SyncExtraFile(imported, false, ""); err != nil {
				t.Fatal(err)
			}
			got := readFile(t, target)
			if strings.Contains(got, contentBlockEnd) || !imported.hasImport(got) || !strings.Contains(got, "# Mine\n") {
				t.Fatalf("clean switch: %q", got)
			}
		})
	}
}

func TestRestoreExtraTarget_BlockAfterRefusedImport(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "append")
	if err := os.WriteFile(f.Target, []byte("personal"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(readFile(t, f.Target), "\nrule\n", "\ncustom\n", 1)
	if err := os.WriteFile(f.Target, []byte(edited), 0644); err != nil {
		t.Fatal(err)
	}
	f.Mode = "import"
	if _, err := SyncExtraFile(f, false, ""); err == nil {
		t.Fatal("import replaced a local edit")
	}
	preview, err := PreviewDetach(f, nil)
	if err != nil || preview.Content != "personal" || !preview.Drift {
		t.Errorf("preview=%+v, err=%v", preview, err)
	}
	if changed, err := RestoreExtraTarget(f); err != nil || !changed {
		t.Fatalf("detach=%t, err=%v", changed, err)
	}
	if got := readFile(t, f.Target); got != "personal" {
		t.Fatalf("remaining file: %q", got)
	}
	if backups := driftBackups(t, f.Target); len(backups) != 1 || backups[0] != edited {
		t.Fatalf("expected backup of local edit, got %q", backups)
	}
}

func TestSyncExtraFile_SharedImport(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		src, tgt := setupExtraFileTest(t, "body")
		a := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend")
		b := NewExtraFile(src, "other.md", tgt, "CLAUDE.md", "import")
		for _, f := range []ExtraFile{a, b} {
			if _, err := SyncExtraFile(f, false, ""); err != nil {
				t.Fatal(err)
			}
		}
		original := readFile(t, a.Target)
		for _, f := range []ExtraFile{a, b} {
			if _, err := SyncExtraFile(f, false, ""); err != nil {
				t.Fatal(err)
			}
		}
		if readFile(t, a.Target) != original {
			t.Error("second sync changed the order")
		}
		if reverse {
			a, b = b, a
		}
		for _, f := range []ExtraFile{a, b} {
			if _, err := RestoreExtraTarget(f); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := os.Stat(a.Target); !os.IsNotExist(err) {
			t.Error("created file survived last detach")
		}
	}
}

func TestSyncExtraFile_BlockPlacement(t *testing.T) {
	for _, initial := range []string{"append", "prepend"} {
		src, tgt := setupExtraFileTest(t, "alpha")
		a := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", initial)
		b := NewExtraFile(src, "other.md", tgt, "CLAUDE.md", initial)
		for _, f := range []ExtraFile{a, b} {
			if _, err := SyncExtraFile(f, false, ""); err != nil {
				t.Fatal(err)
			}
		}
		if initial == "append" {
			b.Mode = "prepend"
		} else {
			b.Mode = "append"
		}
		for _, f := range []ExtraFile{a, b, a, b} {
			if _, err := SyncExtraFile(f, false, ""); err != nil {
				t.Fatal(err)
			}
		}
		got := readFile(t, a.Target)
		if (strings.Index(got, "not synced") < strings.Index(got, "alpha")) != (b.Mode == "prepend") {
			t.Errorf("wrong placement after switch to %s: %q", b.Mode, got)
		}
	}
}

func TestSyncExtraFile_LegacyBlockPlacement(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "alpha")
	a := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend")
	b := NewExtraFile(src, "other.md", tgt, "CLAUDE.md", "append")
	// Both were prepended by a version without placement records.
	before := renderContentBlock(b.blockSrc(), "not synced", "\n") + "\n" + renderContentBlock(a.blockSrc(), "alpha", "\n")
	if err := os.WriteFile(a.Target, []byte(before), 0644); err != nil {
		t.Fatal(err)
	}
	// A single sync of the unchanged sibling must not guess and reorder.
	if _, err := SyncExtraFile(a, false, ""); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, a.Target); got != before {
		t.Fatalf("reordered on upgrade: %q", got)
	}
	want := renderContentBlock(a.blockSrc(), "alpha", "\n") + "\n" + renderContentBlock(b.blockSrc(), "not synced", "\n")
	preview, err := PreviewExtraFile(b, "", before, nil, false)
	if err != nil || preview != want || readFile(t, a.Target) != before || b.previousBlockMode() != "" {
		t.Errorf("preview=%q err=%v", preview, err)
	}
	for _, f := range []ExtraFile{b, a, b} {
		if _, err := SyncExtraFile(f, false, ""); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, a.Target); got != want {
			t.Fatalf("unexpected order: %q", got)
		}
	}
}

func TestSyncExtraFile_AppendEnding(t *testing.T) {
	for _, original := range []string{"local", "local\n", "one\r\ntwo", "one\r\ntwo\r\n"} {
		src, tgt := setupExtraFileTest(t, "rule")
		f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "append")
		if err := os.WriteFile(f.Target, []byte(original), 0644); err != nil {
			t.Fatal(err)
		}
		for _, body := range []string{"first", "second"} {
			if err := os.WriteFile(f.Source, []byte(body), 0644); err != nil {
				t.Fatal(err)
			}
			if _, err := SyncExtraFile(f, false, ""); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := RestoreExtraTarget(f); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, f.Target); got != original {
			t.Errorf("got %q, want %q", got, original)
		}
	}
}

func TestSyncExtraFile_LinkedBlockRefusesModeSwitch(t *testing.T) {
	for _, mode := range []string{"import", "copy", "merge"} {
		t.Run(mode, func(t *testing.T) {
			f, dot := setupLinkedExtraBlock(t, "append")
			content := readFile(t, dot)
			f.Mode = mode
			for _, tc := range []struct{ want, content string }{
				{"edited by hand; copy the edit into the source to keep it, then remove the block and sync again", strings.Replace(content, "\nrule\n", "\nedited\n", 1)},
				{"damaged", strings.Replace(content, contentBlockEnd+"\n", "", 1)},
			} {
				if err := os.WriteFile(dot, []byte(tc.content), 0600); err != nil {
					t.Fatal(err)
				}
				for _, preview := range []bool{true, false} {
					if _, err := SyncExtraFile(f, preview, ""); err == nil || !strings.Contains(err.Error(), tc.want) {
						t.Fatalf("preview=%v: err = %v, want %s", preview, err, tc.want)
					}
					if dest, err := os.Readlink(f.Target); err != nil || dest != "guide.md" || readFile(t, dot) != tc.content {
						t.Fatal("refused switch changed the link or linked file")
					}
				}
			}
		})
	}
}

// A block whose end marker was deleted is damaged: switching to import and
// detaching must both refuse rather than leave it behind as user content.
func TestSyncExtraFile_DamagedBlockRefusesImportAndDetach(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend")
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	damaged := strings.Replace(readFile(t, target), contentBlockEnd+"\n", "", 1)
	os.WriteFile(target, []byte(damaged), 0644)

	if _, err := SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import"), false, ""); err == nil || !strings.Contains(err.Error(), "damaged") {
		t.Fatalf("switch to import err = %v, want a damaged-block refusal", err)
	}
	if _, err := RestoreExtraTarget(f); err == nil || !strings.Contains(err.Error(), "damaged") {
		t.Fatalf("detach err = %v, want a damaged-block refusal", err)
	}
	if got := readFile(t, target); got != damaged {
		t.Fatalf("a refused change must leave the file alone:\n%s", got)
	}
}

// A block that created its file, then had the user's own lines added around
// it, leaves those lines on detach; the file is the user's from then on, so a
// later link attach and restore must put it back rather than delete it.
func TestRestoreExtraTarget_LastBlockLeavingHandsTheFileToTheUser(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	target := filepath.Join(tgt, "CLAUDE.md")
	block := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "append")
	if _, err := SyncExtraFile(block, false, ""); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(target, []byte("# Mine\n\n"+readFile(t, target)), 0644)
	if _, err := RestoreExtraTarget(block); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); got != "# Mine\n" {
		t.Fatalf("after detach =\n%s\nwant the user's lines", got)
	}

	linked := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "symlink")
	if _, err := SyncExtraFile(linked, false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreExtraTarget(linked); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); got != "# Mine\n" {
		t.Fatalf("after link restore =\n%s\nwant the user's file back", got)
	}
}

// A source whose fence never closes still gets a block that parses on the next sync.
func TestSyncExtraFile_SourceWithUnclosedFenceStaysSynced(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "Example:\n\n```sh\necho hi\n")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend")
	for i := 0; i < 2; i++ {
		if _, err := SyncExtraFile(f, false, ""); err != nil {
			t.Fatal(err)
		}
	}
	if got := ExtraFileStatus(f); got != "synced" {
		t.Errorf("status = %q, want synced", got)
	}
	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); got != "# Mine\n" {
		t.Fatalf("after detach =\n%s\nwant only the user's lines", got)
	}
}

// Switching to symlink with a damaged block would record the block as the
// user's restore point; the switch is refused instead.
func TestSyncExtraFile_DamagedBlockRefusesSwitchToLink(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	if _, err := SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend"), false, ""); err != nil {
		t.Fatal(err)
	}
	damaged := strings.Replace(readFile(t, target), contentBlockEnd+"\n", "", 1)
	os.WriteFile(target, []byte(damaged), 0644)

	if _, err := SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "symlink"), false, ""); err == nil || !strings.Contains(err.Error(), "damaged") {
		t.Fatalf("err = %v, want a damaged-block refusal", err)
	}
	if got := readFile(t, target); got != damaged {
		t.Fatalf("a refused switch must leave the file alone:\n%s", got)
	}
}

func TestSyncExtraFile_AppendAfterOpenFenceIsRefused(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	target := filepath.Join(tgt, "CLAUDE.md")
	mine := "# Mine\n\n```sh\necho unfinished\n"
	os.WriteFile(target, []byte(mine), 0644)
	if _, err := SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "append"), false, ""); err == nil || !strings.Contains(err.Error(), "fence") {
		t.Fatalf("err = %v, want an open-fence refusal", err)
	}
	if got := readFile(t, target); got != mine {
		t.Fatalf("a refused append must leave the file alone:\n%s", got)
	}
}

// A prepend body with an unclosed fence, followed by the user's own fenced
// code, still ends where it was written: the hash marks the real end marker.
func TestSyncExtraFile_UnclosedFenceBodyBeforeUserCodeStaysSynced(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "```sh\necho from source\n")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("```go\nfmt.Println()\n```\n"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend")
	for i := 0; i < 2; i++ {
		if _, err := SyncExtraFile(f, false, ""); err != nil {
			t.Fatal(err)
		}
	}
	if got := ExtraFileStatus(f); got != "synced" {
		t.Errorf("status = %q, want synced", got)
	}
}

// Two prepend blocks keep their order: the second is not misplaced just
// because the first sits above it.
func TestSyncExtraFile_SiblingPrependBlocksKeepTheirOrder(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "a")
	os.WriteFile(filepath.Join(src, "TEAM.md"), []byte("b"), 0644)
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	a := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend")
	b := NewExtraFile(src, "TEAM.md", tgt, "CLAUDE.md", "prepend")
	for _, f := range []ExtraFile{a, b} {
		if _, err := SyncExtraFile(f, false, ""); err != nil {
			t.Fatal(err)
		}
	}
	settled := readFile(t, target)
	for _, f := range []ExtraFile{a, b, a} {
		if _, err := SyncExtraFile(f, false, ""); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, target); got != settled {
			t.Fatalf("syncing %s again reordered the blocks:\n%s\nwant\n%s", f.Source, got, settled)
		}
	}
}

func TestSyncExtraFile_SourceWithMarkerLineIsRefused(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "before\n"+contentBlockEnd+"\nafter\n")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	if _, err := SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend"), false, ""); err == nil || !strings.Contains(err.Error(), "marker") {
		t.Fatalf("err = %v, want a marker-line refusal", err)
	}
	if got := readFile(t, target); got != "# Mine\n" {
		t.Fatalf("a refused sync must leave the file alone:\n%s", got)
	}
}

// A file a block created, with the user's lines added outside it, switched
// to symlink: restoring the link later puts those lines back.
func TestSyncExtraFile_CreatedBlockFileWithUserLinesSurvivesLinkRestore(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	target := filepath.Join(tgt, "CLAUDE.md")
	if _, err := SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend"), false, ""); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(target, []byte(readFile(t, target)+"\n# Mine\n"), 0644)

	linked := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "symlink")
	if _, err := SyncExtraFile(linked, false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreExtraTarget(linked); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); strings.TrimSpace(got) != "# Mine" {
		t.Fatalf("restored =\n%s\nwant the user's lines", got)
	}
}

func TestSyncExtraFile_ChangingPrependToAppendMovesTheBlock(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	if _, err := SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "prepend"), false, ""); err != nil {
		t.Fatal(err)
	}
	appended := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "append")
	if _, err := SyncExtraFile(appended, false, ""); err != nil {
		t.Fatal(err)
	}
	want := "# Mine\n\n" + contentBlockBegin(filepath.Join(src, "AGENTS.md"), "rule") + "\nrule\n" + contentBlockEnd + "\n"
	if got := readFile(t, target); got != want {
		t.Fatalf("content =\n%s\nwant the block moved below the user's lines\n%s", got, want)
	}
	if got := ExtraFileStatus(appended); got != "synced" {
		t.Errorf("status = %q, want synced", got)
	}
}

func TestExtraFileChanges_AppendShowsTheBlockSyncWrites(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "v1")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\n"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "append")
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(src, "AGENTS.md"), []byte("v2\n"), 0644)

	got, err := ExtraFileChanges(f, "", "CLAUDE.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Status != "modified" || !strings.Contains(got[0].Diff, "- v1") || !strings.Contains(got[0].Diff, "+ v2") {
		t.Fatalf("want the block changing from v1 to v2, got %+v", got)
	}
	if readFile(t, target) == "" || strings.Contains(readFile(t, target), "v2") {
		t.Fatal("showing the changes must not write the target")
	}
}

func TestExtraFileChanges_InSyncHasNone(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "rule")
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}

	got, err := ExtraFileChanges(f, "", "CLAUDE.md")
	if err != nil || len(got) != 0 {
		t.Fatalf("want no changes for a synced import, got %+v, %v", got, err)
	}
}

func TestRestoreExtraTarget_NeverSyncedLinkedSibling(t *testing.T) {
	owner, dot := setupLinkedExtraBlock(t, "append")
	edited := strings.Replace(readFile(t, dot), "\nrule\n", "\nedited\n", 1)
	if err := os.WriteFile(dot, []byte(edited), 0600); err != nil {
		t.Fatal(err)
	}
	f := NewExtraFile(filepath.Dir(owner.Source), "AGENTS.md", filepath.Dir(dot), "OTHER.md", "copy")
	if err := os.Symlink("guide.md", f.Target); err != nil {
		t.Fatal(err)
	}
	f.others = []ExtraFile{owner}
	if changed, err := RestoreExtraTarget(f); changed || err != nil {
		t.Fatalf("restore changed=%v err=%v", changed, err)
	}
	if dest, err := os.Readlink(f.Target); err != nil || dest != "guide.md" || readFile(t, dot) != edited {
		t.Fatal("restore changed the link or sibling block")
	}
}

func TestRestoreExtraTarget_RefusedLinkedBlockSwitch(t *testing.T) {
	for _, mode := range []string{"copy", "merge", "import", "append", "prepend"} {
		t.Run(mode+"/unedited", func(t *testing.T) {
			f, dot := setupLinkedExtraBlock(t, "prepend")
			f.Mode = mode
			if changed, err := RestoreExtraTarget(f); !changed || err != nil {
				t.Errorf("restore changed=%v err=%v", changed, err)
			}
			if dest, err := os.Readlink(f.Target); err != nil || dest != "guide.md" || readFile(t, dot) != "personal\n" {
				t.Fatalf("link=%q err=%v content=%q", dest, err, readFile(t, dot))
			}
		})
		for _, kind := range []string{"edited", "damaged", "duplicate"} {
			t.Run(mode+"/"+kind, func(t *testing.T) {
				f, dot := setupLinkedExtraBlock(t, "prepend")
				content := readFile(t, dot)
				edited, want := strings.Replace(content, "\nrule\n", "\nedited\n", 1), f.editedBlockError().Error()
				switch kind {
				case "damaged":
					edited, want = strings.Replace(content, contentBlockEnd+"\n", "", 1), "damaged"
				case "duplicate":
					edited, want = content+content, "twice"
				}
				if err := os.WriteFile(dot, []byte(edited), 0600); err != nil {
					t.Fatal(err)
				}
				f.Mode = mode
				_, syncErr := SyncExtraFile(f, false, "")
				if syncErr == nil || !strings.Contains(syncErr.Error(), want) || (kind == "edited" && syncErr.Error() != want) {
					t.Fatalf("sync error = %v, want %q", syncErr, want)
				}
				if _, err := PreviewDetach(f, nil); err == nil || err.Error() != syncErr.Error() {
					t.Errorf("detach preview error = %v, want %v", err, syncErr)
				}
				if changed, err := RestoreExtraTarget(f); changed || err == nil || err.Error() != syncErr.Error() {
					t.Errorf("restore changed=%v err=%v, want %v", changed, err, syncErr)
				}
				if dest, err := os.Readlink(f.Target); err != nil || dest != "guide.md" || readFile(t, dot) != edited {
					t.Fatal("restore changed the link or linked file")
				}
			})
		}
	}
}

func movedExtraFile(t *testing.T, mode string) ExtraFile {
	t.Helper()
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	src := filepath.Join(root, "skillshare")
	f := NewExtraFile(src, "note.md", root, "CLAUDE.md", mode)
	writeFile(t, filepath.Join(src, "config.yaml"), "")
	writeFile(t, f.Source, "team\n")
	return f
}

func TestSyncExtraFile_VisibleAfterRename(t *testing.T) {
	for _, mode := range []string{"append", "prepend"} {
		cases := []string{"duplicate", "remove", "edited duplicate"}
		if mode == "append" {
			cases = append(cases, "unchanged", "edited", "import", "copy")
		}
		for _, tc := range cases {
			t.Run(mode+"/"+tc, func(t *testing.T) {
				f := movedExtraFile(t, mode)
				old := renderContentBlock(f.beforeMove().blockSrc(), "team", "\n")
				current := renderContentBlock(f.blockSrc(), "team", "\n")
				if strings.HasPrefix(tc, "edited") {
					old = strings.Replace(old, "team", "edited", 1)
				}
				content := old
				if tc != "unchanged" && tc != "edited" {
					content = "personal\n\n" + old + "\n" + current
					if mode == "prepend" {
						content = current + "\n" + old + "\npersonal\n"
					}
				}
				writeFile(t, f.Target, content)
				if tc == "unchanged" && ExtraFileStatus(f) != "drift" {
					t.Error("stale marker reported synced")
				}
				if tc == "copy" {
					f.Mode = "copy"
					if _, err := SyncExtraFile(f, false, ""); err != nil {
						t.Fatal(err)
					}
				}
				if tc == "remove" {
					for _, previous := range []*string{nil, &content} {
						p, err := PreviewDetach(f, previous)
						if err != nil || p.Content != "personal\n" || readFile(t, f.Target) != content {
							t.Fatalf("preview: %+v, %v", p, err)
						}
					}
				}
				if tc == "remove" || tc == "copy" {
					if _, err := RestoreExtraTarget(f); err != nil || readFile(t, f.Target) != "personal\n" {
						t.Fatalf("restore: %v, %q", err, readFile(t, f.Target))
					}
					return
				}
				if tc == "import" {
					f.Mode = "import"
				}
				_, err := SyncExtraFile(f, false, "")
				got := readFile(t, f.Target)
				if strings.HasPrefix(tc, "edited") {
					if err == nil || got != content {
						t.Fatalf("expected refusal without changes, got %q, err=%v", got, err)
					}
					return
				}
				want := strings.Replace(content, old+"\n", "", 1)
				if tc == "unchanged" {
					want = current
				}
				if tc == "import" {
					want, _ = addImportLine("personal\n", f.importLine())
				}
				if err != nil || got != want {
					t.Fatalf("want %q, got %q, err=%v", want, got, err)
				}
			})
		}
	}
}

func TestVisibleAfterRenameImport(t *testing.T) {
	for _, both := range []bool{false, true} {
		f := movedExtraFile(t, "import")
		content, _ := addImportLine("personal\n", f.beforeMove().importLine())
		if both {
			content, _ = addImportLine(content, f.importLine())
		}
		writeFile(t, f.Target, "heading\n"+content)
		if got := ExtraFileStatus(f); got != "drift" {
			t.Errorf("both=%v: status %s", both, got)
		}
		want, _ := addImportLine("personal\n", f.importLine())
		if _, err := SyncExtraFile(f, false, ""); err != nil || readFile(t, f.Target) != "heading\n"+want {
			t.Errorf("both=%v: %v, %q", both, err, readFile(t, f.Target))
		}
	}
}

func TestVisibleAfterRenameFileLink(t *testing.T) {
	f := movedExtraFile(t, "symlink")
	old := f.beforeMove()
	writeFile(t, old.Source, "team\n")
	writeFile(t, f.Target, "personal\n")
	if _, err := SyncExtraFile(old, false, ""); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(old.Source); err != nil {
		t.Fatal(err)
	}
	if r, err := SyncExtraFile(f, true, ""); err != nil || len(r.Warnings) > 0 {
		t.Errorf("preview: %+v %v", r, err)
	}
	if ok, err := RestoreExtraTarget(f); err != nil || !ok || readFile(t, f.Target) != "personal\n" {
		t.Errorf("restore: %v %v", ok, err)
	}
}

func TestVisibleLivePersonalLink(t *testing.T) {
	f := movedExtraFile(t, "symlink")
	old := f.beforeMove()
	writeFile(t, old.Source, "personal\n")
	if err := os.Symlink(old.Source, f.Target); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if got, err := os.Readlink(f.Target); err != nil || got != old.Source {
		t.Errorf("restored link = %q, %v, want %q", got, err, old.Source)
	}
}

func TestVisibleModeSwitch(t *testing.T) {
	for _, tc := range []struct{ from, to, action string }{
		{"symlink", "import", "sync"},
		{"symlink", "append", "sync"},
		{"symlink", "import", "remove"},
		{"symlink", "append", "remove"},
		{"import", "copy", "sync"},
		{"import", "copy", "return"},
	} {
		t.Run(tc.from+"/"+tc.to+"/"+tc.action, func(t *testing.T) {
			f := movedExtraFile(t, tc.from)
			old := f.beforeMove()
			writeFile(t, old.Source, "team\n")
			writeFile(t, f.Target, "personal\n")
			syncFile := func(file ExtraFile) {
				t.Helper()
				if _, err := SyncExtraFile(file, false, ""); err != nil {
					t.Fatal(err)
				}
			}
			if tc.action == "return" {
				old.Mode = "copy"
				syncFile(old)
				old.Mode = "import"
			}
			syncFile(old)
			if tc.action == "return" {
				writeFile(t, f.Target, "heading\n"+readFile(t, f.Target))
			}
			if err := os.Remove(old.Source); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(filepath.Dir(old.Source)); err != nil {
				t.Fatal(err)
			}
			f.Mode = tc.to
			if tc.action != "remove" {
				syncFile(f)
				if tc.from == "symlink" && ExtraFileStatus(f) != "synced" {
					t.Error("replacement not synced")
				}
			}
			want := "personal\n"
			if tc.action == "return" {
				f.Mode = "import"
				syncFile(f)
				want = "heading\n" + want
			}
			if ok, err := RestoreExtraTarget(f); err != nil || !ok {
				t.Fatalf("restore: %v %v", ok, err)
			}
			if got := readFile(t, f.Target); got != want {
				t.Fatalf("want %q, got %q", want, got)
			}
		})
	}
}

func TestVisibleCoexistingSources(t *testing.T) {
	for _, mode := range []string{"import", "append"} {
		t.Run(mode, func(t *testing.T) {
			f := movedExtraFile(t, mode)
			old := f.beforeMove()
			writeFile(t, old.Source, "personal\n")
			if _, err := SyncExtraFile(old, false, ""); err != nil {
				t.Fatal(err)
			}
			original := readFile(t, f.Target)
			if _, err := SyncExtraFile(f, false, ""); err != nil {
				t.Fatal(err)
			}
			got := readFile(t, f.Target)
			if mode == "import" && (!old.hasImport(got) || !f.hasImport(got)) ||
				mode == "append" && (!strings.Contains(got, original) || !strings.Contains(got, "team")) {
				t.Fatalf("lost a live source: %q", got)
			}
		})
	}
}

func TestVisibleAfterRenameImportWithSpaces(t *testing.T) {
	f := movedExtraFile(t, "import")
	f.Source = filepath.Join(filepath.Dir(f.Source), "shared note.md")
	writeFile(t, f.Source, "team\n")
	old := f.beforeMove()
	for _, line := range []string{old.importLine(), "@" + old.Source} {
		content, _ := addImportLine("personal\n", line)
		writeFile(t, f.Target, content)
		want, _ := addImportLine("personal\n", f.importLine())
		if _, err := SyncExtraFile(f, false, ""); err != nil || readFile(t, f.Target) != want {
			t.Fatalf("migrating %q: %v, got %q", line, err, readFile(t, f.Target))
		}
	}
}
