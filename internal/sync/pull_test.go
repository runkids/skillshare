package sync

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/sourcewalk"
)

func TestFindLocalSkills_NestedFolders(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")
	for _, path := range []string{"mlops/axolotl", "devops/k8s", "top", "top/child", ".hidden/notes", "devops/draft", "managed/child"} {
		writeAnalyzeSkill(t, tgt, path, path)
	}
	writeFile(t, filepath.Join(src, ".skillignore"), "devops__draft\n")
	if err := WriteManifest(tgt, &Manifest{Managed: map[string]string{"axolotl": "abc", "managed": "def"}}); err != nil {
		t.Fatal(err)
	}

	skills, err := FindLocalSkills(tgt, src, "copy")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, skill := range skills {
		names = append(names, skill.Name)
	}
	if !slices.Equal(names, []string{"devops__k8s", "mlops__axolotl", "top"}) {
		t.Fatalf("unexpected local skills: %v", names)
	}
}

func TestFindLocalSkills_EmptyTarget(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")
	os.MkdirAll(src, 0755)
	os.MkdirAll(tgt, 0755)

	skills, err := FindLocalSkills(tgt, src, "merge")
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 0 {
		t.Errorf("expected 0 skills in empty target, got %d", len(skills))
	}
}

func TestFindLocalSkills_SymlinkTarget(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")
	os.MkdirAll(src, 0755)

	// Target is symlink to source — symlink mode, no local skills
	if err := os.Symlink(src, tgt); err != nil {
		t.Fatal(err)
	}

	skills, err := FindLocalSkills(tgt, src, "symlink")
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 0 {
		t.Errorf("expected 0 skills for symlink target, got %d", len(skills))
	}
}

func TestFindLocalSkills_MergeMode(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")
	skillSrc := filepath.Join(src, "synced")

	os.MkdirAll(skillSrc, 0755)
	os.MkdirAll(tgt, 0755)

	// One symlinked skill (from sync)
	if err := os.Symlink(skillSrc, filepath.Join(tgt, "synced")); err != nil {
		t.Fatal(err)
	}
	// One local skill (user-created)
	localSkill := filepath.Join(tgt, "my-local")
	os.MkdirAll(localSkill, 0755)
	os.WriteFile(filepath.Join(localSkill, "SKILL.md"), []byte("local skill"), 0644)

	skills, err := FindLocalSkills(tgt, src, "merge")
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 {
		t.Fatalf("expected 1 local skill, got %d", len(skills))
	}
	if skills[0].Name != "my-local" {
		t.Errorf("expected local skill name 'my-local', got %q", skills[0].Name)
	}
}

func TestFindLocalSkills_SkipsCopyManaged(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")

	os.MkdirAll(src, 0755)
	os.MkdirAll(tgt, 0755)

	// Create a copy-mode managed skill
	managedSkill := filepath.Join(tgt, "managed")
	os.MkdirAll(managedSkill, 0755)
	os.WriteFile(filepath.Join(managedSkill, "SKILL.md"), []byte("managed"), 0644)

	// Write manifest marking it as managed
	m := &Manifest{Managed: map[string]string{"managed": "abc123"}}
	if err := WriteManifest(tgt, m); err != nil {
		t.Fatal(err)
	}

	// Also create a truly local skill
	localSkill := filepath.Join(tgt, "local-only")
	os.MkdirAll(localSkill, 0755)
	os.WriteFile(filepath.Join(localSkill, "SKILL.md"), []byte("local skill"), 0644)

	skills, err := FindLocalSkills(tgt, src, "copy")
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 {
		t.Fatalf("expected 1 local skill (skipping managed), got %d", len(skills))
	}
	if skills[0].Name != "local-only" {
		t.Errorf("expected 'local-only', got %q", skills[0].Name)
	}
}

func TestFindLocalSkills_CopyToMergeSwitch(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")

	os.MkdirAll(src, 0755)
	os.MkdirAll(tgt, 0755)

	// Simulate: skills were synced in copy mode, manifest still has them
	copiedSkill := filepath.Join(tgt, "copied")
	os.MkdirAll(copiedSkill, 0755)
	os.WriteFile(filepath.Join(copiedSkill, "SKILL.md"), []byte("copied"), 0644)

	m := &Manifest{Managed: map[string]string{"copied": "abc123"}}
	if err := WriteManifest(tgt, m); err != nil {
		t.Fatal(err)
	}

	// Mode changed to merge — stale manifest entries should be ignored
	skills, err := FindLocalSkills(tgt, src, "merge")
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 {
		t.Fatalf("expected 1 skill after copy→merge switch, got %d", len(skills))
	}
	if skills[0].Name != "copied" {
		t.Errorf("expected 'copied', got %q", skills[0].Name)
	}
}

func TestFindLocalSkills_EmptyModePassedDirectly(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")

	os.MkdirAll(src, 0755)
	os.MkdirAll(tgt, 0755)

	// Physical dir with copy-mode manifest
	os.MkdirAll(filepath.Join(tgt, "skill-a"), 0755)
	os.WriteFile(filepath.Join(tgt, "skill-a", "SKILL.md"), []byte("a"), 0644)
	m := &Manifest{Managed: map[string]string{"skill-a": "abc123"}}
	if err := WriteManifest(tgt, m); err != nil {
		t.Fatal(err)
	}

	// Empty mode means the caller didn't resolve the global default.
	// FindLocalSkills treats "" as non-copy, so manifest is ignored.
	// Callers are responsible for resolving "" → global mode before calling.
	skills, err := FindLocalSkills(tgt, src, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 {
		t.Fatalf("expected 1 skill with raw empty mode, got %d", len(skills))
	}
}

func TestPullSkill_NewSkill(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")

	os.MkdirAll(src, 0755)
	localSkill := filepath.Join(tgt, "my-skill")
	os.MkdirAll(localSkill, 0755)
	os.WriteFile(filepath.Join(localSkill, "SKILL.md"), []byte("# My Skill"), 0644)

	skill := LocalSkillInfo{
		Name: "my-skill",
		Path: localSkill,
	}

	if err := PullSkill(skill, src, false); err != nil {
		t.Fatal(err)
	}

	// Verify skill was copied to source
	if _, err := os.Stat(filepath.Join(src, "my-skill", "SKILL.md")); err != nil {
		t.Error("expected SKILL.md to exist in source after pull")
	}
}

func TestPullSkill_NestedDirectories(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")

	os.MkdirAll(src, 0755)

	// Create a skill with nested subdirectories in the target
	localSkill := filepath.Join(tgt, "my-skill")
	os.MkdirAll(filepath.Join(localSkill, "prompts"), 0755)
	os.MkdirAll(filepath.Join(localSkill, "templates", "react"), 0755)
	os.WriteFile(filepath.Join(localSkill, "SKILL.md"), []byte("# My Skill"), 0644)
	os.WriteFile(filepath.Join(localSkill, "prompts", "default.md"), []byte("prompt content"), 0644)
	os.WriteFile(filepath.Join(localSkill, "templates", "base.md"), []byte("base template"), 0644)
	os.WriteFile(filepath.Join(localSkill, "templates", "react", "component.md"), []byte("react template"), 0644)

	skill := LocalSkillInfo{
		Name: "my-skill",
		Path: localSkill,
	}

	if err := PullSkill(skill, src, false); err != nil {
		t.Fatal(err)
	}

	// Verify ALL files were copied, including nested ones
	checks := []struct {
		path string
		want string
	}{
		{"my-skill/SKILL.md", "# My Skill"},
		{"my-skill/prompts/default.md", "prompt content"},
		{"my-skill/templates/base.md", "base template"},
		{"my-skill/templates/react/component.md", "react template"},
	}
	for _, c := range checks {
		data, err := os.ReadFile(filepath.Join(src, c.path))
		if err != nil {
			t.Errorf("expected %s to exist in source after pull: %v", c.path, err)
			continue
		}
		if string(data) != c.want {
			t.Errorf("%s: got %q, want %q", c.path, string(data), c.want)
		}
	}
}

func TestPullSkill_GitRepoSkipsGit(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")

	os.MkdirAll(src, 0755)

	// Simulate a git-cloned repo in the target (like superpowers)
	localSkill := filepath.Join(tgt, "superpowers")
	os.MkdirAll(filepath.Join(localSkill, ".git", "objects"), 0755)
	os.MkdirAll(filepath.Join(localSkill, "agents", "brainstorming"), 0755)
	os.MkdirAll(filepath.Join(localSkill, "commands", "commit"), 0755)
	os.MkdirAll(filepath.Join(localSkill, "docs"), 0755)

	// .git files
	os.WriteFile(filepath.Join(localSkill, ".git", "HEAD"), []byte("ref: refs/heads/main"), 0644)
	os.WriteFile(filepath.Join(localSkill, ".git", "config"), []byte("[core]"), 0644)

	// Skill files
	os.WriteFile(filepath.Join(localSkill, "agents", "brainstorming", "SKILL.md"), []byte("# Brainstorming"), 0644)
	os.WriteFile(filepath.Join(localSkill, "commands", "commit", "SKILL.md"), []byte("# Commit"), 0644)
	os.WriteFile(filepath.Join(localSkill, "docs", "README.md"), []byte("# Docs"), 0644)
	os.WriteFile(filepath.Join(localSkill, "gemini-extension.js"), []byte("// ext"), 0644)

	skill := LocalSkillInfo{
		Name: "superpowers",
		Path: localSkill,
	}

	if err := PullSkill(skill, src, false); err != nil {
		t.Fatal(err)
	}

	// Verify skill files were copied
	checks := []struct {
		path string
		want string
	}{
		{"superpowers/agents/brainstorming/SKILL.md", "# Brainstorming"},
		{"superpowers/commands/commit/SKILL.md", "# Commit"},
		{"superpowers/docs/README.md", "# Docs"},
		{"superpowers/gemini-extension.js", "// ext"},
	}
	for _, c := range checks {
		data, err := os.ReadFile(filepath.Join(src, c.path))
		if err != nil {
			t.Errorf("expected %s to exist in source after pull: %v", c.path, err)
			continue
		}
		if string(data) != c.want {
			t.Errorf("%s: got %q, want %q", c.path, string(data), c.want)
		}
	}

	// Verify .git was NOT copied
	if _, err := os.Stat(filepath.Join(src, "superpowers", ".git")); !os.IsNotExist(err) {
		t.Error(".git directory should NOT be copied to source")
	}
}

func TestPullSkill_AlreadyExists(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")

	// Skill exists in both source and target
	os.MkdirAll(filepath.Join(src, "my-skill"), 0755)
	localSkill := filepath.Join(tgt, "my-skill")
	os.MkdirAll(localSkill, 0755)

	skill := LocalSkillInfo{
		Name: "my-skill",
		Path: localSkill,
	}

	err := PullSkill(skill, src, false)
	if err == nil {
		t.Error("expected error when skill already exists")
	}
}

func TestPullSkill_ForceOverwrite(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")

	// Skill exists in source with old content
	os.MkdirAll(filepath.Join(src, "my-skill"), 0755)
	os.WriteFile(filepath.Join(src, "my-skill", "SKILL.md"), []byte("old"), 0644)

	// Skill in target with new content
	localSkill := filepath.Join(tgt, "my-skill")
	os.MkdirAll(localSkill, 0755)
	os.WriteFile(filepath.Join(localSkill, "SKILL.md"), []byte("new"), 0644)

	skill := LocalSkillInfo{
		Name: "my-skill",
		Path: localSkill,
	}

	if err := PullSkill(skill, src, true); err != nil {
		t.Fatal(err)
	}

	// Verify source was overwritten with target content
	data, err := os.ReadFile(filepath.Join(src, "my-skill", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "new" {
		t.Errorf("expected 'new' content after force pull, got %q", string(data))
	}
}

func TestFindLocalSkills_SkipsDirWithoutSkillMd(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "source")
	tgt := filepath.Join(tmp, "target")
	os.MkdirAll(src, 0755)
	os.MkdirAll(filepath.Join(tgt, "scratch-dir"), 0755)
	os.MkdirAll(filepath.Join(tgt, "dir-named-skill-md", "SKILL.md"), 0755)
	os.MkdirAll(filepath.Join(tgt, "my-local"), 0755)
	os.WriteFile(filepath.Join(tgt, "my-local", "SKILL.md"), []byte("local skill"), 0644)

	skills, err := FindLocalSkills(tgt, src, "merge")
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 1 || skills[0].Name != "my-local" {
		t.Fatalf("expected only my-local, got %+v", skills)
	}
}

func TestHasSkillFile_RejectsDirectoryNamedSkillMd(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "SKILL.md"), 0755); err != nil {
		t.Fatal(err)
	}
	if HasSkillFile(dir) {
		t.Error("a directory named SKILL.md is not a skill file")
	}
}

// A dotfiles-style source link makes the source path a symlink to the real
// directory the target also points at. Discovery must compare directory
// identity, not spellings, or collect previews the source skills as local
// additions and --force then removes them (issue #1487).
func TestFindLocalSkills_SourceIsSymlinkToTargetDir(t *testing.T) {
	tmp := t.TempDir()
	real := filepath.Join(tmp, "dot")
	skill := filepath.Join(real, "notes")
	os.MkdirAll(skill, 0755)
	os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("notes"), 0644)

	src := filepath.Join(tmp, "source")
	if err := os.Symlink(real, src); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	tgt := filepath.Join(tmp, "target")
	if err := os.Symlink(real, tgt); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	skills, err := FindLocalSkills(tgt, src, "symlink")
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 0 {
		t.Fatalf("expected no local skills when target and source are one directory, got %+v", skills)
	}
}

// Even if discovery hands PullSkill a skill whose path is the destination
// itself (through a source symlink), --force must refuse instead of
// removing its own input before copying.
func TestPullSkill_ForceRefusesSelfCopy(t *testing.T) {
	tmp := t.TempDir()
	real := filepath.Join(tmp, "dot")
	skill := filepath.Join(real, "notes")
	os.MkdirAll(skill, 0755)
	os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("original"), 0644)

	src := filepath.Join(tmp, "source")
	if err := os.Symlink(real, src); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	err := PullSkill(LocalSkillInfo{Name: "notes", Path: skill}, src, true)
	if err == nil {
		t.Fatal("expected PullSkill to refuse copying a skill onto itself")
	}
	data, readErr := os.ReadFile(filepath.Join(skill, "SKILL.md"))
	if readErr != nil {
		t.Fatalf("original skill was removed: %v", readErr)
	}
	if string(data) != "original" {
		t.Errorf("expected original content preserved, got %q", string(data))
	}
}

// The agent half of collect has the same shape: PullAgent removes the
// destination before reading the input, so a self-copy deletes the agent.
func TestPullAgent_ForceRefusesSelfCopy(t *testing.T) {
	tmp := t.TempDir()
	real := filepath.Join(tmp, "dot")
	os.MkdirAll(real, 0755)
	agentPath := filepath.Join(real, "review.md")
	os.WriteFile(agentPath, []byte("original"), 0644)

	src := filepath.Join(tmp, "source")
	if err := os.Symlink(real, src); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	err := PullAgent(LocalAgentInfo{Name: "review.md", Path: agentPath}, src, true)
	if err == nil {
		t.Fatal("expected PullAgent to refuse copying an agent onto itself")
	}
	data, readErr := os.ReadFile(agentPath)
	if readErr != nil {
		t.Fatalf("original agent was removed: %v", readErr)
	}
	if string(data) != "original" {
		t.Errorf("expected original content preserved, got %q", string(data))
	}
}

// brokenSkill is a local skill whose copy fails partway: SKILL.md is copied
// before the walk reaches the dangling link.
func brokenSkill(t *testing.T) LocalSkillInfo {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "notes")
	os.MkdirAll(dir, 0755)
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("new"), 0644)
	if err := os.Symlink("missing.md", filepath.Join(dir, "reference.md")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	return LocalSkillInfo{Name: "notes", Path: dir}
}

func assertOnlyEntries(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if !slices.Equal(got, want) {
		t.Errorf("entries of %s = %v, want %v", dir, got, want)
	}
}

// A partial copy left in the source would make every retry skip the skill as
// already there (#1487).
func TestPullSkill_FailedCopyLeavesSourceFree(t *testing.T) {
	src := t.TempDir()
	if err := PullSkill(brokenSkill(t), src, false); err == nil {
		t.Fatal("expected the copy to fail")
	}
	assertOnlyEntries(t, src)
}

func TestPullSkill_FailedForceKeepsExisting(t *testing.T) {
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "notes"), 0755)
	os.WriteFile(filepath.Join(src, "notes", "SKILL.md"), []byte("old"), 0644)

	if err := PullSkill(brokenSkill(t), src, true); err == nil {
		t.Fatal("expected the copy to fail")
	}
	if data, _ := os.ReadFile(filepath.Join(src, "notes", "SKILL.md")); string(data) != "old" {
		t.Errorf("existing skill = %q, want it untouched", data)
	}
	assertOnlyEntries(t, src, "notes")
}

// --force replaces a link the source does not follow, never what it points at.
func TestPullSkill_ForceReplacesLinkNotItsTarget(t *testing.T) {
	src, linked, local := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "notes")
	os.WriteFile(filepath.Join(linked, "SKILL.md"), []byte("linked"), 0644)
	if err := os.Symlink(linked, filepath.Join(src, "notes")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	os.MkdirAll(local, 0755)
	os.WriteFile(filepath.Join(local, "SKILL.md"), []byte("new"), 0644)

	if err := PullSkill(LocalSkillInfo{Name: "notes", Path: local}, src, true); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(src, "notes", "SKILL.md")); string(data) != "new" {
		t.Errorf("collected skill = %q, want new", data)
	}
	if data, _ := os.ReadFile(filepath.Join(linked, "SKILL.md")); string(data) != "linked" {
		t.Errorf("link target = %q, want it untouched", data)
	}
	assertOnlyEntries(t, src, "notes")
}

func TestPullAgent_FailedForceKeepsExisting(t *testing.T) {
	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "tutor.md"), []byte("old"), 0644)

	gone := LocalAgentInfo{Name: "tutor.md", Path: filepath.Join(t.TempDir(), "tutor.md")}
	if err := PullAgent(gone, src, true); err == nil {
		t.Fatal("expected an unreadable agent to fail")
	}
	if data, _ := os.ReadFile(filepath.Join(src, "tutor.md")); string(data) != "old" {
		t.Errorf("existing agent = %q, want it untouched", data)
	}
}

func TestFindLocal_FileInPlaceOfTargetIsAnError(t *testing.T) {
	file := filepath.Join(t.TempDir(), "target")
	os.WriteFile(file, nil, 0644)
	if _, err := FindLocalSkills(file, t.TempDir(), "merge"); err == nil {
		t.Error("FindLocalSkills: expected an error")
	}
	if _, err := FindLocalAgents(file, t.TempDir()); err == nil {
		t.Error("FindLocalAgents: expected an error")
	}
}

func TestPullAgent_ForceReplacesDanglingLink(t *testing.T) {
	src, outside := t.TempDir(), filepath.Join(t.TempDir(), "gone.md")
	if err := os.Symlink(outside, filepath.Join(src, "tutor.md")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	local := filepath.Join(t.TempDir(), "tutor.md")
	os.WriteFile(local, []byte("new"), 0644)

	if err := PullAgent(LocalAgentInfo{Name: "tutor.md", Path: local}, src, true); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(src, "tutor.md")); string(data) != "new" {
		t.Errorf("collected agent = %q, want new", data)
	}
	if _, err := os.Lstat(outside); err == nil {
		t.Error("the agent was written through the link, outside the source")
	}
}

func TestPullSkill_ForceReplacesDanglingLink(t *testing.T) {
	src := t.TempDir()
	if err := os.Symlink(filepath.Join(t.TempDir(), "gone"), filepath.Join(src, "notes")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	local := filepath.Join(t.TempDir(), "notes")
	os.MkdirAll(local, 0755)
	os.WriteFile(filepath.Join(local, "SKILL.md"), []byte("new"), 0644)

	if err := PullSkill(LocalSkillInfo{Name: "notes", Path: local}, src, true); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(src, "notes", "SKILL.md")); string(data) != "new" {
		t.Errorf("collected skill = %q, want new", data)
	}
	assertOnlyEntries(t, src, "notes")
}

func TestPullSkills_KeepsChildren(t *testing.T) {
	orig := sourcewalk.TargetDotDirs
	sourcewalk.TargetDotDirs = map[string]bool{".agents": true, ".claude": true}
	defer func() { sourcewalk.TargetDotDirs = orig }()

	for _, tc := range []struct {
		name, child                 string
		root, matching, force, skip bool
	}{
		{"disabled child", "alpha", false, false, false, true},
		{"disabled child with force", "alpha", false, false, true, true},
		{"matching child of group", "alpha", false, true, false, true},
		{"matching child of group with force", "alpha", false, true, true, true},
		{"missing child of root skill", "group/writer", true, false, true, true},
		{"matching child of root skill", "group/writer", true, true, true, false},
		{"bundled target", ".claude/skills/writer", true, false, true, false},
		{"group with only a skill under .agents/skills", ".agents/skills/alpha", false, false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source, local := t.TempDir(), t.TempDir()
			dest := filepath.Join(source, "team")
			if tc.root {
				writeFile(t, filepath.Join(dest, "SKILL.md"), "old")
			} else if !tc.matching {
				writeFile(t, filepath.Join(dest, ".skillignore"), "alpha\n")
			}
			child := filepath.Join(dest, tc.child, "SKILL.md")
			writeFile(t, child, "edited")
			writeFile(t, filepath.Join(local, "SKILL.md"), "new")
			if tc.matching {
				writeFile(t, filepath.Join(local, tc.child, "SKILL.md"), "updated")
			}
			result, err := PullSkills([]LocalSkillInfo{{Name: "team", Path: local}}, source, PullOptions{Force: tc.force})
			if err != nil || len(result.Failed) > 0 {
				t.Fatalf("pull: %+v, %v", result, err)
			}
			if tc.skip {
				if !slices.Contains(result.Skipped, "team") || result.Warnings["team"] != ErrHoldsSkills.Error() {
					t.Errorf("expected group warning: %+v", result)
				}
				if !tc.root {
					if _, err := os.Stat(filepath.Join(dest, "SKILL.md")); !os.IsNotExist(err) {
						t.Errorf("expected group without SKILL.md, got %v", err)
					}
				}
				if got, err := os.ReadFile(child); err != nil || string(got) != "edited" {
					t.Errorf("child: %q, %v", got, err)
				}
			} else if !slices.Contains(result.Pulled, "team") {
				t.Errorf("expected replacement: %+v", result)
			} else if got, err := os.ReadFile(filepath.Join(dest, "SKILL.md")); err != nil || string(got) != "new" {
				t.Errorf("replacement: %q, %v", got, err)
			}
		})
	}
}

func TestPullSkills_ForceReplacesLinkToGroup(t *testing.T) {
	source, group, local := t.TempDir(), t.TempDir(), t.TempDir()
	child := filepath.Join(group, "alpha", "SKILL.md")
	writeFile(t, child, "edited")
	writeFile(t, filepath.Join(local, "SKILL.md"), "new")
	if err := os.Symlink(group, filepath.Join(source, "team")); err != nil {
		t.Fatal(err)
	}
	result, err := PullSkills([]LocalSkillInfo{{Name: "team", Path: local}}, source, PullOptions{Force: true})
	if err != nil || !slices.Equal(result.Pulled, []string{"team"}) {
		t.Fatalf("expected the link to be replaced: %+v, %v", result, err)
	}
	if got, err := os.ReadFile(child); err != nil || string(got) != "edited" {
		t.Errorf("skill behind the link: %q, %v", got, err)
	}
}

func TestPullSkills_PreviewMatchesApplyForSameName(t *testing.T) {
	for _, force := range []bool{false, true} {
		t.Run(fmt.Sprintf("force=%v", force), func(t *testing.T) {
			first, second, source := t.TempDir(), t.TempDir(), t.TempDir()
			writeFile(t, filepath.Join(first, "SKILL.md"), "first")
			writeFile(t, filepath.Join(first, "nested", "SKILL.md"), "nested")
			writeFile(t, filepath.Join(second, "SKILL.md"), "second")
			for _, skills := range [][]LocalSkillInfo{
				{{Name: "team", Path: first}, {Name: "team", Path: second}},
				{{Name: "other", Path: second}, {Name: "other", Path: first}},
			} {
				preview, err := PullSkills(skills, source, PullOptions{Force: force, DryRun: true})
				if err != nil {
					t.Fatal(err)
				}
				applied, err := PullSkills(skills, source, PullOptions{Force: force})
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(preview.Pulled, applied.Pulled) || !slices.Equal(preview.Skipped, applied.Skipped) || !maps.Equal(preview.Warnings, applied.Warnings) {
					t.Errorf("preview %+v, applied %+v", preview, applied)
				}
			}
		})
	}
}

func TestPullSkills_UnreadableGroup(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires Unix permissions and a non-root user")
	}
	for _, tc := range []struct {
		name          string
		dryRun, force bool
	}{{"preview", true, true}, {"apply", false, true}, {"preview without force", true, false}, {"apply without force", false, false}} {
		t.Run(tc.name, func(t *testing.T) {
			source, local := t.TempDir(), t.TempDir()
			dest := filepath.Join(source, "team")
			child := filepath.Join(dest, "alpha", "SKILL.md")
			writeFile(t, child, "edited")
			writeFile(t, filepath.Join(local, "SKILL.md"), "new")
			if err := os.Chmod(dest, 0311); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chmod(dest, 0755); err != nil {
					t.Error(err)
				}
			})
			result, err := PullSkills([]LocalSkillInfo{{Name: "team", Path: local}}, source, PullOptions{Force: tc.force, DryRun: tc.dryRun})
			if err != nil || len(result.Pulled) != 0 || (result.Failed["team"] != nil) != tc.force || slices.Contains(result.Skipped, "team") == tc.force {
				t.Errorf("unexpected result for team: %+v, %v", result, err)
			}
			if err := os.Chmod(dest, 0755); err != nil {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(child); err != nil || string(got) != "edited" {
				t.Errorf("child: %q, %v", got, err)
			}
			assertOnlyEntries(t, source, "team")
			assertOnlyEntries(t, dest, "alpha")
		})
	}
}

func TestFindLocalSkills_DisabledBeforeAndAfterScan(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, src, "ignored", "original")
	writeAnalyzeSkill(t, src, "frontend/foo", "original")
	for _, name := range []string{"ignored", "draft-local", "frontend__foo", "allowed", "notes__draft"} {
		writeAnalyzeSkill(t, tgt, name, "local")
	}
	scan := func() []LocalSkillInfo {
		t.Helper()
		skills, err := FindLocalSkills(tgt, src, "merge")
		if err != nil {
			t.Fatal(err)
		}
		return skills
	}

	// A dashboard selection can predate a change to the source rules.
	selected := scan()
	if err := os.WriteFile(filepath.Join(src, ".skillignore"), []byte("ignored\ndraft-*\ndraft\nfrontend/foo\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := scan(); len(got) != 2 || got[0].Name != "allowed" || got[1].Name != "notes__draft" {
		t.Errorf("expected allowed and notes__draft, got %v", got)
	}
	if _, _, local := CheckStatusMerge(tgt, src); local != 2 {
		t.Errorf("merge: got %d local skills, want 2", local)
	}
	if _, _, local := CheckStatusCopy(tgt, src); local != 2 {
		t.Errorf("copy: got %d local skills, want 2", local)
	}
	for _, dryRun := range []bool{true, false} {
		result, err := PullSkills(selected, src, PullOptions{Force: true, DryRun: dryRun})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(result.Pulled, []string{"allowed", "notes__draft"}) || !slices.Equal(result.Skipped, []string{"draft-local", "frontend__foo", "ignored"}) {
			t.Errorf("dryRun=%v: unexpected collect result %+v", dryRun, result)
		}
	}
}

func TestPullSkills_ForceSkipsDisabledCaseAlias(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, src, "ignored", "original")
	if _, err := os.Stat(filepath.Join(src, "Ignored")); os.IsNotExist(err) {
		t.Skip("case-sensitive filesystem")
	}
	writeAnalyzeSkill(t, tgt, "Ignored", "local")
	if err := os.WriteFile(filepath.Join(src, ".skillignore"), []byte("ignored\n"), 0644); err != nil {
		t.Fatal(err)
	}

	skills, err := FindLocalSkills(tgt, src, "merge")
	if err != nil {
		t.Fatal(err)
	}
	if len(skills) != 0 {
		t.Errorf("expected no local skills, got %v", skills)
	}
	selected := []LocalSkillInfo{{Name: "Ignored", Path: filepath.Join(tgt, "Ignored")}}
	for _, dryRun := range []bool{true, false} {
		result, err := PullSkills(selected, src, PullOptions{Force: true, DryRun: dryRun})
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Pulled) != 0 || !slices.Equal(result.Skipped, []string{"Ignored"}) {
			t.Errorf("dryRun=%v: unexpected collect result %+v", dryRun, result)
		}
	}
	data, err := os.ReadFile(filepath.Join(src, "ignored", "SKILL.md"))
	if err != nil || !strings.Contains(string(data), "original") {
		t.Errorf("disabled skill = %q, %v; want original", data, err)
	}
	assertOnlyEntries(t, src, ".skillignore", "ignored")
}

func TestFindLocalAgents_DisabledBeforeAndAfterScan(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	write := func(dir, name, content string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(src, "tutor.md", "original")
	write(src, "frontend/review.md", "original")
	write(src, "vendor/helper.md", "original")
	for _, name := range []string{"allowed.md", "draft-local.md", "frontend__review.md", "tutor.md", "vendor__helper.md"} {
		write(tgt, name, "local")
	}
	scan := func() []LocalAgentInfo {
		t.Helper()
		agents, err := FindLocalAgents(tgt, src)
		if err != nil {
			t.Fatal(err)
		}
		return agents
	}

	// A dashboard selection can predate a change to the source rules.
	selected := scan()
	write(src, ".agentignore", "tutor.md\nreview.md\nvendor/\n")
	write(src, ".agentignore.local", "draft-*\n")
	if got := scan(); len(got) != 1 || got[0].Name != "allowed.md" {
		t.Errorf("expected only allowed.md, got %v", got)
	}
	disabled := []string{"draft-local.md", "frontend__review.md", "tutor.md", "vendor__helper.md"}
	for _, dryRun := range []bool{true, false} {
		result, err := PullAgents(selected, src, PullOptions{Force: true, DryRun: dryRun})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(result.Pulled, []string{"allowed.md"}) || !slices.Equal(result.Skipped, disabled) {
			t.Errorf("dryRun=%v: unexpected collect result %+v", dryRun, result)
		}
	}
	if data, err := os.ReadFile(filepath.Join(src, "tutor.md")); err != nil || string(data) != "original" {
		t.Errorf("disabled agent = %q, %v; want original", data, err)
	}
}

// Without the manifest nothing says which copies are skillshare's, so none may
// be offered as the user's own.
func TestFindLocalSkills_UnreadableManifest(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(target, ManifestFile), 0755); err != nil {
		t.Fatal(err)
	}

	if skills, err := FindLocalSkills(target, source, "copy"); err == nil {
		t.Errorf("want an error, got %+v", skills)
	}
}

func TestPullSkills_SharedName(t *testing.T) {
	t.Run("failed copy", func(t *testing.T) {
		src := t.TempDir()
		first := brokenSkill(t)
		first.TargetName = "claude"
		second := LocalSkillInfo{Name: "notes", TargetName: "cursor", Path: t.TempDir()}
		writeSkillMD(t, second.Path, "cursor")
		got, err := PullSkills([]LocalSkillInfo{first, second}, src, PullOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if got.Failed["notes"] == nil || !slices.Equal(got.Skipped, []string{"notes"}) || len(got.Pulled) != 0 {
			t.Errorf("unexpected result: %+v", got)
		}
		assertOnlyEntries(t, src)
	})
	first, second := t.TempDir(), t.TempDir()
	writeSkillMD(t, first, "claude")
	writeSkillMD(t, second, "cursor")
	skills := []LocalSkillInfo{
		{Name: "notes", TargetName: "claude", Path: first},
		{Name: "notes", TargetName: "cursor", Path: second},
	}
	t.Run("self collect", func(t *testing.T) {
		src := t.TempDir()
		dest := filepath.Join(src, "notes")
		if err := os.Symlink(first, dest); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}
		for _, dry := range []bool{true, false} {
			got, err := PullSkills(skills, src, PullOptions{Force: true, DryRun: dry})
			assertBothSkipped(t, got, err, "notes", dry, ErrSelfCollect.Error())
		}
		if path, err := os.Readlink(dest); err != nil || path != first {
			t.Errorf("source link = %q, %v", path, err)
		}
	})
	t.Run("already exists", func(t *testing.T) {
		src := t.TempDir()
		dest := filepath.Join(src, "notes")
		writeSkillMD(t, dest, "existing")
		for _, dry := range []bool{true, false} {
			got, err := PullSkills(skills, src, PullOptions{DryRun: dry})
			assertBothSkipped(t, got, err, "notes", dry, "")
			if data, err := os.ReadFile(filepath.Join(dest, "SKILL.md")); err != nil || string(data) != "existing" {
				t.Errorf("dryRun=%v: source = %q, %v", dry, data, err)
			}
		}
	})
}

func TestPullAgents_SharedName(t *testing.T) {
	first := filepath.Join(t.TempDir(), "tutor.md")
	second := filepath.Join(t.TempDir(), "tutor.md")
	os.WriteFile(first, []byte("claude"), 0644)
	os.WriteFile(second, []byte("cursor"), 0644)
	agents := []LocalAgentInfo{
		{Name: "tutor.md", TargetName: "claude", Path: first},
		{Name: "tutor.md", TargetName: "cursor", Path: second},
	}
	t.Run("self collect", func(t *testing.T) {
		src := t.TempDir()
		dest := filepath.Join(src, "tutor.md")
		if err := os.Symlink(first, dest); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}
		for _, dry := range []bool{true, false} {
			got, err := PullAgents(agents, src, PullOptions{Force: true, DryRun: dry})
			assertBothSkipped(t, got, err, "tutor.md", dry, ErrSelfCollect.Error())
		}
		if data, err := os.ReadFile(dest); err != nil || string(data) != "claude" {
			t.Errorf("source agent = %q, %v", data, err)
		}
	})
	t.Run("already exists", func(t *testing.T) {
		src := t.TempDir()
		dest := filepath.Join(src, "tutor.md")
		if err := os.WriteFile(dest, []byte("existing"), 0644); err != nil {
			t.Fatal(err)
		}
		for _, dry := range []bool{true, false} {
			got, err := PullAgents(agents, src, PullOptions{DryRun: dry})
			assertBothSkipped(t, got, err, "tutor.md", dry, "")
			if data, err := os.ReadFile(dest); err != nil || string(data) != "existing" {
				t.Errorf("dryRun=%v: source = %q, %v", dry, data, err)
			}
		}
	})
}

func assertBothSkipped(t *testing.T, got *PullResult, err error, name string, dry bool, warning string) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Pulled) != 0 || len(got.Failed) != 0 || !slices.Equal(got.Skipped, []string{name, name}) || got.Warnings[name] != warning || (warning == "" && len(got.Warnings) != 0) {
		t.Errorf("dryRun=%v: unexpected result: %+v", dry, got)
	}
}
