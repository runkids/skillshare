package plugin

import (
	"context"
	"os"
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
	err = s.WithDiscoveryCache(func() error {
		p, err := s.Preview(t.Context(), req)
		if err != nil {
			t.Fatal(err)
		}
		tag = "1.4.0"
		_, err = s.Apply(t.Context(), req, p.Revision)
		return err
	})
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
	f.sha = f.head
	syncReq := Request{Action: "sync"}
	if p, err := s.Preview(t.Context(), syncReq); err != nil || len(p.Changes) != 1 || !p.Changes[0].Failed {
		t.Fatalf("missing installation accepted moved release: %+v %v", p, err)
	}
	if *calls != before {
		t.Fatal("moved release changed native installation")
	}
	f.sha = f.first
	applyPluginRequest(t, s, syncReq)
	applyPluginRequest(t, s, Request{Action: "disable", Name: "demo"})
	before = *calls
	f.sha = f.head
	req := Request{Action: "update", Name: "demo", Targets: add.Targets, Track: add.Track, TagPrefix: add.TagPrefix}
	if _, err := s.Preview(t.Context(), req); err == nil {
		t.Fatal("disabled binding accepted moved tag")
	}
	f.tag = "demo-v1.1.0"
	p, err := s.Preview(t.Context(), req)
	if err != nil || p.Changes[0].Binding.Commit != f.head {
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
	a, _ := releaseHost(t)
	a.apply(releaseAddRequest())
	b, calls := releaseHost(t)
	req := releaseAddRequest()
	req.Source, req.Track, req.TagPrefix = alias, "", nil
	b.apply(req)
	b.receive(a)
	before := *calls
	for _, r := range []Request{{Action: "sync"}, {Action: "update", All: true}} {
		p := b.preview(r)
		if len(p.Changes) != 1 || p.Changes[0].Action != "skip" || !p.Changes[0].RequiresRevision {
			t.Fatalf("scheduled cleanup before review: %+v", p)
		}
		b.apply(r)
	}
	if *calls != before {
		t.Fatal("replaced the installation without review")
	}
}
