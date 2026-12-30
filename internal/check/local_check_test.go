package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/utils"
)

// localEntry writes a skill at a fresh local source dir and returns a
// metadata entry whose file hashes match it, as `install <path>` records.
func localEntry(t *testing.T) (*install.MetadataEntry, string) {
	t.Helper()
	src := filepath.Join(t.TempDir(), "my-skill")
	os.MkdirAll(src, 0755)
	os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("# v1"), 0644)

	hashes, err := install.ComputeFileHashes(src)
	if err != nil {
		t.Fatal(err)
	}
	return &install.MetadataEntry{Source: src, Type: "local", FileHashes: hashes}, src
}

func TestLocalSourceStatus_Unchanged(t *testing.T) {
	entry, _ := localEntry(t)

	if status, _ := LocalSourceStatus(entry, ""); status != "up_to_date" {
		t.Errorf("status = %q, want up_to_date", status)
	}
}

func TestLocalSourceStatus_FileChanged(t *testing.T) {
	entry, src := localEntry(t)
	os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("# v2"), 0644)

	if status, _ := LocalSourceStatus(entry, ""); status != "update_available" {
		t.Errorf("status = %q, want update_available", status)
	}
}

func TestLocalSourceStatus_FileAdded(t *testing.T) {
	entry, src := localEntry(t)
	os.WriteFile(filepath.Join(src, "reference.md"), []byte("new"), 0644)

	if status, _ := LocalSourceStatus(entry, ""); status != "update_available" {
		t.Errorf("status = %q, want update_available", status)
	}
}

func TestLocalSourceStatus_SourceMissing(t *testing.T) {
	entry, src := localEntry(t)
	os.RemoveAll(src)

	status, msg := LocalSourceStatus(entry, "")
	if status != "error" || msg == "" {
		t.Errorf("got (%q, %q), want error with a message", status, msg)
	}
}

func TestLocalSourceStatus_NoRecordedHashes(t *testing.T) {
	entry, _ := localEntry(t)
	entry.FileHashes = nil

	if status, _ := LocalSourceStatus(entry, ""); status != "local" {
		t.Errorf("status = %q, want local", status)
	}
}

func TestLocalSourceStatus_NotLocalType(t *testing.T) {
	entry, _ := localEntry(t)
	entry.Type = "github"

	if status, _ := LocalSourceStatus(entry, ""); status != "local" {
		t.Errorf("status = %q, want local", status)
	}
}

func TestLocalSourceStatus_RelativeSourceIsNotCompared(t *testing.T) {
	entry, _ := localEntry(t)
	entry.Source = "./my-skill"

	if status, _ := LocalSourceStatus(entry, ""); status != "local" {
		t.Errorf("status = %q, want local", status)
	}
}

// discoveryInstall installs the root skill of a local directory that also
// contains child skills, the way the dashboard does (DiscoverLocal +
// InstallFromDiscovery). That install copies only the root SKILL.md.
func discoveryInstall(t *testing.T) (repo string, entry *install.MetadataEntry) {
	t.Helper()
	tmp := t.TempDir()
	repo = filepath.Join(tmp, "repo")
	write := func(rel, body string) {
		p := filepath.Join(repo, rel)
		os.MkdirAll(filepath.Dir(p), 0755)
		os.WriteFile(p, []byte(body), 0644)
	}
	write("SKILL.md", "---\nname: root\n---\n# Root")
	write("README.md", "readme")
	write("skills/child/SKILL.md", "---\nname: child\n---\n# Child")

	discovery, err := install.DiscoverLocal(&install.Source{
		Type: install.SourceTypeLocalPath, Raw: repo, Path: repo, Name: "repo",
	})
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(tmp, "dest")
	for _, skill := range discovery.Skills {
		if skill.Path != "." {
			continue
		}
		opts := install.InstallOptions{SourceDir: dest, SkipAudit: true}
		if _, err := install.InstallFromDiscovery(discovery, skill, filepath.Join(dest, "root"), opts); err != nil {
			t.Fatal(err)
		}
	}
	entry = install.LoadMetadataOrNew(dest).GetByPath("root")
	if entry == nil {
		t.Fatal("root skill was not installed")
	}
	return repo, entry
}

func TestLocalSourceStatus_RootOfSkillCollection_UnchangedIsUpToDate(t *testing.T) {
	_, entry := discoveryInstall(t)

	if status, msg := LocalSourceStatus(entry, ""); status != "up_to_date" {
		t.Errorf("status = %q (%s), want up_to_date", status, msg)
	}
}

func TestLocalSourceStatus_RootOfSkillCollection_IgnoresFilesNotInstalled(t *testing.T) {
	repo, entry := discoveryInstall(t)
	os.WriteFile(filepath.Join(repo, "README.md"), []byte("changed"), 0644)
	os.WriteFile(filepath.Join(repo, "skills/child/SKILL.md"), []byte("changed"), 0644)

	if status, _ := LocalSourceStatus(entry, ""); status != "up_to_date" {
		t.Errorf("status = %q, want up_to_date", status)
	}
}

func TestLocalSourceStatus_RootOfSkillCollection_DetectsSkillFileChange(t *testing.T) {
	repo, entry := discoveryInstall(t)
	os.WriteFile(filepath.Join(repo, "SKILL.md"), []byte("changed"), 0644)

	if status, _ := LocalSourceStatus(entry, ""); status != "update_available" {
		t.Errorf("status = %q, want update_available", status)
	}
}

func TestLocalSourceStatus_WholeDirectoryInstall_DetectsChildSkillChange(t *testing.T) {
	src := filepath.Join(t.TempDir(), "pack")
	os.MkdirAll(filepath.Join(src, "child"), 0755)
	os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("# Pack"), 0644)
	os.WriteFile(filepath.Join(src, "child", "SKILL.md"), []byte("# v1"), 0644)
	hashes, _ := install.ComputeFileHashes(src)
	entry := &install.MetadataEntry{Source: src, Type: "local", FileHashes: hashes}

	os.WriteFile(filepath.Join(src, "child", "SKILL.md"), []byte("# v2"), 0644)

	if status, _ := LocalSourceStatus(entry, ""); status != "update_available" {
		t.Errorf("status = %q, want update_available", status)
	}
}

func TestLocalSourceStatus_WholeDirectoryInstall_ChildAddedLater(t *testing.T) {
	entry, src := localEntry(t)
	os.WriteFile(filepath.Join(src, "README.md"), []byte("readme"), 0644)
	entry.FileHashes, _ = install.ComputeFileHashes(src)

	os.MkdirAll(filepath.Join(src, "child"), 0755)
	os.WriteFile(filepath.Join(src, "child", "SKILL.md"), []byte("# Child"), 0644)

	if status, _ := LocalSourceStatus(entry, ""); status != "update_available" {
		t.Errorf("status = %q, want update_available", status)
	}
}

func TestLocalSourceStatus_RelativeSourceResolvesAgainstBaseDir(t *testing.T) {
	entry, src := localEntry(t)
	entry.Source = "./my-skill"
	os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("# v2"), 0644)

	if status, msg := LocalSourceStatus(entry, filepath.Dir(src)); status != "update_available" {
		t.Errorf("status = %q (%s), want update_available", status, msg)
	}
}

func TestLocalSourceStatus_LegacyRootOfSkillCollection_UnchangedIsUpToDate(t *testing.T) {
	_, entry := discoveryInstall(t)
	entry.Layout = "" // entries written before the layout was recorded

	if status, msg := LocalSourceStatus(entry, ""); status != "up_to_date" {
		t.Errorf("status = %q (%s), want up_to_date", status, msg)
	}
}

func TestLocalSourceStatus_SkillFileOnlySource_ChildAddedLater(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "pack")
	os.MkdirAll(src, 0755)
	os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("# Pack"), 0644)
	dest := filepath.Join(tmp, "dest")
	source := &install.Source{Type: install.SourceTypeLocalPath, Raw: src, Path: src, Name: "pack"}
	if _, err := install.Install(source, filepath.Join(dest, "pack"), install.InstallOptions{SourceDir: dest, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}

	// `install <path>` copies the whole directory, so a child skill added
	// later is part of what an update would copy.
	os.MkdirAll(filepath.Join(src, "child"), 0755)
	os.WriteFile(filepath.Join(src, "child", "SKILL.md"), []byte("# Child"), 0644)

	entry := install.LoadMetadataOrNew(dest).GetByPath("pack")
	if status, _ := LocalSourceStatus(entry, ""); status != "update_available" {
		t.Errorf("status = %q, want update_available", status)
	}
}

// A skill picked from a folder is compared like one installed by its own path.
// The skills nested in it, left out of the copy, are not part of it.
func TestLocalSourceStatus_PickedFromFolder(t *testing.T) {
	entry, src := localEntry(t)
	entry.Type, entry.Layout = "local-subdir", install.LayoutDirectory
	os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("# v2"), 0644)

	if status, _ := LocalSourceStatus(entry, ""); status != "update_available" {
		t.Errorf("status = %q, want update_available", status)
	}
	entry.FileHashes, _ = install.ComputeFileHashes(src)
	os.MkdirAll(filepath.Join(src, "inner"), 0o755)
	os.WriteFile(filepath.Join(src, "inner", "SKILL.md"), []byte("# Inner"), 0644)
	for layout, want := range map[string]string{
		install.LayoutOwnFiles: "up_to_date", "": "up_to_date", install.LayoutDirectory: "update_available",
	} {
		entry.Layout = layout
		if status, _ := LocalSourceStatus(entry, ""); status != want {
			t.Errorf("status with a nested skill, layout %q = %q, want %q", layout, status, want)
		}
	}
}

func TestCompareLocalAgentSources(t *testing.T) {
	root := t.TempDir()
	agentsDir := filepath.Join(root, "installed")
	store := install.NewMetadataStore()
	write := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, now := range map[string][2]string{ // the source and the installed file today
		"same": {"v1", "v1"}, "newer": {"v2", "v1"}, "edited": {"v1", "mine"}, "both": {"v2", "mine"}, "gone": {"", "v1"},
	} {
		installed := filepath.Join(agentsDir, name+".md")
		write(installed, "v1")
		hash, err := utils.FileHashFormatted(installed)
		if err != nil {
			t.Fatal(err)
		}
		store.Set(name, &install.MetadataEntry{
			Source: "./pack/" + name + ".md", Kind: install.MetadataKindAgent, Type: "local-subdir",
			Subdir: name + ".md", FileHashes: map[string]string{name + ".md": hash},
		})
		write(installed, now[1])
		if now[0] != "" {
			write(filepath.Join(root, "pack", name+".md"), now[0])
		}
	}
	if err := store.Save(agentsDir); err != nil {
		t.Fatal(err)
	}

	results := CheckAgents(agentsDir, nil)
	CompareLocalAgentSources(results, root)

	want := map[string]string{"same": "up_to_date", "newer": "update_available", "edited": "drifted", "both": "drifted", "gone": "error"}
	if len(results) != len(want) {
		t.Fatalf("checked %d agents, want %d", len(results), len(want))
	}
	for _, r := range results {
		if r.Status != want[r.Name] {
			t.Errorf("%s: status %q, want %q (%s)", r.Name, r.Status, want[r.Name], r.Message)
		}
		if r.Name == "gone" && !strings.HasPrefix(r.Message, "local source not found: ") {
			t.Errorf("gone: message %q does not say that the source is missing", r.Message)
		}
		if r.LocalSourceChanged != (r.Name == "both") {
			t.Errorf("%s: LocalSourceChanged = %v", r.Name, r.LocalSourceChanged)
		}
	}
}
