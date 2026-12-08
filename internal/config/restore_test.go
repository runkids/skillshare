package config

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/install"
)

type restoreTestContext struct {
	install.InstallContext
	dir        string
	store      *install.MetadataStore
	reconciled bool
}

func (c *restoreTestContext) SourcePath() string { return c.dir }
func (c *restoreTestContext) ConfigSkills() []install.SkillEntryDTO {
	return install.MetadataSkillEntries(c.store)
}
func (c *restoreTestContext) Reconcile() error            { c.reconciled = true; return nil }
func (*restoreTestContext) Mode() string                  { return "global" }
func (*restoreTestContext) GitLabHosts() []string         { return nil }
func (*restoreTestContext) AzureHosts() []string          { return nil }
func (*restoreTestContext) CNBHosts() []string            { return nil }
func (*restoreTestContext) GiteaHosts() []string          { return nil }
func (*restoreTestContext) PostInstallSkill(string) error { return nil }

func TestRestoreGlobalSkills_FailedRecordSurvives(t *testing.T) {
	dir := t.TempDir()
	store := install.NewMetadataStore()
	store.Set("present", &install.MetadataEntry{Source: "invalid"})
	store.Set("missing", &install.MetadataEntry{Source: "file:///missing-skillshare-test"})
	fixture := t.TempDir()
	if err := os.WriteFile(filepath.Join(fixture, "SKILL.md"), []byte("---\nname: good\n---\n# Good\n"), 0644); err != nil {
		t.Fatal(err)
	}
	store.Set("good", &install.MetadataEntry{Source: fixture})
	if err := os.Mkdir(filepath.Join(dir, "present"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	ctx := &restoreTestContext{dir: dir, store: store}
	result, err := RestoreGlobalSkills(&Config{Source: dir}, ctx, store, install.InstallOptions{Quiet: true})
	if err != nil {
		t.Fatal(err)
	}
	if ctx.reconciled || result.Skipped != 0 || len(result.Failures) != 1 || len(result.InstalledSkills) != 1 {
		t.Fatalf("reconciled=%v result=%+v", ctx.reconciled, result)
	}
	loaded, err := install.LoadMetadata(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Has("missing") {
		t.Fatal("failed record pruned")
	}
}

func TestRestoreGlobalSkills_PreviewMovedWithoutSaving(t *testing.T) {
	dir := t.TempDir()
	moved := filepath.Join(dir, "new", "demo")
	if err := os.MkdirAll(moved, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moved, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hashes, err := install.ComputeFileHashes(moved)
	if err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("old/demo", &install.MetadataEntry{Source: "github.com/user/repo/demo", Group: "old", FileHashes: hashes})
	store.Set("bad", &install.MetadataEntry{Source: "file:///missing-skillshare-test"})
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(dir, install.MetadataFileName))
	if err != nil {
		t.Fatal(err)
	}
	ctx := &restoreTestContext{dir: dir, store: store}
	missing, err := MissingGlobalSkills(&Config{Source: dir}, ctx, store)
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 1 || missing[0].FullName() != "bad" {
		t.Fatalf("missing = %+v", missing)
	}
	after, err := os.ReadFile(filepath.Join(dir, install.MetadataFileName))
	if err != nil || string(after) != string(before) {
		t.Fatalf("preview wrote metadata: %v", err)
	}
}
