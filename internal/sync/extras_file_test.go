package sync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// setupExtraFileTest writes AGENTS.md into a source dir and points the backup
// store at a temp state dir.
func setupExtraFileTest(t *testing.T, content string) (srcDir, tgtDir string) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	srcDir, tgtDir = setupExtrasTest(t, map[string]string{"AGENTS.md": content, "other.md": "not synced"})
	return srcDir, tgtDir
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestDiscoverExtraSource_SingleFile(t *testing.T) {
	src, _ := setupExtraFileTest(t, "# agents")
	files, err := DiscoverExtraSource(src, "AGENTS.md")
	if err != nil || len(files) != 1 || files[0] != "AGENTS.md" {
		t.Fatalf("files = %v, err = %v", files, err)
	}
	if _, err := DiscoverExtraSource(src, "MISSING.md"); err == nil {
		t.Fatal("expected error for missing source file")
	}
}

func TestSyncExtraFile_SymlinkWithAs(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "symlink")

	res, err := SyncExtraFile(f, false, "")
	if err != nil || res.Synced != 1 {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	dest, err := os.Readlink(filepath.Join(tgt, "CLAUDE.md"))
	if err != nil || dest != filepath.Join(src, "AGENTS.md") {
		t.Fatalf("link = %q, err = %v", dest, err)
	}
	if _, err := os.Lstat(filepath.Join(tgt, "other.md")); !os.IsNotExist(err) {
		t.Error("only the extra's file should be synced")
	}
	if got := ExtraFileStatus(f); got != "synced" {
		t.Errorf("status = %q, want synced", got)
	}
}

func TestSyncExtraFile_Copy(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	f := NewExtraFile(src, "AGENTS.md", tgt, "", "copy")

	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(tgt, "AGENTS.md")); got != "# agents" {
		t.Fatalf("copied content = %q", got)
	}
	if got := ExtraFileStatus(f); got != "synced" {
		t.Errorf("status = %q, want synced", got)
	}
}

func TestSyncExtraFile_DryRunChangesNothing(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	f := NewExtraFile(src, "AGENTS.md", tgt, "", "import")
	if _, err := SyncExtraFile(f, true, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(tgt, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatal("dry run must not create the target")
	}
}

func TestExtraFileStatus_NoSource(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "x")
	f := NewExtraFile(src, "MISSING.md", tgt, "", "merge")
	if got := ExtraFileStatus(f); got != "no source" {
		t.Errorf("status = %q, want no source", got)
	}
}

func TestSyncExtraFile_BacksUpThenReplaces(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("my own rules"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "merge")

	res, err := SyncExtraFile(f, false, "")
	if err != nil || res.Synced != 1 {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	if info, _ := os.Lstat(target); info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("target should be replaced by a symlink without --force")
	}
	if len(res.Warnings) == 0 {
		t.Error("expected a warning that the file was backed up")
	}

	restored, err := RestoreExtraTarget(f)
	if err != nil || !restored {
		t.Fatalf("restored = %v, err = %v", restored, err)
	}
	info, _ := os.Lstat(target)
	if info.Mode()&os.ModeSymlink != 0 || readFile(t, target) != "my own rules" {
		t.Fatal("restore should bring back the backed-up file")
	}
}

func TestRestoreExtraTarget_NoBackupRemovesOnlyOurLink(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	f := NewExtraFile(src, "AGENTS.md", tgt, "", "merge")
	SyncExtraFile(f, false, "")

	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(tgt, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatal("our symlink should be removed")
	}
	if readFile(t, filepath.Join(src, "AGENTS.md")) != "# agents" {
		t.Fatal("source must be untouched")
	}
}

func TestRestoreExtraTarget_AfterResolvingEditRestoresPreAttachState(t *testing.T) {
	for _, resolve := range []func(ExtraFile, string) error{CollectBackExtraFile, ReapplyExtraFile} {
		src, tgt := setupExtraFileTest(t, "# agents")
		target := filepath.Join(tgt, "AGENTS.md")
		f := NewExtraFile(src, "AGENTS.md", tgt, "", "merge")
		SyncExtraFile(f, false, "")
		os.Remove(target)
		os.WriteFile(target, []byte("# agents\nlocal edit"), 0644)

		if err := resolve(f, ""); err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreExtraTarget(f); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(target); !os.IsNotExist(err) {
			t.Fatal("the target had no file before it was attached, so restore must leave none")
		}
	}
}

func TestRestoreExtraTarget_AfterResolvingIdenticalCopyEdit(t *testing.T) {
	for _, tc := range []struct {
		name    string
		resolve func(ExtraFile, string) error
		want    string
	}{
		{"reapply", ReapplyExtraFile, "shared"},
		{"collect", CollectBackExtraFile, "edited"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, tgt := setupExtraFileTest(t, "shared")
			f := NewExtraFile(src, "AGENTS.md", tgt, "", "copy")
			writeFile(t, f.Target, "shared")
			if _, err := SyncExtraFile(f, false, ""); err != nil {
				t.Fatal(err)
			}
			writeFile(t, f.Target, "edited")
			if err := tc.resolve(f, ""); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, f.Target); got != tc.want || readFile(t, f.Source) != tc.want {
				t.Fatalf("source and target should both contain %q after %s", tc.want, tc.name)
			}
			if _, err := RestoreExtraTarget(f); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, f.Target); got != "shared" {
				t.Fatalf("after detach = %q, want shared", got)
			}
		})
	}
}

func TestExtraFileStatus_SourceEditAfterCollectingUnattachedCopy(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "shared")
	f := NewExtraFile(src, "AGENTS.md", tgt, "", "copy")
	writeFile(t, f.Target, "local")
	if err := CollectBackExtraFile(f, ""); err != nil {
		t.Fatal(err)
	}
	writeFile(t, f.Source, "updated")
	if got := ExtraFileStatus(f); got != "drift" {
		t.Fatalf("status = %q, want drift", got)
	}
	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, f.Target); got != "local" {
		t.Fatalf("restored target = %q, want local", got)
	}
}

func TestRestoreExtraTarget_KeepsUserFile(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	target := filepath.Join(tgt, "AGENTS.md")
	os.WriteFile(target, []byte("user edit"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "", "merge")

	restored, err := RestoreExtraTarget(f)
	if err != nil || restored {
		t.Fatalf("restored = %v, err = %v", restored, err)
	}
	if readFile(t, target) != "user edit" {
		t.Fatal("a file skillshare did not create must stay")
	}
}

const importBegin = "<!-- skillshare:instructions:begin -->"
const importEnd = "<!-- skillshare:instructions:end -->"

func TestSyncExtraFile_ImportIdempotent(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("# Mine\nkeep me\n"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")

	for i := 0; i < 2; i++ {
		if _, err := SyncExtraFile(f, false, ""); err != nil {
			t.Fatal(err)
		}
	}
	want := importBegin + "\n@" + filepath.Join(src, "AGENTS.md") + "\n" + importEnd + "\n\n# Mine\nkeep me\n"
	if got := readFile(t, target); got != want {
		t.Fatalf("content =\n%s\nwant\n%s", got, want)
	}
	if got := ExtraFileStatus(f); got != "synced" {
		t.Errorf("status = %q, want synced", got)
	}
}

func TestSyncExtraFile_ImportEscapesSpaces(t *testing.T) {
	_, tgt := setupExtraFileTest(t, "# agents")
	src := filepath.Join(t.TempDir(), "Mobile Documents", "personal")
	if err := os.MkdirAll(src, 0755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(src, "AGENTS.md"), []byte("# agents"), 0644)
	target := filepath.Join(tgt, "CLAUDE.md")
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")

	unescaped := "@" + filepath.Join(src, "AGENTS.md")
	escaped := "@" + strings.ReplaceAll(filepath.ToSlash(filepath.Join(src, "AGENTS.md")), " ", `\ `)
	block := func(lines ...string) string {
		return importBegin + "\n" + strings.Join(lines, "\n") + "\n" + importEnd + "\n\n# Mine\n"
	}
	cases := []struct{ name, before, want, restored string }{
		{"new line", "# Mine\n", block(escaped), "# Mine\n"},
		{"line of an earlier version", block(unescaped, "@/x/TEAM.md"), block(escaped, "@/x/TEAM.md"), block("@/x/TEAM.md")},
		{"line fixed by hand and added again", block(escaped, unescaped), block(escaped), "# Mine\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			os.WriteFile(target, []byte(tc.before), 0644)
			for i := 0; i < 2; i++ {
				if _, err := SyncExtraFile(f, false, ""); err != nil {
					t.Fatal(err)
				}
				if got := readFile(t, target); got != tc.want {
					t.Fatalf("content =\n%s\nwant\n%s", got, tc.want)
				}
			}
			if got := ExtraFileStatus(f); got != "synced" {
				t.Errorf("status = %q, want synced", got)
			}
			if _, err := RestoreExtraTarget(f); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, target); got != tc.restored {
				t.Errorf("restored = %q, want %q", got, tc.restored)
			}
		})
	}

	// An earlier version's line does not load, and goes even without a sync first.
	os.WriteFile(target, []byte(block(unescaped)), 0644)
	if got := ExtraFileStatus(f); got != "drift" {
		t.Errorf("status = %q, want drift", got)
	}
	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); got != "# Mine\n" {
		t.Errorf("restored = %q, want only the user lines", got)
	}

	// Another mode replaces it too, and a block still names the plain path.
	for _, mode := range []string{"append", "copy"} {
		os.WriteFile(target, []byte(block(unescaped)), 0644)
		other := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", mode)
		if _, err := SyncExtraFile(other, false, ""); err != nil {
			t.Fatal(err)
		}
		got := readFile(t, target)
		if strings.Contains(got, unescaped) || mode == "append" && !strings.Contains(got, `src="`+filepath.ToSlash(unescaped[1:])+`"`) {
			t.Errorf("%s: target = %q", mode, got)
		}
		if _, err := RestoreExtraTarget(other); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, target); got != "# Mine\n" {
			t.Errorf("%s: restored = %q, want only the user lines", mode, got)
		}
	}
}

func TestSyncExtraFile_ImportTwoExtrasThenRemoveOne(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	os.WriteFile(filepath.Join(src, "TEAM.md"), []byte("# team"), 0644)
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("outside\n"), 0644)
	a := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")
	b := NewExtraFile(src, "TEAM.md", tgt, "CLAUDE.md", "import")
	SyncExtraFile(a, false, "")
	SyncExtraFile(b, false, "")

	lineA := "@" + filepath.Join(src, "AGENTS.md")
	lineB := "@" + filepath.Join(src, "TEAM.md")
	want := importBegin + "\n" + lineA + "\n" + lineB + "\n" + importEnd + "\n\noutside\n"
	if got := readFile(t, target); got != want {
		t.Fatalf("content =\n%s\nwant\n%s", got, want)
	}

	if _, err := RestoreExtraTarget(a); err != nil {
		t.Fatal(err)
	}
	want = importBegin + "\n" + lineB + "\n" + importEnd + "\n\noutside\n"
	if got := readFile(t, target); got != want {
		t.Fatalf("after removing a =\n%s\nwant\n%s", got, want)
	}

	RestoreExtraTarget(b)
	if got := readFile(t, target); got != "outside\n" {
		t.Fatalf("after removing both = %q, want only outside content", got)
	}
}

func TestSyncExtraFile_ImportCreatedFileRemovedWhenEmpty(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")
	SyncExtraFile(f, false, "")
	target := filepath.Join(tgt, "CLAUDE.md")
	if !strings.HasPrefix(readFile(t, target), importBegin) {
		t.Fatal("import should create the target file with the block")
	}

	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Fatal("a file skillshare created should be deleted once empty")
	}
}

func TestExtraFileStatus_ModifiedThenResolve(t *testing.T) {
	for _, resolution := range []string{"collect", "reapply"} {
		t.Run(resolution, func(t *testing.T) {
			src, tgt := setupExtraFileTest(t, "# agents")
			f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "symlink")
			SyncExtraFile(f, false, "")
			target := filepath.Join(tgt, "CLAUDE.md")
			os.Remove(target)
			os.WriteFile(target, []byte("edited in tool"), 0644)

			if got := ExtraFileStatus(f); got != "modified" {
				t.Fatalf("status = %q, want modified", got)
			}

			var err error
			wantSource := "# agents"
			if resolution == "collect" {
				err = CollectBackExtraFile(f, "")
				wantSource = "edited in tool"
			} else {
				err = ReapplyExtraFile(f, "")
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := ExtraFileStatus(f); got != "synced" {
				t.Errorf("status after %s = %q, want synced", resolution, got)
			}
			if got := readFile(t, filepath.Join(src, "AGENTS.md")); got != wantSource {
				t.Errorf("source = %q, want %q", got, wantSource)
			}
			if resolution == "reapply" {
				drift, _ := os.ReadDir(filepath.Join(extraBackupDir(target), "drift"))
				if len(drift) != 1 {
					t.Error("reapply should keep the edited file as a drift backup")
				}
			}
		})
	}
}

// driftBackups returns the contents of the drift backups kept for target.
func driftBackups(t *testing.T, target string) []string {
	t.Helper()
	dir := filepath.Join(extraBackupDir(target), "drift")
	var out []string
	for _, name := range extraBackupNames(dir) {
		out = append(out, readFile(t, filepath.Join(dir, name)))
	}
	return out
}

func TestSyncExtraFile_ModifiedTargetKeptAsDriftNotRestorePoint(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	target := filepath.Join(tgt, "AGENTS.md")
	os.WriteFile(target, []byte("my own rules"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "", "merge")
	SyncExtraFile(f, false, "")
	os.Remove(target)
	os.WriteFile(target, []byte("edited in tool"), 0644)

	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	if got := driftBackups(t, target); len(got) != 1 || got[0] != "edited in tool" {
		t.Fatalf("drift backups = %q, want the edit", got)
	}
	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); got != "my own rules" {
		t.Fatalf("restored %q, want the pre-attach file", got)
	}
}

func TestRestoreExtraTarget_ModifiedTargetKeepsEditAsDrift(t *testing.T) {
	for _, before := range []string{"", "my own rules"} {
		t.Run("before="+before, func(t *testing.T) {
			src, tgt := setupExtraFileTest(t, "# agents")
			target := filepath.Join(tgt, "AGENTS.md")
			if before != "" {
				os.WriteFile(target, []byte(before), 0644)
			}
			f := NewExtraFile(src, "AGENTS.md", tgt, "", "symlink")
			SyncExtraFile(f, false, "")
			os.Remove(target)
			os.WriteFile(target, []byte("edited in tool"), 0644)

			restored, err := RestoreExtraTarget(f)
			if err != nil || !restored {
				t.Fatalf("restored = %v, err = %v", restored, err)
			}
			if before == "" {
				if _, err := os.Lstat(target); !os.IsNotExist(err) {
					t.Fatal("no file existed before attach, so restore must remove it")
				}
			} else if got := readFile(t, target); got != before {
				t.Fatalf("restored %q, want %q", got, before)
			}
			if got := driftBackups(t, target); len(got) != 1 || got[0] != "edited in tool" {
				t.Fatalf("drift backups = %q, want the edit", got)
			}
		})
	}
}

func TestRestoreExtraTarget_NoFileAtAttachIgnoresOlderBackup(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	target := filepath.Join(tgt, "AGENTS.md")
	os.WriteFile(target, []byte("old content"), 0644)
	if err := BackupFile(target, BackupReasonEdit); err != nil {
		t.Fatal(err)
	}
	os.Remove(target)
	f := NewExtraFile(src, "AGENTS.md", tgt, "", "merge")
	SyncExtraFile(f, false, "")

	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Fatalf("restore put back %q; no file existed at attach time", readFile(t, target))
	}
}

func TestRestoreExtraTarget_PutsBackForeignSymlink(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	dotfile := filepath.Join(t.TempDir(), "dotfiles-AGENTS.md")
	os.WriteFile(dotfile, []byte("dotfiles rules"), 0644)
	target := filepath.Join(tgt, "AGENTS.md")
	os.Symlink(dotfile, target)
	f := NewExtraFile(src, "AGENTS.md", tgt, "", "merge")
	SyncExtraFile(f, false, "")

	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if dest, err := os.Readlink(target); err != nil || dest != dotfile {
		t.Fatalf("link = %q, err = %v; want the user's symlink back", dest, err)
	}
}

func TestSyncExtraFile_ReattachAfterConfigOnlyDetachTakesFreshRestorePoint(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	target := filepath.Join(tgt, "AGENTS.md")
	os.WriteFile(target, []byte("v1"), 0644)
	f := NewExtraFile(src, "AGENTS.md", tgt, "", "merge")
	SyncExtraFile(f, false, "")
	ForgetExtraTarget(f) // detached from config without restoring
	os.Remove(target)
	os.WriteFile(target, []byte("v2"), 0644)

	SyncExtraFile(f, false, "")
	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); got != "v2" {
		t.Fatalf("restored %q, want the file present at the second attach", got)
	}
}

func TestRestoreExtraTarget_SymlinkToImportKeepsRestorePoint(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("mine"), 0644)
	SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "symlink"), false, "")
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}

	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); got != "mine" {
		t.Fatalf("restored %q, want the pre-attach file", got)
	}
}

func TestRestoreExtraTarget_ModeSwitchKeepsUserFile(t *testing.T) {
	for _, modes := range [][2]string{{"import", "symlink"}, {"copy", "symlink"}, {"symlink", "copy"}, {"copy", "import"}, {"import", "copy"}} {
		t.Run(modes[0]+"->"+modes[1], func(t *testing.T) {
			src, tgt := setupExtraFileTest(t, "# agents")
			target := filepath.Join(tgt, "CLAUDE.md")
			os.WriteFile(target, []byte("mine"), 0644)
			SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", modes[0]), false, "")
			f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", modes[1])
			if _, err := SyncExtraFile(f, false, ""); err != nil {
				t.Fatal(err)
			}

			if _, err := RestoreExtraTarget(f); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, target); got != "mine" {
				t.Fatalf("restored %q, want the pre-attach file", got)
			}
		})
	}
}

func TestSyncExtraFile_SwitchBackToImportRestoresUserLines(t *testing.T) {
	for _, via := range []string{"copy", "symlink"} {
		t.Run("import->"+via+"->import", func(t *testing.T) {
			src, tgt := setupExtraFileTest(t, "# agents")
			target := filepath.Join(tgt, "CLAUDE.md")
			os.WriteFile(target, []byte("mine\n"), 0644)
			imp := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")
			SyncExtraFile(imp, false, "")
			attached := readFile(t, target)
			SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", via), false, "")

			if _, err := SyncExtraFile(imp, false, ""); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, target); got != attached {
				t.Fatalf("after switching back = %q, want %q", got, attached)
			}
			if _, err := RestoreExtraTarget(imp); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, target); got != "mine\n" {
				t.Errorf("restored %q, want the original file", got)
			}
		})
	}
}

func TestSyncExtraFile_SwitchBackToImportBacksUpEditedCopy(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("mine\n"), 0644)
	imp := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")
	SyncExtraFile(imp, false, "")
	SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "copy"), false, "")
	os.WriteFile(target, []byte("edited in copy mode"), 0644)

	if _, err := SyncExtraFile(imp, false, ""); err != nil {
		t.Fatal(err)
	}

	if got := driftBackups(t, target); len(got) != 1 || got[0] != "edited in copy mode" {
		t.Errorf("drift = %v, want the edit", got)
	}
	if got := readFile(t, target); !strings.HasSuffix(got, "\nmine\n") {
		t.Errorf("target = %q, want the user lines back", got)
	}
}

func TestSyncExtraFile_SwitchBackToImportKeepsOtherImports(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "# agents")
	os.WriteFile(filepath.Join(src, "TEAM.md"), []byte("# team"), 0644)
	target := filepath.Join(tgt, "CLAUDE.md")
	os.WriteFile(target, []byte("mine\n"), 0644)
	a := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")
	b := NewExtraFile(src, "TEAM.md", tgt, "CLAUDE.md", "import")
	SyncExtraFile(a, false, "")
	SyncExtraFile(b, false, "")
	SyncExtraFile(NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "copy"), false, "")
	SyncExtraFile(b, false, "")

	if _, err := SyncExtraFile(a, false, ""); err != nil {
		t.Fatal(err)
	}

	got := readFile(t, target)
	if len(ManagedImportLines(got)) != 4 || !strings.Contains(got, a.ImportLine()) || !strings.Contains(got, b.ImportLine()) || !strings.HasSuffix(got, "\nmine\n") {
		t.Errorf("target = %q, want both imports in one block and the user lines", got)
	}
}

func TestSyncExtraFile_SwitchBackToImportKeepsEditsMadeInImportMode(t *testing.T) {
	for _, via := range []string{"copy", "symlink"} {
		t.Run("import->"+via+"->import", func(t *testing.T) {
			src, tgt := setupExtraFileTest(t, "# agents")
			target := filepath.Join(tgt, "CLAUDE.md")
			os.WriteFile(target, []byte("A\n"), 0644)
			imp := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")
			other := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", via)
			// Leave import once so the attach-time restore point holds only A.
			SyncExtraFile(imp, false, "")
			SyncExtraFile(other, false, "")
			SyncExtraFile(imp, false, "")
			os.WriteFile(target, []byte(readFile(t, target)+"B\n"), 0644)
			before := readFile(t, target)

			SyncExtraFile(other, false, "")
			if _, err := SyncExtraFile(imp, false, ""); err != nil {
				t.Fatal(err)
			}

			if got := readFile(t, target); got != before {
				t.Fatalf("after switching back = %q, want %q", got, before)
			}
			if _, err := RestoreExtraTarget(imp); err != nil {
				t.Fatal(err)
			}
			// Import-mode restore drops only the import line, as it would have
			// before the switch: A plus the edit made in import mode.
			if got := readFile(t, target); got != "A\nB\n" {
				t.Errorf("restored %q, want the file as left in import mode", got)
			}
		})
	}
}

func TestSyncExtraFile_ModeSwitchPreservesEmptyImportBase(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "shared")
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "copy")
	os.WriteFile(f.Target, []byte("old local content"), 0644)
	run := func(mode string) {
		t.Helper()
		f.Mode = mode
		if _, err := SyncExtraFile(f, false, ""); err != nil {
			t.Fatal(err)
		}
	}
	run("copy")
	run("import")
	only, _ := addImportLine("", f.importLine())
	os.WriteFile(f.Target, []byte(only), 0644)
	run("copy")
	run("import")
	if got := readFile(t, f.Target); strings.Contains(got, "old local content") {
		t.Fatalf("deleted import content resurrected: %q", got)
	}
}

func TestRestoreExtraTarget_ModeChangedBeforeSyncRemovesEarlierBlockOrImport(t *testing.T) {
	cases := [][2]string{
		{"import", "copy"},
		{"import", "merge"},
		{"import", "append"},
		{"append", "copy"},
		{"append", "merge"},
		{"prepend", "merge"},
		{"prepend", "copy"},
	}
	for _, tc := range cases {
		t.Run(tc[0]+"->"+tc[1], func(t *testing.T) {
			src, tgt := setupExtraFileTest(t, "Shared text\n")
			target := filepath.Join(tgt, "CLAUDE.md")
			os.WriteFile(target, []byte("My own rules\n"), 0644)

			synced := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", tc[0])
			if _, err := SyncExtraFile(synced, false, ""); err != nil {
				t.Fatal(err)
			}

			removed := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", tc[1])
			preview := PreviewRestoreExtraTarget(removed)
			if preview.Kind != RestoreKindContent || strings.TrimSpace(preview.Content) != "My own rules" {
				t.Fatalf("preview = %+v, want user content only", preview)
			}

			changed, err := RestoreExtraTarget(removed)
			if err != nil {
				t.Fatal(err)
			}
			if !changed {
				t.Fatalf("RestoreExtraTarget reported changed=false")
			}
			if got := readFile(t, target); strings.TrimSpace(got) != "My own rules" {
				t.Fatalf("after remove = %q, want %q", got, "My own rules")
			}
		})
	}
}

func TestRestoreExtraTarget_UnsyncedBlockPreservesSibling(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "Shared text\n")
	first := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "append")
	if _, err := SyncExtraFile(first, false, ""); err != nil {
		t.Fatal(err)
	}
	want := readFile(t, first.Target)
	second := NewExtraFile(src, "other.md", tgt, "CLAUDE.md", "append")
	if p := PreviewRestoreExtraTarget(second); p.Kind != RestoreKindContent || p.Content != want {
		t.Errorf("removing an unsynced sibling should preserve the target, got %q", p.Kind)
	}
	if changed, err := RestoreExtraTarget(second); err != nil || changed {
		t.Errorf("unexpected removal: changed=%v err=%v", changed, err)
	}
	if got := readFile(t, first.Target); got != want {
		t.Fatalf("sibling content changed: %q", got)
	}
}

func TestRestoreExtraTarget_PreviousImportThroughUserLink(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "Shared text\n")
	dot := filepath.Join(t.TempDir(), "dotfile")
	const original = "User rules\n"
	if err := os.WriteFile(dot, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	f := NewExtraFile(src, "AGENTS.md", tgt, "CLAUDE.md", "import")
	if err := os.Symlink(dot, f.Target); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	f.Mode = "copy"
	if p := PreviewRestoreExtraTarget(f); p.Kind != RestoreKindContent || p.Content != original {
		t.Errorf("unexpected preview: %+v", p)
	}
	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if link, err := os.Readlink(f.Target); err != nil || link != dot || readFile(t, dot) != original {
		t.Fatalf("expected original linked dotfile: %q, %v", link, err)
	}
}

func TestSyncExtraFile_GooseLinkWarning(t *testing.T) {
	t.Run("project link to a folder outside", func(t *testing.T) {
		src, _ := setupExtraFileTest(t, "team")
		f := NewExtraFile(src, "AGENTS.md", t.TempDir(), ".goosehints", "merge")
		for range 2 {
			res, err := SyncExtraFile(f, false, filepath.Dir(src))
			if err != nil {
				t.Fatal(err)
			}
			if w := res.FileWarnings; len(w) != 1 || w[0].Code != "goose_link" {
				t.Fatalf("expected Goose link warning, got %v", w)
			}
		}
	})

	t.Run("folder in the way", func(t *testing.T) {
		src, tgt := setupExtraFileTest(t, "team")
		f := NewExtraFile(src, "AGENTS.md", tgt, ".goosehints", "merge")
		if err := os.Mkdir(f.Target, 0755); err != nil {
			t.Fatal(err)
		}
		res, err := SyncExtraFile(f, false, "")
		if err != nil {
			t.Fatal(err)
		}
		if len(res.FileWarnings) != 1 || res.FileWarnings[0].Code != "target_directory" {
			t.Fatalf("expected only the folder warning, since no link was made, got %v", res.FileWarnings)
		}
	})

	t.Run("inside project", func(t *testing.T) {
		src, tgt := setupExtraFileTest(t, "team")
		f := NewExtraFile(src, "AGENTS.md", tgt, ".goosehints", "merge")
		res, err := SyncExtraFile(f, false, filepath.Dir(src))
		if err != nil {
			t.Fatal(err)
		}
		if len(res.FileWarnings) != 0 {
			t.Fatalf("unexpected warnings: %v", res.FileWarnings)
		}
	})

	for _, tc := range []struct {
		name, mode string
		warn       bool
	}{
		{".goosehints", "symlink", true},
		{".goosehints", "merge", true},
		{".goosehints", "copy", false},
		{"AGENTS.md", "symlink", false},
	} {
		t.Run(tc.name+"/"+tc.mode, func(t *testing.T) {
			src, tgt := setupExtraFileTest(t, "team")
			f := NewExtraFile(src, "AGENTS.md", tgt, tc.name, tc.mode)
			for range 2 {
				res, err := SyncExtraFile(f, false, "")
				if err != nil {
					t.Fatal(err)
				}
				w := res.FileWarnings
				if tc.warn {
					if len(w) != 1 || w[0].Code != "goose_link" || w[0].Params["path"] != f.Target {
						t.Fatalf("expected Goose link warning, got %v", w)
					}
				} else if len(w) != 0 {
					t.Fatalf("unexpected warnings: %v", w)
				}
			}
		})
	}
}

func TestSyncExtraFile_IdenticalCopyKeepsOriginal(t *testing.T) {
	src, tgt := setupExtraFileTest(t, "team")
	f := NewExtraFile(src, "AGENTS.md", tgt, ".goosehints", "copy")
	if err := os.WriteFile(f.Target, []byte("team"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncExtraFile(f, false, ""); err != nil {
		t.Fatal(err)
	}
	if !isOurExtraCopy(f.Target) {
		t.Fatal("identical copy was not recorded")
	}
	if _, err := RestoreExtraTarget(f); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, f.Target); got != "team" {
		t.Errorf("restored hints = %q", got)
	}
}
