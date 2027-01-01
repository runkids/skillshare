package install

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"skillshare/internal/testutil"
)

// listingRemote is a repository whose server sends file contents only on
// request, as GitHub does. A value starting with "->" is a link.
func listingRemote(t *testing.T, files map[string]string) *Source {
	t.Helper()
	remote := filepath.Join(t.TempDir(), "skills")
	testutil.RunGit(t, "", "init", "-q", "-b", "main", remote)
	testutil.ConfigureGitUser(t, remote)
	testutil.RunGit(t, remote, "config", "uploadpack.allowFilter", "true")
	for name, text := range files {
		file := filepath.Join(remote, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if target, ok := strings.CutPrefix(text, "->"); ok {
			if err := os.Symlink(target, file); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
		} else if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	testutil.RunGit(t, remote, "add", "-A")
	testutil.RunGit(t, remote, "commit", "-q", "-m", "files")
	return &Source{Type: SourceTypeGitHTTPS, Raw: fileURL(remote), CloneURL: fileURL(remote), Name: "skills"}
}

func skillMD(name string) string {
	return "---\nname: " + name + "\ndescription: About " + name + "\n---\n# " + name + "\n"
}

// filesIn maps every file under dir to its text, reading through links.
func filesIn(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	if err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		data, err := os.ReadFile(p)
		files[filepath.ToSlash(rel)] = string(data)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return files
}

// recordOf is the record of the skill installed as x, without its time.
func recordOf(t *testing.T, dir string) MetadataEntry {
	t.Helper()
	store, err := LoadMetadata(dir)
	if err != nil {
		t.Fatal(err)
	}
	entry := store.GetByPath("x")
	if entry == nil {
		t.Fatal("no record")
	}
	record := *entry
	record.InstalledAt = time.Time{}
	return record
}

// Listing a repository without downloading it must find what a whole clone
// finds, and installing from it must copy the same files.
func TestListFromGit_MatchesAWholeClone(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		whole bool // too little to go on, so it is downloaded whole
	}{
		{name: "skills in folders", files: map[string]string{
			"README.md": "x", "skills/a/SKILL.md": skillMD("a"), "skills/a/ref/deep.md": "deep", "skills/a/run.sh": "run",
			"skills/b/SKILL.md": skillMD("renamed"), "skills/b/sub/SKILL.md": skillMD("sub"), "skills/b/sub/x.txt": "x", "src/big.bin": "big",
		}},
		{name: "root skill beside others", files: map[string]string{
			"SKILL.md": skillMD("root"), "src/app.go": "app", "skills/a/SKILL.md": skillMD("a"), "skills/a/x.md": "x",
		}},
		{name: "only a root skill", files: map[string]string{"SKILL.md": skillMD("root"), "ref/a.md": "a", "run.sh": "run"}},
		{name: "names with pattern characters", files: map[string]string{
			"s/[a]*?/SKILL.md": skillMD("odd"), "s/[a]*?/x y .md": "x", "s/a/SKILL.md": skillMD("a"), "s/a/x.md": "x", "s/end /SKILL.md": skillMD("end"), "s/end /x": "x",
		}},
		{name: "links", files: map[string]string{
			"shared/doc.md": "doc", "shared/more/x.md": "x", "real/s/SKILL.md": skillMD("s"), "real/s/x.md": "x", "real/s/doc.md": "->../../shared/doc.md",
			"real/s/more": "->../../shared/more", "agents/a.md": "->../shared/doc.md",
		}},
		{name: "skills behind links", files: map[string]string{
			"skills": "->.claude/skills", ".claude/skills/one": "->../../.agents/one", ".claude/skills/two/SKILL.md": skillMD("two"), ".claude/skills/two/x.md": "x",
			".agents/one/SKILL.md": skillMD("one"), ".agents/one/x.md": "x",
		}},
		{name: "a link through a linked folder", files: map[string]string{
			".claude/skills": "->../skills", "skills/a/SKILL.md": skillMD("a"), "skills/a/ref": "->../../.claude/skills/common",
			"skills/common/guide.md": "guide", "skills/common/sub/SKILL.md": skillMD("sub"),
		}},
		{name: "a nested skill named as the root one", files: map[string]string{"SKILL.md": skillMD("acme"), "x/skills/SKILL.md": skillMD("acme")}},
		{name: "a SKILL.md that is a link", whole: true, files: map[string]string{
			"text/one.md": skillMD("one"), "skills/one/SKILL.md": "->../../text/one.md", "skills/two/SKILL.md": skillMD("two"),
		}},
		{name: "ignored and dependency skills", files: map[string]string{
			".skillignore": "drafts/\n", "drafts/d/SKILL.md": skillMD("d"), "a/SKILL.md": skillMD("a"), "a/node_modules/p/SKILL.md": skillMD("p"), ".claude/skills/c/SKILL.md": skillMD("c"),
		}},
		{name: "every skill ignored", whole: true, files: map[string]string{".skillignore": "a/\n", "a/SKILL.md": skillMD("a"), "helper.md": "helper"}},
		{name: ".agents/skills only", files: map[string]string{".agents/skills/a/SKILL.md": skillMD("a"), ".agents/skills/a/x.md": "x", "src/x": "x"}},
		{name: "skills and agents", files: map[string]string{
			"skills/a/SKILL.md": skillMD("a"), "agents/one.md": "one", "agents/team/[2].md": "two", "agents/README.md": "r", "agents/notes.txt": "n",
		}},
		{name: "agents only", whole: true, files: map[string]string{"one.md": "one", "team/two.md": "two", "README.md": "r"}},
	}
	setTargetDotDirs(t, ".claude", ".agents")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if runtime.GOOS == "windows" && tt.name == "names with pattern characters" {
				t.Skip("Windows does not allow these names")
			}
			testutil.SetIsolatedXDG(t, t.TempDir())
			source := listingRemote(t, tt.files)
			wholeSource := *source
			whole, err := DiscoverFromGit(&wholeSource)
			if err != nil {
				t.Fatal(err)
			}
			defer CleanupDiscovery(whole)
			listed, err := ListFromGit(source)
			if err != nil {
				t.Fatal(err)
			}
			defer CleanupDiscovery(listed)

			if listed.listing == tt.whole {
				t.Errorf("listing = %v, want %v", listed.listing, !tt.whole)
			}
			if !reflect.DeepEqual(listed.Skills, whole.Skills) || !reflect.DeepEqual(listed.Agents, whole.Agents) {
				t.Fatalf("listed %+v %+v\nwhole  %+v %+v", listed.Skills, listed.Agents, whole.Skills, whole.Agents)
			}
			if listed.CommitHash != whole.CommitHash || source.Commit != wholeSource.Commit {
				t.Errorf("commit = %q %q, want %q %q", listed.CommitHash, source.Commit, whole.CommitHash, wholeSource.Commit)
			}

			// All together, then one after another, from the same listing.
			all := make([]string, len(whole.Skills))
			for i, skill := range listed.Skills {
				all[i] = skill.Path
			}
			for n := range 2 * len(all) {
				i := n % len(all)
				pick := all
				if n >= len(all) {
					pick = all[i : i+1]
				}
				skill, want, got := whole.Skills[i], t.TempDir(), t.TempDir()
				if _, err := InstallFromDiscovery(whole, skill, filepath.Join(want, "x"), InstallOptions{SourceDir: want}); err != nil {
					t.Fatal(err)
				}
				fetched, err := FetchSelected(listed, pick)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := InstallFromDiscovery(fetched, skill, filepath.Join(got, "x"), InstallOptions{SourceDir: got}); err != nil {
					t.Fatal(err)
				}
				if w, g := filesIn(t, filepath.Join(want, "x")), filesIn(t, filepath.Join(got, "x")); !reflect.DeepEqual(w, g) {
					t.Errorf("%s of %v installed %v, want %v", skill.Path, pick, g, w)
				}
				if w, g := recordOf(t, want), recordOf(t, got); !reflect.DeepEqual(w, g) {
					t.Errorf("%s of %v recorded %+v, want %+v", skill.Path, pick, g, w)
				}
			}
			for i, agent := range whole.Agents {
				want, got := t.TempDir(), t.TempDir()
				if _, err := InstallAgentFromDiscovery(whole, agent, want, InstallOptions{SourceDir: want}); err != nil {
					t.Fatal(err)
				}
				fetched, err := FetchSelected(listed, []string{listed.Agents[i].Path})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := InstallAgentFromDiscovery(fetched, listed.Agents[i], got, InstallOptions{SourceDir: got}); err != nil {
					t.Fatal(err)
				}
				name := installAgentRelativePath(agent)
				if w, g := filesIn(t, want)[name], filesIn(t, got)[name]; w == "" || w != g {
					t.Errorf("%s installed %q, want %q", agent.Path, g, w)
				}
			}
		})
	}
}

// A listing downloads neither the other files of a skill nor the rest of the
// repository, and it is not installable until FetchSelected gets them. That
// leaves the rest out too, also for a skill found through a link.
func TestListFromGit_DownloadsOnlyWhatItReads(t *testing.T) {
	testutil.SetIsolatedXDG(t, t.TempDir())
	source := listingRemote(t, map[string]string{"real/a/SKILL.md": skillMD("a"), "real/a/x.md": "x", "skills": "->real", "src/big.bin": "big"})
	listed, err := ListFromGit(source)
	if err != nil {
		t.Fatal(err)
	}
	defer CleanupDiscovery(listed)

	left := func() int {
		return strings.Count(testutil.RunGit(t, discoverySourceRoot(listed), "rev-list", "--objects", "--all", "--missing=print"), "?")
	}
	if got := left(); got != 2 {
		t.Errorf("listing left out %d files, want x.md and big.bin", got)
	}
	dir := t.TempDir()
	if _, err := InstallFromDiscovery(listed, listed.Skills[0], filepath.Join(dir, "a"), InstallOptions{SourceDir: dir}); err == nil {
		t.Error("installed a skill whose files were not downloaded")
	}
	if _, err := FetchSelected(listed, []string{"skills/a"}); err != nil {
		t.Fatal(err)
	}
	if got := left(); got != 1 {
		t.Errorf("fetching the skill left out %d files, want only big.bin", got)
	}
}
