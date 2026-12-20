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

func TestT3SourceUpdateExplainsSeparateBuild(t *testing.T) {
	fx := newHostFixture(t, false)
	t.Setenv("T3CODE_HOME", fx.home)
	source := filepath.Join(fx.home, "frontend")
	writePluginFile(t, source, "README.md", "version one")
	build := filepath.Join(fx.home, "external-build")
	writePluginFile(t, build, "index.html", "working version one")
	settings := `{"customFrontend":{"directory":` + strconv.Quote(build) + `}}`
	writePluginFile(t, fx.home, "userdata/desktop-settings.json", settings)
	fx.apply(Request{Action: "add", Source: source, Targets: []string{"t3"}})
	other := filepath.Join(fx.home, "other")
	writePluginFile(t, other, "index.html", "other frontend")
	fx.apply(Request{Action: "add", Source: other, Targets: []string{"t3"}})
	writePluginFile(t, source, "README.md", "version two")
	r := Request{Action: "update", Name: "frontend", Targets: []string{"t3"}}
	p := fx.preview(r)
	if p.Blocked || p.Changes[0].Frontend == nil || !strings.Contains(p.Changes[0].Frontend.Guidance, "does not rebuild") {
		t.Fatalf("missing preview guidance: %+v", p)
	}
	writePluginFile(t, source, "README.md", "version three")
	if _, err := fx.service.Apply(t.Context(), r, p.Revision); err == nil {
		t.Fatal("accepted stale source-only update")
	}
	if got, err := os.ReadFile(filepath.Join(build, "index.html")); err != nil || string(got) != "working version one" {
		t.Fatalf("failed update changed selected build: %q %v", got, err)
	}
	p = fx.preview(r)
	result, err := fx.service.Apply(t.Context(), r, p.Revision)
	if err != nil || len(result.Results) == 0 || result.Results[0].Frontend == nil || !strings.Contains(result.Results[0].Frontend.Guidance, "does not rebuild") {
		t.Fatalf("update result: %+v %v", result, err)
	}
	for path, want := range map[string]string{filepath.Join(build, "index.html"): "working version one", filepath.Join(fx.home, "userdata/desktop-settings.json"): settings} {
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Fatalf("changed %s: %q %v", path, got, err)
		}
	}
}

func TestT3OwnershipRejectsLinkedMarker(t *testing.T) {
	fx := newHostFixture(t, false)
	source := filepath.Join(fx.home, "frontend")
	writePluginFile(t, source, "index.html", "working")
	add := Request{Action: "add", Source: source, Targets: []string{"t3"}}
	fx.apply(add)
	p := fx.preview(Request{Action: "remove", Name: "frontend", Targets: []string{"t3"}})
	b := p.Changes[0].Binding
	root := fx.service.snapshotPath(b, "t3")
	marker := filepath.Join(root, ".skillshare-owner")
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(source, "index.html"), marker); err != nil {
		t.Fatal(err)
	}
	if fx.service.ownedSnapshot(b, "t3") {
		t.Fatal("accepted linked ownership marker")
	}
	if err := fx.service.applyAdditional(t.Context(), Change{Target: "t3", Action: "remove"}, b); err == nil {
		t.Fatal("removed snapshot with linked marker")
	}
	if got, err := os.ReadFile(filepath.Join(root, "content", "index.html")); err != nil || string(got) != "working" {
		t.Fatalf("snapshot changed: %q %v", got, err)
	}
}

func TestT3ManagedDiscoveryWithoutSnapshot(t *testing.T) {
	fx := newHostFixture(t, false)
	source := filepath.Join(fx.home, "frontend")
	writePluginFile(t, source, "README.md", "frontend")
	fx.apply(Request{Action: "add", Source: source, Targets: []string{"t3"}})
	check := func() {
		t.Helper()
		d, err := fx.service.DiscoverManaged(t.Context(), "frontend", source, "", "")
		if err != nil || d.Frontend == nil || len(d.Candidates) != 1 || d.Candidates[0].Name != "frontend" {
			t.Fatalf("managed discovery: %+v %v", d, err)
		}
	}
	check()
	fx.apply(Request{Action: "disable", Name: "frontend", Targets: []string{"t3"}})
	fx.apply(Request{Action: "sync"})
	check()
	if _, err := fx.service.DiscoverManaged(t.Context(), "frontend", filepath.Join(fx.home, "unrelated"), "", ""); err == nil {
		t.Fatal("used a managed binding to designate an unrelated source")
	}
}

func TestT3ManagedRemoteDiscoveryBeforeSync(t *testing.T) {
	a, b := newHostFixture(t, false), newHostFixture(t, false)
	source, _, _ := repairGitSourceRepo(t, "frontend")
	a.apply(Request{Action: "add", Source: source, SourceRef: "main", Targets: []string{"t3"}})
	b.receive(a)
	b.activate()
	d, err := b.service.DiscoverManaged(t.Context(), "frontend", source, "main", "")
	if err != nil || d.Frontend == nil || len(d.Candidates) == 0 {
		t.Fatalf("remote discovery before sync: %+v %v", d, err)
	}
}

func TestT3BatchUpdateIsolatesSelectedBuild(t *testing.T) {
	fx := newHostFixture(t, false)
	t.Setenv("T3CODE_HOME", fx.home)
	install := func(name string) string {
		t.Helper()
		source := filepath.Join(fx.home, name)
		writePluginFile(t, source, "index.html", "old")
		r := Request{Action: "add", Source: source, Targets: []string{"t3"}}
		snapshot := fx.preview(r).Changes[0].Frontend.Snapshot
		fx.apply(r)
		return snapshot
	}
	selected, healthy := install("alpha"), install("beta")
	writePluginFile(t, fx.home, "userdata/desktop-settings.json", `{"customFrontend":{"directory":`+strconv.Quote(selected)+`}}`)
	if err := os.Remove(filepath.Join(fx.home, "alpha", "index.html")); err != nil {
		t.Fatal(err)
	}
	writePluginFile(t, filepath.Join(fx.home, "alpha"), "README.md", "source only")
	writePluginFile(t, filepath.Join(fx.home, "beta"), "index.html", "new")
	r := Request{Action: "update", All: true}
	p := fx.preview(r)
	if p.Blocked || len(p.Changes) != 2 || p.Changes[0].Action != "skip" || !p.Changes[0].Failed {
		t.Fatalf("batch preview: %+v", p)
	}
	result := applyFailure(t, fx.service, r)
	if len(result.Results) != 2 || result.Results[0].Status != "failed" || result.Results[1].Status != "installed" {
		t.Fatalf("batch result: %+v", result)
	}
	for path, want := range map[string]string{filepath.Join(selected, "index.html"): "old", filepath.Join(healthy, "index.html"): "new"} {
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Fatalf("%s: %q %v", path, got, err)
		}
	}
}

func TestT3ReleaseTreeURL(t *testing.T) {
	fx := newHostFixture(t, false)
	_, commit, repo := repairGitSourceRepo(t, "fixture")
	if _, err := runCommand(t.Context(), repo, nil, "git", "tag", "v0.11.0"); err != nil {
		t.Fatal(err)
	}
	writePluginFile(t, fx.home, "gitconfig", "[url \"file://"+repo+"\"]\n  insteadOf = "+roamSource+".git\n")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(fx.home, "gitconfig"))
	s := fx.service
	s.readT3 = func(context.Context) T3Desktop { return T3Desktop{OS: "darwin", Arch: "arm64", Version: "0.1.17"} }
	const source = roamSource + "/tree/v0.11.0"
	d, err := s.DiscoverT3(t.Context(), source, "")
	if err != nil || d.Commit != commit || len(d.Candidates) != 1 || d.Candidates[0].Name != "roam-chat-context" || d.Frontend.Compatibility != "unknown" {
		t.Fatalf("moved release tag: %+v %v", d, err)
	}
}

func TestT3Compatibility(t *testing.T) {
	s := Service{}
	for _, tc := range []struct{ source, commit, platform, arch, version, want string }{
		{roamSource, roamCommit, "darwin", "arm64", "0.1.16", "version-matched"},
		{roamSource + ".git", roamCommit, "darwin", "arm64", "0.1.17", "incompatible"},
		{roamSource, roamCommit, "darwin", "arm64", "0.1.16-nightly", "incompatible"},
		{roamSource, roamCommit, "darwin", "arm64", "", "unknown"},
		{roamSource + "/tree/v0.11.0", roamCommit, "darwin", "arm64", "0.1.17", "incompatible"},
		{roamSource + "/tree/v0.11.0/dist", roamCommit, "darwin", "arm64", "0.1.17", "unknown"},
		{roamSource + "-fork/tree/v0.11.0", roamCommit, "darwin", "arm64", "0.1.17", "unknown"},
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
	if len(p.Changes) != 1 || p.Changes[0].Frontend == nil || p.Changes[0].Frontend.Compatibility != "unknown" || p.Changes[0].Action != "native-check" {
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

func TestT3RemovalPreservesSelectedFrontend(t *testing.T) {
	for _, action := range []string{"remove", "sync"} {
		t.Run(action, func(t *testing.T) {
			fx := newHostFixture(t, false)
			t.Setenv("T3CODE_HOME", fx.home)
			source := filepath.Join(fx.home, "frontend")
			writePluginFile(t, source, "index.html", "working")
			add := Request{Action: "add", Source: source, Targets: []string{"t3"}}
			selected := fx.preview(add).Changes[0].Frontend.Snapshot
			fx.apply(add)
			if action == "sync" {
				fx.apply(Request{Action: "disable", Name: "frontend", Targets: add.Targets, MachineLocal: true})
			}
			settings := `{"customFrontend":{"directory":` + strconv.Quote(selected) + `}}`
			writePluginFile(t, fx.home, "userdata/desktop-settings.json", settings)
			r := Request{Action: action, Name: "frontend", Targets: add.Targets}
			p := fx.preview(r)
			if len(p.Changes) != 1 || !strings.Contains(p.Changes[0].Message, "Restore Bundled Frontend") || (p.Changes[0].Action != "blocked" && !p.Changes[0].Failed) {
				t.Fatalf("preview: %+v", p)
			}
			c := p.Changes[0]
			c.Action = "remove"
			if err := fx.service.applyAdditional(t.Context(), c, c.Binding); err == nil {
				t.Fatal("deletion accepted selected frontend")
			}
			if data, err := os.ReadFile(filepath.Join(selected, "index.html")); err != nil || string(data) != "working" {
				t.Fatalf("selected frontend changed: %q %v", data, err)
			}
			writePluginFile(t, fx.home, "userdata/desktop-settings.json", `{}`)
			fx.apply(r)
		})
	}
}

func TestT3SyncReplacementPreservesSelectedFrontend(t *testing.T) {
	a, b := newHostFixture(t, false), newHostFixture(t, false)
	t.Setenv("T3CODE_HOME", b.home)
	old := filepath.Join(b.home, "old", "frontend")
	newSource := filepath.Join(a.home, "new", "frontend")
	writePluginFile(t, old, "index.html", "old")
	writePluginFile(t, newSource, "index.html", "new")
	add := Request{Action: "add", Source: old, Targets: []string{"t3"}}
	selected := b.preview(add).Changes[0].Frontend.Snapshot
	b.apply(add)
	a.apply(Request{Action: "add", Source: newSource, Targets: add.Targets})
	b.receive(a)
	writePluginFile(t, b.home, "userdata/desktop-settings.json", `{"customFrontend":{"directory":`+strconv.Quote(selected)+`}}`)
	r := Request{Action: "sync", Name: "frontend", Targets: add.Targets}
	p := b.preview(r)
	if len(p.Changes) == 0 || !strings.Contains(p.Changes[0].Message, "Restore Bundled Frontend") || (p.Changes[0].Action != "blocked" && !p.Changes[0].Failed) {
		t.Fatalf("replacement preview: %+v", p)
	}
	if data, err := os.ReadFile(filepath.Join(selected, "index.html")); err != nil || string(data) != "old" {
		t.Fatalf("old frontend changed: %q %v", data, err)
	}
	writePluginFile(t, b.home, "userdata/desktop-settings.json", `{}`)
	b.apply(r)
}

func TestT3UnchangedSourceRechecksDesktop(t *testing.T) {
	fx := newHostFixture(t, false)
	s := fx.service
	name := "roam-chat-context"
	version := "0.1.17"
	s.readT3 = func(context.Context) T3Desktop {
		return T3Desktop{OS: "darwin", Arch: "arm64", Version: version, Saved: "bundled"}
	}
	ref := "v0.11.0"
	b := Binding{ID: name, Plugin: name, Source: roamSource, SourceRef: ref, Digest: "fixture", Commit: roamCommit}
	writePluginFile(t, fx.home, "config.yaml", "plugins:\n  version: 2\n  packages:\n    "+name+":\n      bindings:\n        t3:\n          source: "+roamSource+"\n          source_ref: "+ref+"\n          plugin: "+name+"\n")
	s.reads = &reads{}
	d := &Discovery{Source: b.Source, SourceRef: ref, Commit: b.Commit, Digest: b.Digest, Candidates: []Candidate{{Name: name, Targets: []string{"t3"}}}}
	_, _ = s.reads.sources.get("t3\x00"+b.Source+"\x00"+ref+"\x00", func() (*Discovery, error) { return d, nil })
	check := Request{Action: "check", Name: name}
	// Only the shared recipe is present on a second machine before its first sync.
	p := fx.preview(check)
	if len(p.Changes) != 1 || !p.Blocked || p.Changes[0].Frontend == nil || p.Changes[0].Frontend.Compatibility != "incompatible" {
		t.Fatalf("before sync: %+v", p)
	}
	if _, err := os.Stat(s.statePath()); !os.IsNotExist(err) {
		t.Fatal("check wrote local state")
	}
	seedLocalBinding(t, s, name, "t3", b)
	version = "0.1.16"
	p = fx.preview(check)
	if c := p.Changes[0]; c.Action != "noop" || c.Frontend.Compatibility != "version-matched" {
		t.Fatalf("%+v", c)
	}
	version = "0.1.17"
	p = fx.preview(check)
	if c := p.Changes[0]; c.Action != "noop" || c.Frontend.Compatibility != "incompatible" {
		t.Fatalf("%+v", c)
	}
	// A moved tag points to a real second revision. Its commit and digest
	// travel together both as the candidate and as the installed receipt.
	_, _, repo := repairGitSourceRepo(t, name)
	if _, err := runCommand(t.Context(), repo, nil, "git", "tag", ref); err != nil {
		t.Fatal(err)
	}
	writePluginFile(t, fx.home, "gitconfig", "[url \"file://"+repo+"\"]\n  insteadOf = "+roamSource+"\n")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(fx.home, "gitconfig"))
	release := s.reads
	s.reads = nil
	p = fx.preview(check)
	moved := p.Changes[0]
	if moved.Action != "update-available" || moved.Frontend.Compatibility != "unknown" {
		t.Fatalf("%+v", moved)
	}
	seedLocalBinding(t, s, name, "t3", moved.Binding)
	// When the tag returns to the reviewed release, this desktop cannot update.
	s.reads = release
	update := Request{Action: "update", Name: name, Targets: []string{"t3"}}
	p = fx.preview(update)
	if !p.Blocked || p.Changes[0].Frontend == nil || p.Changes[0].Frontend.Compatibility != "incompatible" {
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

func TestT3EditedSnapshotDoesNotBlockAnotherFrontend(t *testing.T) {
	fx := newHostFixture(t, false)
	targets := []string{"t3"}
	install := func(name string) string {
		t.Helper()
		source := filepath.Join(fx.home, name)
		writePluginFile(t, source, "index.html", "original")
		add := Request{Action: "add", Source: source, Targets: targets}
		path := fx.preview(add).Changes[0].Frontend.Snapshot
		fx.apply(add)
		return path
	}
	alpha, beta := install("alpha"), install("beta")
	writePluginFile(t, alpha, "index.html", "local edit")
	for _, name := range []string{"alpha", "beta"} {
		writePluginFile(t, fx.home, name+"/index.html", "upstream")
	}
	r := Request{Action: "check", Name: "beta", Targets: targets}
	if p := fx.preview(r); p.Blocked || len(p.Changes) != 1 || p.Changes[0].Action != "update-available" {
		t.Fatalf("beta check: %+v", p)
	}
	r.Action = "update"
	fx.apply(r)
	if got, err := os.ReadFile(filepath.Join(beta, "index.html")); err != nil || string(got) != "upstream" {
		t.Fatalf("beta update: %s %v", got, err)
	}
	r.Action = "remove"
	fx.apply(r)
	if _, err := os.Stat(beta); !os.IsNotExist(err) {
		t.Fatalf("beta removal: %v", err)
	}
	for _, action := range []string{"update", "remove"} {
		r.Name, r.Action = "alpha", action
		p := fx.preview(r)
		if !p.Blocked || !strings.Contains(p.Changes[0].Message, "edited") {
			t.Fatalf("alpha %s: %+v", action, p)
		}
		if _, err := fx.service.Apply(t.Context(), r, p.Revision); err == nil {
			t.Fatalf("alpha %s succeeded", action)
		}
	}
	if got, err := os.ReadFile(filepath.Join(alpha, "index.html")); err != nil || string(got) != "local edit" {
		t.Fatalf("alpha changed: %s %v", got, err)
	}
}

func TestT3InterruptedReplacementKeepsBackupOutOfInventory(t *testing.T) {
	fx := newHostFixture(t, false)
	targets := []string{"t3"}
	var alpha string
	for _, name := range []string{"alpha", "beta"} {
		source := filepath.Join(fx.home, name)
		writePluginFile(t, source, "index.html", name)
		add := Request{Action: "add", Source: source, Targets: targets}
		if name == "alpha" {
			alpha = filepath.Dir(fx.preview(add).Changes[0].Frontend.Snapshot)
		}
		fx.apply(add)
	}
	// Simulate interruption between moving the previous build and publishing the new one.
	backup := alpha + ".previous"
	if err := os.Rename(alpha, backup); err != nil {
		t.Fatal(err)
	}
	check := Request{Action: "check", Name: "beta", Targets: targets}
	if p := fx.preview(check); p.Blocked || len(p.Changes) != 1 || p.Changes[0].Action != "noop" {
		t.Fatalf("beta check: %+v", p)
	}
	installed, _, err := fx.service.t3Inventory()
	if err != nil || len(installed) != 1 || installed[0].ID != "beta" {
		t.Fatalf("inventory: %+v %v", installed, err)
	}
	sync := Request{Action: "sync", Name: "alpha", Targets: targets}
	p := fx.preview(sync)
	if _, err := fx.service.Apply(t.Context(), sync, p.Revision); err == nil || !strings.Contains(err.Error(), "unfinished snapshot replacement") {
		t.Fatalf("replacement guard: %v", err)
	}
	if raw, err := os.ReadFile(filepath.Join(backup, "content", "index.html")); err != nil || string(raw) != "alpha" {
		t.Fatalf("previous build: %q %v", raw, err)
	}
	if err := os.Rename(backup, alpha); err != nil {
		t.Fatal(err)
	}
	writePluginFile(t, alpha, ".skillshare-owner", "other-source\nalpha")
	if _, _, err := fx.service.t3Inventory(); err == nil || !strings.Contains(err.Error(), "invalid T3 ownership") {
		t.Fatalf("bad canonical ownership record: %v", err)
	}
}

func TestT3UpdatePreservesSelectedBuild(t *testing.T) {
	for _, dir := range []string{".", "dist", "web/build"} {
		t.Run(dir, func(t *testing.T) {
			fx := newHostFixture(t, false)
			t.Setenv("T3CODE_HOME", fx.home)
			source := filepath.Join(fx.home, "frontend")
			writePluginFile(t, source, "README.md", "source")
			index := filepath.Join(dir, "index.html")
			writePluginFile(t, source, index, "working")
			add := Request{Action: "add", Source: source, Targets: []string{"t3"}}
			snapshot := fx.preview(add).Changes[0].Frontend.Snapshot
			fx.apply(add)
			selected := filepath.Join(snapshot, dir)
			settings := `{"customFrontend":{"directory":` + strconv.Quote(selected) + `}}`
			writePluginFile(t, fx.home, "userdata/desktop-settings.json", settings)
			if err := os.Remove(filepath.Join(source, index)); err != nil {
				t.Fatal(err)
			}
			update := Request{Action: "update", Name: "frontend", Targets: add.Targets}
			p := fx.preview(update)
			if _, err := fx.service.Apply(t.Context(), update, p.Revision); err == nil {
				t.Fatal("replaced selected build with source only")
			}
			if !p.Blocked || !strings.Contains(p.Changes[0].Message, "Restore Bundled Frontend") {
				t.Fatalf("preview: %+v", p)
			}
			// A selection can also change after the preview, while the update stages.
			if _, err := fx.service.materialize(t.Context(), p.Changes[0].Binding, "t3"); err == nil || !strings.Contains(err.Error(), "Restore Bundled Frontend") {
				t.Fatalf("publication guard: %v", err)
			}
			writePluginFile(t, source, "other/index.html", "other build")
			if !fx.preview(update).Blocked {
				t.Fatal("another directory cannot replace the selected build")
			}
			if err := os.Remove(filepath.Join(source, "other/index.html")); err != nil {
				t.Fatal(err)
			}
			for path, want := range map[string]string{
				filepath.Join(selected, "index.html"):                    "working",
				filepath.Join(fx.home, "userdata/desktop-settings.json"): settings,
			} {
				if data, err := os.ReadFile(path); err != nil || string(data) != want {
					t.Fatalf("changed %s: %q %v", path, data, err)
				}
			}
			writePluginFile(t, source, index, "new build")
			fx.apply(update)
			if data, err := os.ReadFile(filepath.Join(selected, "index.html")); err != nil || string(data) != "new build" {
				t.Fatalf("update: %q %v", data, err)
			}
			writePluginFile(t, fx.home, "userdata/desktop-settings.json", "{}")
			if err := os.Remove(filepath.Join(source, index)); err != nil {
				t.Fatal(err)
			}
			fx.apply(update)
			if _, err := os.Stat(filepath.Join(selected, "index.html")); !os.IsNotExist(err) {
				t.Fatal("source-only update failed after restoring bundled frontend")
			}
		})
	}
}

func TestT3InterruptedRemovalIsolatesOtherFrontend(t *testing.T) {
	fx := newHostFixture(t, false)
	var alpha string
	for _, name := range []string{"alpha", "beta"} {
		source := filepath.Join(fx.home, name)
		writePluginFile(t, source, "index.html", name)
		add := Request{Action: "add", Source: source, Targets: []string{"t3"}}
		if name == "alpha" {
			alpha = fx.preview(add).Changes[0].Frontend.Snapshot
		}
		fx.apply(add)
	}
	if err := os.RemoveAll(alpha); err != nil {
		t.Fatal(err)
	}
	p := fx.preview(Request{Action: "check", Name: "beta", Targets: []string{"t3"}})
	if p.Blocked || len(p.Changes) != 1 || p.Changes[0].Action != "noop" {
		t.Fatalf("unrelated check: %+v", p)
	}
	p = fx.preview(Request{Action: "check", Name: "alpha", Targets: []string{"t3"}})
	if !p.Blocked && (len(p.Changes) == 0 || !p.Changes[0].Failed) {
		t.Fatalf("incomplete selected snapshot accepted: %+v", p)
	}
	removeAlpha := Request{Action: "remove", Name: "alpha", Targets: []string{"t3"}}
	if p = fx.preview(removeAlpha); !p.Blocked && (len(p.Changes) == 0 || !p.Changes[0].Failed) {
		t.Fatalf("incomplete removal accepted: %+v", p)
	}
	writePluginFile(t, filepath.Join(fx.home, "beta"), "index.html", "updated")
	fx.apply(Request{Action: "update", Name: "beta", Targets: []string{"t3"}})
	fx.apply(Request{Action: "remove", Name: "beta", Targets: []string{"t3"}})
	if _, err := os.Stat(filepath.Join(filepath.Dir(alpha), ".skillshare-owner")); err != nil {
		t.Fatalf("damaged ownership removed: %v", err)
	}
}

func TestT3SymlinkedSettingsProtectSelectedBuild(t *testing.T) {
	fx := newHostFixture(t, false)
	t.Setenv("T3CODE_HOME", fx.home)
	source := filepath.Join(fx.home, "frontend")
	writePluginFile(t, source, "index.html", "working")
	add := Request{Action: "add", Source: source, Targets: []string{"t3"}}
	selected := fx.preview(add).Changes[0].Frontend.Snapshot
	fx.apply(add)
	writePluginFile(t, fx.home, "settings.json", `{"customFrontend":{"directory":`+strconv.Quote(selected)+`}}`)
	if err := os.MkdirAll(filepath.Join(fx.home, "userdata"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(fx.home, "settings.json"), filepath.Join(fx.home, "userdata", "desktop-settings.json")); err != nil {
		t.Fatal(err)
	}
	p := fx.preview(Request{Action: "remove", Name: "frontend", Targets: []string{"t3"}})
	if !p.Blocked && (len(p.Changes) == 0 || !p.Changes[0].Failed) {
		t.Fatalf("selected removal accepted: %+v", p)
	}
	if err := os.Remove(filepath.Join(source, "index.html")); err != nil {
		t.Fatal(err)
	}
	writePluginFile(t, source, "README.md", "source only")
	p = fx.preview(Request{Action: "update", Name: "frontend", Targets: []string{"t3"}})
	if !p.Blocked && (len(p.Changes) == 0 || !p.Changes[0].Failed) {
		t.Fatalf("selected update accepted: %+v", p)
	}
	if data, err := os.ReadFile(filepath.Join(selected, "index.html")); err != nil || string(data) != "working" {
		t.Fatalf("selected build changed: %q %v", data, err)
	}
}
