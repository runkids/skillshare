package projects

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"skillshare/internal/config"
)

func TestScanCheckoutsSkipsLinks(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	for _, dir := range []string{filepath.Join(root, "app", ".git"), filepath.Join(outside, "other", ".git"), filepath.Join(root, "linked-git")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	// A linked checkout folder and a linked .git could both point at another checkout.
	if err := os.Symlink(filepath.Join(outside, "other"), filepath.Join(root, "linked")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	if err := os.Symlink(filepath.Join(outside, "other", ".git"), filepath.Join(root, "linked-git", ".git")); err != nil {
		t.Fatal(err)
	}
	found, _, err := ScanCheckouts(root, []string{".", "app"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(found, []string{"app"}) {
		t.Fatalf("found %v, want [app]", found)
	}
	if _, _, err := ScanCheckouts(root, []string{"linked"}); err == nil {
		t.Fatal("a linked scan folder was accepted")
	}
}

func TestScanCheckoutsThroughLinkedRoot(t *testing.T) {
	real := filepath.Join(t.TempDir(), "suite")
	if err := os.MkdirAll(filepath.Join(real, "app", ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "suite")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	found, _, err := ScanCheckouts(link, []string{"."})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(found, []string{"app"}) {
		t.Fatalf("found %v, want [app]", found)
	}
}

func TestPlanScanNamesClashingCheckoutsFromTheirPath(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, "suite")
	cfg := &config.Config{Projects: map[string]config.ManagedProject{
		filepath.Join(home, "other", "worktrees-app-b"): {Targets: []string{"codex"}},
	}}
	entry := config.ManagedProject{Targets: []string{"codex"}}
	// Sorted as a scan returns them: the worktrees come before their checkouts.
	found := []string{".worktrees/app-a", ".worktrees/app-b", "app-a", "app-b"}
	rows, adds, err := planScan(cfg, root, entry, found, "", home, home)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, row := range rows {
		rel, _ := filepath.Rel(root, row.Root)
		names[filepath.ToSlash(rel)] = row.Result + ":" + row.Name
	}
	want := map[string]string{".": "added:suite", "app-a": "added:app-a", "app-b": "added:app-b", ".worktrees/app-a": "added:worktrees-app-a", ".worktrees/app-b": "skipped:worktrees-app-b"}
	if !maps.Equal(names, want) {
		t.Fatalf("rows %v, want %v", names, want)
	}
	if adds[filepath.Join(root, "app-a")].Name != "" || adds[filepath.Join(root, ".worktrees", "app-a")].Name != "worktrees-app-a" {
		t.Fatalf("saved names: %+v", adds)
	}
}

// A name this machine renamed is still taken in config.yaml, but only there.
func TestPlanScanAvoidsSharedNameHiddenByLocalRename(t *testing.T) {
	path, cfg, root, _ := projectCandidateFixture(t, "  $ROOT/a:\n    name: app\n    targets: [claude]\n    skills: {}\n")
	cfg = renameLocally(t, path, cfg, filepath.Join(root, "a"), "local-app")
	suite := filepath.Join(root, "suite")
	for _, tc := range []struct{ storage, defaultStorage, want string }{
		{OriginShared, "", "repos-app"},
		{"", "", "repos-app"},
		{OriginLocal, "", "app"},
		{"", config.ProjectsStorageMachineLocal, "app"},
	} {
		cfg.ProjectsStorage = tc.defaultStorage
		rows, _, err := planScan(cfg, suite, config.ManagedProject{Targets: []string{"claude"}}, []string{"repos/app"}, tc.storage, root, root)
		if err != nil {
			t.Fatal(err)
		}
		if rows[1].Result != ScanAdded || rows[1].Name != tc.want {
			t.Errorf("storage %q, default %q: %+v, want %s added", tc.storage, tc.defaultStorage, rows[1], tc.want)
		}
	}
}

// A shared config saved on Windows must not get ~\work\team\api.
func TestPlanScanKeysUnderTildeUseSlashes(t *testing.T) {
	home := t.TempDir()
	_, adds, err := planScan(&config.Config{}, "~/work", config.ManagedProject{Targets: []string{"codex"}}, []string{"team/api"}, "", home, home)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := adds["~/work/team/api"]; !ok {
		t.Fatalf("adds %v, want key ~/work/team/api", adds)
	}
}

func TestPlanScanSkipsCheckoutWithItsOwnSkillshare(t *testing.T) {
	root := t.TempDir()
	// A clone of a shared skills repository: config.yaml is gitignored.
	if err := os.MkdirAll(filepath.Join(root, "tools", ".skillshare", "skills"), 0755); err != nil {
		t.Fatal(err)
	}
	rows, adds, err := planScan(&config.Config{}, root, config.ManagedProject{Targets: []string{"codex"}}, []string{"tools"}, "", root, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(adds) != 1 || rows[1].Result != ScanSkipped {
		t.Fatalf("rows %+v, adds %v", rows, adds)
	}
}

func TestScanCheckoutsSkipsUnreadableFolders(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("test requires POSIX directory permissions and a non-root user")
	}
	root := t.TempDir()
	for _, dir := range []string{filepath.Join(root, "app", ".git"), filepath.Join(root, "private", "secret", ".git")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	private := filepath.Join(root, "private")
	if err := os.Chmod(private, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(private, 0755) })
	// The scan folder itself sits below the unreadable one.
	found, warnings, err := ScanCheckouts(root, []string{".", "private/secret"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(found, []string{"app"}) || len(warnings) != 2 || warnings[0].Folder != "private" || warnings[1].Folder != "private/secret" {
		t.Fatalf("found %v, warnings %v", found, warnings)
	}
}

// Regression for #1724: a submodule was added as a project, and sync wrote into
// a repository that is usually someone else's.
func TestScanCheckoutsSkipsSubmodules(t *testing.T) {
	root := t.TempDir()
	for name, gitDir := range map[string]string{
		"submodule":          "../../.git/modules/vendor/lib",
		"worktree":           filepath.Join(root, ".git", "worktrees", "fix"),
		"separate":           "/srv/modules/separate", // git init --separate-git-dir
		"submodule-worktree": filepath.Join(root, ".git", "modules", "lib", "worktrees", "fix"),
	} {
		dir := filepath.Join(root, "vendor", name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: "+gitDir+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	found, _, err := ScanCheckouts(root, []string{"vendor"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"vendor/separate", "vendor/submodule-worktree", "vendor/worktree"}; !slices.Equal(found, want) {
		t.Errorf("found %v, want %v", found, want)
	}
}
