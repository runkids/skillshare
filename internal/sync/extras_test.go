package sync

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/utils"
)

// setupExtrasTest creates source and target directories under a temp root.
// It writes the given files (relative paths) into the source directory.
func setupExtrasTest(t *testing.T, files map[string]string) (srcDir, tgtDir string) {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	tmp := t.TempDir()
	srcDir = filepath.Join(tmp, "extras-source")
	tgtDir = filepath.Join(tmp, "extras-target")
	os.MkdirAll(srcDir, 0755)
	os.MkdirAll(tgtDir, 0755)
	for rel, content := range files {
		full := filepath.Join(srcDir, rel)
		os.MkdirAll(filepath.Dir(full), 0755)
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}
	return
}

// --- DiscoverExtraFiles tests ---

func TestDiscoverExtraFiles(t *testing.T) {
	src, _ := setupExtrasTest(t, map[string]string{
		"flat.txt":          "hello",
		"nested/deep.md":    "# deep",
		".git/config":       "should be skipped",
		".git/hooks/pre-ci": "skip",
	})

	files, err := DiscoverExtraFiles(src)
	if err != nil {
		t.Fatal(err)
	}

	// Should find flat.txt and nested/deep.md, skip .git/**
	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %d: %v", len(files), files)
	}

	expected := map[string]bool{
		"flat.txt":                         true,
		filepath.Join("nested", "deep.md"): true,
	}
	for _, f := range files {
		if !expected[f] {
			t.Errorf("unexpected file: %q", f)
		}
	}
}

// TestDiscoverExtraFiles_SkipsMetadata verifies skillshare's reserved
// .metadata.json tracking store is never discovered, so it cannot be synced or
// transformed into a target (e.g. installed-agent dirs carry one).
func TestDiscoverExtraFiles_SkipsMetadata(t *testing.T) {
	src, _ := setupExtrasTest(t, map[string]string{
		"agent.md":       "# Agent",
		".metadata.json": `{"version":1,"entries":{}}`,
	})

	files, err := DiscoverExtraFiles(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0] != "agent.md" {
		t.Errorf("expected only [agent.md], got %v", files)
	}
}

// --- syncExtraDir merge mode tests ---

func TestSyncExtra_MergeMode(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"rules.md":   "# Rules",
		"config.yml": "key: value",
	})

	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 2 {
		t.Errorf("expected 2 synced, got %d", result.Synced)
	}

	// Verify symlinks exist and point to source
	for _, rel := range []string{"rules.md", "config.yml"} {
		tgtPath := filepath.Join(tgt, rel)
		info, lErr := os.Lstat(tgtPath)
		if lErr != nil {
			t.Errorf("expected file %s to exist: %v", rel, lErr)
			continue
		}
		if info.Mode()&os.ModeSymlink == 0 {
			t.Errorf("expected %s to be a symlink", rel)
		}
		dest, _ := os.Readlink(tgtPath)
		absDest, _ := filepath.Abs(dest)
		absSrc, _ := filepath.Abs(filepath.Join(src, rel))
		if absDest != absSrc {
			t.Errorf("symlink %s points to %s, expected %s", rel, absDest, absSrc)
		}
	}
}

func TestSyncExtra_MergeFileBecomesFolder(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		project, force                bool
		dangling, linkedFolder        bool
		flatten, copyFirst, copyAgain bool
	}{
		{name: "linked folder force", linkedFolder: true, force: true},
		{name: "global"},
		{name: "project", project: true},
		{name: "global force", force: true},
		{name: "project force", project: true, force: true},
		{name: "dangling", dangling: true, flatten: true},
		{name: "flatten off", flatten: true},
		{name: "copy", copyFirst: true, copyAgain: true},
		{name: "links restored", copyFirst: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := "guide"
			if tc.linkedFolder {
				old = "guide/sub"
			}
			if tc.flatten {
				old = "sub/guide"
			}
			target := config.ExtraTargetConfig{Flatten: tc.flatten}
			if tc.copyFirst {
				withoutFileLinks(t)
			}
			src, tgt := setupExtrasTest(t, map[string]string{old: "old", "other.md": "other"})
			var local string
			if tc.linkedFolder {
				local = t.TempDir()
				symlink(t, local, filepath.Join(tgt, "guide"))
			}
			opts := ExtraSyncOptions{}
			if tc.project {
				opts.ProjectRoot = filepath.Dir(src)
			}
			run := func(want int) *ExtraResult {
				t.Helper()
				r, err := syncExtraDir(src, tgt, "merge", target, nil, opts)
				if opts.DryRun && err == nil && len(r.Errors) == 0 {
					if r.Synced != want || r.Skipped != 0 {
						t.Errorf("preview = %+v, want %d synced", r, want)
					}
				} else if err != nil || len(r.Errors) != 0 || r.Synced != want || r.Skipped != 0 {
					t.Fatalf("sync = %+v, %v, want %d synced", r, err, want)
				}
				return r
			}
			run(2)
			target.Flatten = false
			if tc.copyFirst && !tc.copyAgain {
				t.Cleanup(SetFileLinksForTest(true))
			}
			want := 4
			if !tc.flatten || tc.dangling {
				want = 3
				if err := os.Remove(filepath.Join(src, old)); err != nil {
					t.Fatal(err)
				}
			}
			writeFile(t, filepath.Join(src, "guide/sub/chapter.md"), "chapter")
			writeFile(t, filepath.Join(src, "fresh/chapter.md"), "fresh")
			opts.DryRun = true
			run(want)
			managed := filepath.Join(tgt, old)
			if tc.flatten {
				managed = filepath.Join(tgt, "guide")
			}
			guide := filepath.Join(tgt, "guide")
			if tc.copyFirst {
				if !isRegularFile(t, guide) {
					t.Fatal("preview removed copy")
				}
			} else if !LinksTo(managed, filepath.Join(src, old)) {
				t.Fatal("preview removed managed link")
			}
			opts.DryRun, opts.Force = false, tc.force
			if r := run(want); r.Pruned != 1 {
				t.Errorf("want one pruned parent, got %+v", r)
			}
			chapter := filepath.Join(src, "guide/sub/chapter.md")
			if data, err := os.ReadFile(chapter); err != nil || string(data) != "chapter" {
				t.Errorf("source chapter = %q, %v", data, err)
			}
			if tc.linkedFolder && !LinksTo(guide, local) {
				t.Fatal("removed local folder link")
			}
			delivered := filepath.Join(guide, "sub/chapter.md")
			if tc.copyAgain {
				if data, err := os.ReadFile(delivered); err != nil || string(data) != "chapter" || !isRegularFile(t, delivered) {
					t.Fatalf("chapter copy = %q, %v", data, err)
				}
			} else if !LinksTo(delivered, chapter) {
				t.Fatal("missing chapter link")
			}
		})
	}
}

func TestSyncExtra_MergePreservesLocalParent(t *testing.T) {
	t.Run("agent copy", func(t *testing.T) {
		src, tgt := setupExtrasTest(t, map[string]string{"guide.md/chapter.md": "chapter"})
		file := filepath.Join(tgt, "guide.md")
		writeFile(t, file, "agent")
		copies := loadCopyTracker(tgt)
		copies.record("guide.md", "")
		copies.m.Origins = map[string]string{"guide.md": "guide.md"}
		if err := copies.save(); err != nil {
			t.Fatal(err)
		}
		r, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
		if err != nil || len(r.Errors) != 1 || r.Pruned != 0 {
			t.Fatalf("want a parent conflict, got %+v, %v", r, err)
		}
		if data, err := os.ReadFile(file); err != nil || string(data) != "agent" || !loadCopyTracker(tgt).owns("guide.md") {
			t.Fatalf("lost agent copy: %q, %v", data, err)
		}
	})

	t.Run("broken link under local folder link", func(t *testing.T) {
		src, tgt := setupExtrasTest(t, map[string]string{"a/guide/chapter.md": "chapter"})
		local := t.TempDir()
		symlink(t, local, filepath.Join(tgt, "a"))
		guide := filepath.Join(local, "guide")
		missing := filepath.Join(local, "missing")
		symlink(t, missing, guide)

		r, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
		if err != nil || len(r.Errors) != 1 || !strings.Contains(r.Errors[0], "failed to create parent dir") {
			t.Errorf("want parent directory error, got %+v, %v", r, err)
		}
		if got, err := os.Readlink(guide); err != nil || got != missing {
			t.Fatalf("local guide link = %q, %v, want %q", got, err, missing)
		}
	})

	t.Run("extension output", func(t *testing.T) {
		ext, tgt := setupExtrasTest(t, map[string]string{"guide": "extension"})
		spec := &ExtensionSpec{Run: []string{"cat"}}
		r, err := syncExtraDir(ext, tgt, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{})
		if err != nil || len(r.Errors) != 0 || r.Synced != 1 {
			t.Fatalf("extension sync = %+v, %v", r, err)
		}
		src, _ := setupExtrasTest(t, map[string]string{"guide/chapter.md": "chapter"})
		r, err = syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
		if err != nil || len(r.Errors) != 1 || !strings.Contains(r.Errors[0], "failed to create parent dir") {
			t.Errorf("want parent directory error, got %+v, %v", r, err)
		}
		if data, err := os.ReadFile(filepath.Join(tgt, "guide")); err != nil || string(data) != "extension" {
			t.Fatalf("extension output = %q, %v", data, err)
		}
	})

	t.Run("replacement link", func(t *testing.T) {
		withoutFileLinks(t)
		src, tgt := setupExtrasTest(t, map[string]string{"guide": "old"})
		guide := filepath.Join(tgt, "guide")
		r, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
		if err != nil || len(r.Errors) != 0 || !isRegularFile(t, guide) {
			t.Fatalf("copy sync = %+v, %v", r, err)
		}
		t.Cleanup(SetFileLinksForTest(true))
		local := filepath.Join(t.TempDir(), "local")
		writeFile(t, local, "old")
		if err := os.Remove(guide); err != nil {
			t.Fatal(err)
		}
		symlink(t, local, guide)
		if err := os.Remove(filepath.Join(src, "guide")); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(src, "guide/chapter.md"), "chapter")
		r, err = syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
		if err != nil || !LinksTo(guide, local) {
			t.Fatalf("replacement link lost: %+v, %v", r, err)
		}
	})

	src, tgt := setupExtrasTest(t, map[string]string{"guide/chapter.md": "chapter", "notes/chapter.md": "chapter"})
	local := t.TempDir()
	symlink(t, local, filepath.Join(tgt, "guide"))
	notes := filepath.Join(tgt, "notes")
	writeFile(t, notes, "local")
	r, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{Force: true})
	if err != nil || len(r.Errors) != 1 || !strings.Contains(r.Errors[0], "notes") || r.Synced != 1 || r.Skipped != 0 {
		t.Fatalf("sync = %+v, %v", r, err)
	}
	if data, err := os.ReadFile(notes); err != nil || string(data) != "local" {
		t.Fatalf("local file = %q, %v", data, err)
	}
	if !LinksTo(filepath.Join(local, "chapter.md"), filepath.Join(src, "guide/chapter.md")) || !LinksTo(filepath.Join(tgt, "guide"), local) {
		t.Fatal("expected delivery through the local folder link")
	}
}

// --- syncExtraDir copy mode tests ---

func TestSyncExtra_CopyMode(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"readme.txt": "hello world",
	})

	result, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 1 {
		t.Errorf("expected 1 synced, got %d", result.Synced)
	}

	// Verify it's a real file, not a symlink
	tgtPath := filepath.Join(tgt, "readme.txt")
	info, err := os.Lstat(tgtPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Error("expected a real file, got a symlink")
	}

	content, err := os.ReadFile(tgtPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "hello world" {
		t.Errorf("expected 'hello world', got %q", string(content))
	}
}

// Regression for #2035: a link to a folder in the source left an empty file in
// the target, which later syncs kept as the user's own.
func TestSyncExtra_CopyModeSkipsALinkToAFolder(t *testing.T) {
	srcDir, tgtDir := setupExtrasTest(t, map[string]string{"a.md": "a"})
	if err := os.Symlink(t.TempDir(), filepath.Join(srcDir, "shared")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	for _, opts := range []ExtraSyncOptions{{DryRun: true}, {}, {Force: true}} {
		result, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{}, nil, opts)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Errors) != 0 || result.Synced != 1 || result.Skipped != 1 || result.Explained != 1 {
			t.Errorf("%+v: got %+v, want a.md synced and shared skipped", opts, result)
		}
		if len(result.Warnings) != 1 || !strings.Contains(result.Warnings[0], "shared skipped") {
			t.Errorf("%+v: warnings = %v, want one that names shared", opts, result.Warnings)
		}
		if _, err := os.Lstat(filepath.Join(tgtDir, "shared")); !os.IsNotExist(err) {
			t.Errorf("left something for the linked folder: %v", err)
		}
	}
	if data, _ := os.ReadFile(filepath.Join(tgtDir, "a.md")); string(data) != "a" {
		t.Errorf("a.md = %q", data)
	}
}

// A skipped link does not take the name from a file that flatten puts there.
func TestSyncExtra_FlattenCopiesAFileNamedLikeASkippedLink(t *testing.T) {
	srcDir, tgtDir := setupExtrasTest(t, map[string]string{"b/note": "b", "a/other": "a"})
	if err := os.Symlink(t.TempDir(), filepath.Join(srcDir, "a", "note")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	result, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{Mode: "copy", Flatten: true}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 2 || len(result.Warnings) != 1 {
		t.Errorf("got %+v, want two files and one warning", result)
	}
	if data, _ := os.ReadFile(filepath.Join(tgtDir, "note")); string(data) != "b" {
		t.Errorf("note = %q, want the file from b", data)
	}
	// extras remove --prune takes the copy for its own again.
	managed, changed, err := ManagedExtraTargetFiles(config.ExtraTargetConfig{Mode: "copy", Flatten: true}, srcDir, tgtDir, "")
	if err != nil || !managed["note"] || len(changed) != 0 {
		t.Errorf("managed = %v, changed = %v (%v), want note managed", managed, changed, err)
	}
}

// The source can link to a folder the user keeps at the target itself.
func TestSyncExtra_CopyModeKeepsTheFolderTheSourceLinksTo(t *testing.T) {
	srcDir, tgtDir := setupExtrasTest(t, map[string]string{"a.md": "a"})
	own := filepath.Join(tgtDir, "shared", "rule.md")
	if err := os.MkdirAll(filepath.Dir(own), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(own, []byte("mine"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(own), filepath.Join(srcDir, "shared")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	for _, opts := range []ExtraSyncOptions{{}, {Force: true}} {
		result, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{}, nil, opts)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Errors)+len(result.Warnings) != 0 || result.Synced != 2 || result.Skipped != 0 {
			t.Errorf("%+v: got %+v, want both up to date", opts, result)
		}
		if data, _ := os.ReadFile(own); string(data) != "mine" {
			t.Errorf("rule.md = %q", data)
		}
	}
}

func TestSyncExtra_CopyModePreservesLocalFilesOnResync(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"managed.md": "managed",
	})

	if _, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{Force: true}); err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(tgt, "local.md")
	if err := os.WriteFile(local, []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{Force: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Pruned != 0 {
		t.Errorf("expected no copy-mode prune without ownership metadata, got %d", result.Pruned)
	}
	if _, err := os.Stat(local); err != nil {
		t.Errorf("local file must be preserved, stat err = %v", err)
	}
}

func TestSyncExtra_TransformPreservesLocalFilesOnResync(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"managed.md": "managed",
	})
	spec := &ExtensionSpec{Run: []string{"cat"}, OutputExt: "toml"}

	if _, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{Force: true}); err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(tgt, "local.md")
	if err := os.WriteFile(local, []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{Force: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Pruned != 0 {
		t.Errorf("expected no transform prune without ownership metadata, got %d", result.Pruned)
	}
	if _, err := os.Stat(local); err != nil {
		t.Errorf("local file must be preserved, stat err = %v", err)
	}
}

// --- Conflict tests ---

func TestSyncExtra_ConflictSkipped(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"conflict.md": "from source",
	})

	// Pre-create a local file at the target
	os.WriteFile(filepath.Join(tgt, "conflict.md"), []byte("local version"), 0644)

	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Skipped != 1 {
		t.Errorf("expected 1 skipped, got %d", result.Skipped)
	}
	if result.Synced != 0 {
		t.Errorf("expected 0 synced, got %d", result.Synced)
	}

	// Original local content should be preserved
	content, _ := os.ReadFile(filepath.Join(tgt, "conflict.md"))
	if string(content) != "local version" {
		t.Errorf("expected local content preserved, got %q", string(content))
	}
}

func TestSyncExtra_ConflictForce(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"conflict.md": "from source",
	})

	// Pre-create a local file at the target
	os.WriteFile(filepath.Join(tgt, "conflict.md"), []byte("local version"), 0644)

	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{Force: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 1 {
		t.Errorf("expected 1 synced (force replaced), got %d", result.Synced)
	}
	if result.Skipped != 0 {
		t.Errorf("expected 0 skipped, got %d", result.Skipped)
	}

	// Should now be a symlink
	info, _ := os.Lstat(filepath.Join(tgt, "conflict.md"))
	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("expected symlink after force replace")
	}
}

// Regression for #2024: --force replaced the user's file and kept no copy.
func TestSyncExtra_ForceKeepsReplacedFiles(t *testing.T) {
	upper := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, Name: "upper"}
	saved := func(t *testing.T, path string) []string {
		t.Helper()
		versions, err := FileBackupVersions(path)
		if err != nil && !errors.Is(err, ErrFileBackupNotFound) {
			t.Fatal(err)
		}
		var out []string
		for _, v := range versions {
			data, _, err := ReadFileBackupVersion(path, v.ID)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, string(data))
		}
		return out
	}

	for name, tt := range map[string]struct {
		mode string
		spec *ExtensionSpec
	}{"merge": {"merge", nil}, "copy": {"copy", nil}, "extension": {"copy", upper}} {
		t.Run(name, func(t *testing.T) {
			src, tgt := setupExtrasTest(t, map[string]string{"rule.md": "from source"})
			file := filepath.Join(tgt, "rule.md")
			if err := os.WriteFile(file, []byte("my rule"), 0644); err != nil {
				t.Fatal(err)
			}
			sync := func(force bool) {
				t.Helper()
				result, err := syncExtraDir(src, tgt, tt.mode, config.ExtraTargetConfig{}, tt.spec, ExtraSyncOptions{Force: force})
				if err != nil || len(result.Errors) > 0 {
					t.Fatalf("sync: %v %v", err, result)
				}
			}
			sync(false)
			if got := saved(t, file); len(got) != 0 {
				t.Fatalf("a file that was kept needs no backup, got %q", got)
			}
			sync(true)
			if got := saved(t, file); len(got) != 1 || got[0] != "my rule" {
				t.Fatalf("saved versions = %q, want the replaced file", got)
			}
			// skillshare's own unedited output is not worth a version.
			if err := os.WriteFile(filepath.Join(src, "rule.md"), []byte("new source"), 0644); err != nil {
				t.Fatal(err)
			}
			if tt.spec != nil {
				sync(true)
				if got := saved(t, file); len(got) != 1 {
					t.Fatalf("the earlier output was saved too: %q", got)
				}
			}
		})
	}

	t.Run("folder in the way of an extension output", func(t *testing.T) {
		src, tgt := setupExtrasTest(t, map[string]string{"rule.md": "from source"})
		inside := filepath.Join(tgt, "rule.md", "notes", "mine.md")
		if err := os.MkdirAll(filepath.Dir(inside), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(inside, []byte("my notes"), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, upper, ExtraSyncOptions{Force: true}); err != nil {
			t.Fatal(err)
		}
		if got := saved(t, inside); len(got) != 1 || got[0] != "my notes" {
			t.Fatalf("saved versions = %q, want the file of the replaced folder", got)
		}
	})
}

// --- Nested directories test ---

func TestSyncExtra_NestedDirectories(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		filepath.Join("a", "b", "deep.md"): "deep content",
	})

	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 1 {
		t.Errorf("expected 1 synced, got %d", result.Synced)
	}

	deepTarget := filepath.Join(tgt, "a", "b", "deep.md")
	info, err := os.Lstat(deepTarget)
	if err != nil {
		t.Fatalf("expected nested file to exist: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("expected symlink for nested file")
	}
}

// --- Empty source test ---

func TestSyncExtra_EmptySource(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{})

	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 0 {
		t.Errorf("expected 0 synced for empty source, got %d", result.Synced)
	}
}

// --- Source does not exist test ---

func TestSyncExtra_SourceNotExist(t *testing.T) {
	tgt := t.TempDir()
	_, err := syncExtraDir("/nonexistent/extras/source", tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err == nil {
		t.Error("expected error for non-existent source")
	}
}

// --- Dry run test ---

func TestSyncExtra_DryRun(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"alpha.md": "a",
		"beta.md":  "b",
	})

	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 2 {
		t.Errorf("expected 2 synced in dry-run count, got %d", result.Synced)
	}

	// Verify no files were actually created
	entries, _ := os.ReadDir(tgt)
	if len(entries) != 0 {
		t.Errorf("expected empty target in dry-run, got %d entries", len(entries))
	}
}

func TestSyncExtra_DryRunDanglingParent(t *testing.T) {
	for _, earlier := range []bool{false, true} {
		files := map[string]string{"docs/api/guide.md": "guide"}
		if earlier {
			files["assets/index.md"] = "index"
		}
		src, tgt := setupExtrasTest(t, files)
		link := filepath.Join(tgt, "docs")
		dest := filepath.Join(tgt, "assets")
		// Windows needs an existing directory to create a directory link.
		if err := os.Mkdir(dest, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(dest, link); err != nil {
			t.Skipf("cannot create directory link: %v", err)
		}
		if err := os.Remove(dest); err != nil {
			t.Fatal(err)
		}
		preview, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{DryRun: true})
		if err != nil || len(preview.Errors) != 0 || len(preview.Warnings) != 1 || !strings.Contains(preview.Warnings[0], "docs") {
			t.Errorf("earlier=%v: preview %+v, %v", earlier, preview, err)
		}
		if _, err := os.Stat(dest); !os.IsNotExist(err) {
			t.Fatalf("preview created the link destination: %v", err)
		}
		applied, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
		if err != nil || (len(applied.Errors) == 0) != earlier {
			t.Errorf("earlier=%v: apply %+v, %v", earlier, applied, err)
		}
	}
}

func TestSyncExtra_DryRunBlockedParent(t *testing.T) {
	for _, tc := range []struct {
		name, mode, dir string
		spec            *ExtensionSpec
	}{
		{"copy", "copy", "docs", nil},
		{"nested", "copy", "docs/api", nil},
		{"merge", "merge", "docs", nil},
		{"extension", "copy", "docs", &ExtensionSpec{Run: []string{"cat"}, OutputExt: "toml"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rel := filepath.Join(tc.dir, "guide.md")
			src, tgt := setupExtrasTest(t, map[string]string{rel: "guide", "other.md": "other"})
			blocker := filepath.Join(tgt, "docs")
			if err := os.WriteFile(blocker, []byte("local"), 0644); err != nil {
				t.Fatal(err)
			}
			for _, dryRun := range []bool{true, false} {
				result, err := syncExtraDir(src, tgt, tc.mode, config.ExtraTargetConfig{}, tc.spec, ExtraSyncOptions{DryRun: dryRun})
				if err != nil {
					t.Fatal(err)
				}
				if result.Synced != 1 || result.Skipped != 0 || len(result.Errors) != 1 || !strings.HasPrefix(result.Errors[0], rel+":") {
					t.Errorf("dryRun=%v: unexpected result %+v", dryRun, result)
				}
				if data, err := os.ReadFile(blocker); err != nil || string(data) != "local" {
					t.Fatalf("dryRun=%v: blocker changed: %q, %v", dryRun, data, err)
				}
				if dryRun {
					if entries, err := os.ReadDir(tgt); err != nil || len(entries) != 1 {
						t.Fatalf("preview changed target: %v, %v", entries, err)
					}
				}
			}
		})
	}
}

// TestSyncExtraTransform_DryRunConflict verifies that a transform-mode dry-run
// reports an existing target (under the transformed name agent.md → agent.toml)
// as a skip that needs --force, instead of claiming it would sync. The dry-run
// never spawns the extension (see TestSyncExtraTransform_DryRunNoSpawn), so it
// can't compare content and conservatively treats any real file as a conflict —
// and writes nothing.
func TestSyncExtraTransform_DryRunConflict(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"agent.md": "# Agent"})
	spec := &ExtensionSpec{Run: []string{"cat"}, OutputExt: "toml"}

	// Pre-create a real file at the transformed target name.
	conflictPath := filepath.Join(tgt, "agent.toml")
	os.WriteFile(conflictPath, []byte("local version"), 0644)

	result, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Skipped != 1 {
		t.Errorf("expected 1 skipped on dry-run conflict, got %d", result.Skipped)
	}
	if result.Synced != 0 {
		t.Errorf("expected 0 synced on dry-run conflict, got %d", result.Synced)
	}

	// Dry-run must not touch the conflicting file.
	content, _ := os.ReadFile(conflictPath)
	if string(content) != "local version" {
		t.Errorf("dry-run modified the target, got %q", string(content))
	}
}

// --- Idempotent test ---

func TestSyncExtra_Idempotent(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"stable.md": "content",
	})

	// First sync
	r1, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if r1.Synced != 1 {
		t.Fatalf("first sync: expected 1 synced, got %d", r1.Synced)
	}

	// Second sync — should still report synced (already correct)
	r2, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if r2.Synced != 1 {
		t.Errorf("second sync: expected 1 synced (idempotent), got %d", r2.Synced)
	}
	if r2.Skipped != 0 {
		t.Errorf("second sync: expected 0 skipped, got %d", r2.Skipped)
	}
}

// --- Prune orphans test ---

func TestSyncExtra_PrunesOrphans(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"keep.md":   "keep this",
		"remove.md": "will be removed from source",
	})

	// First sync both files
	_, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}

	// Remove "remove.md" from source
	os.Remove(filepath.Join(src, "remove.md"))

	// Sync again — should prune orphan
	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Pruned != 1 {
		t.Errorf("expected 1 pruned, got %d", result.Pruned)
	}

	// Verify orphan was removed
	if _, err := os.Lstat(filepath.Join(tgt, "remove.md")); !os.IsNotExist(err) {
		t.Error("expected orphan symlink to be removed")
	}

	// Verify kept file still exists
	if _, err := os.Lstat(filepath.Join(tgt, "keep.md")); err != nil {
		t.Error("expected keep.md to still exist")
	}
}

// --- CollectExtraFiles tests ---

func TestCollectExtraFiles(t *testing.T) {
	sourceDir := filepath.Join(t.TempDir(), "source")
	targetDir := filepath.Join(t.TempDir(), "target")

	// Create target with a local file
	os.MkdirAll(targetDir, 0755)
	os.WriteFile(filepath.Join(targetDir, "rule1.md"), []byte("# Rule 1"), 0644)

	result, err := CollectExtraFiles(sourceDir, targetDir, config.ExtraTargetConfig{}, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("CollectExtraFiles: %v", err)
	}

	if result.Collected != 1 {
		t.Errorf("Collected = %d, want 1", result.Collected)
	}

	// Verify file moved to source
	data, err := os.ReadFile(filepath.Join(sourceDir, "rule1.md"))
	if err != nil {
		t.Fatalf("Read source file: %v", err)
	}
	if string(data) != "# Rule 1" {
		t.Errorf("Source content = %q, want %q", string(data), "# Rule 1")
	}

	// Verify target is now a symlink
	info, err := os.Lstat(filepath.Join(targetDir, "rule1.md"))
	if err != nil {
		t.Fatalf("Lstat target: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("Target should be a symlink after collect")
	}
}

func TestCollectExtraFiles_DryRun(t *testing.T) {
	sourceDir := filepath.Join(t.TempDir(), "source")
	targetDir := filepath.Join(t.TempDir(), "target")

	os.MkdirAll(targetDir, 0755)
	os.WriteFile(filepath.Join(targetDir, "rule1.md"), []byte("# Rule 1"), 0644)

	result, err := CollectExtraFiles(sourceDir, targetDir, config.ExtraTargetConfig{}, ExtraSyncOptions{DryRun: true})
	if err != nil {
		t.Fatalf("CollectExtraFiles dry run: %v", err)
	}

	if result.Collected != 1 {
		t.Errorf("Collected = %d, want 1", result.Collected)
	}

	// Verify file NOT moved (dry run)
	if _, err := os.Stat(filepath.Join(sourceDir, "rule1.md")); !os.IsNotExist(err) {
		t.Error("Source file should not exist in dry run")
	}

	// Verify target is still a regular file
	info, err := os.Lstat(filepath.Join(targetDir, "rule1.md"))
	if err != nil {
		t.Fatalf("Lstat target: %v", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Error("Target should NOT be a symlink in dry run")
	}
}

func TestCollectExtraFiles_SkipsExisting(t *testing.T) {
	sourceDir := filepath.Join(t.TempDir(), "source")
	targetDir := filepath.Join(t.TempDir(), "target")

	// Create both source and target with same file
	os.MkdirAll(sourceDir, 0755)
	os.MkdirAll(targetDir, 0755)
	os.WriteFile(filepath.Join(sourceDir, "rule1.md"), []byte("source version"), 0644)
	os.WriteFile(filepath.Join(targetDir, "rule1.md"), []byte("target version"), 0644)

	result, err := CollectExtraFiles(sourceDir, targetDir, config.ExtraTargetConfig{}, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("CollectExtraFiles: %v", err)
	}

	if result.Skipped != 1 {
		t.Errorf("Skipped = %d, want 1", result.Skipped)
	}
	if result.Collected != 0 {
		t.Errorf("Collected = %d, want 0", result.Collected)
	}
}

func TestCollectExtraFiles_ForceOverwritesExisting(t *testing.T) {
	sourceDir := filepath.Join(t.TempDir(), "source")
	targetDir := filepath.Join(t.TempDir(), "target")
	os.MkdirAll(sourceDir, 0755)
	os.MkdirAll(targetDir, 0755)
	os.WriteFile(filepath.Join(sourceDir, "rule1.md"), []byte("source version"), 0644)
	os.WriteFile(filepath.Join(targetDir, "rule1.md"), []byte("target version"), 0644)

	if _, err := CollectExtraFiles(sourceDir, targetDir, config.ExtraTargetConfig{}, ExtraSyncOptions{Force: true}); err != nil {
		t.Fatalf("CollectExtraFiles: %v", err)
	}

	data, _ := os.ReadFile(filepath.Join(sourceDir, "rule1.md"))
	if string(data) != "target version" {
		t.Errorf("Source content = %q, want %q", string(data), "target version")
	}
}

func TestCollectExtraFiles_ForceSkipsIdentical(t *testing.T) {
	sourceDir := filepath.Join(t.TempDir(), "source")
	targetDir := filepath.Join(t.TempDir(), "target")
	os.MkdirAll(sourceDir, 0755)
	os.MkdirAll(targetDir, 0755)
	os.WriteFile(filepath.Join(sourceDir, "rule1.md"), []byte("same"), 0644)
	os.WriteFile(filepath.Join(targetDir, "rule1.md"), []byte("same"), 0644)

	result, err := CollectExtraFiles(sourceDir, targetDir, config.ExtraTargetConfig{Mode: "copy"}, ExtraSyncOptions{Force: true})
	if err != nil {
		t.Fatalf("CollectExtraFiles: %v", err)
	}

	if result.Collected != 0 || result.Skipped != 1 {
		t.Errorf("Collected/Skipped = %d/%d, want 0/1", result.Collected, result.Skipped)
	}
}

func TestCollectExtraFiles_CopyModeKeepsTargetFile(t *testing.T) {
	sourceDir := filepath.Join(t.TempDir(), "source")
	targetDir := filepath.Join(t.TempDir(), "target")
	os.MkdirAll(targetDir, 0755)
	os.WriteFile(filepath.Join(targetDir, "rule1.md"), []byte("# Rule 1"), 0644)

	if _, err := CollectExtraFiles(sourceDir, targetDir, config.ExtraTargetConfig{Mode: "copy"}, ExtraSyncOptions{}); err != nil {
		t.Fatalf("CollectExtraFiles: %v", err)
	}

	info, err := os.Lstat(filepath.Join(targetDir, "rule1.md"))
	if err != nil {
		t.Fatalf("Lstat target: %v", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Error("Target should stay a regular file in copy mode")
	}
}

// --- Symlink mode (entire directory) test ---

func TestSyncExtra_SymlinkMode(t *testing.T) {
	src, _ := setupExtrasTest(t, map[string]string{
		"file.txt": "content",
	})

	tmp := t.TempDir()
	tgt := filepath.Join(tmp, "extras-link")

	result, err := syncExtraDir(src, tgt, "symlink", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 1 {
		t.Errorf("expected 1 synced, got %d", result.Synced)
	}

	// Verify target is a symlink to the source directory
	info, err := os.Lstat(tgt)
	if err != nil {
		t.Fatal(err)
	}
	if !utils.IsLinkMode(tgt, info.Mode()) {
		t.Error("expected target to be a symlink")
	}

	dest, _ := os.Readlink(tgt)
	absDest, _ := filepath.Abs(dest)
	absSrc, _ := filepath.Abs(src)
	if absDest != absSrc {
		t.Errorf("symlink points to %s, expected %s", absDest, absSrc)
	}

	// Verify files are accessible through the symlink
	content, err := os.ReadFile(filepath.Join(tgt, "file.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "content" {
		t.Errorf("expected 'content', got %q", string(content))
	}
}

// --- Flatten tests ---

func TestSyncExtra_FlattenMerge(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"sub1/a.md": "# A from sub1",
		"sub2/b.md": "# B from sub2",
		"root.md":   "# Root",
	})
	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{Flatten: true}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 3 {
		t.Errorf("expected 3 synced, got %d", result.Synced)
	}
	for _, name := range []string{"a.md", "b.md", "root.md"} {
		info, lErr := os.Lstat(filepath.Join(tgt, name))
		if lErr != nil {
			t.Errorf("expected %s in target root: %v", name, lErr)
			continue
		}
		if info.Mode()&os.ModeSymlink == 0 {
			t.Errorf("expected %s to be a symlink", name)
		}
	}
	if _, err := os.Stat(filepath.Join(tgt, "sub1")); !os.IsNotExist(err) {
		t.Error("sub1/ should not exist in target when flatten is true")
	}
}

func TestSyncExtra_FlattenCopy(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"deep/nested/file.md": "# Deep",
	})
	result, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{Flatten: true}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 1 {
		t.Errorf("expected 1 synced, got %d", result.Synced)
	}
	tgtFile := filepath.Join(tgt, "file.md")
	info, err := os.Lstat(tgtFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Error("expected real file in copy mode, got symlink")
	}
	content, _ := os.ReadFile(tgtFile)
	if string(content) != "# Deep" {
		t.Errorf("content = %q, want %q", string(content), "# Deep")
	}
}

func TestSyncExtra_FlattenCollision(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"sub1/conflict.md": "# From sub1",
		"sub2/conflict.md": "# From sub2",
	})
	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{Flatten: true}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 1 {
		t.Errorf("expected 1 synced, got %d", result.Synced)
	}
	if result.Skipped != 1 {
		t.Errorf("expected 1 skipped (collision), got %d", result.Skipped)
	}
	if len(result.Warnings) != 1 {
		t.Errorf("expected 1 warning, got %d", len(result.Warnings))
	}
	link := filepath.Join(tgt, "conflict.md")
	dest, _ := os.Readlink(link)
	absDest, _ := filepath.Abs(dest)
	absSrc, _ := filepath.Abs(filepath.Join(src, "sub1", "conflict.md"))
	if absDest != absSrc {
		t.Errorf("symlink points to %s, expected %s (first file should win)", absDest, absSrc)
	}
}

func TestSyncExtra_TransformCollision(t *testing.T) {
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, OutputExt: "txt"}
	for _, tc := range []struct {
		name, first, second string
		flatten             bool
	}{
		{"flat", "a/intro.md", "b/intro.rst", true},
		{"nested", "a/intro.md", "a/intro.rst", false},
	} {
		for name, opts := range map[string]ExtraSyncOptions{
			"preview": {DryRun: true}, "sync": {}, "force": {Force: true},
		} {
			t.Run(tc.name+"/"+name, func(t *testing.T) {
				src, tgt := setupExtrasTest(t, map[string]string{tc.first: "first", tc.second: "second"})
				result, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{Flatten: tc.flatten}, spec, opts)
				if err != nil {
					t.Fatal(err)
				}
				if result.Synced != 1 || result.Skipped != 1 || len(result.Warnings) != 1 || len(result.Errors) != 0 {
					t.Fatalf("expected one sync, one skip and one warning, got %+v", result)
				}
				out := "intro.txt"
				if !tc.flatten {
					out = filepath.Join("a", out)
				}
				want := filepath.FromSlash(tc.second) + " skipped (" + out + " is taken by " + filepath.FromSlash(tc.first) + ")"
				if !strings.Contains(result.Warnings[0], want) {
					t.Errorf("warning %q missing %q", result.Warnings[0], want)
				}
				data, err := os.ReadFile(filepath.Join(tgt, out))
				if opts.DryRun {
					if !os.IsNotExist(err) {
						t.Errorf("expected no preview output, got %v", err)
					}
				} else if err != nil || string(data) != "FIRST" {
					t.Errorf("expected FIRST, got %q, %v", data, err)
				}
			})
		}
	}
}

func TestSyncExtra_FlattenPrune(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"sub/keep.md": "# Keep",
	})
	_, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{Flatten: true}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	orphanSrc := filepath.Join(src, "old", "removed.md")
	os.MkdirAll(filepath.Dir(orphanSrc), 0755)
	os.WriteFile(orphanSrc, []byte("old"), 0644)
	os.Symlink(orphanSrc, filepath.Join(tgt, "removed.md"))
	os.RemoveAll(filepath.Join(src, "old"))

	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{Flatten: true}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Pruned != 1 {
		t.Errorf("expected 1 pruned, got %d", result.Pruned)
	}
	if _, err := os.Lstat(filepath.Join(tgt, "keep.md")); err != nil {
		t.Error("keep.md should still exist")
	}
	if _, err := os.Lstat(filepath.Join(tgt, "removed.md")); !os.IsNotExist(err) {
		t.Error("removed.md should have been pruned")
	}
}

func TestSyncExtra_FlattenDryRun(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"sub/file.md": "content",
	})
	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{Flatten: true}, nil, ExtraSyncOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 1 {
		t.Errorf("expected 1 synced in dry-run, got %d", result.Synced)
	}
	entries, _ := os.ReadDir(tgt)
	if len(entries) != 0 {
		t.Errorf("expected empty target in dry-run, got %d entries", len(entries))
	}
}

func TestSyncExtra_FlattenDryRunCollision(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"a/same.md": "# A",
		"b/same.md": "# B",
	})
	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{Flatten: true}, nil, ExtraSyncOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Synced != 1 {
		t.Errorf("expected 1 synced, got %d", result.Synced)
	}
	if result.Skipped != 1 {
		t.Errorf("expected 1 skipped (collision), got %d", result.Skipped)
	}
	if len(result.Warnings) != 1 {
		t.Errorf("expected 1 collision warning in dry-run, got %d", len(result.Warnings))
	}
}

func TestSyncExtra_FlattenIdempotent(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"sub/file.md": "content",
	})
	r1, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{Flatten: true}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if r1.Synced != 1 {
		t.Fatalf("first sync: expected 1 synced, got %d", r1.Synced)
	}
	r2, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{Flatten: true}, nil, ExtraSyncOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if r2.Synced != 1 {
		t.Errorf("second sync: expected 1 synced (idempotent), got %d", r2.Synced)
	}
	if r2.Skipped != 0 {
		t.Errorf("second sync: expected 0 skipped, got %d", r2.Skipped)
	}
}

// --- Flatten collect tests ---

func TestCollectExtraFiles_Flatten(t *testing.T) {
	sourceDir := filepath.Join(t.TempDir(), "source")
	targetDir := filepath.Join(t.TempDir(), "target")
	os.MkdirAll(filepath.Join(sourceDir, "sub"), 0755)
	os.MkdirAll(targetDir, 0755)

	// Existing synced file: source/sub/existing.md → target/existing.md (flat symlink)
	srcFile := filepath.Join(sourceDir, "sub", "existing.md")
	os.WriteFile(srcFile, []byte("# Existing"), 0644)
	os.Symlink(srcFile, filepath.Join(targetDir, "existing.md"))

	// New local file in target (not from source)
	os.WriteFile(filepath.Join(targetDir, "new-agent.md"), []byte("# New Agent"), 0644)

	result, err := CollectExtraFiles(sourceDir, targetDir, config.ExtraTargetConfig{Flatten: true}, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("CollectExtraFiles: %v", err)
	}

	if result.Collected != 1 {
		t.Errorf("Collected = %d, want 1", result.Collected)
	}

	// Verify new file placed in source root (not subdirectory)
	collected := filepath.Join(sourceDir, "new-agent.md")
	if _, err := os.Stat(collected); err != nil {
		t.Errorf("expected new-agent.md in source root: %v", err)
	}

	// Verify target is now a symlink
	info, _ := os.Lstat(filepath.Join(targetDir, "new-agent.md"))
	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("target should be a symlink after collect")
	}
}

func TestCollectExtraFiles_FlattenSkipsExisting(t *testing.T) {
	sourceDir := filepath.Join(t.TempDir(), "source")
	targetDir := filepath.Join(t.TempDir(), "target")
	os.MkdirAll(sourceDir, 0755)
	os.MkdirAll(targetDir, 0755)

	os.WriteFile(filepath.Join(sourceDir, "conflict.md"), []byte("source version"), 0644)
	os.WriteFile(filepath.Join(targetDir, "conflict.md"), []byte("target version"), 0644)

	result, err := CollectExtraFiles(sourceDir, targetDir, config.ExtraTargetConfig{Flatten: true}, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("CollectExtraFiles: %v", err)
	}

	if result.Skipped != 1 {
		t.Errorf("Skipped = %d, want 1", result.Skipped)
	}
	if result.Collected != 0 {
		t.Errorf("Collected = %d, want 0", result.Collected)
	}
}

func TestCollectExtraFiles_FlattenSourceLink(t *testing.T) {
	for _, dangling := range []bool{false, true} {
		src, dst := setupExtrasTest(t, map[string]string{"writing/other.md": "other"})
		outside := filepath.Join(t.TempDir(), "outside")
		if !dangling {
			writeFile(t, outside, "original")
		}
		if err := os.Symlink(outside, filepath.Join(src, "writing", "guide.md")); err != nil {
			t.Skipf("cannot create symlink: %v", err)
		}
		writeFile(t, filepath.Join(dst, "guide.md"), "revision")
		for _, dry := range []bool{true, false} {
			result, err := CollectExtraFiles(src, dst, config.ExtraTargetConfig{Mode: "copy", Flatten: true}, ExtraSyncOptions{Force: !dangling, DryRun: dry})
			if err != nil || result.Collected != 0 || len(result.Errors) != 1 {
				t.Errorf("dangling=%t dry=%t: %+v, %v", dangling, dry, result, err)
			}
		}
		data, err := os.ReadFile(outside)
		if (dangling && !os.IsNotExist(err)) || (!dangling && (err != nil || string(data) != "original")) {
			t.Errorf("outside file changed: %q, %v", data, err)
		}
	}
}

func TestCollectExtraFiles_FlattenIncompleteSource(t *testing.T) {
	src, dst := setupExtrasTest(t, map[string]string{"a/guide.md": "first", "b/guide.md": "second"})
	writeFile(t, filepath.Join(dst, "guide.md"), "revision")
	dir := filepath.Join(src, "a")
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0755)
	if _, err := os.ReadDir(dir); err == nil {
		t.Skip("cannot simulate unreadable directory")
	}
	if _, err := CollectExtraFiles(src, dst, config.ExtraTargetConfig{Mode: "copy", Flatten: true}, ExtraSyncOptions{Force: true}); err == nil {
		t.Error("expected incomplete source scan to fail")
	}
	if data, err := os.ReadFile(filepath.Join(src, "b", "guide.md")); err != nil || string(data) != "second" {
		t.Fatalf("wrong source changed: %q, %v", data, err)
	}
}

func TestCollectExtraFiles_FlattenResolvesSource(t *testing.T) {
	for _, tc := range []struct {
		name, content, want string
		force, dryRun       bool
		collected           int
	}{
		{"unchanged", "original", "original", false, false, 0},
		{"protected", "revision", "original", false, false, 0},
		{"preview", "revision", "original", true, true, 1},
		{"overwrite", "revision", "revision", true, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, dst := setupExtrasTest(t, map[string]string{"writing/guide.md": "original"})
			writeFile(t, filepath.Join(dst, "guide.md"), tc.content)
			result, err := CollectExtraFiles(src, dst, config.ExtraTargetConfig{Mode: "copy", Flatten: true}, ExtraSyncOptions{Force: tc.force, DryRun: tc.dryRun})
			if err != nil || result.Collected != tc.collected || result.Skipped != 1-tc.collected || len(result.Errors) != 0 {
				t.Fatalf("collect = %+v, %v", result, err)
			}
			if _, err := os.Stat(filepath.Join(src, "guide.md")); !os.IsNotExist(err) {
				t.Fatalf("unexpected root copy: %v", err)
			}
			if data, err := os.ReadFile(filepath.Join(src, "writing", "guide.md")); err != nil || string(data) != tc.want {
				t.Fatalf("source = %q, %v", data, err)
			}
		})
	}
}

func TestCollectExtraFiles_FlattenRootSource(t *testing.T) {
	for _, tc := range []struct {
		name, content, wantRoot, wantNested string
		noForce, filtered, leftover         bool
		collected, skipped                  int
	}{
		{"unchanged", "root", "root", "original", false, false, false, 0, 1},
		{"matches nested", "original", "original", "original", false, false, false, 1, 0},
		{"edited", "revision", "revision", "original", false, false, false, 1, 0},
		{"without force", "revision", "root", "original", true, false, false, 0, 1},
		{"filtered", "revision", "root", "revision", false, true, false, 1, 0},
		{"leftover", "root", "root", "original", false, false, true, 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, dst := setupExtrasTest(t, map[string]string{"guide.md": "root", "writing/guide.md": "original"})
			writeFile(t, filepath.Join(dst, "guide.md"), tc.content)
			if tc.leftover {
				writeFile(t, filepath.Join(dst, "writing", "guide.md"), "original")
			}
			target := config.ExtraTargetConfig{Mode: "copy", Flatten: true}
			if tc.filtered {
				target.Include = []string{"writing/**"}
			}
			result, err := CollectExtraFiles(src, dst, target, ExtraSyncOptions{Force: !tc.noForce})
			if err != nil || result.Collected != tc.collected || result.Skipped != tc.skipped || len(result.Errors) != 0 {
				t.Fatalf("collect = %+v, %v", result, err)
			}
			for rel, want := range map[string]string{"guide.md": tc.wantRoot, "writing/guide.md": tc.wantNested} {
				if data, err := os.ReadFile(filepath.Join(src, rel)); err != nil || string(data) != want {
					t.Errorf("%s = %q, %v", rel, data, err)
				}
			}
		})
	}
}

func TestCollectExtraFiles_FlattenAmbiguousSource(t *testing.T) {
	for _, tc := range []struct {
		content         string
		skipped, errors int
	}{{"one", 1, 0}, {"original", 0, 1}, {"revision", 0, 1}} {
		t.Run(tc.content, func(t *testing.T) {
			files := map[string]string{"a/guide.md": "one", "writing/guide.md": "original"}
			src, dst := setupExtrasTest(t, files)
			writeFile(t, filepath.Join(dst, "guide.md"), tc.content)
			result, err := CollectExtraFiles(src, dst, config.ExtraTargetConfig{Mode: "copy", Flatten: true}, ExtraSyncOptions{Force: true})
			if err != nil || result.Collected != 0 || result.Skipped != tc.skipped || len(result.Errors) != tc.errors {
				t.Fatalf("collect = %+v, %v", result, err)
			}
			if _, err := os.Stat(filepath.Join(src, "guide.md")); !os.IsNotExist(err) {
				t.Errorf("unexpected root guide.md: %v", err)
			}
			for rel, want := range files {
				if data, err := os.ReadFile(filepath.Join(src, rel)); err != nil || string(data) != want {
					t.Errorf("%s = %q, %v", rel, data, err)
				}
			}
		})
	}
}

func TestCollectExtraFiles_FlattenNestedTarget(t *testing.T) {
	t.Run("unchanged nested copy after flattened edit", func(t *testing.T) {
		rel := filepath.Join("writing", "guide.md")
		src, dst := setupExtrasTest(t, map[string]string{rel: "original"})
		writeFile(t, filepath.Join(dst, "guide.md"), "revision")
		writeFile(t, filepath.Join(dst, rel), "original")
		want := "skipped " + rel + ": name conflicts with source: " + rel
		for _, dryRun := range []bool{true, false} {
			result, err := CollectExtraFiles(src, dst, config.ExtraTargetConfig{Mode: "copy", Flatten: true}, ExtraSyncOptions{Force: true, DryRun: dryRun})
			if err != nil || result.Collected != 1 || len(result.Errors) != 1 || result.Errors[0] != want {
				t.Errorf("dryRun=%t: collect = %+v, %v", dryRun, result, err)
			}
		}
	})

	for _, tc := range []struct {
		name, source, nested       string
		collected, skipped, errors int
	}{
		{"nested source", "writing/guide.md", "guide.md", 0, 1, 1},
		{"root source", "guide.md", "guide.md", 0, 0, 1},
		{"new file", "writing/guide.md", "new.md", 1, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := map[string]string{tc.source: "original"}
			if tc.source == "guide.md" {
				want[tc.source] = "root"
			}
			src, dst := setupExtrasTest(t, want)
			if tc.skipped > 0 {
				writeFile(t, filepath.Join(dst, "guide.md"), "original")
			}
			writeFile(t, filepath.Join(dst, "z", tc.nested), "unrelated")
			result, err := CollectExtraFiles(src, dst, config.ExtraTargetConfig{Mode: "copy", Flatten: true}, ExtraSyncOptions{Force: true})
			if err != nil || result.Collected != tc.collected || result.Skipped != tc.skipped || len(result.Errors) != tc.errors {
				t.Errorf("collect = %+v, %v", result, err)
			}
			if tc.collected > 0 {
				want["new.md"] = "unrelated"
			}
			if tc.source != "guide.md" {
				if _, err := os.Stat(filepath.Join(src, "guide.md")); !os.IsNotExist(err) {
					t.Errorf("unexpected root guide.md: %v", err)
				}
			}
			for rel, content := range want {
				if data, err := os.ReadFile(filepath.Join(src, rel)); err != nil || string(data) != content {
					t.Errorf("%s = %q, %v", rel, data, err)
				}
			}
		})
	}
}

func TestCollectExtraFiles_ForceFlattenCollisionKeepsFirst(t *testing.T) {
	sourceDir := filepath.Join(t.TempDir(), "source")
	targetDir := filepath.Join(t.TempDir(), "target")
	os.MkdirAll(filepath.Join(targetDir, "a"), 0755)
	os.MkdirAll(filepath.Join(targetDir, "b"), 0755)
	os.WriteFile(filepath.Join(targetDir, "a", "x.md"), []byte("A"), 0644)
	os.WriteFile(filepath.Join(targetDir, "b", "x.md"), []byte("B"), 0644)

	result, err := CollectExtraFiles(sourceDir, targetDir, config.ExtraTargetConfig{Flatten: true}, ExtraSyncOptions{Force: true})
	if err != nil {
		t.Fatalf("CollectExtraFiles: %v", err)
	}

	if result.Collected != 1 || len(result.Errors) != 1 {
		t.Errorf("Collected/Errors = %d/%d, want 1/1", result.Collected, len(result.Errors))
	}
	data, _ := os.ReadFile(filepath.Join(sourceDir, "x.md"))
	if string(data) != "A" {
		t.Errorf("Source content = %q, want %q", string(data), "A")
	}
}

// --- FlattenRel tests ---

func TestFlattenRel_NotFlatten(t *testing.T) {
	seen := make(map[string]bool)
	tgt, ok := FlattenRel("sub/file.md", false, seen)
	if !ok || tgt != "sub/file.md" {
		t.Errorf("got (%s, %v), want (sub/file.md, true)", tgt, ok)
	}
}

func TestFlattenRel_Flatten(t *testing.T) {
	seen := make(map[string]bool)
	tgt, ok := FlattenRel("sub/file.md", true, seen)
	if !ok || tgt != "file.md" {
		t.Errorf("got (%s, %v), want (file.md, true)", tgt, ok)
	}
}

func TestFlattenRel_Collision(t *testing.T) {
	seen := make(map[string]bool)
	FlattenRel("a/file.md", true, seen)
	_, ok := FlattenRel("b/file.md", true, seen)
	if ok {
		t.Error("expected collision (false), got true")
	}
}

// --- CheckSyncStatus tests ---

func TestExtraDirLinkState(t *testing.T) {
	src := t.TempDir()
	cases := map[string]struct {
		setup func(target string)
		want  string
	}{
		"link to the source": {func(target string) { os.Symlink(src, target) }, ExtraLinkSynced},
		"no folder":          {func(string) {}, ExtraLinkMissing},
		"link elsewhere":     {func(target string) { os.Symlink(t.TempDir(), target) }, ExtraLinkElsewhere},
		"real folder":        {func(target string) { os.Mkdir(target, 0755) }, ExtraLinkNotLink},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "rules")
			c.setup(target)
			if got := ExtraDirLinkState(src, target); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestCheckSyncStatus_SymlinkModeLinkedFolderIsSynced(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"rule.md": "# Rule"})
	os.Remove(tgt)
	if _, err := syncExtraDir(src, tgt, "symlink", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	files, _ := DiscoverExtraFiles(src)
	if s := CheckSyncStatus(files, src, tgt, "symlink", false, nil); s != "synced" {
		t.Errorf("expected synced, got %s", s)
	}
}

func TestCheckSyncStatus_Synced(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"rule.md": "# Rule"})
	syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	files, _ := DiscoverExtraFiles(src)
	absSrc, _ := filepath.Abs(src)
	if s := CheckSyncStatus(files, absSrc, tgt, "merge", false, nil); s != "synced" {
		t.Errorf("expected synced, got %s", s)
	}
}

func TestCheckSyncStatus_MergeRelativeSymlinkSynced(t *testing.T) {
	projectRoot := t.TempDir()
	src := filepath.Join(projectRoot, ".skillshare", "extras", "rules")
	tgt := filepath.Join(projectRoot, ".cursor", "rules")
	if err := os.MkdirAll(src, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(tgt, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "rule.md"), []byte("# Rule"), 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{ProjectRoot: projectRoot}); err != nil {
		t.Fatal(err)
	}
	link, err := os.Readlink(filepath.Join(tgt, "rule.md"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.IsAbs(link) {
		t.Fatalf("expected relative symlink in project mode, got %q", link)
	}

	files, _ := DiscoverExtraFiles(src)
	if s := CheckSyncStatus(files, src, tgt, "merge", false, nil); s != "synced" {
		t.Errorf("expected synced for relative project symlink, got %s", s)
	}
}

func TestCheckSyncStatus_SourceThatLinksToTheTargetFile(t *testing.T) {
	src, tgt := setupExtrasTest(t, nil)
	if err := os.MkdirAll(tgt, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tgt, "a.md"), []byte("mine"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(tgt, "a.md"), filepath.Join(src, "a.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if got := CheckSyncStatus([]string{"a.md"}, src, tgt, "merge", false, nil); got != "synced" {
		t.Errorf("status = %q, want synced, as sync leaves the file as it is", got)
	}
}

func TestCheckSyncStatus_Drift(t *testing.T) {
	src, _ := setupExtrasTest(t, map[string]string{"rule.md": "# Rule"})
	tgt := filepath.Join(t.TempDir(), "empty")
	os.MkdirAll(tgt, 0755)
	files, _ := DiscoverExtraFiles(src)
	absSrc, _ := filepath.Abs(src)
	if s := CheckSyncStatus(files, absSrc, tgt, "merge", false, nil); s != "drift" {
		t.Errorf("expected drift, got %s", s)
	}
}

func TestCheckSyncStatus_FlattenSynced(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"sub/file.md": "content"})
	syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{Flatten: true}, nil, ExtraSyncOptions{})
	files, _ := DiscoverExtraFiles(src)
	absSrc, _ := filepath.Abs(src)
	if s := CheckSyncStatus(files, absSrc, tgt, "merge", true, nil); s != "synced" {
		t.Errorf("expected synced, got %s", s)
	}
}

func TestCheckSyncStatus_FlattenDrift(t *testing.T) {
	src, _ := setupExtrasTest(t, map[string]string{"sub/file.md": "content"})
	tgt := filepath.Join(t.TempDir(), "empty")
	os.MkdirAll(tgt, 0755)
	files, _ := DiscoverExtraFiles(src)
	absSrc, _ := filepath.Abs(src)
	if s := CheckSyncStatus(files, absSrc, tgt, "merge", true, nil); s != "drift" {
		t.Errorf("expected drift, got %s", s)
	}
}

func TestCheckSyncStatus_FlattenCollisionNotDrift(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{
		"a/same.md": "# A",
		"b/same.md": "# B",
	})
	syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{Flatten: true}, nil, ExtraSyncOptions{})
	files, _ := DiscoverExtraFiles(src)
	absSrc, _ := filepath.Abs(src)
	if s := CheckSyncStatus(files, absSrc, tgt, "merge", true, nil); s != "synced" {
		t.Errorf("expected synced (collision skipped), got %s", s)
	}
}

func TestCheckSyncStatus_CopyMode(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"file.md": "content"})
	syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	files, _ := DiscoverExtraFiles(src)
	absSrc, _ := filepath.Abs(src)
	if s := CheckSyncStatus(files, absSrc, tgt, "copy", false, nil); s != "synced" {
		t.Errorf("expected synced, got %s", s)
	}
}

func TestCheckSyncStatus_CopyModeDetectsContentDrift(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"file.md": "content"})
	syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err := os.WriteFile(filepath.Join(tgt, "file.md"), []byte("changed"), 0644); err != nil {
		t.Fatal(err)
	}
	files, _ := DiscoverExtraFiles(src)
	absSrc, _ := filepath.Abs(src)
	if s := CheckSyncStatus(files, absSrc, tgt, "copy", false, nil); s != "drift" {
		t.Errorf("expected drift after copy content changed, got %s", s)
	}
}

// TestCheckSyncStatus_TransformOutputExt is a regression test: a transform
// extension renames output (.md → .toml), so status must compare against the
// transformed filename. Without outputExt the checker looks for the source
// name and wrongly reports drift right after a successful sync.
func TestCheckSyncStatus_TransformOutputExt(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"agent.md": "# Agent"})
	spec := &ExtensionSpec{Run: []string{"cat"}, OutputExt: "toml"}
	syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{})
	files, _ := DiscoverExtraFiles(src)
	absSrc, _ := filepath.Abs(src)

	if s := CheckSyncStatus(files, absSrc, tgt, "copy", false, spec); s != "synced" {
		t.Errorf("expected synced with outputExt, got %s", s)
	}
	if s := CheckSyncStatus(files, absSrc, tgt, "copy", false, nil); s != "drift" {
		t.Errorf("expected drift without outputExt (looks for .md), got %s", s)
	}
}

func TestCheckSyncStatus_ConvertedCopy(t *testing.T) {
	for _, ext := range []string{"", "md"} {
		t.Run("output_ext="+ext, func(t *testing.T) {
			src, tgt := setupExtrasTest(t, map[string]string{"notes.md": "Take notes."})
			spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, OutputExt: ext}
			result, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{})
			if err != nil || result.Synced != 1 {
				t.Fatalf("sync: %+v, %v", result, err)
			}
			check := func(want string) {
				t.Helper()
				if got := CheckSyncStatus([]string{"notes.md"}, src, tgt, "copy", false, spec); got != want {
					t.Errorf("status = %s, want %s", got, want)
				}
			}
			check("synced")
			for _, dir := range []string{tgt, src} {
				path := filepath.Join(dir, "notes.md")
				original := readFile(t, path)
				mustWrite(t, path, "edited")
				check("drift")
				mustWrite(t, path, original)
			}
		})
	}
}

func TestCheckSyncStatus_FallbackCopyThenExtension(t *testing.T) {
	withoutFileLinks(t)
	src, tgt := setupExtrasTest(t, map[string]string{"notes.md": "one"})
	result, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil || result.Synced != 1 {
		t.Fatalf("merge: %+v, %v", result, err)
	}

	mustWrite(t, filepath.Join(src, "notes.md"), "two")
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}}
	if got := CheckSyncStatus([]string{"notes.md"}, src, tgt, "copy", false, spec); got != "drift" {
		t.Errorf("status = %s, want drift", got)
	}
	result, err = syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{})
	if err != nil || result.Synced != 1 {
		t.Fatalf("conversion: %+v, %v", result, err)
	}
	if got := CheckSyncStatus([]string{"notes.md"}, src, tgt, "copy", false, spec); got != "synced" {
		t.Errorf("status = %s, want synced", got)
	}
}

func TestCheckSyncStatus_FlattenConvertedCopy(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"sub/notes.md": "Take notes."})
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}}
	if result, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{Flatten: true}, spec, ExtraSyncOptions{}); err != nil || result.Synced != 1 {
		t.Fatalf("sync: %+v, %v", result, err)
	}
	if got := CheckSyncStatus([]string{filepath.Join("sub", "notes.md")}, src, tgt, "copy", true, spec); got != "synced" {
		t.Errorf("status = %s, want synced", got)
	}
}

// An agent copied over a converted file leaves the extra's file unsynced, though
// the extra's source has not changed since the conversion.
func TestCheckSyncStatus_PlainCopyOverConvertedFile(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"notes.md": "Take notes."})
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}}
	if result, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{}); err != nil || result.Synced != 1 {
		t.Fatalf("sync: %+v, %v", result, err)
	}
	agentSrc := t.TempDir()
	agentFile := filepath.Join(agentSrc, "notes.md")
	mustWrite(t, agentFile, "agent")
	agents := []resource.DiscoveredResource{{Name: "notes", FlatName: "notes.md", RelPath: "notes.md", AbsPath: agentFile}}
	if _, err := SyncAgents(agents, agentSrc, tgt, "copy", false, true); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(tgt, "notes.md")); got != "agent" {
		t.Fatalf("file = %q, want the agent's copy", got)
	}
	if got := CheckSyncStatus([]string{"notes.md"}, src, tgt, "copy", false, spec); got != "drift" {
		t.Errorf("status = %s, want drift", got)
	}
}

func TestExtraDeliveries_TransformCollision(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"intro.md": "first", "intro.rst": "second"})
	ext := t.TempDir()
	writeFile(t, filepath.Join(ext, "extension.yaml"), "run: [cat]\noutput_ext: txt\n")
	out := filepath.Join(tgt, "intro.txt")
	writeFile(t, out, "local edits")
	target := config.ExtraTargetConfig{Path: tgt, Mode: "copy", Extension: ext}
	_, changed, err := ManagedExtraTargetFiles(target, src, tgt, "")
	if err != nil || len(changed) != 1 || changed[0] != "intro.txt" {
		t.Errorf("changed outputs: %v, %v", changed, err)
	}
	if got := extraDeliveries(config.ExtraConfig{}, target, src, tgt, ""); len(got) != 1 || got[0] != out {
		t.Errorf("deliveries: %v", got)
	}
}

func TestSyncExtraDir_FullFolderInPlaceIsNotOfferedForce(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		src, tgt := setupExtrasTest(t, map[string]string{"a.md": "new"})
		if err := os.MkdirAll(filepath.Join(tgt, "a.md", "mine"), 0755); err != nil {
			t.Fatal(err)
		}
		got, err := syncExtraDir(src, tgt, mode, config.ExtraTargetConfig{Path: tgt}, nil, ExtraSyncOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if got.Skipped != 1 || got.Explained != 1 || len(got.Warnings) != 1 || !strings.Contains(got.Warnings[0], FolderBlocksReason) {
			t.Errorf("%s: want one skip that says to move the folder out, got %+v", mode, got)
		}
	}
}

func TestCheckSyncStatus_SourceFolderIsTheTarget(t *testing.T) {
	src, _ := setupExtrasTest(t, map[string]string{"a.md": "mine"})
	if got := CheckSyncStatus([]string{"a.md"}, src, src, "merge", false, nil); got != "drift" {
		t.Errorf("status = %q, want drift, as sync refuses this folder", got)
	}
}

// A dry run and ExtraRemovals announce exactly what the next sync removes.
func TestExtraRemovals_MatchTheNextSync(t *testing.T) {
	for name, tt := range map[string]struct {
		noLinks bool
		target  config.ExtraTargetConfig
		files   []string
		remove  []string                 // source files deleted after the first sync
		add     string                   // source file created then
		then    config.ExtraTargetConfig // settings of the target from then on, when set
		want    []string
		reason  string // OrphanedExtraReason when empty
	}{
		"deleted file":              {files: []string{"keep.md", "sub/drop.md"}, remove: []string{"sub/drop.md"}, add: "sub/new.md", want: []string{"sub/drop.md"}},
		"flattened":                 {target: config.ExtraTargetConfig{Flatten: true}, files: []string{"sub/keep.md", "sub/drop.md"}, remove: []string{"sub/drop.md"}, want: []string{"drop.md"}},
		"copies for missing links":  {noLinks: true, files: []string{"keep.md", "drop.md"}, remove: []string{"drop.md"}, want: []string{"drop.md"}},
		"file became a folder":      {files: []string{"keep.md", "a"}, remove: []string{"a"}, add: "a/x.md", want: []string{"a"}},
		"copy became a folder":      {noLinks: true, files: []string{"keep.md", "a"}, remove: []string{"a"}, add: "a/x.md", want: []string{"a"}},
		"copy mode keeps its files": {target: config.ExtraTargetConfig{Mode: "copy"}, files: []string{"keep.md", "drop.md"}, remove: []string{"drop.md"}},
		"empty source folder":       {files: []string{"keep.md", "sub/drop.md"}, remove: []string{"sub/drop.md"}},
		"filtered out":              {files: []string{"keep.md", "sub/drop.md"}, then: config.ExtraTargetConfig{Exclude: []string{"sub/drop.md"}}, want: []string{"sub/drop.md"}, reason: LeftOutExtraReason},
		"copy filtered out":         {noLinks: true, files: []string{"keep.md", "sub/drop.md"}, then: config.ExtraTargetConfig{Exclude: []string{"sub/drop.md"}}, want: []string{"sub/drop.md"}, reason: LeftOutExtraReason},
		"flattened, filtered out":   {noLinks: true, target: config.ExtraTargetConfig{Flatten: true}, files: []string{"keep.md", "sub/drop.md"}, then: config.ExtraTargetConfig{Flatten: true, Exclude: []string{"sub/drop.md"}}, want: []string{"drop.md"}, reason: LeftOutExtraReason},
		"flattened since":           {files: []string{"keep.md", "sub/drop.md"}, then: config.ExtraTargetConfig{Flatten: true}, want: []string{"sub/drop.md"}, reason: LeftOutExtraReason},
	} {
		t.Run(name, func(t *testing.T) {
			if !tt.noLinks && !CanCreateFileLink() {
				t.Skip("file links unavailable")
			}
			defer SetFileLinksForTest(!tt.noLinks)()
			contents := make(map[string]string)
			for _, f := range tt.files {
				contents[f] = f
			}
			src, tgt := setupExtrasTest(t, contents)
			target := tt.target
			target.Path = tgt
			extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{target}}
			run := func(dryRun bool) int {
				r := RunExtraTargets(extra, src, ExtraRunOptions{DryRun: dryRun, ResolvePath: config.ExpandPath}).Targets[0]
				if r.Err != nil || len(r.Result.Errors) > 0 {
					t.Fatalf("sync: %v %+v", r.Err, r.Result)
				}
				return r.Result.Pruned
			}
			run(false)
			for _, f := range tt.remove {
				if err := os.Remove(filepath.Join(src, f)); err != nil {
					t.Fatal(err)
				}
			}
			if tt.add != "" {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(src, tt.add)), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(src, tt.add), []byte("new"), 0644); err != nil {
					t.Fatal(err)
				}
			}

			if !reflect.ValueOf(tt.then).IsZero() {
				target = tt.then
				target.Path = tgt
				extra.Targets[0] = target
			}

			files, _, err := DiscoverExtraTargetFiles(src, "", target)
			if err != nil {
				t.Fatal(err)
			}
			removed, _ := ExtraRemovals("rules", src, target, files, ExtraRunOptions{})
			var got []string
			for _, r := range removed {
				got = append(got, filepath.ToSlash(r.File))
				if want := cmp.Or(tt.reason, OrphanedExtraReason); r.Reason != want {
					t.Errorf("%s: reason %q, want %q", r.File, r.Reason, want)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("listed %q, want %q", got, tt.want)
			}
			if status := ExtraFolderStatus("rules", src, target, EffectiveMode(target.Mode), files, nil); len(tt.want) > 0 && status != "drift" {
				t.Errorf("status = %q with files to remove", status)
			}
			preview := run(true)
			for _, rel := range tt.want {
				if _, err := os.Lstat(filepath.Join(tgt, rel)); err != nil {
					t.Errorf("the dry run removed %s", rel)
				}
			}
			if pruned := run(false); preview != len(tt.want) || pruned != len(tt.want) {
				t.Errorf("dry run counted %d, sync removed %d, want %d", preview, pruned, len(tt.want))
			}
		})
	}
}

func TestExtraRemovals_CaseOnlyRenameIsNotOne(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"Note.md": "n"})
	target := config.ExtraTargetConfig{Path: tgt}
	if _, err := syncExtraDir(src, tgt, "merge", target, nil, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(tgt, "note.md")); err != nil {
		t.Skip("the disk tells names apart by case")
	}
	if err := os.Rename(filepath.Join(src, "Note.md"), filepath.Join(src, "note.md")); err != nil {
		t.Fatal(err)
	}
	if got, _ := ExtraRemovals("rules", src, target, []string{"note.md"}, ExtraRunOptions{}); len(got) != 0 {
		t.Errorf("listed %q, but sync relinks it", got)
	}
}

// A source folder or file renamed only in case keeps what sync placed, where the
// disk takes both names for one. The target's folder follows, unless it holds a
// file of the user's too.
func TestRunExtraTargets_CaseOnlyRename(t *testing.T) {
	for _, placed := range []string{"links", "copies", "converted"} {
		for _, own := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, own file %v", placed, own), func(t *testing.T) {
				links, converted := placed == "links", placed == "converted"
				if links && !CanCreateFileLink() {
					t.Skip("file links unavailable")
				}
				if converted && runtime.GOOS == "windows" {
					t.Skip("no cat")
				}
				defer SetFileLinksForTest(links)()
				src, tgt := setupExtrasTest(t, map[string]string{"Sub/Deep/x.md": "x", "Sub/Y.md": "y"})
				if _, err := os.Stat(filepath.Join(src, "sub")); err != nil {
					t.Skip("the disk tells names apart by case")
				}
				target := config.ExtraTargetConfig{Path: tgt}
				if converted {
					target.Extension = "same"
				}
				extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{target}}
				run := func(dryRun bool) *ExtraResult {
					r := RunExtraTargets(extra, src, ExtraRunOptions{DryRun: dryRun, ResolvePath: config.ExpandPath, ResolveExtension: func(ext string) (*ExtensionSpec, error) {
						if ext == "" {
							return nil, nil
						}
						return &ExtensionSpec{Run: []string{"cat"}}, nil
					}}).Targets[0]
					if r.Err != nil {
						t.Fatal(r.Err)
					}
					return r.Result
				}
				run(false)
				if own {
					if err := os.WriteFile(filepath.Join(tgt, "Sub", "mine.md"), nil, 0644); err != nil {
						t.Fatal(err)
					}
				}
				for _, rename := range [][2]string{{"Sub/Deep", "Sub/deep"}, {"Sub/Y.md", "Sub/y.md"}, {"Sub", "sub"}} {
					if err := os.Rename(filepath.Join(src, rename[0]), filepath.Join(src, rename[1])); err != nil {
						t.Fatal(err)
					}
				}
				if entries, err := os.ReadDir(src); err != nil || entries[0].Name() != "sub" {
					t.Skipf("the disk does not rename by case: %v, %v", entries, err)
				}
				content := "y"
				if !converted { // a conversion that differs needs --force
					content = "new"
					mustWrite(t, filepath.Join(src, "sub", "y.md"), content)
				}
				files, _, err := DiscoverExtraTargetFiles(src, "", target)
				if err != nil {
					t.Fatal(err)
				}
				if got, _ := ExtraRemovals("rules", src, target, files, ExtraRunOptions{}); len(got) != 0 {
					t.Errorf("listed %v, but sync keeps them", got)
				}
				if placed == "copies" && !ReplacesExtraCopy(target, src, files)(filepath.Join("sub", "y.md")) {
					t.Error("the diff takes the renamed copy for the user's own")
				}
				for _, dryRun := range []bool{true, false} {
					if r := run(dryRun); r.Synced != 2 || r.Pruned+r.Skipped+len(r.Errors) != 0 {
						t.Errorf("dry run %v: %+v, want both files synced", dryRun, r)
					}
				}
				var got []string
				_ = filepath.WalkDir(tgt, func(path string, d os.DirEntry, err error) error {
					if rel, _ := filepath.Rel(tgt, path); err == nil && !d.IsDir() && rel != ManifestFile {
						got = append(got, filepath.ToSlash(rel))
					}
					return nil
				})
				want := []string{"sub/deep/x.md", "sub/y.md"}
				if own {
					want = []string{"Sub/deep/x.md", "Sub/mine.md", "Sub/y.md"}
				}
				if !slices.Equal(got, want) {
					t.Errorf("target holds %q, want %q", got, want)
				}
				if data, err := os.ReadFile(filepath.Join(tgt, "sub", "y.md")); err != nil || string(data) != content {
					t.Errorf("y.md = %q, %v", data, err)
				}
				if n, err := ReadManifest(tgt); err != nil || !links && (len(n.Managed) != 2 || n.Managed["sub/deep/x.md"] == "" || n.Managed["sub/y.md"] == "") {
					t.Errorf("records = %v, %v", n.Managed, err)
				}
			})
		}
	}
}

// --force replaces only an empty folder, and the dry run says so too.
func TestRunExtraTargets_ForceOverAFolder(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		src, tgt := setupExtrasTest(t, map[string]string{"empty.md": "a", "full.md": "b"})
		mine := filepath.Join(tgt, "full.md", "mine.txt")
		for _, dir := range []string{"empty.md", "full.md"} {
			if err := os.Mkdir(filepath.Join(tgt, dir), 0755); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(mine, nil, 0644); err != nil {
			t.Fatal(err)
		}
		extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: tgt, Mode: mode}}}
		for _, dryRun := range []bool{true, false} {
			r := RunExtraTargets(extra, src, ExtraRunOptions{DryRun: dryRun, Force: true, ResolvePath: config.ExpandPath}).Targets[0].Result
			if r.Synced != 1 || !slices.Equal(r.Errors, []string{"full.md: " + FolderBlocksReason}) {
				t.Errorf("%s, dry run %v: %+v", mode, dryRun, r)
			}
		}
		if _, err := os.Stat(mine); err != nil {
			t.Error(err)
		}
	}
}

// What an extra does to a file depends on the one that ran before it.
func TestRunExtraTargets_ConversionAfterAnotherExtra(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no cat")
	}
	conv := config.ExtraTargetConfig{Extension: "same"}
	for _, tt := range []struct {
		name   string
		links  bool
		force  bool
		first  config.ExtraTargetConfig // delivers x.md, as does then
		then   config.ExtraTargetConfig
		before string // what is at x.md: an output of then, or a folder of the user's
		want   [2]int // synced by each
	}{
		{"a link replaces the output", true, false, config.ExtraTargetConfig{}, conv, "output", [2]int{1, 0}},
		{"a copy replaces the output", false, false, config.ExtraTargetConfig{}, conv, "output", [2]int{1, 0}},
		{"a copy target keeps the output", true, false, config.ExtraTargetConfig{Mode: "copy"}, conv, "output", [2]int{0, 1}},
		{"a conversion replaces the folder", true, true, conv, config.ExtraTargetConfig{}, "folder", [2]int{1, 1}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.links && !CanCreateFileLink() {
				t.Skip("file links unavailable")
			}
			defer SetFileLinksForTest(tt.links)()
			a, tgt := setupExtrasTest(t, map[string]string{"x.md": "first"})
			b := t.TempDir()
			mustWrite(t, filepath.Join(b, "x.md"), "then")
			tt.first.Path, tt.then.Path = tgt, tgt
			opts := ExtraRunOptions{Force: tt.force, ResolvePath: config.ExpandPath, ResolveExtension: func(ext string) (*ExtensionSpec, error) {
				if ext == "" {
					return nil, nil
				}
				return &ExtensionSpec{Run: []string{"cat"}}, nil
			}}
			run := func(name, src string, target config.ExtraTargetConfig) *ExtraResult {
				return RunExtraTargets(config.ExtraConfig{Name: name, Targets: []config.ExtraTargetConfig{target}}, src, opts).Targets[0].Result
			}
			if tt.before == "folder" {
				mustWrite(t, filepath.Join(tgt, "x.md", "mine.txt"), "")
			} else {
				run("then", b, tt.then)
			}
			for _, dryRun := range []bool{true, false} {
				opts.DryRun, opts.Previewed = dryRun, map[string]bool{}
				first, then := run("first", a, tt.first), run("then", b, tt.then)
				if got := [2]int{first.Synced, then.Synced}; got != tt.want || len(first.Errors)+len(then.Errors) != 0 {
					t.Errorf("dry run %v: synced %v, want %v; %+v %+v", dryRun, got, tt.want, first, then)
				}
			}
		})
	}
}

// A conversion leaves a flattened copy to the extra that still delivers it, also
// when that one has not synced a change of the source yet.
func TestSyncExtraTransform_LeavesAFlattenedCopyOfAnotherExtra(t *testing.T) {
	defer SetFileLinksForTest(false)()
	a, tgt := setupExtrasTest(t, map[string]string{"sub/x.md": "old"})
	if _, err := syncExtraDir(a, tgt, "merge", config.ExtraTargetConfig{Flatten: true}, nil, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(a, "sub", "x.md"), "new")
	b := t.TempDir()
	mustWrite(t, filepath.Join(b, "x.md"), "converted")
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}}
	for _, dryRun := range []bool{true, false} {
		if r, err := syncExtraDir(b, tgt, "copy", config.ExtraTargetConfig{Extension: "same"}, spec, ExtraSyncOptions{DryRun: dryRun}); err != nil || r.Skipped != 1 {
			t.Errorf("dry run %v: %+v, %v; want the copy kept", dryRun, r, err)
		}
	}
}

// A dry run never runs the extension, but counts what the sync then does.
func TestRunExtraTargets_ConversionPreview(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no cat")
	}
	defer SetFileLinksForTest(false)()
	// Written for a link into old, which leaves the name free when it is gone.
	setup := func(t *testing.T, there string) (src, tgt string) {
		src, tgt = setupExtrasTest(t, map[string]string{"x.md": "converted"})
		old := t.TempDir()
		for _, f := range []string{"x.md", "stay.md"} {
			if err := os.WriteFile(filepath.Join(old, f), []byte("old"), 0644); err != nil {
				t.Fatal(err)
			}
		}
		RunExtraTargets(config.ExtraConfig{Name: "old", Targets: []config.ExtraTargetConfig{{Path: tgt}}}, old, ExtraRunOptions{ResolvePath: config.ExpandPath})
		var err error
		switch there {
		case "a leftover copy", "a current output":
			err = os.Remove(filepath.Join(old, "x.md"))
		case "a copy whose source is missing":
			err = os.Rename(old, old+"-gone")
		case "a copy whose source is empty":
			err = errors.Join(os.Remove(filepath.Join(old, "x.md")), os.Remove(filepath.Join(old, "stay.md")))
		case "an edited copy":
			err = errors.Join(os.Remove(filepath.Join(old, "x.md")), os.WriteFile(filepath.Join(tgt, "x.md"), []byte("mine"), 0644))
		}
		if err != nil {
			t.Fatal(err)
		}
		return src, tgt
	}
	for _, tt := range []struct {
		there  string
		synced int
		want   string
	}{
		{"a leftover copy", 1, "converted"},
		{"a current output", 1, "converted"},
		{"an edited copy", 0, "mine"},
		{"a copy still in use", 0, "old"},
		{"a copy whose source is missing", 0, "old"},
		{"a copy whose source is empty", 0, "old"},
	} {
		t.Run(tt.there, func(t *testing.T) {
			src, tgt := setup(t, tt.there)
			extra := config.ExtraConfig{Name: "conv", Targets: []config.ExtraTargetConfig{{Path: tgt, Extension: "same"}}}
			run := func(dryRun bool) *ExtraResult {
				return RunExtraTargets(extra, src, ExtraRunOptions{DryRun: dryRun, ResolvePath: config.ExpandPath, ResolveExtension: func(string) (*ExtensionSpec, error) {
					return &ExtensionSpec{Run: []string{"cat"}}, nil
				}}).Targets[0].Result
			}
			if tt.there == "a current output" {
				run(false)
			}
			for _, dryRun := range []bool{true, false} {
				if r := run(dryRun); r.Synced != tt.synced || r.Skipped != 1-tt.synced {
					t.Errorf("dry run %v: %+v, want %d synced", dryRun, r, tt.synced)
				}
			}
			if data, err := os.ReadFile(filepath.Join(tgt, "x.md")); err != nil || string(data) != tt.want {
				t.Errorf("x.md = %q, %v; want %q", data, err, tt.want)
			}
		})
	}
}

func TestRunExtraTargets_DryRunCountsASharedBrokenLinkOnce(t *testing.T) {
	if !CanCreateFileLink() {
		t.Skip("file links unavailable")
	}
	// The folder it led into holds something, or sync would keep the link.
	old, tgt := setupExtrasTest(t, map[string]string{"left.md": ""})
	if err := os.Symlink(filepath.Join(old, "gone.md"), filepath.Join(tgt, "gone.md")); err != nil {
		t.Fatal(err)
	}
	total := func(dryRun bool) (n int) {
		opts := ExtraRunOptions{DryRun: dryRun, ResolvePath: config.ExpandPath, Previewed: map[string]bool{}}
		for _, name := range []string{"a", "b"} {
			src := t.TempDir()
			if err := os.WriteFile(filepath.Join(src, name+".md"), nil, 0644); err != nil {
				t.Fatal(err)
			}
			extra := config.ExtraConfig{Name: name, Targets: []config.ExtraTargetConfig{{Path: tgt}}}
			n += RunExtraTargets(extra, src, opts).Targets[0].Result.Pruned
		}
		return n
	}
	if preview, pruned := total(true), total(false); preview != 1 || pruned != 1 {
		t.Errorf("dry run counted %d, sync removed %d, want 1 and 1", preview, pruned)
	}
}

// The first of two extras in one folder takes a moved file over, so the second
// no longer removes it. In the other order, it is removed before.
func TestExtraRemovals_FileMovedToAnotherExtra(t *testing.T) {
	if !CanCreateFileLink() {
		t.Skip("file links unavailable")
	}
	resolve := func(ext string) (*ExtensionSpec, error) {
		if ext == "" {
			return nil, nil
		}
		return &ExtensionSpec{Run: []string{"cat"}, OutputExt: "md"}, nil
	}
	for _, order := range [][]string{{"to", "from"}, {"from", "to"}} {
		for _, to := range []config.ExtraTargetConfig{{Mode: "merge"}, {Mode: "copy"}, {Extension: "same"}} {
			if to.Extension != "" && runtime.GOOS == "windows" {
				continue // no cat
			}
			from, tgt := setupExtrasTest(t, map[string]string{"stay.md": "", "moved.md": ""})
			// The two extras name the folder differently.
			to.Path = filepath.Join(t.TempDir(), "alias")
			if err := os.Symlink(tgt, to.Path); err != nil {
				t.Fatal(err)
			}
			src := map[string]string{"from": from, "to": t.TempDir()}
			target := map[string]config.ExtraTargetConfig{"from": {Path: tgt}, "to": to}
			run := func(dryRun bool, names ...string) (n int) {
				opts := ExtraRunOptions{DryRun: dryRun, ResolvePath: config.ExpandPath, ResolveExtension: resolve, Previewed: map[string]bool{}}
				for _, name := range names {
					n += RunExtraTargets(config.ExtraConfig{Name: name, Targets: []config.ExtraTargetConfig{target[name]}}, src[name], opts).Targets[0].Result.Pruned
				}
				return n
			}
			run(false, "from")
			if err := os.Rename(filepath.Join(from, "moved.md"), filepath.Join(src["to"], "moved.md")); err != nil {
				t.Fatal(err)
			}
			listed, opts := 0, ExtraRunOptions{ResolveExtension: resolve, Previewed: map[string]bool{}}
			for _, name := range order {
				files, _, err := DiscoverExtraTargetFiles(src[name], "", target[name])
				if err != nil {
					t.Fatal(err)
				}
				removed, _ := ExtraRemovals(name, src[name], target[name], files, opts)
				listed += len(removed)
			}
			preview := run(true, order...)
			if pruned := run(false, order...); listed != pruned || preview != pruned {
				t.Errorf("%v, %+v: listed %d, dry run counted %d, sync removed %d", order, to, listed, preview, pruned)
			}
		}
	}
}

// Whether anything is left for the later extra to remove depends on what the
// earlier one replaces and what it can put there.
func TestRunExtraTargets_DryRunCountsWhatAnEarlierExtraReplaces(t *testing.T) {
	if !CanCreateFileLink() {
		t.Skip("file links unavailable")
	}
	mode := func(m string) config.ExtraTargetConfig { return config.ExtraTargetConfig{Mode: m} }
	extension := config.ExtraTargetConfig{Extension: "same"}
	broken := 1 // Linux and macOS link to a missing file; Windows only removes the old link
	if runtime.GOOS == "windows" {
		broken = 0
	}
	const deadLink, liveLink, tracked = "a dead link", "a live link", "a copy in place of a link"
	const sharedSource = "a link into the source of both"
	const noLinks = "a copy while links are still unavailable"
	const filtered = "a copy that the later extra now excludes, without links"
	for _, tt := range []struct {
		target config.ExtraTargetConfig // of the earlier extra
		file   bool                     // the earlier extra is a single-file one
		source string                   // what x.md is in the earlier extra
		there  string                   // what x.md is in the target
		force  bool
		want   int
	}{
		{mode("merge"), false, "dead", deadLink, false, broken},
		{mode("merge"), false, "folder", deadLink, false, 0},
		{mode("merge"), false, "file", liveLink, false, 1},
		{mode("merge"), false, "file", liveLink, true, 0},
		{mode("merge"), false, "file", tracked, false, 0},
		{mode("merge"), false, "file", sharedSource, false, 1},
		{mode("copy"), false, "file", sharedSource, false, 0},
		{mode("merge"), false, "file", noLinks, false, 0},
		{mode("merge"), false, "same", noLinks, false, 0},
		{mode("merge"), false, "folder", noLinks, false, 1},
		{mode("merge"), false, "same", filtered, false, 1},
		{mode("merge"), false, "file", filtered, false, 0},
		{mode("copy"), false, "file", noLinks, false, 1},
		{mode("copy"), false, "dead", deadLink, false, 0},
		{mode("copy"), false, "folder", deadLink, false, 1},
		{mode("copy"), false, "file", tracked, false, 1},
		{mode("copy"), false, "file", tracked, true, 0},
		{mode("copy"), false, "same", tracked, true, 1},
		{extension, false, "dead", deadLink, false, 1},
		{extension, false, "folder", deadLink, false, 1},
		{extension, false, "file", noLinks, false, 0},
		{extension, false, "same", noLinks, false, 0},
		{extension, false, "folder", noLinks, false, 1},
		{extension, false, "file", filtered, false, 1},
		{mode("merge"), true, "file", deadLink, false, 0},
		{mode("merge"), true, "file", tracked, false, 0},
		{mode("merge"), true, "file", sharedSource, false, 1},
		{mode("copy"), true, "file", sharedSource, false, 0},
		{mode("copy"), true, "file", deadLink, false, 0},
		{mode("copy"), true, "file", tracked, false, 0},
		{mode("copy"), true, "same", tracked, false, 1},
		{mode("import"), true, "file", tracked, false, 0},
		{mode("append"), true, "file", tracked, false, 0},
		{mode("import"), true, "file", liveLink, false, 1},
		{mode("append"), true, "file", liveLink, false, 1},
	} {
		t.Run(fmt.Sprintf("%s%s, file %v, %s over %s, force %v", tt.target.Mode, tt.target.Extension, tt.file, tt.source, tt.there, tt.force), func(t *testing.T) {
			later, tgt := setupExtrasTest(t, map[string]string{"stay.md": "", "x.md": "later"})
			first, elsewhere := t.TempDir(), t.TempDir()
			opts := ExtraRunOptions{
				Force: tt.force, ResolvePath: config.ExpandPath,
				ResolveExtension: func(string) (*ExtensionSpec, error) { return &ExtensionSpec{Run: []string{"cat"}}, nil },
			}
			if tt.target.Extension != "" && runtime.GOOS == "windows" {
				t.Skip("no cat")
			}
			laterExtra := config.ExtraConfig{Name: "later", Targets: []config.ExtraTargetConfig{{Path: tgt}}}
			restore := SetFileLinksForTest(tt.there != tracked && tt.there != noLinks && tt.there != filtered)
			defer restore()
			RunExtraTargets(laterExtra, later, opts)
			if tt.there == tracked {
				restore()
			}
			if tt.there == sharedSource {
				first = later
			}
			if tt.there == liveLink || tt.there == sharedSource || tt.there == filtered {
				laterExtra.Targets[0].Exclude = []string{"x.md"}
			} else if err := os.Remove(filepath.Join(later, "x.md")); err != nil {
				t.Fatal(err)
			}

			x := filepath.Join(first, "x.md")
			var err error
			switch tt.source {
			case "file":
				err = os.WriteFile(x, []byte("first"), 0644)
			case "same":
				err = os.WriteFile(x, []byte("later"), 0644)
			case "folder":
				err = os.Symlink(elsewhere, x)
			case "dead":
				err = os.Symlink(filepath.Join(elsewhere, "nowhere"), x)
			}
			if err != nil {
				t.Fatal(err)
			}
			tt.target.Path = tgt
			firstExtra := config.ExtraConfig{Name: "first", Targets: []config.ExtraTargetConfig{tt.target}}
			if tt.file {
				firstExtra.File = "x.md"
			}
			run := func(dryRun bool) int {
				opts.DryRun, opts.Previewed = dryRun, map[string]bool{}
				RunExtraTargets(firstExtra, first, opts)
				return RunExtraTargets(laterExtra, later, opts).Targets[0].Result.Pruned
			}
			if preview, pruned := run(true), run(false); preview != tt.want || pruned != tt.want {
				t.Errorf("dry run counted %d, sync removed %d, want %d", preview, pruned, tt.want)
			}
		})
	}
}

// Without file links the extras of one folder share a manifest, and each sync
// removed the copies of the other.
func TestRunExtraTargets_KeepsCopiesOfAnotherExtra(t *testing.T) {
	defer SetFileLinksForTest(false)()
	for _, older := range []bool{false, true} {
		t.Run(fmt.Sprintf("manifest of an older version %v", older), func(t *testing.T) {
			a, tgt := setupExtrasTest(t, map[string]string{"a.md": "a", "drop.md": "drop"})
			src := map[string]string{"a": a, "b": t.TempDir()}
			if err := os.WriteFile(filepath.Join(src["b"], "b.md"), []byte("b"), 0644); err != nil {
				t.Fatal(err)
			}
			run := func(dryRun bool) (n int) {
				opts := ExtraRunOptions{DryRun: dryRun, ResolvePath: config.ExpandPath, Previewed: map[string]bool{}}
				for _, name := range []string{"a", "b"} {
					n += RunExtraTargets(config.ExtraConfig{Name: name, Targets: []config.ExtraTargetConfig{{Path: tgt}}}, src[name], opts).Targets[0].Result.Pruned
				}
				return n
			}
			run(false)
			if older {
				m, err := ReadManifest(tgt)
				if err != nil {
					t.Fatal(err)
				}
				m.SourceDirs = nil
				if err := WriteManifest(tgt, m); err != nil {
					t.Fatal(err)
				}
				run(false) // records the folders
			}
			for _, name := range []string{"a.md", "b.md", "drop.md"} {
				if _, err := os.Stat(filepath.Join(tgt, name)); err != nil {
					t.Error(err)
				}
			}
			if preview, pruned := run(true), run(false); preview != 0 || pruned != 0 {
				t.Errorf("dry run counted %d, sync removed %d, want none", preview, pruned)
			}
			// Its own copy still goes when the source file does.
			if err := os.Remove(filepath.Join(a, "drop.md")); err != nil {
				t.Fatal(err)
			}
			if preview, pruned := run(true), run(false); preview != 1 || pruned != 1 {
				t.Errorf("dry run counted %d, sync removed %d, want drop.md", preview, pruned)
			}
		})
	}
}

// Without file links, a copy whose source file is gone is still pruned after the
// project folder moved, or its .skillshare folder became skillshare.
func TestRunExtraTargets_CopiesAfterTheProjectMoved(t *testing.T) {
	defer SetFileLinksForTest(false)()
	for _, tt := range []struct {
		name, from, to string // the project's folder, relative to one parent
		oldDir, newDir string
		target         config.ExtraTargetConfig
		file, copied   string
	}{
		{"moved", "a", "b/c", ".skillshare", ".skillshare", config.ExtraTargetConfig{}, "x.md", "x.md"},
		{"moved, flatten", "a", "b", ".skillshare", ".skillshare", config.ExtraTargetConfig{Flatten: true}, "sub/x.md", "x.md"},
		{"visible folder", "a", "a", ".skillshare", "skillshare", config.ExtraTargetConfig{}, "x.md", "x.md"},
		{"moved, visible folder", "a", "b", ".skillshare", "skillshare", config.ExtraTargetConfig{}, "x.md", "x.md"},
	} {
		for _, older := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, manifest of an older version %v", tt.name, older), func(t *testing.T) {
				_, root := setupExtrasTest(t, nil)
				write := func(path string) {
					if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0755), os.WriteFile(path, []byte(path), 0644)); err != nil {
						t.Fatal(err)
					}
				}
				run := func(project, dir string, dryRun, force bool) *ExtraResult {
					target := tt.target
					target.Path = filepath.Join(project, ".claude", "rules")
					r := RunExtraTargets(config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{target}}, filepath.Join(project, dir, "extras", "rules"), ExtraRunOptions{DryRun: dryRun, Force: force, ProjectRoot: project, ResolvePath: config.ExpandPath}).Targets[0]
					if r.Err != nil || len(r.Result.Errors) > 0 {
						t.Fatalf("sync: %v %+v", r.Err, r.Result)
					}
					return r.Result
				}
				from, to := filepath.Join(root, tt.from), filepath.Join(root, tt.to)
				source := filepath.Join(from, tt.oldDir, "extras", "rules")
				write(filepath.Join(from, tt.oldDir, "config.yaml"))
				write(filepath.Join(source, "stay.md"))
				write(filepath.Join(source, "edited.md"))
				write(filepath.Join(source, tt.file))
				run(from, tt.oldDir, false, false)
				if older {
					m, err := ReadManifest(filepath.Join(from, ".claude", "rules"))
					if err != nil {
						t.Fatal(err)
					}
					m.RelativeDirs = nil
					if err := WriteManifest(filepath.Join(from, ".claude", "rules"), m); err != nil {
						t.Fatal(err)
					}
					run(from, tt.oldDir, false, false) // records how the target reaches the folder
				}

				if from != to {
					if err := errors.Join(os.MkdirAll(filepath.Dir(to), 0755), os.Rename(from, to)); err != nil {
						t.Fatal(err)
					}
				}
				if tt.oldDir != tt.newDir {
					if err := os.Rename(filepath.Join(to, tt.oldDir), filepath.Join(to, tt.newDir)); err != nil {
						t.Fatal(err)
					}
				}
				edited := filepath.Join(to, ".claude", "rules", "edited.md")
				mustWrite(t, edited, "mine") // always stays, so it is not counted
				for _, name := range []string{tt.file, "edited.md"} {
					if err := os.Remove(filepath.Join(to, tt.newDir, "extras", "rules", name)); err != nil {
						t.Fatal(err)
					}
				}
				if from != to {
					// The project may also be one that the target folder was copied
					// into, so its copy stays until --force.
					for _, dryRun := range []bool{true, false, true, false} {
						if r := run(to, tt.newDir, dryRun, false); r.Pruned != 0 || !strings.Contains(strings.Join(r.Warnings, "\n"), "kept 1 file from "+source+", which no longer exists") {
							t.Errorf("dry run %v: want the copy kept with a warning, got %+v", dryRun, r)
						}
					}
				}
				for _, dryRun := range []bool{true, false} {
					// The one warning is that file links are unavailable.
					if r := run(to, tt.newDir, dryRun, from != to); r.Pruned != 1 || len(r.Warnings) != 1 {
						t.Errorf("dry run %v: want the copy removed, got %+v", dryRun, r)
					}
				}
				if _, err := os.Lstat(filepath.Join(to, ".claude", "rules", tt.copied)); !os.IsNotExist(err) {
					t.Errorf("the copy is still there: %v", err)
				}
				if got := readFile(t, edited); got != "mine" {
					t.Errorf("the edited copy holds %q", got)
				}
				// A sync that changes nothing leaves the manifest as it is.
				path := filepath.Join(to, ".claude", "rules", ManifestFile)
				before := readFile(t, path)
				if run(to, tt.newDir, false, false); readFile(t, path) != before {
					t.Error("the next sync wrote the manifest again")
				}
			})
		}
	}
}

// Two extras that share a folder both still know their files after a move, also
// one that no longer converts them.
func TestRunExtraTargets_SharedFolderAfterTheProjectMoved(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no cat")
	}
	defer SetFileLinksForTest(false)()
	_, root := setupExtrasTest(t, nil)
	source := func(project, name string) string { return filepath.Join(project, ".skillshare", "extras", name) }
	run := func(project, extension string, force bool) (pruned int) {
		target := config.ExtraTargetConfig{Path: filepath.Join(project, ".claude", "rules")}
		opts := ExtraRunOptions{Force: force, ProjectRoot: project, ResolvePath: config.ExpandPath, ResolveExtension: func(ext string) (*ExtensionSpec, error) {
			if ext == "" {
				return nil, nil
			}
			return &ExtensionSpec{Run: []string{"cat"}}, nil
		}}
		for _, name := range []string{"conv", "rules"} {
			target.Extension = ""
			if name == "conv" {
				target.Extension = extension
			}
			pruned += RunExtraTargets(config.ExtraConfig{Name: name, Targets: []config.ExtraTargetConfig{target}}, source(project, name), opts).Targets[0].Result.Pruned
		}
		return pruned
	}
	from, to := filepath.Join(root, "a"), filepath.Join(root, "b")
	for _, name := range []string{"conv", "rules"} {
		mustWrite(t, filepath.Join(source(from, name), name+"-stay.md"), name)
		mustWrite(t, filepath.Join(source(from, name), name+"-drop.md"), name)
	}
	run(from, "same", false)
	if err := os.Rename(from, to); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"conv", "rules"} {
		if err := os.Remove(filepath.Join(source(to, name), name+"-drop.md")); err != nil {
			t.Fatal(err)
		}
	}
	if pruned := run(to, "", false); pruned != 0 {
		t.Errorf("removed %d without --force", pruned)
	}
	if pruned := run(to, "", true); pruned != 2 {
		t.Errorf("removed %d, want the dropped file of each extra", pruned)
	}
	m, err := ReadManifest(filepath.Join(to, ".claude", "rules"))
	if err != nil || len(m.RelativeDirs) != 2 {
		t.Errorf("want only the two current folders, got %v, %v", m.RelativeDirs, err)
	}
	for _, name := range []string{"conv-stay.md", "rules-stay.md"} {
		if _, err := os.Stat(filepath.Join(to, ".claude", "rules", name)); err != nil {
			t.Error(err)
		}
	}
}

// A target folder copied into another project keeps its copies, also when the
// first project is gone and they may be the only ones.
func TestRunExtraTargets_KeepsCopiesOfAnotherProject(t *testing.T) {
	defer SetFileLinksForTest(false)()
	_, root := setupExtrasTest(t, nil)
	run := func(project string) *ExtraResult {
		target := config.ExtraTargetConfig{Path: filepath.Join(project, ".claude", "rules")}
		return RunExtraTargets(config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{target}}, filepath.Join(project, ".skillshare", "extras", "rules"), ExtraRunOptions{ProjectRoot: project, ResolvePath: config.ExpandPath}).Targets[0].Result
	}
	a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
	mustWrite(t, filepath.Join(a, ".skillshare", "extras", "rules", "a.md"), "a")
	mustWrite(t, filepath.Join(b, ".skillshare", "extras", "rules", "b.md"), "b")
	run(a)
	if err := os.CopyFS(filepath.Join(b, ".claude"), os.DirFS(filepath.Join(a, ".claude"))); err != nil {
		t.Fatal(err)
	}
	for _, warnings := range []int{1, 2} {
		// The first is that file links are unavailable.
		if r := run(b); r.Synced != 1 || r.Pruned != 0 || len(r.Warnings) != warnings {
			t.Errorf("want b.md synced and a.md kept, got %+v", r)
		}
		if err := os.RemoveAll(a); err != nil {
			t.Fatal(err)
		}
	}
}

// A source folder that is a link stays the extra's own when it leads elsewhere.
func TestRunExtraTargets_PrunesCopiesAfterTheSourceLinkChanged(t *testing.T) {
	defer SetFileLinksForTest(false)()
	_, root := setupExtrasTest(t, nil)
	source := filepath.Join(root, "rules")
	mustWrite(t, filepath.Join(root, "one", "drop.md"), "")
	mustWrite(t, filepath.Join(root, "two", "stay.md"), "")
	target := config.ExtraTargetConfig{Path: filepath.Join(root, ".claude", "rules")}
	pruned := 0
	for _, dir := range []string{"one", "two"} {
		_ = os.Remove(source)
		if err := os.Symlink(filepath.Join(root, dir), source); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		pruned = RunExtraTargets(config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{target}}, source, ExtraRunOptions{ProjectRoot: root, ResolvePath: config.ExpandPath}).Targets[0].Result.Pruned
	}
	if pruned != 1 {
		t.Errorf("removed %d, want drop.md", pruned)
	}
}

// A conversion replaces the extra's own copies after .skillshare became
// skillshare, and the diff says so.
func TestReplacesExtraCopy_RenamedProjectFolder(t *testing.T) {
	defer SetFileLinksForTest(false)()
	_, root := setupExtrasTest(t, nil)
	source := func(dir string) string { return filepath.Join(root, dir, "extras", "rules") }
	mustWrite(t, filepath.Join(root, ".skillshare", "config.yaml"), "")
	mustWrite(t, filepath.Join(source(".skillshare"), "x.md"), "x")
	target := config.ExtraTargetConfig{Path: filepath.Join(root, ".claude", "rules")}
	RunExtraTargets(config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{target}}, source(".skillshare"), ExtraRunOptions{ProjectRoot: root, ResolvePath: config.ExpandPath})
	if err := os.Rename(filepath.Join(root, ".skillshare"), filepath.Join(root, "skillshare")); err != nil {
		t.Fatal(err)
	}
	target.Extension = "same"
	if !ReplacesExtraCopy(target, source("skillshare"), []string{"x.md"})("x.md") {
		t.Error("the diff takes the copy for another extra's")
	}
}

// A source folder that is missing may be on a drive that is not connected, so its
// copies stay when another extra shares the target.
func TestRunExtraTargets_KeepsCopiesOfAMissingSource(t *testing.T) {
	defer SetFileLinksForTest(false)()
	a, tgt := setupExtrasTest(t, map[string]string{"a.md": "a"})
	b := t.TempDir()
	mustWrite(t, filepath.Join(b, "b.md"), "b")
	run := func(src string) int {
		return RunExtraTargets(config.ExtraConfig{Name: "x", Targets: []config.ExtraTargetConfig{{Path: tgt}}}, src, ExtraRunOptions{ResolvePath: config.ExpandPath}).Targets[0].Result.Pruned
	}
	run(a)
	if err := os.Rename(a, a+"-gone"); err != nil {
		t.Fatal(err)
	}
	if n := run(b); n != 0 {
		t.Errorf("removed %d copies of a source that is missing", n)
	}
}

// A copy made in place of a link goes where the link would: with its target or
// with the source folder it came from.
func TestClearExtraTarget_MergeRemovesCopiesOfLinks(t *testing.T) {
	defer SetFileLinksForTest(false)()
	src, tgt := setupExtrasTest(t, map[string]string{
		"a.md": "a", ".hidden.md": "a", "sub/.hidden.md": "a", "edited.md": "a", "linked/x.md": "a", "shared.md": "both", "mine.md": "a",
	})
	other, elsewhere := t.TempDir(), t.TempDir()
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(other, "b.md"), "b")
	write(filepath.Join(other, "shared.md"), "both")
	write(filepath.Join(tgt, "mine.md"), "a")
	for _, dir := range []string{other, src} {
		if _, err := syncExtraDir(dir, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(tgt, "edited.md"), "mine")
	// The user moved this folder and left a link to it.
	if err := os.Rename(filepath.Join(tgt, "linked"), filepath.Join(elsewhere, "linked")); err != nil {
		t.Fatal(err)
	}
	symlinkOrSkip(t, filepath.Join(elsewhere, "linked"), filepath.Join(tgt, "linked"))

	pruned, _, errs := ClearExtraTarget(config.ExtraConfig{}, src, tgt, "", "merge", nil, nil)
	if pruned != 3 || len(errs) > 0 {
		t.Errorf("pruned %d, errors %v", pruned, errs)
	}
	for name, want := range map[string]bool{
		"a.md": false, ".hidden.md": false, "sub": false,
		"b.md": true, "shared.md": true, "edited.md": true, "linked/x.md": true, "mine.md": true,
	} {
		if _, err := os.Stat(filepath.Join(tgt, name)); (err == nil) != want {
			t.Errorf("%s: kept = %v, want %v", name, err == nil, want)
		}
	}
}

func TestClearExtraTarget_MergeKeepsWhatOthersMadeFromTheSameContent(t *testing.T) {
	defer SetFileLinksForTest(false)()
	src, tgt := setupExtrasTest(t, map[string]string{"agent.md": "same", "converted.md": "same"})
	copies := loadCopyTracker(tgt)
	for _, name := range []string{"agent.md", "converted.md"} {
		if err := os.WriteFile(filepath.Join(tgt, name), []byte("same"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	copies.record("agent.md", "")
	copies.m.Origins = map[string]string{"agent.md": "agent.md"}
	if err := copies.save(); err != nil {
		t.Fatal(err)
	}
	if _, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{Include: []string{"agent.md"}}, nil, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	copies = loadCopyTracker(tgt)
	copies.record("converted.md", src)
	copies.recordSource("converted.md", filepath.Join(src, "converted.md"))
	if err := copies.save(); err != nil {
		t.Fatal(err)
	}

	if pruned, _, errs := ClearExtraTarget(config.ExtraConfig{}, src, tgt, "", "merge", nil, nil); pruned != 0 || len(errs) > 0 {
		t.Errorf("pruned %d, errors %v; want nothing removed", pruned, errs)
	}
}

func TestClearExtraTarget_KeepsCopiesWhenFoldersOverlap(t *testing.T) {
	defer SetFileLinksForTest(false)()
	src, tgt := setupExtrasTest(t, map[string]string{"a.md": "a"})
	if _, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(tgt, "source")
	if err := os.Rename(src, moved); err != nil {
		t.Fatal(err)
	}
	symlinkOrSkip(t, moved, src)

	pruned, _, errs := ClearExtraTarget(config.ExtraConfig{}, src, tgt, "", "merge", nil, nil)
	if pruned != 0 || len(errs) != 1 {
		t.Errorf("pruned %d, errors %v; want only the overlap reported", pruned, errs)
	}
}

// Two extras with the same file must not hand its copy back and forth: that
// rewrites the manifest on every sync, and clearing one takes it from the other.
func TestRunExtraTargets_SharedCopyStaysWithItsMaker(t *testing.T) {
	defer SetFileLinksForTest(false)()
	convert := &ExtensionSpec{Run: []string{"cat"}, OutputExt: "md"}
	for file, maker := range map[string]struct {
		mode    string
		flatten bool
		spec    *ExtensionSpec
		output  string
	}{
		"dir/x.md": {mode: "merge", output: "dir/x.md"},
		"sub/x.md": {mode: "merge", flatten: true, output: "x.md"},
		"x.txt":    {mode: "copy", spec: convert, output: "x.md"},
	} {
		t.Run(file, func(t *testing.T) {
			a, tgt := setupExtrasTest(t, map[string]string{file: "same"})
			b := t.TempDir()
			writeFile(t, filepath.Join(b, maker.output), "same")
			run := func() string {
				if _, err := syncExtraDir(a, tgt, maker.mode, config.ExtraTargetConfig{Flatten: maker.flatten}, maker.spec, ExtraSyncOptions{}); err != nil {
					t.Fatal(err)
				}
				if _, err := syncExtraDir(b, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(filepath.Join(tgt, ManifestFile))
				if err != nil {
					t.Fatal(err)
				}
				return string(data)
			}
			if first, second := run(), run(); first != second {
				t.Errorf("manifest changed:\n%s\n%s", first, second)
			}
			if pruned, _, errs := ClearExtraTarget(config.ExtraConfig{}, b, tgt, "", "merge", nil, nil); pruned != 0 || len(errs) > 0 {
				t.Errorf("clearing the other extra pruned %d, errors %v", pruned, errs)
			}
		})
	}
}

// A file moved from one extra to another stays in the target, though the first
// has a file of that name elsewhere.
func TestRunExtraTargets_TakesOverACopyItsMakerDropped(t *testing.T) {
	defer SetFileLinksForTest(false)()
	a, tgt := setupExtrasTest(t, map[string]string{"x.md": "moved", "sub/x.md": "other"})
	b := t.TempDir()
	run := func(src string) {
		if _, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	run(a)
	if err := os.Rename(filepath.Join(a, "x.md"), filepath.Join(b, "x.md")); err != nil {
		t.Fatal(err)
	}
	run(b)
	run(a)
	if _, err := os.Stat(filepath.Join(tgt, "x.md")); err != nil {
		t.Error(err)
	}
}

func TestSyncExtra_PrunesOwnCopyWhenSourceIsReachedThroughALink(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"a.md": "a", "drop.md": "drop"})
	alias := filepath.Join(t.TempDir(), "alias")
	symlinkOrSkip(t, src, alias)
	defer SetFileLinksForTest(false)()
	sync := func(dir string) *ExtraResult {
		result, err := syncExtraDir(dir, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	sync(alias)
	if err := os.Remove(filepath.Join(src, "drop.md")); err != nil {
		t.Fatal(err)
	}
	if result := sync(src); result.Pruned != 1 {
		t.Errorf("pruned %d, want drop.md", result.Pruned)
	}
}
