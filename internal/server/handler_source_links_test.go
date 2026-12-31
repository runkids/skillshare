package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/sync"
	"skillshare/internal/testutil"
	"skillshare/internal/trash"
	"skillshare/internal/utils"
)

func postSourceLink(t *testing.T, s *Server, body sourceLinkRequest) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/source-links", bytes.NewReader(b)))
	return rr
}

func TestHandleCreateSourceLink_Success(t *testing.T) {
	s, src := newTestServer(t)
	target := t.TempDir()
	rr := postSourceLink(t, s, sourceLinkRequest{Path: target})
	if rr.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rr.Code, rr.Body.String())
	}
	var res struct{ Path, Target, Kind, Warning string }
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Path != filepath.Join(src, "_"+filepath.Base(target)) || res.Target != target || (res.Kind != "symlink" && (runtime.GOOS != "windows" || res.Kind != "junction")) || res.Warning != "target is not a git checkout" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if !utils.IsSymlinkOrJunction(res.Path) {
		t.Fatal("created entry is not a link")
	}
	if got, err := utils.ResolveLinkTarget(res.Path); err != nil || got != target {
		t.Fatalf("link = %q, %v", got, err)
	}
	if s.cfg.FollowSourceLinks || s.skillsWalk().Follow != nil {
		t.Fatal("link must not silently enable following")
	}
}

func TestHandleCreateSourceLink_TildePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Chdir(t.TempDir())

	s, src := newTestServer(t)
	target := filepath.Join(home, "dev", "kit")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}

	rr := postSourceLink(t, s, sourceLinkRequest{Path: "~/dev/kit"})
	if rr.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rr.Code, rr.Body.String())
	}
	var res struct{ Path, Target string }
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Path != filepath.Join(src, "_kit") || res.Target != target {
		t.Fatalf("unexpected result: %+v", res)
	}
	if got, err := utils.ResolveLinkTarget(res.Path); err != nil || got != target {
		t.Fatalf("link = %q, %v", got, err)
	}
}

func TestHandleCreateSourceLink_GuardRefusal(t *testing.T) {
	s, src := newTestServer(t)
	for _, tc := range []struct{ path, reason string }{
		{src, "target is the source or a parent of it"},
		{filepath.Join(src, "child"), "target is inside the source"},
		{filepath.Join(t.TempDir(), "missing"), "target is missing"},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			rr := postSourceLink(t, s, sourceLinkRequest{Path: tc.path, Name: "_refused", Enable: true})
			if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), tc.reason) {
				t.Fatalf("got %d: %s", rr.Code, rr.Body.String())
			}
			if s.cfg.FollowSourceLinks {
				t.Fatal("refused creation must not enable following")
			}
		})
	}
}

func TestHandleCreateSourceLink_EnableFailureRollsBackLink(t *testing.T) {
	s, src := newTestServer(t)
	cfgPath := config.ConfigPath()
	if err := os.Chmod(cfgPath, 0444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(cfgPath, 0644) })
	if f, err := os.OpenFile(cfgPath, os.O_WRONLY, 0); err == nil {
		f.Close()
		t.Skip("requires file write permissions to be enforced")
	}
	target := t.TempDir()
	addSkill(t, target, "linked-skill")
	rr := postSourceLink(t, s, sourceLinkRequest{Path: target, Name: "_team", Enable: true})
	if rr.Code != http.StatusInternalServerError || !strings.Contains(rr.Body.String(), "failed to enable follow_source_links") {
		t.Fatalf("got %d: %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Lstat(filepath.Join(src, "_team")); !os.IsNotExist(err) {
		t.Fatalf("link left behind after enable failure: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "linked-skill", "SKILL.md")); err != nil {
		t.Fatalf("rollback touched the target: %v", err)
	}
}

func TestHandleCreateSourceLink_Enable(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(map[bool]string{false: "global", true: "project"}[project], func(t *testing.T) {
			s, src := newTestServer(t)
			if project {
				root := t.TempDir()
				src = t.TempDir()
				pcfg := &config.ProjectConfig{Sources: config.ProjectSources{Skills: src}}
				if err := pcfg.Save(root); err != nil {
					t.Fatal(err)
				}
				s = NewProject(s.cfg, pcfg, root, "127.0.0.1:0", "", "")
			}
			target := t.TempDir()
			addSkill(t, target, "linked-skill")
			rr := postSourceLink(t, s, sourceLinkRequest{Path: target, Name: "_team", Enable: true})
			if rr.Code != http.StatusOK {
				t.Fatalf("got %d: %s", rr.Code, rr.Body.String())
			}
			if s.skillsWalk().Follow == nil {
				t.Fatal("follow snapshot not refreshed")
			}
			skills, err := sync.DiscoverSourceSkills(src, s.skillsWalk())
			if err != nil || len(skills) != 1 {
				t.Fatalf("skills not followed: %v, %v", skills, err)
			}
			if project {
				cfg, err := config.LoadProject(s.projectRoot)
				if err != nil || !cfg.FollowSourceLinks || s.cfg.FollowSourceLinks {
					t.Fatalf("project config not enabled independently: %+v, %v", cfg, err)
				}
			} else {
				cfg, err := config.Load()
				if err != nil || !cfg.FollowSourceLinks {
					t.Fatalf("global config not enabled: %+v, %v", cfg, err)
				}
			}
		})
	}
}

func TestHandleCreateSourceLink_SyncTargetRefusal(t *testing.T) {
	target := t.TempDir()
	s, _ := newTestServerWithTargets(t, map[string]string{"custom": target})
	rr := postSourceLink(t, s, sourceLinkRequest{Path: target})
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "target overlaps sync target "+target) {
		t.Fatalf("got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleRemoveSourceLink(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for key, value := range (&testutil.Sandbox{Home: home}).MachineEnv() {
		t.Setenv(key, value)
	}
	t.Run("global", func(t *testing.T) {
		s, src := newTestServer(t)
		target := t.TempDir()
		addSkill(t, target, "kept")
		if rr := postSourceLink(t, s, sourceLinkRequest{Path: target, Name: "_team"}); rr.Code != http.StatusOK {
			t.Fatal(rr.Body.String())
		}
		initGitRepo(t, target)
		s.skillsStore.Set("_team", &install.MetadataEntry{Source: "https://example.invalid/team.git", Tracked: true})
		s.skillsStore.Set("_other", &install.MetadataEntry{Source: "keep", Tracked: true})
		s.skillsStore.AuditAccepted = map[string][]string{"_team/kept": {"accepted"}, "_other": {"keep"}}
		if err := s.skillsStore.Save(src); err != nil {
			t.Fatal(err)
		}
		// A CLI write while the dashboard is open must survive unlink and later saves.
		latest, err := install.LoadMetadata(src)
		if err != nil {
			t.Fatal(err)
		}
		latest.Set("_cli", &install.MetadataEntry{Source: "https://example.invalid/cli.git", Tracked: true})
		latest.AuditAccepted["_cli/member"] = []string{"cli-accepted"}
		if err := latest.Save(src); err != nil {
			t.Fatal(err)
		}
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodDelete, "/api/source-links/_team", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("got %d: %s", rr.Code, rr.Body.String())
		}
		if _, err := os.Lstat(filepath.Join(src, "_team")); !os.IsNotExist(err) {
			t.Fatalf("link still exists: %v", err)
		}
		if _, err := os.Stat(filepath.Join(target, "kept", "SKILL.md")); err != nil {
			t.Fatalf("target modified: %v", err)
		}
		var body struct{ Warning string }
		if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil || body.Warning != "" {
			t.Fatalf("healthy unlink warned: %s %v", rr.Body.String(), err)
		}
		// A later save must not resurrect the declaration from the server cache.
		if err := s.skillsStore.Save(src); err != nil {
			t.Fatal(err)
		}
		saved, err := install.LoadMetadata(src)
		if err != nil || saved.Has("_team") || !saved.Has("_other") || !reflect.DeepEqual(saved.Get("_cli"), latest.Get("_cli")) || !reflect.DeepEqual(saved.AuditAccepted["_cli/member"], latest.AuditAccepted["_cli/member"]) || len(saved.AuditAccepted) != 2 {
			t.Fatalf("unlink record resurrected: %+v, %v", saved, err)
		}
		items := trash.List(s.trashBase())
		if len(items) != 1 {
			t.Fatalf("link not trashed: %v", items)
		}
	})
	t.Run("project", func(t *testing.T) {
		s, root := newProjectTargetServer(t, nil)
		target := t.TempDir()
		if rr := postSourceLink(t, s, sourceLinkRequest{Path: target, Name: "_team"}); rr.Code != http.StatusOK {
			t.Fatal(rr.Body.String())
		}
		giPath := filepath.Join(root, ".skillshare", ".gitignore")
		raw, err := os.ReadFile(giPath)
		if err != nil || !strings.Contains(string(raw), "\n/skills/_team\n") {
			t.Fatalf("project link not added to .gitignore: %q, %v", raw, err)
		}
		s.skillsStore.Set("_team", &install.MetadataEntry{Source: "vendor", Tracked: true})
		source := s.projectCfg.EffectiveSkillsSource(root)
		if err := s.skillsStore.Save(source); err != nil {
			t.Fatal(err)
		}
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodDelete, "/api/source-links/_team", nil))
		loaded, err := install.LoadMetadata(source)
		if rr.Code != http.StatusOK || err != nil || s.skillsStore.Has("_team") || loaded.Has("_team") {
			t.Fatalf("project record retained: %d %s %v", rr.Code, rr.Body.String(), err)
		}
		if entry := trash.FindByName(s.trashBase(), "_team"); entry == nil {
			t.Fatal("project link not trashed")
		}
		if raw, err := os.ReadFile(giPath); err != nil || strings.Contains(string(raw), "_team") {
			t.Fatalf("project unlink left _team in .gitignore: %q, %v", raw, err)
		}
		// Restoring the link from trash through the dashboard re-adds its .gitignore rule.
		restoreRR := httptest.NewRecorder()
		s.handler.ServeHTTP(restoreRR, httptest.NewRequest(http.MethodPost, "/api/trash/_team/restore", nil))
		if restoreRR.Code != http.StatusOK {
			t.Fatalf("restore failed: %d %s", restoreRR.Code, restoreRR.Body.String())
		}
		if raw, err := os.ReadFile(giPath); err != nil || !strings.Contains(string(raw), "\n/skills/_team\n") {
			t.Fatalf("project trash restore did not re-add _team to .gitignore: %q, %v", raw, err)
		}
	})
}

func TestHandleCreateSourceLink_GlobalDoesNotCreateGitignore(t *testing.T) {
	s, src := newTestServer(t)
	if rr := postSourceLink(t, s, sourceLinkRequest{Path: t.TempDir(), Name: "_team"}); rr.Code != http.StatusOK {
		t.Fatal(rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(src, ".gitignore")); !os.IsNotExist(err) {
		t.Fatalf("global source link unexpectedly created .gitignore: %v", err)
	}
}

func TestHandleCreateSourceLink_ProjectGitignoreFailureWarnsPartial(t *testing.T) {
	s, root := newProjectTargetServer(t, nil)
	giPath := filepath.Join(root, ".skillshare", ".gitignore")
	if err := os.WriteFile(giPath, []byte(""), 0444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(giPath, 0644) })
	if f, err := os.OpenFile(giPath, os.O_WRONLY, 0); err == nil {
		f.Close()
		t.Skip("requires file write permissions to be enforced")
	}
	target := t.TempDir()
	initGitRepo(t, target)
	rr := postSourceLink(t, s, sourceLinkRequest{Path: target, Name: "_team"})
	if rr.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rr.Code, rr.Body.String())
	}
	var body struct{ Warning string }
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil || !strings.Contains(body.Warning, "Linked, but .gitignore may not protect this link") {
		t.Fatalf("missing gitignore warning: %s %v", rr.Body.String(), err)
	}
	entries, err := oplog.Read(s.configPath(), oplog.OpsFile, 10)
	if err != nil || len(entries) == 0 || entries[0].Command != "link" || entries[0].Status != "partial" {
		t.Fatalf("expected partial link oplog entry, got %+v %v", entries, err)
	}
}

func TestHandleRemoveSourceLink_StaleSelection(t *testing.T) {
	s, src := newTestServer(t)
	for _, name := range []string{"dev", "_dev"} {
		rr := postSourceLink(t, s, sourceLinkRequest{Path: t.TempDir(), Name: name})
		if rr.Code != http.StatusOK {
			t.Fatalf("create %s: %s", name, rr.Body.String())
		}
	}
	for _, want := range []int{http.StatusOK, http.StatusBadRequest} {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodDelete, "/api/source-links/dev", nil))
		if rr.Code != want {
			t.Fatalf("got %d, want %d: %s", rr.Code, want, rr.Body.String())
		}
	}
	if _, err := os.Lstat(filepath.Join(src, "_dev")); err != nil {
		t.Fatal(err)
	}
}

func TestHandleRemoveSourceLink_NonLink(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "plain")
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodDelete, "/api/source-links/plain", nil))
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "plain is not a link") {
		t.Fatalf("got %d: %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(src, "plain", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
}

func TestHandleRemoveSourceLink_MetadataReloadFailure(t *testing.T) {
	s, src := newTestServer(t)
	target := t.TempDir()
	addSkill(t, target, "kept")
	if rr := postSourceLink(t, s, sourceLinkRequest{Path: target, Name: "_team"}); rr.Code != http.StatusOK {
		t.Fatal(rr.Body.String())
	}
	s.skillsStore.Set("_team", &install.MetadataEntry{Source: "https://example.invalid/team.git", Tracked: true})
	invalid := []byte("invalid metadata from interrupted external write")
	if err := os.WriteFile(install.MetadataPath(src), invalid, 0644); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodDelete, "/api/source-links/_team", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("unlink already succeeded: %d %s", rr.Code, rr.Body.String())
	}
	var body struct {
		Success bool
		Warning string
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil || !body.Success || !strings.Contains(body.Warning, "Unlinked, but could not update metadata") {
		t.Fatalf("partial unlink hidden: %s %v", rr.Body.String(), err)
	}
	entries, err := oplog.Read(s.configPath(), oplog.OpsFile, 10)
	if err != nil || len(entries) == 0 || entries[0].Command != "unlink" || entries[0].Status != "partial" || entries[0].Message != body.Warning {
		t.Fatalf("partial unlink log: %+v %v", entries, err)
	}
	if _, err := os.Lstat(filepath.Join(src, "_team")); !os.IsNotExist(err) {
		t.Fatalf("link still exists: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "kept", "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(install.MetadataPath(src)); err != nil || !bytes.Equal(got, invalid) || !s.skillsStore.Has("_team") {
		t.Fatalf("reload failure saved stale metadata: %q, %v", got, err)
	}
}

func TestRestoreSourceLinkIgnoreFailure(t *testing.T) {
	s, root := newProjectTargetServer(t, nil)
	if rr := postSourceLink(t, s, sourceLinkRequest{Path: t.TempDir(), Name: "_team"}); rr.Code != http.StatusOK {
		t.Fatal(rr.Body.String())
	}
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodDelete, "/api/source-links/_team", nil))
	if rr.Code != http.StatusOK {
		t.Fatal(rr.Body.String())
	}
	path := filepath.Join(root, ".skillshare", ".gitignore")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0755); err != nil {
		t.Fatal(err)
	}
	rr = httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/trash/_team/restore", nil))
	var result struct {
		Success bool
		Warning string
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil || !result.Success || !strings.Contains(result.Warning, ".gitignore") {
		t.Fatalf("missing partial restore: %s", rr.Body.String())
	}
}

func TestUnlinkReportsIgnoreWarning(t *testing.T) {
	s, root := newProjectTargetServer(t, nil)
	if rr := postSourceLink(t, s, sourceLinkRequest{Path: t.TempDir(), Name: "_team"}); rr.Code != http.StatusOK {
		t.Fatal(rr.Body.String())
	}
	path := filepath.Join(root, ".skillshare", ".gitignore")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0755); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodDelete, "/api/source-links/_team", nil))
	var result struct {
		GitignoreWarning bool
		Warning          string
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil || !result.GitignoreWarning || !strings.Contains(result.Warning, ".gitignore") {
		t.Fatalf("missing ignore warning: %s", rr.Body.String())
	}
}
