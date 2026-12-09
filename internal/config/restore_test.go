package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

// restoreFixture records an advanced tracked repo, a tracked repo that cannot
// be cloned and a plain record whose folder is gone, all missing on disk.
func restoreFixture(t *testing.T) (string, []byte) {
	t.Helper()
	fixture := t.TempDir()
	remote := testutil.SetupBareRemoteRepo(t, fixture)
	testutil.SeedRemoteBranch(t, fixture, remote, "main", map[string]string{"SKILL.md": "---\nname: team\n---\n# Old\n"})
	work := filepath.Join(fixture, "seed-main")
	oldHashes, err := install.ComputeFileHashes(work)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(work, "SKILL.md"), []byte("---\nname: team\n---\n# New\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, work, "add", "SKILL.md")
	testutil.RunGit(t, work, "commit", "-m", "advance")
	testutil.RunGit(t, work, "push", "origin", "HEAD:main")
	dir := t.TempDir()
	store := install.NewMetadataStore()
	store.Set("_team", &install.MetadataEntry{Source: "file://" + filepath.ToSlash(remote), Tracked: true, Branch: "main", FileHashes: oldHashes})
	store.Set("_broken", &install.MetadataEntry{Source: "file:///nonexistent-skillshare-fixture", Tracked: true})
	store.Set("plain", &install.MetadataEntry{Source: work})
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(dir, install.MetadataFileName))
	if err != nil {
		t.Fatal(err)
	}
	return dir, before
}

func TestRestoreTrackedRepos_OnlyTrackedAndWritesNoMetadata(t *testing.T) {
	dir, before := restoreFixture(t)
	ctx := &restoreTestContext{dir: dir}
	result, err := RestoreTrackedRepos(&Config{Source: dir}, ctx, install.InstallOptions{Quiet: true, SkipAudit: true})
	if err != nil || ctx.reconciled || !reflect.DeepEqual(result.InstalledSkills, []string{"_team"}) || !reflect.DeepEqual(result.FailedSkills, []string{"_broken"}) {
		t.Fatalf("restore = %+v, %v (reconciled %v)", result, err, ctx.reconciled)
	}
	if _, err := os.Stat(filepath.Join(dir, "plain")); !os.IsNotExist(err) {
		t.Fatalf("restored a plain record: %v", err)
	}
	if after, err := os.ReadFile(filepath.Join(dir, install.MetadataFileName)); err != nil || string(after) != string(before) {
		t.Fatalf("restore wrote metadata (%v):\n%s", err, after)
	}
}

func TestPreviewTrackedRestore_NamesOnlyTrackedRepos(t *testing.T) {
	dir, before := restoreFixture(t)
	names, legacy, err := PreviewTrackedRestore(&Config{Source: dir})
	if err != nil || legacy || !reflect.DeepEqual(names, []string{"_broken", "_team"}) {
		t.Fatalf("preview = %v, %v, %v", names, legacy, err)
	}
	if after, err := os.ReadFile(filepath.Join(dir, install.MetadataFileName)); err != nil || string(after) != string(before) {
		t.Fatalf("preview wrote metadata: %v", err)
	}
}

func TestPreviewTrackedRestore_ReportsLegacyRegistry(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "registry.yaml"), []byte("skills:\n  - name: _team\n    source: file:///x\n    tracked: true\n"), 0644); err != nil {
		t.Fatal(err)
	}
	names, legacy, err := PreviewTrackedRestore(&Config{Source: dir})
	if err != nil || !legacy || len(names) != 0 {
		t.Fatalf("preview = %v, %v, %v", names, legacy, err)
	}
	if _, err := os.Stat(filepath.Join(dir, install.MetadataFileName)); !os.IsNotExist(err) {
		t.Fatal("preview migrated the legacy registry")
	}
}

type restoreTestContext struct {
	install.InstallContext
	dir        string
	reconciled bool
}

func (c *restoreTestContext) SourcePath() string          { return c.dir }
func (c *restoreTestContext) Reconcile() error            { c.reconciled = true; return nil }
func (*restoreTestContext) Mode() string                  { return "global" }
func (*restoreTestContext) GitLabHosts() []string         { return nil }
func (*restoreTestContext) AzureHosts() []string          { return nil }
func (*restoreTestContext) CNBHosts() []string            { return nil }
func (*restoreTestContext) GiteaHosts() []string          { return nil }
func (*restoreTestContext) PostInstallSkill(string) error { return nil }
