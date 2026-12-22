package plugin

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const subdirCatalog = `{"name":"market","plugins":[{"name":"demo","source":{"source":"git-subdir","url":"example/plugins","path":"plugins/claude","ref":"release/claude"}}]}`

func TestClaudeGitSubdirNativeAdoption(t *testing.T) {
	c := Change{Action: "install", ID: "demo@new", Binding: Binding{Plugin: "demo", Source: "https://github.com/example/plugins/tree/HEAD/market"}}
	got := existingNativeSourceChange(c, []Installed{{ID: "demo@market"}}, "claude", "market", "", Binding{})
	if got.Action != "import" {
		t.Fatalf("ordinary folder adoption: %s", got.Action)
	}
}

func TestClaudeGitSubdirDiscovery(t *testing.T) {
	const remote = "https://github.com/example/plugins.git"
	for _, tc := range []struct{ label, source, catalog, problem string }{
		{"same repo", remote, subdirCatalog, ""},
		{"tree URL", "https://github.com/example/plugins/tree/main", subdirCatalog, ""},
		{"catalog components", remote, strings.Replace(subdirCatalog, `"name":"demo"`, `"name":"demo","hooks":"./hooks.json"`, 1), "plugins.problem.externalSource"},
		{"https repo", remote, strings.Replace(subdirCatalog, "example/plugins", remote, 1), ""},
		{"other repo", "https://github.com/other/plugins.git", subdirCatalog, "plugins.problem.externalSource"},
		{"escape", remote, strings.Replace(subdirCatalog, "plugins/claude", "../claude", 1), "plugins.problem.pathEscapes"},
		{"absolute", remote, strings.Replace(subdirCatalog, "plugins/claude", "/plugins/claude", 1), "plugins.problem.pathEscapes"},
		{"unverified local folder", "", subdirCatalog, "plugins.problem.externalSource"},
		{"do not discard sha", remote, strings.Replace(subdirCatalog, `"ref":`, `"sha":"deadbeef","ref":`, 1), "plugins.problem.externalSource"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			root := t.TempDir()
			writePluginFile(t, root, ".claude-plugin/marketplace.json", tc.catalog)
			d, err := discoverRoot(root, tc.source)
			if err != nil || len(d.Candidates) != 1 || d.Candidates[0].ProblemKey != tc.problem {
				t.Fatalf("discovery: %+v %v", d, err)
			}
			c := d.Candidates[0]
			if tc.problem != "" && len(c.Targets) != 0 {
				t.Fatalf("offered blocked plugin: %+v", c)
			}
			if tc.problem == "" {
				if _, err := updateCandidate(d, c.Name, "claude"); err == nil {
					t.Fatal("an old root binding must not install a different checkout as a local path")
				}
			}
		})
	}
}

func TestClaudeGitSubdirLifecycle(t *testing.T) {
	agents := &fakeAgents{version: "2.0.0"}
	s := agents.service(t)
	fx := &hostFixture{t: t, service: s, home: filepath.Dir(s.ConfigPath)}
	repo := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := runCommand(t.Context(), repo, nil, "git", args...)
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(string(out))
	}
	const manifest = "plugins/claude/.claude-plugin/plugin.json"
	commit := func(version string) {
		t.Helper()
		writePluginFile(t, repo, manifest, `{"name":"demo","version":"`+version+`"}`)
		git("add", ".")
		git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-m", version)
	}
	git("init", "-b", "main")
	writePluginFile(t, repo, ".claude-plugin/marketplace.json", subdirCatalog)
	commit("1.0.0")
	git("checkout", "-b", "release/claude")
	commit("2.0.0")
	git("checkout", "main")
	const remote = "https://github.com/example/plugins"
	writePluginFile(t, fx.home, "gitconfig", "[url \"file:///"+strings.TrimPrefix(filepath.ToSlash(repo), "/")+"\"]\n  insteadOf = "+remote+".git\n")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(fx.home, "gitconfig"))
	d, err := Discover(t.Context(), "example/plugins")
	if err != nil || len(d.Candidates) != 1 {
		t.Fatalf("discover: %+v %v", d, err)
	}
	c := d.Candidates[0]
	data, _ := json.Marshal(c)
	if c.Problem != "" || len(c.Targets) != 1 || c.Targets[0] != "claude" || !strings.Contains(string(data), "release/claude") || !strings.Contains(string(data), "plugins/claude") || !strings.Contains(string(data), "example/plugins") {
		t.Fatalf("missing folder or ref: %s", data)
	}
	add := Request{Action: "add", Source: "example/plugins", Plugin: "demo", Targets: []string{"claude"}}
	t.Run("release keeps reviewed commit", func(t *testing.T) {
		tag, sha := "v1.0.0", git("rev-parse", "main")
		prev := lookupPluginRelease
		t.Cleanup(func() { lookupPluginRelease = prev })
		lookupPluginRelease = func(_ context.Context, source, _ string) (string, string, error) {
			if repo, err := pluginReleaseRepo(source); err != nil || repo != "example/plugins" {
				t.Fatalf("wrong release source: %s", source)
			}
			return tag, sha, nil
		}
		release := add
		release.Track = "release"
		a, _ := releaseHost(t)
		svc := *a.service
		svc.reads = &reads{}
		for _, tc := range []struct {
			track, ref, want string
		}{
			{"release", "", tag},
			{"", sha, "release/claude"},
		} {
			found, err := svc.discoverPolicy(t.Context(), declaration{Source: add.Source, Track: tc.track, SourceRef: tc.ref})
			if err != nil {
				t.Fatal(err)
			}
			if folder := found.Candidates[0].TargetInfo["claude"].GitSubdir; folder == nil || folder.Ref != tc.want {
				t.Fatalf("track %q: folder %+v, want ref %q", tc.track, folder, tc.want)
			}
		}
		assertBinding := func(b Binding, version string) {
			t.Helper()
			if b.ReleaseTag != tag || b.Commit != sha || b.SourceRef != "" || b.Version != version || b.Source != remote+"/tree/HEAD/plugins/claude" {
				t.Fatalf("wrong release folder: %+v", b)
			}
		}
		record := release
		record.Targets = nil
		assertBinding(a.preview(record).Changes[0].Binding, "1.0.0")
		change := a.preview(release).Changes[0]
		assertBinding(change.Binding, "1.0.0")
		if strings.Contains(change.Message, "release/claude") {
			t.Fatalf("preview advertised ignored ref: %s", change.Message)
		}
		a.apply(release)
		b, _ := releaseHost(t)
		b.receive(a)
		sync := Request{Action: "sync"}
		assertBinding(b.preview(sync).Changes[0].Binding, "1.0.0")
		b.apply(sync)
		binding := func() Binding { return hostPackages(t, b.service)["demo"].Bindings["claude"] }
		assertBinding(binding(), "1.0.0")
		git("checkout", "-b", "published")
		defer git("checkout", "main")
		writePluginFile(t, repo, ".agents/plugins/marketplace.json", `{"name":"codex","plugins":[{"name":"demo","source":"./codex"}]}`)
		writePluginFile(t, repo, "codex/.codex-plugin/plugin.json", `{"name":"demo","version":"4.0.0"}`)
		commit("1.0.1")
		tag, sha = "v1.0.1", git("rev-parse", "HEAD")
		mixed, _ := releaseHost(t)
		mixed.apply(release)
		if pack := hostPackages(t, mixed.service)["demo"]; pack.Track != "release" || pack.Source != remote+".git" {
			t.Fatalf("lost catalog policy: %+v", pack)
		}
		check := Request{Action: "check", Name: "demo", Targets: add.Targets}
		assertBinding(b.preview(check).Changes[0].Binding, "1.0.1")
		update := Request{Action: "update", Name: "demo", Targets: add.Targets}
		b.apply(update)
		assertBinding(binding(), "1.0.1")
		same := unchanged(t, b.service.ConfigPath, b.service.statePath(), filepath.Join(b.service.snapshotPath(binding(), "claude"), "content", ".claude-plugin", "plugin.json"))
		revision := b.preview(update).Revision
		git("rm", manifest)
		git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-m", "remove folder")
		tag, sha = "v1.0.2", git("rev-parse", "HEAD")
		if _, err := b.service.Apply(t.Context(), update, revision); err == nil || !strings.Contains(err.Error(), "plugins/claude") {
			t.Fatalf("missing folder: %v", err)
		}
		same()
	})
	// A local checkout can prove its repository, but its own files are not the release.
	git("remote", "add", "origin", "example/plugins")
	if marketplaceRepo(repo, repo) != "" {
		t.Error("a relative local origin is not a GitHub URL")
	}
	git("remote", "set-url", "origin", remote+".git")
	if _, err := s.sourceChange(t.Context(), "demo", "claude", declaration{Source: remote + ".git", Plugin: "demo"}, false, nil); err == nil {
		t.Fatal("sync silently replaced the declared root source")
	}
	project := newHostFixture(t, true)
	local := add
	local.Source = repo
	if p := project.preview(local); p.Blocked || p.Changes[0].Binding.Version != "2.0.0" {
		t.Fatalf("local project preview: %+v", p.Changes)
	}
	record := local
	record.Targets = nil
	project.apply(record)
	if pack := hostPackages(t, project.service)["demo"]; pack.SourceRef != "release/claude" || pack.Source != remote+"/tree/HEAD/plugins/claude" {
		t.Fatalf("recorded wrong source: %+v", pack)
	}
	writePluginFile(t, repo, ".agents/plugins/marketplace.json", `{"name":"codex","plugins":[{"name":"demo","source":"./codex"}]}`)
	writePluginFile(t, repo, "codex/.codex-plugin/plugin.json", `{"name":"demo","version":"4.0.0"}`)
	record.Name = "both"
	dLocal, err := Discover(t.Context(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if got := project.preview(record).Changes[0].Binding; got.Source != dLocal.Source || got.SourceRef != "" {
		t.Fatalf("lost Codex distribution: %+v", got)
	}
	local.Name = "both"
	project.apply(local)
	mixed := hostPackages(t, project.service)["both"]
	if mixed.Source != dLocal.Source || mixed.Bindings["claude"].SourceRef != "release/claude" {
		t.Error("binding Claude first lost the mixed catalog")
	}
	fx.activate()
	agents.installed["claude"] = []Installed{{ID: "demo@market", Scope: "user", Installed: true}}
	if plan := fx.preview(add); !plan.Blocked || !strings.Contains(plan.Changes[0].Message, "demo@market") || !strings.Contains(plan.Changes[0].Message, plan.Changes[0].ID) {
		t.Fatalf("missing ID change: %+v", plan.Changes)
	}
	delayed := add
	delayed.Source, delayed.SourceRef = remote+"/tree/HEAD/plugins/claude", "release/claude"
	if plan := fx.preview(delayed); !plan.Blocked || plan.Changes[0].MessageKey != "plugins.note.claudeIdChange" {
		t.Fatalf("adding recorded folder omitted ID change: %+v", plan.Changes)
	}
	agents.installed["claude"] = []Installed{{ID: "demo@skills-dir", Scope: "user", Installed: true}}
	if p := fx.preview(add); p.Blocked || p.Changes[0].MessageKey != "plugins.note.skillsDirClash" {
		t.Fatalf("skills-dir clash: %+v", p.Changes)
	}
	agents.installed["claude"] = nil
	fx.apply(add)
	binding := func() Binding { return hostPackages(t, fx.service)["demo"].Bindings["claude"] }
	b := binding()
	if b.Source != remote+"/tree/HEAD/plugins/claude" || b.SourceRef != "release/claude" || b.Version != "2.0.0" {
		t.Fatalf("wrong binding: %+v", b)
	}
	saved := agents.installed["claude"]
	agents.installed["claude"] = []Installed{{ID: "demo@market", Scope: "user", Installed: true}}
	if p := fx.preview(Request{Action: "sync", Name: "demo", Targets: add.Targets}); !p.Blocked || p.Changes[0].MessageKey != "plugins.note.claudeIdChange" {
		t.Error("reinstall ignored a conflicting native ID")
	}
	agents.installed["claude"] = saved
	check := Request{Action: "check", Name: "demo", Targets: add.Targets}
	commit("1.1.0")
	if change := fx.preview(check).Changes[0]; change.Action != "noop" {
		t.Fatalf("main should not affect check: %+v", change)
	}
	git("checkout", "release/claude")
	commit("2.1.0")
	git("checkout", "main")
	if change := fx.preview(check).Changes[0]; change.Action != "update-available" || change.Binding.Version != "2.1.0" {
		t.Fatalf("missed release: %+v", change)
	}
	update := Request{Action: "update", Name: "demo", Targets: add.Targets}
	agents.version = "2.1.0"
	fx.apply(update)
	if got := binding(); got.Version != "2.1.0" || got.ID != b.ID || got.SourceRef != b.SourceRef {
		t.Fatalf("updated binding: %+v", got)
	}
	git("checkout", "release/claude")
	writePluginFile(t, repo, "插件 folder/.claude-plugin/plugin.json", `{"name":"demo","version":"3.0.0"}`)
	commit("2.2.0")
	folder := GitSubdir{Repo: "example/plugins", Path: "插件 folder", Ref: "release/claude"}
	if _, err := DiscoverOptions(t.Context(), folder.folder(), folder.Ref, ""); err != nil {
		t.Fatalf("escaped folder: %v", err)
	}
	git("mv", manifest, "outside.json")
	// Store the link in Git even on hosts without permission to create symlinks.
	writePluginFile(t, repo, "link-target", "../../../outside.json")
	blob := git("hash-object", "-w", "link-target")
	git("update-index", "--add", "--cacheinfo", "120000", blob, manifest)
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-m", "escaping manifest")
	git("checkout", "main")
	if p, err := fx.service.Preview(t.Context(), update); err == nil && !p.Blocked {
		t.Fatal("followed a manifest outside the plugin folder")
	}
	git("branch", "-D", "release/claude")
	for _, req := range []Request{check, update} {
		if _, err := fx.service.Preview(t.Context(), req); err == nil || !strings.Contains(err.Error(), "release/claude") {
			t.Fatalf("%s missing branch: %v", req.Action, err)
		}
	}
	installed, err := os.ReadFile(filepath.Join(fx.service.snapshotPath(b, "claude"), "content", ".claude-plugin", "plugin.json"))
	if err != nil || !strings.Contains(string(installed), "2.1.0") {
		t.Fatalf("installed copy: %s %v", installed, err)
	}
}
