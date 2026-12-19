package plugin

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestT3Explicit(t *testing.T) {
	root := filepath.Join(t.TempDir(), "roam-chat-context")
	writePluginFile(t, root, "updates/source.py", "raise Exception()")
	if _, err := Discover(t.Context(), root); err == nil {
		t.Fatal("unexpected automatic discovery")
	}
	s := &Service{ConfigPath: filepath.Join(t.TempDir(), "config.yaml"), StateDir: t.TempDir()}
	p, err := s.Preview(t.Context(), Request{Action: "add", Source: root, Targets: []string{"t3"}})
	if err != nil || p.Blocked {
		t.Fatalf("%+v %v", p, err)
	}
}

func TestT3Lifecycle(t *testing.T) {
	a, b := newHostFixture(t, false), newHostFixture(t, false)
	source, next, _ := repairGitSourceRepo(t, "frontend")
	r := Request{Action: "add", Targets: []string{"t3"}, Source: source, SourceRef: "main"}
	a.apply(r)
	stored, err := a.service.DiscoverManaged(t.Context(), "frontend", source, r.SourceRef, "")
	if err != nil || stored.Frontend == nil || len(stored.Candidates) != 1 || stored.Candidates[0].Targets[0] != "t3" {
		t.Fatalf("managed discovery: %+v %v", stored, err)
	}
	b.receive(a)
	b.apply(Request{Action: "sync"})
	check := Request{Action: "check", Name: "frontend"}
	p := b.preview(check)
	if len(p.Changes) != 1 || p.Changes[0].Action != "noop" || p.Changes[0].Frontend == nil {
		t.Fatalf("%+v", p)
	}
	update := Request{Action: "update", Name: "frontend", Targets: r.Targets, SourceRef: "next"}
	u := b.preview(update)
	if u.Blocked || u.Changes[0].Binding.Commit != next {
		t.Fatalf("%+v", u)
	}
	b.apply(update)
	a.receive(b)
	p = a.preview(check)
	if p.Changes[0].Action != "update-available" || p.Changes[0].Binding.Commit != next {
		t.Fatalf("%+v", p)
	}
	a.apply(Request{Action: "sync"})
	a.apply(Request{Action: "remove", Name: "frontend"})
}

func TestT3Compatibility(t *testing.T) {
	s := Service{}
	for _, tc := range []struct{ source, commit, platform, arch, version, want string }{
		{roamSource, roamCommit, "darwin", "arm64", "0.1.16", "version-matched"},
		{roamSource + ".git", roamCommit, "darwin", "arm64", "0.1.17", "incompatible"},
		{roamSource, roamCommit, "darwin", "arm64", "0.1.16-nightly", "incompatible"},
		{roamSource, roamCommit, "darwin", "arm64", "", "unknown"},
		{roamSource, "moved", "darwin", "arm64", "0.1.16", "unknown"},
		{roamSource + "-fork", roamCommit, "darwin", "arm64", "0.1.16", "unknown"},
		{roamSource, roamCommit, "darwin", "amd64", "0.1.16", "unknown"},
		{roamSource, roamCommit, "linux", "arm64", "0.1.16", "unknown"},
	} {
		f := s.t3Frontend(Binding{Source: tc.source, Commit: tc.commit, SourceRef: "v0.11.0"}, T3Desktop{OS: tc.platform, Arch: tc.arch, Version: tc.version})
		if f.Compatibility != tc.want || !strings.HasPrefix(f.Setup, tc.source[:len(roamSource)]) {
			t.Fatalf("%+v: %+v", tc, f)
		}
	}
}

func TestT3DesktopSettings(t *testing.T) {
	base := t.TempDir()
	t.Setenv("T3CODE_HOME", base)
	path := filepath.Join(base, "userdata", "desktop-settings.json")
	s := Service{}
	if d := s.t3Desktop(t.Context()); d.Saved != "unknown" {
		t.Fatalf("%+v", d)
	}
	dir := filepath.Join(base, "build")
	writePluginFile(t, dir, "index.html", "ok")
	for _, tc := range []struct{ body, want string }{
		{"{}", "bundled"},
		{"null", "unknown"},
		{"{", "unknown"},
		{`{"customFrontend":null}`, "bundled"},
		{`{"customFrontend":{}}`, "unknown"},
		{`{"customFrontend":{"directory":` + strconv.Quote(dir) + `}}`, "directory"},
		{`{"customFrontend":{"directory":` + strconv.Quote(filepath.Join(dir, "gone")) + `}}`, "missing"},
		{`{"customFrontend":{"server":"https://private.invalid","publicKey":"private"}}`, "server"},
	} {
		writePluginFile(t, base, "userdata/desktop-settings.json", tc.body)
		d := s.t3Desktop(t.Context())
		raw, _ := json.Marshal(d)
		if d.Saved != tc.want || strings.Contains(string(raw), "private") {
			t.Fatalf("%q → %s", tc.body, raw)
		}
		saved, _ := os.ReadFile(path)
		if string(saved) != tc.body {
			t.Fatal("rewrote settings")
		}
	}
}

func TestT3BundleVersion(t *testing.T) {
	root := t.TempDir()
	probe := func() string {
		return t3Version(t.Context(), []string{root}, func(ctx context.Context, path string) (string, error) {
			raw, err := os.ReadFile(path)
			return string(raw), err
		})
	}
	if probe() != "" {
		t.Fatal("absent bundle")
	}
	writePluginFile(t, root, "T3 Code (Beta).app/Contents/Info.plist", "0.1.16-nightly")
	if probe() != "0.1.16-nightly" {
		t.Fatal("lost version suffix")
	}
	writePluginFile(t, root, "T3 Code.app/Contents/Info.plist", "0.1.16")
	if probe() != "" {
		t.Fatal("ambiguous bundle")
	}
}

func TestT3RecheckUnderLock(t *testing.T) {
	fx := newHostFixture(t, false)
	s := fx.service
	version := "0.1.16"
	s.readT3 = func(context.Context) T3Desktop {
		return T3Desktop{OS: "darwin", Arch: "arm64", Version: version, Saved: "bundled"}
	}
	r := Request{Action: "add", Source: roamSource, SourceRef: "v0.11.0", Targets: []string{"t3"}}
	// Stand in for the remote checkout with the same discovery cache a CLI add uses.
	s.reads = &reads{}
	d := &Discovery{Source: r.Source, SourceRef: r.SourceRef, Commit: roamCommit, Digest: "fixture", Candidates: []Candidate{{Name: "roam-chat-context", Targets: r.Targets}}}
	_, _ = s.reads.sources.get("t3\x00"+r.Source+"\x00"+r.SourceRef+"\x00", func() (*Discovery, error) { return d, nil })
	p := fx.preview(r)
	if p.Blocked || p.Changes[0].Frontend.Compatibility != "version-matched" {
		t.Fatalf("%+v", p)
	}
	version = "0.1.17"
	if _, err := s.Apply(t.Context(), r, p.Revision); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("stale approval: %v", err)
	}
	p = fx.preview(r)
	if !p.Blocked || p.Changes[0].Frontend.Compatibility != "incompatible" {
		t.Fatalf("%+v", p)
	}
	if _, err := s.Apply(t.Context(), r, p.Revision); err == nil {
		t.Fatal("applied incompatible release")
	}
	for _, path := range []string{s.ConfigPath, s.statePath(), filepath.Join(s.managedRoot(), "t3")} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("unexpected mutation: %s", path)
		}
	}
}

func TestT3SnapshotBoundaries(t *testing.T) {
	fx := newHostFixture(t, false)
	s := fx.service
	s.Run = func(context.Context, string, []string, string, ...string) ([]byte, error) {
		t.Fatal("invoked a native command")
		return nil, nil
	}
	t.Setenv("T3CODE_HOME", fx.home)
	src := filepath.Join(fx.home, "frontend")
	writePluginFile(t, src, "dist/index.html", "original")
	writePluginFile(t, src, "package.json", `{"scripts":{"install":"touch ran","build":"touch ran"}}`)
	settings := `{"customFrontend":{"directory":` + strconv.Quote(filepath.Join(src, "dist")) + `}}`
	files := map[string]string{"userdata/desktop-settings.json": settings, "helper/graph": "synthetic", "helper/install.py": "raise Exception()"}
	for path, value := range files {
		writePluginFile(t, fx.home, path, value)
	}
	add := Request{Action: "add", Targets: []string{"t3"}, Source: src}
	p := fx.preview(add)
	f := p.Changes[0].Frontend
	if f == nil || f.Build != "" || f.Desktop.Saved != "directory" {
		t.Fatalf("%+v", f)
	}
	for _, path := range []string{s.ConfigPath, s.statePath(), f.Snapshot} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("preview wrote %s", path)
		}
	}
	fx.apply(add)
	check := Request{Action: "check", Name: "frontend"}
	assertFile := func(path, want string) {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil || string(raw) != want {
			t.Fatalf("%s: %s %v", path, raw, err)
		}
	}
	config, _ := os.ReadFile(s.ConfigPath)
	state, _ := os.ReadFile(s.statePath())
	if strings.Contains(string(config), f.Snapshot) || strings.Contains(string(config), "desktop-settings") {
		t.Fatal("shared host observation")
	}
	p = fx.preview(check)
	if p.Changes[0].Frontend.Build != filepath.Join(f.Snapshot, "dist") {
		t.Fatalf("missing build: %+v", p)
	}
	writePluginFile(t, src, "dist/index.html", "second")
	if c := fx.preview(check).Changes[0]; c.Action != "update-available" {
		t.Fatalf("%+v", c)
	}
	assertFile(s.ConfigPath, string(config))
	assertFile(s.statePath(), string(state))
	update := Request{Action: "update", Name: "frontend", Targets: add.Targets}
	u := fx.preview(update)
	writePluginFile(t, src, "dist/index.html", "third")
	if _, err := s.Apply(t.Context(), update, u.Revision); err == nil {
		t.Fatal("accepted changed source")
	}
	c := u.Changes[0]
	if err := s.applyChange(t.Context(), c, &c.Binding); err == nil {
		t.Fatal("staged unreviewed content")
	}
	index := filepath.Join(f.Snapshot, "dist/index.html")
	assertFile(index, "original")
	fx.apply(update)
	assertFile(index, "third")
	for _, dir := range []string{src, f.Snapshot} {
		if _, err := os.Stat(filepath.Join(dir, "ran")); !os.IsNotExist(err) {
			t.Fatal("ran source scripts")
		}
	}
	remove := Request{Action: "remove", Name: "frontend", Targets: add.Targets}
	writePluginFile(t, f.Snapshot, "local", "edited")
	if !fx.preview(remove).Blocked {
		t.Fatal("removal of edited snapshot allowed")
	}
	assertFile(index, "third")
	if err := os.Remove(filepath.Join(f.Snapshot, "local")); err != nil {
		t.Fatal(err)
	}
	fx.apply(remove)
	if _, err := os.Stat(f.Snapshot); !os.IsNotExist(err) {
		t.Fatal("managed files remain")
	}
	for path, value := range files {
		assertFile(filepath.Join(fx.home, path), value)
	}
	assertFile(filepath.Join(src, "dist/index.html"), "third")
}

func TestT3RefusesForeignDirectories(t *testing.T) {
	fx := newHostFixture(t, false)
	source := filepath.Join(fx.home, "frontend")
	writePluginFile(t, source, "index.html", "candidate")
	add := Request{Action: "add", Source: source, Targets: []string{"t3"}}
	dir := filepath.Dir(fx.preview(add).Changes[0].Frontend.Snapshot)
	outside := t.TempDir()
	writePluginFile(t, outside, "index.html", "foreign")
	if err := os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, dir); err != nil {
		t.Skip(err)
	}
	if !fx.preview(add).Blocked {
		t.Fatal("accepted symlink")
	}
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	writePluginFile(t, dir, "content/index.html", "foreign")
	if !fx.preview(add).Blocked {
		t.Fatal("accepted unowned directory")
	}
}

func TestT3MachineSelection(t *testing.T) {
	a, b := newHostFixture(t, false), newHostFixture(t, false)
	source, _, _ := repairGitSourceRepo(t, "frontend")
	a.apply(Request{Action: "add", Source: source, Targets: []string{"t3"}})
	b.receive(a)
	p := b.preview(Request{Action: "check", Name: "frontend"})
	if len(p.Changes) != 1 || p.Changes[0].Frontend == nil || p.Changes[0].Action != "native-check" {
		t.Fatalf("%+v", p)
	}
	before, _ := os.ReadFile(b.service.ConfigPath)
	b.apply(Request{Action: "disable", Name: "frontend", Targets: []string{"t3"}, MachineLocal: true})
	after, _ := os.ReadFile(b.service.ConfigPath)
	if string(after) != string(before) {
		t.Fatal("local selection changed shared declaration")
	}
	p = b.preview(Request{Action: "sync"})
	for _, c := range p.Changes {
		if c.Action == "install" {
			t.Fatal("disabled machine would install")
		}
	}
}

func TestT3UnchangedSourceRechecksDesktop(t *testing.T) {
	fx := newHostFixture(t, false)
	s := fx.service
	name := "roam-chat-context"
	version := "0.1.16"
	s.readT3 = func(context.Context) T3Desktop {
		return T3Desktop{OS: "darwin", Arch: "arm64", Version: version, Saved: "bundled"}
	}
	ref := "v0.11.0"
	b := Binding{ID: name, Plugin: name, Source: roamSource, SourceRef: ref, Digest: "fixture", Commit: roamCommit}
	writePluginFile(t, fx.home, "config.yaml", "plugins:\n  version: 2\n  packages:\n    "+name+":\n      bindings:\n        t3:\n          source: "+roamSource+"\n          source_ref: "+ref+"\n          plugin: "+name+"\n")
	seedLocalBinding(t, s, name, "t3", b)
	s.reads = &reads{}
	d := &Discovery{Source: b.Source, SourceRef: ref, Commit: b.Commit, Digest: b.Digest, Candidates: []Candidate{{Name: name, Targets: []string{"t3"}}}}
	_, _ = s.reads.sources.get("t3\x00"+b.Source+"\x00"+ref+"\x00", func() (*Discovery, error) { return d, nil })
	check := Request{Action: "check", Name: name}
	p := fx.preview(check)
	if c := p.Changes[0]; c.Action != "noop" || c.Frontend.Compatibility != "version-matched" {
		t.Fatalf("%+v", c)
	}
	version = "0.1.17"
	p = fx.preview(check)
	if c := p.Changes[0]; c.Action != "noop" || c.Frontend.Compatibility != "incompatible" {
		t.Fatalf("%+v", c)
	}
	d.Commit = "different"
	p = fx.preview(check)
	if c := p.Changes[0]; c.Action != "update-available" || c.Frontend.Compatibility != "unknown" {
		t.Fatalf("%+v", c)
	}
	d.Commit = roamCommit
	d.Digest = "changed"
	update := Request{Action: "update", Name: name, Targets: []string{"t3"}}
	p = fx.preview(update)
	if !p.Blocked {
		t.Fatalf("incompatible update: %+v", p)
	}
	before, _ := os.ReadFile(s.statePath())
	if _, err := s.Apply(t.Context(), update, p.Revision); err == nil {
		t.Fatal("applied blocked update")
	}
	after, _ := os.ReadFile(s.statePath())
	if string(before) != string(after) {
		t.Fatal("blocked update changed state")
	}
}
