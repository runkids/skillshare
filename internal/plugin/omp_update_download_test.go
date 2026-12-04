package plugin

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// gitDropsDownloads puts a git on PATH that counts every clone and fetch and fails them,
// the way a dropped network does, once the count passes the number drop() records; the
// count starts when drop is called. Other git commands run the real git.
func gitDropsDownloads(t *testing.T) (drop func(after int), count func() int) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the git stand-in is a shell script")
	}
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not found")
	}
	dir := t.TempDir()
	log, limit := filepath.Join(dir, "downloads"), filepath.Join(dir, "limit")
	script := fmt.Sprintf(`#!/bin/sh
case " $* " in
*" clone "*|*" fetch "*)
	echo >> %[1]q
	if [ -e %[2]q ] && [ "$(wc -l < %[1]q)" -gt "$(cat %[2]q)" ]; then
		echo "fatal: unable to access the source: network is down" >&2; exit 128
	fi ;;
esac
exec %[3]q "$@"
`, log, limit, real)
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	count = func() int {
		raw, _ := os.ReadFile(log)
		return strings.Count(string(raw), "\n")
	}
	return func(after int) {
		if err := os.WriteFile(limit, []byte(fmt.Sprint(count()+after)), 0o644); err != nil {
			t.Fatal(err)
		}
	}, count
}

// ompGitConfigs is the git config each test's ompGitSource calls add their URL rewrites to.
var ompGitConfigs = map[*testing.T]string{}

// ompGitSource is a Git repository for module that git fetches from url, an HTTPS URL it
// rewrites to the local copy, so every download goes through git. commit records an edit.
func ompGitSource(t *testing.T, module, url string) (commit func(file, content string)) {
	t.Helper()
	src := ompReplacementSource(t, module)
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid"}, args...)...)
		cmd.Dir = src
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", args, out, err)
		}
	}
	git("init", "-q", "-b", "main")
	git("add", ".")
	git("commit", "-q", "-m", "one")
	cfg, ok := ompGitConfigs[t]
	if !ok {
		cfg = filepath.Join(t.TempDir(), "gitconfig")
		t.Setenv("GIT_CONFIG_GLOBAL", cfg)
		ompGitConfigs[t] = cfg
		t.Cleanup(func() { delete(ompGitConfigs, t) })
	}
	f, err := os.OpenFile(cfg, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := fmt.Fprintf(f, "[url \"file://%s\"]\n  insteadOf = %s\n", src, url); err != nil {
		t.Fatal(err)
	}
	return func(file, content string) {
		t.Helper()
		writeFile(t, src, file, content)
		git("commit", "-q", "-am", "edit")
	}
}

// ompGitFixture is ompSourceChangeFixture with a remote Git source, from ompGitSource.
func ompGitFixture(t *testing.T) (s *Service, root string, old Binding, commit func(file, content string)) {
	t.Helper()
	url := "https://fixture.invalid/omp-demo.git"
	commit = ompGitSource(t, "demo-runtime", url)
	s, root, install, emulate := ompFake(t, false)
	applyPluginRequest(t, s, Request{Action: "add", Source: url, Targets: []string{"omp"}})
	old = hostPackages(t, s)["demo"].Bindings["omp"]
	install(old.ID, s.snapshotPath(old, "omp"), "")
	emulate()
	return s, root, old, commit
}

// Issue #1167: an OMP update downloads the new version before it removes this scope's
// registration, so a download that fails leaves the old install as it was.
func TestOMPUpdateDownloadsBeforeRemoving(t *testing.T) {
	for _, all := range []bool{false, true} {
		t.Run(fmt.Sprintf("all=%t", all), func(t *testing.T) {
			s, root, old, commit := ompGitFixture(t)
			commit("skills/demo/SKILL.md", "---\nname: demo\ndescription: Demo\n---\nUpdated")
			drop, count := gitDropsDownloads(t)
			r := Request{Action: "update", Name: "demo", All: all}
			if all {
				r.Name = ""
			}
			before := count()
			p, err := s.Preview(context.Background(), r)
			if err != nil {
				t.Fatal(err)
			}
			// The network drops once Apply has previewed again, before it downloads.
			drop(count() - before)
			result, err := s.Apply(context.Background(), r, p.Revision)
			if err == nil || !strings.Contains(err.Error(), "download plugin source") {
				t.Errorf("Apply error = %v; want the download failure", err)
			}
			for _, o := range result.Results {
				if o.Status != "failed" {
					t.Errorf("outcome %+v; want only the failed update", o)
				}
			}
			if reg := readJSON(t, filepath.Join(root, "installed_plugins.json")); reg["plugins"].(map[string]any)[old.ID] == nil {
				t.Errorf("old registration removed: %v", reg)
			}
			if b := hostPackages(t, s)["demo"].Bindings["omp"]; b.ID != old.ID || b.Pending != "" {
				t.Errorf("binding changed: %+v", b)
			}
		})
	}
}

// A changed source is downloaded before the old source's registration is removed too, by
// sync and by update.
func TestOMPSourceChangeDownloadsBeforeRemoving(t *testing.T) {
	for _, action := range []string{"sync", "update"} {
		t.Run(action, func(t *testing.T) {
			s, root, old, _ := ompGitFixture(t)
			url := "https://fixture.invalid/omp-other.git"
			ompGitSource(t, "demo-runtime", url)
			receiveOMPSource(t, s, url)
			drop, count := gitDropsDownloads(t)
			r := Request{Action: action, Name: "demo"}
			before := count()
			p, err := s.Preview(context.Background(), r)
			if err != nil || len(p.Changes) != 2 || p.Changes[0].Action != "remove" {
				t.Fatalf("source change is not a removal and an install: %+v %v", p, err)
			}
			drop(count() - before)
			if _, err := s.Apply(context.Background(), r, p.Revision); err == nil || !strings.Contains(err.Error(), "download plugin source") {
				t.Errorf("Apply error = %v; want the download failure", err)
			}
			if reg := readJSON(t, filepath.Join(root, "installed_plugins.json")); reg["plugins"].(map[string]any)[old.ID] == nil {
				t.Errorf("old registration removed: %v", reg)
			}
			if b := hostPackages(t, s)["demo"].Bindings["omp"]; b.ID != old.ID || b.Pending != "" {
				t.Errorf("binding changed: %+v", b)
			}
		})
	}
}

// Managing an OMP import with its shared source downloads that source before it removes
// the import.
func TestOMPManageDownloadsBeforeRemoving(t *testing.T) {
	url := "https://fixture.invalid/omp-demo.git"
	ompGitSource(t, "demo-runtime", url)
	s, root, install, emulate := ompFake(t, false)
	snapshot := t.TempDir()
	if err := os.CopyFS(filepath.Join(snapshot, "content"), os.DirFS(ompReplacementSource(t, "demo-runtime"))); err != nil {
		t.Fatal(err)
	}
	install("demo@team", snapshot, "")
	emulate()
	writePluginFile(t, filepath.Dir(s.ConfigPath), filepath.Base(s.ConfigPath), "plugins:\n  version: 2\n  packages:\n    review:\n      source: "+url+"\n      plugin: demo\n      bindings:\n        omp: {imported: true, sync: true}\n")
	applyPluginRequest(t, s, Request{Action: "import", From: "omp", Plugin: "demo@team", Name: "review"})
	drop, count := gitDropsDownloads(t)
	r := Request{Action: "manage", Name: "review", Targets: []string{"omp"}}
	before := count()
	p, err := s.Preview(context.Background(), r)
	if err != nil || len(p.Changes) != 2 || p.Changes[0].Action != "remove" {
		t.Fatalf("manage is not a removal and an install: %+v %v", p, err)
	}
	drop(count() - before)
	if _, err := s.Apply(context.Background(), r, p.Revision); err == nil || !strings.Contains(err.Error(), "download plugin source") {
		t.Errorf("Apply error = %v; want the download failure", err)
	}
	if reg := readJSON(t, filepath.Join(root, "installed_plugins.json")); reg["plugins"].(map[string]any)["demo@team"] == nil {
		t.Errorf("import removed: %v", reg)
	}
}

// The download that runs before the removal is the one the install uses: once it is
// done, losing the network does not stop the refresh.
func TestOMPUpdateDownloadsOnce(t *testing.T) {
	s, _, old, commit := ompGitFixture(t)
	commit("skills/demo/SKILL.md", "---\nname: demo\ndescription: Demo\n---\nUpdated")
	drop, count := gitDropsDownloads(t)
	r := Request{Action: "update", All: true}
	before := count()
	p, err := s.Preview(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	// One download of the reviewed commit: a clone, then a fetch of that commit.
	drop(count() - before + 2)
	if result, err := s.Apply(context.Background(), r, p.Revision); err != nil {
		t.Fatalf("refresh downloaded again: %+v %v", result, err)
	}
	if b := hostPackages(t, s)["demo"].Bindings["omp"]; b.ID == old.ID || b.Pending != "" {
		t.Errorf("refresh did not finish: %+v", b)
	}
}

// A download left at the new identity by an earlier attempt is replaced, not kept as a
// backup the install would refuse to run over.
func TestOMPUpdateReplacesAnEarlierDownload(t *testing.T) {
	s, _, old, commit := ompGitFixture(t)
	commit("skills/demo/SKILL.md", "---\nname: demo\ndescription: Demo\n---\nUpdated")
	r := Request{Action: "update", Name: "demo"}
	p, err := s.Preview(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	// An earlier update downloaded this version, then its removal failed.
	if _, err := s.materialize(context.Background(), p.Changes[1].Binding, "omp"); err != nil {
		t.Fatal(err)
	}
	commit("skills/demo/SKILL.md", "---\nname: demo\ndescription: Demo\n---\nUpdated again")
	p, err = s.Preview(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	if result, err := s.Apply(context.Background(), r, p.Revision); err != nil {
		t.Fatalf("refresh failed over an earlier download: %+v %v", result, err)
	}
	if b := hostPackages(t, s)["demo"].Bindings["omp"]; b.ID == old.ID || b.Pending != "" {
		t.Errorf("refresh did not finish: %+v", b)
	}
}

// Issue #1167: a refresh that removed the old registration and then failed to install
// leaves the install pending; the next update finishes it.
func TestOMPUpdateFinishesRefreshLeftHalfDone(t *testing.T) {
	s, _, old, commit := ompGitFixture(t)
	commit("skills/demo/SKILL.md", "---\nname: demo\ndescription: Demo\n---\nUpdated")
	run := s.Run
	failInstall := true
	s.Run = func(ctx context.Context, dir string, env []string, bin string, args ...string) ([]byte, error) {
		if failInstall && bin == "omp" && len(args) > 1 && args[1] == "install" && !slices.Contains(args, "--help") {
			return nil, fmt.Errorf("omp install failed")
		}
		return run(ctx, dir, env, bin, args...)
	}
	r := Request{Action: "update", All: true}
	p, err := s.Preview(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Apply(context.Background(), r, p.Revision); err == nil {
		t.Fatal("first update did not fail")
	}
	if b := hostPackages(t, s)["demo"].Bindings["omp"]; b.Pending != "install" {
		t.Fatalf("want an install left pending: %+v", b)
	}

	failInstall = false
	p, err = s.Preview(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	if result, err := s.Apply(context.Background(), r, p.Revision); err != nil {
		t.Fatalf("next update did not finish the refresh: %+v %v", result, err)
	}
	if b := hostPackages(t, s)["demo"].Bindings["omp"]; b.ID == old.ID || b.Pending != "" {
		t.Errorf("refresh not finished: %+v", b)
	}
}

// Issue #1167: when a source can't be read again as the update applies, the result names
// that failure instead of only asking for a new preview.
func TestPluginUpdateNamesSourceLostAfterPreview(t *testing.T) {
	s, _, _, commit := ompGitFixture(t)
	commit("skills/demo/SKILL.md", "---\nname: demo\ndescription: Demo\n---\nUpdated")
	drop, _ := gitDropsDownloads(t)
	r := Request{Action: "update", All: true}
	p, err := s.Preview(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	drop(0)
	_, err = s.Apply(context.Background(), r, p.Revision)
	if err == nil || !strings.Contains(err.Error(), "demo (omp): download plugin source") {
		t.Fatalf("Apply error = %v; want the download failure named", err)
	}
}
