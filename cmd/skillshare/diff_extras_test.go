package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/sync"
	"skillshare/internal/utils"
)

func TestCollectExtrasDiff_SymlinkModeChecksTheFolderLink(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "a.md"), []byte("# A"), 0644); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "rules")
	if err := os.Symlink(src, target); err != nil {
		t.Fatal(err)
	}
	extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "symlink"}}}}

	got := collectExtrasDiff(extras, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil)
	if len(got) != 1 || !got[0].synced || len(got[0].items) != 0 {
		t.Errorf("a folder linked to the source: expected in sync, got %+v", got)
	}
}

// A project target's extras are linked with relative text, here written from
// the real folder behind a symlinked .claude.
func TestCollectExtrasDiff_MergeRelativeLinkInSync(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, ".skillshare", "extras", "rules")
	writeTestFile(t, src, "a.md", "# A")
	physical := filepath.Join(root, "storage", "nested", "claude")
	if err := os.MkdirAll(filepath.Join(physical, "rules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(physical, filepath.Join(root, ".claude")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	rel, err := filepath.Rel(filepath.Join(physical, "rules"), filepath.Join(src, "a.md"))
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, ".claude", "rules")
	if err := os.Symlink(rel, filepath.Join(target, "a.md")); err != nil {
		t.Fatal(err)
	}
	extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "merge"}}}}

	got := collectExtrasDiff(extras, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil)
	if len(got) != 1 || !got[0].synced || len(got[0].items) != 0 {
		t.Errorf("a synced relative link: expected in sync, got %+v", got)
	}
}

func TestCollectExtrasDiff_LeftoverFolderLinkIsOneChange(t *testing.T) {
	src, target := t.TempDir(), filepath.Join(t.TempDir(), "rules")
	writeTestFile(t, src, "a.md", "# A")
	if err := os.Symlink(src, target); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}}

	got := collectExtrasDiff(extras, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil)
	if len(got) != 1 || got[0].synced || len(got[0].items) != 1 || got[0].items[0].file != "rules" {
		t.Errorf("want one change for the folder, got %+v", got)
	}
}

func TestCollectExtrasDiff_SaysALinkElsewhereNeedsForce(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		src, target, other := t.TempDir(), t.TempDir(), t.TempDir()
		writeTestFile(t, src, "a.md", "# A")
		writeTestFile(t, other, "own.md", "# Own")
		if err := os.Symlink(filepath.Join(other, "own.md"), filepath.Join(target, "a.md")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: mode}}}}

		got := collectExtrasDiff(extras, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil)
		if len(got) != 1 || len(got[0].items) != 1 || got[0].items[0].reason != sync.ForeignExtraLinkReason {
			t.Errorf("%s: want one kept link, got %+v", mode, got)
		}
		if plain, force := extrasDiffNext(got); plain || !force {
			t.Errorf("%s: plain sync suggested %v, --force %v; only --force replaces the link", mode, plain, force)
		}
	}
}

func TestExtrasDiffNext_SuggestsTheSyncThatReplacesTheFile(t *testing.T) {
	for name, tt := range map[string]struct {
		mode         string
		links        bool // whether file links are available
		recorded     bool // whether sync recorded the target file as its copy
		folderSource bool
		plain, force bool
	}{
		"copy mode":                  {mode: "copy", force: true},
		"local file in merge mode":   {mode: "merge", links: true, force: true},
		"leftover copy, links again": {mode: "merge", links: true, recorded: true, plain: true},
		"copy in place of a link":    {mode: "merge", recorded: true, plain: true},
		"local file, no links":       {mode: "merge", force: true},
		"cannot be compared":         {mode: "copy", folderSource: true},
	} {
		t.Run(name, func(t *testing.T) {
			if tt.links && !sync.CanCreateFileLink() {
				t.Skip("file links unavailable")
			}
			defer sync.SetFileLinksForTest(tt.links)()
			src, target := t.TempDir(), t.TempDir()
			writeTestFile(t, target, "a.md", "old")
			if tt.folderSource {
				if err := os.Symlink(t.TempDir(), filepath.Join(src, "a.md")); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
			} else {
				writeTestFile(t, src, "a.md", "new")
			}
			if tt.recorded {
				sum, err := utils.FileHash(filepath.Join(target, "a.md"))
				if err != nil {
					t.Fatal(err)
				}
				if err := sync.WriteManifest(target, &sync.Manifest{Managed: map[string]string{"a.md": sum}}); err != nil {
					t.Fatal(err)
				}
			}
			extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: tt.mode}}}}

			got := collectExtrasDiff(extras, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil)
			if len(got) != 1 || len(got[0].items) != 1 {
				t.Fatalf("want one difference, got %+v", got)
			}
			if plain, force := extrasDiffNext(got); plain != tt.plain || force != tt.force {
				t.Errorf("suggested sync %v, --force %v; want %v, %v (%s)", plain, force, tt.plain, tt.force, got[0].items[0].reason)
			}
			// The suggestion holds only if that sync resolves the difference.
			if tt.plain || tt.force {
				sync.RunExtraTargets(extras[0], src, sync.ExtraRunOptions{Force: tt.force, ResolvePath: config.ExpandPath})
				if got := collectExtrasDiff(extras, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil); !got[0].synced {
					t.Errorf("still out of sync after the suggested command: %+v", got[0].items)
				}
			}
			detail := diffTUIModel{}.buildExtraDetail(diffExtraItem{result: got[0]})
			if strings.Contains(detail, "skillshare sync extras\n") != tt.plain || strings.Contains(detail, "skillshare sync extras --force\n") != tt.force {
				t.Errorf("details suggest another command:\n%s", detail)
			}
		})
	}
}

func TestCollectExtrasDiff_ALinkToTheFileTheSourceLinksToIsInSync(t *testing.T) {
	src, target, other := t.TempDir(), t.TempDir(), t.TempDir()
	writeTestFile(t, other, "own.md", "# Own")
	for _, dir := range []string{src, target} {
		if err := os.Symlink(filepath.Join(other, "own.md"), filepath.Join(dir, "a.md")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "merge"}}}}

	if got := collectExtrasDiff(extras, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil); len(got) != 1 || !got[0].synced {
		t.Errorf("want in sync, got %+v", got)
	}
}

func TestOldExtraLinkDirs_OnlyWhenSyncKeepsTheLinks(t *testing.T) {
	oldDir, newDir := t.TempDir(), t.TempDir()
	folder := func(mode string) config.ExtraConfig {
		return config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: "t", Mode: mode}}}
	}
	file := folder("symlink")
	file.File = "AGENTS.md"
	for name, tt := range map[string]struct {
		extra    config.ExtraConfig
		old, new string
		want     bool
	}{
		"merge":             {folder(""), oldDir, newDir, true},
		"symlink":           {folder("symlink"), oldDir, newDir, true},
		"copy has no links": {folder("copy"), oldDir, newDir, false},
		"single file":       {file, oldDir, newDir, false},
		"same folder":       {folder(""), oldDir, oldDir, false},
		"old folder gone":   {folder(""), filepath.Join(oldDir, "gone"), newDir, false},
	} {
		if got := oldExtraLinkDirs(tt.extra, tt.old, tt.new); (len(got) > 0) != tt.want {
			t.Errorf("%s: got %q, want a folder: %v", name, got, tt.want)
		}
	}
}

func TestExtrasListTUISync_SaysAFileWasSkipped(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "src"), "a.md", "# A")
	writeTestFile(t, filepath.Join(dir, "rules"), "a.md", "# Mine")
	m := extrasListTUIModel{
		projCfg:    &config.ProjectConfig{Extras: []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: filepath.Join(dir, "rules")}}}}},
		cwd:        dir,
		sourceFunc: func(config.ExtraConfig) string { return filepath.Join(dir, "src") },
	}

	got, err := m.doSync("rules", "")
	if err != nil || !strings.Contains(got, "1 file skipped") {
		t.Errorf("message = %q, %v; want the skipped file named", got, err)
	}

	// A file that already holds the source's content needs nothing.
	writeTestFile(t, filepath.Join(dir, "rules"), "a.md", "# A")
	if got, err := m.doSync("rules", ""); err != nil || strings.Contains(got, "skipped") {
		t.Errorf("message = %q, %v; want no skipped file", got, err)
	}
}

func TestCollectExtrasDiff_FlattenedLink(t *testing.T) {
	src, target := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(src, "folder"), 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(src, "folder", "note.md")
	outside := filepath.Join(t.TempDir(), "other.md")
	for _, p := range []string{file, outside} {
		if err := os.WriteFile(p, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "merge", Flatten: true}}}}
	for _, dest := range []string{file, outside} {
		link := filepath.Join(target, "note.md")
		if err := os.Symlink(dest, link); err != nil {
			t.Fatal(err)
		}
		got := collectExtrasDiff(extras, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil)[0]
		if dest == file && !got.synced || dest == outside && (len(got.items) != 1 || got.items[0].reason != sync.ForeignExtraLinkReason) {
			t.Errorf("dest=%s: %+v", dest, got)
		}
		if err := os.Remove(link); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCollectExtrasDiff_TransformCollision(t *testing.T) {
	src, ext := t.TempDir(), t.TempDir()
	writeTestFile(t, src, "intro.md", "first")
	writeTestFile(t, src, "intro.rst", "second")
	writeTestFile(t, ext, "extension.yaml", "run: [cat]\noutput_ext: txt\n")
	target := config.ExtraTargetConfig{Path: t.TempDir(), Mode: "copy", Extension: ext}
	extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{target}}}
	got := collectExtrasDiff(extras, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil)
	if len(got) != 1 || len(got[0].items) != 1 || got[0].items[0].file != "intro.txt" {
		t.Fatalf("expected one converted file, got %+v", got)
	}
}

func TestCollectExtrasDiff_FolderInPlaceSuggestsOnlyWhatHelps(t *testing.T) {
	ext := t.TempDir()
	writeTestFile(t, ext, "extension.yaml", "run: [cat]\noutput_ext: md\n")
	for name, tt := range map[string]struct {
		extra config.ExtraConfig
		full  bool // whether the folder holds a file
		force bool // whether sync --force solves it
	}{
		"empty, merge":       {extra: config.ExtraConfig{Targets: []config.ExtraTargetConfig{{Mode: "merge"}}}, force: true},
		"empty, copy":        {extra: config.ExtraConfig{Targets: []config.ExtraTargetConfig{{Mode: "copy"}}}, force: true},
		"full, merge":        {extra: config.ExtraConfig{Targets: []config.ExtraTargetConfig{{Mode: "merge"}}}, full: true},
		"full, copy":         {extra: config.ExtraConfig{Targets: []config.ExtraTargetConfig{{Mode: "copy"}}}, full: true},
		"full, extension":    {extra: config.ExtraConfig{Targets: []config.ExtraTargetConfig{{Mode: "copy", Extension: ext}}}, full: true, force: true},
		"empty, single file": {extra: config.ExtraConfig{File: "a.md", Targets: []config.ExtraTargetConfig{{Mode: "copy"}}}},
	} {
		t.Run(name, func(t *testing.T) {
			if tt.extra.Targets[0].Mode == "merge" && !sync.CanCreateFileLink() {
				t.Skip("file links unavailable")
			}
			t.Setenv("XDG_DATA_HOME", t.TempDir())
			src, target := t.TempDir(), t.TempDir()
			writeTestFile(t, src, "a.md", "new")
			if err := os.Mkdir(filepath.Join(target, "a.md"), 0755); err != nil {
				t.Fatal(err)
			}
			if tt.full {
				writeTestFile(t, filepath.Join(target, "a.md"), "mine.md", "mine")
			}
			tt.extra.Name = "rules"
			tt.extra.Targets[0].Path = target
			diff := func() []extraDiffResult {
				return collectExtrasDiff([]config.ExtraConfig{tt.extra}, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil)
			}

			got := diff()
			if plain, force := extrasDiffNext(got); len(got[0].items) != 1 || plain || force != tt.force {
				t.Errorf("suggested sync %v, --force %v; want only --force %v: %+v", plain, force, tt.force, got)
			}
			sync.RunExtraTargets(tt.extra, src, sync.ExtraRunOptions{Force: true, ResolvePath: config.ExpandPath, ResolveExtension: func(e string) (*sync.ExtensionSpec, error) { return resolveExtension(e, "") }})
			if got := diff(); got[0].synced != tt.force {
				t.Errorf("after --force: synced = %v, want %v: %+v", got[0].synced, tt.force, got[0].items)
			}
		})
	}
}

func TestCollectExtrasDiff_SourceThatLinksToTheTargetFile(t *testing.T) {
	src, target := t.TempDir(), t.TempDir()
	writeTestFile(t, target, "a.md", "mine")
	if err := os.Symlink(filepath.Join(target, "a.md"), filepath.Join(src, "a.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	targets := []config.ExtraTargetConfig{{Path: target, Mode: "merge"}}
	diff := func(file string) extraDiffResult {
		return collectExtrasDiff([]config.ExtraConfig{{Name: "rules", File: file, Targets: targets}}, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil)[0]
	}
	if got := diff(""); !got.synced {
		t.Errorf("sync leaves the file as it is, but diff lists %+v", got.items)
	}
	// A single-file extra refuses such a source, with --force too.
	single := diff("a.md")
	if plain, force := extrasDiffNext([]extraDiffResult{single}); plain || force || len(single.items) != 1 || single.items[0].reason != sync.OwnSourceReason {
		t.Errorf("suggested sync %v, --force %v: %+v", plain, force, single)
	}
}

// No sync solves these, not even with --force, so diff must not suggest one.
func TestCollectExtrasDiff_SuggestsNoSyncThatCannotHelp(t *testing.T) {
	if !sync.CanCreateFileLink() {
		t.Skip("file links unavailable")
	}
	ext := t.TempDir()
	writeTestFile(t, ext, "extension.yaml", "run: [sed, s/x/y/]\noutput_ext: md\n")
	mkdir := func(t *testing.T, path string) {
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
	}
	link := func(t *testing.T, to, at string) {
		if err := os.Symlink(to, at); err != nil {
			t.Fatal(err)
		}
	}
	for name, tt := range map[string]struct {
		file   string
		target config.ExtraTargetConfig
		setup  func(t *testing.T, src, target string)
		reason string
	}{
		"source folder is the target folder": {setup: func(t *testing.T, src, target string) {
			writeTestFile(t, target, "a.md", "mine")
			if err := os.Remove(src); err != nil {
				t.Fatal(err)
			}
			link(t, target, src)
		}, reason: sync.OwnSourceReason},
		"copy of a link to a folder": {target: config.ExtraTargetConfig{Mode: "copy"}, setup: func(t *testing.T, src, target string) {
			link(t, t.TempDir(), filepath.Join(src, "a"))
			mkdir(t, filepath.Join(target, "a"))
		}, reason: sync.FolderLinkCopiedReason},
		"converted file is the source": {target: config.ExtraTargetConfig{Mode: "copy", Extension: ext}, setup: func(t *testing.T, src, target string) {
			writeTestFile(t, target, "a.md", "x")
			link(t, filepath.Join(target, "a.md"), filepath.Join(src, "a.md"))
		}, reason: sync.OwnSourceReason},
		"converted folder holds the source": {target: config.ExtraTargetConfig{Mode: "copy", Extension: ext}, setup: func(t *testing.T, src, target string) {
			mkdir(t, filepath.Join(target, "a.md"))
			writeTestFile(t, filepath.Join(target, "a.md"), "in.md", "x")
			link(t, filepath.Join(target, "a.md", "in.md"), filepath.Join(src, "a.md"))
		}, reason: sync.OwnSourceReason},
		"converted from a broken link": {target: config.ExtraTargetConfig{Mode: "copy", Extension: ext}, setup: func(t *testing.T, src, target string) {
			link(t, filepath.Join(src, "gone.md"), filepath.Join(src, "a.md"))
			mkdir(t, filepath.Join(target, "a.md", "mine"))
		}, reason: sync.SourceFileReason},
		"copy of a broken link": {target: config.ExtraTargetConfig{Mode: "copy"}, setup: func(t *testing.T, src, target string) {
			link(t, filepath.Join(src, "gone.md"), filepath.Join(src, "a.md"))
		}, reason: sync.SourceFileReason},
		"flattened onto a full folder": {target: config.ExtraTargetConfig{Flatten: true}, setup: func(t *testing.T, src, target string) {
			mkdir(t, filepath.Join(src, "sub"))
			writeTestFile(t, filepath.Join(src, "sub"), "a.md", "new")
			mkdir(t, filepath.Join(target, "a.md", "mine"))
		}, reason: sync.FolderBlocksReason},
		"import into a linked folder": {file: "a.md", target: config.ExtraTargetConfig{Mode: "import"}, setup: func(t *testing.T, src, target string) {
			writeTestFile(t, src, "a.md", "new")
			link(t, t.TempDir(), filepath.Join(target, "a.md"))
		}, reason: sync.FolderBlocksReason},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_DATA_HOME", t.TempDir())
			src, target := t.TempDir(), t.TempDir()
			tt.setup(t, src, target)
			tt.target.Path = target
			extra := config.ExtraConfig{Name: "rules", File: tt.file, Targets: []config.ExtraTargetConfig{tt.target}}
			for _, when := range []string{"before", "after --force"} {
				got := collectExtrasDiff([]config.ExtraConfig{extra}, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil)
				if plain, force := extrasDiffNext(got); plain || force || got[0].synced || len(got[0].items) != 1 || got[0].items[0].reason != tt.reason {
					t.Errorf("%s: suggested sync %v, --force %v, want none for %q: %+v", when, plain, force, tt.reason, got)
				}
				sync.RunExtraTargets(extra, src, sync.ExtraRunOptions{Force: true, ResolvePath: config.ExpandPath, ResolveExtension: func(e string) (*sync.ExtensionSpec, error) { return resolveExtension(e, "") }})
			}
		})
	}
}

// Plain sync keeps an output it wrote before, so only --force brings in the change.
func TestCollectExtrasDiff_ChangedConvertedFileNeedsForce(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	ext, src, target := t.TempDir(), t.TempDir(), t.TempDir()
	writeTestFile(t, ext, "extension.yaml", "run: [cat]\noutput_ext: md\n")
	writeTestFile(t, src, "a.md", "old")
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy", Extension: ext}}}
	run := func(force bool) {
		sync.RunExtraTargets(extra, src, sync.ExtraRunOptions{Force: force, ResolvePath: config.ExpandPath, ResolveExtension: func(e string) (*sync.ExtensionSpec, error) { return resolveExtension(e, "") }})
	}
	diff := func() []extraDiffResult {
		return collectExtrasDiff([]config.ExtraConfig{extra}, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, nil)
	}
	run(false)
	writeTestFile(t, src, "a.md", "new")
	run(false)
	if plain, force := extrasDiffNext(diff()); plain || !force {
		t.Errorf("suggested sync %v, --force %v; want only --force", plain, force)
	}
	run(true)
	if got := diff(); !got[0].synced {
		t.Errorf("after --force: %+v", got)
	}
}

func TestCollectExtrasDiff_ListsWhatSyncRemoves(t *testing.T) {
	if !sync.CanCreateFileLink() {
		t.Skip("file links unavailable")
	}
	src, target := t.TempDir(), t.TempDir()
	for _, name := range []string{"keep.md", "drop.md", "nas.md"} {
		dir := src
		if name == "nas.md" {
			dir = filepath.Join(src, "nas")
			if err := os.Mkdir(dir, 0755); err != nil {
				t.Fatal(err)
			}
		}
		writeTestFile(t, dir, name, name)
	}
	extra := config.ExtraConfig{Name: config.AgentsExtraName, Targets: []config.ExtraTargetConfig{{Path: target}}}
	sync.RunExtraTargets(extra, src, sync.ExtraRunOptions{ResolvePath: config.ExpandPath})
	for _, name := range []string{"drop.md", "nas/nas.md"} {
		if err := os.Remove(filepath.Join(src, name)); err != nil {
			t.Fatal(err)
		}
	}
	// A second extra on the same folder has nothing of its own to remove.
	other := config.ExtraConfig{Name: "other", Targets: extra.Targets}
	diff := func(agentPaths map[string]bool, extras ...config.ExtraConfig) []extraDiffResult {
		return collectExtrasDiff(extras, "", func(config.ExtraConfig) string { return src }, config.ExpandPath, agentPaths)
	}

	got := diff(nil, extra, other)
	if r := got[0]; r.synced || r.differences() != 1 || len(r.items) != 2 || r.items[0] != (extraDiffItem{"remove", "drop.md", "orphaned file"}) || r.items[1].file != sync.EmptySourceRow {
		t.Errorf("want drop.md removed and nas.md kept, got %+v", r)
	}
	if plain, force := extrasDiffNext(got[:1]); !plain || force {
		t.Errorf("suggested sync %v, --force %v; want a plain sync", plain, force)
	}
	if !got[1].synced {
		t.Errorf("drop.md is listed for both extras: %+v", got[1])
	}
	// Sync leaves a folder that agents sync manages to it.
	if got := diff(map[string]bool{filepath.Clean(target): true}, extra)[0]; !got.synced || len(got.items) != 0 {
		t.Errorf("listed what sync does not touch: %+v", got.items)
	}
	// Doctor has its own line for a broken link, and lists it once. A live link
	// to a file that a filter now leaves out has none.
	filtered := extra
	filtered.Name = "rules"
	filtered.Targets = []config.ExtraTargetConfig{{Path: target, Exclude: []string{"keep.md"}}}
	if errs, warnings := extraTargetFindings(filtered, filtered.Targets[0], src, target, "", nil); len(errs) != 1 || len(warnings) != 1 || !strings.Contains(warnings[0], "keep.md "+sync.LeftOutExtraReason) {
		t.Errorf("doctor with a filter: errors %q, warnings %q", errs, warnings)
	}
	errs, warnings := extraTargetFindings(extra, extra.Targets[0], src, target, "", nil)
	if len(errs) != 1 || !strings.Contains(errs[0], "broken symlink drop.md") || len(warnings) != 0 {
		t.Errorf("doctor: errors %q, warnings %q", errs, warnings)
	}
}

// A single-file extra before it takes the leftover link over.
func TestCollectExtrasDiff_SingleFileExtraTakesALinkOver(t *testing.T) {
	src, target := map[string]string{"one": t.TempDir(), "rules": t.TempDir()}, t.TempDir()
	writeTestFile(t, src["one"], "x.md", "")
	writeTestFile(t, src["rules"], "keep.md", "")
	if err := os.Symlink(filepath.Join(src["rules"], "x.md"), filepath.Join(target, "x.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	targets := []config.ExtraTargetConfig{{Path: target}}
	extras := []config.ExtraConfig{{Name: "one", File: "x.md", Targets: targets}, {Name: "rules", Targets: targets}}
	got := collectExtrasDiff(extras, "", func(e config.ExtraConfig) string { return src[e.Name] }, config.ExpandPath, nil)
	for _, item := range got[1].items {
		if item.action == "remove" {
			t.Errorf("listed a removal that sync does not make: %+v", item)
		}
	}
}
