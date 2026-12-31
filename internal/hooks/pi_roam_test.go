package hooks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const roamCode = "import { hookPlugin } from \"./plugin.ts\";\nexport default defineFacet(() => [hook(ToolTask, {})]);\n"

func roamEntry(t *testing.T, code string) *Entry {
	t.Helper()
	return entry(t, `{"bindings":{"pi-roam":{"code":`+jsonString(code)+`}}}`)
}

func TestPiRoam_HookLivesInItsOwnPluginFolder(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.home, ".config", "pi", "plugins", "skillshare-guard")
	save(t, e.service, Mutation{Name: "guard", Entry: roamEntry(t, roamCode)})
	if read(t, filepath.Join(dir, "worker.ts")) != roamCode {
		t.Fatal("code not written verbatim")
	}
	var manifest struct{ Name, Title string }
	must(t, json.Unmarshal([]byte(read(t, filepath.Join(dir, "plugin.json"))), &manifest))
	if manifest.Name != "skillshare.guard" || manifest.Title != "guard" || !strings.Contains(read(t, filepath.Join(dir, "plugin.ts")), `plugin("skillshare.guard")`) {
		t.Fatalf("plugin identity: %+v", manifest)
	}
	if r := sync(t, e.service); len(r.Applied) != 0 {
		t.Fatalf("second sync wrote %v", r.Applied)
	}
	save(t, e.service, Mutation{Name: "guard", Entry: roamEntry(t, roamCode+"// edited\n")})
	if !strings.HasSuffix(read(t, filepath.Join(dir, "worker.ts")), "// edited\n") {
		t.Fatal("edit not written")
	}
	save(t, e.service, Mutation{Name: "guard", Remove: true})
	if exists(dir) {
		t.Fatal("plugin folder remains after removal")
	}
}

// Pi Roam's own rule for the name in plugin.json; it refuses the folder otherwise.
var roamManifestName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*(\.[a-z][a-z0-9]*(-[a-z0-9]+)*)*$`)

func TestPiRoam_EveryEntryNameGivesItsOwnValidPluginName(t *testing.T) {
	seen := map[string]string{}
	for _, name := range []string{"guard", "Guard", "guard_", "guard.x", "a.b", "a-b", "a--b", "a_b", "_", "1st", "hook-1st", "x-", strings.Repeat("a", 128), strings.Repeat("a", 127) + "b", strings.Repeat("a", 79) + "-" + strings.Repeat("b", 40)} {
		if !entryName.MatchString(name) {
			t.Fatalf("%q is no entry name", name)
		}
		got := roamPluginName(name)
		if !roamManifestName.MatchString(got) || len(got) > 128 {
			t.Errorf("%q gives the invalid plugin name %q", name, got)
		}
		if other, ok := seen[got]; ok {
			t.Errorf("%q and %q both give %q", name, other, got)
		}
		seen[got] = name
	}
}

func TestPiRoam_ProjectBindingIsRefused(t *testing.T) {
	e := newEnv(t)
	root := t.TempDir()
	s := e.project(root)
	_, err := s.PreviewMutation(Mutation{Name: "guard", Entry: roamEntry(t, roamCode)})
	if err == nil || !strings.Contains(err.Error(), "none per project") {
		t.Fatalf("project binding: %v", err)
	}
	if _, ok := s.Paths()["pi-roam"]; ok {
		t.Fatal("a project has no Pi Roam plugins folder")
	}
	if _, err := s.Import(ImportRequest{From: "pi-roam"}); err == nil || !strings.Contains(err.Error(), "none per project") {
		t.Fatalf("project import: %v", err)
	}
}

func TestPiRoam_ProjectOfTheGlobalConfigIsRefused(t *testing.T) {
	e := newEnv(t)
	write(t, e.config, fmt.Sprintf("targets: {}\nhooks:\n  projects:\n    %s:\n      entries:\n        guard:\n          bindings:\n            pi-roam:\n              code: x\n", t.TempDir()))
	inv, err := e.service.List()
	must(t, err)
	if !strings.Contains(inv.PreviewError, "none per project") {
		t.Fatalf("preview error: %q", inv.PreviewError)
	}
}

func TestPiRoam_FollowsXDGOnLinuxOnly(t *testing.T) {
	for platform, want := range map[string]string{"linux": "/xdg/pi/plugins", "darwin": "/home/me/.config/pi/plugins", "windows": "/home/me/.config/pi/plugins"} {
		s := &Service{Home: "/home/me", Platform: platform, ConfigDirs: map[string]string{"xdg": "/xdg"}}
		if got := s.Paths()["pi-roam"]; got != filepath.FromSlash(want) {
			t.Errorf("%s: %q, want %q", platform, got, want)
		}
	}
}

func TestPiRoam_OtherPluginsAreListedAndNeverTakenOver(t *testing.T) {
	e := newEnv(t)
	plugins := filepath.Join(e.home, ".config", "pi", "plugins")
	write(t, filepath.Join(plugins, "approvals", "worker.ts"), roamCode)
	write(t, filepath.Join(plugins, "nested", "src", "worker.ts"), roamCode)
	write(t, filepath.Join(plugins, "theme", "worker.ts"), "export default defineFacet(() => {});\n")
	write(t, filepath.Join(plugins, "listed", "worker.ts"), "const hooks = [];\nexport default defineExtension({ name, hooks });\n")
	write(t, filepath.Join(plugins, "huge", "worker.ts"), roamCode+strings.Repeat("/", 1<<20))
	write(t, filepath.Join(plugins, "loose.ts"), roamCode)
	must(t, os.Symlink(filepath.Join(plugins, "approvals"), filepath.Join(plugins, "linked")))
	save(t, e.service, Mutation{Name: "guard", Entry: roamEntry(t, roamCode)})
	must(t, os.Symlink(filepath.Join(plugins, "skillshare-guard"), filepath.Join(plugins, "own-link")))

	inv, err := e.service.List()
	must(t, err)
	for _, u := range inv.Unmanaged {
		if u.Target == "pi-roam" && (u.Importable || strings.Contains(fmt.Sprint(u), "own-link")) {
			t.Errorf("unmanaged: %+v", u)
		}
	}
	list, err := e.service.NativeHooks()
	must(t, err)
	got := map[string]string{}
	for _, row := range list.Hooks {
		if row.Target != "pi-roam" {
			continue
		}
		if row.Importable || row.Removable || row.Editable {
			t.Errorf("%s can be changed from here: %+v", row.Path, row)
		}
		file, _ := filepath.Rel(plugins, row.Files[0].Path)
		got[filepath.ToSlash(file)] = row.Entry
	}
	want := map[string]string{"skillshare-guard/worker.ts": "guard", "approvals/worker.ts": "", "nested/src/worker.ts": "", "listed/worker.ts": "", "linked/worker.ts": ""}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("rows: %v, want %v", got, want)
	}
	candidates, err := e.service.Import(ImportRequest{From: "pi-roam"})
	must(t, err)
	if len(candidates) != 0 {
		t.Fatalf("import offers a whole plugin: %+v", candidates)
	}
}

// A flat file in the plugins folder is no Pi Roam plugin, so saving a hook never retires one.
func TestPiRoam_NoFlatFileIsAdopted(t *testing.T) {
	e := newEnv(t)
	loose := filepath.Join(e.home, ".config", "pi", "plugins", "loose.ts")
	write(t, loose, roamCode)
	if _, err := e.service.PreviewMutation(Mutation{Name: "guard", Entry: roamEntry(t, roamCode), Adopt: true, AdoptSource: "loose.ts"}); err == nil || !strings.Contains(err.Error(), "applies only") {
		t.Fatalf("the loose file would be retired: %v", err)
	}
}

func TestPiRoam_ExistingFolderOfTheSameNameIsAConflict(t *testing.T) {
	e := newEnv(t)
	worker := filepath.Join(e.home, ".config", "pi", "plugins", "skillshare-guard", "worker.ts")
	write(t, worker, "// mine\n")
	p, err := e.service.PreviewMutation(Mutation{Name: "guard", Entry: roamEntry(t, roamCode)})
	must(t, err)
	if !strings.Contains(actions(p), "conflict") {
		t.Fatalf("changes: %s", actions(p))
	}
	for _, c := range p.Changes {
		if strings.Contains(c.Message, "import it") {
			t.Errorf("import never reads a plugin folder: %s", c.Message)
		}
	}
	_, _ = e.service.Mutate(Mutation{Name: "guard", Entry: roamEntry(t, roamCode)}, p.Revision, true)
	if read(t, worker) != "// mine\n" {
		t.Fatal("the user's file was overwritten")
	}
}
