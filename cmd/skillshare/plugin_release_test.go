package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/bundle"
	"skillshare/internal/plugin"
)

func TestPluginReleaseOptions(t *testing.T) {
	for _, tc := range []struct {
		args   []string
		prefix string
	}{
		{[]string{"add", "owner/repo", "--track", "release"}, "default"},
		{[]string{"update", "demo", "--track", "release", "--tag-prefix", "codex-v"}, "codex-v"},
		{[]string{"update", "--name", "demo", "--track", "release", "--tag-prefix", ""}, ""},
		{[]string{"add", "owner/repo", "--track", "release", "--tag-prefix="}, ""},
	} {
		o, err := parsePluginOptions(tc.args)
		if err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		r := o.request
		if r.Track != "release" || (tc.prefix == "default") != (r.TagPrefix == nil) || r.TagPrefix != nil && *r.TagPrefix != tc.prefix {
			t.Fatalf("%v: %+v", tc.args, r)
		}
	}
	for _, args := range [][]string{
		{"add", "owner/repo", "--track", "latest"},
		{"update", "demo", "--tag-prefix", "v"},
		{"update", "demo", "--track", "release", "--source-ref", "main"},
		{"update", "--all", "--track", "release"},
		{"update", "--track", "release"},
		{"sync", "--track", "release"},
		{"add", "owner/repo", "--track", "release", "--tag-prefix"},
		{"add", "owner/repo", "--track", "release", "--tag-prefix", "--json"},
	} {
		if _, err := parsePluginOptions(args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestPluginReleaseReview(t *testing.T) {
	bare := ""
	b := plugin.Binding{Track: "release", TagPrefix: &bare, ReleaseTag: "1.2.3", Commit: "selected-sha"}
	p := &plugin.Plan{Revision: "reviewed", RequiresRevision: true, Changes: []plugin.Change{{Name: "demo", Target: "codex", Binding: b, Message: "replacing installed-sha"}}}
	for _, o := range []pluginOptions{{dryRun: true}, {revision: "reviewed"}} {
		if err := checkPluginRevision(o, p); err != nil {
			t.Error(err)
		}
	}
	if err := checkPluginRevision(pluginOptions{revision: "stale"}, p); err == nil {
		t.Fatal("accepted stale revision")
	}
	output := captureStdout(t, func() {
		if err := checkPluginRevision(pluginOptions{}, p); err == nil || !strings.Contains(err.Error(), "--revision reviewed") {
			t.Fatalf("missing revision: %v", err)
		}
	})
	for _, want := range []string{"track release", `prefix ""`, "1.2.3", "installed-sha", "selected-sha", "reviewed"} {
		if !strings.Contains(output, want) {
			t.Errorf("missing %q in %s", want, output)
		}
	}
	if got := pluginReleaseSummary(plugin.Binding{Track: "release"}); !strings.Contains(got, `prefix "v"`) {
		t.Error(got)
	}
	output = captureStdout(t, func() {
		if err := checkPluginRevision(pluginOptions{json: true}, p); err == nil {
			t.Fatal("JSON accepted missing revision")
		}
	})
	var preview plugin.Plan
	if err := json.Unmarshal([]byte(output), &preview); err != nil || preview.Revision != "reviewed" || !preview.RequiresRevision {
		t.Fatalf("preview %s: %v", output, err)
	}
}

func TestPluginReleaseResult(t *testing.T) {
	p := &plugin.Plan{Changes: []plugin.Change{{Binding: plugin.Binding{Track: "release", ReleaseTag: "v1.2.3", Commit: "selected-sha"}}}}
	output := captureStdout(t, func() {
		if err := writePluginResult(&plugin.Result{Results: []plugin.Outcome{{Status: "installed"}}}, p, nil); err != nil {
			t.Fatal(err)
		}
	})
	if !json.Valid([]byte(output)) {
		t.Fatal(output)
	}
	for _, want := range []string{`"results":[`, `"status":"installed"`, `"track":"release"`, `"releaseTag":"v1.2.3"`, `"commit":"selected-sha"`} {
		if !strings.Contains(output, want) {
			t.Errorf("missing %q in %s", want, output)
		}
	}
}

func TestPluginReleaseScope(t *testing.T) {
	setupGlobalBundleHome(t, "")
	for _, mode := range []string{"-p", "-g"} {
		s, rest, err := pluginContext([]string{"update", "demo", "--track", "release", "--tag-prefix", "-p", mode})
		if err != nil {
			t.Fatal(err)
		}
		o, err := parsePluginOptions(rest)
		if err != nil || o.request.TagPrefix == nil || *o.request.TagPrefix != "-p" || (s.ProjectRoot != "") != (mode == "-p") {
			t.Fatalf("scope %s: %v %v", mode, rest, err)
		}
	}
}

func TestPluginReleaseRejectsBundle(t *testing.T) {
	cfg, _, state := setupGlobalBundleHome(t, "")
	s := &plugin.Service{ConfigPath: cfg, StateDir: state}
	repo := makeCLIBundleFixture(t, "1.0.0")
	if _, err := bundleServiceFromPluginService(s).Unpack(context.Background(), bundle.UnpackRequest{Source: repo, Skills: &bundle.SkillSelection{Include: bundle.StringList{"alpha"}}}); err != nil {
		t.Fatal(err)
	}
	err := executePlugin(s, pluginOptions{request: plugin.Request{Action: "update", Name: "demo-bundle", Track: "release"}, dryRun: true})
	if err == nil || !strings.Contains(err.Error(), "unpacked bundles") {
		t.Fatalf("bundle: %v", err)
	}
}

func TestPluginWizardRejectsStaleUpdateRevision(t *testing.T) {
	cfg, _, state := setupGlobalBundleHome(t, "")
	s := &plugin.Service{ConfigPath: cfg, StateDir: state}
	// Even an empty plan must reject the caller's stale revision before
	// prompting or generating a replacement revision.
	err := pluginWizard(s, pluginOptions{request: plugin.Request{Action: "update", All: true}, revision: "stale"})
	if err == nil || !strings.Contains(err.Error(), "preview again") {
		t.Fatalf("stale interactive update: %v", err)
	}
}

func TestPluginReleaseCheckReportsFailure(t *testing.T) {
	cfg, _, state := setupGlobalBundleHome(t, `plugins:
  version: 2
  packages:
    broken:
      bindings:
        codex: {source: owner/repo, plugin: broken, track: release}
    healthy:
      bindings:
        codex: {source: owner/other, plugin: healthy}
`)
	codex := t.TempDir()
	t.Setenv("CODEX_HOME", codex)
	store, err := json.Marshal([]string{"codex", codex, "", ""})
	if err != nil {
		t.Fatal(err)
	}
	dir := fmt.Sprintf("%x", sha256.Sum256([]byte(cfg)))[:16]
	writeTestFile(t, state, filepath.Join("plugins", dir, "state.json"), fmt.Sprintf(`{
		"version": 1,
		"bindings": {"broken": {"codex": {"applied": {
			"intent":"fixture", "store": %q, "binding": {"id":"broken@fixture","source":"owner/repo","plugin":"broken","track":"release"}
		}}}}
	}`, store))
	t.Setenv("GITHUB_TOKEN", "fixture")
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = updateTestTransport(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("fixture offline")
	})

	for _, withBundle := range []bool{false, true} {
		if withBundle {
			s := &plugin.Service{ConfigPath: cfg, StateDir: state}
			_, err := bundleServiceFromPluginService(s).Unpack(context.Background(), bundle.UnpackRequest{
				Source: makeCLIBundleFixture(t, "1.0.0"),
				Skills: &bundle.SkillSelection{Include: bundle.StringList{"alpha"}},
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, asJSON := range []bool{false, true} {
			args := []string{"check", "-g", "--no-tui"}
			if asJSON {
				args = append(args, "--json")
			}
			var runErr error
			out := captureStdout(t, func() { runErr = cmdPlugin(args) })
			if runErr == nil || !strings.Contains(out, "GitHub release lookup failed") ||
				!strings.Contains(out, "broken") || !strings.Contains(out, "healthy") ||
				strings.Contains(out, "demo-bundle") != withBundle {
				t.Fatalf("%v with bundle=%t: %v\n%s", args, withBundle, runErr, out)
			}
			if asJSON {
				var silent *jsonSilentError
				var report struct {
					plugin.Plan
					Bundles []bundle.CheckResult `json:"bundles"`
				}
				if !errors.As(runErr, &silent) || json.Unmarshal([]byte(out), &report) != nil ||
					len(report.Changes) != 2 || !report.Changes[0].Failed || report.Changes[0].Action != "skip" ||
					(len(report.Bundles) > 0) != withBundle {
					t.Fatalf("expected one complete JSON report: %v\n%s", runErr, out)
				}
			}
		}
	}
}
