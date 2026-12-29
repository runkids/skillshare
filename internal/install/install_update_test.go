package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestUpdate_LegacyRepoRootOrchestratorMigratesToSkillOnly(t *testing.T) {
	repo := initTestRepo(t)

	if err := os.WriteFile(filepath.Join(repo, "SKILL.md"), []byte("---\nname: OfficeCLI\n---\n# OfficeCLI"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("repo readme"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "src"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "src", "main.py"), []byte("print('officecli')"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "skills", "pptx"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "skills", "pptx", "SKILL.md"), []byte("---\nname: pptx\n---\n# PPTX"), 0644); err != nil {
		t.Fatal(err)
	}
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "add root orchestrator")

	commit, err := getGitCommit(repo)
	if err != nil {
		t.Fatalf("getGitCommit failed: %v", err)
	}

	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "OfficeCLI")
	if err := cloneRepo("file://"+repo, dest, "", true, nil); err != nil {
		t.Fatalf("clone legacy install failed: %v", err)
	}
	if err := WriteMetaToStore(sourceDir, dest, &SkillMeta{
		Source:      "file://" + repo,
		Type:        SourceTypeGitHTTPS.String(),
		InstalledAt: time.Now(),
		RepoURL:     "file://" + repo,
		Version:     "old-commit",
		FileHashes:  map[string]string{"SKILL.md": "sha256:legacy"},
	}); err != nil {
		t.Fatalf("write metadata failed: %v", err)
	}

	source, err := ParseSource("file://" + repo)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	// Another skill installed inside the folder stops the migration, which would delete it.
	const child = "OfficeCLI/mine"
	writeTree(t, sourceDir, map[string]string{child + "/SKILL.md": "mine"})
	store, err := LoadMetadata(sourceDir)
	if err != nil {
		t.Fatal(err)
	}
	store.Set(child, &MetadataEntry{Source: "mine", Type: "local"})
	if err := store.Save(sourceDir); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(source, dest, InstallOptions{Update: true, SourceDir: sourceDir, SkipAudit: true}); err == nil || !strings.Contains(err.Error(), child) {
		t.Fatalf("update = %v, want a refusal naming %s", err, child)
	}
	if err := os.RemoveAll(filepath.Join(sourceDir, child)); err != nil {
		t.Fatal(err)
	}
	writeTree(t, dest, map[string]string{"draft.md": "mine"})
	if _, err := Install(source, dest, InstallOptions{Update: true, SourceDir: sourceDir, SkipAudit: true}); err == nil || !strings.Contains(err.Error(), "uncommitted changes") {
		t.Fatalf("update = %v, want a refusal for the untracked draft", err)
	}
	if err := os.Remove(filepath.Join(dest, "draft.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(source, dest, InstallOptions{Update: true, SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatalf("update failed: %v", err)
	}

	for _, rel := range []string{"SKILL.md"} {
		if _, err := os.Stat(filepath.Join(dest, rel)); err != nil {
			t.Fatalf("expected %s after migration: %v", rel, err)
		}
	}
	for _, rel := range []string{".git", "README.md", filepath.Join("src", "main.py"), filepath.Join("skills", "pptx", "SKILL.md")} {
		if _, err := os.Stat(filepath.Join(dest, rel)); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be removed during migration, err=%v", rel, err)
		}
	}

	store, err = LoadMetadata(sourceDir)
	if err != nil {
		t.Fatalf("LoadMetadata failed: %v", err)
	}
	entry := store.Get("OfficeCLI")
	if entry == nil {
		t.Fatal("expected migrated metadata entry")
	}
	if entry.Version != commit {
		t.Fatalf("expected metadata version %q, got %q", commit, entry.Version)
	}
	if len(entry.FileHashes) != 1 {
		t.Fatalf("expected SKILL.md-only hashes, got %#v", entry.FileHashes)
	}
	if _, ok := entry.FileHashes["SKILL.md"]; !ok {
		t.Fatalf("expected SKILL.md hash, got %#v", entry.FileHashes)
	}
}

func TestUpdate_LocalCollectionRoot_KeepsSkillFileOnly(t *testing.T) {
	testUpdateLocalCollectionRoot(t, false, false)
}

func TestUpdate_LegacyLocalCollectionRoot_KeepsSkillFileOnly(t *testing.T) {
	testUpdateLocalCollectionRoot(t, true, false)
	t.Run("symlink", func(t *testing.T) {
		testUpdateLocalCollectionRoot(t, true, true)
	})
}

// testUpdateLocalCollectionRoot updates the root of a local collection that
// was installed as its SKILL.md alone. legacy drops the recorded layout, as in
// metadata written before the layout was recorded.
func testUpdateLocalCollectionRoot(t *testing.T, legacy, linked bool) {
	t.Helper()
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "repo")
	write := func(rel, body string) {
		p := filepath.Join(repo, rel)
		os.MkdirAll(filepath.Dir(p), 0755)
		os.WriteFile(p, []byte(body), 0644)
	}
	write("SKILL.md", "---\nname: root\n---\n# v1")
	write("README.md", "readme")
	write("skills/child/SKILL.md", "---\nname: child\n---\n# Child")

	if linked {
		alias := filepath.Join(tmp, "alias")
		if err := os.Symlink(repo, alias); err != nil {
			t.Skipf("cannot create directory symlink: %v", err)
		}
		repo = alias
	}

	// The dashboard installs the root of a collection as its SKILL.md alone.
	discovery, err := DiscoverLocal(&Source{Type: SourceTypeLocalPath, Raw: repo, Path: repo, Name: "repo"})
	if err != nil {
		t.Fatal(err)
	}
	sourceDir := filepath.Join(tmp, "dest")
	destPath := filepath.Join(sourceDir, "root")
	for _, skill := range discovery.Skills {
		if skill.Path == "." {
			if _, err := InstallFromDiscovery(discovery, skill, destPath, InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
				t.Fatal(err)
			}
		}
	}

	if legacy {
		store := LoadMetadataOrNew(sourceDir)
		store.GetByPath("root").Layout = ""
		if err := store.Save(sourceDir); err != nil {
			t.Fatal(err)
		}
	}

	write("SKILL.md", "---\nname: root\n---\n# v2")
	source, err := ParseSource(LoadMetadataOrNew(sourceDir).GetByPath("root").Source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Install(source, destPath, InstallOptions{SourceDir: sourceDir, Update: true, SkipAudit: true}); err != nil {
		t.Fatalf("update: %v", err)
	}

	var files []string
	filepath.Walk(destPath, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			rel, _ := filepath.Rel(destPath, path)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if len(files) != 1 || files[0] != "SKILL.md" {
		t.Errorf("updated files = %v, want only SKILL.md", files)
	}
	if got, _ := os.ReadFile(filepath.Join(destPath, "SKILL.md")); !strings.Contains(string(got), "# v2") {
		t.Errorf("SKILL.md was not updated: %s", got)
	}
}

func TestUpdate_LocalWholeDirectory_ChildAddedLater_KeepsOtherFiles(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "pack")
	write := func(rel, body string) {
		p := filepath.Join(src, rel)
		os.MkdirAll(filepath.Dir(p), 0755)
		os.WriteFile(p, []byte(body), 0644)
	}
	write("SKILL.md", "---\nname: pack\n---\n# v1")
	write("README.md", "readme")

	sourceDir := filepath.Join(tmp, "dest")
	destPath := filepath.Join(sourceDir, "pack")
	source := &Source{Type: SourceTypeLocalPath, Raw: src, Path: src, Name: "pack"}
	if _, err := Install(source, destPath, InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}

	// A child skill appears at the source after a whole-directory install.
	write("child/SKILL.md", "---\nname: child\n---\n# Child")
	if _, err := Install(source, destPath, InstallOptions{SourceDir: sourceDir, Update: true, SkipAudit: true}); err != nil {
		t.Fatalf("update: %v", err)
	}

	if _, err := os.Stat(filepath.Join(destPath, "README.md")); err != nil {
		t.Errorf("README.md was removed by the update: %v", err)
	}
}

func TestUpdate_LocalSkillFileOnlySource_ChildAddedLater_CopiesChild(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "pack")
	os.MkdirAll(src, 0755)
	os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("---\nname: pack\n---\n# v1"), 0644)

	sourceDir := filepath.Join(tmp, "dest")
	destPath := filepath.Join(sourceDir, "pack")
	source := &Source{Type: SourceTypeLocalPath, Raw: src, Path: src, Name: "pack"}
	if _, err := Install(source, destPath, InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}

	// The source held only SKILL.md at install time; the install still
	// copied the whole directory, so the update must copy the new child.
	os.MkdirAll(filepath.Join(src, "child"), 0755)
	os.WriteFile(filepath.Join(src, "child", "SKILL.md"), []byte("---\nname: child\n---\n# Child"), 0644)
	if _, err := Install(source, destPath, InstallOptions{SourceDir: sourceDir, Update: true, SkipAudit: true}); err != nil {
		t.Fatalf("update: %v", err)
	}

	if _, err := os.Stat(filepath.Join(destPath, "child", "SKILL.md")); err != nil {
		t.Errorf("child skill was not copied by the update: %v", err)
	}
}

// setupGitSkillWithLocalEdit installs a single-skill git repo, edits its
// SKILL.md locally, then changes SKILL.md upstream so a pull would conflict.
func setupGitSkillWithLocalEdit(t *testing.T) (source *Source, dest, sourceDir string) {
	t.Helper()
	repo := initTestRepo(t)
	write := func(dir, body string) {
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(repo, "---\nname: demo\n---\n# v1\n")
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "v1")

	sourceDir = t.TempDir()
	dest = filepath.Join(sourceDir, "demo")
	if err := cloneRepo("file://"+repo, dest, "", false, nil); err != nil {
		t.Fatalf("clone failed: %v", err)
	}
	write(dest, "---\nname: demo\n---\n# local edit\n")
	write(repo, "---\nname: demo\n---\n# v2\n")
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "v2")

	source, err := ParseSource("file://" + repo)
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	return source, dest, sourceDir
}

func TestUpdate_GitSkillLocalEditErrorNamesFiles(t *testing.T) {
	source, dest, sourceDir := setupGitSkillWithLocalEdit(t)
	_, err := Install(source, dest, InstallOptions{Update: true, Force: true, SourceDir: sourceDir, SkipAudit: true})
	if err == nil || !strings.Contains(err.Error(), "SKILL.md") {
		t.Fatalf("expected the error to name SKILL.md, got %v", err)
	}
}

func TestUpdate_GitSkillReinstallDiscardsLocalEdit(t *testing.T) {
	source, dest, sourceDir := setupGitSkillWithLocalEdit(t)
	if _, err := Install(source, dest, InstallOptions{Update: true, Force: true, Reinstall: true, SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatalf("forced update failed: %v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "SKILL.md")); !strings.Contains(string(got), "# v2") {
		t.Fatalf("SKILL.md = %q, want upstream v2", got)
	}
}

func TestUpdate_GitSkillReinstallKeepsLocalEditWhenFetchFails(t *testing.T) {
	_, dest, sourceDir := setupGitSkillWithLocalEdit(t)
	runGit(t, dest, "remote", "set-url", "origin", "file://"+filepath.Join(t.TempDir(), "gone"))
	source, err := ParseSource("file://" + filepath.Join(t.TempDir(), "gone"))
	if err != nil {
		t.Fatalf("ParseSource failed: %v", err)
	}
	if _, err := Install(source, dest, InstallOptions{Update: true, Force: true, Reinstall: true, SourceDir: sourceDir, SkipAudit: true}); err == nil {
		t.Fatal("expected the update to fail without a reachable remote")
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "SKILL.md")); !strings.Contains(string(got), "# local edit") {
		t.Fatalf("local edit lost after failed update: %q", got)
	}
}

// writeCommit writes SKILL.md (or removes it for an empty body) under rel and commits.
func writeCommit(t *testing.T, repo, rel, body string) {
	t.Helper()
	dir := filepath.Join(repo, rel)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "SKILL.md")
	if body == "" {
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("no skill here\n"), 0644); err != nil {
			t.Fatal(err)
		}
	} else if err := os.WriteFile(file, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "change "+rel)
}

func TestUpdate_RootGitSkillFollowsAnotherBranch(t *testing.T) {
	repo := initTestRepo(t)
	writeCommit(t, repo, ".", "---\nname: demo\n---\n# default\n")
	runGit(t, repo, "branch", "other")
	runGit(t, repo, "checkout", "other")
	writeCommit(t, repo, ".", "---\nname: demo\n---\n# other\n")
	runGit(t, repo, "checkout", "-")
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "demo")
	if err := cloneRepo("file://"+repo, dest, "", false, nil); err != nil {
		t.Fatalf("clone failed: %v", err)
	}
	source, err := ParseSource("file://" + repo)
	if err != nil {
		t.Fatal(err)
	}
	source.Branch = "other"

	if _, err := Install(source, dest, InstallOptions{Update: true, Force: true, SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "SKILL.md")); !strings.Contains(string(got), "# other") {
		t.Fatalf("SKILL.md = %q, want the other branch", got)
	}
}

func TestUpdate_CandidateWithoutSkillFileKeepsTheInstall(t *testing.T) {
	repo := initTestRepo(t)
	writeCommit(t, repo, "skills/foo", "---\nname: foo\n---\n# kept\n")
	runGit(t, repo, "checkout", "-b", "empty")
	writeCommit(t, repo, "skills/foo", "")
	runGit(t, repo, "checkout", "-")
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "foo")
	source, err := ParseSource("file://" + repo + "//skills/foo")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Install(source, dest, InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatalf("install failed: %v", err)
	}
	// An update parses the recorded source again; the install pinned this one's commit.
	if source, err = ParseSource("file://" + repo + "//skills/foo"); err != nil {
		t.Fatal(err)
	}
	source.Branch = "empty"

	if _, err := Install(source, dest, InstallOptions{Update: true, Force: true, SourceDir: sourceDir, SkipAudit: true}); err == nil {
		t.Fatal("expected the update to refuse a version without SKILL.md")
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "SKILL.md")); !strings.Contains(string(got), "# kept") {
		t.Fatalf("SKILL.md = %q, want the installed version kept", got)
	}
}

func TestUpdate_SkillDiscoveredThroughLinkUpdates(t *testing.T) {
	orig := TargetDotDirs
	TargetDotDirs = map[string]bool{".agents": true, ".skillshare": true}
	t.Cleanup(func() { TargetDotDirs = orig })
	repo := initTestRepo(t)
	writeCommit(t, repo, ".skillshare/skills/foo", "---\nname: foo\n---\n# v1\n")
	if err := os.MkdirAll(filepath.Join(repo, ".agents", "skills"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "..", ".skillshare", "skills", "foo"), filepath.Join(repo, ".agents", "skills", "foo")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "publish foo")
	discovery, err := DiscoverFromGitSubdir(&Source{
		Type: SourceTypeGitHTTPS, CloneURL: localFileURL(repo),
		Raw: localFileURL(repo) + "/.agents/skills", Subdir: ".agents/skills", Name: "skills",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer CleanupDiscovery(discovery)
	if len(discovery.Skills) != 1 {
		t.Fatalf("skills = %+v, want foo", discovery.Skills)
	}
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "foo")
	if _, err := InstallFromDiscovery(discovery, discovery.Skills[0], dest, InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatalf("install failed: %v", err)
	}
	if store, err := LoadMetadata(sourceDir); err != nil || store.Get("foo") == nil || store.Get("foo").Subdir != ".agents/skills/foo" {
		t.Fatalf("metadata for foo = %+v, %v; want subdir .agents/skills/foo", store, err)
	}

	writeCommit(t, repo, ".skillshare/skills/foo", "---\nname: foo\n---\n# v2\n")
	update := &Source{
		Type: SourceTypeGitHTTPS, CloneURL: localFileURL(repo),
		Raw: localFileURL(repo) + "/.agents/skills/foo", Subdir: ".agents/skills/foo", Name: "foo",
	}
	if _, err := Install(update, dest, InstallOptions{Update: true, Force: true, SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "SKILL.md")); !strings.Contains(string(got), "# v2") {
		t.Fatalf("SKILL.md = %q, want upstream v2", got)
	}
}

// NoMetadata keeps a skill local to the machine: neither its first install nor
// an update rewrites .metadata.json, which a Git-shared source commits (#1041).
func TestInstall_NoMetadataLeavesTheStoreAlone(t *testing.T) {
	repo := initTestRepo(t)
	writeRepoFile(t, repo, "skills/alpha/SKILL.md", "---\nname: alpha\n---\n# v1\n")
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "v1")

	sourceDir := t.TempDir()
	store := NewMetadataStore()
	store.Set("other", &MetadataEntry{Source: "github.com/acme/other"})
	if err := store.Save(sourceDir); err != nil {
		t.Fatal(err)
	}
	metaPath := filepath.Join(sourceDir, MetadataFileName)
	before, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatal(err)
	}
	source, err := ParseSource("file://" + repo + "//skills/alpha")
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(sourceDir, "alpha")
	opts := InstallOptions{SourceDir: sourceDir, SkipAudit: true, NoMetadata: true}
	if _, err := Install(source, dest, opts); err != nil {
		t.Fatalf("install failed: %v", err)
	}

	writeRepoFile(t, repo, "skills/alpha/SKILL.md", "---\nname: alpha\n---\n# v2\n")
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "v2")
	opts.Update, opts.Force = true, true
	if source, err = ParseSource("file://" + repo + "//skills/alpha"); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(source, dest, opts); err != nil {
		t.Fatalf("update failed: %v", err)
	}

	if got := readSkillFile(t, dest, "SKILL.md"); !strings.Contains(got, "# v2") {
		t.Fatalf("SKILL.md = %q, want upstream v2", got)
	}
	if after, _ := os.ReadFile(metaPath); string(after) != string(before) {
		t.Errorf(".metadata.json changed:\n%s\nwant:\n%s", after, before)
	}
}

func TestUpdate_LegacyTagCheckout(t *testing.T) {
	repo := initTestRepo(t)
	writeTree(t, repo, map[string]string{"SKILL.md": "# Notes", ".gitignore": "private.md\n"})
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "initial")
	runGit(t, repo, "tag", "v1")
	root := t.TempDir()
	dest := filepath.Join(root, "notes")
	url := "file://" + repo
	if err := cloneRepo(url, dest, "v1", true, nil); err != nil {
		t.Fatal(err)
	}
	version, err := getGitCommit(dest)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteMetaToStore(root, dest, &SkillMeta{Source: url, RepoURL: url, Version: version, Branch: "v1"}); err != nil {
		t.Fatal(err)
	}
	opts := InstallOptions{SourceDir: root, Update: true}
	if err := opts.checkReplacement(dest); err != nil {
		t.Errorf("clean tag checkout: %v", err)
	}
	writeTree(t, dest, map[string]string{"private.md": "ignored draft"})
	if err := opts.checkReplacement(dest); err == nil {
		t.Error("accepted an ignored file at the installed commit")
	}
	if err := os.Remove(filepath.Join(dest, "private.md")); err != nil {
		t.Fatal(err)
	}
	writeTree(t, dest, map[string]string{"draft.md": "mine"})
	if err := opts.checkReplacement(dest); err == nil {
		t.Error("accepted an untracked file at the installed commit")
	}
	runGit(t, dest, "add", "draft.md")
	runGit(t, dest, "-c", "user.name=test", "-c", "user.email=test@test.com", "commit", "-m", "local draft")
	if err := opts.checkReplacement(dest); err == nil {
		t.Error("accepted a local commit on detached HEAD")
	}
}
