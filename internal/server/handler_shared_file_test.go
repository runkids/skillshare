package server

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/testutil"
)

func TestSharedFileServerGuards(t *testing.T) {
	s, home := newInstructionsServer(t, "claude")
	dir := filepath.Dir(config.ConfigPath())
	shared := filepath.Join(dir, "team.yaml")
	target := filepath.Join(dir, "target")
	loadSharedReadFixture(t, s, "  - name: rules\n    file: AGENTS.md\n    targets:\n      - path: "+target+"\n  - name: team\n    file: AGENTS.md\n    targets:\n      - path: "+filepath.Join(home, ".claude")+"\n        as: CLAUDE.md\n")
	raw := readFile(t, shared)
	cfg := readFile(t, config.ConfigPath())
	writeHome(t, home, ".claude/CLAUDE.md", "original\n")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "AGENTS.md"), []byte("untouched"), 0644); err != nil {
		t.Fatal(err)
	}
	targetHash := sha256.Sum256([]byte("untouched"))
	cases := []struct{ method, path, body string }{
		{"POST", "/api/extras", `{"name":"rules","targets":[{"path":"/tmp/example"}]}`},
		{"PATCH", "/api/extras/rules/mode", `{"target":"/tmp/example","mode":"copy"}`},
		{"DELETE", "/api/extras/rules", ""},
		{"POST", "/api/extras/rules/targets", `{"path":"/tmp/example"}`},
		{"DELETE", "/api/extras/rules/targets", `{"path":"/tmp/example"}`},
		{"PUT", "/api/extras/rules/targets", `{"path":"/tmp/example","target":{"path":"/tmp/new"}}`},
		{"PATCH", "/api/extras/rules", `{"name":"new"}`},
		{"POST", "/api/instructions", `{"name":"rules","content":"x"}`},
		{"PUT", "/api/instructions/rules/targets/claude/mode", `{"mode":"copy"}`},
		{"POST", "/api/instructions/rules/restore", `{"target":"claude"}`},
		{"POST", "/api/instructions/rules/locations", `{"path":"/tmp/example","mode":"copy"}`},
		{"DELETE", "/api/instructions/rules/locations?path=/tmp/example", ""},
		{"PUT", "/api/instructions/rules/locations/mode", `{"path":"/tmp/example","mode":"copy"}`},
		{"POST", "/api/instructions/assign", `{"targets":["claude"],"extras":["rules"]}`},
		{"POST", "/api/instructions/assign", `{"targets":["claude"],"extras":[]}`},
		{"POST", "/api/targets/claude/instructions/convert", `{"method":"import","apply":true,"share_as":"rules"}`},
		{"POST", "/api/targets/claude/instructions/convert", `{"method":"import","apply":true,"share_into":"rules"}`},
	}
	for _, tc := range cases {
		t.Run(tc.method+tc.path+tc.body, func(t *testing.T) {
			rr := httptest.NewRecorder()
			s.handler.ServeHTTP(rr, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
			if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "shared_owned") {
				t.Errorf("%d %s", rr.Code, rr.Body.String())
			}
		})
	}
	after, _ := os.ReadFile(config.ConfigPath())
	if sha256.Sum256(after) != sha256.Sum256([]byte(cfg)) {
		t.Fatal("config changed")
	}
	after, _ = os.ReadFile(shared)
	if sha256.Sum256(after) != sha256.Sum256([]byte(raw)) {
		t.Fatal("shared file changed")
	}
	after, err := os.ReadFile(filepath.Join(target, "AGENTS.md"))
	if err != nil || sha256.Sum256(after) != targetHash {
		t.Fatal("target changed")
	}
	entries, err := os.ReadDir(target)
	if err != nil || len(entries) != 1 {
		t.Fatal("target entries changed")
	}
}

func TestSharedFileInstructionsAssignKeepsOwnedAttachment(t *testing.T) {
	s, home := newInstructionsServer(t, "claude", "codex")
	if rr := instructionsRequest(t, s, http.MethodPost, "/api/instructions", `{"name":"personal","content":"personal\n"}`); rr.Code != http.StatusOK {
		t.Fatalf("create: %d %s", rr.Code, rr.Body.String())
	}
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "AGENTS.md"), []byte("team\n"), 0644); err != nil {
		t.Fatal(err)
	}
	loadSharedReadFixture(t, s, "  - name: team\n    source: "+source+"\n    file: AGENTS.md\n    targets:\n      - path: "+filepath.Join(home, ".claude")+"\n        as: CLAUDE.md\n        mode: import\n")
	sharedPath := filepath.Join(filepath.Dir(config.ConfigPath()), "team.yaml")
	sharedBefore := readFile(t, sharedPath)
	configBefore := readFile(t, config.ConfigPath())
	rr := instructionsRequest(t, s, http.MethodPost, "/api/instructions/assign", `{"targets":["codex"],"extras":["team"]}`)
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "shared_owned") {
		t.Errorf("adding shared-owned attachment: %d %s", rr.Code, rr.Body.String())
	}
	rr = instructionsRequest(t, s, http.MethodPost, "/api/instructions/assign", `{"targets":["claude"],"extras":["team","personal"]}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("keeping shared-owned attachment: %d %s", rr.Code, rr.Body.String())
	}
	if readFile(t, sharedPath) != sharedBefore || readFile(t, config.ConfigPath()) == configBefore {
		t.Error("expected only local config to change")
	}
	cfg, err := config.Load()
	if err != nil || len(cfg.Extras) != 1 || cfg.Extras[0].Name != "personal" || len(cfg.Extras[0].Targets) != 1 {
		t.Fatalf("saved local extras: %+v, %v", cfg, err)
	}
	claude := filepath.Join(home, ".claude", "CLAUDE.md")
	if got := readFile(t, claude); !strings.Contains(got, "personal") {
		t.Errorf("local import missing: %q", got)
	}
	rr = instructionsRequest(t, s, http.MethodPost, "/api/instructions/personal/restore", `{"target":"claude"}`)
	if rr.Code != http.StatusOK || readFile(t, sharedPath) != sharedBefore {
		t.Errorf("restore local attachment: %d %s", rr.Code, rr.Body.String())
	}
	cfg, err = config.Load()
	if err != nil || len(cfg.Extras) != 1 || len(cfg.Extras[0].Targets) != 0 {
		t.Fatalf("restored local extras: %+v, %v", cfg, err)
	}
}

func TestSharedFileServerPullReloadsAndApplies(t *testing.T) {
	s, _ := newTestServer(t)
	root := config.BaseDir()
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	if err := os.MkdirAll(filepath.Join(root, "skills"), 0755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "rules")
	cfg := "git_root: root\nsource: " + filepath.Join(root, "skills") + "\ntargets: {}\nshared: {path: ./team.yaml}\n"
	if err := os.WriteFile(config.ConfigPath(), []byte(cfg), 0644); err != nil {
		t.Fatal(err)
	}
	initServerGitRepo(t, root)
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("config.yaml\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, root, "add", ".gitignore")
	testutil.RunGit(t, root, "commit", "-m", "ignore local config")
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, root, "remote", "add", "origin", remote)
	testutil.RunGit(t, root, "push", "-u", "origin", "HEAD")
	pushRemoteFile(t, remote, "team.yaml", "version: 1\nextras:\n  - name: rules\n    source: ./extras/rules\n    targets:\n      - path: "+target+"\n        mode: copy\n")
	pushRemoteFile(t, remote, "extras/rules/a.md", "shared\n")
	rr := postPull(s, `{}`)
	if rr.Code != 200 {
		t.Fatalf("%d %s", rr.Code, rr.Body.String())
	}
	data, err := os.ReadFile(filepath.Join(target, "a.md"))
	if err != nil || string(data) != "shared\n" {
		t.Fatalf("not applied: %q %v; %s", data, err, rr.Body.String())
	}
	if err := os.Remove(filepath.Join(target, "a.md")); err != nil {
		t.Fatal(err)
	}
	rr = postPull(s, `{}`)
	if _, err := os.Stat(filepath.Join(target, "a.md")); err != nil || !strings.Contains(rr.Body.String(), `"success":true`) {
		t.Fatalf("up-to-date pull did not apply: %v; %s", err, rr.Body.String())
	}
	pushRemoteFile(t, remote, "team.yaml", "version: 1\nextras: []\n")
	rr = postPull(s, `{}`)
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), `"success":true`) {
		t.Fatalf("detach pull: %d %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Lstat(filepath.Join(target, "a.md")); !os.IsNotExist(err) {
		t.Fatalf("pull left placement: %v", err)
	}
	pushRemoteFile(t, remote, "team.yaml", "version: 2\n")
	rr = postPull(s, `{}`)
	if !strings.Contains(rr.Body.String(), "version") || !strings.Contains(rr.Body.String(), `"success":false`) {
		t.Fatalf("bad file: %d %s", rr.Code, rr.Body.String())
	}
	if entry := latestOpsEntry(t, s); entry.Command != "pull" || entry.Status == "ok" {
		t.Fatalf("oplog: %+v", entry)
	}
	rr = postPull(s, `{}`)
	if !strings.Contains(rr.Body.String(), `"success":false`) || !strings.Contains(rr.Body.String(), "version") {
		t.Fatalf("up-to-date bad file: %d %s", rr.Code, rr.Body.String())
	}
}

func TestSharedFileServerPrivacyDiagnostics(t *testing.T) {
	secret := "gh" + "p_" + strings.Repeat("z", 36)
	for _, tc := range []struct{ name, raw, reason string }{
		{"comment", "version: 1\n# " + secret + "\n", "privacy"},
		{"missing", "", "missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := newTestServer(t)
			dir := filepath.Dir(config.ConfigPath())
			if tc.name != "missing" {
				if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte(tc.raw), 0644); err != nil {
					t.Fatal(err)
				}
			}
			cfg := "source: " + filepath.Join(dir, "skills") + "\ntargets: {}\nshared: {path: ./team.yaml}\n"
			if err := os.WriteFile(config.ConfigPath(), []byte(cfg), 0644); err != nil {
				t.Fatal(err)
			}
			for _, url := range []string{"/api/config", "/api/git/status", "/api/extras/sync"} {
				method := "GET"
				if strings.HasSuffix(url, "sync") {
					method = "POST"
				}
				rr := httptest.NewRecorder()
				s.handler.ServeHTTP(rr, httptest.NewRequest(method, url, strings.NewReader(`{}`)))
				body := rr.Body.String()
				if !strings.Contains(body, tc.reason) || strings.Contains(body, secret) {
					t.Fatalf("%s %d %s", url, rr.Code, body)
				}
				if method == "POST" && (rr.Code != http.StatusConflict || !strings.Contains(body, "shared_unavailable")) {
					t.Fatalf("sync: %d %s", rr.Code, body)
				}
			}
		})
	}
}

func TestSharedFileInstructionsContentAndResolve(t *testing.T) {
	for _, action := range []string{"save", "resolve target", "resolve location"} {
		t.Run(action, func(t *testing.T) {
			s, home := newInstructionsServer(t, "claude")
			dir := filepath.Dir(config.ConfigPath())
			source := filepath.Join(dir, "instructions")
			target := filepath.Join(home, ".claude")
			if action == "resolve location" {
				target = filepath.Join(home, "notes")
			}
			if err := os.MkdirAll(source, 0755); err != nil {
				t.Fatal(err)
			}
			sourceFile := filepath.Join(source, "AGENTS.md")
			if err := os.WriteFile(sourceFile, []byte("original\n"), 0644); err != nil {
				t.Fatal(err)
			}
			body := "  - name: team\n    file: AGENTS.md\n    source: ./instructions\n    targets:\n      - path: " + target + "\n        as: CLAUDE.md\n"
			loadSharedReadFixture(t, s, body)
			shared := filepath.Join(dir, "team.yaml")
			raw := readFile(t, shared)
			cfg := readFile(t, config.ConfigPath())
			var rr *httptest.ResponseRecorder
			if action == "save" {
				rr = instructionsRequest(t, s, http.MethodPut, "/api/instructions/team/content", `{"content":"edited\n"}`)
			} else {
				writeHome(t, home, filepath.Join(strings.TrimPrefix(target, home+string(filepath.Separator)), "CLAUDE.md"), "edited\n")
				body := `{"target":"claude","action":"collect"}`
				if action == "resolve location" {
					body = `{"path":"~/notes","action":"collect"}`
				}
				rr = instructionsRequest(t, s, http.MethodPost, "/api/instructions/team/resolve", body)
			}
			if rr.Code != http.StatusOK {
				t.Fatalf("%s: %d %s", action, rr.Code, rr.Body.String())
			}
			if got := readFile(t, sourceFile); got != "edited\n" {
				t.Errorf("content = %q", got)
			}
			if readFile(t, config.ConfigPath()) != cfg || readFile(t, shared) != raw {
				t.Error("config or shared YAML changed")
			}
		})
	}
}

func TestSharedFileServerExtrasSyncDetach(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	s, source := newTestServer(t)
	root := filepath.Dir(config.ConfigPath())
	old, target := filepath.Join(t.TempDir(), "old"), filepath.Join(t.TempDir(), "target")
	extraSource := filepath.Join(root, "extra")
	if err := os.MkdirAll(extraSource, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extraSource, "rule.md"), []byte("shared"), 0644); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(root, "team.yaml")
	writeShared := func(data string) {
		t.Helper()
		if err := os.WriteFile(shared, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
		if err := s.reloadConfig(); err != nil {
			t.Fatal(err)
		}
	}
	declare := func(path string) string {
		return "version: 1\nextras:\n  - name: team\n    source: ./extra\n    targets:\n      - path: " + path + "\n        mode: copy\n"
	}
	if err := os.WriteFile(config.ConfigPath(), []byte("source: "+source+"\ntargets: {}\nshared: {path: ./team.yaml}\nextras:\n  - name: local\n    source: ./local\n    targets: []\n"), 0644); err != nil {
		t.Fatal(err)
	}
	call := func(body string) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest("POST", "/api/extras/sync", strings.NewReader(body)))
		return rr
	}
	writeShared(declare(old))
	if rr := call(`{"name":"team"}`); rr.Code != 200 {
		t.Fatalf("initial: %d %s", rr.Code, rr.Body.String())
	}
	writeShared(declare(target))
	if rr := call(`{"name":"team"}`); rr.Code != 200 {
		t.Fatalf("moved: %d %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(old, "rule.md")); !os.IsNotExist(err) {
		t.Fatalf("named sync left the old target: %v", err)
	}
	placed := filepath.Join(target, "rule.md")
	if _, err := os.Stat(placed); err != nil {
		t.Fatal(err)
	}
	writeShared("version: 1\nextras: []\n")
	missing := call(`{"name":"team"}`)
	if missing.Code != 404 {
		t.Fatalf("missing: %d %s", missing.Code, missing.Body.String())
	}
	if _, err := os.Stat(placed); err != nil {
		t.Fatalf("missing extra detached shared output: %v", err)
	}
	scoped := call(`{"name":"local"}`)
	if scoped.Code != 200 {
		t.Fatalf("scoped: %d %s", scoped.Code, scoped.Body.String())
	}
	if _, err := os.Stat(placed); err != nil {
		t.Fatalf("scoped sync detached shared output: %v", err)
	}
	rr := call(`{"dry_run":true}`)
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), placed) {
		t.Fatalf("dry run: %d %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(placed); err != nil {
		t.Fatalf("dry run removed target: %v", err)
	}
	rr = call(`{}`)
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), placed) {
		t.Fatalf("detach: %d %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Lstat(placed); !os.IsNotExist(err) {
		t.Fatalf("target remains: %v", err)
	}
}

func TestSharedFileServerNamedSyncReportsBadState(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	s, source := newTestServer(t)
	root := filepath.Dir(config.ConfigPath())
	extraSource := filepath.Join(root, "extra")
	if err := os.MkdirAll(extraSource, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(extraSource, "rule.md"), []byte("rule"), 0644); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(config.ConfigPath(), []byte("source: "+source+"\ntargets: {}\nextras:\n  - name: local\n    source: "+extraSource+"\n    targets:\n      - path: "+target+"\n        mode: copy\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := s.reloadConfig(); err != nil {
		t.Fatal(err)
	}
	state, err := config.SharedFileStatePath(config.ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(state), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(state, []byte("invalid: [\n"), 0600); err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest("POST", "/api/extras/sync", strings.NewReader(`{"name":"local"}`)))
	if !strings.Contains(rr.Body.String(), "cannot read shared file state") {
		t.Fatalf("missing state error: %d %s", rr.Code, rr.Body.String())
	}
	// A config with no shared: pointer has no shared extras, so its local extra still syncs.
	if got, err := os.ReadFile(filepath.Join(target, "rule.md")); err != nil || string(got) != "rule" {
		t.Fatalf("local extra not synced with bad state: %q %v", got, err)
	}
}

func TestSharedFileServerExtrasSyncLogsDetachFailure(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	s, source := newTestServer(t)
	root := filepath.Dir(config.ConfigPath())
	target := filepath.Join(t.TempDir(), "target")
	if err := os.MkdirAll(filepath.Join(root, "extra"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "extra", "rule.md"), []byte("shared\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config.ConfigPath(), []byte("source: "+source+"\ntargets: {}\nshared: {path: ./team.yaml}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	call := func(team string) *httptest.ResponseRecorder {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, "team.yaml"), []byte(team), 0644); err != nil {
			t.Fatal(err)
		}
		if err := s.reloadConfig(); err != nil {
			t.Fatal(err)
		}
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest("POST", "/api/extras/sync", strings.NewReader(`{}`)))
		return rr
	}
	if rr := call("version: 1\nextras:\n  - name: team\n    source: ./extra\n    file: rule.md\n    targets:\n      - path: " + target + "\n        mode: prepend\n"); rr.Code != 200 {
		t.Fatalf("initial: %d %s", rr.Code, rr.Body.String())
	}
	// A damaged managed marker makes the detach of the removed extra fail.
	if err := os.WriteFile(filepath.Join(target, "rule.md"), []byte("<!-- skillshare:extra broken -->\n"), 0644); err != nil {
		t.Fatal(err)
	}
	rr := call("version: 1\nextras: []\n")
	if !strings.Contains(rr.Body.String(), filepath.Join(target, "rule.md")) {
		t.Fatalf("detach did not fail: %d %s", rr.Code, rr.Body.String())
	}
	if entry := latestOpsEntry(t, s); entry.Command != "extras-sync" || entry.Status != "partial" {
		t.Fatalf("oplog: %+v", entry)
	}
}

func TestSharedFileServerPullReportsRetained(t *testing.T) {
	s, _ := newTestServer(t)
	root := config.BaseDir()
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	if err := os.MkdirAll(filepath.Join(root, "skills"), 0755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "rules")
	cfg := "git_root: root\nsource: " + filepath.Join(root, "skills") + "\ntargets: {}\nshared: {path: ./team.yaml}\n"
	if err := os.WriteFile(config.ConfigPath(), []byte(cfg), 0644); err != nil {
		t.Fatal(err)
	}
	initServerGitRepo(t, root)
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("config.yaml\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, root, "add", ".gitignore")
	testutil.RunGit(t, root, "commit", "-m", "ignore local config")
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, root, "remote", "add", "origin", remote)
	testutil.RunGit(t, root, "push", "-u", "origin", "HEAD")
	pushRemoteFile(t, remote, "team.yaml", "version: 1\nextras:\n  - name: rules\n    source: ./extras/rules\n    targets:\n      - path: "+target+"\n        mode: copy\n")
	pushRemoteFile(t, remote, "extras/rules/a.md", "shared\n")
	if rr := postPull(s, `{}`); rr.Code != 200 {
		t.Fatalf("%d %s", rr.Code, rr.Body.String())
	}
	edited := filepath.Join(target, "a.md")
	if err := os.WriteFile(edited, []byte("mine\n"), 0644); err != nil {
		t.Fatal(err)
	}
	pushRemoteFile(t, remote, "team.yaml", "version: 1\nextras: []\n")
	rr := postPull(s, `{}`)
	var resp struct {
		Retained []string `json:"retained"`
		Warnings []string `json:"warnings"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("%v: %s", err, rr.Body.String())
	}
	if !slices.Equal(resp.Retained, []string{edited}) || slices.ContainsFunc(resp.Warnings, func(w string) bool { return strings.Contains(w, edited) }) {
		t.Fatalf("retained: %d %s", rr.Code, rr.Body.String())
	}
}
