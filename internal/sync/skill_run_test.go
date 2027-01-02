package sync

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
)

func skillRunSource(t *testing.T) (string, []DiscoveredSkill) {
	t.Helper()
	sourceDir := t.TempDir()
	os.MkdirAll(filepath.Join(sourceDir, "alpha"), 0755)
	os.WriteFile(filepath.Join(sourceDir, "alpha", "SKILL.md"), []byte("---\nname: alpha\n---\n# Alpha"), 0644)
	skills, err := DiscoverSourceSkills(sourceDir)
	if err != nil {
		t.Fatal(err)
	}
	return sourceDir, skills
}

func TestSyncSkillTarget_MergeLinksAndPrunesOrphans(t *testing.T) {
	sourceDir, skills := skillRunSource(t)
	targetDir := t.TempDir()
	if err := os.Symlink(filepath.Join(sourceDir, "old"), filepath.Join(targetDir, "old")); err != nil {
		t.Fatal(err)
	}
	target := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: targetDir}}

	r := SyncSkillTarget(SkillTarget{Name: "claude", Target: target, Mode: "merge"}, skills, SkillRunOptions{Source: sourceDir})

	if r.Err != nil || !slices.Equal(r.Linked, []string{"alpha"}) || !slices.Equal(r.Pruned, []string{"old"}) {
		t.Fatalf("unexpected result: %+v", r)
	}
}

func TestSyncSkillTarget_ReportsUnmatchedIncludeWithTargetName(t *testing.T) {
	sourceDir, skills := skillRunSource(t)
	for _, mode := range []string{"merge", "copy"} {
		target := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: t.TempDir(), Include: []string{"missing"}}}

		r := SyncSkillTarget(SkillTarget{Name: "claude", Target: target, Mode: mode}, skills, SkillRunOptions{Source: sourceDir})

		want := `claude: include filter "missing" matches no skill in the source, so it adds nothing to this target`
		if r.Err != nil || !slices.Contains(r.UnmatchedWarnings(), want) {
			t.Fatalf("%s: warnings = %q, want %q", mode, r.UnmatchedWarnings(), want)
		}
	}
}

func TestSyncSkillTarget_WarnsWhenExcludeRemovesEveryIncludedSkill(t *testing.T) {
	sourceDir, skills := skillRunSource(t)
	for _, mode := range []string{"merge", "copy"} {
		target := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: t.TempDir(), Include: []string{"alpha"}, Exclude: []string{"a*"}}}

		r := SyncSkillTarget(SkillTarget{Name: "claude", Target: target, Mode: mode}, skills, SkillRunOptions{Source: sourceDir})

		want := "claude: exclude filter removes every skill the include filter selects, so this target gets no skills"
		if r.Err != nil || !slices.Contains(r.Warnings, want) {
			t.Fatalf("%s: warnings = %q, want %q", mode, r.Warnings, want)
		}

		// A partial source may hold an included skill the exclude does not name.
		r = SyncSkillTarget(SkillTarget{Name: "claude", Target: target, Mode: mode}, skills, SkillRunOptions{Source: sourceDir, SourceIncomplete: true})
		if r.Err != nil || slices.Contains(r.Warnings, want) {
			t.Fatalf("%s: incomplete source warnings = %q, want none about exclude", mode, r.Warnings)
		}
	}
}

// A partial source may hold the skills the filter names, so it is not called unmatched.
func TestSyncSkillTarget_IncompleteSourceReportsNoUnmatchedInclude(t *testing.T) {
	sourceDir, skills := skillRunSource(t)
	for _, mode := range []string{"merge", "copy"} {
		target := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: t.TempDir(), Include: []string{"missing"}}}

		r := SyncSkillTarget(SkillTarget{Name: "claude", Target: target, Mode: mode}, skills, SkillRunOptions{Source: sourceDir, SourceIncomplete: true})

		if r.Err != nil || len(r.UnmatchedIncludes) != 0 {
			t.Fatalf("%s: unmatched = %+v, want none", mode, r.UnmatchedIncludes)
		}
	}
}

func TestSyncSkillTarget_SymlinkConflictNeedsForce(t *testing.T) {
	sourceDir, skills := skillRunSource(t)
	elsewhere := t.TempDir()
	linkPath := filepath.Join(t.TempDir(), "skills")
	if err := os.Symlink(elsewhere, linkPath); err != nil {
		t.Fatal(err)
	}
	target := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: linkPath}}
	st := SkillTarget{Name: "claude", Target: target, Mode: "symlink"}

	r := SyncSkillTarget(st, skills, SkillRunOptions{Source: sourceDir})
	if r.Err == nil || !strings.HasPrefix(r.Err.Error(), "conflict - symlink points to ") {
		t.Fatalf("expected conflict error, got %+v", r)
	}

	r = SyncSkillTarget(st, skills, SkillRunOptions{Source: sourceDir, Force: true})
	if r.Err != nil || r.SymlinkStatus != StatusConflict || CheckStatus(linkPath, sourceDir) != StatusLinked {
		t.Fatalf("expected forced relink, got %+v", r)
	}
}

// The user's own link to a folder that links to the source already gives the tool the
// skills, so sync has nothing to do and keeps both links.
func TestSyncSkillTarget_SymlinkThroughAnotherLink(t *testing.T) {
	sourceDir, skills := skillRunSource(t)
	dir := t.TempDir()
	first, own := filepath.Join(dir, "first"), filepath.Join(dir, "own")
	symlink(t, sourceDir, first)
	symlink(t, "first", own)
	target := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: own}}

	r := SyncSkillTarget(SkillTarget{Name: "claude", Target: target, Mode: "symlink"}, skills, SkillRunOptions{Source: sourceDir})

	if r.Err != nil || r.SymlinkStatus != StatusLinked {
		t.Fatalf("result = %+v, want linked", r)
	}
	if dest, err := os.Readlink(own); err != nil || dest != "first" {
		t.Errorf("own link leads to %q (%v), want it kept", dest, err)
	}
}

// A source that is itself a link through the target is not in place: the target holds the files.
func TestCheckStatus_SourceThroughTarget(t *testing.T) {
	dir := t.TempDir()
	files, target, source := t.TempDir(), filepath.Join(dir, "target"), filepath.Join(dir, "source")
	symlink(t, files, target)
	symlink(t, target, source)
	if got := CheckStatus(target, source); got != StatusConflict {
		t.Errorf("CheckStatus = %s, want %s", got, StatusConflict)
	}
}

func TestSyncSkillTarget_PreviewLeavingSymlink(t *testing.T) {
	source := t.TempDir()
	for _, name := range []string{"notes", "red/plan", "diary"} {
		createTempSkill(t, source, name, filepath.Base(name))
	}
	skills, err := DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"copy", "merge"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "skills")
			symlink(t, source, path)
			target := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: path, Exclude: []string{"diary"}}}
			st := SkillTarget{Name: "claude", Mode: mode, Target: target}
			var out strings.Builder
			prev := DiagOutput
			DiagOutput = &out
			defer func() { DiagOutput = prev }()
			preview := SyncSkillTarget(st, skills, SkillRunOptions{Source: source, DryRun: true})
			for rel, name := range map[string]string{"notes": "notes", "red/plan": "red__plan"} {
				src, dest := filepath.Join(source, rel), filepath.Join(path, name)
				want := "[dry-run] Would create link: " + dest + " -> " + src
				if mode == "copy" {
					want = "[dry-run] Would copy: " + src + " -> " + dest
				}
				if !slices.Contains(strings.Split(out.String(), "\n"), want) {
					t.Errorf("missing %q in %q", want, out.String())
				}
			}
			if !IsSymlinkToSource(path, source) {
				t.Fatal("preview replaced the source link")
			}
			actual := SyncSkillTarget(st, skills, SkillRunOptions{Source: source})
			if actual.Err != nil || len(actual.Linked) != 2 || !reflect.DeepEqual(preview, actual) {
				t.Fatalf("preview = %+v, sync = %+v", preview, actual)
			}
		})
	}
}

// Copy mode reads every source skill, so a skill sync cannot copy fails the
// preview with the same error.
func TestSyncSkillTarget_PreviewLeavingSymlinkReportsUnreadableSkill(t *testing.T) {
	source, skills := skillRunSource(t)
	symlink(t, filepath.Join(source, "alpha"), filepath.Join(source, "alpha", "loop"))
	path := filepath.Join(t.TempDir(), "skills")
	symlink(t, source, path)
	st := SkillTarget{Name: "claude", Mode: "copy", Target: config.TargetConfig{Path: path}}

	preview := SyncSkillTarget(st, skills, SkillRunOptions{Source: source, DryRun: true})
	actual := SyncSkillTarget(st, skills, SkillRunOptions{Source: source})

	if actual.Err == nil || preview.Err == nil || preview.Err.Error() != actual.Err.Error() || preview.Linked != nil {
		t.Fatalf("preview = %+v, sync = %+v", preview, actual)
	}
}

// One broken link leaves out only its own skill, also with --force and in both
// previews, and never drops a copy the target already has.
func TestSyncSkillTarget_CopySkipsOnlySkillWithBrokenLink(t *testing.T) {
	source := t.TempDir()
	for _, name := range []string{"aaa", "broken", "zzz"} {
		createTempSkill(t, source, name, name)
	}
	skills, err := DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "skills")
	st := SkillTarget{Name: "claude", Mode: "copy", Target: config.TargetConfig{Path: path}}
	link := filepath.Join(source, "broken", "notes.md")
	symlink(t, filepath.Join(source, "missing.md"), link)
	// The warning names the resolved path; a temp folder can be a link or a Windows short path.
	realSource, err := filepath.EvalSymlinks(source)
	if err != nil {
		t.Fatal(err)
	}
	realLink := filepath.Join(realSource, "broken", "notes.md")
	check := func(step string, r SkillTargetResult, copied, updated []string) {
		t.Helper()
		if r.Err != nil || !slices.Equal(r.Linked, copied) || !slices.Equal(r.Updated, updated) || len(r.Pruned) != 0 {
			t.Fatalf("%s: %+v", step, r)
		}
		if len(r.Warnings) != 1 || !strings.HasPrefix(r.Warnings[0], "claude: broken: ") || !strings.Contains(r.Warnings[0], realLink) {
			t.Fatalf("%s: warnings = %q, want one naming %s", step, r.Warnings, realLink)
		}
	}

	others := []string{"aaa", "zzz"}
	symlink(t, source, path)
	check("preview leaving symlink mode", SyncSkillTarget(st, skills, SkillRunOptions{Source: source, DryRun: true}), others, nil)
	check("sync", SyncSkillTarget(st, skills, SkillRunOptions{Source: source}), others, nil)
	check("forced preview", SyncSkillTarget(st, skills, SkillRunOptions{Source: source, DryRun: true, Force: true}), nil, others)
	check("forced sync", SyncSkillTarget(st, skills, SkillRunOptions{Source: source, Force: true}), nil, others)
	if _, err := os.Lstat(filepath.Join(path, "broken")); !os.IsNotExist(err) {
		t.Fatalf("broken skill was partly copied: %v", err)
	}

	os.Remove(link)
	r := SyncSkillTarget(st, skills, SkillRunOptions{Source: source})
	if r.Err != nil || !slices.Equal(r.Linked, []string{"broken"}) || len(r.Warnings) != 0 {
		t.Fatalf("sync after the link is fixed: %+v", r)
	}

	symlink(t, filepath.Join(source, "missing.md"), link)
	check("link breaks again", SyncSkillTarget(st, skills, SkillRunOptions{Source: source, Force: true}), nil, others)
	manifest, err := ReadManifest(path)
	if err != nil || manifest.Managed["broken"] == "" {
		t.Fatalf("manifest forgot the kept copy: %+v, %v", manifest, err)
	}
	if _, err := os.Stat(filepath.Join(path, "broken", "SKILL.md")); err != nil {
		t.Fatalf("earlier copy was not kept: %v", err)
	}
}

// A moved skill whose link broke on the way has no copy under its new name, so
// its old copy stays until the new one is made, also with --force.
func TestSyncSkillTarget_CopyKeepsOldCopyOfMovedSkillWithBrokenLink(t *testing.T) {
	source := t.TempDir()
	for _, name := range []string{"a", "b"} {
		createTempSkill(t, source, name, name)
	}
	note := filepath.Join(source, "note.md")
	if err := os.WriteFile(note, []byte("note"), 0644); err != nil {
		t.Fatal(err)
	}
	symlink(t, filepath.Join("..", "note.md"), filepath.Join(source, "b", "note.md"))
	target := config.TargetConfig{Path: t.TempDir()}
	targets := config.WithSharedSkillsTargets(map[string]config.TargetConfig{"codex": target, "universal": target}, "copy")
	run := func(name string, opts SkillRunOptions) SkillTargetResult {
		t.Helper()
		skills, err := DiscoverSourceSkills(source)
		if err != nil {
			t.Fatal(err)
		}
		opts.Source = source
		r := SyncSkillTarget(SkillTarget{Name: name, Mode: "copy", Target: targets[name]}, skills, opts)
		if r.Err != nil {
			t.Fatal(r.Err)
		}
		return r
	}
	run("codex", SkillRunOptions{})

	mustMkdir(t, filepath.Join(source, "g"))
	if err := os.Rename(filepath.Join(source, "b"), filepath.Join(source, "g", "b")); err != nil {
		t.Fatal(err)
	}
	previews := CopyPreviews{}
	for _, force := range []bool{false, true} {
		for _, name := range []string{"codex", "universal"} {
			preview := run(name, SkillRunOptions{DryRun: true, Force: force, CopyPreviews: previews})
			actual := run(name, SkillRunOptions{Force: force})
			if len(actual.Pruned) != 0 || len(actual.Warnings) != 2 || !strings.HasSuffix(actual.Warnings[1], ": b") || !slices.Equal(preview.Warnings, actual.Warnings) {
				t.Fatalf("%s, force %v: preview = %+v, sync = %+v", name, force, preview, actual)
			}
			if data, err := os.ReadFile(filepath.Join(target.Path, "b", "note.md")); err != nil || string(data) != "note" {
				t.Fatalf("%s, force %v: old copy = %q, %v", name, force, data, err)
			}
		}
	}

	if err := os.Rename(note, filepath.Join(source, "g", "note.md")); err != nil {
		t.Fatal(err)
	}
	r := run("codex", SkillRunOptions{})
	if !slices.Equal(r.Linked, []string{"g__b"}) || !slices.Equal(r.Pruned, []string{"b"}) || len(r.Warnings) != 0 {
		t.Fatalf("sync after the link is fixed: %+v", r)
	}

	// The copy already in place may be of another skill that this one replaced.
	os.Remove(filepath.Join(source, "g", "note.md"))
	os.RemoveAll(filepath.Join(source, "a"))
	if err := os.Rename(filepath.Join(source, "g", "b"), filepath.Join(source, "a")); err != nil {
		t.Fatal(err)
	}
	os.Remove(filepath.Join(source, "g")) // an empty folder would keep the copy by itself
	// An edited copy is held too: --force, which its own warning suggests, would not remove it.
	if err := os.WriteFile(filepath.Join(target.Path, "g__b", "SKILL.md"), []byte("edited"), 0644); err != nil {
		t.Fatal(err)
	}
	previews = CopyPreviews{}
	for _, force := range []bool{false, true} {
		for _, name := range []string{"codex", "universal"} {
			preview := run(name, SkillRunOptions{DryRun: true, Force: force, CopyPreviews: previews})
			r = run(name, SkillRunOptions{Force: force})
			if len(r.Pruned) != 0 || len(r.Warnings) != 2 || !strings.HasSuffix(r.Warnings[1], ": g__b") || !slices.Equal(preview.Warnings, r.Warnings) {
				t.Fatalf("replaced skill, %s, force %v: preview = %+v, sync = %+v", name, force, preview, r)
			}
			if data, err := os.ReadFile(filepath.Join(target.Path, "g__b", "note.md")); err != nil || string(data) != "note" {
				t.Fatalf("replaced skill, %s, force %v: old copy = %q, %v", name, force, data, err)
			}
		}
	}
}

// Only a link that leads nowhere is called broken.
func TestLinkErrorText(t *testing.T) {
	for err, want := range map[error]string{
		os.ErrNotExist:   "broken link: ",
		os.ErrPermission: "cannot follow link: ",
	} {
		got := &linkError{&os.PathError{Op: "stat", Path: "notes.md", Err: err}}
		if !strings.HasPrefix(got.Error(), want) {
			t.Errorf("got %q, want prefix %q", got, want)
		}
	}
}

// Targets that share a folder reuse the first preview, which must still name
// the broken link for each of them, as the sync does.
func TestSyncSkillTarget_SharedCopyPreviewRepeatsBrokenLink(t *testing.T) {
	source, skills := skillRunSource(t)
	symlink(t, filepath.Join(source, "missing.md"), filepath.Join(source, "alpha", "notes.md"))
	target := config.TargetConfig{Path: t.TempDir()}
	targets := config.WithSharedSkillsTargets(map[string]config.TargetConfig{"codex": target, "universal": target}, "copy")
	previews := CopyPreviews{}
	for _, name := range []string{"codex", "universal"} {
		st := SkillTarget{Name: name, Mode: "copy", Target: targets[name]}
		preview := SyncSkillTarget(st, skills, SkillRunOptions{Source: source, DryRun: true, CopyPreviews: previews})
		actual := SyncSkillTarget(st, skills, SkillRunOptions{Source: source})
		if len(actual.Warnings) != 1 || !slices.Equal(preview.Warnings, actual.Warnings) {
			t.Fatalf("%s: preview warnings = %q, sync warnings = %q", name, preview.Warnings, actual.Warnings)
		}
	}
}

func TestSyncSkillTarget_PreviewLeavingSymlinkIgnoresArtifacts(t *testing.T) {
	source, skills := skillRunSource(t)
	symlink(t, filepath.Join(source, "alpha"), filepath.Join(source, "alpha", "__pycache__", "loop"))
	path := filepath.Join(t.TempDir(), "skills")
	symlink(t, source, path)
	st := SkillTarget{Name: "claude", Mode: "copy", Target: config.TargetConfig{Path: path}}

	preview := SyncSkillTarget(st, skills, SkillRunOptions{Source: source, DryRun: true, IgnorePatterns: EffectiveFileIgnorePatterns(nil)})
	if preview.Err != nil || !slices.Equal(preview.Linked, []string{"alpha"}) {
		t.Fatalf("preview = %+v, want alpha copied", preview)
	}
}

func TestSyncSkillTarget_PreviewExternalLinkKeepsLocal(t *testing.T) {
	source, skills := skillRunSource(t)
	external := t.TempDir()
	createTempSkill(t, external, "alpha", "local")
	path := filepath.Join(t.TempDir(), "skills")
	symlink(t, external, path)
	for _, mode := range []string{"copy", "merge"} {
		target := SkillTarget{Name: "claude", Mode: mode, Target: config.TargetConfig{Path: path}}
		r := SyncSkillTarget(target, skills, SkillRunOptions{Source: source, DryRun: true})
		if r.Err != nil || !slices.Equal(r.KeptLocal, []string{"alpha"}) {
			t.Fatalf("%s: unexpected preview: %+v", mode, r)
		}
	}
}

func TestSyncSkillTarget_VisibleAfterRename(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "skillshare", "config.yaml"), "")
	source := filepath.Join(root, "skillshare", "skills")
	mustMkdir(t, source)
	link := filepath.Join(root, "target")
	old := filepath.Join(root, ".skillshare", "skills")
	symlink(t, old, link)
	target := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: link}}
	st := SkillTarget{Name: "claude", Target: target, Mode: "symlink"}
	r := SyncSkillTarget(st, nil, SkillRunOptions{Source: source})
	if r.Err != nil || r.SymlinkStatus != StatusBroken || CheckStatus(link, source) != StatusLinked {
		t.Fatalf("expected repaired link, got %+v", r)
	}
}

func TestVisibleAfterRenameKeepsLiveLinks(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "skillshare", "config.yaml"), "")
	for _, name := range []string{"skills", "extras/rules"} {
		source := filepath.Join(root, "skillshare", name)
		old := filepath.Join(root, ".skillshare", name)
		mustMkdir(t, source)
		mustMkdir(t, old)
		link := filepath.Join(root, filepath.Base(name))
		symlink(t, old, link)
		if name == "skills" {
			if got := CheckStatus(link, source); got != StatusConflict {
				t.Errorf("live skills link: %v", got)
			}
		} else if r, err := syncExtraSymlinkMode(source, link, false, false, root); err != nil || r.Skipped != 1 || !LinksTo(link, old) {
			t.Errorf("live extra link: %+v, %v", r, err)
		}
	}
}

func TestCopyKeepsLocalExecutableChange(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix executable bit")
	}
	for _, legacy := range []bool{false, true} {
		src, dst := t.TempDir(), t.TempDir()
		writeAnalyzeSkill(t, src, "alpha", "body")
		script := filepath.Join(src, "alpha", "run.sh")
		if err := os.WriteFile(script, []byte("#!/bin/sh\n"), 0755); err != nil {
			t.Fatal(err)
		}
		cfg := skillTarget(dst, "copy")
		if _, err := SyncTargetCopy("claude", cfg, src, false, false); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(dst, "alpha", "run.sh")
		if err := os.Chmod(target, 0644); err != nil {
			t.Fatal(err)
		}
		if legacy {
			m, err := ReadManifest(dst)
			if err != nil {
				t.Fatal(err)
			}
			if err := WriteManifest(dst, &Manifest{Managed: m.Managed, Mtimes: map[string]int64{"alpha": 1}}); err != nil {
				t.Fatal(err)
			}
		} else {
			stamp := time.Unix(1700000000, 0)
			if err := os.Chtimes(script, stamp, stamp); err != nil {
				t.Fatal(err)
			}
		}
		for _, dry := range []bool{true, false} {
			r, err := SyncTargetCopy("claude", cfg, src, dry, false)
			if err != nil || len(r.Updated) != 0 {
				t.Errorf("legacy=%v dry=%v: %+v %v", legacy, dry, r, err)
			}
		}
		if info, err := os.Stat(target); err != nil || isExecutable(info) {
			t.Errorf("legacy=%v: local mode lost", legacy)
		}
	}
}

func TestCopyModeConflictRemainsPending(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix executable bit")
	}
	src, dst := t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, src, "alpha", "body")
	for _, n := range []string{"one", "two"} {
		if err := os.WriteFile(filepath.Join(src, "alpha", n), []byte("#!/bin/sh\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	cfg := skillTarget(dst, "copy")
	run := func() *CopyResult {
		r, err := SyncTargetCopy("claude", cfg, src, false, false)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	run()
	local := filepath.Join(dst, "alpha", "one")
	if err := os.Chmod(local, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(src, "alpha", "two"), 0644); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if r := run(); len(r.KeptLocal) != 1 {
			t.Errorf("expected local permission warning: %+v", r)
		}
	}
	if err := os.Chmod(local, 0755); err != nil {
		t.Fatal(err)
	}
	if r := run(); len(r.Updated) != 1 {
		t.Fatalf("source chmod was forgotten: %+v", r)
	}
	if info, err := os.Stat(filepath.Join(dst, "alpha", "two")); err != nil || isExecutable(info) {
		t.Fatal("source chmod not applied")
	}
	if err := os.Chmod(local, 0644); err != nil {
		t.Fatal(err)
	}
	writeAnalyzeSkill(t, src, "alpha", "changed")
	if r := run(); len(r.KeptLocal) != 1 {
		t.Errorf("content update overwrote local chmod: %+v", r)
	}
}
func TestCopyBrokenLinkKeepsName(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	repo := filepath.Join(src, "_library")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	writeAnalyzeSkill(t, repo, "notes", "body")
	cfg := skillTarget(dst, "copy")
	cfg.Skills.TargetNaming = "standard"
	if _, err := SyncTargetCopy("claude", cfg, src, false, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing", filepath.Join(repo, "notes", "link")); err != nil {
		t.Skip(err)
	}
	cfg.Skills.TargetNaming = "prefixed"
	r, err := SyncTargetCopy("claude", cfg, src, false, false)
	if err != nil || len(r.Warnings) != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := os.Stat(filepath.Join(dst, "notes", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}

func TestSyncSkillTarget_SerializesCopyWriters(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	source, skills := skillRunSource(t)
	target := SkillTarget{Name: "claude", Mode: "copy", Target: config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: t.TempDir()}}}
	started, release := make(chan struct{}), make(chan struct{})
	first, second := make(chan SkillTargetResult, 1), make(chan SkillTargetResult, 1)
	go func() {
		first <- SyncSkillTarget(target, skills, SkillRunOptions{Source: source, OnProgress: func(int, int, string) {
			close(started)
			<-release
		}})
	}()
	select {
	case <-started:
	case r := <-first:
		t.Fatalf("first copy never started: %+v", r)
	}
	go func() { second <- SyncSkillTarget(target, skills, SkillRunOptions{Source: source}) }()
	select {
	case r := <-second:
		close(release)
		<-first
		t.Fatalf("second writer did not wait: %+v", r)
	case <-time.After(250 * time.Millisecond):
		close(release)
	}
	a, b := <-first, <-second
	if a.Err != nil || b.Err != nil || len(b.KeptLocal) != 0 {
		t.Fatalf("first: %+v, second: %+v", a, b)
	}
}

func TestSyncSkillTarget_CopiesWithoutALock(t *testing.T) {
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, state := range map[string]string{"relative": "state", "cannot be created": blocked} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_STATE_HOME", state)
			source, skills := skillRunSource(t)
			target := SkillTarget{Name: "claude", Mode: "copy", Target: config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: t.TempDir()}}}
			res := SyncSkillTarget(target, skills, SkillRunOptions{Source: source})
			if res.Err != nil || len(res.Linked) != len(skills) || len(res.Warnings) != 1 {
				t.Fatalf("want every skill copied with one warning, got %+v", res)
			}
		})
	}
}
