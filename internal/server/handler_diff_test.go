package server

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/sync"
)

func TestHandleDiff_Empty(t *testing.T) {
	s, _ := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/diff", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Diffs []any `json:"diffs"`
	}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if len(resp.Diffs) != 0 {
		t.Errorf("expected 0 diffs, got %d", len(resp.Diffs))
	}
}

func TestHandleDiff_WithTarget(t *testing.T) {
	tgtPath := filepath.Join(t.TempDir(), "claude-skills")
	s, src := newTestServerWithTargets(t, map[string]string{"claude": tgtPath})
	addSkill(t, src, "alpha")

	req := httptest.NewRequest(http.MethodGet, "/api/diff", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Diffs []map[string]any `json:"diffs"`
	}
	json.Unmarshal(rr.Body.Bytes(), &resp)
	if len(resp.Diffs) != 1 {
		t.Fatalf("expected 1 diff target, got %d", len(resp.Diffs))
	}
}

func TestHandleDiff_AgentPruneAfterLastUninstall(t *testing.T) {
	s, _ := newTestServer(t)

	agentSource := uninstalledAgentsSource(t)
	agentTarget := filepath.Join(t.TempDir(), "claude-agents")
	if err := os.MkdirAll(agentTarget, 0o755); err != nil {
		t.Fatalf("mkdir agent target: %v", err)
	}
	if err := os.Symlink(filepath.Join(agentSource, "tutor.md"), filepath.Join(agentTarget, "tutor.md")); err != nil {
		t.Fatalf("seed orphan agent symlink: %v", err)
	}

	s.cfg.AgentsSource = agentSource
	s.cfg.Targets["claude"] = config.TargetConfig{
		Skills: &config.ResourceTargetConfig{Path: filepath.Join(t.TempDir(), "claude-skills")},
		Agents: &config.ResourceTargetConfig{Path: agentTarget},
	}
	if err := s.cfg.Save(); err != nil {
		t.Fatalf("save config: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/diff", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Diffs []struct {
			Target string `json:"target"`
			Items  []struct {
				Skill  string `json:"skill"`
				Action string `json:"action"`
				Kind   string `json:"kind"`
			} `json:"items"`
		} `json:"diffs"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal diff response: %v", err)
	}

	if len(resp.Diffs) != 1 {
		t.Fatalf("expected 1 diff target, got %d", len(resp.Diffs))
	}
	if resp.Diffs[0].Target != "claude" {
		t.Fatalf("expected claude target, got %q", resp.Diffs[0].Target)
	}
	if len(resp.Diffs[0].Items) != 1 {
		t.Fatalf("expected 1 diff item, got %d", len(resp.Diffs[0].Items))
	}
	item := resp.Diffs[0].Items[0]
	if item.Skill != "tutor.md" || item.Action != "prune" || item.Kind != "agent" {
		t.Fatalf("unexpected diff item: %+v", item)
	}
}

// Refs #391: the Sync tab listed every converted extension agent as pending.
func TestHandleDiff_AgentExtensionOutputsAreNotPending(t *testing.T) {
	s, _ := newTestServer(t)

	agentSource := filepath.Join(t.TempDir(), "agents")
	agentTarget := filepath.Join(t.TempDir(), "codex-agents")
	if err := os.MkdirAll(agentSource, 0o755); err != nil {
		t.Fatalf("mkdir agent source: %v", err)
	}
	srcFile := filepath.Join(agentSource, "reviewer.md")
	if err := os.WriteFile(srcFile, []byte("# Reviewer"), 0o644); err != nil {
		t.Fatalf("write agent: %v", err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "reviewer.md", AbsPath: srcFile, RelPath: "reviewer.md"}}
	spec := &sync.ExtensionSpec{Run: []string{"cat"}, Dir: agentSource, Name: "id", OutputExt: "toml"}
	if _, err := sync.SyncAgentsTransform(agents, agentSource, agentTarget, "copy", spec, false, false); err != nil {
		t.Fatalf("seed converted output: %v", err)
	}

	writeExtension(t, s.extensionsDir(), "id")
	s.cfg.AgentsSource = agentSource
	s.cfg.Targets["codex"] = config.TargetConfig{
		Skills: &config.ResourceTargetConfig{Path: filepath.Join(t.TempDir(), "codex-skills")},
		Agents: &config.ResourceTargetConfig{Path: agentTarget, Extension: "id"},
	}
	if err := s.cfg.Save(); err != nil {
		t.Fatalf("save config: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/diff", nil)
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "reviewer") || strings.Contains(rr.Body.String(), "(agent extension)") {
		t.Fatalf("converted agent should not be pending: %s", rr.Body.String())
	}
}

// A link to another tool's skill is listed with the target's local skills,
// marked so the dashboard does not offer to collect it; a folder that holds
// no skill is not listed.
func TestComputeTargetDiff_ListsAnotherToolsSkill(t *testing.T) {
	for _, mode := range []string{"merge", "copy", "replaced copy"} {
		t.Run(mode, func(t *testing.T) {
			source, target, other := t.TempDir(), t.TempDir(), t.TempDir()
			for _, dir := range []string{filepath.Join(source, "alpha"), filepath.Join(other, "ext"), filepath.Join(target, "mlops", "axolotl")} {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: x\n---\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.MkdirAll(filepath.Join(target, "notes"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(other, "ext"), filepath.Join(target, "ext")); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			if mode == "replaced copy" {
				mode = "copy"
				if err := sync.WriteManifest(target, &sync.Manifest{Managed: map[string]string{"ext": "checksum"}}); err != nil {
					t.Fatal(err)
				}
			}
			discovered, err := sync.DiscoverSourceSkills(source)
			if err != nil {
				t.Fatal(err)
			}

			dt := (&Server{}).computeTargetDiff("claude", config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: mode}}, discovered, "merge", source, nil)

			var local []diffItem
			for _, item := range dt.Items {
				if item.Action == "local" || item.Skill == "ext" {
					local = append(local, item)
				}
			}
			want := []diffItem{
				{Skill: "ext", Action: "local", Reason: sync.ForeignSkillReason, Kind: kindSkill, Foreign: true},
				{Skill: "mlops__axolotl", Action: "local", Reason: "local only", Kind: kindSkill},
			}
			if !slices.Equal(local, want) {
				t.Fatalf("local items = %+v, want %+v", local, want)
			}
		})
	}
}

// Sync keeps a same-name link from another tool, broken or not, and a folder
// that is only named like skillshare's, so the diff must not predict an update,
// a new copy or a prune.
func TestComputeTargetDiff_KeepsEntriesSkillshareDidNotCreate(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			source, target, other := t.TempDir(), t.TempDir(), t.TempDir()
			for _, dir := range []string{filepath.Join(source, "alpha"), filepath.Join(source, "beta"), filepath.Join(other, "alpha"), filepath.Join(target, "team__shared")} {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: "+filepath.Base(dir)+"\n---\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(filepath.Join(other, "alpha"), filepath.Join(target, "alpha")); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			if err := os.Symlink(filepath.Join(other, "gone"), filepath.Join(target, "beta")); err != nil {
				t.Fatal(err)
			}
			discovered, err := sync.DiscoverSourceSkills(source)
			if err != nil {
				t.Fatal(err)
			}

			dt := (&Server{}).computeTargetDiff("claude", config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: mode}}, discovered, "merge", source, nil)

			got := map[string]string{}
			for _, item := range dt.Items {
				got[item.Skill] = item.Action + ": " + item.Reason
			}
			want := map[string]string{"alpha": "skip: " + sync.ForeignLinkReason, "beta": "skip: " + sync.ForeignLinkReason, "team__shared": "local: local only"}
			if !maps.Equal(got, want) {
				t.Fatalf("items = %v, want %v", got, want)
			}
		})
	}
}

// After the source moves and the old checkout stays, a link sync made earlier
// is recorded but still resolves outside the source. Prune keeps a live
// external link, so the diff must not count it as a removal.
func TestComputeTargetDiff_KeepsRecordedLinkThatStillResolvesElsewhere(t *testing.T) {
	source, target, oldSource := t.TempDir(), t.TempDir(), t.TempDir()
	for _, name := range []string{"live", "gone"} {
		if err := os.MkdirAll(filepath.Join(oldSource, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(oldSource, name), filepath.Join(target, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	if err := os.RemoveAll(filepath.Join(oldSource, "gone")); err != nil {
		t.Fatal(err)
	}
	if err := sync.WriteManifest(target, &sync.Manifest{Managed: map[string]string{"live": "symlink", "gone": "symlink"}}); err != nil {
		t.Fatal(err)
	}

	dt := (&Server{}).computeTargetDiff("claude", config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "merge"}}, nil, "merge", source, nil)

	if len(dt.Items) != 1 || dt.Items[0].Skill != "gone" || dt.Items[0].Action != "prune" {
		t.Fatalf("items = %+v, want only the broken link pruned", dt.Items)
	}
}

// Prune treats a link it cannot follow as broken, not only one whose
// destination is missing. A recorded link that loops is removed by sync, so the
// diff must list it.
func TestComputeTargetDiff_ListsRecordedLinkThatCannotBeFollowed(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	loop := filepath.Join(target, "loop")
	if err := os.Symlink(loop, loop); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := sync.WriteManifest(target, &sync.Manifest{Managed: map[string]string{"loop": "symlink"}}); err != nil {
		t.Fatal(err)
	}

	dt := (&Server{}).computeTargetDiff("claude", config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "merge"}}, nil, "merge", source, nil)

	if len(dt.Items) != 1 || dt.Items[0].Skill != "loop" || dt.Items[0].Action != "prune" {
		t.Fatalf("items = %+v, want the looping link pruned", dt.Items)
	}
}

// Sync to copy or merge replaces a link to the source with an empty folder, so
// both diff endpoints list every selected skill as new. Symlink mode keeps the
// link and has nothing to do.
func TestHandleDiff_LinkToSource(t *testing.T) {
	for mode, want := range map[string][]diffItem{
		"symlink": {},
		"merge":   {{Skill: "notes", Action: "link", Reason: "source only", Kind: kindSkill}, {Skill: "red__plan", Action: "link", Reason: "source only", Kind: kindSkill}},
		"copy":    {{Skill: "notes", Action: "link", Reason: "source only", Kind: kindSkill}, {Skill: "red__plan", Action: "link", Reason: "source only", Kind: kindSkill}},
	} {
		t.Run(mode, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "skills")
			s, source := newTestServer(t)
			for _, name := range []string{"notes", "red/plan", "diary"} {
				addSkill(t, source, name)
			}
			if err := os.Symlink(source, target); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			s.cfg.Targets = map[string]config.TargetConfig{"claude": {Skills: &config.ResourceTargetConfig{Path: target, Mode: mode, Exclude: []string{"diary"}}}}
			if err := s.cfg.Save(); err != nil {
				t.Fatal(err)
			}

			for _, path := range []string{"/api/diff", "/api/diff/stream"} {
				rr := httptest.NewRecorder()
				s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
				body := rr.Body.String()
				if path == "/api/diff/stream" {
					_, body, _ = strings.Cut(body, "event: done\ndata: ")
				}
				var resp struct {
					Diffs []diffTarget `json:"diffs"`
				}
				if err := json.NewDecoder(strings.NewReader(body)).Decode(&resp); err != nil {
					t.Fatalf("%s: %v in %s", path, err, rr.Body.String())
				}
				if len(resp.Diffs) != 1 {
					t.Fatalf("%s: diffs = %+v, want one target", path, resp.Diffs)
				}
				got := resp.Diffs[0].Items
				slices.SortFunc(got, func(a, b diffItem) int { return strings.Compare(a.Skill, b.Skill) })
				if !slices.Equal(got, want) {
					t.Errorf("%s: items = %+v, want %+v", path, got, want)
				}
			}
		})
	}
}

// A link that leads nowhere is reported once, as the CLI diff does, instead
// of every skill showing as missing.
func TestComputeTargetDiff_BrokenTargetLinkReportedOnce(t *testing.T) {
	source := t.TempDir()
	addSkill(t, source, "alpha")
	addSkill(t, source, "beta")
	target := filepath.Join(t.TempDir(), "skills")
	if err := os.Symlink(filepath.Join(t.TempDir(), "gone"), target); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	discovered, err := sync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}

	dt := (&Server{}).computeTargetDiff("claude", config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target}}, discovered, "merge", source, nil)

	if len(dt.Items) != 1 || dt.Items[0].Action != "skip" {
		t.Errorf("items = %+v, want one skip for the whole folder", dt.Items)
	}
}

// Sync prunes nothing while a followed source link is unavailable, so the
// dashboard diff must not offer to prune that link's entries.
func TestHandleDiff_UnavailableSourceLinkListsNoPrunes(t *testing.T) {
	target := t.TempDir()
	s, src := newTestServerWithTargets(t, map[string]string{"claude": target})
	s.cfg.FollowSourceLinks = true
	if err := s.saveConfig(); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "gone"), filepath.Join(src, "_dev")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(src, "_dev", "foo"), filepath.Join(target, "_dev__foo")); err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/diff", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "_dev__foo") {
		t.Fatalf("diff offers to prune the unavailable link's entry: %s", rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"unavailable_source_links":["_dev"]`) {
		t.Fatalf("diff does not name the unavailable link: %s", rr.Body.String())
	}
}
