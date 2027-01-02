package install

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func setTargetDotDirs(t *testing.T, dirs ...string) {
	t.Helper()
	orig := TargetDotDirs
	TargetDotDirs = map[string]bool{}
	for _, d := range dirs {
		TargetDotDirs[d] = true
	}
	t.Cleanup(func() { TargetDotDirs = orig })
}

// lsTreeOf renders dir as `git ls-tree -r -t -z` output, so the rule can be
// compared with discovery on the same files without a repository.
func lsTreeOf(t *testing.T, dir string) []byte {
	t.Helper()
	var out bytes.Buffer
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		kind, mode := "blob", "100644"
		if d.IsDir() {
			kind, mode = "tree", "040000"
		}
		out.WriteString(mode + " " + kind + " " + strings.Repeat("a", 40) + "\t" + filepath.ToSlash(rel) + "\x00")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		writeRepoFile(t, dir, rel, body)
	}
}

// check lists a repository from its tree alone, so it must find the skills
// install finds in the checkout, or every skill discovery hides is "new".
func TestSkillPathsInTree_AgreesWithDiscovery(t *testing.T) {
	skill := "---\nname: s\n---\n"
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"nested and root skills", map[string]string{
			"SKILL.md": skill, "a/SKILL.md": skill, "x/y/SKILL.md": skill, "x/README.md": "r",
		}, []string{".", "a", "x/y"}},
		{"nested dependencies are skipped", map[string]string{
			"report/SKILL.md": skill, "report/tools/node_modules/pkg/SKILL.md": skill,
			"report/summary/SKILL.md": skill, "group/node_modules/own/SKILL.md": skill,
		}, []string{"group/node_modules/own", "report", "report/summary"}},
		{"fallback skips nested dependencies", map[string]string{
			".agents/skills/a/SKILL.md": skill, ".agents/skills/a/node_modules/pkg/SKILL.md": skill,
		}, []string{".agents/skills/a"}},
		{"target dot-dirs are skipped", map[string]string{
			"a/SKILL.md": skill, ".claude/skills/b/SKILL.md": skill, "docs/.cursor/c/SKILL.md": skill,
		}, []string{"a"}},
		{"skillignore hides a skill", map[string]string{
			"a/SKILL.md": skill, "drafts/b/SKILL.md": skill, ".skillignore": "drafts/\n",
		}, []string{"a"}},
		{"skillignore.local is read after skillignore", map[string]string{
			"a/SKILL.md": skill, "b/SKILL.md": skill, ".skillignore": "a\nb\n", ".skillignore.local": "!b\n",
		}, []string{"b"}},
		{"agents skills fallback when nothing else is found", map[string]string{
			".agents/skills/z/SKILL.md": skill, ".agents/skills/.claude/w/SKILL.md": skill,
		}, []string{".agents/skills/z"}},
		{"no fallback when a skill exists elsewhere", map[string]string{
			"a/SKILL.md": skill, ".agents/skills/z/SKILL.md": skill,
		}, []string{"a"}},
		{"fallback applies after skillignore filtering only", map[string]string{
			"a/SKILL.md": skill, ".skillignore": "a\n", ".agents/skills/z/SKILL.md": skill,
		}, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setTargetDotDirs(t, ".claude", ".cursor", ".agents")
			dir := t.TempDir()
			writeTree(t, dir, tt.files)

			var fromDisk []string
			for _, s := range discoverSkillsIn(dir, "", true) {
				fromDisk = append(fromDisk, s.Path)
			}
			slices.Sort(fromDisk)
			if fromDisk == nil {
				fromDisk = []string{}
			}
			if !slices.Equal(fromDisk, tt.want) {
				t.Fatalf("discovery = %v, test expects %v: fix the fixture", fromDisk, tt.want)
			}

			fromTree, err := SkillPathsInTree(lsTreeOf(t, dir), func(oids map[string]string) (map[string]string, error) {
				texts := map[string]string{}
				for name := range oids {
					body, err := os.ReadFile(filepath.Join(dir, name))
					if err != nil {
						return nil, err
					}
					texts[name] = string(body)
				}
				return texts, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if fromTree == nil {
				fromTree = []string{}
			}
			if !slices.Equal(fromTree, fromDisk) {
				t.Errorf("tree rule = %v, discovery = %v", fromTree, fromDisk)
			}
		})
	}
}

func TestNewUpstreamPaths(t *testing.T) {
	const url = "https://github.com/acme/skills.git"
	entry := func(subdir string) *MetadataEntry {
		return &MetadataEntry{Source: "acme/skills/" + subdir, RepoURL: url, Subdir: subdir}
	}
	tests := []struct {
		name     string
		baseline []string // nil: the source has no baseline
		entries  map[string]*MetadataEntry
		current  []string
		want     []string
	}{
		{"added upstream is new", []string{"a", "b"}, map[string]*MetadataEntry{"a": entry("a")}, []string{"a", "b", "c"}, []string{"c"}},
		{"skipped at install is not new", []string{"a", "b"}, map[string]*MetadataEntry{"a": entry("a")}, []string{"a", "b"}, nil},
		{"uninstalled since is not new", []string{"a", "b"}, map[string]*MetadataEntry{"b": entry("b")}, []string{"a", "b"}, nil},
		{"installed another way is not new", []string{"a"}, map[string]*MetadataEntry{"a": entry("a"), "c": entry("/c/")}, []string{"a", "c"}, nil},
		{"no baseline reports nothing", nil, map[string]*MetadataEntry{"a": entry("a")}, []string{"a", "b"}, nil},
		{"root skill is a path of its own", []string{"."}, map[string]*MetadataEntry{"r": {Source: "acme/skills", RepoURL: url}}, []string{".", "a"}, []string{"a"}},
		{"a tracked repo does not count as installed", []string{"a"}, map[string]*MetadataEntry{"_t": {RepoURL: url, Tracked: true, Subdir: "b"}}, []string{"a", "b"}, []string{"b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewMetadataStore()
			store.Entries = tt.entries
			if tt.baseline != nil {
				store.SetBaseline(url, "", tt.baseline)
			}
			got := store.NewUpstreamPaths("https://github.com/acme/skills", "", tt.current)
			if !slices.Equal(got, tt.want) {
				t.Errorf("new = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewUpstreamPaths_BaselinePerBranch(t *testing.T) {
	store := NewMetadataStore()
	store.SetBaseline("https://example.com/r.git", "dev", []string{"a"})
	if got := store.NewUpstreamPaths("https://example.com/r.git", "", []string{"a", "b"}); got != nil {
		t.Errorf("a source on the default branch has no baseline from dev, got %v", got)
	}
	if got := store.NewUpstreamPaths("https://example.com/r.git", "dev", []string{"a", "b"}); !slices.Equal(got, []string{"b"}) {
		t.Errorf("dev new = %v, want [b]", got)
	}
}

// A source under version control must not change when nothing upstream did (#1041).
func TestRecordUpstream_UnchangedListLeavesTheStoreAlone(t *testing.T) {
	dir := t.TempDir()
	store := NewMetadataStore()
	store.Set("a", &MetadataEntry{Source: "acme/r/a", RepoURL: "https://example.com/r.git", Subdir: "a"})
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := RecordUpstream(dir, "https://example.com/r.git", "", []string{"b", "a"}); err != nil {
		t.Fatal(err)
	}
	first, _ := os.ReadFile(MetadataPath(dir))
	info1, _ := os.Stat(MetadataPath(dir))

	fresh, err := RecordUpstream(dir, "https://example.com/r.git", "", []string{"a", "b"})
	if err != nil || len(fresh) != 0 {
		t.Fatalf("fresh = %v, err = %v; want none", fresh, err)
	}
	second, _ := os.ReadFile(MetadataPath(dir))
	info2, _ := os.Stat(MetadataPath(dir))
	if !bytes.Equal(first, second) || !info1.ModTime().Equal(info2.ModTime()) {
		t.Error("an unchanged skill list rewrote .metadata.json")
	}
}

func TestRecordUpstream_ReportsWhatTheMoveAbsorbs(t *testing.T) {
	dir := t.TempDir()
	store := NewMetadataStore()
	store.Set("a", &MetadataEntry{Source: "acme/r/a", RepoURL: "https://example.com/r.git", Subdir: "a"})
	store.SetBaseline("https://example.com/r.git", "", []string{"a"})
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	fresh, err := RecordUpstream(dir, "https://example.com/r.git", "", []string{"a", "n"})
	if err != nil || len(fresh) != 1 || fresh[0].Path != "n" {
		t.Fatalf("fresh = %+v, err = %v; want n", fresh, err)
	}
	if again, _ := RecordUpstream(dir, "https://example.com/r.git", "", []string{"a", "n"}); len(again) != 0 {
		t.Errorf("a second record reported %+v; the baseline should have moved", again)
	}
}

// Installing again without a login must not leave the login behind in the record.
func TestRecordUpstream_DropsTheReplacedLogin(t *testing.T) {
	const clean, login = "https://example.com/r.git", "https://u:s3cret@example.com/r.git"
	for _, stillUsed := range []bool{false, true} {
		dir := t.TempDir()
		store := NewMetadataStore()
		store.Set("a", &MetadataEntry{Source: clean + "/a", RepoURL: clean, Subdir: "a"})
		if stillUsed {
			store.Set("b", &MetadataEntry{Source: login + "/b", RepoURL: login, Subdir: "b"})
		}
		store.SetBaseline(login, "", []string{"a", "b"})
		if err := store.Save(dir); err != nil {
			t.Fatal(err)
		}
		if _, err := RecordUpstream(dir, clean, "", []string{"a", "b"}); err != nil {
			t.Fatal(err)
		}
		// A baseline recorded before its skills are is not a replaced one.
		if _, err := RecordUpstream(dir, clean, "dev", []string{"a"}); err != nil || LoadMetadataOrNew(dir).Baseline(clean, "dev") == nil {
			t.Errorf("the baseline just recorded is gone (err %v)", err)
		}
		if kept := baselineOf(t, dir, login) != nil; kept != stillUsed || baselineOf(t, dir, clean) == nil {
			t.Errorf("still used %v: baseline of the login kept = %v", stillUsed, kept)
		}
	}
}

func TestMetadataStore_RemovingTheLastSkillDropsItsBaseline(t *testing.T) {
	store := NewMetadataStore()
	store.Set("a", &MetadataEntry{Source: "acme/r/a", RepoURL: "https://example.com/r.git", Subdir: "a"})
	store.Set("b", &MetadataEntry{Source: "acme/r/b", RepoURL: "https://example.com/r.git", Subdir: "b"})
	store.SetBaseline("https://example.com/r.git", "", []string{"a", "b"})

	store.RemoveByNames(map[string]bool{"a": true})
	if store.Baseline("https://example.com/r.git", "") == nil {
		t.Fatal("baseline dropped while a skill of the source is still installed")
	}
	store.RemoveByNames(map[string]bool{"b": true})
	if store.Baseline("https://example.com/r.git", "") != nil {
		t.Error("baseline kept after the last skill of the source was removed")
	}
}

// upstreamRepo is a git repository with skills a and b, installed from like a remote.
func upstreamRepo(t *testing.T) (repo string, add func(name string)) {
	t.Helper()
	setTargetDotDirs(t, ".claude", ".agents", ".skillshare")
	repo = initTestRepo(t)
	for _, n := range []string{"a", "b"} {
		writeRepoFile(t, repo, "skills/"+n+"/SKILL.md", "---\nname: "+n+"\n---\n# "+n+"\n")
	}
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "seed")
	return repo, func(name string) {
		t.Helper()
		writeRepoFile(t, repo, "skills/"+name+"/SKILL.md", "---\nname: "+name+"\n---\n# "+name+"\n")
		gitAdd(t, repo, ".")
		gitCommit(t, repo, "add "+name)
	}
}

func baselineOf(t *testing.T, sourceDir, url string) []string {
	t.Helper()
	b := LoadMetadataOrNew(sourceDir).Baseline(url, "")
	if b == nil {
		return nil
	}
	return b.Skills
}

func TestInstallFromDiscovery_RecordsTheWholeRepoAsBaseline(t *testing.T) {
	repo, _ := upstreamRepo(t)
	url := localFileURL(repo)
	source, err := ParseSource(url)
	if err != nil {
		t.Fatal(err)
	}
	discovery, err := DiscoverFromGit(source)
	if err != nil {
		t.Fatal(err)
	}
	defer CleanupDiscovery(discovery)

	sourceDir := t.TempDir()
	var a SkillInfo
	for _, s := range discovery.Skills {
		if s.Path == "skills/a" {
			a = s
		}
	}
	if _, err := InstallFromDiscovery(discovery, a, filepath.Join(sourceDir, "a"), InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}
	// b was left out, but the repository held it: it is in the baseline.
	if got := baselineOf(t, sourceDir, url); !slices.Equal(got, []string{"skills/a", "skills/b"}) {
		t.Errorf("baseline = %v, want both skills of the repository", got)
	}
}

func TestInstall_OfASubdirRecordsTheWholeRepoAsBaseline(t *testing.T) {
	repo, _ := upstreamRepo(t)
	url := localFileURL(repo)
	source, err := ParseSource(localFileURL(repo) + "//skills/a")
	if err != nil {
		t.Fatal(err)
	}
	sourceDir := t.TempDir()
	if _, err := Install(source, filepath.Join(sourceDir, "a"), InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}
	if got := baselineOf(t, sourceDir, url); !slices.Equal(got, []string{"skills/a", "skills/b"}) {
		t.Errorf("baseline = %v, want both skills of the repository, not only the subdir", got)
	}
}

func TestInstall_NoMetadataRecordsNoBaseline(t *testing.T) {
	repo, _ := upstreamRepo(t)
	source, err := ParseSource(localFileURL(repo) + "//skills/a")
	if err != nil {
		t.Fatal(err)
	}
	sourceDir := t.TempDir()
	if _, err := Install(source, filepath.Join(sourceDir, "a"), InstallOptions{SourceDir: sourceDir, SkipAudit: true, NoMetadata: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(MetadataPath(sourceDir)); err == nil {
		t.Error("a NoMetadata install wrote .metadata.json")
	}
}

func TestInstall_UpdateReportsAndMovesTheBaseline(t *testing.T) {
	repo, add := upstreamRepo(t)
	url := localFileURL(repo)
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "a")
	installOpts := InstallOptions{SourceDir: sourceDir, SkipAudit: true}
	source, _ := ParseSource(localFileURL(repo) + "//skills/a")
	if _, err := Install(source, dest, installOpts); err != nil {
		t.Fatal(err)
	}

	add("c")
	source, _ = ParseSource(localFileURL(repo) + "//skills/a")
	installOpts.Update, installOpts.Force = true, true
	res, err := Install(source, dest, installOpts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NewUpstream) != 1 || res.NewUpstream[0].Path != "skills/c" {
		t.Errorf("new upstream = %+v, want skills/c", res.NewUpstream)
	}
	if got := baselineOf(t, sourceDir, url); !slices.Equal(got, []string{"skills/a", "skills/b", "skills/c"}) {
		t.Errorf("baseline = %v, want it moved to include c", got)
	}

	source, _ = ParseSource(localFileURL(repo) + "//skills/a")
	res, err = Install(source, dest, installOpts)
	if err != nil || len(res.NewUpstream) != 0 {
		t.Errorf("second update: new = %+v, err = %v; want none", res.NewUpstream, err)
	}
}

func TestUpdateSkillsFromRepo_ReportsAndMovesTheBaseline(t *testing.T) {
	repo, add := upstreamRepo(t)
	url := localFileURL(repo)
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "a")
	source, _ := ParseSource(localFileURL(repo) + "//skills/a")
	if _, err := Install(source, dest, InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}
	add("c")

	opts := InstallOptions{SourceDir: sourceDir, SkipAudit: true, Update: true, Force: true}
	res, err := UpdateSkillsFromRepo(url, "", map[string]string{"skills/a": dest}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NewUpstream) != 1 || res.NewUpstream[0].Path != "skills/c" {
		t.Errorf("new upstream = %+v, want skills/c", res.NewUpstream)
	}
	if got := baselineOf(t, sourceDir, url); !slices.Contains(got, "skills/c") {
		t.Errorf("baseline = %v, want it moved to include c", got)
	}
	if res, _ = UpdateSkillsFromRepo(url, "", map[string]string{"skills/a": dest}, opts); len(res.NewUpstream) != 0 {
		t.Errorf("second update reported %+v again", res.NewUpstream)
	}
}

func TestUpdateSkillsFromRepo_DryRunLeavesTheBaselineAlone(t *testing.T) {
	repo, add := upstreamRepo(t)
	url := localFileURL(repo)
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "a")
	source, _ := ParseSource(localFileURL(repo) + "//skills/a")
	if _, err := Install(source, dest, InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}
	add("c")
	if _, err := UpdateSkillsFromRepo(url, "", map[string]string{"skills/a": dest}, InstallOptions{SourceDir: sourceDir, SkipAudit: true, Update: true, DryRun: true}); err != nil {
		t.Fatal(err)
	}
	if got := baselineOf(t, sourceDir, url); slices.Contains(got, "skills/c") {
		t.Errorf("a dry run moved the baseline to %v", got)
	}
}

func TestInstallTrackedRepo_RecordsNoBaseline(t *testing.T) {
	repo, _ := upstreamRepo(t)
	source, err := ParseSource(localFileURL(repo))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if _, err := InstallTrackedRepo(source, root, InstallOptions{Name: "team", SkipAudit: true}); err != nil {
		t.Fatal(err)
	}
	if store := LoadMetadataOrNew(root); len(store.Baselines) != 0 {
		t.Errorf("a tracked repository got baselines %+v", store.Baselines)
	}
}

// An update that finds its skill gone upstream, perhaps renamed, still says what
// is new there. Only a caller that reports it may move the baseline.
func TestInstall_UpdateOfAGoneSkillReportsNewUpstream(t *testing.T) {
	for _, keepFolder := range []bool{false, true} {
		t.Run(fmt.Sprintf("folder kept=%t", keepFolder), func(t *testing.T) {
			repo, add := upstreamRepo(t)
			url := localFileURL(repo)
			dir := t.TempDir()
			run := func(opts InstallOptions) (*InstallResult, error) {
				source, err := ParseSource(url + "//skills/a")
				if err != nil {
					t.Fatal(err)
				}
				opts.SourceDir, opts.SkipAudit = dir, true
				return Install(source, filepath.Join(dir, "a"), opts)
			}
			if _, err := run(InstallOptions{}); err != nil {
				t.Fatal(err)
			}
			if keepFolder {
				writeRepoFile(t, repo, "skills/a/notes.md", "notes")
			}
			if err := os.Remove(filepath.Join(repo, "skills", "a", "SKILL.md")); err != nil {
				t.Fatal(err)
			}
			add("n")

			for _, record := range []bool{false, true} {
				result, err := run(InstallOptions{Update: true, RecordGone: record})
				if err == nil || !strings.Contains(err.Error(), "does not exist in repository") {
					t.Fatalf("err = %v, want the skill reported as gone", err)
				}
				var fresh []string
				if result != nil {
					for _, n := range result.NewUpstream {
						fresh = append(fresh, n.Path)
					}
				}
				if got := slices.Equal(fresh, []string{"skills/n"}); got != record {
					t.Errorf("RecordGone %t: new upstream = %v", record, fresh)
				}
				if moved := slices.Contains(baselineOf(t, dir, url), "skills/n"); moved != record {
					t.Errorf("RecordGone %t: baseline moved = %t", record, moved)
				}
			}
		})
	}
}
