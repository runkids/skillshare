package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
)

type changesResponse struct {
	Groups []struct {
		Targets []string `json:"targets"`
		Files   []struct {
			Path   string `json:"path"`
			Status string `json:"status"`
			Diff   string `json:"diff"`
		} `json:"files"`
	} `json:"groups"`
}

// copyTargets configures each name as a copy-mode target in its own folder.
func copyTargets(t *testing.T, s *Server, naming string, names ...string) {
	t.Helper()
	for _, name := range names {
		s.cfg.Targets[name] = config.TargetConfig{Skills: &config.ResourceTargetConfig{
			Path: filepath.Join(t.TempDir(), name), Mode: "copy", TargetNaming: naming,
		}}
	}
	if err := s.cfg.Save(); err != nil {
		t.Fatalf("save config: %v", err)
	}
}

func syncCopy(t *testing.T, s *Server, source, name string) {
	t.Helper()
	if _, err := ssync.SyncTargetCopy(name, s.cfg.Targets[name], source, false, false); err != nil {
		t.Fatalf("sync %s: %v", name, err)
	}
}

func writeSkillFile(t *testing.T, source, rel, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(source, filepath.FromSlash(rel)), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func getChanges(t *testing.T, s *Server, query string) (*httptest.ResponseRecorder, changesResponse) {
	t.Helper()
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/diff/changes?"+query, nil))
	var resp changesResponse
	if rr.Code == http.StatusOK {
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode: %v", err)
		}
	}
	return rr, resp
}

func TestHandleDiffChanges_SameCopiesShareOneGroup(t *testing.T) {
	s, src := newTestServer(t)
	copyTargets(t, s, "", "codex", "cursor")
	addSkill(t, src, "alpha")
	syncCopy(t, s, src, "codex")
	syncCopy(t, s, src, "cursor")
	writeSkillFile(t, src, "alpha/SKILL.md", "---\nname: alpha\n---\n# alpha v2")

	rr, resp := getChanges(t, s, "name=alpha&target=codex&target=cursor")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if len(resp.Groups) != 1 || strings.Join(resp.Groups[0].Targets, ",") != "codex,cursor" {
		t.Fatalf("expected one group for codex and cursor, got %+v", resp.Groups)
	}
	files := resp.Groups[0].Files
	if len(files) != 1 || files[0].Path != "SKILL.md" || files[0].Status != "modified" || !strings.Contains(files[0].Diff, "v2") {
		t.Fatalf("expected SKILL.md modified to v2, got %+v", files)
	}
}

func TestHandleDiffChanges_DifferentCopiesSplitIntoGroups(t *testing.T) {
	s, src := newTestServer(t)
	copyTargets(t, s, "", "codex", "cursor")
	addSkill(t, src, "alpha")
	syncCopy(t, s, src, "codex")
	writeSkillFile(t, src, "alpha/SKILL.md", "---\nname: alpha\n---\n# alpha v2")
	syncCopy(t, s, src, "cursor")
	writeSkillFile(t, src, "alpha/SKILL.md", "---\nname: alpha\n---\n# alpha v3")

	_, resp := getChanges(t, s, "name=alpha&target=codex&target=cursor")
	if len(resp.Groups) != 2 {
		t.Fatalf("expected codex and cursor in separate groups, got %+v", resp.Groups)
	}
}

func TestHandleDiffChanges_PrefixedNameIsNotAChange(t *testing.T) {
	s, src := newTestServer(t)
	copyTargets(t, s, "prefixed", "codex")
	addTrackedRepo(t, src, "_emil-design")
	addSkillNested(t, src, "_emil-design/skills/prototype")
	syncCopy(t, s, src, "codex")
	writeSkillFile(t, src, "_emil-design/skills/prototype/notes.md", "new notes")

	rr, resp := getChanges(t, s, "name=emil-design-prototype&target=codex")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if len(resp.Groups) != 1 {
		t.Fatalf("expected one group, got %+v", resp.Groups)
	}
	files := resp.Groups[0].Files
	if len(files) != 1 || files[0].Path != "notes.md" || files[0].Status != "added" {
		t.Fatalf("expected only notes.md added, got %+v", files)
	}
}

func TestHandleDiffChanges_LeavesOutIgnoredFiles(t *testing.T) {
	s, src := newTestServer(t)
	s.cfg.Ignore = []string{"notes.md"}
	copyTargets(t, s, "", "codex")
	addSkill(t, src, "alpha")
	syncCopy(t, s, src, "codex")
	writeSkillFile(t, src, "alpha/SKILL.md", "---\nname: alpha\n---\n# alpha v2")
	writeSkillFile(t, src, "alpha/notes.md", "not copied")

	_, resp := getChanges(t, s, "name=alpha&target=codex")
	if len(resp.Groups) != 1 || len(resp.Groups[0].Files) != 1 || resp.Groups[0].Files[0].Path != "SKILL.md" {
		t.Fatalf("expected only SKILL.md, got %+v", resp.Groups)
	}
}

func TestHandleDiffChanges_TargetInheritsCopyMode(t *testing.T) {
	s, src := newTestServer(t)
	s.cfg.Mode = "copy"
	s.cfg.Targets["codex"] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: filepath.Join(t.TempDir(), "codex")}}
	if err := s.cfg.Save(); err != nil {
		t.Fatalf("save config: %v", err)
	}
	addSkill(t, src, "alpha")
	writeSkillFile(t, src, "alpha/SKILL.md", "---\nname: alpha\n---\n# alpha v2")

	rr, resp := getChanges(t, s, "name=alpha&target=codex")
	if rr.Code != http.StatusOK || len(resp.Groups) != 1 || resp.Groups[0].Files[0].Status != "added" {
		t.Fatalf("expected SKILL.md added, got %d %s", rr.Code, rr.Body.String())
	}
}

func TestHandleDiffChanges_UnknownSkill(t *testing.T) {
	s, _ := newTestServer(t)
	copyTargets(t, s, "", "codex")

	rr, _ := getChanges(t, s, "name=missing&target=codex")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleDiffChanges_AgentCopy(t *testing.T) {
	s, _ := newTestServer(t)
	agentsDir := t.TempDir()
	s.cfg.Targets["claude"] = config.TargetConfig{
		Skills: &config.ResourceTargetConfig{Path: t.TempDir()},
		Agents: &config.ResourceTargetConfig{Path: agentsDir, Mode: "copy"},
	}
	if err := s.cfg.Save(); err != nil {
		t.Fatalf("save config: %v", err)
	}
	addAgentFile(t, s.agentsSource(), "reviewer.md")
	writeSkillFile(t, agentsDir, "reviewer.md", "# old reviewer")

	rr, resp := getChanges(t, s, "kind=agent&name=reviewer.md&target=claude")
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if len(resp.Groups) != 1 || len(resp.Groups[0].Files) != 1 {
		t.Fatalf("expected one changed file, got %+v", resp.Groups)
	}
	f := resp.Groups[0].Files[0]
	if f.Path != "reviewer.md" || f.Status != "modified" || !strings.Contains(f.Diff, "old reviewer") {
		t.Fatalf("expected reviewer.md modified from the old copy, got %+v", f)
	}
}

func TestHandleDiffChanges_AgentLinkIsNotACopy(t *testing.T) {
	s, _ := newTestServer(t)
	s.cfg.Targets["claude"] = config.TargetConfig{
		Skills: &config.ResourceTargetConfig{Path: t.TempDir()},
		Agents: &config.ResourceTargetConfig{Path: t.TempDir(), Mode: "merge"},
	}
	if err := s.cfg.Save(); err != nil {
		t.Fatalf("save config: %v", err)
	}
	addAgentFile(t, s.agentsSource(), "reviewer.md")

	rr, _ := getChanges(t, s, "kind=agent&name=reviewer.md&target=claude")
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for a target that links agents, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleDiffChanges_ExtraCopy(t *testing.T) {
	tgt := t.TempDir()
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: tgt, Mode: "copy"}}}
	s, src := newTestServerWithExtras(t, []config.ExtraConfig{extra}, "")
	writeSkillFile(t, config.ResolveExtrasSourceDir(extra, "", src), "a.md", "new rule\n")
	writeSkillFile(t, tgt, "a.md", "old rule\n")

	rr, resp := getChanges(t, s, "kind=extra&name=rules&file=a.md&target="+url.QueryEscape(tgt))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if len(resp.Groups) != 1 || len(resp.Groups[0].Files) != 1 || resp.Groups[0].Files[0].Status != "modified" {
		t.Fatalf("expected a.md modified, got %+v", resp.Groups)
	}
}

func TestHandleDiffChanges_ExtraFileAppend(t *testing.T) {
	tgt := t.TempDir()
	extra := config.ExtraConfig{Name: "team", File: "AGENTS.md", Targets: []config.ExtraTargetConfig{{Path: tgt, As: "CLAUDE.md", Mode: "append"}}}
	s, src := newTestServerWithExtras(t, []config.ExtraConfig{extra}, "")
	writeSkillFile(t, config.ResolveExtrasSourceDir(extra, "", src), "AGENTS.md", "team rule\n")
	writeSkillFile(t, tgt, "CLAUDE.md", "# Mine\n")

	rr, resp := getChanges(t, s, "kind=extra&name=team&file=CLAUDE.md&target="+url.QueryEscape(tgt))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if len(resp.Groups) != 1 || len(resp.Groups[0].Files) != 1 || !strings.Contains(resp.Groups[0].Files[0].Diff, "+ team rule") {
		t.Fatalf("expected the appended block, got %+v", resp.Groups)
	}
}

func TestHandleDiffChanges_ExtraFileInPlaceOfLink(t *testing.T) {
	tgt := t.TempDir()
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: tgt, Mode: "merge"}}}
	s, src := newTestServerWithExtras(t, []config.ExtraConfig{extra}, "")
	writeSkillFile(t, config.ResolveExtrasSourceDir(extra, "", src), "a.md", "new rule\n")
	writeSkillFile(t, tgt, "a.md", "my rule\n")

	rr, resp := getChanges(t, s, "kind=extra&name=rules&file=a.md&target="+url.QueryEscape(tgt))
	if rr.Code != http.StatusOK || len(resp.Groups) != 1 || len(resp.Groups[0].Files) != 1 || resp.Groups[0].Files[0].Status != "modified" {
		t.Fatalf("expected the file standing in the link's place to differ, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleDiffChanges_ExtraWithExtensionIsNotACopy(t *testing.T) {
	tgt := t.TempDir()
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: tgt, Extension: "x"}}}
	s, _ := newTestServerWithExtras(t, []config.ExtraConfig{extra}, "")

	rr, _ := getChanges(t, s, "kind=extra&name=rules&file=a.md&target="+url.QueryEscape(tgt))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for a converted extra, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleDiffChanges_ProjectExtraUsesTheProjectsFolders(t *testing.T) {
	extra := config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: ".cursor/rules", Mode: "copy"}}}
	s, root := newTestProjectServerWithExtras(t, []config.ExtraConfig{extra})
	src, tgt := filepath.Join(root, ".skillshare", "extras", "rules"), filepath.Join(root, ".cursor", "rules")
	os.MkdirAll(src, 0755)
	os.MkdirAll(tgt, 0755)
	writeSkillFile(t, src, "a.md", "new rule\n")
	writeSkillFile(t, tgt, "a.md", "old rule\n")
	t.Chdir(t.TempDir()) // the relative target resolves against the project, not the working folder

	rr, resp := getChanges(t, s, "kind=extra&name=rules&file=a.md&target=.cursor/rules")
	if rr.Code != http.StatusOK || len(resp.Groups) != 1 || len(resp.Groups[0].Files) != 1 || !strings.Contains(resp.Groups[0].Files[0].Diff, "+ new rule") {
		t.Fatalf("expected the project copy diffed against the project source, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleDiffChanges_ProjectAgentUsesTheProjectsFolders(t *testing.T) {
	s, root := newProjectTargetServer(t, []config.ProjectTargetEntry{{Name: "claude", Agents: &config.ResourceTargetConfig{Mode: "copy"}}})
	addAgentFile(t, s.agentsSource(), "reviewer.md")
	agentsDir := filepath.Join(root, ".claude", "agents")
	os.MkdirAll(agentsDir, 0755)
	writeSkillFile(t, agentsDir, "reviewer.md", "# old reviewer")
	t.Chdir(t.TempDir()) // the built-in agents folder resolves against the project, not the working folder

	rr, resp := getChanges(t, s, "kind=agent&name=reviewer.md&target=claude")
	if rr.Code != http.StatusOK || len(resp.Groups) != 1 || len(resp.Groups[0].Files) != 1 || !strings.Contains(resp.Groups[0].Files[0].Diff, "old reviewer") {
		t.Fatalf("expected the project's agent copy diffed, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleDiffChanges_LargePrefixedCopiesSplitIntoGroups(t *testing.T) {
	s, src := newTestServer(t)
	copyTargets(t, s, "prefixed", "codex", "cursor")
	addTrackedRepo(t, src, "_emil-design")
	addSkillNested(t, src, "_emil-design/skills/prototype")
	const path = "_emil-design/skills/prototype/SKILL.md"
	body := "---\nname: prototype\n---\n" + strings.Repeat("x", 1_000_000) + "\n"
	writeSkillFile(t, src, path, body+"first\n")
	syncCopy(t, s, src, "codex")
	writeSkillFile(t, src, path, body+"second\n")
	syncCopy(t, s, src, "cursor")
	writeSkillFile(t, src, path, body+"third\n")

	_, resp := getChanges(t, s, "name=emil-design-prototype&target=codex&target=cursor")
	if len(resp.Groups) != 2 {
		t.Fatalf("expected separate groups, got %d", len(resp.Groups))
	}
	for _, group := range resp.Groups {
		if len(group.Files) != 1 || !strings.Contains(group.Files[0].Diff, "+ third") {
			t.Errorf("missing body edit for %v", group.Targets)
		}
	}
}
