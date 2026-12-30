package server

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/testutil"
	"skillshare/internal/utils"
)

func TestHandleInstallFromConfig_FollowsAdvancedProjectLock(t *testing.T) {
	s, project := newTestProjectServerWithExtras(t, nil)
	base := t.TempDir()
	remote := testutil.SetupBareRemoteRepo(t, base)
	testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{"demo/SKILL.md": "# Original\n"})
	source := "file://" + remote + "//demo"
	s.projectCfg.Skills = []config.SkillEntry{{Name: "demo", Source: source}}
	if err := s.projectCfg.Save(project); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))
	installed := filepath.Join(s.skillsSource(), "demo", "SKILL.md")
	if body, err := os.ReadFile(installed); err != nil || string(body) != "# Original\n" {
		t.Fatalf("initial install: %q, %v; response: %s", body, err, rr.Body.String())
	}

	seed := filepath.Join(base, "seed-main")
	if err := os.WriteFile(filepath.Join(seed, "demo", "SKILL.md"), []byte("# New pin\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, seed, "commit", "-am", "advance skill")
	testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
	lockDir := filepath.Join(project, ".skillshare")
	lock, err := install.LoadLock(lockDir)
	if err != nil {
		t.Fatal(err)
	}
	pin := lock.Skills["demo"]
	pin.Commit = strings.TrimSpace(testutil.RunGit(t, seed, "rev-parse", "HEAD"))
	lock.Skills["demo"] = pin
	if err := lock.Save(lockDir); err != nil {
		t.Fatal(err)
	}
	rr = httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))
	if body, err := os.ReadFile(installed); err != nil || string(body) != "# New pin\n" {
		t.Fatalf("dashboard did not follow advanced lock: %q, %v; response: %s", body, err, rr.Body.String())
	}
}

// A copy that follows a teammate's move keeps its edits, so it stays behind the
// pin, which must not go back to the commit of this copy (#1735).
func TestHandleInstallFromConfig_MovedCopyKeepsThePin(t *testing.T) {
	s, project := newTestProjectServerWithExtras(t, nil)
	s.cfg.Source = s.skillsSource() // as `ui -p` starts the server
	base := t.TempDir()
	remote := testutil.SetupBareRemoteRepo(t, base)
	testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{"demo/SKILL.md": "# Demo\n", "same/SKILL.md": "# Same\n"})
	source := "file://" + remote + "//"
	s.projectCfg.Skills = []config.SkillEntry{{Name: "demo", Source: source + "demo"}, {Name: "same", Source: source + "same"}}
	installAll := func() string {
		if err := s.projectCfg.Save(project); err != nil {
			t.Fatal(err)
		}
		rr := httptest.NewRecorder()
		s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))
		return rr.Body.String()
	}
	installAll()
	if err := os.WriteFile(filepath.Join(s.skillsSource(), "demo", "SKILL.md"), []byte("# Mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// The teammate updated demo and moved both.
	seed := filepath.Join(base, "seed-main")
	testutil.RunGit(t, seed, "commit", "--allow-empty", "-m", "advance")
	testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
	lockDir := filepath.Join(project, ".skillshare")
	lock, err := install.LoadLock(lockDir)
	if err != nil {
		t.Fatal(err)
	}
	pin := lock.Skills["demo"]
	pin.Commit = strings.TrimSpace(testutil.RunGit(t, seed, "rev-parse", "HEAD"))
	lock.Skills = map[string]install.LockEntry{"web/demo": pin, "web/same": lock.Skills["same"]}
	if err := lock.Save(lockDir); err != nil {
		t.Fatal(err)
	}
	for i := range s.projectCfg.Skills {
		s.projectCfg.Skills[i].Group = "web"
	}
	if err := os.WriteFile(filepath.Join(s.skillsSource(), ".skillignore.local"), []byte("/same\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	body := installAll()

	if !strings.Contains(body, "web/same becomes enabled") {
		t.Errorf("response = %s, want the warning about .skillignore.local", body)
	}
	if !strings.Contains(body, `"moved":2`) || !strings.Contains(body, "web/demo") || !strings.Contains(body, "local changes") {
		t.Errorf("response = %s, want both moved and demo kept for its edits", body)
	}
	if data, err := os.ReadFile(filepath.Join(s.skillsSource(), "web", "demo", "SKILL.md")); err != nil || string(data) != "# Mine\n" {
		t.Errorf("web/demo = %q, %v, want the edited copy", data, err)
	}
	if got, err := install.LoadLock(lockDir); err != nil || !maps.Equal(got.Skills, lock.Skills) {
		t.Errorf("pins = %+v, %v, want %+v", got.Skills, err, lock.Skills)
	}
}

// A run that stops before it installs anything is logged as well.
func TestHandleInstallFromConfig_LogsARunThatStopsEarly(t *testing.T) {
	s, _ := newTestProjectServerWithExtras(t, nil)
	s.cfg.Source = s.skillsSource()
	s.projectCfg.Skills = []config.SkillEntry{{Name: "demo", Source: "https://example.com/demo.git"}}
	if err := os.MkdirAll(s.skillsSource(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.skillsSource(), install.MetadataFileName), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))

	entries, _ := oplog.Read(s.configPath(), oplog.OpsFile, 10)
	if rr.Code != http.StatusInternalServerError || len(entries) != 1 || entries[0].Status != "error" {
		t.Errorf("status %d, log %+v, want a failed run in the log", rr.Code, entries)
	}
}

// A folder without an install record is left alone (#1586). The response says
// why, and its pin does not take the commit of a root skill of the same name.
func TestHandleInstallFromConfig_KeepsUnrecordedFolder(t *testing.T) {
	s, project := newTestProjectServerWithExtras(t, nil)
	s.cfg.Source = s.skillsSource() // as `ui -p` starts the server
	base := t.TempDir()
	remote := testutil.SetupBareRemoteRepo(t, base)
	testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{"demo/SKILL.md": "# Original\n"})
	source := "file://" + remote + "//demo"
	s.projectCfg.Skills = []config.SkillEntry{{Name: "demo", Source: source}}
	if err := s.projectCfg.Save(project); err != nil {
		t.Fatal(err)
	}
	s.handleInstallFromConfig(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))

	seed := filepath.Join(base, "seed-main")
	testutil.RunGit(t, seed, "commit", "--allow-empty", "-m", "advance")
	testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
	lockDir := filepath.Join(project, ".skillshare")
	lock, err := install.LoadLock(lockDir)
	if err != nil {
		t.Fatal(err)
	}
	pin := lock.Skills["demo"]
	pin.Commit = strings.TrimSpace(testutil.RunGit(t, seed, "rev-parse", "HEAD"))
	lock.Skills["demo"] = pin
	mine := install.LockEntry{Source: "https://github.com/team/skills//demo", Commit: strings.Repeat("ab", 20)}
	lock.Skills["team/demo"] = mine
	if err := lock.Save(lockDir); err != nil {
		t.Fatal(err)
	}
	s.projectCfg.Skills = append(s.projectCfg.Skills, config.SkillEntry{Name: "demo", Group: "team", Source: mine.Source})
	if err := s.projectCfg.Save(project); err != nil {
		t.Fatal(err)
	}
	skill := filepath.Join(s.skillsSource(), "team", "demo", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(skill), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(skill, []byte("# Mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))

	var resp struct {
		Installed int
		Failures  []struct{ Name, Error string }
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Installed != 1 || len(resp.Failures) != 1 || resp.Failures[0].Name != "team/demo" || !strings.Contains(resp.Failures[0].Error, "no install record") {
		t.Errorf("response = %s, want demo moved and team/demo refused with a reason", rr.Body.String())
	}
	if body, err := os.ReadFile(skill); err != nil || string(body) != "# Mine\n" {
		t.Errorf("the hand-written skill was replaced: %q, %v", body, err)
	}
	if lock, err = install.LoadLock(lockDir); err != nil || lock.Skills["team/demo"] != mine {
		t.Errorf("pin = %+v, %v, want it unchanged", lock.Skills["team/demo"], err)
	}

	// Once committed it is the team's copy, which is no failure.
	testutil.RunGit(t, project, "init", "-q")
	testutil.RunGit(t, project, "add", skill)
	rr = httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))
	resp.Failures = nil
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil || len(resp.Failures) != 0 {
		t.Errorf("response with the folder committed = %s (%v), want no failure", rr.Body.String(), err)
	}
}

// A config.yaml that is not shared leaves teammates only the files.
func TestHandleInstallFromConfig_IgnoresFilesOnlyUnderSharedConfig(t *testing.T) {
	for _, local := range []bool{false, true} {
		s, project := newTestProjectServerWithExtras(t, nil)
		s.cfg.Source = s.skillsSource() // as `ui -p` starts the server
		base := t.TempDir()
		remote := testutil.SetupBareRemoteRepo(t, base)
		testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{"demo/SKILL.md": "# Demo\n"})
		s.projectCfg.Skills = []config.SkillEntry{{Name: "demo", Source: "file://" + remote + "//demo"}}
		if err := s.projectCfg.Save(project); err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(project, ".skillshare")
		if local {
			if err := install.UpdateGitIgnoreFiles(dir, []string{"/config.yaml"}); err != nil {
				t.Fatal(err)
			}
		}

		rr := httptest.NewRecorder()
		s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))

		if _, err := os.Stat(filepath.Join(s.skillsSource(), "demo", "SKILL.md")); err != nil {
			t.Fatalf("not installed: %s", rr.Body.String())
		}
		if got, err := install.GitignoreContains(filepath.Join(dir, ".gitignore"), "skills/demo"); err != nil || got == local {
			t.Errorf("config not shared %v: ignored = %v (%v)", local, got, err)
		}
	}
}

// Git names the user part of the URL when a login fails, which can be a token.
func TestHandleInstallFromConfig_RedactsTokenInReason(t *testing.T) {
	refuse := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("WWW-Authenticate", `Basic realm="git"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer refuse.Close()
	s, src := newTestServer(t)
	store := install.LoadMetadataOrNew(src)
	source := strings.Replace(refuse.URL, "http://", "http://s3cr3t-token@", 1) + "/org/repo.git"
	store.Set("private", &install.MetadataEntry{Source: source})
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))

	if body := rr.Body.String(); !strings.Contains(body, `"name":"private"`) || strings.Contains(body, "s3cr3t-token") {
		t.Errorf("response = %s, want a reason without the token", body)
	}
}

func TestHandleMissingConfigEntries_ListsAbsentEntries(t *testing.T) {
	s, src := newTestServer(t)
	store := install.LoadMetadataOrNew(src)
	store.Set("_team-skills", &install.MetadataEntry{Source: "https://github.com/team/skills.git", Tracked: true, Branch: "main"})
	if err := store.Save(src); err != nil {
		t.Fatalf("save metadata: %v", err)
	}

	rr := httptest.NewRecorder()
	s.handleMissingConfigEntries(rr, httptest.NewRequest(http.MethodGet, "/api/install/missing", nil))
	var resp struct {
		Entries []configEntryInfo `json:"entries"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	want := configEntryInfo{Kind: "skill", Name: "_team-skills", Source: "https://github.com/team/skills.git", Tracked: true, Branch: "main"}
	if len(resp.Entries) != 1 || resp.Entries[0] != want {
		t.Fatalf("entries = %+v, want [%+v]", resp.Entries, want)
	}
}

func TestHandleInstallFromConfig_RestoresOnlyMissingGit(t *testing.T) {
	s, src := newTestServer(t)
	base := t.TempDir()
	remote := testutil.SetupBareRemoteRepo(t, base)
	testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{"demo/SKILL.md": "# Demo\n"})
	store := install.LoadMetadataOrNew(src)
	store.Set("_team", &install.MetadataEntry{Source: "file://" + remote, Tracked: true, Branch: "main"})
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(src, "_team")
	if err := os.MkdirAll(filepath.Join(dir, "demo"), 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "demo", "SKILL.md")
	if err := os.WriteFile(file, []byte("# Demo\n"), 0644); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handleMissingConfigEntries(rr, httptest.NewRequest(http.MethodGet, "/api/install/missing", nil))
	if !strings.Contains(rr.Body.String(), `"missingGit":true`) {
		t.Fatalf("expected Git recovery, got %s", rr.Body.String())
	}
	rr = httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config?kind=skill", nil))
	if !strings.Contains(rr.Body.String(), `"restoredRepos":1`) || !install.IsGitRepo(dir) {
		t.Fatalf("expected one recovery, got %s", rr.Body.String())
	}
}

func TestHandleInstallFromConfig_ServerStops(t *testing.T) {
	s, src := newTestServer(t)
	from := t.TempDir()
	writeSizedSkill(t, from, "one", 10)
	store := install.LoadMetadataOrNew(src)
	store.Set("one", &install.MetadataEntry{Source: filepath.Join(from, "one"), Type: "local"})
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}
	s.stopping.Store(true)
	rr := httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))
	if !strings.Contains(rr.Body.String(), install.ErrStopping.Error()) {
		t.Errorf("%d: %s, want the reason it stopped", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(src, "one")); !os.IsNotExist(err) {
		t.Errorf("installed while stopping: %v", err)
	}
}

func TestHandleInstallFromConfig_NothingMissing(t *testing.T) {
	s, _ := newTestServer(t)
	rr := httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleInstallFromConfig_AllFailedLogsError(t *testing.T) {
	s, src := newTestServer(t)
	store := install.LoadMetadataOrNew(src)
	store.Set("broken", &install.MetadataEntry{Source: filepath.Join(src, "missing"), Type: "local"})
	if err := store.Save(src); err != nil {
		t.Fatalf("save metadata: %v", err)
	}

	rr := httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))
	entries, _ := oplog.Read(s.configPath(), oplog.OpsFile, 10)
	if len(entries) != 1 || entries[0].Status != "error" || !strings.Contains(entries[0].Message, "broken: ") {
		t.Errorf("oplog = %+v, want one error entry naming the skill", entries)
	}
	// Nothing kept is an empty list, not null, which the dashboard log would print.
	if len(entries) == 1 && entries[0].Args["skipped_skills"] == nil {
		t.Errorf("skipped_skills = nil, want an empty list: %+v", entries[0].Args)
	}
}

// Skills already on disk are kept; the log names them, as the CLI's does.
func TestHandleInstallFromConfig_LogsSkippedSkills(t *testing.T) {
	s, src := newTestServer(t)
	store := install.LoadMetadataOrNew(src)
	store.Set("kept", &install.MetadataEntry{Source: "https://github.com/team/kept.git"})
	if err := store.Save(src); err != nil {
		t.Fatalf("save metadata: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(src, "kept"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "kept", "SKILL.md"), []byte("# Kept\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))
	entries, _ := oplog.Read(s.configPath(), oplog.OpsFile, 10)
	if len(entries) != 1 || fmt.Sprint(entries[0].Args["skipped_skills"]) != "[kept]" {
		t.Errorf("oplog = %+v, want skipped_skills [kept]; response: %s", entries, rr.Body.String())
	}
}

func TestHandleMissingConfigEntries_ProjectModeChecksProjectSource(t *testing.T) {
	s, root := newTestProjectServerWithExtras(t, nil)
	s.projectCfg.Skills = []config.SkillEntry{{Name: "present", Source: "github.com/team/skills/present"}, {Name: "absent", Source: "github.com/team/skills/absent"}}
	// Only the project source has "present"; the global source has neither.
	if err := os.MkdirAll(filepath.Join(s.projectCfg.EffectiveSkillsSource(root), "present"), 0o755); err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	s.handleMissingConfigEntries(rr, httptest.NewRequest(http.MethodGet, "/api/install/missing", nil))
	var resp struct {
		Entries []configEntryInfo `json:"entries"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Entries) != 1 || resp.Entries[0].Name != "absent" {
		t.Fatalf("entries = %+v, want only absent", resp.Entries)
	}
}

// Regression for #1979: "Update all" on the Updates page moved the skill but not
// its pin, so the next `install -p` put the old version back.
func TestHandleUpdateStream_AdvancesTheProjectLock(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "one", true: "stream"}[stream], func(t *testing.T) {
			s, project := newTestProjectServerWithExtras(t, nil)
			s.cfg.Source = s.skillsSource() // as `ui -p` starts the server
			base := t.TempDir()
			remote := testutil.SetupBareRemoteRepo(t, base)
			testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{"demo/SKILL.md": "# Original\n"})
			s.projectCfg.Skills = []config.SkillEntry{{Name: "demo", Source: "file://" + remote + "//demo"}}
			if err := s.projectCfg.Save(project); err != nil {
				t.Fatal(err)
			}
			s.handleInstallFromConfig(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))
			lockDir := filepath.Join(project, ".skillshare")
			before, err := install.LoadLock(lockDir)
			if err != nil || before.Skills["demo"].Commit == "" {
				t.Fatalf("lock after the install = %+v, %v", before, err)
			}

			seed := filepath.Join(base, "seed-main")
			if err := os.WriteFile(filepath.Join(seed, "demo", "SKILL.md"), []byte("# New\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			testutil.RunGit(t, seed, "commit", "-am", "new")
			testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
			if results := runFollowUpdate(t, s, stream, "demo"); len(results) != 1 || results[0].Action != "updated" {
				t.Fatalf("results = %+v", results)
			}

			after, err := install.LoadLock(lockDir)
			if err != nil {
				t.Fatal(err)
			}
			if after.Skills["demo"].Commit == before.Skills["demo"].Commit {
				t.Errorf("the pin still names the old commit %s", before.Skills["demo"].Commit)
			}
		})
	}
}

// startHook runs once, when the update stream sends its first event.
type startHook struct {
	*httptest.ResponseRecorder
	run func()
}

func (h *startHook) Write(data []byte) (int, error) {
	if run := h.run; run != nil {
		h.run = nil
		run()
	}
	return h.ResponseRecorder.Write(data)
}

// Other requests run between the updates of a stream. The lock written at its
// end dropped the pin of a skill installed meanwhile.
func TestHandleUpdateStream_KeepsThePinOfASkillInstalledMeanwhile(t *testing.T) {
	for _, by := range []string{"dashboard", "cli"} {
		t.Run(by, func(t *testing.T) { testStreamKeepsMeanwhilePin(t, by == "cli") })
	}
}

// A CLI install changes the files but not the config the server holds.
func testStreamKeepsMeanwhilePin(t *testing.T, cli bool) {
	t.Helper()
	s, project := newTestProjectServerWithExtras(t, nil)
	s.cfg.Source = s.skillsSource() // as `ui -p` starts the server
	base := t.TempDir()
	remote := testutil.SetupBareRemoteRepo(t, base)
	testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{"demo/SKILL.md": "# Demo\n", "late/SKILL.md": "# Late\n"})
	installAll := func(names ...string) {
		t.Helper()
		next := *s.projectCfg // a reload replaces the config too
		next.Skills = nil
		for _, name := range names {
			next.Skills = append(next.Skills, config.SkillEntry{Name: name, Source: "file://" + remote + "//" + name})
		}
		if err := next.Save(project); err != nil {
			t.Fatal(err)
		}
		s.projectCfg = &next
		s.handleInstallFromConfig(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))
	}
	installAll("demo")
	w := &startHook{ResponseRecorder: httptest.NewRecorder(), run: func() {
		held := s.projectCfg
		installAll("demo", "late")
		if cli {
			s.projectCfg = held
		}
	}}
	s.handleUpdateStream(w, httptest.NewRequest(http.MethodGet, "/api/update/stream?names=demo", nil))

	lock, err := install.LoadLock(filepath.Join(project, ".skillshare"))
	if err != nil {
		t.Fatal(err)
	}
	if lock.Skills["demo"].Commit == "" || lock.Skills["late"].Commit == "" {
		t.Errorf("lock = %+v, want a pin for demo and late", lock.Skills)
	}
}

// A skill whose source fails stays in the list of skills to install.
func TestHandleInstallFromConfig_FailedSourceKeepsRecord(t *testing.T) {
	s, src := newTestServer(t)
	vendor := t.TempDir()
	if err := os.MkdirAll(filepath.Join(vendor, "ok"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vendor, "ok", "SKILL.md"), []byte("---\nname: ok\n---\n# Skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := install.LoadMetadataOrNew(src)
	store.Set("ok", &install.MetadataEntry{Source: filepath.Join(vendor, "ok")})
	store.Set("offline", &install.MetadataEntry{Source: filepath.Join(vendor, "offline")})
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))

	if got := install.LoadMetadataOrNew(src); got.Get("ok") == nil || got.Get("offline") == nil {
		t.Errorf("records = %v, want ok and offline; response: %s", got.List(), rr.Body.String())
	}
}

// The project config is shared, so a skill that fails here stays declared.
func TestHandleInstallFromConfig_FailedSourceKeepsProjectEntry(t *testing.T) {
	s, project := newTestProjectServerWithExtras(t, nil)
	vendor := t.TempDir()
	for _, name := range []string{"ok", "offline"} {
		if err := os.MkdirAll(filepath.Join(vendor, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(vendor, name, "SKILL.md"), []byte("---\nname: "+name+"\n---\n# Skill\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		s.projectCfg.Skills = append(s.projectCfg.Skills, config.SkillEntry{Name: name, Source: filepath.Join(vendor, name)})
	}
	if err := s.projectCfg.Save(project); err != nil {
		t.Fatal(err)
	}
	installAll := func() string {
		rr := httptest.NewRecorder()
		s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))
		return rr.Body.String()
	}
	installAll()
	for _, dir := range []string{filepath.Join(vendor, "offline"), filepath.Join(s.skillsSource(), "ok"), filepath.Join(s.skillsSource(), "offline")} {
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
	}

	body := installAll()

	saved, err := config.LoadProject(project)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Skills) != 2 {
		t.Errorf("config skills = %+v, want ok and offline; response: %s", saved.Skills, body)
	}
}

// The dashboard saves its own copy of the records, so it must learn which skills
// an install could not install even when it installed nothing.
func TestHandleInstallFromConfig_LaterUninstallKeepsFailedSkill(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "other")
	store := install.LoadMetadataOrNew(src)
	store.Set("offline", &install.MetadataEntry{Source: filepath.Join(t.TempDir(), "offline")})
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}
	s.skillsStore = store
	s.handleInstallFromConfig(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))

	body := strings.NewReader(`{"names":["other"]}`)
	s.handleBatchUninstall(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/uninstall/batch", body))

	got := install.LoadMetadataOrNew(src)
	if _, err := os.Stat(filepath.Join(src, "other")); !os.IsNotExist(err) || !got.Has("offline") {
		t.Errorf("records = %v, want offline kept and other gone", got.List())
	}
}

// Installing what the config lists does not declare what it no longer lists, and
// restoring a skill from the trash does.
func TestProjectConfig_UndeclaredSkillStaysOutUntilItIsRestored(t *testing.T) {
	s, project := newTestProjectServerWithExtras(t, nil)
	t.Chdir(project)
	for _, name := range []string{"old", "kept"} {
		addSkill(t, filepath.Join(project, "vendor"), name)
		s.projectCfg.Skills = append(s.projectCfg.Skills, config.SkillEntry{Name: name, Source: "./vendor/" + name})
	}
	call := func(method, url string) {
		t.Helper()
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest(method, url, nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", url, rr.Code, rr.Body.String())
		}
	}
	wantDeclared := func(step string, want ...string) {
		t.Helper()
		var got []string
		for _, skill := range s.projectCfg.Skills {
			got = append(got, skill.FullName())
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: declared %v, want %v", step, got, want)
		}
	}
	save := func() {
		t.Helper()
		if err := s.projectCfg.Save(project); err != nil {
			t.Fatal(err)
		}
	}
	save()
	call(http.MethodPost, "/api/install/from-config")
	s.projectCfg.Skills = s.projectCfg.Skills[1:] // a teammate removed old
	save()
	if err := os.RemoveAll(filepath.Join(s.skillsSource(), "kept")); err != nil {
		t.Fatal(err)
	}

	call(http.MethodPost, "/api/install/from-config")
	wantDeclared("install from the config", "kept")

	call(http.MethodDelete, "/api/resources/kept")
	wantDeclared("uninstall")
	call(http.MethodPost, "/api/trash/kept/restore")
	wantDeclared("restore", "kept")
}

// The Agents page installs the recorded agents that are missing, the Skills page
// only skills, and a tracked agent repo installed from the dashboard is recorded (#1743).
func TestInstallFromConfig_RestoresAgents(t *testing.T) {
	s, _ := newTestServer(t)
	base := t.TempDir()
	remote := testutil.SetupBareRemoteRepo(t, base)
	testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{"agents/one.md": "# One\n"})
	post := func(h http.HandlerFunc, target, body string) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		h(rr, httptest.NewRequest(http.MethodPost, target, strings.NewReader(body)))
		if rr.Code != http.StatusOK {
			t.Fatalf("status %d: %s", rr.Code, rr.Body.String())
		}
		return rr
	}
	missing := func() string {
		rr := httptest.NewRecorder()
		s.handleMissingConfigEntries(rr, httptest.NewRequest(http.MethodGet, "/api/install/missing", nil))
		return rr.Body.String()
	}

	post(s.handleInstall, "/api/install", fmt.Sprintf(`{"source":%q,"track":true,"kind":"agent","name":"up","into":"team"}`, "file://"+remote))
	repo := filepath.Join(s.agentsSource(), "team", "_up")
	if !s.agentsStore.Has("team/_up") {
		t.Error("the server's own copy of the records lacks team/_up, so its next save would drop it")
	}
	if got := missing(); strings.Contains(got, "_up") {
		t.Errorf("missing = %s, want nothing while the repo is there", got)
	}

	// Installing it again finds it there and records it if nothing had.
	store := install.LoadMetadataOrNew(s.agentsSource())
	store.Remove("team/_up")
	if err := store.Save(s.agentsSource()); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handleInstall(rr, httptest.NewRequest(http.MethodPost, "/api/install", strings.NewReader(fmt.Sprintf(`{"source":%q,"track":true,"kind":"agent","name":"up","into":"team"}`, "file://"+remote))))
	if rr.Code != http.StatusConflict {
		t.Fatalf("status %d, want 409: %s", rr.Code, rr.Body.String())
	}
	if !install.LoadMetadataOrNew(s.agentsSource()).Has("team/_up") {
		t.Error("installing a repo that is already there recorded nothing")
	}

	if err := os.RemoveAll(repo); err != nil {
		t.Fatal(err)
	}
	store = install.LoadMetadataOrNew(s.agentsSource())
	store.Set("lost", &install.MetadataEntry{Kind: install.MetadataKindAgent, Source: "file://" + remote + "//agents/lost.md"})
	if err := store.Save(s.agentsSource()); err != nil {
		t.Fatal(err)
	}
	if got := missing(); !strings.Contains(got, `"kind":"agent","name":"team/_up"`) || !strings.Contains(got, `"name":"lost"`) {
		t.Errorf("missing = %s, want team/_up and lost", got)
	}

	post(s.handleInstallFromConfig, "/api/install/from-config", "")
	if _, err := os.Stat(repo); !os.IsNotExist(err) {
		t.Fatalf("installing skills brought the agent repo back: %v", err)
	}
	body := post(s.handleInstallFromConfig, "/api/install/from-config?kind=agent", "").Body.String()
	if !strings.Contains(body, `"failed":["lost"]`) || !strings.Contains(body, `"installed":1,"installedRepoSkills":1,"installedRepos":1`) {
		t.Errorf("response = %s, want one repo installed and lost failed", body)
	}
	if _, err := os.Stat(filepath.Join(repo, "agents", "one.md")); err != nil {
		t.Errorf("the repo is not back: %v", err)
	}

	// "lost" turns up in another folder, and the repo has no record, as an older
	// release leaves it.
	moved := filepath.Join(s.agentsSource(), "x", "lost.md")
	if err := os.MkdirAll(filepath.Dir(moved), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(moved, []byte("# Lost\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store = install.LoadMetadataOrNew(s.agentsSource())
	store.Remove("team/_up")
	if err := store.Save(s.agentsSource()); err != nil {
		t.Fatal(err)
	}
	if got := missing(); strings.Contains(got, "lost") {
		t.Errorf("missing = %s, want nothing: the agent was moved", got)
	}
	body = post(s.handleInstallFromConfig, "/api/install/from-config?kind=agent", "").Body.String()
	if !strings.Contains(body, `"failed":[]`) || !strings.Contains(body, `"installed":0`) {
		t.Errorf("response = %s, want nothing installed or failed", body)
	}
	if !install.LoadMetadataOrNew(s.agentsSource()).Has("team/_up") {
		t.Error("want the repo recorded")
	}

	rr = httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config?kind=other", nil))
	if rr.Code != http.StatusBadRequest {
		t.Errorf("status %d for an unknown kind, want 400", rr.Code)
	}
}

// The dashboard records a project's agents where the CLI does.
func TestHandleInstall_ProjectRecordsAgents(t *testing.T) {
	s, project := newTestProjectServerWithExtras(t, nil)
	base := t.TempDir()
	remote := testutil.SetupBareRemoteRepo(t, base)
	testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{"agents/one.md": "# One\n"})
	rr := httptest.NewRecorder()
	body := fmt.Sprintf(`{"source":%q,"track":true,"kind":"agent","name":"up"}`, "file://"+remote)
	s.handleInstall(rr, httptest.NewRequest(http.MethodPost, "/api/install", strings.NewReader(body)))
	agents := filepath.Join(project, ".skillshare", "agents")
	if _, err := os.Stat(filepath.Join(agents, "_up")); err != nil {
		t.Fatalf("not installed: %v; %s", err, rr.Body.String())
	}
	config := func() string {
		data, err := os.ReadFile(filepath.Join(project, ".skillshare", "config.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if !strings.Contains(config(), "name: _up") {
		t.Errorf("config = %s, want _up", config())
	}
	lock := filepath.Join(project, ".skillshare", install.AgentLockFileName)
	if _, err := os.Stat(lock); err != nil {
		t.Errorf("no lock: %v", err)
	}

	// A teammate's clone has neither the repo nor the records.
	if err := os.RemoveAll(filepath.Join(agents, "_up")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(agents, install.MetadataFileName)); err != nil {
		t.Fatal(err)
	}
	rr = httptest.NewRecorder()
	s.handleMissingConfigEntries(rr, httptest.NewRequest(http.MethodGet, "/api/install/missing", nil))
	if !strings.Contains(rr.Body.String(), `"kind":"agent","name":"_up"`) {
		t.Errorf("missing = %s, want _up", rr.Body.String())
	}
	s.handleInstallFromConfig(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/install/from-config?kind=agent", nil))
	if _, err := os.Stat(filepath.Join(agents, "_up", "agents", "one.md")); err != nil {
		t.Errorf("the repo is not back: %v", err)
	}

	// Uninstalling it takes it off the list.
	rr = httptest.NewRecorder()
	s.handleBatchUninstall(rr, httptest.NewRequest(http.MethodPost, "/api/uninstall/batch", strings.NewReader(`{"names":["_up"],"kind":"agent","force":true}`)))
	if rr.Code != http.StatusOK || strings.Contains(config(), "_up") {
		t.Fatalf("status %d: %s; config = %s, want _up gone", rr.Code, rr.Body.String(), config())
	}
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Errorf("the lock still pins _up: %v", err)
	}

	// Restoring it from the trash lists and pins it again.
	rr = httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/trash/_up/restore?kind=agent", nil))
	if rr.Code != http.StatusOK || !strings.Contains(config(), "name: _up") {
		t.Fatalf("status %d: %s; config = %s, want _up again", rr.Code, rr.Body.String(), config())
	}
	first, err := os.ReadFile(lock)
	if err != nil {
		t.Fatal(err)
	}

	// An update moves its pin.
	seed := filepath.Join(base, "seed-main")
	if err := os.WriteFile(filepath.Join(seed, "agents", "one.md"), []byte("# Two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, seed, "commit", "-qam", "next")
	testutil.RunGit(t, seed, "push", "-q", "origin", "HEAD:main")
	rr = httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/update", strings.NewReader(`{"name":"_up","kind":"agent"}`)))
	if second, err := os.ReadFile(lock); err != nil || string(second) == string(first) {
		t.Errorf("update: %s; lock = %s, %v, want the new commit", rr.Body.String(), second, err)
	}
}

// Unreadable agents do not stop the install of a skill.
func TestHandleInstallBatch_BrokenAgentsLockDoesNotStopSkills(t *testing.T) {
	s, project := newTestProjectServerWithExtras(t, nil)
	base := t.TempDir()
	remote := testutil.SetupBareRemoteRepo(t, base)
	testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{"skills/tdd/SKILL.md": "---\nname: tdd\n---\n# TDD\n", "agents/one.md": "# One\n"})
	if err := os.WriteFile(filepath.Join(project, ".skillshare", install.AgentLockFileName), []byte("<<<<<<< HEAD\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for kind, want := range map[string]int{"skill": http.StatusOK, "agent": http.StatusInternalServerError} {
		item := map[string]string{"skill": `{"name":"tdd","path":"skills/tdd"}`, "agent": `{"name":"one","path":"agents/one.md"}`}[kind]
		rr := httptest.NewRecorder()
		body := fmt.Sprintf(`{"source":%q,"kind":%q,"skills":[%s]}`, "file://"+remote, kind, item)
		s.handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/install/batch", strings.NewReader(body)))
		if rr.Code != want {
			t.Errorf("%s: status %d, want %d: %s", kind, rr.Code, want, rr.Body.String())
		}
	}
}

// A login somebody typed into config.yaml is not shown.
func TestHandleMissingConfigEntries_HidesAnAgentsLogin(t *testing.T) {
	s, _ := newTestProjectServerWithExtras(t, nil)
	s.projectCfg.Agents = []config.ResourceEntry{{Name: "_org", Source: "https://user:s3cret@example.com/o/r.git", Tracked: true}}
	rr := httptest.NewRecorder()
	s.handleMissingConfigEntries(rr, httptest.NewRequest(http.MethodGet, "/api/install/missing", nil))
	if body := rr.Body.String(); !strings.Contains(body, `"_org"`) || strings.Contains(body, "s3cret") {
		t.Errorf("missing = %s", body)
	}
}

// Updating a skill leaves an agent moved by hand to the next agent command.
func TestHandleUpdate_ASkillLeavesTheProjectsAgentsAlone(t *testing.T) {
	s, project := newTestProjectServerWithExtras(t, nil)
	dir := filepath.Join(project, ".skillshare", "agents")
	if err := os.MkdirAll(filepath.Join(dir, "grp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "grp", "one.md"), []byte("# One\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hash, err := utils.FileHashFormatted(filepath.Join(dir, "grp", "one.md"))
	if err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("one", &install.MetadataEntry{Source: "https://example.com/o/r.git//one.md", Kind: "agent", FileHashes: map[string]string{"one.md": hash}})
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	s.projectCfg.Agents = []config.ResourceEntry{{Name: "one", Source: "https://example.com/o/r.git//one.md"}}
	if err := s.projectCfg.Save(project); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"skill", "agent"} {
		body := fmt.Sprintf(`{"name":"nosuch","kind":%q}`, kind)
		s.handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/update", strings.NewReader(body)))
		s.handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/update/stream?names=nosuch&kind="+kind, nil))
		saved, err := os.ReadFile(config.ProjectConfigPath(project))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(saved), "group: grp"); got != (kind == "agent") {
			t.Errorf("%s update: config follows the move = %v", kind, got)
		}
	}
}

func TestHandleInstallFromConfig_KeepsRefusedRecord(t *testing.T) {
	s, src := newTestServer(t)
	vendor := t.TempDir()
	addSkill(t, src, "guide")
	addSkill(t, vendor, "other")
	store := install.LoadMetadataOrNew(src)
	store.Set("guide/tutor", &install.MetadataEntry{Group: "guide", Source: filepath.Join(vendor, "tutor")})
	store.Set("other", &install.MetadataEntry{Source: filepath.Join(vendor, "other")})
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handleInstallFromConfig(rr, httptest.NewRequest(http.MethodPost, "/api/install/from-config", nil))
	if _, err := os.Stat(filepath.Join(src, "other", "SKILL.md")); err != nil {
		t.Fatalf("%v: %s", err, rr.Body)
	}
	if install.LoadMetadataOrNew(src).Get("guide/tutor") == nil {
		t.Fatal("lost refused record")
	}
}
