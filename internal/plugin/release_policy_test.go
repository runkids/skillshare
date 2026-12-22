package plugin

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestReleasePolicyRecipe(t *testing.T) {
	bare := ""
	d := declaration{Source: "owner/repo", Plugin: "demo", Track: "release", TagPrefix: &bare}
	b := d.runtime()
	b.ReleaseTag = "1.2.3"
	b.Commit = "abc"
	raw, err := yaml.Marshal(declareBinding(b))
	if err != nil || !strings.Contains(string(raw), "tag_prefix: \"\"") || strings.Contains(string(raw), "1.2.3") || strings.Contains(string(raw), "abc") {
		t.Fatalf("shared recipe %s: %v", raw, err)
	}
	if declareBinding(b).fingerprint() != d.fingerprint() {
		t.Fatal("policy lost")
	}
	def := d
	def.TagPrefix = nil
	if def.fingerprint() == d.fingerprint() {
		t.Fatal("bare version treated as v prefix")
	}
	seen := Seen{Source: b.Source, Plugin: b.Plugin, Commit: b.Commit, Track: b.Track, TagPrefix: &bare, ReleaseTag: b.ReleaseTag, Digest: "tree"}
	b.Digest = seen.Digest
	if seen.movedTo(b) {
		t.Fatal("unchanged policy rejected")
	}
	b.TagPrefix = nil
	if !seen.movedTo(b) {
		t.Fatal("changed policy accepted")
	}
	b.TagPrefix = &bare
	b.ReleaseTag = "1.2.4"
	if !seen.movedTo(b) {
		t.Fatal("changed tag accepted")
	}
}

func TestReleasePolicyInvalidRequests(t *testing.T) {
	s := &Service{}
	bare := ""
	for _, r := range []Request{
		{Action: "add", Source: "owner/repo", TagPrefix: &bare},
		{Action: "add", Source: "owner/repo", Track: "release", SourceRef: "main"},
		{Action: "add", Source: "npm:demo", Track: "release", Targets: []string{"pi"}},
		{Action: "add", Source: t.TempDir(), Track: "release"},
		{Action: "update", All: true, Track: "release"},
		{Action: "update", Name: "demo", Track: "nightly"},
		{Action: "sync", Track: "release"},
	} {
		if err := s.validate(r); err == nil {
			t.Errorf("accepted %+v", r)
		}
	}
}

func TestReleasePolicyRefusesMovedAndLower(t *testing.T) {
	b := Binding{Source: "owner/repo", Track: "release", ReleaseTag: "v1.2.0", Commit: "old"}
	for _, tag := range []string{"v1.2.0", "v1.1.0"} {
		if err := checkReleaseProgress(b, Discovery{Track: "release", ReleaseTag: tag, Commit: "new"}); err == nil {
			t.Errorf("accepted %s", tag)
		}
	}
}

func TestReleasePolicyNoFallback(t *testing.T) {
	prev := lookupPluginRelease
	defer func() { lookupPluginRelease = prev }()
	lookupPluginRelease = func(_ context.Context, source, prefix string) (string, string, error) {
		if prefix != "v" {
			t.Errorf("prefix=%q", prefix)
		}
		return "v1.0.0", "", nil
	}
	if _, err := (&Service{}).DiscoverRequest(context.Background(), Request{Source: "owner/repo", Track: "release"}); err == nil || !strings.Contains(err.Error(), "commit") {
		t.Fatalf("missing commit: %v", err)
	}
}

func TestReleasePolicyReceiptAndCache(t *testing.T) {
	_, head, root := repairGitSourceRepo(t, "policy")
	source := "https://github.com/org/policy.git"
	cfg := os.Getenv("GIT_CONFIG_GLOBAL")
	writePluginFile(t, filepath.Dir(cfg), filepath.Base(cfg), "[url \"file://"+root+"\"]\n  insteadOf = "+source+"\n")
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	var commands []string
	s := fakePiNpm(t, &commands)
	prev := lookupPluginRelease
	t.Cleanup(func() { lookupPluginRelease = prev })
	tag := "1.2.0"
	lookupPluginRelease = func(_ context.Context, src, prefix string) (string, string, error) {
		if src != source || prefix != "" {
			t.Fatalf("unexpected policy %q %q", src, prefix)
		}
		return tag, head, nil
	}
	bare := ""
	add := Request{Action: "add", Source: source, Track: "release", TagPrefix: &bare, Targets: []string{"pi"}}
	applyPluginRequest(t, s, add)
	raw, err := os.ReadFile(s.statePath())
	if err != nil || !strings.Contains(string(raw), `"release_tag": "1.2.0"`) {
		t.Fatalf("missing local tag: %v", err)
	}
	b := readState(t, s).packages["demo"].Bindings["pi"]
	if b.ReleaseTag != tag || b.TagPrefix == nil || *b.TagPrefix != "" {
		t.Fatalf("lost local tag: %+v", b)
	}
	same := unchanged(t, s.ConfigPath, s.statePath())
	req := Request{Action: "update", Name: "demo", Targets: add.Targets}
	tag = "1.1.0"
	if _, err := s.Preview(t.Context(), req); err == nil || !strings.Contains(err.Error(), "downgrade") {
		t.Fatalf("accepted rollback: %v", err)
	}
	tag = "1.3.0"
	p, err := s.Preview(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	tag = "1.4.0"
	_, err = s.Apply(t.Context(), req, p.Revision)
	if err == nil || !strings.Contains(err.Error(), "changed since preview") {
		t.Fatalf("stale preview: %v", err)
	}
	same()
}

func TestReleasePolicyMissingAndDisabled(t *testing.T) {
	f := newReleaseFlow(t)
	s, installed, calls := fakeClaude(t)
	add := releaseAddRequest()
	applyPluginRequest(t, s, add)
	*installed = []Installed{}
	before := *calls
	f.offline = true
	applyPluginRequest(t, s, Request{Action: "sync"})
	if *calls == before || len(*installed) == 0 || readState(t, s).packages["demo"].Bindings["claude"].Commit != f.first {
		t.Fatal("did not restore recorded release")
	}
	f.offline = false
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo"})
	before = *calls
	f.sha = f.head
	req := Request{Action: "update", Name: "demo", Targets: add.Targets, Track: add.Track, TagPrefix: add.TagPrefix}
	if _, err := s.Preview(t.Context(), req); err == nil {
		t.Fatal("disabled binding accepted moved tag")
	}
	f.tag = "demo-v1.1.0"
	p, err := s.Preview(t.Context(), req)
	if err != nil || p.Changes[0].Action != "policy" || p.Changes[0].Binding.Commit != f.head {
		t.Fatalf("disabled preview: %+v %v", p, err)
	}
	f.tag = "demo-v1.2.0"
	if _, err := s.Apply(t.Context(), req, p.Revision); err == nil {
		t.Fatal("disabled binding accepted stale revision")
	}
	if *calls != before {
		t.Fatal("disabled binding changed native installation")
	}
}

func TestReleasePolicyTargetIsolation(t *testing.T) {
	f := newReleaseFlow(t)
	s, installed, _ := fakeClaude(t)
	s.Accounts = map[string]Account{"work": {Agent: "claude", Dir: t.TempDir()}}
	req := releaseAddRequest()
	req.Targets = []string{"claude", "work"}
	applyPluginRequest(t, s, req)
	// Both commits advertise the same manifest version. Claude reports
	// that version on its post-update inventory read.
	for i := range *installed {
		(*installed)[i].Version = "1.0.0"
	}
	applyPluginRequest(t, s, Request{Action: "update", Name: "demo", Targets: []string{"work"}, SourceRef: "main"})
	pack := readState(t, s).packages["demo"]
	if b := pack.Bindings["claude"]; b.ReleaseTag != f.tag || b.Commit != f.first || b.Track != "release" {
		t.Fatalf("other target changed: %+v", b)
	}
	if b := pack.Bindings["work"]; b.SourceRef != "main" || b.Track != "" || b.ReleaseTag != "" || b.TagPrefix != nil || b.Commit != f.head {
		t.Fatalf("ref did not clear policy: %+v", b)
	}
	f.offline = true
	p, err := s.Preview(t.Context(), Request{Action: "update", All: true})
	if err != nil || len(p.Changes) != 2 || !p.Changes[0].Failed || p.Changes[1].Action != "noop" || p.Blocked {
		t.Fatalf("failed release blocked other target: %+v %v", p, err)
	}
}

func TestReleasePolicyReplacementNeedsReview(t *testing.T) {
	f := newReleaseFlow(t)
	// Both URL spellings point at the same local repository. The source
	// replacement path must leave the previous install in place too.
	cfg := os.Getenv("GIT_CONFIG_GLOBAL")
	raw, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	alias := strings.TrimSuffix(flowSource, ".git")
	writePluginFile(t, filepath.Dir(cfg), filepath.Base(cfg), string(raw)+"  insteadOf = "+alias+"\n")
	if !releaseContains(t.Context(), flowSource, f.head, f.first) {
		t.Fatal("forward switch requires unnecessary review")
	}
	a := newHostFixture(t, false)
	release := releaseAddRequest()
	release.Targets = []string{"claude", "codex"}
	a.apply(release)
	b := newHostFixture(t, false)
	req := releaseAddRequest()
	req.Source, req.Track, req.TagPrefix = alias, "", nil
	b.apply(req)
	// Codex keeps its URL, so this target takes the ordinary update path.
	req.Source, req.Targets = flowSource, []string{"codex"}
	b.apply(req)
	b.receive(a)
	same := unchanged(t, b.service.statePath(), b.service.ConfigPath)
	for _, r := range []Request{{Action: "sync"}, {Action: "update", All: true}} {
		trace := filepath.Join(t.TempDir(), "git.trace")
		t.Setenv("GIT_TRACE", trace)
		p := b.preview(r)
		if len(p.Changes) != 2 {
			t.Fatalf("scheduled cleanup before review: %+v", p)
		}
		for _, c := range p.Changes {
			if c.Action != "skip" || !c.RequiresRevision {
				t.Fatalf("unreviewed switch: %+v", c)
			}
		}
		raw, err := os.ReadFile(trace)
		if err != nil || strings.Count(string(raw), " fetch --no-tags --filter=blob:none -- ") != 1 {
			t.Fatalf("expected one history fetch per operation: %s %v", raw, err)
		}
		b.apply(r)
		same()
	}
}

func TestReleasePolicyDefaultPrefix(t *testing.T) {
	f := newReleaseFlow(t)
	f.tag = "v1.0.0"
	h, calls := releaseHost(t)
	add := releaseAddRequest()
	add.TagPrefix = nil
	h.apply(add)
	before := *calls
	original := readState(t, h.service).packages["demo"].Bindings["claude"]
	v, bare := "v", ""
	for _, prefix := range []*string{&v, nil} {
		req := Request{Action: "update", Name: "demo", Track: "release", TagPrefix: prefix}
		p := h.preview(req)
		if len(p.Changes) != 1 || p.Changes[0].Action != "noop" || p.RequiresRevision {
			t.Fatalf("equivalent policy: %+v", p)
		}
		h.apply(req)
		d := readState(t, h.service)
		decl := d.intent["demo"].Bindings["claude"]
		applied := d.state.Bindings["demo"]["claude"].Applied
		if (decl.TagPrefix == nil) != (prefix == nil) || applied.Intent != decl.fingerprint() || applied.Binding.Commit != original.Commit || applied.Binding.ReleaseTag != original.ReleaseTag || applied.Binding.Digest != original.Digest || d.packages["demo"].Bindings["claude"].RefChanged {
			t.Fatalf("inconsistent receipt: %+v %+v", decl, applied)
		}
		h.apply(Request{Action: "sync"})
	}
	if *calls != before {
		t.Fatal("equivalent release policy reinstalled the plugin")
	}
	seen := Seen{Source: original.Source, Plugin: original.Plugin, Commit: original.Commit, Digest: original.Digest, Version: original.Version, Track: "release", ReleaseTag: f.tag, TagPrefix: &v}
	if seen.movedTo(original) {
		t.Fatal("explicit default invalidated batch approval")
	}
	seen.TagPrefix = &bare
	if !seen.movedTo(original) {
		t.Fatal("bare prefix matched default")
	}
	seen.TagPrefix = &v
	for _, track := range []string{"", "invalid"} {
		seen.Track, original.Track = track, track
		if !seen.movedTo(original) {
			t.Fatalf("invalid prefix accepted for track %q", track)
		}
	}
}

func TestReleasePolicyDisabledCandidateIsolation(t *testing.T) {
	f := newReleaseFlow(t)
	f.tag = "v1.0.0"
	h, _ := releaseHost(t)
	// The current release provides Claude, but no longer provides Pi.
	writePluginFile(t, h.home, "config.yaml", `plugins:
  version: 2
  packages:
    demo:
      source: https://github.com/org/demo.git
      plugin: demo
      bindings:
        claude: {}
        pi:
          source_ref: main
          sync: false
`)
	req := Request{Action: "update", Name: "demo", Track: "release"}
	p := h.preview(req)
	if p.Blocked || len(p.Changes) != 2 || p.Changes[0].Action != "install" || !p.Changes[1].Failed || p.Changes[1].Action != "skip" {
		t.Fatalf("one incompatible binding blocked the plan: %+v", p)
	}
	applyFailure(t, h.service, req)
	d := readState(t, h.service)
	if b := d.intent["demo"].Bindings["pi"]; b.Track != "" || b.SourceRef != "main" || b.Sync == nil || *b.Sync {
		t.Fatalf("failed policy saved: %+v", b)
	}
	if b := d.packages["demo"].Bindings["claude"]; b.ReleaseTag != f.tag || b.Commit != f.first {
		t.Fatalf("healthy binding skipped: %+v", b)
	}
}

func TestReleasePolicyCandidateIsolation(t *testing.T) {
	newReleaseFlow(t)
	s := &Service{reads: &reads{}}
	add := releaseAddRequest()
	for _, action := range []string{"check", "sync"} {
		for _, name := range []string{"demo", "removed"} {
			d := declaration{Source: add.Source, Plugin: name, Track: add.Track, TagPrefix: add.TagPrefix}
			c := Change{Name: name, Target: "pi", Action: action, Binding: Binding{Source: d.Source, Plugin: name}}
			op := action
			if op == "sync" {
				op = "update"
			}
			got, err := s.checkOrUpdate(t.Context(), Request{Action: action}, c, op, d, true, true, Host{})
			if err != nil || got.Action != "skip" || !got.Failed || got.Message == "" {
				t.Fatalf("%s %s: %+v %v", action, name, got, err)
			}
		}
	}
}

func TestReleasePolicySyncIncompatibleAgent(t *testing.T) {
	f := newReleaseFlow(t)
	h, _ := releaseHost(t)
	writePluginFile(t, h.home, "config.yaml", `plugins:
  version: 2
  packages:
    demo:
      source: https://github.com/org/demo.git
      plugin: demo
      track: release
      tag_prefix: demo-v
      bindings:
        claude: {}
        pi: {}
`)
	req := Request{Action: "sync"}
	// The release supports Claude but has no Pi entry. Check both first
	// sync and preparing a replacement before removing a local plugin.
	t.Run("replacement", func(t *testing.T) {
		d := readState(t, h.service).intent["demo"].Bindings["pi"]
		old := Change{Name: "demo", Target: "pi", Action: "remove"}
		changes, err := h.service.sourceReplacementChanges(t.Context(), req, "demo", "pi", d, true, old, Host{})
		if err != nil || len(changes) != 1 || changes[0].Action != "skip" || !changes[0].Failed || changes[0].Message == "" {
			t.Fatalf("expected failure without removal, got %+v, %v", changes, err)
		}
	})
	p := h.preview(req)
	if p.Blocked || len(p.Changes) != 2 || p.Changes[0].Action != "install" || p.Changes[1].Action != "skip" || !p.Changes[1].Failed {
		t.Fatalf("expected isolated failure, blocked=%v, changes=%+v", p.Blocked, p.Changes)
	}
	applyFailure(t, h.service, req)
	assertReleaseSnapshot(t, h, f.tag, f.first, "Hello")
}

func TestReleasePolicyManagedDiscovery(t *testing.T) {
	f := newReleaseFlow(t)
	h, _ := releaseHost(t)
	r := releaseAddRequest()
	h.apply(r)
	f.offline = true
	r.Name = "demo"
	d, err := h.service.DiscoverRequest(t.Context(), r)
	if err != nil || d.Track != r.Track || releasePrefix(d.TagPrefix) != *r.TagPrefix || d.ReleaseTag != f.tag || d.Commit != f.first {
		t.Fatalf("snapshot: %+v %v", d, err)
	}
	r.TagPrefix = nil
	if _, err := h.service.DiscoverRequest(t.Context(), r); err == nil {
		t.Fatal("used snapshot for another prefix")
	}
}

func TestReleasePolicyInventoryIntent(t *testing.T) {
	f := newReleaseFlow(t)
	h, _ := releaseHost(t)
	r := releaseAddRequest()
	h.apply(r)
	h.apply(Request{Action: "disable", Name: "demo"})
	req := Request{Action: "update", Name: "demo", SourceRef: "main", Targets: r.Targets}
	if c := h.preview(req).Changes[0]; c.Action != "policy" || c.Binding.SourceRef != "main" || c.Binding.Track != "" {
		t.Errorf("policy preview: %+v", c)
	}
	h.apply(req)
	other, _ := releaseHost(t)
	branch := r
	branch.Track, branch.TagPrefix, branch.SourceRef = "", nil, "main"
	other.apply(branch)
	for _, enabled := range []bool{false, true} {
		if enabled {
			h.receive(other)
		}
		for _, load := range []func() (*Inventory, error){h.service.Packages, func() (*Inventory, error) { return h.service.Inventory(t.Context()) }} {
			inv, err := load()
			if err != nil {
				t.Fatal(err)
			}
			b := inv.Packages["demo"].Bindings["claude"]
			if b.Selected() != enabled || b.RefChanged != enabled || b.ReleaseTag != f.tag || b.Commit != f.first {
				t.Errorf("enabled=%t: installed release and drift: %+v", enabled, b)
			}
			if enabled {
				if b.Track != r.Track || b.TagPrefix == nil || *b.TagPrefix != *r.TagPrefix || b.SourceRef != "" {
					t.Errorf("applied policy: %+v", b)
				}
			} else if b.Track != "" || b.TagPrefix != nil || b.SourceRef != "main" {
				t.Errorf("saved policy: %+v", b)
			}
		}
	}
}

func TestReleasePolicyOpenCodeIsolation(t *testing.T) {
	_, root, commit := remoteFixture(t)
	writePluginFile(t, root, "package.json", `{"name":"demo","main":"plugins/demo.js","dependencies":{"@opencode-ai/plugin":"1"}}`)
	writePluginFile(t, root, "plugins/demo.js", "export const Demo = async () => ({})")
	commit()
	head, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	writePluginFile(t, filepath.Dir(os.Getenv("GIT_CONFIG_GLOBAL")), "gitconfig", "[url \"file://"+root+"\"]\n  insteadOf = "+flowSource+"\n")
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	prev := lookupPluginRelease
	t.Cleanup(func() { lookupPluginRelease = prev })
	lookupPluginRelease = func(context.Context, string, string) (string, string, error) {
		return "v1.0.0", strings.TrimSpace(string(head)), nil
	}
	s := openCodePackageService(t, new("2.3.0"))
	s.reads = &reads{}
	b := Binding{ID: "demo", Source: flowSource, Plugin: "demo", Commit: "old"}
	decl := declareBinding(b)
	decl.Track = "release"
	c, err := s.checkOrUpdate(t.Context(), Request{Action: "sync"}, Change{Name: "demo", Target: "opencode", Binding: b}, "update", decl, true, true, Host{Version: "2.3.0"})
	if err != nil || c.Action != "skip" || !c.Failed || c.Binding.Commit != b.Commit {
		t.Fatalf("expected isolated OpenCode failure: %+v, %v", c, err)
	}
}

func TestReleasePolicyUninstalledCheck(t *testing.T) {
	f := newReleaseFlow(t)
	h, _ := releaseHost(t)
	f.offline = true
	writePluginFile(t, h.home, "config.yaml", `plugins:
  version: 2
  packages:
    demo:
      source: https://github.com/org/demo.git
      track: release
      bindings:
        pi: {}
`)
	p := h.preview(Request{Action: "check", Name: "demo"})
	if len(p.Changes) != 1 || p.Changes[0].MessageKey != "plugins.note.installRequired" || p.Changes[0].Failed {
		t.Fatalf("expected installation required: %+v", p.Changes)
	}
}

func TestReleasePolicyMissingBinding(t *testing.T) {
	h, _ := releaseHost(t)
	writePluginFile(t, h.home, "config.yaml", `plugins:
  version: 2
  packages:
    demo:
      source: owner/demo
      bindings:
        claude: {}
    empty:
      source: owner/empty
      bindings: {}
`)
	for _, r := range []Request{
		{Action: "update", Name: "demo", Targets: []string{"pi"}, Track: "release"},
		{Action: "update", Name: "demo", Targets: []string{"pi"}, SourceRef: "main"},
		{Action: "update", Name: "empty", Track: "release"},
		{Action: "update", Name: "empty", SourceRef: "main"},
	} {
		want := "pi"
		if len(r.Targets) == 0 {
			want = "plugin add"
		}
		if _, err := h.service.Preview(t.Context(), r); err == nil || !strings.Contains(err.Error(), r.Name) || !strings.Contains(err.Error(), want) {
			t.Errorf("%+v: %v", r, err)
		}
	}
}
