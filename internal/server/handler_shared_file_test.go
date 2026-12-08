package server

import (
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/testutil"
)

func TestSharedFileServerGuards(t *testing.T) {
	s, _ := newTestServer(t)
	dir := filepath.Dir(config.ConfigPath())
	shared := filepath.Join(dir, "team.yaml")
	target := filepath.Join(dir, "target")
	raw := "version: 1\nextras:\n  - name: rules\n    file: AGENTS.md\n    targets:\n      - path: " + target + "\n"
	if err := os.WriteFile(shared, []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := "source: " + filepath.Join(dir, "skills") + "\ntargets: {}\nshared: {path: ./team.yaml}\n"
	if err := os.WriteFile(config.ConfigPath(), []byte(cfg), 0644); err != nil {
		t.Fatal(err)
	}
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
	}
	for _, tc := range cases {
		t.Run(tc.method+tc.path, func(t *testing.T) {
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

func TestSharedFileServerUnavailable(t *testing.T) {
	s, _ := newTestServer(t)
	cfg := "source: " + filepath.Join(filepath.Dir(config.ConfigPath()), "skills") + "\ntargets: {}\nshared: {path: ./missing.yaml}\n"
	if err := os.WriteFile(config.ConfigPath(), []byte(cfg), 0644); err != nil {
		t.Fatal(err)
	}
	for _, url := range []string{"/api/config", "/api/git/status"} {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest("GET", url, nil))
		if rr.Code != 200 || !strings.Contains(rr.Body.String(), `"reason":"missing"`) {
			t.Errorf("%s: %d %s", url, rr.Code, rr.Body.String())
		}
	}
	rr := httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest("POST", "/api/extras/sync", strings.NewReader(`{}`)))
	if rr.Code != 409 || !strings.Contains(rr.Body.String(), "shared_unavailable") {
		t.Fatalf("%d %s", rr.Code, rr.Body.String())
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
	pushRemoteFile(t, remote, "team.yaml", "version: 2\n")
	rr = postPull(s, `{}`)
	if !strings.Contains(rr.Body.String(), "version") || !strings.Contains(rr.Body.String(), `"success":false`) {
		t.Fatalf("bad file: %d %s", rr.Code, rr.Body.String())
	}
	rr = postPull(s, `{}`)
	if !strings.Contains(rr.Body.String(), `"success":false`) || !strings.Contains(rr.Body.String(), "version") {
		t.Fatalf("up-to-date bad file: %d %s", rr.Code, rr.Body.String())
	}
	rr = httptest.NewRecorder()
	s.handler.ServeHTTP(rr, httptest.NewRequest("GET", "/api/git/status", nil))
	if !strings.Contains(rr.Body.String(), `"reason":"version"`) {
		t.Fatalf("status: %s", rr.Body.String())
	}
}

func TestSharedFileServerPrivacyDiagnostics(t *testing.T) {
	secret := "gh" + "p_" + strings.Repeat("z", 36)
	password := strings.Repeat("aB7", 8)
	// These credential-like values are synthetic test fixtures.
	assignment := strings.Join([]string{"pass", "word"}, "") + ": "
	urlPassword := strings.Join([]string{"fixture", "pass"}, "")
	url := strings.Join([]string{"https", "://", "alice", ":", urlPassword, "@", "example.test"}, "")
	for _, tc := range []struct{ name, raw, reason string }{
		{"comment", "version: 1\n# " + secret + "\n", "privacy"},
		{"plain", "version: 1\n" + assignment + password + "\n", "privacy"},
		{"single", "version: 1\n" + assignment + "'" + password + "'\n", "privacy"},
		{"double", "version: 1\n" + assignment + "\"" + password + "\"\n", "privacy"},
		{"url", "version: 1\n# " + url + "\n", "privacy"},
		{"parse", "version: 1\nextras: [\n", "parse"},
		{"unknown", "version: 1\nother: true\n", "unknown-key"},
		{"machine", "version: 1\nsources: {}\n", "machine-key"},
		{"later", "version: 1\nmcp: {}\n", "newer-section"},
		{"version", "version: 2\n", "version"},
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
				if !strings.Contains(body, tc.reason) || strings.Contains(body, secret) || strings.Contains(body, urlPassword) || strings.Contains(body, password) {
					t.Fatalf("%s %d %s", url, rr.Code, body)
				}
			}
		})
	}
}

func TestSharedFileServerConvertRefusesSharedOwner(t *testing.T) {
	s, home := newInstructionsServer(t, "claude")
	writeHome(t, home, ".claude/CLAUDE.md", "original\n")
	path := config.ConfigPath()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(b, []byte("\nshared: {path: ./team.yaml}\n")...), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "team.yaml"), []byte("version: 1\nextras:\n  - name: rules\n    file: AGENTS.md\n    targets: []\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"share_as", "share_into"} {
		rr := instructionsRequest(t, s, "POST", "/api/targets/claude/instructions/convert", `{"method":"import","apply":true,"`+field+`":"rules"}`)
		if rr.Code != 409 || !strings.Contains(rr.Body.String(), "shared_owned") {
			t.Errorf("%s: %d %s", field, rr.Code, rr.Body.String())
		}
	}
}

func TestSharedFileInstructionsVisible(t *testing.T) {
	s, _ := newTestServer(t)
	dir := filepath.Dir(config.ConfigPath())
	source := filepath.Join(dir, "instructions")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "AGENTS.md"), []byte("shared instructions"), 0644); err != nil {
		t.Fatal(err)
	}
	raw := "version: 1\nextras:\n  - name: team\n    file: AGENTS.md\n    source: ./instructions\n    targets: []\n"
	if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := "source: " + filepath.Join(dir, "skills") + "\ntargets: {}\nshared: {path: ./team.yaml}\n"
	if err := os.WriteFile(config.ConfigPath(), []byte(cfg), 0644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ url, want string }{{"/api/instructions", `"name":"team"`}, {"/api/instructions/team/content", "shared instructions"}} {
		rr := httptest.NewRecorder()
		s.handler.ServeHTTP(rr, httptest.NewRequest("GET", tc.url, nil))
		if rr.Code != 200 || !strings.Contains(rr.Body.String(), tc.want) {
			t.Fatalf("%s: %d %s", tc.url, rr.Code, rr.Body.String())
		}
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
			raw := "version: 1\nextras:\n  - name: team\n    file: AGENTS.md\n    source: ./instructions\n    targets:\n      - path: " + target + "\n        as: CLAUDE.md\n"
			shared := filepath.Join(dir, "team.yaml")
			if err := os.WriteFile(shared, []byte(raw), 0644); err != nil {
				t.Fatal(err)
			}
			cfg := readFile(t, config.ConfigPath()) + "\nshared: {path: ./team.yaml}\n"
			if err := os.WriteFile(config.ConfigPath(), []byte(cfg), 0644); err != nil {
				t.Fatal(err)
			}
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

func TestSharedFileInstructionsOmissionRefused(t *testing.T) {
	s, home := newInstructionsServer(t, "claude")
	target := filepath.Join(home, ".claude")
	dir := filepath.Dir(config.ConfigPath())
	raw := "version: 1\nextras:\n  - name: team\n    file: AGENTS.md\n    targets:\n      - path: " + target + "\n        as: CLAUDE.md\n"
	if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(config.ConfigPath(), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString("\nshared: {path: ./team.yaml}\n")
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	rr := instructionsRequest(t, s, "POST", "/api/instructions/assign", `{"targets":["claude"],"extras":[]}`)
	if rr.Code != 409 || !strings.Contains(rr.Body.String(), "shared_owned") {
		t.Fatalf("%d %s", rr.Code, rr.Body.String())
	}
	rr = instructionsRequest(t, s, "POST", "/api/instructions/local/restore", `{"target":"claude"}`)
	if rr.Code != 409 || !strings.Contains(rr.Body.String(), "shared_owned") {
		t.Fatalf("restore: %d %s", rr.Code, rr.Body.String())
	}
}

func TestSharedFilePullRootScopeRefusesUnavailable(t *testing.T) {
	s, src := newTestServer(t)
	root := config.BaseDir()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	setServerGitRoot(t, "root", src)
	initServerGitRepo(t, root)
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("config.yaml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, root, "add", ".gitignore")
	testutil.RunGit(t, root, "commit", "-m", "ignore config")
	src = root
	remote := filepath.Join(t.TempDir(), "remote.git")
	testutil.RunGit(t, "", "init", "--bare", remote)
	testutil.RunGit(t, src, "remote", "add", "origin", remote)
	testutil.RunGit(t, src, "push", "-u", "origin", "HEAD")
	f, err := os.OpenFile(config.ConfigPath(), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString("\nshared: {path: missing.yaml}\n")
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	rr := postPull(s, `{}`)
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), `"success":false`) {
		t.Fatalf("%d %s", rr.Code, rr.Body.String())
	}
	if entry := latestOpsEntry(t, s); entry.Command != "pull" || entry.Status == "ok" {
		t.Fatalf("oplog: %+v", entry)
	}
}
