package sync

import (
	"path/filepath"
	"reflect"
	"testing"

	"skillshare/internal/install"
)

// setupTrackedSkills creates a tracked-repo skill and a regular skill, both
// targeting cursor in frontmatter, plus the given overrides in .metadata.json.
func setupTrackedSkills(t *testing.T, overrides map[string][]string) string {
	t.Helper()
	src := t.TempDir()
	markTrackedRepo(t, src, "_repo")
	fm := "---\nname: s\nmetadata:\n  targets:\n    - cursor\n---\n# s"
	writeSkillMD(t, filepath.Join(src, "_repo", "skills", "tracked"), fm)
	writeSkillMD(t, filepath.Join(src, "local"), fm)
	if overrides != nil {
		store := install.NewMetadataStore()
		for rel, targets := range overrides {
			store.SetTargetOverride(rel, targets)
		}
		if err := store.Save(src); err != nil {
			t.Fatal(err)
		}
	}
	return src
}

func discoveredTargets(t *testing.T, src string) map[string][]string {
	t.Helper()
	skills, err := DiscoverSourceSkills(src)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, s := range skills {
		got[s.RelPath] = s.Targets
	}
	return got
}

func TestDiscover_TargetOverrideReplacesTrackedFrontmatter(t *testing.T) {
	src := setupTrackedSkills(t, map[string][]string{
		"_repo/skills/tracked": {"claude"},
		"_draft":               {"claude"},
	})

	writeSkillMD(t, filepath.Join(src, "_draft"), "# draft")
	got := discoveredTargets(t, src)
	if !reflect.DeepEqual(got["_repo/skills/tracked"], []string{"claude"}) {
		t.Errorf("tracked skill: want [claude], got %v", got["_repo/skills/tracked"])
	}
	if !reflect.DeepEqual(got["_draft"], []string{"claude"}) {
		t.Errorf("formerly tracked skill: want [claude], got %v", got["_draft"])
	}
}

func TestDiscover_InstalledTargetsOverrideLegacyUnderscoreChoice(t *testing.T) {
	src := t.TempDir()
	store := install.NewMetadataStore()
	for _, name := range []string{"_drafts/one", "_drafts/all"} {
		writeSkillMD(t, filepath.Join(src, name), "# draft")
		store.SetTargetOverride(name, []string{"claude"})
	}
	store.SetInstalledTargets("_drafts/one", []string{"cursor"})
	store.SetInstalledTargets("_drafts/all", nil)
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}
	got := discoveredTargets(t, src)
	if len(got) != 2 || !reflect.DeepEqual(got["_drafts/one"], []string{"cursor"}) || got["_drafts/all"] != nil {
		t.Fatalf("unexpected targets: %v", got)
	}
}

func TestDiscover_EmptyTargetOverrideMeansAllTargets(t *testing.T) {
	src := setupTrackedSkills(t, map[string][]string{"_repo/skills/tracked": nil})

	if got := discoveredTargets(t, src)["_repo/skills/tracked"]; got != nil {
		t.Errorf("tracked skill: want nil (all targets), got %v", got)
	}
}

func TestDiscover_NoTargetOverrideUsesFrontmatter(t *testing.T) {
	src := setupTrackedSkills(t, nil)

	if got := discoveredTargets(t, src)["_repo/skills/tracked"]; !reflect.DeepEqual(got, []string{"cursor"}) {
		t.Errorf("tracked skill: want [cursor], got %v", got)
	}
}

func TestDiscover_TargetOverrideIgnoredForRegularSkill(t *testing.T) {
	src := setupTrackedSkills(t, map[string][]string{"local": {"claude"}})

	if got := discoveredTargets(t, src)["local"]; !reflect.DeepEqual(got, []string{"cursor"}) {
		t.Errorf("regular skill: want frontmatter [cursor], got %v", got)
	}
}

func TestDiscover_TargetOverrideAppliesToInstalledSkill(t *testing.T) {
	src := t.TempDir()
	fm := "---\nname: notes\nmetadata:\n  targets:\n    - claude\n---\n# notes"
	writeSkillMD(t, filepath.Join(src, "notes"), fm)
	writeSkillMD(t, filepath.Join(src, "pinned"), fm)
	writeSkillMD(t, filepath.Join(src, "pack", "alpha"), fm)

	store := install.NewMetadataStore()
	store.Set("notes", &install.MetadataEntry{Source: "org/repo/notes"})
	store.Set("pinned", &install.MetadataEntry{Source: "org/repo/pinned"})
	store.Set("pack", &install.MetadataEntry{
		Source:     "org/repo/pack",
		FileHashes: map[string]string{"alpha/SKILL.md": "sha256:abc"},
	})
	store.SetInstalledTargets("notes", nil)
	store.SetInstalledTargets("pinned", []string{"cursor"})
	store.SetInstalledTargets("pack/alpha", nil)
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}

	got := discoveredTargets(t, src)
	if got["notes"] != nil {
		t.Errorf("installed skill with empty override: want nil (all targets), got %v", got["notes"])
	}
	if !reflect.DeepEqual(got["pinned"], []string{"cursor"}) {
		t.Errorf("installed skill with target override: want [cursor], got %v", got["pinned"])
	}
	if got["pack/alpha"] != nil {
		t.Errorf("folder-install skill with empty override: want nil (all targets), got %v", got["pack/alpha"])
	}
}

func TestDiscover_TargetsSurviveLeavingInstall(t *testing.T) {
	src := t.TempDir()
	fm := "---\nname: example\nmetadata:\n  targets: [claude]\n---\n"
	writeSkillMD(t, filepath.Join(src, "skillshare"), fm)
	writeSkillMD(t, filepath.Join(src, "other", "alpha"), fm)
	store := install.NewMetadataStore()
	store.Set("skillshare", &install.MetadataEntry{Source: "org/repo/skillshare"})
	store.Set("pack", &install.MetadataEntry{Source: "org/repo/pack", FileHashes: map[string]string{"alpha/SKILL.md": "sha256:abc"}})
	store.SetInstalledTargets("skillshare", []string{"cursor"})
	store.SetInstalledTargets("pack/alpha", []string{"cursor"})
	store.ForgetEntry("skillshare")
	store.MovePath("pack/alpha", "other/alpha")
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}
	got := discoveredTargets(t, src)
	for _, rel := range []string{"skillshare", "other/alpha"} {
		if !reflect.DeepEqual(got[rel], []string{"cursor"}) {
			t.Errorf("%s: got %v, want [cursor]", rel, got[rel])
		}
	}
}
