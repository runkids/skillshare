package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestParseLsTreeOutput(t *testing.T) {
	// -z output: NUL-terminated entries, so a newline belongs to the path.
	input := "040000 tree abc123def456789012345678901234567890abcd\tskills/my-skill\x00" +
		"040000 tree 1234567890abcdef1234567890abcdef12345678\tdata/other\x00" +
		"040000 tree 0000000000000000000000000000000000000000\tdata/odd\nname\x00"
	result := parseLsTreeOutput(input)

	if len(result) != 3 {
		t.Fatalf("expected 3 entries, got %d: %v", len(result), result)
	}
	if _, ok := result["data/odd\nname"]; !ok {
		t.Errorf("expected path with a newline kept whole, got %v", result)
	}
	if result["skills/my-skill"] != "abc123def456789012345678901234567890abcd" {
		t.Errorf("unexpected hash for skills/my-skill: %s", result["skills/my-skill"])
	}
	if result["data/other"] != "1234567890abcdef1234567890abcdef12345678" {
		t.Errorf("unexpected hash for data/other: %s", result["data/other"])
	}
}

func TestParseLsTreeOutput_Empty(t *testing.T) {
	result := parseLsTreeOutput("")
	if len(result) != 0 {
		t.Errorf("expected empty map, got %d entries", len(result))
	}
}

func TestParseLsTreeOutput_MalformedLines(t *testing.T) {
	input := "not a valid line\x00\x00040000 tree abc123\tvalid/path\x00"
	result := parseLsTreeOutput(input)
	if len(result) != 1 {
		t.Fatalf("expected 1 valid entry, got %d", len(result))
	}
	if result["valid/path"] != "abc123" {
		t.Errorf("unexpected hash: %s", result["valid/path"])
	}
}

func TestFetchRemoteTreeHashes_Valid(t *testing.T) {
	// Set up a bare remote repo with a subdir
	remote := setupBareRepoWithSubdir(t, "skills/my-skill", "SKILL.md", "# Test Skill")

	result := FetchRemoteTreeHashes("file://"+remote, install.ParseOptions{})
	if result == nil {
		t.Fatal("expected non-nil result")
	}

	hash, ok := result.Hashes["skills/my-skill"]
	if !ok {
		t.Fatal("expected skills/my-skill in result")
	}
	if len(hash) != 40 {
		t.Errorf("expected 40-char hash, got %d: %s", len(hash), hash)
	}

	// Also check parent directory is listed
	if _, ok := result.Hashes["skills"]; !ok {
		t.Error("expected skills/ parent directory in result")
	}
}

func TestFetchRemoteTreeHashes_InvalidURL(t *testing.T) {
	result := FetchRemoteTreeHashes("file:///nonexistent/repo", install.ParseOptions{})
	if result != nil {
		t.Errorf("expected nil for invalid URL, got %v", result)
	}
}

func TestFetchRemoteTreeHashes_SubdirNotFound(t *testing.T) {
	remote := setupBareRepoWithSubdir(t, "skills/exists", "SKILL.md", "# Exists")

	result := FetchRemoteTreeHashes("file://"+remote, install.ParseOptions{})
	if result == nil {
		t.Fatal("expected non-nil result")
	}

	if _, ok := result.Hashes["skills/not-here"]; ok {
		t.Error("did not expect skills/not-here in result")
	}
}

func TestFetchRemoteTreeHashes_StableAfterUnrelatedChange(t *testing.T) {
	// Create a bare remote with one skill
	dir := t.TempDir()
	work := filepath.Join(dir, "work")
	bare := filepath.Join(dir, "bare.git")

	gitRun(t, "", "init", "--bare", bare)
	gitRun(t, "", "clone", bare, work)
	gitConfig(t, work)

	// Add a skill subdir
	skillDir := filepath.Join(work, "skills", "stable")
	os.MkdirAll(skillDir, 0755)
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Stable"), 0644)
	gitRun(t, work, "add", "-A")
	gitRun(t, work, "commit", "-m", "add stable skill")
	gitRun(t, work, "push", "origin", "HEAD")

	hash1 := FetchRemoteTreeHashes("file://"+bare, install.ParseOptions{})
	if hash1 == nil {
		t.Fatal("expected non-nil result for first fetch")
	}
	stableHash1 := hash1.Hashes["skills/stable"]

	// Add an unrelated file and push
	os.WriteFile(filepath.Join(work, "README.md"), []byte("# Readme"), 0644)
	gitRun(t, work, "add", "-A")
	gitRun(t, work, "commit", "-m", "unrelated change")
	gitRun(t, work, "push", "origin", "HEAD")

	hash2 := FetchRemoteTreeHashes("file://"+bare, install.ParseOptions{})
	if hash2 == nil {
		t.Fatal("expected non-nil result for second fetch")
	}
	stableHash2 := hash2.Hashes["skills/stable"]

	if stableHash1 != stableHash2 {
		t.Errorf("tree hash changed despite no changes in skills/stable: %s → %s", stableHash1, stableHash2)
	}
}

func TestRemoteTreesHash(t *testing.T) {
	trees := &RemoteTrees{
		// ls-tree lists each link as well, with an empty hash.
		Hashes: map[string]string{"store/foo": "t1", "skills/plain": "t2", ".agents/skills/foo": "", ".agents/skills/gone": "", "out": ""},
		Links:  map[string]string{".agents/skills/foo": "../../store/foo", ".agents/skills/gone": "../../store/gone", "out": "../x"},
	}
	tests := []struct {
		subdir, want string
		ok           bool
	}{
		{"skills/plain", "t2", true},
		{".agents/skills/foo", "t1", true},
		{".agents/skills/gone", "", false},
		{"out", "", false},
		{"skills/missing", "", false},
	}
	unread := &RemoteTrees{Hashes: trees.Hashes, LinksUnread: map[string]bool{".agents/skills/foo": true}}
	if got, ok := unread.Hash(".agents/skills/foo"); got != "" || !ok {
		t.Errorf("Hash through an unread link = %q, %v; want \"\", true so it compares by commit", got, ok)
	}
	if got, ok := unread.Hash("skills/plain"); got != "t2" || !ok {
		t.Errorf("Hash(skills/plain) with an unread link elsewhere = %q, %v; want t2, true", got, ok)
	}
	for _, tt := range tests {
		if got, ok := trees.Hash(tt.subdir); got != tt.want || ok != tt.ok {
			t.Errorf("Hash(%q) = %q, %v; want %q, %v", tt.subdir, got, ok, tt.want, tt.ok)
		}
	}
}

func TestFetchRemoteTreeHashes_LinkSubdirResolvesToTarget(t *testing.T) {
	dir := t.TempDir()
	work := filepath.Join(dir, "work")
	bare := filepath.Join(dir, "bare.git")

	gitRun(t, "", "init", "--bare", bare)
	gitRun(t, "", "clone", bare, work)
	gitConfig(t, work)

	os.MkdirAll(filepath.Join(work, "store", "foo"), 0755)
	os.MkdirAll(filepath.Join(work, ".agents", "skills"), 0755)
	os.WriteFile(filepath.Join(work, "store", "foo", "SKILL.md"), []byte("# Foo"), 0644)
	if err := os.Symlink(filepath.Join("..", "..", "store", "foo"), filepath.Join(work, ".agents", "skills", "foo")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	gitRun(t, work, "add", "-A")
	gitRun(t, work, "commit", "-m", "publish foo")
	gitRun(t, work, "push", "origin", "HEAD")

	first := FetchRemoteTreeHashes("file://"+bare, install.ParseOptions{})
	if first == nil {
		t.Fatal("expected non-nil result")
	}
	hash, ok := first.Hash(".agents/skills/foo")
	if !ok || len(hash) != 40 || hash != first.Hashes["store/foo"] {
		t.Fatalf("Hash(.agents/skills/foo) = %q, %v; want store/foo's %q", hash, ok, first.Hashes["store/foo"])
	}

	os.WriteFile(filepath.Join(work, "README.md"), []byte("# Readme"), 0644)
	gitRun(t, work, "add", "-A")
	gitRun(t, work, "commit", "-m", "unrelated change")
	gitRun(t, work, "push", "origin", "HEAD")

	second := FetchRemoteTreeHashes("file://"+bare, install.ParseOptions{})
	if second == nil {
		t.Fatal("expected non-nil result")
	}
	if again, _ := second.Hash(".agents/skills/foo"); again != hash {
		t.Errorf("hash through the link changed on an unrelated commit: %s -> %s", hash, again)
	}
}

func TestFetchRemoteTreeHashes_SymlinkBlanksContainingDirs(t *testing.T) {
	dir := t.TempDir()
	work := filepath.Join(dir, "work")
	bare := filepath.Join(dir, "bare.git")

	gitRun(t, "", "init", "--bare", bare)
	gitRun(t, "", "clone", bare, work)
	gitConfig(t, work)

	linked := filepath.Join(work, "skills", "linked")
	plain := filepath.Join(work, "skills", "plain")
	os.MkdirAll(linked, 0755)
	os.MkdirAll(plain, 0755)
	os.MkdirAll(filepath.Join(work, "shared"), 0755)
	os.WriteFile(filepath.Join(linked, "SKILL.md"), []byte("# Linked"), 0644)
	os.WriteFile(filepath.Join(plain, "SKILL.md"), []byte("# Plain"), 0644)
	os.WriteFile(filepath.Join(work, "shared", "ref.md"), []byte("v1"), 0644)
	// A non-ASCII name makes git quote the path unless -z is used.
	if err := os.Symlink(filepath.Join("..", "..", "shared", "ref.md"), filepath.Join(linked, "réf.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	gitRun(t, work, "add", "-A")
	gitRun(t, work, "commit", "-m", "add skills")
	gitRun(t, work, "push", "origin", "HEAD")

	result := FetchRemoteTreeHashes("file://"+bare, install.ParseOptions{})
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	// A blank hash still marks the dir as present, so the skill reads as
	// update_available rather than stale.
	for _, d := range []string{"skills/linked", "skills"} {
		if hash, ok := result.Hashes[d]; !ok || hash != "" {
			t.Errorf("%s: expected present with empty hash, got %q (present=%v)", d, hash, ok)
		}
	}
	if len(result.Hashes["skills/plain"]) != 40 {
		t.Errorf("skills/plain: expected a tree hash, got %q", result.Hashes["skills/plain"])
	}
	// Agents compare a file's blob hash; a symlink cannot be compared.
	if len(result.Hashes["skills/plain/SKILL.md"]) != 40 {
		t.Errorf("skills/plain/SKILL.md: expected a blob hash, got %q", result.Hashes["skills/plain/SKILL.md"])
	}
	if hash, ok := result.Hashes["skills/linked/réf.md"]; !ok || hash != "" {
		t.Errorf("symlink: expected present with empty hash, got %q (present=%v)", hash, ok)
	}
}

// --- test helpers ---

func setupBareRepoWithSubdir(t *testing.T, subdir, filename, content string) string {
	t.Helper()
	dir := t.TempDir()
	work := filepath.Join(dir, "work")
	bare := filepath.Join(dir, "bare.git")

	gitRun(t, "", "init", "--bare", bare)
	gitRun(t, "", "clone", bare, work)
	gitConfig(t, work)

	fullDir := filepath.Join(work, subdir)
	os.MkdirAll(fullDir, 0755)
	os.WriteFile(filepath.Join(fullDir, filename), []byte(content), 0644)
	gitRun(t, work, "add", "-A")
	gitRun(t, work, "commit", "-m", "initial")
	gitRun(t, work, "push", "origin", "HEAD")

	return bare
}

func gitConfig(t *testing.T, dir string) {
	t.Helper()
	gitRun(t, dir, "config", "user.email", "test@test.com")
	gitRun(t, dir, "config", "user.name", "test")
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test",
		"GIT_AUTHOR_EMAIL=test@test.com",
		"GIT_COMMITTER_NAME=test",
		"GIT_COMMITTER_EMAIL=test@test.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %s\n%s", args, err, out)
	}
}

// Git exports GIT_DIR to hooks; `git init --bare` honors it and would turn the
// caller's repository bare (#852).
func TestFetchRemoteTreeHashes_IgnoresCallerGitDir(t *testing.T) {
	remote := setupBareRepoWithSubdir(t, "skills/my-skill", "SKILL.md", "# Test Skill")
	host := filepath.Join(t.TempDir(), "host")
	if out, err := exec.Command("git", "init", "-q", host).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}

	t.Setenv("GIT_DIR", filepath.Join(host, ".git"))
	FetchRemoteTreeHashes("file://"+remote, install.ParseOptions{})

	out, _ := exec.Command("git", "config", "--file", filepath.Join(host, ".git", "config"), "core.bare").Output()
	if string(out) != "false\n" {
		t.Errorf("caller repository core.bare = %q, want false", out)
	}
}

// check lists skills from the tree alone: it must skip what install skips
// (target dot-dirs, what .skillignore hides) or those would all look new.
func TestFetchRemoteTreeHashes_SkillPaths(t *testing.T) {
	orig := install.TargetDotDirs
	install.TargetDotDirs = map[string]bool{".claude": true}
	t.Cleanup(func() { install.TargetDotDirs = orig })

	base := t.TempDir()
	remote := testutil.SetupBareRemoteRepo(t, base)
	skill := "---\nname: s\n---\n"
	testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{
		"skills/a/SKILL.md":         skill,
		"skills/b/SKILL.md":         skill,
		".claude/skills/c/SKILL.md": skill,
		"drafts/d/SKILL.md":         skill,
		".skillignore":              "drafts/\n",
	})
	trees := FetchRemoteTreeHashes("file://"+remote, install.ParseOptions{})
	if trees == nil || !trees.SkillPathsKnown {
		t.Fatalf("trees = %+v, want known skill paths", trees)
	}
	if want := []string{"skills/a", "skills/b"}; !reflect.DeepEqual(trees.SkillPaths, want) {
		t.Errorf("skill paths = %v, want %v", trees.SkillPaths, want)
	}
}

func TestRemoteTrees_HasSkillFile(t *testing.T) {
	trees := &RemoteTrees{
		Hashes: map[string]string{
			"split":                     "t1",
			"split/README.md":           "b1",
			"split/js":                  "t2",
			"split/js/SKILL.md":         "b2",
			".claude/skills/c":          "t3",
			".claude/skills/c/SKILL.md": "b3",
			"dirskill":                  "t4",
			"dirskill/SKILL.md":         "t5",
			"dirskill/SKILL.md/x":       "b4",
			"store/real":                "t6",
			"store/real/SKILL.md":       "b5",
			"store/empty":               "t7",
			"store/empty/README.md":     "b6",
			"link/real":                 "",
			"link/empty":                "",
			"symfile":                   "",
			"symfile/SKILL.md":          "",
			"dangling":                  "",
			"dangling/SKILL.md":         "",
			"shared/GUIDE.md":           "b7",
		},
		DirPaths: map[string]bool{
			"split":             true,
			"split/js":          true,
			".claude/skills/c":  true,
			"dirskill":          true,
			"dirskill/SKILL.md": true,
			"store/real":        true,
			"store/empty":       true,
			"symfile":           true,
			"dangling":          true,
		},
		Links: map[string]string{
			"link/real":         "../store/real",
			"link/empty":        "../store/empty",
			"symfile/SKILL.md":  "../shared/GUIDE.md",
			"dangling/SKILL.md": "../shared/MISSING.md",
		},
		EntriesKnown: true,
	}

	tests := []struct {
		subdir string
		want   bool
	}{
		{"split", false},
		{"/split/", false},
		{"split/js", true},
		{".claude/skills/c", true},
		{"dirskill", false}, // SKILL.md is a directory, not a file
		{"link/real", true},
		{"link/empty", false},
		{"symfile", true},
		{"dangling", false},
		{".", false}, // no root SKILL.md
		{"missing", false},
	}
	for _, tt := range tests {
		if got := trees.HasSkillFile(tt.subdir); got != tt.want {
			t.Errorf("HasSkillFile(%q) = %v, want %v", tt.subdir, got, tt.want)
		}
	}

	// Unknown file entries or unread links must not falsely report stale.
	unknown := &RemoteTrees{Hashes: map[string]string{"split": "t1"}}
	if !unknown.HasSkillFile("split") {
		t.Error("EntriesKnown=false should conservatively return true")
	}
	unread := &RemoteTrees{
		Hashes:       trees.Hashes,
		DirPaths:     trees.DirPaths,
		LinksUnread:  map[string]bool{"symfile/SKILL.md": true},
		EntriesKnown: true,
	}
	if !unread.HasSkillFile("symfile") {
		t.Error("unread link on SKILL.md should conservatively return true")
	}
}

func TestFetchRemoteTreeHashes_SplitSkillFolderBecomesStale(t *testing.T) {
	dir := t.TempDir()
	work := filepath.Join(dir, "work")
	bare := filepath.Join(dir, "bare.git")

	gitRun(t, "", "init", "--bare", bare)
	gitRun(t, "", "clone", bare, work)
	gitConfig(t, work)

	// Initial commit: split/SKILL.md + split/README.md.
	os.MkdirAll(filepath.Join(work, "split"), 0755)
	os.WriteFile(filepath.Join(work, "split", "SKILL.md"), []byte("# Split\n"), 0644)
	os.WriteFile(filepath.Join(work, "split", "README.md"), []byte("docs\n"), 0644)
	gitRun(t, work, "add", "-A")
	gitRun(t, work, "commit", "-m", "initial split skill")
	gitRun(t, work, "push", "origin", "HEAD")

	firstTrees := FetchRemoteTreeHashes("file://"+bare, install.ParseOptions{})
	if firstTrees == nil {
		t.Fatal("expected initial trees")
	}
	if !firstTrees.HasSkillFile("split") {
		t.Fatal("expected initial split/SKILL.md to be found")
	}
	oldTreeHash, ok := firstTrees.Hash("split")
	if !ok || oldTreeHash == "" {
		t.Fatalf("expected tree hash for split, got %q (%v)", oldTreeHash, ok)
	}

	// Upstream splits the skill: split/SKILL.md moves to split/js/SKILL.md,
	// while split/README.md remains in split/.
	os.Remove(filepath.Join(work, "split", "SKILL.md"))
	os.MkdirAll(filepath.Join(work, "split", "js"), 0755)
	os.WriteFile(filepath.Join(work, "split", "js", "SKILL.md"), []byte("# Split JS\n"), 0644)
	gitRun(t, work, "add", "-A")
	gitRun(t, work, "commit", "-m", "split into sub-skill")
	gitRun(t, work, "push", "origin", "HEAD")

	secondTrees := FetchRemoteTreeHashes("file://"+bare, install.ParseOptions{})
	if secondTrees == nil {
		t.Fatal("expected updated trees")
	}
	if _, ok := secondTrees.Hash("split"); !ok {
		t.Fatal("expected split directory to still exist in tree")
	}
	if secondTrees.HasSkillFile("split") {
		t.Error("expected HasSkillFile(split) == false after SKILL.md moved to split/js/")
	}
	if !secondTrees.HasSkillFile("split/js") {
		t.Error("expected HasSkillFile(split/js) == true")
	}
	entry := &install.MetadataEntry{
		Source:   "file://" + bare + "//split",
		RepoURL:  "file://" + bare,
		Subdir:   "split",
		Version:  "old-commit",
		TreeHash: oldTreeHash,
	}
	if got := remoteStatus(entry, "new-commit", secondTrees); got != "stale" {
		t.Errorf("remoteStatus(split) = %q, want stale", got)
	}
}
