package install

import "testing"

func TestTargetOverrides_EmptyListSurvivesSave(t *testing.T) {
	dir := t.TempDir()
	store := NewMetadataStore()
	store.SetTargetOverride("_repo/skill", nil)
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}

	targets, ok := LoadMetadataOrNew(dir).TargetOverrides["_repo/skill"]
	if !ok || len(targets) != 0 {
		t.Errorf("want explicit empty override, got %v (present=%v)", targets, ok)
	}
}

func TestRemoveByNames_RemovesRepoTargetOverrides(t *testing.T) {
	store := NewMetadataStore()
	store.SetTargetOverride("_repo/skills/a", []string{"claude"})
	store.SetTargetOverride("_repo-other/b", []string{"cursor"})

	store.RemoveByNames(map[string]bool{"_repo": true})

	if _, ok := store.TargetOverrides["_repo/skills/a"]; ok {
		t.Error("override of the uninstalled repo must be removed")
	}
	if _, ok := store.TargetOverrides["_repo-other/b"]; !ok {
		t.Error("override of a sibling repo with a shared prefix must survive")
	}
}

func TestInstalledTargetsFollowTrashAndRestore(t *testing.T) {
	store := NewMetadataStore()
	store.SetInstalledTargets("pack/alpha", nil)
	store.SetInstalledTargets("pack-other/alpha", []string{"cursor"})
	saved := store.Extract("pack")
	if saved.IsEmpty() {
		t.Fatal("missing installed targets in trash")
	}
	store.RemoveByNames(map[string]bool{"pack": true})
	if _, ok := store.InstalledTargets["pack/alpha"]; ok || len(store.InstalledTargets) != 1 {
		t.Fatalf("unexpected choices after uninstall: %v", store.InstalledTargets)
	}
	store.Merge(saved)
	if got, ok := store.InstalledTargets["pack/alpha"]; !ok || got == nil || len(got) != 0 {
		t.Fatalf("missing explicit all-targets choice after restore: %v", store.InstalledTargets)
	}
}

func TestForgetMissingFolderDropsOnlyItsInstalledTargets(t *testing.T) {
	store := NewMetadataStore()
	store.Set("pack", &MetadataEntry{Source: "org/repo/pack", FileHashes: map[string]string{"alpha/SKILL.md": "hash"}})
	store.Set("pack/other", &MetadataEntry{Source: "org/repo/other"})
	store.SetInstalledTargets("pack/alpha", nil)
	store.SetInstalledTargets("pack/other", []string{"cursor"})
	if !store.ForgetSkillWithoutFolder(t.TempDir(), "pack") {
		t.Fatal("expected missing folder record to be removed")
	}
	if len(store.InstalledTargets) != 1 || len(store.InstalledTargets["pack/other"]) != 1 {
		t.Fatalf("remaining choices = %v", store.InstalledTargets)
	}
}
