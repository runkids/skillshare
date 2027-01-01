package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/clisource"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/trash"
)

// fakeCLI puts a program on PATH that writes skill with body, or fails when skill is empty.
func fakeCLI(t *testing.T, name, skill, body string) (runs func() int) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake CLI is a shell script")
	}
	bin, log := t.TempDir(), filepath.Join(t.TempDir(), "runs")
	script := "#!/bin/sh\nset -e\necho run >> '" + log + "'\n"
	if skill == "" {
		script += "echo 'unknown command' >&2\nexit 2\n"
	} else {
		script += "d=\"$HOME/.claude/skills/" + skill + "\"\nmkdir -p \"$d\"\nprintf -- '---\\nname: " + skill + "\\ndescription: d\\n---\\n" + body + "\\n' > \"$d/SKILL.md\"\n"
	}
	if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() int {
		data, _ := os.ReadFile(log)
		return strings.Count(string(data), "run")
	}
}

func sendFrom(s *Server, remote, method, url, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.Host, req.RemoteAddr = "127.0.0.1", remote
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)
	return rr
}

const thisComputer = "127.0.0.1:5000"

func skillText(t *testing.T, src, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(src, name, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCLISkills_SetUpThenUpdate(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "rex")
	runs := fakeCLI(t, "rex", "rex", "v1")

	rr := sendFrom(s, thisComputer, http.MethodGet, "/api/cli-skills", "")
	var list struct {
		Setup, Recorded []cliSkillItem
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil || len(list.Setup) != 1 || list.Setup[0].Label != "Rex" {
		t.Fatalf("setup = %+v, %v: %s", list.Setup, err, rr.Body)
	}
	if runs() != 0 {
		t.Fatal("listing ran the command")
	}

	command := list.Setup[0].Command
	body, _ := json.Marshal(map[string]any{"paths": []string{"rex"}, "command": command})
	if rr = sendFrom(s, thisComputer, http.MethodPost, "/api/cli-skills/update", string(body)); rr.Code != http.StatusOK || !strings.Contains(skillText(t, src, "rex"), "v1") {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
	if kept := trash.List(trash.TrashDir()); len(kept) != 1 {
		t.Fatalf("%d copies in the trash, want the replaced one", len(kept))
	}

	fakeCLI(t, "rex", "rex", "v2")
	if rr = sendFrom(s, thisComputer, http.MethodPost, "/api/update", `{"name":"rex"}`); rr.Code != http.StatusOK || !strings.Contains(skillText(t, src, "rex"), "v2") {
		t.Fatalf("an approved command did not update: %s", rr.Body)
	}

	fakeCLI(t, "rex", "", "")
	rr = sendFrom(s, thisComputer, http.MethodPost, "/api/update", `{"name":"rex"}`)
	if !strings.Contains(rr.Body.String(), `"command.failed"`) || !strings.Contains(rr.Body.String(), "unknown command") || !strings.Contains(skillText(t, src, "rex"), "v2") {
		t.Fatalf("a failed command must keep the copy and say why: %s", rr.Body)
	}

	for want := 1; want >= 0; want-- { // a skill whose folder is gone is missing, not waiting for set-up
		rr = sendFrom(s, thisComputer, http.MethodGet, "/api/cli-skills", "")
		if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil || len(list.Recorded) != want {
			t.Fatalf("recorded = %+v, %v, want %d", list.Recorded, err, want)
		}
		if err := os.RemoveAll(filepath.Join(src, "rex")); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCLISkills_OnlyApprovingRoutesRunACommand(t *testing.T) {
	s, src := newTestServer(t)
	addSkill(t, src, "tool")
	runs := fakeCLI(t, "tool", "tool", "new")
	store := install.LoadMetadataOrNew(src)
	source := install.CommandSource("tool skills add", "tool")
	store.Set("tool", &install.MetadataEntry{Source: source, Type: "command", Subdir: "tool"})
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}
	s.skillsStore = store
	quoted, _ := json.Marshal(source)
	src2 := string(quoted)

	for _, tc := range []struct{ method, url, body string }{
		{http.MethodPost, "/api/discover", `{"source":` + src2 + `}`},
		{http.MethodPost, "/api/install", `{"source":` + src2 + `,"force":true}`},
		{http.MethodPost, "/api/install/batch", `{"source":` + src2 + `,"skills":[{"name":"tool","path":"tool"}],"force":true}`},
		{http.MethodPatch, "/api/resources/tool/source", `{"source":` + src2 + `}`},
		{http.MethodPost, "/api/update", `{"name":"tool"}`},
		{http.MethodPost, "/api/update", `{"name":"tool","force":true}`},
		{http.MethodPost, "/api/update", `{"all":true}`},
		{http.MethodGet, "/api/update/stream?names=tool", ""},
		{http.MethodGet, "/api/check", ""},
		{http.MethodGet, "/api/cli-skills", ""},
		{http.MethodGet, "/api/resources/tool/upstream-changes", ""},
		{http.MethodPost, "/api/install/from-config", ""},
	} {
		rr := sendFrom(s, thisComputer, tc.method, tc.url, tc.body)
		if runs() != 0 {
			t.Fatalf("%s %s ran a command nobody approved: %s", tc.method, tc.url, rr.Body)
		}
	}
	if approved, _ := clisource.Approved(config.StateDir(), "tool skills add"); approved {
		t.Fatal("a route that asks nobody approved the command")
	}
}

func TestCLISkills_NewCommandNeedsThisComputer(t *testing.T) {
	s, src := newTestServer(t)
	s.addr = "0.0.0.0:19420"
	runs := fakeCLI(t, "tool", "tool", "v1")
	const command = `{"command":"tool skills add"}`

	remote := httptest.NewRequest(http.MethodPost, "/api/cli-skills/install", strings.NewReader(command))
	remote.Host, remote.RemoteAddr = "192.168.1.5:19420", "192.168.1.9:5000"
	remote.Header.Set("Origin", "http://192.168.1.5:19420")
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, remote)
	if rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), "command.remote") || runs() != 0 {
		t.Fatalf("another computer: %d %s, %d runs", rr.Code, rr.Body, runs())
	}

	// A reverse proxy on this computer also connects from loopback.
	proxied := httptest.NewRequest(http.MethodPost, "/api/cli-skills/install", strings.NewReader(command))
	proxied.Host, proxied.RemoteAddr = "127.0.0.1", thisComputer
	proxied.Header.Set("X-Forwarded-For", "192.168.1.9")
	rr = httptest.NewRecorder()
	s.mux.ServeHTTP(rr, proxied)
	if rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), "command.remote") || runs() != 0 {
		t.Fatalf("behind a proxy: %d %s, %d runs", rr.Code, rr.Body, runs())
	}

	if rr = sendFrom(s, thisComputer, http.MethodPost, "/api/cli-skills/install", command); rr.Code != http.StatusOK || !strings.Contains(skillText(t, src, "tool"), "v1") {
		t.Fatalf("this computer: %d %s", rr.Code, rr.Body)
	}
	if runs() != 1 {
		t.Fatalf("%d runs, want 1", runs())
	}
}

func TestCLISkills_CrossSiteRequestIsRefused(t *testing.T) {
	s, _ := newTestServer(t)
	runs := fakeCLI(t, "tool", "tool", "v1")
	req := httptest.NewRequest(http.MethodPost, "/api/cli-skills/install", strings.NewReader(`{"command":"tool skills add"}`))
	req.Host, req.RemoteAddr = "127.0.0.1", thisComputer
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rr := httptest.NewRecorder()
	s.mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden || runs() != 0 {
		t.Fatalf("%d %s, %d runs", rr.Code, rr.Body, runs())
	}
}

func TestInstallFromConfig_ApprovesOnlyCommandsOfMissingSkills(t *testing.T) {
	s, src := newTestServer(t)
	runs := fakeCLI(t, "tool", "tool", "v1")
	store := install.LoadMetadataOrNew(src)
	store.Set("tool", &install.MetadataEntry{Source: install.CommandSource("tool skills add", "tool"), Type: "command-subdir", Subdir: "tool"})
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}
	if rr := sendFrom(s, thisComputer, http.MethodGet, "/api/install/missing", ""); !strings.Contains(rr.Body.String(), `"command":"tool skills add"`) {
		t.Fatalf("missing: %s", rr.Body)
	}
	if rr := sendFrom(s, thisComputer, http.MethodPost, "/api/install/from-config", `{"approve":["tool other"]}`); rr.Code != http.StatusConflict || runs() != 0 {
		t.Fatalf("a command nothing records: %d %s", rr.Code, rr.Body)
	}
	if rr := sendFrom(s, thisComputer, http.MethodPost, "/api/install/from-config", ""); !strings.Contains(rr.Body.String(), "command.not_approved") || runs() != 0 {
		t.Fatalf("not approved: %d %s", rr.Code, rr.Body)
	}
	if rr := sendFrom(s, thisComputer, http.MethodPost, "/api/install/from-config", `{"approve":["tool skills add"]}`); rr.Code != http.StatusOK || !strings.Contains(skillText(t, src, "tool"), "v1") || runs() != 1 {
		t.Fatalf("approved: %d %s, %d runs", rr.Code, rr.Body, runs())
	}
}

func TestUpdate_EditedCommandSkillOffersNoMerge(t *testing.T) {
	s, src := newTestServer(t)
	fakeCLI(t, "tool", "tool", "v1")
	if rr := sendFrom(s, thisComputer, http.MethodPost, "/api/cli-skills/install", `{"command":"tool skills add"}`); rr.Code != http.StatusOK {
		t.Fatal(rr.Body)
	}
	if err := os.WriteFile(filepath.Join(src, "tool", "SKILL.md"), []byte("---\nname: tool\n---\nmine\n"), 0644); err != nil {
		t.Fatal(err)
	}
	rr := sendFrom(s, thisComputer, http.MethodPost, "/api/update", `{"name":"tool","merge":true}`)
	// The dashboard offers Merge for "has local changes since install".
	if body := rr.Body.String(); !strings.Contains(body, "was edited since install") || !strings.Contains(skillText(t, src, "tool"), "mine") {
		t.Fatalf("%d %s", rr.Code, body)
	}
}
