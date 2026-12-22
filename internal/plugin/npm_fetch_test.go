package plugin

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// tarEntry is one entry of a fixture tarball; link makes it a symlink to that target.
type tarEntry struct {
	name, body, link string
}

func npmTarball(t *testing.T, entries []tarEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		hdr := &tar.Header{Name: e.name, Mode: 0644, Size: int64(len(e.body)), Typeflag: tar.TypeReg}
		if e.link != "" {
			hdr.Typeflag, hdr.Linkname, hdr.Size = tar.TypeSymlink, e.link, 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// npmFixture is a fake registry: package name → version → tarball. latest names each package's
// latest version; tampered serves a tarball that does not match its published integrity.
type npmFixture struct {
	mu       sync.Mutex
	packages map[string]map[string][]byte
	latest   map[string]string
	tampered bool
	requests []string
}

func (f *npmFixture) publish(name, version string, tarball []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.packages[name] == nil {
		f.packages[name] = map[string][]byte{}
	}
	f.packages[name][version] = tarball
	f.latest[name] = version
}

// ompNpmPackage is a tarball of an OMP-loadable package: a package.json declaring an extension.
func ompNpmPackage(t *testing.T, name, version string, extra ...tarEntry) []byte {
	t.Helper()
	manifest := `{"name":"` + name + `","version":"` + version + `","omp":{"extensions":["./index.js"]}}`
	return npmTarball(t, append([]tarEntry{{name: "package/package.json", body: manifest}, {name: "package/index.js", body: "export default () => {}\n"}}, extra...))
}

func newNpmFixture(t *testing.T) *npmFixture {
	t.Helper()
	f := &npmFixture{packages: map[string]map[string][]byte{}, latest: map[string]string{}}
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.requests = append(f.requests, r.URL.EscapedPath())
		if strings.HasPrefix(r.URL.Path, "/-/tarball/") {
			name, version, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/-/tarball/"), "/-/")
			data := f.packages[name][version]
			if data == nil {
				http.NotFound(w, r)
				return
			}
			if f.tampered {
				data = append(bytes.Clone(data), 0)
			}
			_, _ = w.Write(data)
			return
		}
		path := strings.TrimPrefix(r.URL.EscapedPath(), "/")
		i := strings.LastIndex(path, "/")
		name := registryPackageName(path[:i])
		version := path[i+1:]
		if version == "latest" {
			version = f.latest[name]
		}
		data := f.packages[name][version]
		if data == nil {
			http.NotFound(w, r)
			return
		}
		sum := sha512.Sum512(data)
		_ = json.NewEncoder(w).Encode(map[string]any{"name": name, "version": version, "dist": map[string]string{
			"tarball":   server.URL + "/-/tarball/" + name + "/-/" + version,
			"integrity": "sha512-" + base64.StdEncoding.EncodeToString(sum[:]),
		}})
	}))
	t.Cleanup(server.Close)
	old := npmRegistry
	npmRegistry = server.URL
	t.Cleanup(func() { npmRegistry = old })
	return f
}

func registryPackageName(s string) string { return strings.Replace(s, "%2f", "/", 1) }

func TestAcquireNpmUnpacksTheVerifiedTarball(t *testing.T) {
	f := newNpmFixture(t)
	f.publish("@scope/omp-tool", "1.2.0", ompNpmPackage(t, "@scope/omp-tool", "1.2.0", tarEntry{name: "package/lib/util.js", body: "util"}))
	root, source, cleanup, err := acquireRef(context.Background(), "npm:@scope/omp-tool", "")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	data, err := os.ReadFile(filepath.Join(root, "lib", "util.js"))
	if err != nil || string(data) != "util" || source != "npm:@scope/omp-tool" {
		t.Fatalf("unpacked %q from %s: %v", data, source, err)
	}
}

func TestAcquireNpmFetchesThePinnedVersion(t *testing.T) {
	f := newNpmFixture(t)
	f.publish("omp-tool", "1.0.0", ompNpmPackage(t, "omp-tool", "1.0.0"))
	f.publish("omp-tool", "2.0.0", ompNpmPackage(t, "omp-tool", "2.0.0"))
	root, _, cleanup, err := acquireRef(context.Background(), "npm:omp-tool", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if got := ompInstallVersion(root); got != "1.0.0" {
		t.Fatalf("unpacked version %q, want the pinned 1.0.0", got)
	}
}

func TestAcquireNpmRefusesATarballThatFailsItsIntegrity(t *testing.T) {
	f := newNpmFixture(t)
	f.publish("omp-tool", "1.0.0", ompNpmPackage(t, "omp-tool", "1.0.0"))
	f.tampered = true
	if _, _, cleanup, err := acquireRef(context.Background(), "npm:omp-tool", ""); err == nil || !strings.Contains(err.Error(), "integrity") {
		cleanup()
		t.Fatalf("tampered tarball: %v", err)
	}
}

func TestAcquireNpmRefusesRangesAndTags(t *testing.T) {
	newNpmFixture(t)
	for _, source := range []string{"npm:omp-tool@^1.0.0", "npm:omp-tool@next", "npm:omp-tool@1.0.0+build"} {
		if _, _, cleanup, err := acquireRef(context.Background(), source, ""); err == nil || !strings.Contains(err.Error(), "exact version") {
			cleanup()
			t.Fatalf("%s: %v", source, err)
		}
	}
}

func TestUnpackNpmTarballRefusesPathsOutsideThePackage(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "p.tgz")
	if err := os.WriteFile(archive, npmTarball(t, []tarEntry{{name: "package/../../escaped", body: "x"}}), 0600); err != nil {
		t.Fatal(err)
	}
	if err := unpackNpmTarball(archive, filepath.Join(dir, "out")); err == nil {
		t.Fatal("an entry leaving the package was unpacked")
	}
	if _, err := os.Stat(filepath.Join(dir, "escaped")); !os.IsNotExist(err) {
		t.Fatalf("escaped file written: %v", err)
	}
}

func TestUnpackNpmTarballSkipsLinks(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "p.tgz")
	if err := os.WriteFile(archive, npmTarball(t, []tarEntry{{name: "package/secret", link: "/etc/passwd"}, {name: "package/index.js", body: "ok"}}), 0600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	if err := unpackNpmTarball(archive, out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(out, "secret")); !os.IsNotExist(err) {
		t.Fatalf("link entry written: %v", err)
	}
}

// The dashboard translates a failed download by its key, not by Go's English message.
func TestAcquireNpmFailuresCarryTranslationKeys(t *testing.T) {
	f := newNpmFixture(t)
	f.publish("omp-tool", "1.0.0", ompNpmPackage(t, "omp-tool", "1.0.0"))
	_, _, cleanup, err := acquireRef(context.Background(), "npm:omp-typo", "")
	cleanup()
	if key, args := ErrorKey(err); key != "plugins.error.npmNotFound" || args["package"] != "omp-typo" {
		t.Fatalf("missing package: %q %v (%v)", key, args, err)
	}
	_, _, cleanup, err = acquireRef(context.Background(), "npm:omp-tool@9.0.0", "")
	cleanup()
	if key, args := ErrorKey(err); key != "plugins.error.npmNotFound" || args["package"] != "omp-tool@9.0.0" {
		t.Fatalf("missing version: %q %v (%v)", key, args, err)
	}
	f.tampered = true
	_, _, cleanup, err = acquireRef(context.Background(), "npm:omp-tool", "")
	cleanup()
	if key, _ := ErrorKey(err); key != "plugins.error.npmIntegrity" {
		t.Fatalf("tampered tarball: %q (%v)", key, err)
	}
}
