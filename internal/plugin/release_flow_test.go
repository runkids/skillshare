package plugin

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const flowSource = "https://github.com/org/demo.git"

// Only the GitHub API and native client are simulated. Git resolves and
// checks out real commits, including a branch ahead of the published tag.
type releaseFlow struct {
	first, head        string
	tag, sha           string
	unrelated, offline bool
}

func newReleaseFlow(t *testing.T) *releaseFlow {
	t.Helper()
	t.Setenv("GITHUB_TOKEN", "fixture")
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	_, root, commit := remoteFixture(t)
	cfg := os.Getenv("GIT_CONFIG_GLOBAL")
	writePluginFile(t, filepath.Dir(cfg), filepath.Base(cfg), "[url \"file://"+root+"\"]\n  insteadOf = "+flowSource+"\n")
	head := func() string {
		t.Helper()
		out, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(out))
	}
	f := &releaseFlow{first: head(), tag: "demo-v1.0.0"}
	f.sha = f.first
	writePluginFile(t, root, "skills/demo/SKILL.md", "---\nname: demo\ndescription: Demo\n---\nLater")
	commit()
	f.head = head()

	client := &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
		if f.offline {
			return releaseResponse(503, ""), nil
		}
		switch r.URL.Path {
		case "/repos/org/demo/releases":
			var tags []string
			for _, tag := range []string{f.tag, "demo-v2.0.0-rc.1"} {
				tags = append(tags, fmt.Sprintf(`{"tag_name":%q,"published_at":"2026-01-01T00:00:00Z"}`, tag))
			}
			if f.unrelated {
				tags = append(tags, `{"tag_name":"other-v9.0.0","published_at":"2026-01-02T00:00:00Z"}`)
			}
			return releaseResponse(200, "["+strings.Join(tags, ",")+"]"), nil
		case "/repos/org/demo/git/ref/tags/" + f.tag:
			return releaseResponse(200, fmt.Sprintf(`{"object":{"type":"commit","sha":%q}}`, f.sha)), nil
		}
		return nil, fmt.Errorf("unexpected request %s", r.URL)
	})}
	old := lookupPluginRelease
	t.Cleanup(func() { lookupPluginRelease = old })
	lookupPluginRelease = func(ctx context.Context, source, prefix string) (string, string, error) {
		return resolveReleaseWithClient(ctx, client, source, prefix)
	}
	return f
}

func releaseHost(t *testing.T) (*hostFixture, *int) {
	t.Helper()
	s, installed, mutations := fakeClaude(t)
	// Claude reports the manifest version from the installed snapshot. It
	// can stay constant across several different release tags and commits.
	run := s.Run
	s.Run = func(ctx context.Context, dir string, env []string, bin string, args ...string) ([]byte, error) {
		out, err := run(ctx, dir, env, bin, args...)
		if err == nil && len(args) >= 3 && args[0] == "plugin" && (args[1] == "install" || args[1] == "update") {
			for i, item := range *installed {
				if item.ID == args[2] {
					root := s.snapshotPath(Binding{ID: item.ID}, "claude")
					manifest := readJSON(t, filepath.Join(root, "content", ".claude-plugin", "plugin.json"))
					(*installed)[i].Version = manifest["version"].(string)
				}
			}
		}
		return out, err
	}
	h := &hostFixture{t: t, service: s, home: filepath.Dir(s.ConfigPath)}
	h.activate()
	return h, mutations
}

func releaseAddRequest() Request {
	prefix := "demo-v"
	return Request{Action: "add", Source: flowSource, Plugin: "demo", Targets: []string{"claude"}, Track: "release", TagPrefix: &prefix}
}

func assertReleaseSnapshot(t *testing.T, h *hostFixture, tag, sha, text string) string {
	t.Helper()
	h.activate()
	b := hostPackages(t, h.service)["demo"].Bindings["claude"]
	if b.ReleaseTag != tag || b.Commit != sha || b.Digest == "" {
		t.Fatalf("want %q at %s, got %+v", tag, sha, b)
	}
	path := filepath.Join(h.service.snapshotPath(b, "claude"), "content", "skills", "demo", "SKILL.md")
	data, err := os.ReadFile(path)
	if err != nil || !strings.HasSuffix(string(data), text) {
		t.Fatalf("snapshot: %q %v", data, err)
	}
	return path
}

func TestPluginReleaseFlowAcrossMachines(t *testing.T) {
	f := newReleaseFlow(t)
	a, _ := releaseHost(t)
	a.apply(releaseAddRequest())
	shared, err := os.ReadFile(a.service.ConfigPath)
	if err != nil || !strings.Contains(string(shared), "track: release") || !strings.Contains(string(shared), "tag_prefix: demo-v") || strings.Contains(string(shared), f.sha) || strings.Contains(string(shared), f.tag) {
		t.Fatalf("shared policy: %s %v", shared, err)
	}

	b, calls := releaseHost(t)
	b.receive(a)
	syncReq := Request{Action: "sync"}
	f.offline = true
	assertFailure := func(req Request) {
		t.Helper()
		result := applyFailure(t, b.service, req)
		if len(result.Results) != 1 || result.Results[0].Name != "demo" || result.Results[0].Target != "claude" || result.Results[0].Status != "failed" || result.Results[0].Message == "" {
			t.Fatalf("missing binding failure: %+v", result)
		}
	}
	assertFailure(syncReq)
	if *calls != 0 {
		t.Fatal("first sync fell back to branch")
	}
	f.offline = false
	b.apply(syncReq)
	path := assertReleaseSnapshot(t, b, f.tag, f.first, "Hello")
	before := *calls
	same := unchanged(t, b.service.ConfigPath, b.service.statePath(), path)
	hourly := Request{Action: "update", All: true}
	b.apply(hourly)
	f.unrelated = true
	b.apply(hourly)
	f.tag, f.sha = "demo-v1.0.1", f.head
	b.apply(syncReq)
	p := b.preview(Request{Action: "check", Name: "demo"})
	if len(p.Changes) != 1 || p.Changes[0].Action != "update-available" || p.Changes[0].Binding.ReleaseTag != f.tag || p.Changes[0].Binding.Commit != f.head {
		t.Fatalf("check: %+v", p.Changes)
	}
	same()
	if *calls != before {
		t.Fatal("branch, unrelated release, sync or check reinstalled plugin")
	}
	b.apply(hourly)
	path = assertReleaseSnapshot(t, b, f.tag, f.head, "Later")
	if *calls == before {
		t.Fatal("matching release did not reach native client")
	}
	before = *calls
	same = unchanged(t, b.service.ConfigPath, b.service.statePath(), path)
	b.apply(hourly)
	for _, tc := range []struct {
		name, tag, sha string
		offline        bool
	}{
		{"lookup failure", f.tag, f.head, true},
		{"moved tag", f.tag, f.first, false},
		{"downgrade", "demo-v1.0.0", f.first, false},
		{"no match", "other-v9.1.0", f.head, false},
	} {
		f.tag, f.sha, f.offline = tc.tag, tc.sha, tc.offline
		assertFailure(hourly)
		same()
		if *calls != before {
			t.Fatalf("%s touched native installation", tc.name)
		}
	}
	assertReleaseSnapshot(t, a, "demo-v1.0.0", f.first, "Hello")
}

func TestPluginReleaseFlowReviewBranchAhead(t *testing.T) {
	f := newReleaseFlow(t)
	a, _ := releaseHost(t)
	a.apply(releaseAddRequest())
	b, calls := releaseHost(t)
	r := releaseAddRequest()
	r.Track, r.TagPrefix = "", nil
	b.apply(r)
	b.receive(a)
	path := assertReleaseSnapshot(t, b, "", f.head, "Later")
	same := unchanged(t, b.service.ConfigPath, b.service.statePath(), path)
	before := *calls
	for _, req := range []Request{{Action: "sync"}, {Action: "update", All: true}} {
		p := b.preview(req)
		if len(p.Changes) != 1 || p.Changes[0].Action != "skip" || p.Changes[0].Binding.Commit != f.first || !strings.Contains(p.Changes[0].Message, f.tag) || !strings.Contains(p.Changes[0].Message, f.head[:7]) {
			t.Fatalf("missing review warning: %+v", p.Changes)
		}
		b.apply(req)
	}
	named := Request{Action: "update", Name: "demo", Targets: []string{"claude"}}
	p := b.preview(named)
	if !p.RequiresRevision || p.Revision == "" {
		t.Fatalf("no review required: %+v", p)
	}
	if _, err := b.service.Apply(t.Context(), named, ""); err == nil {
		t.Fatal("accepted unreviewed switch")
	}
	f.tag = "demo-v1.0.1"
	if _, err := b.service.Apply(t.Context(), named, p.Revision); err == nil {
		t.Fatal("accepted stale release review")
	}
	same()
	if *calls != before {
		t.Fatal("pending switch touched native installation")
	}
	b.apply(named)
	assertReleaseSnapshot(t, b, f.tag, f.first, "Hello")
	named.SourceRef = "main"
	b.apply(named)
	assertReleaseSnapshot(t, b, "", f.head, "Later")
	decl := readState(t, b.service).intent["demo"].Bindings["claude"]
	if decl.Track != "" || decl.TagPrefix != nil || decl.SourceRef != "main" {
		t.Fatalf("ref did not clear policy: %+v", decl)
	}
	named.SourceRef, named.Track, named.TagPrefix = "", "release", releaseAddRequest().TagPrefix
	b.apply(named)
	decl = readState(t, b.service).intent["demo"].Bindings["claude"]
	if decl.SourceRef != "" || decl.Track != "release" {
		t.Fatalf("release did not clear ref: %+v", decl)
	}
	assertReleaseSnapshot(t, b, f.tag, f.first, "Hello")
}

func TestPluginReleaseFlowFailureIsolated(t *testing.T) {
	f := newReleaseFlow(t)
	h, _ := releaseHost(t)
	h.apply(releaseAddRequest())
	other := fixture(t)
	h.apply(Request{Action: "add", Name: "second", Source: other, Plugin: "demo", Targets: []string{"claude"}})
	before := hostPackages(t, h.service)["second"].Bindings["claude"]
	writePluginFile(t, other, ".claude-plugin/plugin.json", `{"name":"demo","version":"1.1.0"}`)
	f.offline = true
	result := applyFailure(t, h.service, Request{Action: "update", All: true})
	assertReleaseSnapshot(t, h, f.tag, f.first, "Hello")
	after := hostPackages(t, h.service)["second"].Bindings["claude"]
	if after.Version != "1.1.0" || after.Digest == before.Digest {
		t.Fatalf("failed lookup stopped unrelated update: %+v", result)
	}
}

// A scheduled CLI update shares discovery between preview and apply. Losing
// GitHub at the second lookup must not invalidate another plugin's review.
func TestPluginReleaseFlowLostAfterPreview(t *testing.T) {
	for _, action := range []string{"sync", "update"} {
		for _, failure := range []string{"offline", "moved"} {
			t.Run(action+"/"+failure, func(t *testing.T) {
				f := newReleaseFlow(t)
				h, _ := releaseHost(t)
				h.apply(releaseAddRequest())
				other := fixture(t)
				h.apply(Request{Action: "add", Name: "second", Source: other, Plugin: "demo", Targets: []string{"claude"}})
				writePluginFile(t, other, ".claude-plugin/plugin.json", `{"name":"demo","version":"1.1.0"}`)
				f.tag, f.sha = "demo-v1.1.0", f.head
				req := Request{Action: action, All: action == "update"}
				if action == "sync" {
					fresh, _ := releaseHost(t)
					fresh.receive(h)
					h = fresh
				}
				var result *Result
				err := h.service.WithDiscoveryCache(func() error {
					p := h.preview(req)
					if failure == "offline" {
						f.offline = true
					} else {
						f.sha = f.first
					}
					var err error
					result, err = h.service.Apply(t.Context(), req, p.Revision)
					return err
				})
				if err != nil || result == nil {
					t.Fatalf("expected cached release, got %+v, %v", result, err)
				}
				assertReleaseSnapshot(t, h, "demo-v1.1.0", f.head, "Later")
				if got := hostPackages(t, h.service)["second"].Bindings["claude"].Version; got != "1.1.0" {
					t.Fatalf("unrelated plugin stayed on %s: %+v", got, result)
				}
			})
		}
	}
}

func TestPluginReleaseFlowPrefixSwitch(t *testing.T) {
	f := newReleaseFlow(t)
	a, _ := releaseHost(t)
	r := releaseAddRequest()
	prefix := "codex-v"
	r.TagPrefix = &prefix
	f.tag = "codex-v0.8.0"
	a.apply(r)
	b, _ := releaseHost(t)
	r.TagPrefix = nil
	f.tag, f.sha = "v1.12.0", f.head
	b.apply(r)
	f.tag, f.sha = "codex-v0.8.0", f.first
	named := Request{Action: "update", Name: "demo", Targets: r.Targets, Track: "release", TagPrefix: &prefix}
	p := b.preview(named)
	if !p.RequiresRevision || p.Revision == "" {
		t.Fatalf("missing review: %+v", p)
	}
	if _, err := b.service.Apply(t.Context(), named, ""); err == nil {
		t.Fatal("accepted unreviewed prefix switch")
	}
	b.receive(a)
	for _, req := range []Request{{Action: "sync"}, {Action: "update", All: true}} {
		b.apply(req)
		assertReleaseSnapshot(t, b, "v1.12.0", f.head, "Later")
	}
	b.apply(named)
	assertReleaseSnapshot(t, b, f.tag, f.first, "Hello")
}
