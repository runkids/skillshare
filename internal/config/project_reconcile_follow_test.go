package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"skillshare/internal/install"
)

func TestReconcileProjectSkills_KeepsEntriesOfUnavailableSourceLink(t *testing.T) {
	for _, follow := range []bool{true, false} {
		root := t.TempDir()
		skillsDir := filepath.Join(root, ".skillshare", "skills")
		if err := os.MkdirAll(skillsDir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(root, "unmounted"), filepath.Join(skillsDir, "_dev-skills")); err != nil {
			t.Fatal(err)
		}
		cfg := &ProjectConfig{
			Targets:           []ProjectTargetEntry{{Name: "claude"}},
			Skills:            []SkillEntry{{Name: "_dev-skills", Source: "github.com/user/dev-skills"}},
			FollowSourceLinks: follow,
		}
		if err := cfg.Save(root); err != nil {
			t.Fatal(err)
		}
		store := install.NewMetadataStore()
		store.Set("_dev-skills", &install.MetadataEntry{Source: "github.com/user/dev-skills", Tracked: true})

		if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
			t.Fatalf("ReconcileProjectSkills: %v", err)
		}
		// Off, the link is invisible and both entries go, as before; on, the
		// walk knows it missed the link and keeps them.
		if store.Has("_dev-skills") != follow {
			t.Errorf("follow=%v: store entry kept = %v", follow, store.Has("_dev-skills"))
		}
		if kept := len(cfg.Skills) == 1; kept != follow {
			t.Errorf("follow=%v: config skills = %v", follow, cfg.Skills)
		}
	}
}

func TestReconcileSkills_KeepsRecordsBelowAnEmptyFolder(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")
	if err := os.MkdirAll(filepath.Join(skillsDir, "nas"), 0755); err != nil {
		t.Fatal(err)
	}
	record := func() *install.MetadataStore {
		store := install.NewMetadataStore()
		store.Set("nas/one", &install.MetadataEntry{Source: "github.com/user/one", Group: "nas"})
		store.Set("nas/dropped", &install.MetadataEntry{Source: "github.com/user/dropped", Group: "nas", NotInstalled: true})
		store.Set("gone/two", &install.MetadataEntry{Source: "github.com/user/two", Group: "gone"})
		return store
	}
	cfg := &ProjectConfig{Targets: []ProjectTargetEntry{{Name: "claude"}}, Skills: []SkillEntry{
		{Name: "one", Group: "nas", Source: "github.com/user/one"}, {Name: "two", Group: "gone", Source: "github.com/user/two"},
	}}
	if err := cfg.Save(root); err != nil {
		t.Fatal(err)
	}
	project, global := record(), record()
	if err := errors.Join(ReconcileProjectSkills(root, cfg, project, skillsDir), ReconcileGlobalSkills(&Config{Source: skillsDir}, global)); err != nil {
		t.Fatal(err)
	}
	for name, store := range map[string]*install.MetadataStore{"project": project, "global": global} {
		if !store.Has("nas/one") || store.Has("gone/two") {
			t.Errorf("%s: records = %v", name, store.List())
		}
	}
	if project.Has("nas/dropped") {
		t.Error("a record that was never installed and is not in the config stays")
	}
	if len(cfg.Skills) != 1 || cfg.Skills[0].Name != "one" {
		t.Errorf("config skills = %v", cfg.Skills)
	}
}

func TestReconcileSkills_KeepsRecordsBelowAnUnreadableFolder(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("root, and Windows, read directories regardless of mode")
	}
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")
	locked := filepath.Join(skillsDir, "nas")
	if err := os.MkdirAll(filepath.Join(locked, "one"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0755) })
	record := func() *install.MetadataStore {
		store := install.NewMetadataStore()
		store.Set("nas/one", &install.MetadataEntry{Source: "github.com/user/one", Group: "nas"})
		store.Set("gone/two", &install.MetadataEntry{Source: "github.com/user/two", Group: "gone"})
		return store
	}
	cfg := &ProjectConfig{Targets: []ProjectTargetEntry{{Name: "claude"}}, Skills: []SkillEntry{
		{Name: "one", Group: "nas", Source: "github.com/user/one"}, {Name: "two", Group: "gone", Source: "github.com/user/two"},
	}}
	if err := cfg.Save(root); err != nil {
		t.Fatal(err)
	}
	project, global := record(), record()
	if err := errors.Join(ReconcileProjectSkills(root, cfg, project, skillsDir), ReconcileGlobalSkills(&Config{Source: skillsDir}, global)); err != nil {
		t.Fatal(err)
	}
	for name, store := range map[string]*install.MetadataStore{"project": project, "global": global} {
		if !store.Has("nas/one") || store.Has("gone/two") {
			t.Errorf("%s: records = %v", name, store.List())
		}
	}
	if len(cfg.Skills) != 1 || cfg.Skills[0].Name != "one" {
		t.Errorf("config skills = %v", cfg.Skills)
	}
}
