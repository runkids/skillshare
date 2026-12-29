package projects

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/config"
)

// extrasFixture declares <dir>/app with the extras block given and returns a
// service over config.yaml, the extras source and the project folder.
func extrasFixture(t *testing.T, extras string) (path string, svc func() *Service, extrasDir, folder string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("links need Developer Mode on Windows")
	}
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "data"))
	path = filepath.Join(dir, "config", "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", path)
	folder = filepath.Join(dir, "app")
	extrasDir = filepath.Join(dir, "extras")
	for _, d := range []string{filepath.Dir(path), filepath.Join(dir, "skills"), folder} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	raw := "source: " + filepath.Join(dir, "skills") + "\nextras_source: " + extrasDir + "\ntargets: {}\nprojects:\n  " + folder + ":\n" + extras
	if err := os.WriteFile(path, []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	svc = func() *Service {
		s, _ := reload(t, path)
		return s
	}
	return path, svc, extrasDir, folder
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

func readConfig(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

const instructionsExtra = "    extras:\n      - name: instructions\n        file: AGENTS.md\n"

// A directory extra written without a source gets a folder of its own, so two
// of them never share the project's whole default folder.
func TestEditExtras_DirectoryExtraGetsItsOwnSource(t *testing.T) {
	path, svc, extrasDir, _ := extrasFixture(t, instructionsExtra)

	res, err := svc().EditExtras("app", ExtrasOptions{Extra: "rules", CreateSource: true},
		AddExtra(config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: ".claude/rules"}}}))
	if err != nil {
		t.Fatal(err)
	}

	if got := readConfig(t, path); !strings.Contains(got, "source: projects/app/rules") {
		t.Fatalf("config.yaml lacks the explicit source:\n%s", got)
	}
	if info, err := os.Stat(filepath.Join(extrasDir, "projects", "app", "rules")); err != nil || !info.IsDir() {
		t.Fatalf("source folder not created: %v", err)
	}
	if len(res.After) != 2 {
		t.Fatalf("after = %+v, want both extras", res.After)
	}
}

// A single-file extra keeps the project's default folder.
func TestEditExtras_FileExtraKeepsDefaultSource(t *testing.T) {
	path, svc, extrasDir, _ := extrasFixture(t, "    targets: []\n")

	_, err := svc().EditExtras("app", ExtrasOptions{Extra: "instructions", CreateSource: true},
		AddExtra(config.ExtraConfig{Name: "instructions", File: "AGENTS.md"}))
	if err != nil {
		t.Fatal(err)
	}

	if got := readConfig(t, path); strings.Contains(got, "source:") && strings.Contains(got, "projects/app") {
		t.Fatalf("file extra got an explicit source:\n%s", got)
	}
	if info, err := os.Stat(filepath.Join(extrasDir, "projects", "app")); err != nil || !info.IsDir() {
		t.Fatalf("default folder not created: %v", err)
	}
}

// A target is stored relative to the folder; one that leaves it is refused,
// whether it was given relative or absolute, and the config stays as it was.
func TestEditExtras_TargetPaths(t *testing.T) {
	path, svc, _, folder := extrasFixture(t, instructionsExtra)
	original := readConfig(t, path)

	for _, outside := range []string{"../x", filepath.Join(filepath.Dir(folder), "other")} {
		_, err := svc().EditExtras("app", ExtrasOptions{}, AddTarget("instructions", config.ExtraTargetConfig{Path: outside}))
		var out *OutsideFolderError
		if !errors.As(err, &out) || !strings.Contains(err.Error(), folder) {
			t.Fatalf("target %s: err = %v, want a refusal naming the project folder", outside, err)
		}
	}
	if readConfig(t, path) != original {
		t.Fatal("a refused edit changed config.yaml")
	}

	if _, err := svc().EditExtras("app", ExtrasOptions{}, AddTarget("instructions", config.ExtraTargetConfig{Path: filepath.Join(folder, ".claude")})); err != nil {
		t.Fatal(err)
	}
	if got := readConfig(t, path); !strings.Contains(got, "path: .claude") || strings.Contains(got, folder+"/.claude") {
		t.Fatalf("absolute target inside the folder not stored relative:\n%s", got)
	}
}

// An extra with no targets delivers to the folder; adding a target keeps that.
func TestEditExtras_AddTargetKeepsImplicitFolderTarget(t *testing.T) {
	path, svc, _, _ := extrasFixture(t, instructionsExtra)

	if _, err := svc().EditExtras("app", ExtrasOptions{}, AddTarget("instructions", config.ExtraTargetConfig{Path: "docs"})); err != nil {
		t.Fatal(err)
	}

	got := readConfig(t, path)
	if !strings.Contains(got, "path: .\n") || !strings.Contains(got, "path: docs") {
		t.Fatalf("targets lost the folder:\n%s", got)
	}
}

// The last target cannot go: an empty list would silently mean the folder.
func TestEditExtras_LastTargetRefused(t *testing.T) {
	for name, extras := range map[string]string{
		"declared": "    extras:\n      - name: instructions\n        file: AGENTS.md\n        targets:\n          - path: docs\n",
		"implicit": instructionsExtra,
	} {
		t.Run(name, func(t *testing.T) {
			path, svc, _, _ := extrasFixture(t, extras)
			original := readConfig(t, path)
			given := "docs"
			if name == "implicit" {
				given = "."
			}

			_, err := svc().EditExtras("app", ExtrasOptions{}, RemoveTarget("instructions", given))

			if !errors.Is(err, ErrLastTarget) || !strings.Contains(err.Error(), "remove the extra") {
				t.Fatalf("err = %v, want the last-target refusal", err)
			}
			if readConfig(t, path) != original {
				t.Fatal("refused edit changed config.yaml")
			}
		})
	}
}

// A target is found by its absolute path as well as its relative one.
func TestEditExtras_TargetFoundByAbsolutePath(t *testing.T) {
	path, svc, _, folder := extrasFixture(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n        targets:\n          - path: .\n          - path: docs\n")

	if _, err := svc().EditExtras("app", ExtrasOptions{}, RemoveTarget("instructions", filepath.Join(folder, "docs"))); err != nil {
		t.Fatal(err)
	}
	if got := readConfig(t, path); strings.Contains(got, "docs") {
		t.Fatalf("target docs still declared:\n%s", got)
	}
}

// A project in this machine's registry is edited there and config.yaml stays
// as it was.
func TestEditExtras_MachineLocalProjectStaysLocal(t *testing.T) {
	path, svc, _, folder := extrasFixture(t, instructionsExtra)
	if _, err := svc().Localize(folder, false); err != nil {
		t.Fatal(err)
	}
	original := readConfig(t, path)

	if _, err := svc().EditExtras("app", ExtrasOptions{}, AddExtra(config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: "rules"}}})); err != nil {
		t.Fatal(err)
	}

	if readConfig(t, path) != original {
		t.Fatal("editing a machine-local project rewrote config.yaml")
	}
	local, _ := config.LocalProjectsPath(path)
	if b, _ := os.ReadFile(local); !bytes.Contains(b, []byte("name: rules")) {
		t.Fatalf("registry lacks the extra:\n%s", b)
	}
}

// A project whose folder is gone can still be edited, and prune does not recreate it.
func TestEditExtras_MissingFolder(t *testing.T) {
	path, svc, _, folder := extrasFixture(t, instructionsExtra)
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}

	if _, err := svc().EditExtras("app", ExtrasOptions{Prune: true}, RemoveExtra("instructions")); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(readConfig(t, path), "instructions") {
		t.Fatal("extra still declared")
	}
	if exists(folder) {
		t.Fatal("prune created the missing folder")
	}
}

// Removing a target with prune works while the project folder is missing.
func TestEditExtras_RemoveTargetPruneMissingFolder(t *testing.T) {
	path, svc, _, folder := extrasFixture(t, "    extras:\n      - name: rules\n        source: rules\n        targets:\n          - path: a\n          - path: b\n")
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}

	if _, err := svc().EditExtras("app", ExtrasOptions{Prune: true}, RemoveTarget("rules", "b")); err != nil {
		t.Fatal(err)
	}

	if strings.Contains(readConfig(t, path), "path: b") || exists(folder) {
		t.Fatalf("config:\n%s\nfolder exists = %v", readConfig(t, path), exists(folder))
	}
}

func TestEditExtras_UnknownProject(t *testing.T) {
	_, svc, _, _ := extrasFixture(t, instructionsExtra)

	_, err := svc().EditExtras("nope", ExtrasOptions{}, RemoveExtra("instructions"))

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want project not found", err)
	}
}

// A rename keeps the delivered files, so prune clears nothing.
func TestEditExtras_RenameClearsNothing(t *testing.T) {
	path, svc, extrasDir, folder := extrasFixture(t, instructionsExtra)
	source := filepath.Join(extrasDir, "projects", "app", "AGENTS.md")
	write(t, source, "# App")
	if err := os.Symlink(source, filepath.Join(folder, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}

	_, err := svc().EditExtras("app", ExtrasOptions{Prune: true}, RenameExtra("instructions", "guide"))
	if err != nil {
		t.Fatal(err)
	}

	if !exists(filepath.Join(folder, "AGENTS.md")) {
		t.Fatal("rename with prune removed the delivered file")
	}
	if got := readConfig(t, path); !strings.Contains(got, "name: guide") {
		t.Fatalf("rename not saved:\n%s", got)
	}
}

// Removing a single-file extra takes its link out only with prune.
func TestEditExtras_RemoveFileExtraPruneOrNot(t *testing.T) {
	for _, prune := range []bool{true, false} {
		name := "keeps"
		if prune {
			name = "clears"
		}
		t.Run(name, func(t *testing.T) {
			_, svc, extrasDir, folder := extrasFixture(t, instructionsExtra)
			source := filepath.Join(extrasDir, "projects", "app", "AGENTS.md")
			write(t, source, "# App")
			link := filepath.Join(folder, "AGENTS.md")
			if err := os.Symlink(source, link); err != nil {
				t.Fatal(err)
			}

			if _, err := svc().EditExtras("app", ExtrasOptions{Prune: prune}, RemoveExtra("instructions")); err != nil {
				t.Fatal(err)
			}

			if exists(link) == prune {
				t.Fatalf("prune=%v: link present = %v", prune, exists(link))
			}
		})
	}
}

// Removing a merge directory extra clears its links and leaves the user's files.
func TestEditExtras_PruneMergeDirectory(t *testing.T) {
	_, svc, extrasDir, folder := extrasFixture(t, "    extras:\n      - name: rules\n        source: rules\n        targets:\n          - path: out\n")
	source := filepath.Join(extrasDir, "rules")
	write(t, filepath.Join(source, "a.md"), "a")
	write(t, filepath.Join(folder, "out", "mine.md"), "mine")
	if err := os.Symlink(filepath.Join(source, "a.md"), filepath.Join(folder, "out", "a.md")); err != nil {
		t.Fatal(err)
	}

	if _, err := svc().EditExtras("app", ExtrasOptions{Prune: true}, RemoveExtra("rules")); err != nil {
		t.Fatal(err)
	}

	if exists(filepath.Join(folder, "out", "a.md")) || !exists(filepath.Join(folder, "out", "mine.md")) {
		t.Fatal("prune must remove the link and keep the user's file")
	}
}

// A copy directory extra clears the files it copied and not the others.
func TestEditExtras_PruneCopyDirectory(t *testing.T) {
	_, svc, extrasDir, folder := extrasFixture(t, "    extras:\n      - name: rules\n        source: rules\n        targets:\n          - path: out\n            mode: copy\n")
	write(t, filepath.Join(extrasDir, "rules", "a.md"), "a")
	write(t, filepath.Join(folder, "out", "a.md"), "a")
	write(t, filepath.Join(folder, "out", "mine.md"), "mine")

	if _, err := svc().EditExtras("app", ExtrasOptions{Prune: true}, RemoveTarget("rules", "out")); err == nil {
		t.Fatal("removing the only target must be refused")
	}
	if _, err := svc().EditExtras("app", ExtrasOptions{Prune: true}, RemoveExtra("rules")); err != nil {
		t.Fatal(err)
	}

	if exists(filepath.Join(folder, "out", "a.md")) || !exists(filepath.Join(folder, "out", "mine.md")) {
		t.Fatal("prune must remove the copied file and keep the user's file")
	}
}

// A symlink directory extra clears its link when the target points at the source.
func TestEditExtras_PruneSymlinkDirectory(t *testing.T) {
	_, svc, extrasDir, folder := extrasFixture(t, "    extras:\n      - name: rules\n        source: rules\n        targets:\n          - path: out\n            mode: symlink\n")
	source := filepath.Join(extrasDir, "rules")
	write(t, filepath.Join(source, "a.md"), "a")
	if err := os.Symlink(source, filepath.Join(folder, "out")); err != nil {
		t.Fatal(err)
	}

	res, err := svc().EditExtras("app", ExtrasOptions{Prune: true}, RemoveExtra("rules"))
	if err != nil {
		t.Fatal(err)
	}

	if exists(filepath.Join(folder, "out")) || len(res.Detach.Removed) != 1 {
		t.Fatalf("symlink target not cleared: %+v", res.Detach)
	}
}

// Dropping one of two extras that deliver to the same folder clears only the
// links into its own source.
func TestEditExtras_PruneLeavesTheOtherExtraSharingTheFolder(t *testing.T) {
	_, svc, extrasDir, folder := extrasFixture(t, "    extras:\n      - name: a\n        source: a\n        targets:\n          - path: out\n      - name: b\n        source: b\n        targets:\n          - path: out\n")
	write(t, filepath.Join(extrasDir, "a", "one.md"), "1")
	write(t, filepath.Join(extrasDir, "b", "two.md"), "2")
	if err := os.MkdirAll(filepath.Join(folder, "out"), 0755); err != nil {
		t.Fatal(err)
	}
	for src, dst := range map[string]string{"a/one.md": "one.md", "b/two.md": "two.md"} {
		if err := os.Symlink(filepath.Join(extrasDir, src), filepath.Join(folder, "out", dst)); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := svc().EditExtras("app", ExtrasOptions{Prune: true}, RemoveExtra("a")); err != nil {
		t.Fatal(err)
	}

	if exists(filepath.Join(folder, "out", "one.md")) || !exists(filepath.Join(folder, "out", "two.md")) {
		t.Fatal("prune must clear only the removed extra's links")
	}
}

// Moving a target clears the old place with prune.
func TestEditExtras_ReplaceTargetClearsOldPlace(t *testing.T) {
	path, svc, extrasDir, folder := extrasFixture(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n        targets:\n          - path: old\n")
	source := filepath.Join(extrasDir, "projects", "app", "AGENTS.md")
	write(t, source, "# App")
	if err := os.MkdirAll(filepath.Join(folder, "old"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(source, filepath.Join(folder, "old", "AGENTS.md")); err != nil {
		t.Fatal(err)
	}

	if _, err := svc().EditExtras("app", ExtrasOptions{Prune: true}, ReplaceTarget("instructions", "old", config.ExtraTargetConfig{Path: "new"})); err != nil {
		t.Fatal(err)
	}

	if exists(filepath.Join(folder, "old", "AGENTS.md")) || !strings.Contains(readConfig(t, path), "path: new") {
		t.Fatal("old place not cleared or new target not saved")
	}
}

// A target the project already declares outside its folder can still have its
// filters edited; only a changed path is held to the folder.
func TestEditExtras_ReplaceTargetKeepsAnUnchangedOutsidePath(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(dir, "outside")
	path, svc, _, _ := extrasFixture(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n        targets:\n          - path: "+outside+"\n")

	_, err := svc().EditExtras("app", ExtrasOptions{}, ReplaceTarget("instructions", outside, config.ExtraTargetConfig{Path: outside, Mode: "copy"}))

	if err != nil || !strings.Contains(readConfig(t, path), "mode: copy") {
		t.Fatalf("filter-only edit of an outside target: %v\n%s", err, readConfig(t, path))
	}
}

// Two single-file extras cannot own the same file; the ownership check that
// guards top-level extras applies here too.
func TestEditExtras_OwnershipConflictRefused(t *testing.T) {
	path, svc, _, _ := extrasFixture(t, instructionsExtra)
	original := readConfig(t, path)

	_, err := svc().EditExtras("app", ExtrasOptions{Extra: "other"}, AddExtra(config.ExtraConfig{Name: "other", File: "AGENTS.md", Targets: []config.ExtraTargetConfig{{Path: "."}}}))

	var conflict *config.ExtraTargetConflict
	if !errors.As(err, &conflict) {
		t.Fatalf("err = %v, want a target conflict", err)
	}
	if readConfig(t, path) != original {
		t.Fatal("refused edit changed config.yaml")
	}
}

// A directory extra cannot link the whole project folder.
func TestEditExtras_SymlinkOnFolderRefused(t *testing.T) {
	path, svc, _, _ := extrasFixture(t, instructionsExtra)
	original := readConfig(t, path)

	_, err := svc().EditExtras("app", ExtrasOptions{}, AddExtra(config.ExtraConfig{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: ".", Mode: "symlink"}}}))

	if err == nil || !strings.Contains(err.Error(), "symlink mode on the project folder") {
		t.Fatalf("err = %v, want the symlink-on-folder refusal", err)
	}
	if readConfig(t, path) != original {
		t.Fatal("refused edit changed config.yaml")
	}
}

// A rejected edit never reaches the live config.
func TestEditExtras_FailedEditLeavesMemoryUntouched(t *testing.T) {
	_, svc, _, folder := extrasFixture(t, "    extras:\n      - name: instructions\n        file: AGENTS.md\n        targets:\n          - path: docs\n")
	s := svc()
	cfg, _ := s.load()

	_, err := s.EditExtras("app", ExtrasOptions{}, UpdateTarget("instructions", "docs", func(_ config.ExtraConfig, t *config.ExtraTargetConfig) error {
		t.Mode = "copy"
		return errors.New("nope")
	}))

	if err == nil {
		t.Fatal("edit error swallowed")
	}
	if got := cfg.Projects[folder].Extras[0].Targets[0].Mode; got != "" {
		t.Fatalf("live config mutated: mode = %q", got)
	}
}

func TestAddTargetGooseDefaultsToCopy(t *testing.T) {
	for _, tc := range []struct{ name, file, as, mode, want string }{
		{"source name", ".goosehints", "", "", "copy"},
		{"target name", "AGENTS.md", ".goosehints", "", "copy"},
		{"source renamed", ".goosehints", "AGENTS.md", "", ""},
		{"picked mode", ".goosehints", "", "symlink", "symlink"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			extras := []config.ExtraConfig{{Name: "team", File: tc.file}}
			add := AddTarget("team", config.ExtraTargetConfig{Path: "goose", As: tc.as, Mode: tc.mode})
			got, err := add(ExtrasContext{Folder: t.TempDir()}, extras)
			if err != nil {
				t.Fatal(err)
			}
			if mode := got[0].Targets[1].Mode; mode != tc.want {
				t.Errorf("mode = %q, want %q", mode, tc.want)
			}
		})
	}
}
