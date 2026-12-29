package plugin

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/trash"
)

// staleCopy writes a copy the way materialize leaves it, for a target nothing installed.
func staleCopy(t *testing.T, s *Service, target string) CopyEntry {
	t.Helper()
	b := Binding{Source: "https://example.test/demo", Plugin: "demo", ID: "demo@skillshare-demo-0123456789abcdef"}
	path := s.snapshotPath(b, target)
	writeFile(t, path, "content/skills/demo/SKILL.md", "Hello")
	writeFile(t, path, ".claude-plugin/marketplace.json", "{}")
	writeFile(t, path, ".agents/plugins/marketplace.json", "{}")
	writeFile(t, path, ".skillshare-owner", b.Source+"\n"+b.Plugin)
	digest, err := treeDigest(filepath.Join(path, "content"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, ".skillshare-digest", digest)
	return CopyEntry{Name: filepath.Base(path), Path: path}
}

func writeCopyState(t *testing.T, e CopyEntry, target string, b Binding) {
	t.Helper()
	writeCopyBinding(t, e, target, b.Plugin, localBinding{Applied: copyReceipt(target, b)})
}

func copyReceipt(target string, b Binding) *receipt {
	return &receipt{Intent: "x", Store: `["` + target + `","","",""]`, Binding: b}
}

func writeCopyBinding(t *testing.T, e CopyEntry, target, name string, local localBinding) {
	t.Helper()
	raw, err := json.Marshal(localState{Version: 1, Bindings: map[string]map[string]localBinding{
		name: {target: local},
	}})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Dir(e.Path), "state.json", string(raw))
}

func copiesService(t *testing.T) (*Service, string) {
	t.Helper()
	for _, name := range []string{"CLAUDE_CONFIG_DIR", "CODEX_HOME", "PI_CODING_AGENT_DIR", "PI_CONFIG_DIR", "OPENCODE_CONFIG", "OPENCODE_CONFIG_DIR", "OPENCODE_CONFIG_CONTENT", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME"} {
		t.Setenv(name, "")
	}
	s := (&fakeAgents{version: "1.0.0"}).service(t)
	return s, os.Getenv("HOME")
}

func TestPruneCopiesMovesOnlyUnusedCopiesToTheTrash(t *testing.T) {
	s, home := copiesService(t)
	s.StateDir = filepath.Join(home, ".local", "state", "skillshare")
	applyPluginRequest(t, s, Request{Action: "add", Source: fixture(t), Targets: []string{"claude"}})
	old := staleCopy(t, s, "claude")
	trashBase := filepath.Join(home, "trash")

	preview, err := s.PruneCopies(context.Background(), trashBase, true, nil)
	if err != nil || len(preview.Removed) != 1 || preview.Removed[0].Name != old.Name || preview.Bytes == 0 {
		t.Fatalf("preview: %+v %v", preview, err)
	}
	if len(preview.Kept) != 1 || preview.Kept[0].Reason != CopyInUse {
		t.Fatalf("installed copy: %+v", preview.Kept)
	}
	if plainDir(old.Path) != nil {
		t.Fatal("the preview moved a copy")
	}
	// A copy the preview did not show stays.
	if r, err := s.PruneCopies(context.Background(), trashBase, false, []string{"skillshare-ffffffffffffffff"}); err != nil || len(r.Removed) != 0 || plainDir(old.Path) != nil {
		t.Fatalf("copy outside the preview: %+v %v", r, err)
	}
	if r, err := s.PruneCopies(context.Background(), trashBase, false, []string{old.Name}); err != nil || len(r.Removed) != 1 {
		t.Fatalf("prune: %+v %v", r, err)
	}
	if plainDir(old.Path) == nil || plainDir(preview.Kept[0].Path) != nil {
		t.Fatal("wrong copy moved")
	}

	entries := trash.List(trashBase)
	if len(entries) != 1 || !trash.IsPluginCopy(entries[0].Name) {
		t.Fatalf("trash: %+v", entries)
	}
	if err := trash.Restore(&entries[0], filepath.Join(home, "source")); err != nil {
		t.Fatal(err)
	}
	if !copyUnchanged(old.Path) {
		t.Fatal("restore did not put the copy back")
	}
	if _, err := os.Lstat(filepath.Join(home, "source")); !os.IsNotExist(err) {
		t.Fatal("restore wrote to the skills source")
	}
}

func TestPruneCopiesKeepsWhatMayBeUsed(t *testing.T) {
	names := func(e CopyEntry) string { return `{"x":"` + filepath.ToSlash(e.Path) + `/content"}` }
	for name, tc := range map[string]struct {
		target, reason string
		setup          func(t *testing.T, s *Service, home string, e CopyEntry)
	}{
		"claude marketplace": {"claude", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".claude/plugins/known_marketplaces.json", names(e))
		}},
		"claude enabled plugin": {"claude", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".claude/settings.json", `{"enabledPlugins":{"demo@`+e.Name+`":true}}`)
		}},
		"claude folder no account names": {"claude", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".claude-work/plugins/installed_plugins.json", names(e))
		}},
		"claude account elsewhere": {"claude", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			s.Accounts = map[string]Account{"work": {Agent: "claude", Dir: filepath.Join(home, "elsewhere")}}
			writeFile(t, home, "elsewhere/plugins/known_marketplaces.json", names(e))
		}},
		"codex config": {"codex", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".codex/config.toml", "[plugins.\"demo@"+e.Name+"\"]\nenabled = true\n")
		}},
		"pi package": {"pi", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".pi/agent/settings.json", names(e))
		}},
		"opencode plugin": {"opencode", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".config/opencode/opencode.jsonc", names(e))
		}},
		"opencode folder in the home folder": {"opencode", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".opencode/opencode.json", names(e))
		}},
		"opencode inline config": {"opencode", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			t.Setenv("OPENCODE_CONFIG_CONTENT", names(e))
		}},
		"omp marketplace": {"omp", CopyOMP, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".omp/marketplaces.json", names(e))
		}},
		"omp cache": {"omp", CopyOMP, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".omp/plugins/cache/plugins/"+e.Name+"___demo___1.0.0/package.json", "{}")
		}},
		"omp profile": {"omp", CopyOMP, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".omp/profiles/work/plugins/installed_plugins.json", names(e))
		}},
		"project settings": {"claude", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			s.ProjectRoot = filepath.Join(home, "project")
			writeFile(t, s.ProjectRoot, ".claude/settings.json", names(e))
		}},
		"pi override in a project the config lists": {"pi", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			s.ProjectRoots = []string{filepath.Join(home, "gone"), filepath.Join(home, "project")}
			writeFile(t, home, "project/.pi/settings.json", `{"packages":[{"source":"../../state/`+e.Name+`/content","autoload":false}]}`)
		}},
		"opencode settings of this project": {"opencode", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			s.ProjectRoot = filepath.Join(home, "project")
			writeFile(t, s.ProjectRoot, ".opencode/opencode.json", names(e))
		}},
		"omp settings of this project": {"omp", CopyOMP, func(t *testing.T, s *Service, home string, e CopyEntry) {
			s.ProjectRoot = filepath.Join(home, "project")
			writeFile(t, s.ProjectRoot, ".omp/plugins/installed_plugins.json", names(e))
		}},
		"pi folder a variable names": {"pi", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			t.Setenv("PI_CODING_AGENT_DIR", filepath.Join(home, "elsewhere"))
			writeFile(t, home, "elsewhere/settings.json", names(e))
		}},
		"pi fork folder a variable names": {"pi", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			t.Setenv(piForkEnv[0], filepath.Join(home, "elsewhere"))
			writeFile(t, home, "elsewhere/settings.json", names(e))
		}},
		"opencode folder a variable names": {"opencode", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			t.Setenv("OPENCODE_CONFIG_DIR", filepath.Join(home, "elsewhere"))
			writeFile(t, home, "elsewhere/config.json", names(e))
		}},
		"opencode file a variable names": {"opencode", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			t.Setenv("OPENCODE_CONFIG", filepath.Join(home, "elsewhere", "mine.json"))
			writeFile(t, home, "elsewhere/mine.json", names(e))
		}},
		"opencode folder under XDG_CONFIG_HOME": {"opencode", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "elsewhere"))
			writeFile(t, home, "elsewhere/opencode/opencode.json", names(e))
		}},
		"omp folder under XDG_DATA_HOME": {"omp", CopyOMP, func(t *testing.T, s *Service, home string, e CopyEntry) {
			t.Setenv("XDG_DATA_HOME", filepath.Join(home, "elsewhere"))
			writeFile(t, home, "elsewhere/omp/marketplaces.json", names(e))
		}},
		"omp folder a variable names": {"omp", CopyOMP, func(t *testing.T, s *Service, home string, e CopyEntry) {
			t.Setenv("PI_CONFIG_DIR", "elsewhere")
			writeFile(t, home, "elsewhere/marketplaces.json", names(e))
		}},
		"claude local settings": {"claude", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".claude/settings.local.json", names(e))
		}},
		"omp profiles that cannot be listed": {"claude", CopyUnreadable, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".omp/profiles", "not a folder")
		}},
		"omp cache that cannot be listed": {"claude", CopyUnreadable, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".omp/plugins/cache/plugins", "not a folder")
		}},
		"failed update": {"claude", CopyUnfinished, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, e.Path+".failed", "content/a", "a")
		}},
		"settings that cannot be read": {"claude", CopyUnreadable, func(t *testing.T, s *Service, home string, e CopyEntry) {
			if err := os.MkdirAll(filepath.Join(home, ".codex", "config.toml"), 0755); err != nil {
				t.Fatal(err)
			}
		}},
		"settings behind a link whose target is away": {"claude", CopyUnreadable, func(t *testing.T, s *Service, home string, e CopyEntry) {
			if err := os.Symlink(filepath.Join(home, "unmounted"), filepath.Join(home, ".claude")); err != nil {
				t.Skip(err)
			}
		}},
		"claude folder a variable names": {"claude", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, "elsewhere"))
			writeFile(t, home, "elsewhere/settings.json", names(e))
		}},
		"codex folder a variable names": {"codex", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			t.Setenv("CODEX_HOME", filepath.Join(home, "elsewhere"))
			writeFile(t, home, "elsewhere/config.toml", names(e))
		}},
		"binding in the state": {"muse", CopyInUse, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeCopyState(t, e, "muse", Binding{Source: "https://example.test/demo", Plugin: "demo", ID: "demo"})
		}},
		"unfinished operation in the state": {"muse", CopyInUse, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeCopyBinding(t, e, "muse", "demo", localBinding{Pending: copyReceipt("muse", Binding{Source: "https://example.test/demo", Plugin: "demo", ID: "demo"})})
		}},
		"older binding in the state": {"muse", CopyInUse, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeCopyBinding(t, e, "muse", "demo", localBinding{Legacy: copyReceipt("muse", Binding{Source: "https://example.test/demo", Plugin: "demo", ID: "demo"})})
		}},
		"pi override in a project Pi trusts": {"pi", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			root, err := json.Marshal(filepath.Join(home, "project"))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, home, ".pi/agent/trust.json", "\ufeff{"+string(root)+":true}")
			writeFile(t, home, "project/.pi/settings.json", `{"packages":[{"source":"../../state/`+e.Name+`/content","autoload":false}]}`)
		}},
		"codex settings of this project": {"codex", CopyReferenced, func(t *testing.T, s *Service, home string, e CopyEntry) {
			s.ProjectRoot = filepath.Join(home, "project")
			writeFile(t, s.ProjectRoot, ".codex/config.toml", "[plugins.\"demo@"+e.Name+"\"]\n")
		}},
		"pi trust list behind a link whose target is away": {"pi", CopyUnreadable, func(t *testing.T, s *Service, home string, e CopyEntry) {
			if err := os.MkdirAll(filepath.Join(home, ".pi", "agent"), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(home, "unmounted"), filepath.Join(home, ".pi", "agent", "trust.json")); err != nil {
				t.Skip(err)
			}
		}},
		"note of a changed project that cannot be read": {"pi", CopyUnreadable, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, s.piProjectsDir(), "0123456789abcdef", "")
		}},
		"pi trust list that cannot be parsed": {"pi", CopyUnreadable, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, home, ".pi/agent/trust.json", "[")
		}},
		"path inside an ID in the state": {"pi", CopyInUse, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeCopyState(t, e, "pi", Binding{Source: "https://example.test/renamed", Plugin: "renamed", ID: filepath.Join(e.Path, "content")})
		}},
		"unfinished update": {"claude", CopyUnfinished, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, e.Path+".previous", "content/a", "a")
		}},
		"edited content": {"claude", CopyChanged, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, e.Path, "content/skills/demo/SKILL.md", "mine")
		}},
		"added file": {"claude", CopyChanged, func(t *testing.T, s *Service, home string, e CopyEntry) {
			writeFile(t, e.Path, "notes.md", "mine")
		}},
		"no owner": {"claude", CopyChanged, func(t *testing.T, s *Service, home string, e CopyEntry) {
			if err := os.Remove(filepath.Join(e.Path, ".skillshare-owner")); err != nil {
				t.Fatal(err)
			}
		}},
		"installed in a tool that is asked": {"muse", CopyInstalled, func(t *testing.T, s *Service, home string, e CopyEntry) {
			s.Run = func(context.Context, string, []string, string, ...string) ([]byte, error) {
				return []byte(`{"plugins":[{"record":{"id":"other","source":{"path":"` + filepath.ToSlash(e.Path) + `/content"}}}]}`), nil
			}
		}},
		"installed from elsewhere under the same name": {"muse", CopyInstalled, func(t *testing.T, s *Service, home string, e CopyEntry) {
			s.Run = func(context.Context, string, []string, string, ...string) ([]byte, error) {
				return []byte(`{"plugins":[{"record":{"id":"demo","source":{"path":"/elsewhere"}}}]}`), nil
			}
		}},
		"a tool that does not answer": {"muse", CopyUnreadable, func(t *testing.T, s *Service, home string, e CopyEntry) {
			s.Run = func(context.Context, string, []string, string, ...string) ([]byte, error) {
				return nil, os.ErrPermission
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			s, home := copiesService(t)
			writeFile(t, home, "config.yaml", "plugins: {}\n")
			e := staleCopy(t, s, tc.target)
			tc.setup(t, s, home, e)
			r, err := s.PruneCopies(context.Background(), filepath.Join(home, "trash"), false, nil)
			if err != nil || len(r.Removed) != 0 || len(r.Kept) != 1 || r.Kept[0].Reason != tc.reason {
				t.Fatalf("want %s: %+v %v", tc.reason, r, err)
			}
			if plainDir(e.Path) != nil {
				t.Fatal("a kept copy was moved")
			}
		})
	}
}

// What a link points at is not a copy Skillshare wrote, whatever its name says.
// The dashboard of a project that no configuration lists can still turn off an extension of a
// global package, which names the package's copy in the project.
func TestPruneCopiesKeepsACopyAProjectOverrideNames(t *testing.T) {
	f, root := projectFixture(t)
	project := *f.svc
	project.ConfigPath, project.GlobalConfigPath = filepath.Join(root, ".skillshare", "config.yaml"), f.svc.ConfigPath
	global := f.svc
	global.ProjectRoot = ""
	e := staleCopy(t, global, "pi")
	source := filepath.Join(e.Path, "content")
	writeFile(t, source, "package.json", `{"name":"demo"}`)
	writeFile(t, source, "extensions/a.ts", "a")
	digest, err := treeDigest(source)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, e.Path, ".skillshare-digest", digest)
	f.global(map[string]any{"packages": []any{source}})
	changes := []PiExtensionChange{{Scope: "global", Index: 0, Source: source, Path: "extensions/a.ts", Action: "exclude"}}
	plan, err := project.PreviewPiExtensions(context.Background(), "pi", changes)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := project.ApplyPiExtensions(context.Background(), "pi", changes, plan.Revision); err != nil {
		t.Fatal(err)
	}
	f.global(map[string]any{"packages": []any{}})
	r, err := global.PruneCopies(context.Background(), filepath.Join(f.home, "trash"), false, nil)
	if err != nil || len(r.Removed) != 0 || len(r.Kept) != 1 || r.Kept[0].Detail != f.projectFile(root) {
		t.Fatalf("prune: %+v %v", r, err)
	}
	// Without the override it goes.
	if err := os.Remove(f.projectFile(root)); err != nil {
		t.Fatal(err)
	}
	if r, err := global.PruneCopies(context.Background(), filepath.Join(f.home, "trash"), false, nil); err != nil || len(r.Removed) != 1 {
		t.Fatalf("prune without the override: %+v %v", r, err)
	}
}

// A project's configuration has its own copies, which other projects do not name.
func TestPruneCopiesOfAProjectIgnoresOtherProjects(t *testing.T) {
	s, home := copiesService(t)
	e := staleCopy(t, s, "claude")
	s.ProjectRoot = filepath.Join(home, "project")
	// A file here cannot be read as a folder, which would keep every copy.
	writeFile(t, home, "other", "a file")
	s.ProjectRoots = []string{filepath.Join(home, "other")}
	if r, err := s.PruneCopies(context.Background(), filepath.Join(home, "trash"), true, nil); err != nil || len(r.Removed) != 1 || r.Removed[0].Name != e.Name {
		t.Fatalf("preview: %+v %v", r, err)
	}
}

func TestPruneCopiesLeavesLinksAlone(t *testing.T) {
	s, home := copiesService(t)
	writeFile(t, home, "config.yaml", "plugins: {}\n")
	e := staleCopy(t, s, "claude")
	mine := filepath.Join(home, "mine")
	if err := os.Rename(e.Path, mine); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(mine, e.Path); err != nil {
		t.Skip(err)
	}
	if r, err := s.PruneCopies(context.Background(), filepath.Join(home, "trash"), false, nil); err != nil || len(r.Removed)+len(r.Kept) != 0 {
		t.Fatalf("linked copy: %+v %v", r, err)
	}
	if err := os.Rename(s.managedRoot(), filepath.Join(home, "moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "moved"), s.managedRoot()); err != nil {
		t.Fatal(err)
	}
	for _, dryRun := range []bool{true, false} {
		if _, err := s.PruneCopies(context.Background(), filepath.Join(home, "trash"), dryRun, nil); err == nil {
			t.Fatalf("followed a linked state folder, dry run %v", dryRun)
		}
	}
}

func TestPruneCopiesReportsACopyItCouldNotMove(t *testing.T) {
	s, home := copiesService(t)
	writeFile(t, home, "config.yaml", "plugins: {}\n")
	e := staleCopy(t, s, "claude")
	writeFile(t, home, "trash", "not a folder")
	r, err := s.PruneCopies(context.Background(), filepath.Join(home, "trash"), false, nil)
	if err == nil || len(r.Removed) != 1 || r.Removed[0].Error == "" || r.Bytes != 0 || r.Moved() != 0 {
		t.Fatalf("%+v %v", r, err)
	}
	if plainDir(e.Path) != nil {
		t.Fatal("the copy is gone")
	}
}

func TestPruneCopiesWaitsForAnotherPluginOperation(t *testing.T) {
	s, home := copiesService(t)
	writeFile(t, home, "config.yaml", "plugins: {}\n")
	e := staleCopy(t, s, "claude")
	unlock, err := s.Lock()
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if _, err := s.PruneCopies(context.Background(), filepath.Join(home, "trash"), false, nil); err == nil || plainDir(e.Path) != nil {
		t.Fatalf("moved a copy during another operation: %v", err)
	}
}

// The control for the cases above: with nothing referring to it, each target's copy goes.
func TestPruneCopiesTakesEveryTargetsUnusedCopy(t *testing.T) {
	for _, target := range []string{"claude", "pi", "opencode", "muse", "cursor"} {
		t.Run(target, func(t *testing.T) {
			s, home := copiesService(t)
			writeFile(t, home, "config.yaml", "plugins: {}\n")
			writeFile(t, home, ".claude/settings.json", `{"enabledPlugins":{"demo@elsewhere":true}}`)
			s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
				if strings.Contains(strings.Join(args, " "), "list") {
					return []byte(`{"plugins":[]}`), nil
				}
				return []byte("1.0.0"), nil
			}
			e := staleCopy(t, s, target)
			r, err := s.PruneCopies(context.Background(), filepath.Join(home, "trash"), false, nil)
			if err != nil || len(r.Removed) != 1 || plainDir(e.Path) == nil {
				t.Fatalf("%+v %v", r, err)
			}
		})
	}
}
