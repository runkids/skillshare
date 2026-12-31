package sync

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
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

// recordCopy records the skill folder name in tgt as an unedited copy.
func recordCopy(t *testing.T, tgt, name string) {
	t.Helper()
	sum, err := DirChecksumWithIgnore(filepath.Join(tgt, name), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(tgt, &Manifest{Managed: map[string]string{name: sum}}); err != nil {
		t.Fatal(err)
	}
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

func TestTargetSkills_SymlinkBeforeFirstSyncCountsDisabled(t *testing.T) {
	target := skillTarget(filepath.Join(t.TempDir(), "skills"), "symlink")
	discovered := []DiscoveredSkill{{FlatName: "off", Disabled: true}}
	got, err := TargetSkills("claude", target, "merge", t.TempDir(), discovered)
	if err != nil {
		t.Fatal(err)
	}
	if !namesOf(got)["off"].Disabled {
		t.Fatalf("want disabled skill before first sync, got %+v", got)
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
	sum, err := DirChecksum(filepath.Join(tgt, "copied"))
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(tgt, &Manifest{Managed: map[string]string{"copied": sum}}); err != nil {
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

func TestLocalTargetDiscoveryPrunesManagedLinks(t *testing.T) {
	src, dst, external := t.TempDir(), t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, src, "notes", "managed")
	writeAnalyzeSkill(t, external, "mine", "foreign")
	for name, path := range map[string]string{
		"notes":   filepath.Join(src, "notes"),
		"legacy":  filepath.Join(src, "notes"),
		"foreign": external,
	} {
		if err := os.Symlink(path, filepath.Join(dst, name)); err != nil {
			t.Skip("symlinks unavailable:", err)
		}
	}
	writeAnalyzeSkill(t, dst, "local", "local")
	manifest := &Manifest{Managed: map[string]string{"notes": manifestSymlink}}
	// Check discovery before any result filtering. Managed skills should
	// never reach the context parser, even without a manifest entry.
	found, _, _, err := discoverSourceSkillsInternal(dst, localTargetOptions(targetOwnership{targetPath: dst, sourcePath: src, manifest: manifest}))
	if err != nil {
		t.Fatal(err)
	}
	got := namesOf(found)
	if len(found) != 2 || got["foreign__mine"].BodyTokens == 0 || got["local"].BodyTokens == 0 {
		t.Fatalf("want only foreign and local skills, discovered %v", got)
	}
}

func TestTargetSkills_EditedCopyAfterMerge(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, src, "notes", "source")
	if _, err := SyncTargetCopy("claude", skillTarget(dst, "copy"), src, false, false); err != nil {
		t.Fatal(err)
	}
	writeAnalyzeSkill(t, dst, "notes", "edited")
	if _, err := SyncTargetMerge("claude", skillTarget(dst, "merge"), src, false, false, ""); err != nil {
		t.Fatal(err)
	}
	assertLocalNotes(t, src, dst, "merge")
}

// An edited copy is what the tool loads, whether or not its skill still resolves.
func TestTargetSkills_CopyModeCountsEditedCopies(t *testing.T) {
	setup := func(t *testing.T, naming string) (string, string, config.TargetConfig, func(ignore ...string) []DiscoveredSkill) {
		src, dst := t.TempDir(), t.TempDir()
		target := skillTarget(dst, "copy")
		target.Skills.TargetNaming = naming
		return src, dst, target, func(ignore ...string) []DiscoveredSkill {
			t.Helper()
			discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
			if err != nil {
				t.Fatal(err)
			}
			got, err := TargetSkills("claude", target, "", src, discovered, ignore...)
			if err != nil {
				t.Fatal(err)
			}
			return got
		}
	}
	syncCopy := func(t *testing.T, target config.TargetConfig, src string) {
		t.Helper()
		if _, err := SyncTargetCopy("claude", target, src, false, false); err != nil {
			t.Fatal(err)
		}
	}
	want := func(t *testing.T, got []DiscoveredSkill, name string, local bool) {
		t.Helper()
		if len(got) != 1 || got[0].FlatName != name || got[0].Local != local {
			t.Fatalf("want only %s local=%v, got %+v", name, local, got)
		}
	}

	t.Run("edited", func(t *testing.T) {
		src, dst, target, analyze := setup(t, "flat")
		writeAnalyzeSkill(t, src, "notes", "source")
		syncCopy(t, target, src)
		writeAnalyzeSkill(t, dst, "notes", "edited")
		want(t, analyze(), "notes", true)
	})
	t.Run("permission conflict holds older content", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("no executable bits")
		}
		src, dst, target, analyze := setup(t, "flat")
		writeAnalyzeSkill(t, src, "notes", "source")
		if err := os.WriteFile(filepath.Join(src, "notes", "run.sh"), []byte("run"), 0755); err != nil {
			t.Fatal(err)
		}
		syncCopy(t, target, src)
		if err := os.Chmod(filepath.Join(dst, "notes", "run.sh"), 0644); err != nil {
			t.Fatal(err)
		}
		writeAnalyzeSkill(t, src, "notes", "updated source")
		want(t, analyze(), "notes", true)
		syncCopy(t, target, src)
		want(t, analyze(), "notes", true)
	})
	t.Run("source changed, copy unedited", func(t *testing.T) {
		src, _, target, analyze := setup(t, "flat")
		writeAnalyzeSkill(t, src, "notes", "source")
		syncCopy(t, target, src)
		writeAnalyzeSkill(t, src, "notes", "newer")
		want(t, analyze(), "notes", false)
	})
	t.Run("file asked for by ignore added", func(t *testing.T) {
		src, dst, target, analyze := setup(t, "flat")
		writeAnalyzeSkill(t, src, "notes", "source")
		syncCopy(t, target, src)
		if err := os.WriteFile(filepath.Join(dst, "notes", ".DS_Store"), []byte("local"), 0644); err != nil {
			t.Fatal(err)
		}
		writeAnalyzeSkill(t, src, "notes", "newer")
		want(t, analyze(), "notes", false)
		want(t, analyze("!.DS_Store"), "notes", true)
	})
	t.Run("nested skill counts once", func(t *testing.T) {
		src, dst, target, analyze := setup(t, "flat")
		writeAnalyzeSkill(t, src, "pack", "source")
		writeAnalyzeSkill(t, filepath.Join(src, "pack"), "child", "source")
		syncCopy(t, target, src)
		writeAnalyzeSkill(t, dst, "pack", "edited")
		got := analyze()
		byName := namesOf(got)
		if len(got) != 2 || !byName["pack"].Local || byName["pack__child"].SourcePath == "" || byName["pack__child"].Local {
			t.Fatalf("want pack local and pack__child from the source, got %+v", got)
		}
	})
	t.Run("copy deleted", func(t *testing.T) {
		src, dst, target, analyze := setup(t, "flat")
		writeAnalyzeSkill(t, src, "notes", "source")
		syncCopy(t, target, src)
		if err := os.RemoveAll(filepath.Join(dst, "notes")); err != nil {
			t.Fatal(err)
		}
		want(t, analyze(), "notes", false)
	})
	t.Run("prefixed name is not an edit", func(t *testing.T) {
		src, _, target, analyze := setup(t, "prefixed")
		writeAnalyzeSkill(t, filepath.Join(src, "group"), "notes", "source")
		syncCopy(t, target, src)
		want(t, analyze(), "group__notes", false)
	})
	for _, edited := range []bool{true, false} {
		t.Run(fmt.Sprintf("rejected name, edited %v", edited), func(t *testing.T) {
			src, dst, target, analyze := setup(t, "flat")
			writeAnalyzeSkill(t, src, "ok", "source")
			if err := os.Rename(filepath.Join(src, "ok"), filepath.Join(src, "fold")); err != nil {
				t.Fatal(err)
			}
			syncCopy(t, target, src)
			if edited {
				writeAnalyzeSkill(t, dst, "fold", "edited")
			}
			target.Skills.TargetNaming = "standard"
			got := analyze()
			if !edited {
				if len(got) != 0 {
					t.Fatalf("sync removes an unedited copy, got %+v", got)
				}
				return
			}
			want(t, got, "fold", true)
		})
	}
	t.Run("edited under an earlier name", func(t *testing.T) {
		src, dst, target, analyze := setup(t, "flat")
		writeAnalyzeSkill(t, filepath.Join(src, "group"), "notes", "source")
		syncCopy(t, target, src)
		copied := filepath.Join(dst, "group__notes", "SKILL.md")
		if err := os.WriteFile(copied, []byte("---\nname: notes\ndescription: mine\n---\nedited"), 0644); err != nil {
			t.Fatal(err)
		}
		target.Skills.TargetNaming = "standard"
		want(t, analyze(), "group__notes", true)
		syncCopy(t, target, src)
		want(t, analyze(), "notes", true)
	})
}

func TestTargetSkills_ForeignLinkOverCopy(t *testing.T) {
	src, dst, external := t.TempDir(), t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, src, "notes", "source")
	writeAnalyzeSkill(t, external, "notes", "another tool")
	if _, err := SyncTargetCopy("claude", skillTarget(dst, "copy"), src, false, false); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dst, "notes")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(external, "notes"), filepath.Join(dst, "notes")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	assertLocalNotes(t, src, dst, "copy")
	if _, err := SyncTargetMerge("claude", skillTarget(dst, "merge"), src, false, false, ""); err != nil {
		t.Fatal(err)
	}
	assertLocalNotes(t, src, dst, "merge")
}

// The link's folder is not the copy the record names, so all it holds counts.
func TestTargetSkills_ForeignLinkOverCopyCountsNested(t *testing.T) {
	src, dst, external := t.TempDir(), t.TempDir(), t.TempDir()
	writeAnalyzeSkill(t, src, "notes", "source")
	writeAnalyzeSkill(t, external, "notes", "another tool")
	writeAnalyzeSkill(t, filepath.Join(external, "notes"), "deep", "another tool")
	if _, err := SyncTargetCopy("claude", skillTarget(dst, "copy"), src, false, false); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dst, "notes")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(external, "notes"), filepath.Join(dst, "notes")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"copy", "merge"} {
		got, err := TargetSkills("claude", skillTarget(dst, mode), mode, src, discovered)
		if err != nil {
			t.Fatal(err)
		}
		byName := namesOf(got)
		if len(got) != 2 || !byName["notes"].Local || !byName["notes__deep"].Local {
			t.Errorf("%s: want both linked skills as local, got %+v", mode, got)
		}
	}
}

// Prefixed naming rewrites name:, which must not make every copy look changed:
// each would be hashed again on every run.
func TestDeliversSkillFile_PrefixedName(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	markTrackedRepo(t, src, "_team")
	writeAnalyzeSkill(t, filepath.Join(src, "_team"), "notes", "source")
	target := skillTarget(dst, "copy")
	target.Skills.TargetNaming = "prefixed"
	if _, err := SyncTargetCopy("claude", target, src, false, false); err != nil {
		t.Fatal(err)
	}
	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := ResolveTargetSkillsForTarget("claude", target.SkillsConfig(), discovered)
	if err != nil || len(resolved.Skills) != 1 || resolved.Skills[0].CopyName() == "" {
		t.Fatalf("want one renamed skill, got %+v, %v", resolved, err)
	}
	copied := filepath.Join(dst, resolved.Skills[0].TargetName)
	if !deliversSkillFile(resolved.Skills[0], copied) {
		t.Error("an unedited renamed copy should match what sync delivers")
	}
	writeAnalyzeSkill(t, dst, resolved.Skills[0].TargetName, "edited")
	if deliversSkillFile(resolved.Skills[0], copied) {
		t.Error("an edited copy should not match")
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

func TestTargetSkills_SkillsOffPreservesAliases(t *testing.T) {
	src, checkout := t.TempDir(), t.TempDir()
	createTempSkill(t, checkout, "notes", "notes")
	for _, alias := range []string{"alpha", "beta"} {
		if err := createLink(filepath.Join(src, alias), checkout, false); err != nil {
			t.Skip("links unavailable:", err)
		}
	}
	for _, tc := range []struct {
		name  string
		links map[string]string
		want  []string
	}{
		{"flat", map[string]string{"alpha__notes": "alpha", "beta__notes": "beta"}, []string{"alpha__notes", "beta__notes"}},
		{"standard", map[string]string{"notes": "beta"}, []string{"beta__notes"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tgt := t.TempDir()
			for name, alias := range tc.links {
				if err := createLink(filepath.Join(tgt, name), filepath.Join(src, alias, "notes"), tc.name == "standard", src); err != nil {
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
			assertFlatNames(t, got, tc.want)
		})
	}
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
	recordCopy(t, tgt, "copied")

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
	recordCopy(t, tgt, ".system__example")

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

func TestTargetSkills_ResolvedLocalOverride(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			src, tgt := t.TempDir(), t.TempDir()
			target := skillTarget(tgt, mode)
			writeAnalyzeSkill(t, src, "base", "delivered")
			writeAnalyzeSkill(t, filepath.Join(src, "group"), "legacy", "kept flat")
			syncTarget := func() {
				t.Helper()
				var err error
				if mode == "copy" {
					_, err = SyncTargetCopy("claude", target, src, false, false)
				} else {
					_, err = SyncTargetMerge("claude", target, src, false, false, "")
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			if mode == "merge" {
				writeAnalyzeSkill(t, src, "replaced", "old link")
				syncTarget()
				if err := os.Remove(filepath.Join(tgt, "replaced")); err != nil {
					t.Fatal(err)
				}
			} else {
				syncTarget()
				writeAnalyzeSkill(t, src, "replaced", "blocked")
			}
			writeAnalyzeSkill(t, tgt, "replaced", "local replacement")
			writeAnalyzeSkill(t, tgt, "legacy", "local")
			for _, name := range []string{"notes", "empty", "file", "foreign"} {
				writeAnalyzeSkill(t, filepath.Join(src, "group"), name, "blocked")
			}
			writeAnalyzeSkill(t, src, "group/other", "invalid name")
			writeAnalyzeSkill(t, tgt, "notes", "local")
			if err := os.Mkdir(filepath.Join(tgt, "empty"), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(tgt, "file"), nil, 0644); err != nil {
				t.Fatal(err)
			}
			external := t.TempDir()
			writeAnalyzeSkill(t, external, "foreign", "another tool")
			if err := os.Symlink(filepath.Join(external, "foreign"), filepath.Join(tgt, "foreign")); err != nil {
				t.Fatal(err)
			}
			target.Skills.TargetNaming = "standard"
			syncTarget()
			for _, name := range []string{"base", "group__legacy"} {
				if _, err := os.Stat(filepath.Join(tgt, name, "SKILL.md")); err != nil {
					t.Fatal(err)
				}
			}
			discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
			if err != nil {
				t.Fatal(err)
			}
			got, err := TargetSkills("claude", target, mode, src, discovered)
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]bool{"base": false, "group__legacy": false, "notes": true, "legacy": true, "replaced": true, "foreign": true}
			byName := namesOf(got)
			if len(got) != len(want) {
				t.Errorf("want %d skills, got %+v", len(want), got)
			}
			for name, local := range want {
				if skill, ok := byName[name]; !ok || skill.Local != local {
					t.Errorf("want %s local=%v, got %+v", name, local, skill)
				}
			}
		})
	}
}

func TestTargetSkills_SkillsOffThroughSourceAlias(t *testing.T) {
	root, tgt := sourcewalk.Canonical(linkedRepoSource(t)), t.TempDir()
	src := filepath.Join(t.TempDir(), "source")
	if err := os.Symlink(root, src); err != nil {
		t.Fatal(err)
	}
	walk := sourcewalk.Options{Follow: sourcewalk.NewFollow(src, []string{tgt})}
	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil, walk)
	if err != nil {
		t.Fatal(err)
	}
	assertFlatNames(t, discovered, []string{"_dev-skills__foo"})
	dest := filepath.Join(root, "_dev-skills", "foo")
	dirLink(t, filepath.Join(tgt, "foo"), dest)
	// A direct link to the same checkout belongs to the user.
	dirLink(t, filepath.Join(tgt, "external"), sourcewalk.Canonical(dest))
	got := folderSkills(tgt, src, discovered, nil)
	assertFlatNames(t, got, []string{"_dev-skills__foo", "external"})
	if byName := namesOf(got); byName["_dev-skills__foo"].Local || !byName["external"].Local {
		t.Errorf("want only external as local, got %+v", got)
	}
}

// A link can spell the source another way than the config does now, and a
// skill in a followed checkout has a real path outside the source.
func TestTargetSkills_SkillsOffMatchesOtherSpellingsOfTheSource(t *testing.T) {
	for _, tc := range []struct {
		name     string
		checkout bool   // team is a link to a checkout outside the source
		via      string // the source path the link was written with
	}{
		{"configured alias, linked checkout", true, "alias"},
		{"another alias", false, "other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base, tgt := sourcewalk.Canonical(t.TempDir()), t.TempDir()
			real, src := filepath.Join(base, "real"), filepath.Join(base, "alias")
			links := map[string]string{src: real, filepath.Join(base, "other"): real}
			if tc.checkout {
				writeAnalyzeSkill(t, filepath.Join(base, "checkout"), "notes", "body")
				if err := os.Mkdir(real, 0755); err != nil {
					t.Fatal(err)
				}
				links[filepath.Join(real, "team")] = filepath.Join(base, "checkout")
			} else {
				writeAnalyzeSkill(t, filepath.Join(real, "team"), "notes", "body")
			}
			for link, dest := range links {
				if err := os.Symlink(dest, link); err != nil {
					t.Fatal(err)
				}
			}
			dirLink(t, filepath.Join(tgt, "notes"), filepath.Join(base, tc.via, "team", "notes"))
			discovered, err := DiscoverSourceSkillsForAnalyze(src, nil, sourcewalk.Options{Follow: sourcewalk.NewFollow(src, []string{tgt})})
			if err != nil {
				t.Fatal(err)
			}
			got := folderSkills(tgt, src, discovered, nil)
			if len(got) != 1 || got[0].FlatName != "team__notes" || got[0].Local {
				t.Errorf("want only team__notes from the source, got %+v", got)
			}
		})
	}
}

// Both targets load the same folder, so turning skills off for one must not
// change what is counted or whose it is.
func TestTargetSkills_SkillsOffAgreesWithTheTargetSharingTheFolder(t *testing.T) {
	copyMode := func(t *testing.T, src, tgt string) config.TargetConfig {
		t.Helper()
		target := skillTarget(tgt, "copy")
		if _, err := SyncTargetCopy("codex", target, src, false, false); err != nil {
			t.Fatal(err)
		}
		return target
	}
	merge := func(t *testing.T, src, tgt, naming string) config.TargetConfig {
		t.Helper()
		target := skillTarget(tgt, "merge")
		target.Skills.TargetNaming = naming
		if _, err := SyncTargetMerge("codex", target, src, false, false, ""); err != nil {
			t.Fatal(err)
		}
		return target
	}
	for _, tc := range []struct {
		name   string
		ignore []string
		setup  func(t *testing.T, src, tgt string) config.TargetConfig
		want   map[string]int // "name local" → rows
	}{
		{"edited copy beside the new link", nil, func(t *testing.T, src, tgt string) config.TargetConfig {
			writeAnalyzeSkill(t, filepath.Join(src, "team"), "notes", "source")
			copyMode(t, src, tgt)
			writeAnalyzeSkill(t, tgt, "team__notes", "edited")
			return merge(t, src, tgt, "standard")
		}, map[string]int{"team__notes false": 1, "team__notes true": 1}},
		{"copy with an added file beside the new link", nil, func(t *testing.T, src, tgt string) config.TargetConfig {
			writeAnalyzeSkill(t, filepath.Join(src, "team"), "notes", "source")
			copyMode(t, src, tgt)
			if err := os.WriteFile(filepath.Join(tgt, "team__notes", "mine.sh"), []byte("mine"), 0644); err != nil {
				t.Fatal(err)
			}
			return merge(t, src, tgt, "standard")
		}, map[string]int{"team__notes false": 1, "team__notes true": 1}},
		{"copy with an added file", nil, func(t *testing.T, src, tgt string) config.TargetConfig {
			writeAnalyzeSkill(t, src, "notes", "source")
			target := copyMode(t, src, tgt)
			if err := os.WriteFile(filepath.Join(tgt, "notes", "mine.sh"), []byte("mine"), 0644); err != nil {
				t.Fatal(err)
			}
			return target
		}, map[string]int{"notes false": 1}},
		{"file asked for by ignore added", []string{"!.DS_Store"}, func(t *testing.T, src, tgt string) config.TargetConfig {
			writeAnalyzeSkill(t, src, "notes", "source")
			target := copyMode(t, src, tgt)
			writeAnalyzeSkill(t, src, "notes", "newer")
			if err := os.WriteFile(filepath.Join(tgt, "notes", ".DS_Store"), []byte("local"), 0644); err != nil {
				t.Fatal(err)
			}
			return target
		}, map[string]int{"notes true": 1}},
		{"another tool's link", nil, func(t *testing.T, src, tgt string) config.TargetConfig {
			writeAnalyzeSkill(t, src, "notes", "source")
			external := t.TempDir()
			writeAnalyzeSkill(t, external, "theirs", "another tool")
			dirLink(t, filepath.Join(tgt, "theirs"), filepath.Join(external, "theirs"))
			return merge(t, src, tgt, "flat")
		}, map[string]int{"notes false": 1, "theirs true": 1}},
		{"another tool's link over a copy", nil, func(t *testing.T, src, tgt string) config.TargetConfig {
			writeAnalyzeSkill(t, src, "notes", "source")
			writeAnalyzeSkill(t, src, "notes/deep", "source")
			target := copyMode(t, src, tgt)
			external := t.TempDir()
			writeAnalyzeSkill(t, external, "notes", "another tool")
			writeAnalyzeSkill(t, external, "notes/deep", "another tool")
			if err := os.RemoveAll(filepath.Join(tgt, "notes")); err != nil {
				t.Fatal(err)
			}
			dirLink(t, filepath.Join(tgt, "notes"), filepath.Join(external, "notes"))
			return target
		}, map[string]int{"notes true": 1, "notes__deep true": 1, "notes__deep false": 1}},
		{"link to a group folder in the source", nil, func(t *testing.T, src, tgt string) config.TargetConfig {
			writeAnalyzeSkill(t, src, "team/notes", "source")
			dirLink(t, filepath.Join(tgt, "team"), filepath.Join(src, "team"))
			return merge(t, src, tgt, "flat")
		}, map[string]int{"team__notes false": 1}},
		{"nested local skill named like a link", nil, func(t *testing.T, src, tgt string) config.TargetConfig {
			writeAnalyzeSkill(t, src, "notes", "source")
			writeAnalyzeSkill(t, tgt, "group/notes", "mine")
			return merge(t, src, tgt, "flat")
		}, map[string]int{"notes false": 1, "group__notes true": 1}},
		{"folder over a link", nil, func(t *testing.T, src, tgt string) config.TargetConfig {
			writeAnalyzeSkill(t, src, "notes", "source")
			target := merge(t, src, tgt, "flat")
			if err := os.Remove(filepath.Join(tgt, "notes")); err != nil {
				t.Fatal(err)
			}
			writeAnalyzeSkill(t, tgt, "notes", "mine")
			return target
		}, map[string]int{"notes true": 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, tgt := t.TempDir(), t.TempDir()
			on := tc.setup(t, src, tgt)
			off := skillTarget(tgt, "merge")
			disabled := false
			off.Skills.Enabled = &disabled
			discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for name, target := range map[string]config.TargetConfig{"codex": on, "cursor": off} {
				skills, err := TargetSkills(name, target, "merge", src, discovered, tc.ignore...)
				if err != nil {
					t.Fatal(err)
				}
				got := map[string]int{}
				for _, s := range skills {
					got[fmt.Sprint(s.FlatName, " ", s.Local)]++
				}
				if !maps.Equal(got, tc.want) {
					t.Errorf("%s: got %v, want %v", name, got, tc.want)
				}
			}
		})
	}
}

// What a copy holds besides its own skill is in the folder too, whether it came
// along from the source without an entry of its own or the user added it.
func TestTargetSkills_SkillsOffCountsSkillsNestedInACopy(t *testing.T) {
	for _, tc := range []struct {
		name string
		drop bool           // replace the copy with a plain folder
		want map[string]int // "name local" → rows
	}{
		{"beside the copy's own", false, map[string]int{"pack false": 1, "pack__child false": 1, "pack__mine true": 1}},
		{"in a folder that replaced it", true, map[string]int{"pack__mine true": 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, tgt := t.TempDir(), t.TempDir()
			writeAnalyzeSkill(t, src, "pack", "source")
			writeAnalyzeSkill(t, src, "pack/child", "source")
			target := skillTarget(tgt, "copy")
			target.Skills.Exclude = []string{"pack__child"}
			if _, err := SyncTargetCopy("codex", target, src, false, false); err != nil {
				t.Fatal(err)
			}
			if tc.drop {
				if err := os.RemoveAll(filepath.Join(tgt, "pack")); err != nil {
					t.Fatal(err)
				}
			}
			writeAnalyzeSkill(t, tgt, "pack/mine", "mine")
			discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]int{}
			for _, s := range folderSkills(tgt, src, discovered, nil) {
				got[fmt.Sprint(s.FlatName, " ", s.Local)]++
			}
			if !maps.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// Prefixed naming rewrites name:, which is no edit of the user's.
func TestTargetSkills_SkillsOffKnowsARenamedCopy(t *testing.T) {
	src, tgt := t.TempDir(), t.TempDir()
	markTrackedRepo(t, src, "_team")
	writeAnalyzeSkill(t, filepath.Join(src, "_team"), "notes", "source")
	writeAnalyzeSkill(t, filepath.Join(src, "_team", "notes"), "deep", "source")
	target := skillTarget(tgt, "copy")
	target.Skills.TargetNaming, target.Skills.Exclude = "prefixed", []string{"_team__notes__deep"}
	if _, err := SyncTargetCopy("codex", target, src, false, false); err != nil {
		t.Fatal(err)
	}
	// Only a copy known by its SKILL.md is not hashed, so this file goes unnoticed.
	if err := os.WriteFile(filepath.Join(tgt, "team-notes", "mine.sh"), []byte("mine"), 0644); err != nil {
		t.Fatal(err)
	}
	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := folderSkills(tgt, src, discovered, nil)
	assertFlatNames(t, got, []string{"team-notes", "team-notes__deep"})
	for _, s := range got {
		if s.Local {
			t.Errorf("%s: an unedited copy should not be local", s.FlatName)
		}
	}
}

func TestTargetSkills_PrefixedCopyCountsRewrittenName(t *testing.T) {
	src := t.TempDir()
	repo := filepath.Join(src, "_editorial-production-library")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	writeAnalyzeSkill(t, repo, "notes", "body")
	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
	if err != nil {
		t.Fatal(err)
	}

	target := skillTarget(t.TempDir(), "")
	target.Skills.TargetNaming = "prefixed"
	// An unreadable manifest must not hide the target from analyze.
	if err := os.Mkdir(filepath.Join(target.Skills.Path, ManifestFile), 0755); err != nil {
		t.Fatal(err)
	}
	got, err := TargetSkills("claude", target, "copy", src, discovered)
	if err != nil || len(got) != 1 {
		t.Fatalf("prefixed copy: got %+v, err %v", got, err)
	}
	const listing = "editorial-production-library-notes about notes"
	if got[0].DescChars != len(listing) || got[0].DescTokens != EstimateTokens(listing) {
		t.Errorf("prefixed copy: got %d chars, %d tokens", got[0].DescChars, got[0].DescTokens)
	}
	if discovered[0].DescChars != len("notes about notes") {
		t.Error("copy changed the source estimate for other targets")
	}
}

func TestTargetSkills_PrefixedCopyMatchesFile(t *testing.T) {
	for _, tc := range []struct {
		name, fields, legacy string
	}{
		{"alias", "name: &n notes\ndescription: *n", ""},
		{"manual alias", "name: &n 'true'\ndescription: about notes\ndisable-model-invocation: *n", ""},
		{"malformed", "name: notes\ndescription: Use when: writing notes", ""},
		{"empty", "name: notes\ndescription: about notes", "notes"},
		{"file", "name: notes\ndescription: about notes", "notes"},
		{"link", "name: notes\ndescription: about notes", "notes"},
		{"pending", "name: notes\ndescription: about notes", "notes"},
		{"occupied", "name: notes\ndescription: about notes", "notes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, dst := t.TempDir(), t.TempDir()
			repo := filepath.Join(src, "_library")
			if err := os.MkdirAll(filepath.Join(repo, ".git"), 0755); err != nil {
				t.Fatal(err)
			}
			writeSkillMD(t, filepath.Join(repo, "notes"), "---\n"+tc.fields+"\n---\nbody")
			target := skillTarget(dst, "copy")
			folder := "library-notes"
			if tc.name == "manual alias" {
				folder = "library-true"
			}
			want := 1
			if tc.legacy != "" {
				target.Skills.TargetNaming = "standard"
				if _, err := SyncTargetCopy("claude", target, src, false, false); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(dst, folder)
				var err error
				switch tc.name {
				case "occupied":
					writeAnalyzeSkill(t, dst, folder, "local")
					want++
				case "empty":
					err = os.Mkdir(path, 0755)
				case "file":
					err = os.WriteFile(path, nil, 0644)
				case "link":
					err = os.Symlink(t.TempDir(), path)
				}
				if err != nil {
					t.Fatal(err)
				}
				folder = tc.legacy
			}
			target.Skills.TargetNaming = "prefixed"
			if tc.name != "pending" {
				if _, err := SyncTargetCopy("claude", target, src, false, false); err != nil {
					t.Fatal(err)
				}
			}
			content, err := os.ReadFile(filepath.Join(dst, folder, "SKILL.md"))
			if err != nil {
				t.Fatal(err)
			}
			cost, _ := calcContextFromContent(content)
			discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
			if err != nil {
				t.Fatal(err)
			}
			got, err := TargetSkills("claude", target, "copy", src, discovered)
			if err != nil || len(got) != want || got[0].Local {
				t.Fatalf("skills: %+v, err %v", got, err)
			}
			if got[0].Description != cost.Description || got[0].ManualOnly != cost.ManualOnly {
				t.Errorf("description/manual = %q/%v, generated file %q/%v", got[0].Description, got[0].ManualOnly, cost.Description, cost.ManualOnly)
			}
			if got[0].BodyChars != cost.BodyChars || got[0].BodyTokens != cost.BodyTokens {
				t.Errorf("body = %d/%d, generated file %d/%d", got[0].BodyChars, got[0].BodyTokens, cost.BodyChars, cost.BodyTokens)
			}
			if got[0].DescChars != cost.DescChars || got[0].DescTokens != cost.DescTokens {
				t.Errorf("got %d/%d, generated file %d/%d", got[0].DescChars, got[0].DescTokens, cost.DescChars, cost.DescTokens)
			}
		})
	}
}

func TestTargetSkills_PrefixedCopyExcludesRejectedNames(t *testing.T) {
	src := t.TempDir()
	writeAnalyzeSkill(t, src, "INVALID", "body")
	discovered, err := DiscoverSourceSkillsForAnalyze(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	target := skillTarget(t.TempDir(), "copy")
	target.Skills.TargetNaming = "prefixed"
	got, err := TargetSkills("claude", target, "copy", src, discovered)
	if err != nil || len(got) != 0 {
		t.Fatalf("skills: %+v, err %v", got, err)
	}
}

func TestTargetSkills_WholeLinkExposesDependencies(t *testing.T) {
	src := t.TempDir()
	writeAnalyzeSkill(t, src, "parent", "body")
	writeAnalyzeSkill(t, src, "parent/lib/node_modules/nested", "body")
	linked := skillTarget(t.TempDir(), "symlink")
	all, err := DiscoverSkillsForTargetAnalysis(src, nil, map[string]config.TargetConfig{"claude": linked}, "merge", sourcewalk.Options{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := TargetSkills("claude", linked, "merge", src, all)
	if err != nil || len(got) != 2 {
		t.Errorf("whole folder: %+v %v", got, err)
	}
	for _, mode := range []string{"copy", "merge"} {
		items, err := TargetSkills("claude", skillTarget(t.TempDir(), mode), "merge", src, all)
		if err != nil || len(items) != 1 {
			t.Errorf("%s: %+v %v", mode, items, err)
		}
	}
	enabled, cost, stats, err := DiscoverSkillsForSync(src, map[string]config.TargetConfig{"claude": linked}, "merge", sourcewalk.Options{})
	if err != nil || len(enabled) != 1 || len(cost) != 2 || len(stats.IgnoredSkills) != 0 {
		t.Errorf("enabled=%d cost=%d stats=%+v err=%v", len(enabled), len(cost), stats, err)
	}
}
