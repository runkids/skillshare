package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// batchFixture installs skills/alpha and skills/beta of a repository that also
// holds a file outside them which git cannot check out, as a Git LFS file whose
// download fails. A whole checkout of it fails; one of the skills alone works.
func batchFixture(t *testing.T) (repo string, targets map[string]string, opts InstallOptions) {
	t.Helper()
	if !gitSupportsSparseCheckout() {
		t.Skip("git does not support sparse-checkout")
	}
	repo = initTestRepo(t)
	writeSkill(t, repo, "skills/alpha", "# alpha v1")
	writeSkill(t, repo, "skills/beta", "# beta v1")

	sourceDir := t.TempDir()
	targets = map[string]string{
		"skills/alpha": filepath.Join(sourceDir, "alpha"),
		"skills/beta":  filepath.Join(sourceDir, "beta"),
	}
	opts = InstallOptions{Update: true, Force: true, SkipAudit: true, SourceDir: sourceDir}
	if _, err := UpdateSkillsFromRepo(fileURL(repo), "", targets, opts); err != nil {
		t.Fatal(err)
	}

	writeRepoFile(t, repo, ".gitattributes", "*.mp4 filter=broken\n")
	writeRepoFile(t, repo, "media/big.mp4", "video")
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "add media")
	t.Setenv("GIT_CONFIG_COUNT", "3")
	t.Setenv("GIT_CONFIG_KEY_0", "filter.broken.smudge")
	t.Setenv("GIT_CONFIG_VALUE_0", "false")
	t.Setenv("GIT_CONFIG_KEY_1", "filter.broken.required")
	t.Setenv("GIT_CONFIG_VALUE_1", "true")
	t.Setenv("GIT_CONFIG_KEY_2", "filter.broken.clean")
	t.Setenv("GIT_CONFIG_VALUE_2", "cat")
	return repo, targets, opts
}

func TestUpdateSkillsFromRepo_FetchesOnlyTheSkills(t *testing.T) {
	repo, targets, opts := batchFixture(t)
	writeSkill(t, repo, "skills/beta", "# beta v2")

	res, err := UpdateSkillsFromRepo(fileURL(repo), "", targets, opts)
	if err != nil {
		t.Fatalf("a file outside the skills stopped their update: %v", err)
	}
	if !res.Current["skills/alpha"] || res.Results["skills/beta"] == nil {
		t.Fatalf("want alpha current and beta updated, current=%v errors=%v", res.Current, res.Errors)
	}
	if got, _ := os.ReadFile(filepath.Join(targets["skills/beta"], "SKILL.md")); !strings.Contains(string(got), "beta v2") {
		t.Fatalf("beta was not updated: %s", got)
	}
}

func TestUpdateSkillsFromRepo_FolderGoneUpstreamNeedsNoWholeClone(t *testing.T) {
	repo, targets, opts := batchFixture(t)
	runGit(t, repo, "rm", "-rq", "skills/alpha")
	gitCommit(t, repo, "remove alpha")
	writeSkill(t, repo, "skills/beta", "# beta v2")

	res, err := UpdateSkillsFromRepo(fileURL(repo), "", targets, opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.Errors["skills/alpha"] == nil || res.Results["skills/beta"] == nil {
		t.Fatalf("want alpha not found and beta updated, results=%v errors=%v", res.Results, res.Errors)
	}
}

// Only what the update has to write is fetched into the checkout.
func TestDiscoverFolders_LeavesUnchangedSkillsOut(t *testing.T) {
	repo, _, _ := batchFixture(t)
	source, err := ParseSource(fileURL(repo))
	if err != nil {
		t.Fatal(err)
	}
	var index *repoTreeIndex
	unchanged := func(subdir string, d *DiscoveryResult) bool {
		index = d.gitTreeIndex()
		return subdir == "skills/alpha"
	}
	d, ok := discoverFolders(source, []string{"skills/alpha", "skills/beta"}, unchanged, nil)
	if !ok {
		t.Fatal("expected the folders to be fetched alone")
	}
	defer CleanupDiscovery(d)
	if index == nil || d.gitTreeIndex() != index || d.subdirTreeHash("skills/alpha") == "" {
		t.Fatal("the sparse discovery must reuse the index of the complete tree")
	}
	if len(d.Skills) != 1 || d.Skills[0].Path != "skills/beta" {
		t.Fatalf("want only skills/beta checked out, got %+v", d.Skills)
	}
}

// What a folder alone cannot provide still comes from a whole clone.
func TestDiscoverFolders_LeavesTheRestToAWholeClone(t *testing.T) {
	repo := initTestRepo(t)
	writeSkill(t, repo, "skills/alpha", "# alpha")
	writeRepoFile(t, repo, "SKILL.md", "---\nname: root\n---\n# root\n")
	writeRepoFile(t, repo, "shared/ref.md", "shared")
	if err := os.Symlink("skills", filepath.Join(repo, "linked")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join("..", "..", "shared", "ref.md"), filepath.Join(repo, "skills", "alpha", "ref.md")); err != nil {
		t.Fatal(err)
	}
	writeSkill(t, repo, "skills/plain", "# plain")
	runGit(t, repo, "update-index", "--add", "--cacheinfo", "160000,"+strings.Repeat("1", 40)+",vendored")
	gitCommit(t, repo, "add submodule")

	for subdir, want := range map[string]bool{
		"skills/plain":  true,
		"skills/plain/": true,
		`skills\plain`:  true,
		"skills/gone":   true,  // for the caller to report
		".":             false, // the whole repository
		"skills/alpha":  false, // links into another folder
		"linked/plain":  false, // reached through a link
		"vendored/one":  false, // in a submodule
		"Skills/Plain":  false, // a case-insensitive disk finds it
	} {
		t.Run(subdir, func(t *testing.T) {
			source, err := ParseSource(fileURL(repo))
			if err != nil {
				t.Fatal(err)
			}
			d, ok := discoverFolders(source, []string{subdir}, nil, nil)
			if d != nil {
				defer CleanupDiscovery(d)
			}
			if ok != want {
				t.Fatalf("fetched alone = %v, want %v", ok, want)
			}
		})
	}
}

func TestUpdateSkillsFromRepo_LinkOutOfFolderIsCopied(t *testing.T) {
	remote := sparseSymlinkFixtureRemote(t)
	dest := filepath.Join(t.TempDir(), "demo")
	res, err := UpdateSkillsFromRepo(fileURL(remote), "", map[string]string{"skills/demo": dest},
		InstallOptions{Update: true, SkipAudit: true, SourceDir: filepath.Dir(dest)})
	if err != nil || res.Errors["skills/demo"] != nil {
		t.Fatalf("update failed: %v %v", err, res)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "refs", "guide.md")); string(got) != "shared dir guide" {
		t.Fatalf("content behind the link is missing: %q", got)
	}
}

func TestUpdateSkillsFromRepo_PinnedCommit(t *testing.T) {
	repo := initTestRepo(t)
	runGit(t, repo, "config", "uploadpack.allowAnySHA1InWant", "true")
	writeSkill(t, repo, "skills/alpha", "# alpha v1")
	sha, err := getGitFullHash(repo)
	if err != nil {
		t.Fatal(err)
	}
	writeSkill(t, repo, "skills/alpha", "# alpha v2")

	dest := filepath.Join(t.TempDir(), "alpha")
	res, err := UpdateSkillsFromRepo(fileURL(repo), sha, map[string]string{"skills/alpha": dest},
		InstallOptions{Update: true, SkipAudit: true, SourceDir: filepath.Dir(dest)})
	if err != nil || res.Errors["skills/alpha"] != nil {
		t.Fatalf("update failed: %v %v", err, res)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "SKILL.md")); !strings.Contains(string(got), "alpha v1") {
		t.Fatalf("not at the pinned commit: %s", got)
	}
	if !strings.HasPrefix(sha, res.CommitHash) {
		t.Fatalf("recorded commit %s, want %s", res.CommitHash, sha)
	}
}

// A recorded folder may end in a slash; it must not read as gone upstream.
func TestUpdateSkillsFromRepo_FolderSpelling(t *testing.T) {
	repo := initTestRepo(t)
	writeSkill(t, repo, "skills/alpha", "# alpha")
	for _, subdir := range []string{"skills/alpha/", `skills\alpha`} {
		dest := filepath.Join(t.TempDir(), "alpha")
		res, err := UpdateSkillsFromRepo(fileURL(repo), "", map[string]string{subdir: dest},
			InstallOptions{Update: true, SkipAudit: true, SourceDir: filepath.Dir(dest)})
		if err != nil || res.Results[subdir] == nil {
			t.Errorf("%q was not updated: %v %+v", subdir, err, res)
		}
	}
}
