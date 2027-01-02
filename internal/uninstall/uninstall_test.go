package uninstall

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/clisource"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcelink"
	"skillshare/internal/trash"
)

type fixture struct {
	source string
	opts   Options
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	source := filepath.Join(t.TempDir(), "skills")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	return &fixture{source: source, opts: Options{
		SourceDir:    source,
		TrashDir:     filepath.Join(t.TempDir(), "trash"),
		Store:        install.NewMetadataStore(),
		GitignoreDir: source,
	}}
}

func (f *fixture) skill(t *testing.T, rel string) Item {
	t.Helper()
	dir := filepath.Join(f.source, filepath.FromSlash(rel))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# "+rel), 0o644); err != nil {
		t.Fatal(err)
	}
	return Item{Name: rel, Path: dir, TrashName: rel}
}

// repo creates a committed tracked repo holding one skill.
func (f *fixture) repo(t *testing.T, name string) Item {
	t.Helper()
	item := f.skill(t, name)
	runGit(t, item.Path, "init", "-q")
	runGit(t, item.Path, "add", ".")
	runGit(t, item.Path, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-qm", "seed")
	item.Repo, item.Gitignore = true, name
	return item
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestRun_RemovesSkillAndWhatInstallRecorded(t *testing.T) {
	f := newFixture(t)
	gone := f.skill(t, "frontend/foo")
	gone.Gitignore = "frontend/foo"
	f.skill(t, "foo")
	f.opts.Store.Set("frontend/foo", &install.MetadataEntry{Group: "frontend", Source: "github.com/acme/foo"})
	f.opts.Store.Set("foo", &install.MetadataEntry{Source: "github.com/acme/other"})
	f.opts.Store.SetTargetOverride("frontend/foo", []string{"claude"})
	if err := install.UpdateGitIgnoreBatch(f.source, []string{"frontend/foo", "foo"}); err != nil {
		t.Fatal(err)
	}

	out := Run([]Item{gone}, f.opts)

	if len(out.Results) != 1 || out.Results[0].Err != nil || out.GitignoreErr != nil || out.SaveErr != nil {
		t.Fatalf("unexpected outcome: %+v", out)
	}
	if exists(gone.Path) {
		t.Error("skill should have left the source")
	}
	if items := trash.List(f.opts.TrashDir); len(items) != 1 || items[0].Name != "frontend/foo" {
		t.Errorf("expected one trash entry named frontend/foo, got %+v", items)
	}
	saved, err := install.LoadMetadata(f.source)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Has("frontend/foo") || !saved.Has("foo") {
		t.Errorf("saved metadata should hold only foo, got %v", saved.List())
	}
	if len(saved.TargetOverrides) != 0 {
		t.Errorf("target override should be gone, got %v", saved.TargetOverrides)
	}
	ignore, _ := os.ReadFile(filepath.Join(f.source, ".gitignore"))
	if strings.Contains(string(ignore), "frontend/foo/") || !strings.Contains(string(ignore), "foo/") {
		t.Errorf(".gitignore should drop only frontend/foo:\n%s", ignore)
	}
}

func TestRun_DirtyRepoNeedsForce(t *testing.T) {
	f := newFixture(t)
	repo := f.repo(t, "_team")
	clean := f.skill(t, "plain")
	f.opts.Store.Set("_team", &install.MetadataEntry{Tracked: true})
	if err := os.WriteFile(filepath.Join(repo.Path, "wip.txt"), []byte("wip"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := Run([]Item{repo, clean}, f.opts)

	if !errors.Is(out.Results[0].Err, ErrDirty) {
		t.Fatalf("dirty repo should be refused with ErrDirty, got %v", out.Results[0].Err)
	}
	if out.Results[1].Err != nil {
		t.Fatalf("the clean skill next to it should still go: %v", out.Results[1].Err)
	}
	if !exists(repo.Path) || !f.opts.Store.Has("_team") {
		t.Fatal("refused repo must keep its directory and metadata")
	}

	f.opts.Force = true
	if out := Run([]Item{repo}, f.opts); out.Results[0].Err != nil {
		t.Fatalf("forced uninstall failed: %v", out.Results[0].Err)
	}
	if exists(repo.Path) || f.opts.Store.Has("_team") {
		t.Error("forced uninstall should remove the repo and its metadata")
	}
}

// Issue 1475: a folder took a dirty tracked repo inside it to the trash.
func TestRun_FolderWithDirtyRepoNeedsForce(t *testing.T) {
	f := newFixture(t)
	repo := f.repo(t, "tools/_papers")
	f.skill(t, "tools/other")
	folder := Item{Name: "tools", Path: filepath.Join(f.source, "tools"), TrashName: "tools"}
	if errs := Preflight([]Item{folder}, f.opts); errs[0] != nil {
		t.Fatalf("a folder with a clean repo should pass, got %v", errs[0])
	}
	if err := os.WriteFile(filepath.Join(repo.Path, "wip.txt"), []byte("wip"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, err := range []error{Preflight([]Item{folder}, f.opts)[0], Run([]Item{folder}, f.opts).Results[0].Err} {
		var nested *NestedRepoError
		if !errors.Is(err, ErrDirty) || !errors.As(err, &nested) || nested.Repo != "tools/_papers" {
			t.Fatalf("err = %v, want ErrDirty naming tools/_papers", err)
		}
	}
	if !exists(repo.Path) {
		t.Fatal("refused folder must stay")
	}

	f.opts.Force = true
	if out := Run([]Item{folder}, f.opts); out.Results[0].Err != nil || exists(folder.Path) {
		t.Errorf("forced uninstall = %v", out.Results[0].Err)
	}
}

// A repo below a directory that cannot be read may be dirty, so not finding it
// must not pass for a clean folder.
func TestRun_FolderWithUnreadableDirNeedsForce(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissions do not stop this user")
	}
	f := newFixture(t)
	repo := f.repo(t, "tools/locked/_papers")
	locked := filepath.Dir(repo.Path)
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	folder := Item{Name: "tools", Path: filepath.Join(f.source, "tools"), TrashName: "tools"}

	for _, err := range []error{Preflight([]Item{folder}, f.opts)[0], Run([]Item{folder}, f.opts).Results[0].Err} {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) {
			t.Fatalf("err = %v, want *StatusError", err)
		}
	}
	if !exists(folder.Path) {
		t.Fatal("refused folder must stay")
	}

	f.opts.Force = true
	out := Run([]Item{folder}, f.opts)
	moved, _ := filepath.Glob(filepath.Join(f.opts.TrashDir, "tools_*", "locked"))
	for _, dir := range moved {
		_ = os.Chmod(dir, 0o755) // or the temp dir cannot be removed
	}
	if out.Results[0].Err != nil || exists(folder.Path) {
		t.Errorf("forced uninstall = %v", out.Results[0].Err)
	}
}

func TestRun_UnreadableGitStatusNeedsForce(t *testing.T) {
	f := newFixture(t)
	repo := f.repo(t, "_team")
	if err := os.WriteFile(filepath.Join(repo.Path, ".git", "index"), []byte("corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := Run([]Item{repo}, f.opts)

	var statusErr *StatusError
	if !errors.As(out.Results[0].Err, &statusErr) || !exists(repo.Path) {
		t.Fatalf("expected a StatusError and the repo in place, got %v", out.Results[0].Err)
	}
}

func TestRun_MissingItemIsATrashErrorAndPrunesNothing(t *testing.T) {
	f := newFixture(t)
	f.opts.Store.Set("ghost", &install.MetadataEntry{})

	out := Run([]Item{{Name: "ghost", Path: filepath.Join(f.source, "ghost"), TrashName: "ghost"}}, f.opts)

	var trashErr *TrashError
	if !errors.As(out.Results[0].Err, &trashErr) {
		t.Fatalf("expected a TrashError, got %v", out.Results[0].Err)
	}
	if !f.opts.Store.Has("ghost") {
		t.Error("a failed item must keep its metadata")
	}
}

// A followed source link whose folder is itself a skill is the user's
// checkout: uninstall refuses it whether or not it is a git repo, and before
// looking at its git state.
func TestRun_RefusesLinkedSkillRoot(t *testing.T) {
	f := newFixture(t)
	checkout := t.TempDir()
	if err := os.WriteFile(filepath.Join(checkout, "SKILL.md"), []byte("# root"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, checkout, "init", "-q") // untracked SKILL.md: also dirty
	link := filepath.Join(f.source, "_dev")
	if err := os.Symlink(checkout, link); err != nil {
		t.Fatal(err)
	}
	f.opts.Follow = config.SkillsWalk(true, f.source, nil).Follow
	item := Item{Name: "_dev", Path: link, TrashName: "_dev", Repo: true}

	for _, err := range []error{Preflight([]Item{item}, f.opts)[0], Run([]Item{item}, f.opts).Results[0].Err} {
		if !errors.Is(err, sourcefs.ErrLinkedSkillRoot) {
			t.Fatalf("expected ErrLinkedSkillRoot, got %v", err)
		}
	}
	if !exists(link) {
		t.Error("the link must stay")
	}
}

func TestRun_RefusesItemsInsideTrackedRepoEvenWhenForced(t *testing.T) {
	f := newFixture(t)
	f.repo(t, "_team")
	skill := f.skill(t, "_team/foo")
	sub := f.skill(t, "_team/vendor/_lib")
	runGit(t, sub.Path, "init", "-q") // e.g. a submodule checkout
	sub.Repo = true
	f.opts.Force = true
	items := []Item{skill, sub}

	preflight, run := Preflight(items, f.opts), Run(items, f.opts).Results
	for i := range items {
		if !errors.Is(preflight[i], ErrInsideRepo) || !errors.Is(run[i].Err, ErrInsideRepo) {
			t.Fatalf("%s: expected ErrInsideRepo, got preflight %v, run %v", items[i].Name, preflight[i], run[i].Err)
		}
		if !exists(items[i].Path) {
			t.Errorf("%s must stay in the repo", items[i].Name)
		}
	}
}

func TestPreflight_ReportsDirtyRepoEvenWhenForced(t *testing.T) {
	f := newFixture(t)
	dirty := f.repo(t, "_dirty")
	clean := f.repo(t, "_clean")
	plain := f.skill(t, "plain")
	if err := os.WriteFile(filepath.Join(dirty.Path, "wip.txt"), []byte("wip"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.opts.Force = true

	errs := Preflight([]Item{dirty, clean, plain}, f.opts)

	if !errors.Is(errs[0], ErrDirty) || errs[1] != nil || errs[2] != nil {
		t.Fatalf("expected [ErrDirty nil nil], got %v", errs)
	}
	if !exists(dirty.Path) || !exists(clean.Path) || !exists(plain.Path) {
		t.Error("Preflight must not move anything")
	}
}

func TestAgents_MovesFilesAndPrunesMetadata(t *testing.T) {
	source := t.TempDir()
	trashDir := filepath.Join(t.TempDir(), "trash")
	file := filepath.Join(source, "team", "reviewer.md")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("# reviewer"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("team/reviewer", &install.MetadataEntry{Kind: install.MetadataKindAgent})
	store.Set("ghost", &install.MetadataEntry{Kind: install.MetadataKindAgent})

	errs, saveErr := Agents([]Agent{
		{Name: "team/reviewer", File: file},
		{Name: "ghost", File: filepath.Join(source, "ghost.md")},
	}, source, trashDir, store, false)

	if errs[0] != nil || errs[1] == nil || saveErr != nil {
		t.Fatalf("expected [nil, error] and a clean save, got %v, %v", errs, saveErr)
	}
	if exists(file) {
		t.Error("agent file should have left the source")
	}
	if exists(filepath.Dir(file)) {
		t.Error("the folder it leaves empty should go too, or sync keeps the agent's links")
	}
	saved, err := install.LoadMetadata(source)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Has("team/reviewer") || !saved.Has("ghost") {
		t.Errorf("saved metadata should keep only the agent that failed, got %v", saved.List())
	}
}

func TestRestore_PutsBackWhatUninstallRemoved(t *testing.T) {
	f := newFixture(t)
	repo := f.skill(t, "_team")
	f.opts.Store.Set("_team", &install.MetadataEntry{Source: "github.com/acme/team", Tracked: true})
	f.opts.Store.SetTargetOverride("_team/foo", []string{"claude"})
	if out := Run([]Item{repo}, f.opts); out.Results[0].Err != nil || out.SaveErr != nil {
		t.Fatalf("unexpected outcome: %+v", out)
	}

	entry := trash.FindByName(f.opts.TrashDir, "_team")
	if err := Restore(entry, f.source, nil, nil); err != nil {
		t.Fatal(err)
	}

	saved, err := install.LoadMetadata(f.source)
	if err != nil {
		t.Fatal(err)
	}
	if e := saved.Get("_team"); e == nil || e.Source != "github.com/acme/team" || !e.Tracked {
		t.Errorf("restored repo should keep its source, got %+v", e)
	}
	if got := saved.TargetOverrides["_team/foo"]; len(got) != 1 {
		t.Errorf("target override should be back, got %v", saved.TargetOverrides)
	}
	if exists(trash.MetadataFile(entry.Path)) {
		t.Error("saved metadata should leave the trash with the entry")
	}
}

// The baseline tells check which skills are new upstream. It goes with the last
// skill of its repository and comes back with it, unless a later install from
// the repository recorded a fresher one.
func TestRestore_PutsBackTheBaselineOfItsSource(t *testing.T) {
	const url = "https://github.com/acme/skills.git"
	for _, tc := range []struct {
		name string
		live []string // recorded again before the restore
		want []string
	}{{"gone", nil, []string{"k1", "k2"}}, {"recorded again since", []string{"k1", "k2", "k3"}, []string{"k1", "k2", "k3"}}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			item := f.skill(t, "k1")
			f.opts.Store.Set("k1", &install.MetadataEntry{Source: "github.com/acme/skills/k1", RepoURL: url, Subdir: "k1", Branch: "dev"})
			f.opts.Store.SetBaseline(url, "dev", []string{"k1", "k2"})
			f.opts.Store.Set("other", &install.MetadataEntry{Source: "github.com/acme/other/x", RepoURL: "https://github.com/acme/other.git", Subdir: "x"})
			f.opts.Store.SetBaseline("https://github.com/acme/other.git", "", []string{"x"})
			if out := Run([]Item{item}, f.opts); out.Results[0].Err != nil || out.SaveErr != nil {
				t.Fatalf("unexpected outcome: %+v", out)
			}
			saved := readTrashedMetadata(trash.FindByName(f.opts.TrashDir, "k1"))
			if len(saved.Baselines) != 1 {
				t.Errorf("trash holds %d baselines, want only that of k1", len(saved.Baselines))
			}
			if tc.live != nil {
				if _, err := install.RecordUpstream(f.source, url, "dev", tc.live); err != nil {
					t.Fatal(err)
				}
			}

			if err := Restore(trash.FindByName(f.opts.TrashDir, "k1"), f.source, nil, nil); err != nil {
				t.Fatal(err)
			}
			store, err := install.LoadMetadata(f.source)
			if err != nil {
				t.Fatal(err)
			}
			b := store.Baseline(url, "dev")
			if b == nil || !slices.Equal(b.Skills, tc.want) {
				t.Errorf("baseline after restore = %+v, want %v", b, tc.want)
			}
			if len(store.Baselines) != 2 {
				t.Errorf("store holds %d baselines, want one per source", len(store.Baselines))
			}
		})
	}
}

// A skill written by hand has no entry, so its accepted findings are all there
// is to remove; otherwise they would apply to the next skill of that name.
func TestRun_AcceptedFindingsLeaveWithASkillWithoutEntry(t *testing.T) {
	f := newFixture(t)
	mine := f.skill(t, "group/mine")
	f.skill(t, "group/mine2")
	f.opts.Store.AcceptFindings("group/mine", []string{"k"})
	f.opts.Store.AcceptFindings("group/mine/nested", []string{"n"})
	f.opts.Store.AcceptFindings("group/mine2", []string{"keep"})
	if out := Run([]Item{mine}, f.opts); out.Results[0].Err != nil || out.SaveErr != nil {
		t.Fatalf("unexpected outcome: %+v", out)
	}
	saved, err := install.LoadMetadata(f.source)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.AuditAccepted) != 1 || len(saved.AuditAccepted["group/mine2"]) != 1 {
		t.Errorf("accepted after uninstall: %v, want only group/mine2", saved.AuditAccepted)
	}

	if err := Restore(trash.FindByName(f.opts.TrashDir, "group/mine"), f.source, nil, nil); err != nil {
		t.Fatal(err)
	}
	if saved, _ = install.LoadMetadata(f.source); len(saved.AuditAccepted) != 3 {
		t.Errorf("accepted after restore: %v, want all three", saved.AuditAccepted)
	}
}

func TestRestore_RekeysToTheTrashName(t *testing.T) {
	f := newFixture(t)
	item := f.skill(t, "frontend/foo")
	item.TrashName = "foo"
	f.opts.Store.Set("frontend/foo", &install.MetadataEntry{Group: "frontend", Source: "github.com/acme/foo"})
	if out := Run([]Item{item}, f.opts); out.Results[0].Err != nil {
		t.Fatal(out.Results[0].Err)
	}

	if err := Restore(trash.FindByName(f.opts.TrashDir, "foo"), f.source, nil, f.opts.Store); err != nil {
		t.Fatal(err)
	}

	if e := f.opts.Store.Get("foo"); e == nil || e.Source != "github.com/acme/foo" || e.Group != "" {
		t.Errorf("entry should follow the skill to foo, got %+v", e)
	}
}

func TestRestoreAgent_PutsBackItsMetadata(t *testing.T) {
	source := t.TempDir()
	trashDir := filepath.Join(t.TempDir(), "trash")
	file := filepath.Join(source, "team", "reviewer.md")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("# reviewer"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("team/reviewer", &install.MetadataEntry{Kind: install.MetadataKindAgent, Source: "github.com/acme/agents"})
	store.AcceptFindings("team/reviewer.md", []string{"k"})
	if errs, _ := Agents([]Agent{{Name: "team/reviewer", File: file}}, source, trashDir, store, false); errs[0] != nil {
		t.Fatal(errs[0])
	}
	if len(store.AuditAccepted) != 0 {
		t.Errorf("accepted findings left behind: %v", store.AuditAccepted)
	}

	if err := RestoreAgent(trash.FindByName(trashDir, "team/reviewer"), source, nil); err != nil {
		t.Fatal(err)
	}

	saved, err := install.LoadMetadata(source)
	if err != nil {
		t.Fatal(err)
	}
	if e := saved.Get("team/reviewer"); e == nil || e.Source != "github.com/acme/agents" {
		t.Errorf("restored agent should keep its source, got %+v", e)
	}
	if len(saved.AuditAccepted["team/reviewer.md"]) != 1 {
		t.Errorf("restored agent should keep its accepted findings, got %v", saved.AuditAccepted)
	}
}

func TestRun_RekeyLeavesTheLiveLegacyEntryPrunable(t *testing.T) {
	f := newFixture(t)
	item := f.skill(t, "frontend/foo")
	item.TrashName = "foo"
	f.opts.Store.Set("foo", &install.MetadataEntry{Group: "frontend", Source: "github.com/acme/foo"})

	if out := Run([]Item{item}, f.opts); out.Results[0].Err != nil {
		t.Fatal(out.Results[0].Err)
	}

	if f.opts.Store.Has("foo") {
		t.Errorf("legacy entry should be pruned, got %+v", f.opts.Store.Get("foo"))
	}
}

func TestRestore_PutsBackLegacyRepoGroupEntries(t *testing.T) {
	f := newFixture(t)
	repo := f.skill(t, "_team")
	f.opts.Store.Set("foo", &install.MetadataEntry{Group: "team", Tracked: true, Source: "github.com/acme/team"})
	if out := Run([]Item{repo}, f.opts); out.Results[0].Err != nil || f.opts.Store.Has("foo") {
		t.Fatalf("uninstall should prune the legacy entry: %+v", out)
	}

	if err := Restore(trash.FindByName(f.opts.TrashDir, "_team"), f.source, nil, f.opts.Store); err != nil {
		t.Fatal(err)
	}

	if e := f.opts.Store.Get("foo"); e == nil || e.Source != "github.com/acme/team" {
		t.Errorf("legacy repo entry should be back, got %+v", e)
	}
}

func TestRestore_EntryWithoutSavedMetadataStaysLocal(t *testing.T) {
	f := newFixture(t)
	item := f.skill(t, "foo")
	if out := Run([]Item{item}, f.opts); out.Results[0].Err != nil {
		t.Fatal(out.Results[0].Err)
	}

	if err := Restore(trash.FindByName(f.opts.TrashDir, "foo"), f.source, nil, f.opts.Store); err != nil {
		t.Fatal(err)
	}

	if !exists(item.Path) || f.opts.Store.Has("foo") {
		t.Error("an item with nothing recorded should come back as local")
	}
}

func TestForgetUnlinkedName_FailureAndUndo(t *testing.T) {
	for _, fault := range []string{"none", "sidecar", "save", "empty"} {
		t.Run(fault, func(t *testing.T) {
			f := newFixture(t)
			target := t.TempDir()
			if _, err := sourcelink.Create(f.source, nil, target, "_team"); err != nil {
				t.Fatal(err)
			}
			if fault != "empty" {
				f.opts.Store.Set("_team", &install.MetadataEntry{Source: "normalized"})
				f.opts.Store.AuditAccepted = map[string][]string{"_team/child": {"accepted"}}
				f.opts.Store.SetTargetOverride("_team/child", nil)
			}
			if err := f.opts.Store.Save(f.source); err != nil {
				t.Fatal(err)
			}
			before, _ := os.ReadFile(install.MetadataPath(f.source))
			_, trashPath, err := sourcelink.Remove(f.source, f.opts.TrashDir, "_team")
			if err != nil {
				t.Fatal(err)
			}
			blocked := trash.MetadataFile(trashPath)
			if fault == "save" {
				blocked = install.MetadataPath(f.source)
				if err := os.Rename(blocked, blocked+".kept"); err != nil {
					t.Fatal(err)
				}
			}
			if fault == "sidecar" || fault == "save" {
				if err := os.Mkdir(blocked, 0755); err != nil {
					t.Fatal(err)
				}
			}
			err = ForgetUnlinkedName(f.source, trashPath, "_team", f.opts.Store)
			if (err != nil) != (fault == "sidecar" || fault == "save") {
				t.Fatalf("fault %s: %v", fault, err)
			}
			if fault == "sidecar" {
				after, readErr := os.ReadFile(install.MetadataPath(f.source))
				if readErr != nil || string(before) != string(after) || !f.opts.Store.Has("_team") || !strings.Contains(err.Error(), "moved to trash but failed to save its metadata") {
					t.Fatalf("sidecar failure pruned metadata: %v", err)
				}
				return
			}
			if fault == "save" {
				if !exists(trash.MetadataFile(trashPath)) {
					t.Fatal("save failure lost undo snapshot")
				}
				if err := os.Remove(blocked); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(blocked+".kept", blocked); err != nil {
					t.Fatal(err)
				}
			}
			if fault == "none" {
				persisted, loadErr := install.LoadMetadata(f.source)
				if loadErr != nil || !persisted.IsEmpty() || !f.opts.Store.IsEmpty() {
					t.Fatalf("successful unlink did not prune memory and disk before undo: %+v %+v %v", f.opts.Store, persisted, loadErr)
				}
			}
			if fault == "empty" && exists(trash.MetadataFile(trashPath)) {
				t.Fatal("empty unlink wrote a sidecar")
			}
			if err := Restore(trash.FindByName(f.opts.TrashDir, "_team"), f.source, nil, nil); err != nil {
				t.Fatal(err)
			}
			after, _ := os.ReadFile(install.MetadataPath(f.source))
			var want, got install.MetadataStore
			if json.Unmarshal(before, &want) != nil || json.Unmarshal(after, &got) != nil || !reflect.DeepEqual(want, got) {
				t.Fatalf("undo did not recover exact metadata: %s", after)
			}
		})
	}
}

func TestRestore_LegacyKeyKeepsALiveRecordOfAnotherPath(t *testing.T) {
	f := newFixture(t)
	item := f.skill(t, "frontend/foo")
	f.opts.Store.Set("foo", &install.MetadataEntry{Group: "frontend", Source: "github.com/acme/old"})
	if out := Run([]Item{item}, f.opts); out.Results[0].Err != nil {
		t.Fatal(out.Results[0].Err)
	}
	f.skill(t, "foo")
	f.opts.Store.Set("foo", &install.MetadataEntry{Source: "github.com/acme/root"})

	if err := Restore(trash.FindByName(f.opts.TrashDir, "frontend/foo"), f.source, nil, f.opts.Store); err != nil {
		t.Fatal(err)
	}

	if e := f.opts.Store.GetExact("foo"); e == nil || e.Source != "github.com/acme/root" {
		t.Errorf("root foo should keep its own record, got %+v", e)
	}
	if e := f.opts.Store.GetExact("frontend/foo"); e == nil || e.Source != "github.com/acme/old" {
		t.Errorf("frontend/foo should get its record back, got %+v", e)
	}
}

func TestRun_MetadataOnlyLeavesOccupant(t *testing.T) {
	for _, scenario := range []string{"absent", "folder", "link", "dangling link"} {
		t.Run(scenario, func(t *testing.T) {
			f := newFixture(t)
			f.opts.Store.Set("_team", &install.MetadataEntry{Source: "file:///nonexistent/team.git", Tracked: true})
			f.opts.Store.Set("_other", &install.MetadataEntry{Source: "keep", Tracked: true})
			f.opts.Store.AuditAccepted = map[string][]string{"_team": {"root"}, "_team/child": {"child"}, "_other": {"keep"}}
			item := Item{Name: "_team", Path: filepath.Join(f.source, "_team"), MetadataOnly: true, Repo: true, Gitignore: "_team"}
			target := t.TempDir()
			switch scenario {
			case "folder":
				item.Path = f.skill(t, "_team").Path
				f.skill(t, "_team/child")
			case "link", "dangling link":
				if scenario == "link" {
					if err := os.WriteFile(filepath.Join(target, "kept"), []byte("untouched"), 0644); err != nil {
						t.Fatal(err)
					}
				} else {
					target = filepath.Join(target, "missing")
				}
				if err := os.Symlink(target, item.Path); err != nil {
					t.Fatal(err)
				}
			}
			before, _ := os.Lstat(item.Path)
			beforeLink, _ := os.Readlink(item.Path)
			if err := f.opts.Store.Save(f.source); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(f.source, ".gitignore"), []byte("_team/\n"), 0644); err != nil {
				t.Fatal(err)
			}
			hostile := item
			hostile.Path = filepath.Join(t.TempDir(), "outside")
			if errs := Preflight([]Item{item, hostile}, f.opts); errs[0] != nil || errs[1] != nil {
				t.Fatalf("preflight touched paths: %v", errs)
			}
			out := Run([]Item{item}, f.opts)
			if out.Results[0].Err != nil || out.SaveErr != nil {
				t.Fatalf("removal = %+v", out)
			}
			saved, err := install.LoadMetadata(f.source)
			if err != nil || saved.Has("_team") || !saved.Has("_other") || len(saved.AuditAccepted) != 1 {
				t.Fatalf("wrong persisted cleanup: %+v,%v", saved, err)
			}
			after, _ := os.Lstat(item.Path)
			afterLink, _ := os.Readlink(item.Path)
			if (before == nil) != (after == nil) || before != nil && before.Mode() != after.Mode() || beforeLink != afterLink {
				t.Fatal("occupant changed")
			}
			if scenario == "folder" {
				for _, rel := range []string{"SKILL.md", "child/SKILL.md"} {
					data, err := os.ReadFile(filepath.Join(item.Path, rel))
					want := "# _team"
					if rel == "child/SKILL.md" {
						want += "/child"
					}
					if err != nil || string(data) != want {
						t.Fatalf("occupant bytes changed: %s,%v", data, err)
					}
				}
			}
			if scenario == "link" {
				if data, err := os.ReadFile(filepath.Join(target, "kept")); err != nil || string(data) != "untouched" {
					t.Fatal("link target changed")
				}
			}
			ignore, err := os.ReadFile(filepath.Join(f.source, ".gitignore"))
			if err != nil || string(ignore) != "_team/\n" || len(trash.List(f.opts.TrashDir)) != 0 {
				t.Fatal("metadata-only removal touched ignore or trash")
			}
		})
	}
}

func TestRun_MetadataOnlyWithoutDeclaration(t *testing.T) {
	f := newFixture(t)
	f.opts.Store.Set("plain", &install.MetadataEntry{Source: "keep"})
	before, _ := json.Marshal(f.opts.Store)
	out := Run([]Item{{Name: "plain", MetadataOnly: true}}, f.opts)
	after, _ := json.Marshal(f.opts.Store)
	if !errors.Is(out.Results[0].Err, ErrNotDeclared) || string(before) != string(after) {
		t.Fatalf("stale removal mutated store: %+v", out)
	}
}

func TestRun_MetadataOnlyRefusesCheckoutRestoredAfterSelection(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, kind := range []string{"clean", "dirty", "checkout link", "still absent", "folder", "plain link"} {
		for _, force := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/force=%t", kind, force), func(t *testing.T) {
				f := newFixture(t)
				f.opts.Store.Set("_team", &install.MetadataEntry{Source: "unreachable", Tracked: true, Group: "org"})
				f.opts.Store.AuditAccepted = map[string][]string{"org/_team": {"root"}, "org/_team/child": {"child"}}
				name, _, err := install.FindTrackedDeclaration(f.source, f.opts.Store, "team")
				if err != nil || name != "org/_team" {
					t.Fatalf("absent selection = %q %v", name, err)
				}
				item := Item{Name: name, Path: filepath.Join(t.TempDir(), "unused"), MetadataOnly: true, Gitignore: name}
				if errs := Preflight([]Item{item}, f.opts); errs[0] != nil {
					t.Fatal(errs)
				}
				if err := f.opts.Store.Save(f.source); err != nil {
					t.Fatal(err)
				}
				before, _ := json.Marshal(f.opts.Store)
				metadata, _ := os.ReadFile(install.MetadataPath(f.source))
				ignore := filepath.Join(f.source, ".gitignore")
				if err := os.WriteFile(ignore, []byte("org/_team/\n"), 0644); err != nil {
					t.Fatal(err)
				}
				checkout := filepath.Join(f.source, filepath.FromSlash(name))
				switch kind {
				case "checkout link", "plain link":
					target := t.TempDir()
					if kind == "checkout link" {
						target = newFixture(t).repo(t, "_external").Path
					}
					if err := os.MkdirAll(filepath.Dir(checkout), 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(target, checkout); err != nil {
						t.Fatal(err)
					}
				case "folder":
					f.skill(t, name)
				case "still absent":
					// The selected path remains absent through execution.
				default:
					f.repo(t, name)
				}
				file := filepath.Join(checkout, "SKILL.md")
				if kind == "dirty" {
					if err := os.WriteFile(file, []byte("local edits"), 0644); err != nil {
						t.Fatal(err)
					}
				}
				content, _ := os.ReadFile(file)
				link, _ := os.Readlink(checkout)
				f.opts.Force = force
				out := Run([]Item{item}, f.opts)
				if kind == "still absent" || kind == "folder" || kind == "plain link" {
					saved, err := install.LoadMetadata(f.source)
					if out.Results[0].Err != nil || out.SaveErr != nil || err != nil || saved.Has("_team") || len(saved.AuditAccepted) != 0 {
						t.Fatalf("non-checkout control refused or not forgotten: %+v %v", out, err)
					}
					return
				}
				after, _ := json.Marshal(f.opts.Store)
				if !errors.Is(out.Results[0].Err, ErrCheckoutRestored) || out.SaveErr != nil || string(before) != string(after) {
					t.Fatalf("restored checkout not refused without metadata mutation: %+v", out)
				}
				for path, want := range map[string]string{install.MetadataPath(f.source): string(metadata), ignore: "org/_team/\n", file: string(content)} {
					if got, err := os.ReadFile(path); err != nil || string(got) != want {
						t.Fatalf("refusal changed %s: %q %v", path, got, err)
					}
				}
				if got, _ := os.Readlink(checkout); got != link || !install.IsTrackedCheckout(checkout) || len(trash.List(f.opts.TrashDir)) != 0 {
					t.Fatal("refusal changed checkout, link or trash")
				}
			})
		}
	}
}

func TestRun_MetadataOnlySaveFailure(t *testing.T) {
	f := newFixture(t)
	for _, name := range []string{"_one", "_two"} {
		f.opts.Store.Set(name, &install.MetadataEntry{Source: "unreachable", Tracked: true})
	}
	// A directory at the metadata filename makes atomic publication fail on all platforms.
	if err := os.Mkdir(install.MetadataPath(f.source), 0755); err != nil {
		t.Fatal(err)
	}
	out := Run([]Item{{Name: "_one", MetadataOnly: true}, {Name: "_two", MetadataOnly: true}, {Name: "_gone", MetadataOnly: true}}, f.opts)
	if out.SaveErr == nil || out.Results[0].Err != out.SaveErr || out.Results[1].Err != out.SaveErr || !errors.Is(out.Results[2].Err, ErrNotDeclared) {
		t.Fatalf("false success after save failure: %+v", out)
	}
}

// A skill a declared unpacked plugin bundle owns stays, even forced; once the
// bundle is no longer declared the skill is an ordinary one.
func TestRun_RefusesBundleSkillWhileItsBundleIsDeclared(t *testing.T) {
	f := newFixture(t)
	owned, kept := f.skill(t, "aws/owned"), f.skill(t, "aws/plain")
	f.opts.Store.Set("aws/owned", &install.MetadataEntry{Source: "x", Bundle: "demo"})
	f.opts.Force = true
	declared := true
	f.opts.BundleDeclared = func(string) bool { return declared }

	group := Item{Name: "aws", Path: filepath.Dir(owned.Path), TrashName: "aws"}
	for _, item := range []Item{owned, group} {
		var bErr *BundleSkillError
		if pre, run := Preflight([]Item{item}, f.opts)[0], Run([]Item{item}, f.opts).Results[0].Err; !errors.As(pre, &bErr) || !errors.As(run, &bErr) || bErr.Bundle != "demo" {
			t.Fatalf("%s: got preflight %v, run %v; want BundleSkillError for demo", item.Name, pre, run)
		}
	}
	if !exists(owned.Path) || !exists(kept.Path) {
		t.Fatal("a refused item must stay in the source")
	}
	f.opts.Store.Set("aws/missing", &install.MetadataEntry{Source: "x", Bundle: "demo"})
	record := Item{Name: "aws/missing", MetadataOnly: true, SkillRecord: true}
	var bErr *BundleSkillError
	if err := Run([]Item{record}, f.opts).Results[0].Err; !errors.As(err, &bErr) {
		t.Fatalf("record without a folder: got %v, want BundleSkillError", err)
	}
	// Only the named record goes, so a bundle skill below it is no obstacle.
	f.opts.Store.Set("aws", &install.MetadataEntry{Source: "github.com/example/aws"})
	if err := Run([]Item{{Name: "aws", MetadataOnly: true, SkillRecord: true}}, Options{SourceDir: t.TempDir(), Store: f.opts.Store, BundleDeclared: f.opts.BundleDeclared}).Results[0].Err; err != nil {
		t.Fatalf("record above a bundle skill: %v", err)
	}

	declared = false
	if err := Run([]Item{owned}, f.opts).Results[0].Err; err != nil {
		t.Fatalf("bundle no longer declared: %v", err)
	}
}

// The folder may come back between resolving the name and removing the record.
func TestRun_SkillRecordKeptWhenFolderIsBack(t *testing.T) {
	source := t.TempDir()
	if err := os.Mkdir(filepath.Join(source, "plain"), 0755); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("plain", &install.MetadataEntry{Source: "github.com/example/plain"})
	out := Run([]Item{{Name: "plain", MetadataOnly: true, SkillRecord: true}}, Options{SourceDir: source, Store: store})
	if !errors.Is(out.Results[0].Err, ErrSkillRecordChanged) || !store.Has("plain") {
		t.Fatalf("result: %+v, records: %v", out.Results[0], store.List())
	}
}

// An empty folder in the source reads as a drive that is not connected, so
// uninstall leaves none behind.
func TestRun_RemovesFoldersItEmpties(t *testing.T) {
	f := newFixture(t)
	items := []Item{f.skill(t, "grp/deep/one"), f.skill(t, "other/two")}
	f.skill(t, "other/kept")
	for _, res := range Run(items, f.opts).Results {
		if res.Err != nil {
			t.Fatal(res.Err)
		}
	}
	if exists(filepath.Join(f.source, "grp")) {
		t.Error("grp is left behind empty")
	}
	if !exists(filepath.Join(f.source, "other", "kept", "SKILL.md")) || !exists(f.source) {
		t.Error("removed more than the emptied folders")
	}
}

// agentRepo makes a tracked agent repo with one agent in a new agents source.
func agentRepo(t *testing.T, name string) (source, trashDir string, repo Agent) {
	t.Helper()
	source, trashDir = t.TempDir(), filepath.Join(t.TempDir(), "agents")
	dir := filepath.Join(source, filepath.FromSlash(name))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "reviewer.md"), []byte("# reviewer"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-qm", "init")
	if err := install.UpdateGitIgnore(source, name); err != nil {
		t.Fatal(err)
	}
	return source, trashDir, Agent{Name: name, File: dir, Repo: true}
}

func TestAgents_MovesARepoAndRestoresIt(t *testing.T) {
	source, trashDir, repo := agentRepo(t, "team/_org")
	ignore := filepath.Join(source, ".gitignore")
	before, err := os.ReadFile(ignore)
	if err != nil {
		t.Fatal(err)
	}

	errs, saveErr := Agents([]Agent{repo}, source, trashDir, nil, false)
	if errs[0] != nil || saveErr != nil {
		t.Fatalf("uninstall: %v, %v", errs, saveErr)
	}
	if exists(filepath.Join(source, "team")) {
		t.Error("the repo or its empty folder is still there")
	}
	if data, _ := os.ReadFile(ignore); strings.Contains(string(data), "_org") {
		t.Errorf(".gitignore still lists the repo: %s", data)
	}

	entry := trash.FindByName(trashDir, "team/_org")
	if entry == nil {
		t.Fatal("the repo is not in the trash")
	}
	if err := RestoreAgent(entry, source, nil); err != nil {
		t.Fatal(err)
	}
	if !install.IsGitRepo(repo.File) || !exists(filepath.Join(repo.File, "reviewer.md")) {
		t.Error("restore did not bring the checkout back")
	}
	if after, _ := os.ReadFile(ignore); string(after) != string(before) {
		t.Errorf(".gitignore after restore = %q, want %q", after, before)
	}
}

func TestAgents_RefusesToBreakARepo(t *testing.T) {
	source, trashDir, repo := agentRepo(t, "_org")
	file := filepath.Join(repo.File, "reviewer.md")

	errs, _ := Agents([]Agent{{Name: "_org/reviewer", File: file}}, source, trashDir, nil, true)
	if !errors.Is(errs[0], ErrInsideRepo) || !exists(file) {
		t.Errorf("an agent of the repo: error %v, want ErrInsideRepo and the file in place", errs[0])
	}

	if err := os.WriteFile(file, []byte("edited"), 0o644); err != nil {
		t.Fatal(err)
	}
	errs, _ = Agents([]Agent{repo}, source, trashDir, nil, false)
	if !errors.Is(errs[0], ErrDirty) || !exists(file) {
		t.Errorf("a dirty repo: error %v, want ErrDirty and the repo in place", errs[0])
	}
	if errs, _ = Agents([]Agent{repo}, source, trashDir, nil, true); errs[0] != nil || exists(repo.File) {
		t.Errorf("a forced dirty repo: error %v, want it moved", errs[0])
	}
}

// A skill repo in a source folder named "agents" is trashed among the agents.
func TestRestoreAgent_RefusesASkillRepo(t *testing.T) {
	source, trashDir, repo := agentRepo(t, "_org")
	store := install.NewMetadataStore()
	store.Set("agents/_org", &install.MetadataEntry{Source: "https://example.com/org.git", Tracked: true})
	item := Item{Name: "agents/_org", Path: repo.File, TrashName: "agents/_org", Repo: true}
	if out := Run([]Item{item}, Options{SourceDir: source, TrashDir: filepath.Dir(trashDir), Store: store}); out.Results[0].Err != nil {
		t.Fatal(out.Results[0].Err)
	}

	entry := trash.FindByName(trashDir, "_org")
	if entry == nil {
		t.Fatal("the repo is not among the trashed agents")
	}
	if err := RestoreAgent(entry, source, nil); err == nil || !exists(entry.Path) || exists(repo.File) {
		t.Errorf("error %v, want a refusal that keeps the trash entry", err)
	}
}

// Without a record of a skill repo, only its contents tell. An agent repo whose
// agents were deleted upstream looks the same, but its uninstall marked it.
func TestRestoreAgent_RepoWithOnlySkills(t *testing.T) {
	for _, asAgent := range []bool{true, false} {
		t.Run(fmt.Sprintf("uninstalled as agent=%v", asAgent), func(t *testing.T) {
			source, trashDir, repo := agentRepo(t, "_org")
			if err := os.Remove(filepath.Join(repo.File, "reviewer.md")); err != nil {
				t.Fatal(err)
			}
			skill := filepath.Join(repo.File, "review", "SKILL.md")
			if err := os.MkdirAll(filepath.Dir(skill), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(skill, []byte("---\nname: review\n---\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if asAgent {
				if errs, _ := Agents([]Agent{repo}, source, trashDir, nil, true); errs[0] != nil {
					t.Fatal(errs[0])
				}
			} else {
				item := Item{Name: "agents/_org", Path: repo.File, TrashName: "agents/_org", Repo: true}
				out := Run([]Item{item}, Options{SourceDir: source, TrashDir: filepath.Dir(trashDir), Store: install.NewMetadataStore(), Force: true})
				if out.Results[0].Err != nil {
					t.Fatal(out.Results[0].Err)
				}
			}

			entry := trash.FindByName(trashDir, "_org")
			if err := RestoreAgent(entry, source, nil); (err == nil) != asAgent || exists(entry.Path) == asAgent || exists(repo.File) != asAgent {
				t.Errorf("error %v, in the trash: %v, restored: %v", err, exists(entry.Path), exists(repo.File))
			}
			if asAgent && exists(filepath.Join(source, install.MetadataFileName)) {
				t.Error("restore wrote a metadata file for a repo without a record")
			}
		})
	}
}

func TestAgents_RepoTakesItsAuditAcceptancesAlong(t *testing.T) {
	source, trashDir, repo := agentRepo(t, "_org")
	store := install.NewMetadataStore()
	store.AcceptFindings("_org/reviewer.md", []string{"finding"})

	if errs, _ := Agents([]Agent{repo}, source, trashDir, store, false); errs[0] != nil {
		t.Fatal(errs[0])
	}
	if saved, err := install.LoadMetadata(source); err != nil || len(saved.AuditAccepted) > 0 {
		t.Errorf("acceptances left after uninstall: %v, %v", saved.AuditAccepted, err)
	}
	if err := RestoreAgent(trash.FindByName(trashDir, "_org"), source, nil); err != nil {
		t.Fatal(err)
	}
	if saved, err := install.LoadMetadata(source); err != nil || len(saved.AuditAccepted["_org/reviewer.md"]) != 1 {
		t.Errorf("acceptances after restore: %v, %v", saved.AuditAccepted, err)
	}
}

func TestAgents_GoneRemovesOnlyTheRecord(t *testing.T) {
	source := t.TempDir()
	store := install.NewMetadataStore()
	store.Set("_org", &install.MetadataEntry{Source: "https://example.com/org", Tracked: true})
	store.Set("solo", &install.MetadataEntry{Source: "https://example.com/solo"})
	store.Set("back", &install.MetadataEntry{Source: "https://example.com/back"})
	store.Set("solo/inner", &install.MetadataEntry{Source: "https://example.com/inner", Group: "solo"})
	store.AcceptFindings("solo.md", []string{"x"})
	store.AcceptFindings("solo/inner.md", []string{"x"})
	if err := install.UpdateGitIgnoreBatch(source, []string{"_org"}); err != nil {
		t.Fatal(err)
	}
	back := filepath.Join(source, "back.md")
	if err := os.WriteFile(back, []byte("# Back"), 0o644); err != nil {
		t.Fatal(err)
	}
	errs, err := Agents([]Agent{
		{Name: "_org", File: filepath.Join(source, "_org"), Repo: true, Gone: true},
		{Name: "solo", File: filepath.Join(source, "solo.md"), Gone: true},
		{Name: "back", File: back, Gone: true},
	}, source, t.TempDir(), store, false)
	if err != nil || errs[0] != nil || errs[1] != nil {
		t.Fatalf("errs = %v, %v", errs, err)
	}
	if errs[2] == nil || !store.Has("back") {
		t.Error("an agent that is there again lost its record")
	}
	// solo/inner is another agent, not a part of solo.
	if store.Has("_org") || store.Has("solo") || !store.Has("solo/inner") || len(store.AuditAccepted) != 1 || store.AuditAccepted["solo/inner.md"] == nil {
		t.Errorf("left %v, %v", store.List(), store.AuditAccepted)
	}
	if ignored, err := install.GitignoreContains(filepath.Join(source, ".gitignore"), "_org"); err != nil || ignored {
		t.Errorf("_org ignored = %v, %v", ignored, err)
	}
}

func TestAgents_GoneFailsWhenTheRecordCannotBeRemoved(t *testing.T) {
	source := t.TempDir()
	store := install.NewMetadataStore()
	store.Set("solo", &install.MetadataEntry{Source: "https://example.com/solo"})
	// A folder in the way makes the save fail.
	if err := os.MkdirAll(filepath.Join(source, install.MetadataFileName, "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	errs, err := Agents([]Agent{{Name: "solo", File: filepath.Join(source, "solo.md"), Gone: true}}, source, t.TempDir(), store, false)
	if err == nil || errs[0] == nil {
		t.Errorf("errs = %v, %v, want the agent reported as failed", errs, err)
	}
}

func TestAgents_FailedMoveLeavesTheRecordOfAMovedAgent(t *testing.T) {
	source, _, repo := agentRepo(t, "_up")
	store := install.NewMetadataStore()
	store.Set("old/_up", &install.MetadataEntry{Source: "https://example.com/up", Tracked: true, Group: "old"})
	store.Set("gone", &install.MetadataEntry{Source: "https://example.com/gone"})
	runGit(t, repo.File, "remote", "add", "origin", "https://example.com/up")
	if err := install.UpdateGitIgnoreBatch(source, []string{"old/_up"}); err != nil {
		t.Fatal(err)
	}
	trashDir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(trashDir, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	gone := Agent{Name: "gone", File: filepath.Join(source, "gone.md"), Gone: true}
	errs, err := Agents([]Agent{repo, gone}, source, trashDir, store, true)
	if err != nil || errs[0] == nil || errs[1] != nil {
		t.Fatalf("errs = %v, %v, want only the repo to fail", errs, err)
	}
	if entry := store.Get("old/_up"); entry == nil || entry.Group != "old" || store.Has("_up") {
		t.Errorf("records = %v, want old/_up unchanged", store.List())
	}
	if ignored, err := install.GitignoreContains(filepath.Join(source, ".gitignore"), "old/_up"); err != nil || !ignored {
		t.Errorf("old/_up ignored = %v, %v, want its line kept", ignored, err)
	}
}

func TestRun_ForgetsACommandWithItsLastSkill(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	t.Setenv("SKILLSHARE_CONFIG", "")
	src, project := filepath.Join(home, "skills"), filepath.Join(home, "app")
	add := func(source, name, command string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(source, name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(source, name, "SKILL.md"), []byte("---\nname: x\n---\n"), 0644); err != nil {
			t.Fatal(err)
		}
		store := install.LoadMetadataOrNew(source)
		store.Set(name, &install.MetadataEntry{Source: install.CommandSource(command, name), Subdir: name})
		if err := store.Save(source); err != nil {
			t.Fatal(err)
		}
		if err := clisource.Approve(config.StateDir(), command); err != nil {
			t.Fatal(err)
		}
	}
	add(src, "one", "demo add")
	add(src, "two", "demo add")
	add(src, "shared", "tool add")
	projectSrc := filepath.Join(project, ".skillshare", "skills")
	add(projectSrc, "shared", "tool add")
	add(src, "both", "other add")
	add(projectSrc, "both", "other add")
	for path, data := range map[string]string{
		filepath.Join(home, "config", "skillshare", "config.yaml"): "source: " + src + "\ntargets: {}\nprojects:\n  " + project + ": {}\n  " + filepath.Join(home, "gone") + ": {}\n",
		filepath.Join(project, ".skillshare", "config.yaml"):       "targets: []\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range []struct {
		source, remove, command string
		approved                bool
	}{
		{src, "one", "demo add", true},    // "two" still uses it
		{src, "two", "demo add", false},   // the last one
		{src, "shared", "tool add", true}, // a registered project still uses it
		{projectSrc, "shared", "tool add", false},
		{projectSrc, "both", "other add", true}, // the global source still uses it
		{src, "both", "other add", false},
	} {
		out := Run([]Item{{Name: step.remove, Path: filepath.Join(step.source, step.remove), TrashName: step.remove}},
			Options{SourceDir: step.source, TrashDir: filepath.Join(home, "trash"), Store: install.LoadMetadataOrNew(step.source)})
		if out.Results[0].Err != nil || out.SaveErr != nil || out.CommandErr != nil {
			t.Fatalf("%s: %+v", step.remove, out)
		}
		if got, err := clisource.Approved(config.StateDir(), step.command); err != nil || got != step.approved {
			t.Errorf("after removing %s, %q approved = %v (%v), want %v", step.remove, step.command, got, err, step.approved)
		}
	}
}
