package sync

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/sourcewalk"
)

func writeAnalyzeSkill(t *testing.T, root, name, body string) {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	content := "---\nname: " + name + "\ndescription: about " + name + "\n---\n" + body
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func skillTarget(path, mode string) config.TargetConfig {
	return config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: path, Mode: mode}}
}

func namesOf(skills []DiscoveredSkill) map[string]DiscoveredSkill {
	m := map[string]DiscoveredSkill{}
	for _, s := range skills {
		m[s.FlatName] = s
	}
	return m
}

func TestEstimateTokens_WideRunesCostOneEach(t *testing.T) {
	if got := EstimateTokens("abcdefgh"); got != 2 {
		t.Errorf("ascii: got %d, want 2", got)
	}
	if got := EstimateTokens("中文字"); got != 3 {
		t.Errorf("cjk: got %d, want 3", got)
	}
}

func TestTargetSkills_SymlinkKeepsDisabledMergeDropsIt(t *testing.T) {
	src := t.TempDir()
	writeAnalyzeSkill(t, src, "kept", "body")
	writeAnalyzeSkill(t, src, "off", "body")
	os.WriteFile(filepath.Join(src, ".skillignore"), []byte("off\n"), 0644)

	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
	if err != nil {
		t.Fatal(err)
	}

	symlinked, err := TargetSkills("claude", skillTarget(src, "symlink"), "merge", src, discovered)
	if err != nil {
		t.Fatal(err)
	}
	if got := namesOf(symlinked); len(got) != 2 || !got["off"].Disabled || got["off"].BodyTokens == 0 {
		t.Errorf("symlink target: want kept + measured disabled off, got %+v", symlinked)
	}

	merged, err := TargetSkills("claude", skillTarget(t.TempDir(), "merge"), "merge", src, discovered)
	if err != nil {
		t.Fatal(err)
	}
	if got := namesOf(merged); len(got) != 1 || got["kept"].FlatName == "" {
		t.Errorf("merge target: want only kept, got %+v", merged)
	}
}

func TestTargetSkills_MergeAddsUnmanagedLocalSkills(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, src, "linked", "body")
	if err := os.Symlink(filepath.Join(src, "linked"), filepath.Join(tgt, "linked")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	writeAnalyzeSkill(t, tgt, "mine", "手寫的 body")
	writeAnalyzeSkill(t, tgt, "copied", "body")
	if err := WriteManifest(tgt, &Manifest{Managed: map[string]string{"copied": "sha"}}); err != nil {
		t.Fatal(err)
	}

	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := TargetSkills("claude", skillTarget(tgt, "merge"), "merge", src, discovered)
	if err != nil {
		t.Fatal(err)
	}
	byName := namesOf(got)
	if len(byName) != 2 || byName["linked"].Local || !byName["mine"].Local || byName["mine"].BodyTokens == 0 {
		t.Errorf("want linked (source) + mine (local, measured), not copied; got %+v", got)
	}
}

func TestTargetSkills_SkillsOffMatchesStandardLinkByDestination(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	skill := createTempSkill(t, src, "team/notes", "notes")
	link := filepath.Join(tgt, "notes")
	if err := createLink(link, skill.SourcePath, true); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	off := false
	target := skillTarget(tgt, "merge")
	target.Skills.Enabled = &off
	got, err := TargetSkills("cursor", target, "merge", src, discovered)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].FlatName != "team__notes" || got[0].Local || got[0].SourcePath != skill.SourcePath {
		t.Errorf("want only the linked team/notes source skill, got %+v", got)
	}
	if len(got) == 1 && TargetEntryName(nil, got[0]) != "notes" {
		t.Errorf("entry name = %q, want notes", TargetEntryName(nil, got[0]))
	}
}

func TestTargetSkills_SkillsOffPreservesFlatAliases(t *testing.T) {
	src, tgt, checkout := t.TempDir(), t.TempDir(), t.TempDir()
	createTempSkill(t, checkout, "notes", "notes")
	for _, alias := range []string{"alpha", "beta"} {
		root := filepath.Join(src, alias)
		if err := createLink(root, checkout, false); err != nil {
			t.Skip("links unavailable:", err)
		}
		if err := createLink(filepath.Join(tgt, alias+"__notes"), filepath.Join(root, "notes"), false); err != nil {
			t.Fatal(err)
		}
	}
	walk := sourcewalk.Options{Follow: sourcewalk.NewFollow(src, []string{tgt})}
	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil, walk)
	if err != nil {
		t.Fatal(err)
	}
	off := false
	target := skillTarget(tgt, "merge")
	target.Skills.Enabled = &off
	got, err := TargetSkills("cursor", target, "merge", src, discovered)
	if err != nil {
		t.Fatal(err)
	}
	assertFlatNames(t, got, []string{"alpha__notes", "beta__notes"})
}

func TestTargetSkills_SkillsOffPreservesStandardAlias(t *testing.T) {
	src, tgt, checkout := t.TempDir(), t.TempDir(), t.TempDir()
	createTempSkill(t, checkout, "notes", "notes")
	for _, alias := range []string{"alpha", "beta"} {
		root := filepath.Join(src, alias)
		if err := createLink(root, checkout, false); err != nil {
			t.Skip("links unavailable:", err)
		}
	}
	// Only beta is included by the sharing target, under standard naming.
	if err := createLink(filepath.Join(tgt, "notes"), filepath.Join(src, "beta", "notes"), true, src); err != nil {
		t.Fatal(err)
	}
	walk := sourcewalk.Options{Follow: sourcewalk.NewFollow(src, []string{tgt})}
	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil, walk)
	if err != nil {
		t.Fatal(err)
	}
	off := false
	target := skillTarget(tgt, "merge")
	target.Skills.Enabled = &off
	got, err := TargetSkills("cursor", target, "merge", src, discovered)
	if err != nil {
		t.Fatal(err)
	}
	assertFlatNames(t, got, []string{"beta__notes"})
}

// With skills off nothing is synced, but links a sharing target keeps and
// copies left from copy mode are still in the folder, so the tool loads them.
func TestTargetSkills_SkillsOffCountsEverythingInTheFolder(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, src, "linked", "body")
	writeAnalyzeSkill(t, src, "unlinked", "body")
	if err := os.Symlink(filepath.Join(src, "linked"), filepath.Join(tgt, "linked")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	writeAnalyzeSkill(t, tgt, "mine", "body")
	writeAnalyzeSkill(t, tgt, "copied", "body")
	if err := WriteManifest(tgt, &Manifest{Managed: map[string]string{"copied": "sha"}}); err != nil {
		t.Fatal(err)
	}

	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	off := false
	target := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: tgt, Mode: "merge", Enabled: &off}}
	got, err := TargetSkills("claude", target, "merge", src, discovered)
	if err != nil {
		t.Fatal(err)
	}
	byName := namesOf(got)
	if len(byName) != 3 || byName["linked"].Local || byName["copied"].Local || !byName["mine"].Local {
		t.Errorf("want linked + copied (managed) + mine (local), not unlinked; got %+v", got)
	}
}

// Agents skip hidden folders when they load skills, and Claude Code sets old
// copies aside in .trash/<id>/<name>, so those are not local skills (#1208).
func TestTargetSkills_MergeSkipsHiddenFolders(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, tgt, "mine", "body")
	writeAnalyzeSkill(t, tgt, ".trash/123-abc/mine", "body")
	writeAnalyzeSkill(t, tgt, ".system/not-codex", "body")

	got, err := TargetSkills("claude", skillTarget(tgt, "merge"), "merge", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if byName := namesOf(got); len(byName) != 1 || !byName["mine"].Local {
		t.Errorf("want only mine, got %+v", got)
	}
}

func TestTargetSkills_MergeSkipsNestedHiddenFolders(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, tgt, "group/kept", "body")
	writeAnalyzeSkill(t, tgt, "group/.cache/old", "body")

	got, err := TargetSkills("claude", skillTarget(tgt, "merge"), "merge", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if byName := namesOf(got); len(byName) != 1 || !byName["group__kept"].Local {
		t.Errorf("want only group__kept, got %+v", got)
	}
}

// Codex installs its built-in skills in skills/.system, with a marker file, and
// loads them as a root of its own.
func TestTargetSkills_KeepsCodexSystemSkills(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, tgt, ".system/skill-creator", "body")
	if err := os.WriteFile(filepath.Join(tgt, ".system", codexSystemSkillsMarker), []byte("fingerprint\n"), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := TargetSkills("codex", skillTarget(tgt, "merge"), "merge", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if byName := namesOf(got); len(byName) != 1 || !byName[".system__skill-creator"].Local {
		t.Errorf("want .system__skill-creator, got %+v", got)
	}
}

// With skills off, a copy skillshare made of a source .system/example keeps its
// dot name and still counts; another tool's .trash does not.
func TestTargetSkills_SkillsOffSkipsUnmanagedHiddenFolders(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, tgt, ".system__example", "body")
	writeAnalyzeSkill(t, tgt, ".trash/123-abc/old", "body")
	if err := WriteManifest(tgt, &Manifest{Managed: map[string]string{".system__example": "sha"}}); err != nil {
		t.Fatal(err)
	}

	off := false
	target := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: tgt, Mode: "copy", Enabled: &off}}
	got, err := TargetSkills("claude", target, "copy", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if byName := namesOf(got); len(byName) != 1 || byName[".system__example"].Local {
		t.Errorf("want only the managed .system__example copy, got %+v", got)
	}
}

// Claude Code syncs claude.ai skills into synced/<id>/<name>; the id differs per
// account, so those read as "<name> (claude.ai)" on any Claude target. A skill
// the user keeps under the same name elsewhere keeps its own name.
func TestSkillLabel_NamesClaudeAISkillsOnClaudeTargets(t *testing.T) {
	synced := DiscoveredSkill{FlatName: "synced__org_user__skill-creator", RelPath: "synced/org_user/skill-creator", Local: true}
	tests := []struct {
		name, target string
		tc           config.TargetConfig
		skill        DiscoveredSkill
		want         string
	}{
		{"claude target", "claude", config.TargetConfig{}, synced, "skill-creator (claude.ai)"},
		{"second claude account", "claude-work", config.TargetConfig{Agent: "claude"}, synced, "skill-creator (claude.ai)"},
		{"other agent", "cursor", config.TargetConfig{}, synced, "synced__org_user__skill-creator"},
		{"source skill", "claude", config.TargetConfig{}, DiscoveredSkill{FlatName: "skill-creator", RelPath: "skill-creator"}, "skill-creator"},
		{"other local skill", "claude", config.TargetConfig{}, DiscoveredSkill{FlatName: "tools__lint", RelPath: "tools/lint", Local: true}, "tools__lint"},
	}
	for _, tt := range tests {
		if got := SkillLabel(tt.target, tt.tc, tt.skill); got != tt.want {
			t.Errorf("%s: SkillLabel = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestTargetSkills_SkillsOffThroughSourceAlias(t *testing.T) {
	root, tgt := linkedRepoSource(t), t.TempDir()
	src := filepath.Join(t.TempDir(), "source")
	mustLink(t, root, src)
	walk := sourcewalk.Options{Follow: sourcewalk.NewFollow(src, []string{tgt})}
	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil, walk)
	if err != nil {
		t.Fatal(err)
	}
	assertFlatNames(t, discovered, []string{"_dev-skills__foo"})
	dest := filepath.Join(root, "_dev-skills", "foo")
	mustLink(t, dest, filepath.Join(tgt, "foo"))
	// A direct link to the same checkout belongs to the user.
	external := filepath.Join(tgt, "external")
	mustLink(t, sourcewalk.Canonical(dest), external)
	if linksIntoSource(external, src) {
		t.Fatal("claimed a direct link to the checkout")
	}
	assertFlatNames(t, folderSkills(tgt, src, discovered), []string{"_dev-skills__foo"})
}
