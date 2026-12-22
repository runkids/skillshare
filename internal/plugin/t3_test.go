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

func TestT3Lifecycle(t *testing.T) {
	a, b := newHostFixture(t, false), newHostFixture(t, false)
	source, next, repo := repairGitSourceRepo(t, "frontend")
	r := Request{Action: "add", Targets: []string{"t3"}, Source: source, SourceRef: "main"}
	result, err := a.service.Apply(t.Context(), r, a.preview(r).Revision)
	if err != nil || len(result.Results) != 1 || result.Results[0].Status != "saved" {
		t.Fatalf("add: %+v %v", result, err)
	}
	b.receive(a)
	p := b.preview(Request{Action: "check", Name: "frontend"})
	if len(p.Changes) != 1 || p.Changes[0].MessageKey != "plugins.note.installRequired" || p.Changes[0].Action != "native-check" {
		t.Fatalf("%+v", p)
	}
	b.apply(Request{Action: "sync"})
	if again := b.preview(Request{Action: "sync"}); len(again.Changes) != 1 || again.Changes[0].Action != "noop" {
		t.Fatalf("repeat sync: %+v", again.Changes)
	}
	if files, err := b.service.Files("frontend"); err != nil || len(files) != 0 {
		t.Fatalf("tracked files: %v %v", files, err)
	}
	check := Request{Action: "check", Name: "frontend"}
	p = b.preview(check)
	if len(p.Changes) != 1 || p.Changes[0].Action != "noop" || p.Changes[0].Frontend == nil {
		t.Fatalf("%+v", p)
	}
	if _, err := runCommand(t.Context(), repo, nil, "git", "branch", "-f", "main", "next"); err != nil {
		t.Fatal(err)
	}
	if c := b.preview(check).Changes[0]; c.Action != "update-available" || c.Binding.Commit != next {
		t.Fatalf("moved branch: %+v", c)
	}
	update := Request{Action: "update", Name: "frontend", Targets: r.Targets}
	u := b.preview(update)
	if u.Blocked || u.Changes[0].Binding.Commit != next {
		t.Fatalf("%+v", u)
	}
	b.apply(update)
	if got := readState(t, b.service).state.Bindings["frontend"]["t3"].Applied; got == nil || got.Binding.Commit != next || got.Binding.Digest == "" {
		t.Fatalf("updated receipt: %+v", got)
	}
	a.receive(b)
	p = a.preview(check)
	if p.Changes[0].Action != "update-available" || p.Changes[0].Binding.Commit != next {
		t.Fatalf("%+v", p)
	}
	a.apply(Request{Action: "sync"})
	a.apply(Request{Action: "remove", Name: "frontend"})
}

func TestT3ManagedDiscoveryAfterDisable(t *testing.T) {
	a, fx := newHostFixture(t, false), newHostFixture(t, false)
	source, _, _ := repairGitSourceRepo(t, "frontend")
	a.apply(Request{Action: "add", Source: source, SourceRef: "main", Targets: []string{"t3"}})
	fx.receive(a)
	fx.activate()
	check := func() {
		t.Helper()
		d, err := fx.service.DiscoverManaged(t.Context(), "frontend", source, "main", "")
		if err != nil || d.Frontend == nil || len(d.Candidates) != 1 || d.Candidates[0].Name != "frontend" || d.Candidates[0].Targets[0] != "t3" {
			t.Fatalf("managed discovery: %+v %v", d, err)
		}
	}
	check()
	fx.apply(Request{Action: "disable", Name: "frontend", Targets: []string{"t3"}})
	fx.apply(Request{Action: "sync"})
	check()

	local := filepath.Join(fx.home, "local")
	writePluginFile(t, local, "README.md", "local")
	fx.apply(Request{Action: "add", Source: local, Targets: []string{"t3"}})
	unrelated := filepath.Join(fx.home, "unrelated")
	writePluginFile(t, unrelated, "README.md", "unrelated")
	if _, err := fx.service.DiscoverManaged(t.Context(), "local", unrelated, "", ""); err == nil {
		t.Fatal("used a managed binding to designate an unrelated source")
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
	if err != nil || d.Commit != commit || len(d.Candidates) != 1 || d.Candidates[0].Name != "roam-chat-context" {
		t.Fatalf("moved release tag: %+v %v", d, err)
	}
	if _, err := s.DiscoverT3(t.Context(), roamSource+"/blob/main/mods/example/main.js", ""); err == nil || !strings.Contains(err.Error(), "T3 requires a directory or Git source") {
		t.Fatalf("GitHub file link: %v", err)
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
		if f.Compatibility != tc.want || f.Setup != strings.TrimSuffix(strings.Split(tc.source, "/tree/")[0], ".git")+"/tree/"+tc.commit+"#readme" {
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

func TestT3UnchangedSourceRechecksDesktop(t *testing.T) {
	fx := newHostFixture(t, false)
	s := fx.service
	name := "roam-chat-context"
	version := "0.1.16"
	s.readT3 = func(context.Context) T3Desktop {
		return T3Desktop{OS: "darwin", Arch: "arm64", Version: version, Saved: "bundled"}
	}
	ref := "v0.11.0"
	b := Binding{ID: name + "@skillshare-fixture", Plugin: name, Source: roamSource, SourceRef: ref, Digest: "fixture", Commit: roamCommit}
	s.reads = &reads{}
	d := &Discovery{Source: b.Source, SourceRef: ref, Commit: b.Commit, Digest: b.Digest, Candidates: []Candidate{{Name: name, Targets: []string{"t3"}}}}
	_, _ = s.reads.sources.get("t3\x00"+b.Source+"\x00"+ref+"\x00", func() (*Discovery, error) { return d, nil })
	r := Request{Action: "add", Source: b.Source, SourceRef: ref, Targets: []string{"t3"}}
	p := fx.preview(r)
	if p.Blocked || p.Changes[0].Frontend.Compatibility != "version-matched" {
		t.Fatalf("%+v", p)
	}
	version = "0.1.17"
	if _, err := s.Apply(t.Context(), r, p.Revision); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("stale approval: %v", err)
	}
	p = fx.preview(r)
	if p.Blocked || p.Changes[0].Failed || p.Changes[0].Action != "install" || p.Changes[0].Frontend.Compatibility != "incompatible" {
		t.Fatalf("%+v", p)
	}
	fx.apply(r)
	if got := readState(t, s).state.Bindings[name]["t3"].Applied; got == nil || got.Binding.Commit != roamCommit {
		t.Fatalf("add: %+v", got)
	}
	other := filepath.Join(fx.home, "other")
	writePluginFile(t, other, "README.md", "other")
	fx.apply(Request{Action: "add", Source: other, Targets: r.Targets})
	otherHost := newHostFixture(t, false)
	otherHost.receive(fx)
	otherHost.service.readT3, otherHost.service.reads = s.readT3, s.reads
	fx, s = otherHost, otherHost.service
	check := Request{Action: "check", Name: name}
	// Only the shared recipe is present on a second machine before its first sync.
	p = fx.preview(check)
	if len(p.Changes) != 1 || p.Blocked || p.Changes[0].Failed || p.Changes[0].Action != "native-check" || p.Changes[0].Frontend != nil || p.Changes[0].MessageKey != "plugins.note.installRequired" {
		t.Fatalf("before sync: %+v", p)
	}
	if _, err := os.Stat(s.statePath()); !os.IsNotExist(err) {
		t.Fatal("check wrote local state")
	}
	fx.apply(Request{Action: "sync"})
	state := readState(t, s).state.Bindings
	if state[name]["t3"].Applied == nil || state[name]["t3"].Applied.Binding.Commit != roamCommit || state["other"]["t3"].Applied == nil {
		t.Fatalf("mixed sync: %+v", state)
	}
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
	// When the tag returns to the reviewed release, tracking advances despite the mismatch.
	s.reads = release
	update := Request{Action: "update", Name: name, Targets: []string{"t3"}}
	p = fx.preview(update)
	if p.Blocked || p.Changes[0].Failed || p.Changes[0].Action != "update" || p.Changes[0].Frontend == nil || p.Changes[0].Frontend.Compatibility != "incompatible" {
		t.Fatalf("incompatible update: %+v", p)
	}
	fx.apply(update)
	if got := readState(t, s).state.Bindings[name]["t3"].Applied; got == nil || got.Binding.Commit != roamCommit {
		t.Fatalf("update: %+v", got)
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
	if _, err := Discover(t.Context(), r.Source); err == nil {
		t.Fatal("unexpected automatic discovery")
	}
	r.Name = "duplicate"
	if !fx.preview(r).Blocked {
		t.Fatal("duplicate source accepted")
	}
}

func TestT3LocalCheck(t *testing.T) {
	a, b := newHostFixture(t, false), newHostFixture(t, false)
	local := filepath.Join(a.home, "frontend.git")
	writePluginFile(t, local, "README.md", "local")
	a.apply(Request{Action: "add", Source: local, Targets: []string{"t3"}})
	b.receive(a)
	b.apply(Request{Action: "sync"})
	writePluginFile(t, local, "dist/index.html", "built")
	if c := b.preview(Request{Action: "check"}).Changes[0]; c.Action != "noop" || c.Binding.Digest == "" || c.Binding.Commit != "" {
		t.Errorf("local build: %+v", c)
	}
	// A sparse build artifact exceeds the copy limit without allocating its contents.
	if err := os.Truncate(filepath.Join(local, "dist/index.html"), 101<<20); err != nil {
		t.Fatal(err)
	}
	d, err := b.service.DiscoverT3(t.Context(), local, "")
	if err != nil {
		t.Fatal(err)
	}
	if d.Frontend == nil || d.Frontend.Setup != local {
		t.Errorf("expected setup path %q, got %+v", local, d.Frontend)
	}
	gone := filepath.Join(a.home, "missing")
	writePluginFile(t, gone, "README.md", "local")
	a.apply(Request{Action: "add", Source: gone, Targets: []string{"t3"}})
	b.receive(a)
	if err := os.Rename(gone, gone+"-moved"); err != nil {
		t.Fatal(err)
	}
	if p := b.preview(Request{Action: "check"}); len(p.Changes) != 2 {
		t.Fatalf("check all: %+v", p)
	}
}
