package shared

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/sync"
)

func extraMachine(t *testing.T, scope string, tools ...string) (*config.Config, string) {
	t.Helper()
	home := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE"} {
		t.Setenv(key, home)
	}
	for _, key := range []string{"XDG_CONFIG_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(key, filepath.Join(home, key))
	}
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(config.BaseDir(), "config.yaml"))
	cfg := &config.Config{GitRoot: scope, Targets: map[string]config.TargetConfig{}}
	for _, tool := range tools {
		cfg.Targets[tool] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: filepath.Join(home, tool, "skills")}}
	}
	mustExtra(t, cfg.Save())
	mustExtra(t, os.MkdirAll(cfg.EffectiveGitRoot(), 0755))
	return cfg, home
}

func mustExtra(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func writeExtra(t *testing.T, path, text string) {
	t.Helper()
	mustExtra(t, os.MkdirAll(filepath.Dir(path), 0755))
	mustExtra(t, os.WriteFile(path, []byte(text), 0644))
}

func readExtra(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	mustExtra(t, err)
	return string(b)
}

func deliverExtra(t *testing.T, cfg *config.Config) {
	t.Helper()
	for _, e := range cfg.Extras {
		run := RunExtraTargets(cfg, e, resolvedExtra(cfg, e).Source, sync.ExtraRunOptions{ResolvePath: config.ExpandPath})
		if run.SourceMissing {
			t.Fatal("missing fixture source")
		}
		for _, tr := range run.Targets {
			if tr.Err != nil || tr.Result == nil || len(tr.Result.Errors) != 0 {
				t.Fatalf("delivery: %+v, result %#v", tr, tr.Result)
			}
		}
	}
}

func TestSharedExtrasTwoMachines(t *testing.T) {
	a, home := extraMachine(t, "extras", "alpha", "beta")
	a.Extras = []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{
		{Path: filepath.Join(home, "alpha", "rules"), Mode: "copy", Flatten: true, Include: []string{"*.md"}, Exclude: []string{"other.md"}},
		{Path: filepath.Join(home, "beta", "commands")},
	}}}
	mustExtra(t, SaveExtra(a, "", "rules", false))
	raw := readExtra(t, filepath.Join(a.EffectiveGitRoot(), filename))
	if strings.Contains(raw, home) || !strings.Contains(raw, `"tool": "beta"`) {
		t.Fatalf("not portable: %s", raw)
	}
	b, home := extraMachine(t, "extras", "alpha")
	dir := filepath.Join(b.EffectiveGitRoot(), "rules")
	manifest := filepath.Join(b.EffectiveGitRoot(), filename)
	writeExtra(t, manifest, raw)
	for _, name := range []string{"keep.md", "owned.md", "same.md", "other.md", "note.txt"} {
		writeExtra(t, filepath.Join(dir, "sub", name), name)
	}
	target := filepath.Join(home, "alpha", "rules")
	writeExtra(t, filepath.Join(target, "same.md"), "same.md")
	preview := *b
	_, err := Reconcile(&preview, true)
	mustExtra(t, err)
	if len(preview.Extras) != 1 || strings.Contains(readExtra(t, config.ConfigPath()), "rules") {
		t.Fatal("dry-run failed")
	}
	notices, err := Reconcile(b, false)
	mustExtra(t, err)
	if len(b.Extras) != 1 || len(b.Extras[0].Targets) != 1 || !strings.Contains(strings.Join(notices, " "), "beta") {
		t.Fatalf("wrong resolution: %+v %v", b.Extras, notices)
	}
	deliverExtra(t, b)
	if entries, err := os.ReadDir(target); err != nil || len(entries) != 3 {
		t.Fatalf("filter/flatten: %v, %v", entries, err)
	}
	writeExtra(t, filepath.Join(target, "keep.md"), "edited")
	writeExtra(t, filepath.Join(dir, "sub", "owned.md"), "updated")
	deliverExtra(t, b)
	if readExtra(t, filepath.Join(target, "owned.md")) != "updated" {
		t.Fatal("owned copy did not update")
	}
	b.Extras[0].Targets[0].Exclude = append(b.Extras[0].Targets[0].Exclude, "other2.md")
	mustExtra(t, SaveExtra(b, "rules", "rules", false))
	if raw := readExtra(t, manifest); !strings.Contains(raw, `"tool": "beta"`) || !strings.Contains(raw, "other2.md") {
		t.Fatal("edit lost absent tool")
	}
	b.Targets["beta"] = config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: filepath.Join(home, "beta", "skills")}}
	mustExtra(t, b.Save())
	_, err = Reconcile(b, false)
	mustExtra(t, err)
	if len(b.Extras[0].Targets) != 2 {
		t.Fatal("newly configured tool skipped")
	}
	deliverExtra(t, b)
	betaFile := filepath.Join(home, "beta", "commands", "sub", "keep.md")
	if readExtra(t, betaFile) != "keep.md" || sync.CanCreateFileLink() && !sync.LinksTo(betaFile, filepath.Join(dir, "sub", "keep.md")) {
		t.Fatal("newly configured tool did not receive content")
	}
	mustExtra(t, os.Rename(dir, dir+"-removed"))
	writeExtra(t, manifest, `{"version":1}`)
	_, err = Reconcile(b, true)
	mustExtra(t, err)
	if readExtra(t, filepath.Join(target, "owned.md")) != "updated" {
		t.Fatal("preview detached file")
	}
	_, err = Reconcile(b, false)
	mustExtra(t, err)
	if len(b.Extras) != 0 {
		t.Fatal("removed extra remained")
	}
	for _, path := range []string{filepath.Join(target, "owned.md"), filepath.Join(home, "beta", "commands", "sub", "keep.md")} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Errorf("stale delivery %s", path)
		}
	}
	if readExtra(t, filepath.Join(target, "keep.md")) != "edited" || readExtra(t, filepath.Join(target, "same.md")) != "same.md" {
		t.Fatal("lost user's files")
	}
}

func TestSharedExtrasHomeAndAgentsSource(t *testing.T) {
	a, home := extraMachine(t, "root", "alpha")
	a.Extras = []config.ExtraConfig{{Name: "instructions", Source: filepath.Join(a.EffectiveGitRoot(), "agents", "notes"), File: "AGENTS.md", Targets: []config.ExtraTargetConfig{
		{Path: filepath.Join(home, "alpha"), As: "CLAUDE.md", Mode: "import"},
		{Path: filepath.Join(home, ".config", "herdr", "ssh"), Mode: "append"},
	}}}
	mustExtra(t, SaveExtra(a, "", "instructions", false))
	raw := readExtra(t, filepath.Join(a.EffectiveGitRoot(), filename))
	b, home := extraMachine(t, "root", "alpha")
	writeExtra(t, filepath.Join(b.EffectiveGitRoot(), filename), raw)
	source := filepath.Join(b.EffectiveGitRoot(), "agents", "notes", "AGENTS.md")
	writeExtra(t, source, "shared")
	target := filepath.Join(home, ".config", "herdr", "ssh", "AGENTS.md")
	tool := filepath.Join(home, "alpha", "CLAUDE.md")
	for _, path := range []string{target, tool} {
		writeExtra(t, path, "local\n")
	}
	_, err := Reconcile(b, false)
	mustExtra(t, err)
	if len(b.Extras) > 0 {
		t.Fatal("unapproved home write")
	}
	_, err = Change(b, "review", "extras", "instructions", func(raw json.RawMessage) (bool, error) { return true, nil })
	mustExtra(t, err)
	_, err = Reconcile(b, false)
	mustExtra(t, err)
	deliverExtra(t, b)
	if !strings.Contains(readExtra(t, target), "shared") || !strings.Contains(readExtra(t, tool), "@") {
		t.Fatal("missing managed block/import")
	}
	_, err = Change(b, "disable", "extras", "instructions", nil)
	mustExtra(t, err)
	mustExtra(t, os.Remove(source))
	_, err = Reconcile(b, false)
	mustExtra(t, err)
	if len(b.Extras) != 0 {
		t.Fatal("off extra active")
	}
	for _, path := range []string{target, tool} {
		if strings.TrimSpace(readExtra(t, path)) != "local" {
			t.Errorf("did not detach %s", path)
		}
	}
}

func TestSharedExtrasLocalAndExisting(t *testing.T) {
	cfg, home := extraMachine(t, "extras", "alpha")
	cfg.Extras = []config.ExtraConfig{{Name: "local", Targets: []config.ExtraTargetConfig{{Path: filepath.Join(home, "alpha", "rules")}}}}
	mustExtra(t, SaveExtra(cfg, "", "local", true))
	cfg.Extras[0].Targets[0].Mode = "copy"
	mustExtra(t, SaveExtra(cfg, "local", "local", false))
	path := filepath.Join(cfg.EffectiveGitRoot(), filename)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("local edit published: %v", err)
	}
	_, err := Change(cfg, "publish", "extras", "local", nil)
	mustExtra(t, err)
	cfg.Extras[0].Targets[0].Mode = "merge"
	mustExtra(t, cfg.Save())
	writeExtra(t, path, `{"version":1}`)
	_, err = Reconcile(cfg, false)
	mustExtra(t, err)
	if len(cfg.Extras) != 1 || cfg.Extras[0].Targets[0].Mode != "merge" {
		t.Fatal("overrode local edit")
	}
}

func TestSharedExtrasUntrusted(t *testing.T) {
	cfg, home := extraMachine(t, "extras", "alpha")
	for _, raw := range []string{
		`{"source":"../private","targets":[]}`,
		`{"source":"rules","targets":[{"tool":"missing","path":"../outside"}]}`,
		`{"source":"rules","targets":[{"tool":"alpha","path":"C:\\private"}]}`,
		`{"source":"rules","targets":[{"path":"/outside"}]}`,
		`{"source":"rules","file":"a","targets":[{"path":"rules","as":"../local"}]}`,
		`{"source":"rules","targets":[{"path":"rules","extension":"evil"}]}`,
	} {
		if _, _, err := decodeExtra(cfg, "rules", json.RawMessage(raw)); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
	outside := t.TempDir()
	for _, link := range []string{filepath.Join(home, "alpha"), filepath.Join(home, "alpha", "rules"), filepath.Join(cfg.EffectiveGitRoot(), "rules", "sub", "link")} {
		mustExtra(t, os.MkdirAll(filepath.Dir(link), 0755))
		if err := os.Symlink(outside, link); err != nil {
			t.Skip(err)
		}
		writeExtra(t, filepath.Join(cfg.EffectiveGitRoot(), filename), `{"version":1,"extras":{"rules":{"source":"rules","targets":[{"tool":"alpha","path":"rules"}]}}}`)
		if _, err := Reconcile(cfg, false); err == nil {
			t.Fatalf("followed %s", link)
		}
		mustExtra(t, os.Remove(link))
	}
}

func TestSharedExtrasRenamePreservesOwnership(t *testing.T) {
	a, home := extraMachine(t, "extras", "alpha")
	a.Extras = []config.ExtraConfig{{Name: "old", Targets: []config.ExtraTargetConfig{{Path: filepath.Join(home, "alpha", "rules"), Mode: "copy"}, {Path: filepath.Join(home, "alpha", "commands")}}}}
	mustExtra(t, SaveExtra(a, "", "old", false))
	path := filepath.Join(a.EffectiveGitRoot(), filename)
	first := readExtra(t, path)
	a.Extras[0].Source = filepath.Join(a.EffectiveGitRoot(), "old")
	a.Extras[0].Name = "new"
	mustExtra(t, SaveExtra(a, "old", "new", false))
	renamed := readExtra(t, path)
	b, home := extraMachine(t, "extras", "alpha")
	path = filepath.Join(b.EffectiveGitRoot(), filename)
	for _, file := range []string{"changed", "stable"} {
		writeExtra(t, filepath.Join(b.EffectiveGitRoot(), "old", file), "body")
	}
	changed := filepath.Join(home, "alpha", "rules", "changed")
	for _, raw := range []string{first, renamed} {
		writeExtra(t, path, raw)
		_, err := Reconcile(b, false)
		mustExtra(t, err)
		deliverExtra(t, b)
		if raw == first {
			writeExtra(t, changed, "local")
		}
	}
	if len(b.Extras) != 1 || b.Extras[0].Name != "new" {
		t.Fatal("rename missed")
	}
	for _, dir := range []string{"rules", "commands"} {
		if readExtra(t, filepath.Join(home, "alpha", dir, "stable")) != "body" {
			t.Fatalf("missing %s delivery after rename", dir)
		}
	}
	writeExtra(t, path, `{"version":1}`)
	_, err := Reconcile(b, false)
	mustExtra(t, err)
	if readExtra(t, changed) != "local" {
		t.Fatal("lost edited copy")
	}
	for _, dir := range []string{"rules", "commands"} {
		if _, err := os.Lstat(filepath.Join(home, "alpha", dir, "stable")); !os.IsNotExist(err) {
			t.Errorf("left %s delivery after rename", dir)
		}
	}
}

func TestSharedExtrasRejectChangedToolResolution(t *testing.T) {
	for _, removing := range []bool{false, true} {
		cfg, home := extraMachine(t, "extras", "alpha")
		beta := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: filepath.Join(home, "beta", "skills")}}
		if removing {
			cfg.Targets["beta"] = beta
			mustExtra(t, cfg.Save())
		}
		path := filepath.Join(cfg.EffectiveGitRoot(), filename)
		raw := `{"version":1,"extras":{"rules":{"source":"rules","targets":[{"tool":"alpha","path":"rules"},{"tool":"beta","path":"rules"}]}}}`
		writeExtra(t, path, raw)
		_, err := Reconcile(cfg, false)
		mustExtra(t, err)
		name := "rules"
		if removing {
			delete(cfg.Targets, "beta")
			name = "renamed"
		} else {
			cfg.Targets["beta"] = beta
		}
		mustExtra(t, cfg.Save())
		cfg.Extras[0].Name = name
		cfg.Extras[0].Targets[0].Mode = "copy"
		if err := SaveExtra(cfg, "rules", name, false); err == nil || !strings.Contains(err.Error(), "sync first") || readExtra(t, path) != raw {
			t.Fatalf("stale tool mapping (removing=%v): %v", removing, err)
		}
	}
}

func TestSharedExtrasChangeDirectoryMode(t *testing.T) {
	for _, edited := range []bool{false, true} {
		cfg, home := extraMachine(t, "extras", "alpha")
		src := filepath.Join(cfg.EffectiveGitRoot(), "rules")
		dest := filepath.Join(home, "alpha", "rules")
		path := filepath.Join(cfg.EffectiveGitRoot(), filename)
		// Visit the owned sub/a.md before the edited file so a partial deletion fails the test.
		a, z := filepath.Join(dest, "sub", "a.md"), filepath.Join(dest, "z.md")
		writeExtra(t, filepath.Join(src, "sub", "a.md"), "first")
		writeExtra(t, filepath.Join(src, "z.md"), "second")
		remote := func(mode string) {
			writeExtra(t, path, `{"version":1,"extras":{"rules":{"source":"rules","targets":[{"tool":"alpha","path":"rules","mode":"`+mode+`"}]}}}`)
			_, err := Reconcile(cfg, false)
			mustExtra(t, err)
		}
		run := func(dry, force bool) sync.ExtraTargetRun {
			return RunExtraTargets(cfg, cfg.Extras[0], src, sync.ExtraRunOptions{ResolvePath: config.ExpandPath, DryRun: dry, Force: force}).Targets[0]
		}
		remote("copy")
		deliverExtra(t, cfg)
		want := "second"
		if edited {
			want = "edited"
			writeExtra(t, z, want)
		}
		remote("symlink")
		for _, dry := range []bool{true, false} {
			tr := run(dry, false)
			if tr.Err != nil || tr.Result.Skipped != 1 || sync.LinksTo(dest, src) || readExtra(t, a) != "first" || readExtra(t, z) != want {
				t.Fatalf("unforced switch changed delivery (dry=%t): %+v", dry, tr)
			}
			tr = run(dry, true)
			if edited {
				if tr.Err == nil || !strings.Contains(tr.Err.Error(), "z.md") || readExtra(t, a) != "first" || readExtra(t, z) != want {
					t.Fatalf("failed to preserve mixed folder: %+v", tr)
				}
			} else if tr.Err != nil || tr.Result.Synced != 1 || sync.LinksTo(dest, src) == dry {
				t.Fatalf("forced switch (dry=%t): %+v", dry, tr)
			}
		}
		if edited {
			writeExtra(t, path, `{"version":1}`)
			_, err := Reconcile(cfg, false)
			mustExtra(t, err)
			if _, err := os.Lstat(a); !os.IsNotExist(err) || readExtra(t, z) != want {
				t.Fatal("withdrawal after skipped switch lost ownership")
			}
			continue
		}
		cfg.Extras[0].Targets[0].Mode = "copy"
		mustExtra(t, SaveExtra(cfg, "rules", "rules", false))
		for _, dry := range []bool{true, false} {
			tr := run(dry, false)
			if tr.Err != nil || tr.Result.Synced != 2 || sync.LinksTo(dest, src) != dry || readExtra(t, a) != "first" || readExtra(t, z) != want {
				t.Fatalf("return to copy mode (dry=%t): %+v, %+v", dry, tr, tr.Result)
			}
		}
	}
}

func TestSharedExtrasRepublishSourceLinks(t *testing.T) {
	for _, file := range []string{"", "rule.md"} {
		t.Run("link-"+file, func(t *testing.T) {
			if file != "" && !sync.CanCreateFileLink() {
				t.Skip("file links unavailable")
			}
			cfg, home := extraMachine(t, "extras", "alpha")
			dest := filepath.Join(home, "alpha", "rules")
			old, next := filepath.Join(cfg.EffectiveGitRoot(), "old"), filepath.Join(cfg.EffectiveGitRoot(), "new")
			for _, src := range []string{old, next} {
				writeExtra(t, filepath.Join(src, "rule.md"), filepath.Base(src))
			}
			cfg.Extras = []config.ExtraConfig{{Name: "rules", Source: old, File: file, Targets: []config.ExtraTargetConfig{{Path: dest, Mode: "symlink"}}}}
			mustExtra(t, SaveExtra(cfg, "", "rules", false))
			deliverExtra(t, cfg)
			link := filepath.Join(dest, file)
			if !sync.LinksTo(link, filepath.Join(old, file)) {
				t.Fatal("initial link missing")
			}
			cfg.Extras[0].Source = next
			mustExtra(t, SaveExtra(cfg, "rules", "rules", false))
			_, err := Reconcile(cfg, false)
			mustExtra(t, err)
			deliverExtra(t, cfg)
			if !sync.LinksTo(link, filepath.Join(next, file)) || readExtra(t, filepath.Join(dest, "rule.md")) != "new" {
				t.Fatal("old link still active after republishing")
			}
			cfg.Extras[0].Source = old
			mustExtra(t, SaveExtra(cfg, "rules", "rules", false))
			mustExtra(t, os.Remove(link))
			foreign := filepath.Join(home, "local")
			writeExtra(t, filepath.Join(foreign, "rule.md"), "local")
			_, err = sync.SyncExtraTarget(cfg.Extras[0], cfg.Extras[0].Targets[0], foreign, dest, "symlink", nil, sync.ExtraSyncOptions{})
			mustExtra(t, err)
			if _, err := Reconcile(cfg, false); err == nil || !strings.Contains(err.Error(), "refusing linked shared target") || !sync.LinksTo(link, filepath.Join(foreign, file)) {
				t.Fatalf("foreign replacement not protected: %v", err)
			}
		})
	}
}

func TestSharedExtrasCaseOnlyRename(t *testing.T) {
	for _, scope := range []string{"", "rules", "Rules"} {
		t.Run("selected-"+scope, func(t *testing.T) {
			cfg, home := extraMachine(t, "extras", "alpha")
			path := filepath.Join(cfg.EffectiveGitRoot(), filename)
			for _, file := range []string{"stable", "changed"} {
				writeExtra(t, filepath.Join(cfg.EffectiveGitRoot(), "src", file), "body")
			}
			dest := filepath.Join(home, "alpha", "rules")
			local := filepath.Join(dest, "changed")
			for i, name := range []string{"rules", "Rules", "rules"} {
				writeExtra(t, path, `{"version":1,"extras":{"`+name+`":{"source":"src","targets":[{"tool":"alpha","path":"rules","mode":"copy"}]}}}`)
				selected := scope
				if i == 0 {
					selected = ""
				}
				notes, current, err := ReconcileExtra(cfg, false, selected)
				mustExtra(t, err)
				if len(cfg.Extras) != 1 || cfg.Extras[0].Name != name || selected != "" && current != name {
					t.Fatalf("rename to %s missed: %+v %v", name, cfg.Extras, notes)
				}
				deliverExtra(t, cfg)
				if i == 0 {
					writeExtra(t, local, "edited")
				}
				if readExtra(t, local) != "edited" || readExtra(t, filepath.Join(dest, "stable")) != "body" {
					t.Fatal("rename lost edits or delivery")
				}
			}
			writeExtra(t, path, `{"version":1}`)
			_, err := Reconcile(cfg, false)
			mustExtra(t, err)
			if _, err := os.Lstat(filepath.Join(dest, "stable")); !os.IsNotExist(err) || readExtra(t, local) != "edited" {
				t.Fatal("lost receipts on rename")
			}
		})
	}
}

func TestSharedExtrasRepublishSourceMerge(t *testing.T) {
	cfg, home := extraMachine(t, "extras", "alpha")
	old, next := filepath.Join(cfg.EffectiveGitRoot(), "old"), filepath.Join(cfg.EffectiveGitRoot(), "new")
	dest := filepath.Join(home, "alpha", "rules")
	writeExtra(t, filepath.Join(old, "stable"), "before")
	writeExtra(t, filepath.Join(old, "removed"), "old")
	writeExtra(t, filepath.Join(next, "stable"), "after")
	cfg.Extras = []config.ExtraConfig{{Name: "rules", Source: old, Targets: []config.ExtraTargetConfig{{Path: dest}}}}
	mustExtra(t, SaveExtra(cfg, "", "rules", false))
	deliverExtra(t, cfg)
	if readExtra(t, filepath.Join(dest, "removed")) != "old" {
		t.Fatal("missing initial delivery")
	}
	writeExtra(t, filepath.Join(dest, "local"), "mine")
	cfg.Extras[0].Source = next
	mustExtra(t, SaveExtra(cfg, "rules", "rules", false))
	_, err := Reconcile(cfg, false)
	mustExtra(t, err)
	deliverExtra(t, cfg)
	if _, err := os.Lstat(filepath.Join(dest, "removed")); !os.IsNotExist(err) || readExtra(t, filepath.Join(dest, "stable")) != "after" || readExtra(t, filepath.Join(dest, "local")) != "mine" {
		t.Fatal("stale merge delivery after source change")
	}
}
