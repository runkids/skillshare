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
	if again := b.preview(Request{Action: "sync"}); len(again.Changes) != 1 || again.Changes[0].Action != "noop" {
		t.Fatalf("repeat sync: %+v", again.Changes)
	}
	if files, err := b.service.Files("frontend"); err != nil || len(files) != 0 {
		t.Fatalf("tracked files: %v %v", files, err)
	}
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

func TestT3ManagedDiscoveryAfterDisable(t *testing.T) {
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
	if p.Blocked || !p.Changes[0].Failed || p.Changes[0].Action != "skip" || p.Changes[0].Frontend.Compatibility != "incompatible" {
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

func TestT3UnchangedSourceRechecksDesktop(t *testing.T) {
	fx := newHostFixture(t, false)
	s := fx.service
	name := "roam-chat-context"
	version := "0.1.17"
	s.readT3 = func(context.Context) T3Desktop {
		return T3Desktop{OS: "darwin", Arch: "arm64", Version: version, Saved: "bundled"}
	}
	ref := "v0.11.0"
	b := Binding{ID: name + "@skillshare-fixture", Plugin: name, Source: roamSource, SourceRef: ref, Digest: "fixture", Commit: roamCommit}
	writePluginFile(t, fx.home, "config.yaml", "plugins:\n  version: 2\n  packages:\n    "+name+":\n      bindings:\n        t3:\n          source: "+roamSource+"\n          source_ref: "+ref+"\n          plugin: "+name+"\n")
	s.reads = &reads{}
	d := &Discovery{Source: b.Source, SourceRef: ref, Commit: b.Commit, Digest: b.Digest, Candidates: []Candidate{{Name: name, Targets: []string{"t3"}}}}
	_, _ = s.reads.sources.get("t3\x00"+b.Source+"\x00"+ref+"\x00", func() (*Discovery, error) { return d, nil })
	check := Request{Action: "check", Name: name}
	// Only the shared recipe is present on a second machine before its first sync.
	p := fx.preview(check)
	if len(p.Changes) != 1 || p.Blocked || !p.Changes[0].Failed || p.Changes[0].Action != "skip" || p.Changes[0].Frontend == nil || p.Changes[0].Frontend.Compatibility != "incompatible" {
		t.Fatalf("before sync: %+v", p)
	}
	if _, err := os.Stat(s.statePath()); !os.IsNotExist(err) {
		t.Fatal("check wrote local state")
	}
	other := filepath.Join(fx.home, "other")
	writePluginFile(t, other, "README.md", "other")
	cfg, err := os.ReadFile(s.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	writePluginFile(t, fx.home, "config.yaml", string(cfg)+"    other:\n      bindings:\n        t3:\n          source: "+other+"\n          plugin: other\n")
	applyFailure(t, s, Request{Action: "sync"})
	state := readState(t, s).state.Bindings
	if state[name]["t3"].Applied != nil || state["other"]["t3"].Applied == nil {
		t.Fatalf("mixed sync: %+v", state)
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
	if p.Blocked || !p.Changes[0].Failed || p.Changes[0].Action != "skip" || p.Changes[0].Frontend == nil || p.Changes[0].Frontend.Compatibility != "incompatible" {
		t.Fatalf("incompatible update: %+v", p)
	}
	before, _ := os.ReadFile(s.statePath())
	if _, err := s.Apply(t.Context(), update, p.Revision); err == nil {
		t.Fatal("applied incompatible update")
	}
	after, _ := os.ReadFile(s.statePath())
	if string(before) != string(after) {
		t.Fatal("failed update changed state")
	}
}

func TestT3Forks(t *testing.T) {
	fx := newHostFixture(t, false)
	r := Request{Action: "add", Targets: []string{"t3"}}
	for _, name := range []string{"first", "second"} {
		r.Name, r.Source = name, filepath.Join(t.TempDir(), "frontend")
		writePluginFile(t, r.Source, "README.md", name)
		fx.apply(r)
	}
	r.Name = "duplicate"
	if !fx.preview(r).Blocked {
		t.Fatal("duplicate source accepted")
	}
}
