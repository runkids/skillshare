//go:build !online

package integration

import (
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"skillshare/internal/testutil"
)

func TestArchiveCLIEndToEnd(t *testing.T) {
	var mu sync.Mutex
	var payload []byte
	servePayload := func(zip []byte) {
		mu.Lock()
		payload = zip
		mu.Unlock()
	}
	pack := func(files map[string]string) []byte { return testutil.ZIP(t, files) }
	serve := func(member, version string) {
		servePayload(pack(map[string]string{member + "/SKILL.md": "# Brief " + version}))
	}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		_, _ = w.Write(payload)
	}))
	defer srv.Close()
	// SSL_CERT_FILE is not used by Go's macOS platform verifier. Build a
	// fixture-only CLI with explicit roots, keeping normal TLS verification.
	projectRoot := findProjectRoot(t)
	fixtureDir := t.TempDir()
	binary := filepath.Join(fixtureDir, "skillshare.exe")
	initFile := filepath.Join(fixtureDir, "tls.go")
	initSource := fmt.Sprintf(`package main
import ("crypto/tls"; "crypto/x509"; "net/http")
func init() {
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(%q)) { panic("invalid fixture certificate") }
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: roots}
	http.DefaultTransport = transport
}
`, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}))
	if err := os.WriteFile(initFile, []byte(initSource), 0600); err != nil {
		t.Fatal(err)
	}
	overlay, err := json.Marshal(map[string]any{"Replace": map[string]string{
		filepath.Join(projectRoot, "cmd", "skillshare", "archive_tls_fixture.go"): initFile,
	}})
	if err != nil {
		t.Fatal(err)
	}
	overlayFile := filepath.Join(fixtureDir, "overlay.json")
	if err := os.WriteFile(overlayFile, overlay, 0600); err != nil {
		t.Fatal(err)
	}
	build := exec.Command("go", "build", "-overlay", overlayFile, "-o", binary, "./cmd/skillshare")
	build.Dir = projectRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build fixture CLI: %v\n%s", err, out)
	}
	// Project mode runs on a tar.gz, so each format crosses both modes' records.
	for _, mode := range []string{"-g", "-p"} {
		url := srv.URL + "/pack.zip"
		if mode == "-p" {
			url = srv.URL + "/pack.tar.gz"
			pack = func(files map[string]string) []byte { return testutil.Tar(t, files, true) }
		}
		t.Run(mode, func(t *testing.T) {
			serve("brief", "v1")
			sb := testutil.NewSandbox(t)
			sb.BinaryPath = binary
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			cwd, source := sb.Root, sb.SourcePath
			if mode == "-p" {
				cwd = sb.SetupProjectDir("claude")
				source = filepath.Join(cwd, ".skillshare", "skills")
			}
			run := func(args ...string) *testutil.Result { return sb.RunCLIInDir(cwd, append(args, mode)...) }
			run("install", url, "--name", "custom", "--into", "legal").AssertSuccess(t)
			run("install", url, "--name", "other", "--into", "legal").AssertSuccess(t)
			run("check", "--json", "--exit-code").AssertSuccess(t)
			result := run("update", "--all", "--json")
			result.AssertSuccess(t)
			var counts struct {
				Updated  int
				UpToDate int `json:"up_to_date"`
			}
			if err := json.Unmarshal([]byte(result.Stdout), &counts); err != nil || counts.Updated != 0 || counts.UpToDate != 2 {
				t.Fatalf("no-op update = %s %v", result.Stdout, err)
			}
			serve("brief", "v2")
			run("check", "--json", "--exit-code").AssertExitCode(t, 1)
			file := filepath.Join(source, "legal", "custom", "SKILL.md")
			sb.WriteFile(file, "# Local edit")
			run("update", "--all", "--json").AssertSuccess(t)
			run("update", "legal/custom", "legal/other", "--json").AssertSuccess(t)
			if got := sb.ReadFile(file); got != "# Local edit" {
				t.Fatalf("bulk update overwrote local edits: %s", got)
			}
			if got := sb.ReadFile(filepath.Join(source, "legal", "other", "SKILL.md")); got != "# Brief v2" {
				t.Fatalf("bulk update skipped an unmodified member: %s", got)
			}
			run("check", "legal/custom", "--diff").AssertOutputContains(t, "modified SKILL.md")
			direct := run("install", url, "--name", "custom", "--into", "legal", "--update")
			direct.AssertFailure(t)
			direct.AssertAnyOutputContains(t, "local changes")
			if got := sb.ReadFile(file); got != "# Local edit" {
				t.Fatalf("install --update overwrote local edits: %s", got)
			}
			run("update", "--all", "--json", "--force").AssertSuccess(t)
			if got := sb.ReadFile(file); got != "# Brief v2" {
				t.Fatalf("force did not restore the archive: %s", got)
			}
		})
	}
	pack = func(files map[string]string) []byte { return testutil.ZIP(t, files) }

	// A repack serves the same files in other bytes; for tar.gz, an uncompressed tar.
	for _, format := range []struct {
		ext          string
		pack, repack func(map[string]string) []byte
	}{
		{".zip", func(f map[string]string) []byte { return testutil.ZIP(t, f) }, func(f map[string]string) []byte { return testutil.StoredZIP(t, f) }},
		{".tar.gz", func(f map[string]string) []byte { return testutil.Tar(t, f, true) }, func(f map[string]string) []byte { return testutil.Tar(t, f, false) }},
	} {
		t.Run("compares-files-per-skill"+format.ext, func(t *testing.T) {
			files := map[string]string{"a/SKILL.md": "# A", "b/SKILL.md": "# B"}
			servePayload(format.pack(files))
			sb := testutil.NewSandbox(t)
			sb.BinaryPath = binary
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			sb.RunCLI("install", srv.URL+"/pack"+format.ext, "-s", "a,b").AssertSuccess(t)
			servePayload(format.repack(files))
			sb.RunCLI("check", "--json", "--exit-code").AssertSuccess(t)
			files["b/SKILL.md"] = "# B v2"
			servePayload(format.pack(files))
			result := sb.RunCLI("update", "--all", "--json")
			result.AssertSuccess(t)
			var counts struct {
				Updated  int
				UpToDate int `json:"up_to_date"`
			}
			if err := json.Unmarshal([]byte(result.Stdout), &counts); err != nil || counts.Updated != 1 || counts.UpToDate != 1 {
				t.Fatalf("update after one member changed = %s %v", result.Stdout, err)
			}
			if got := sb.ReadFile(filepath.Join(sb.SourcePath, "b", "SKILL.md")); got != "# B v2" {
				t.Fatalf("changed member not updated: %s", got)
			}
		})
	}

	t.Run("query-url-not-recorded", func(t *testing.T) {
		serve("brief", "v1")
		sb := testutil.NewSandbox(t)
		sb.BinaryPath = binary
		defer sb.Cleanup()
		sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
		project := sb.SetupProjectDir("claude")
		skills := filepath.Join(project, ".skillshare", "skills")
		query := srv.URL + "/pack.zip?token=fixture-secret"
		sb.RunCLIInDir(project, "install", srv.URL+"/pack.zip", "--name", "custom", "--into", "legal", "-p").AssertSuccess(t)
		// Replacing a declared skill from a query URL leaves no record or declaration.
		install := sb.RunCLIInDir(project, "install", query, "--name", "custom", "--into", "legal", "--force", "-p")
		install.AssertSuccess(t)
		install.AssertAnyOutputContains(t, "not recorded")
		for _, line := range strings.Split(install.Stdout+install.Stderr, "\n") {
			if strings.Contains(line, "not recorded") && strings.Contains(line, "fixture-secret") {
				t.Fatalf("warning shows the query: %s", line)
			}
		}
		for _, file := range []string{filepath.Join(project, ".skillshare", "config.yaml"), filepath.Join(skills, ".metadata.json")} {
			if got := sb.ReadFile(file); strings.Contains(got, "pack.zip") || strings.Contains(got, "legal/custom") {
				t.Fatalf("%s still records the skill:\n%s", file, got)
			}
		}
		sb.RunCLIInDir(project, "check", "--json", "-p").AssertOutputContains(t, `"skills": []`)
		sb.RunCLIInDir(project, "update", "--all", "--json", "-p").AssertOutputNotContains(t, "custom")
		serve("brief", "v2")
		sb.RunCLIInDir(project, "install", query, "--name", "custom", "--into", "legal", "--force", "-p").AssertSuccess(t)
		if got := sb.ReadFile(filepath.Join(skills, "legal", "custom", "SKILL.md")); got != "# Brief v2" {
			t.Fatalf("reinstall with --force kept %q", got)
		}
	})

	t.Run("wrapped-default-config-reinstall", func(t *testing.T) {
		serve("brief-1.0.0", "v1")
		sb := testutil.NewSandbox(t)
		sb.BinaryPath = binary
		defer sb.Cleanup()
		sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
		project := sb.SetupProjectDir("claude")
		sb.RunCLIInDir(project, "install", srv.URL+"/pack.zip", "-p").AssertSuccess(t)
		skills := filepath.Join(project, ".skillshare", "skills")
		if err := os.RemoveAll(skills); err != nil {
			t.Fatal(err)
		}
		sb.RunCLIInDir(project, "install", "-p").AssertSuccess(t)
		if got := sb.ReadFile(filepath.Join(skills, "brief-1-0-0", "SKILL.md")); got != "# Brief v1" {
			t.Fatalf("config reinstall restored %q", got)
		}
	})
}
