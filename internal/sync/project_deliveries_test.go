package sync

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
)

// deliveriesFixture loads a global config whose projects body uses $ROOT for
// the temp dir, with skills and agents sources and an extras source under it.
func deliveriesFixture(t *testing.T, body string) (*config.Config, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", path)
	for _, d := range []string{"skills/team", "agents", "extras/rules", "app"} {
		mustMkdir(t, filepath.Join(dir, d))
	}
	writeFile(t, filepath.Join(dir, "agents", "reviewer.md"), "# Reviewer")
	writeFile(t, filepath.Join(dir, "extras", "rules", "AGENTS.md"), "# Rules")
	writeFile(t, filepath.Join(dir, "extras", "rules", "NOTES.md"), "# Notes")
	data := "source: $ROOT/skills\nagents_source: $ROOT/agents\nextras_source: $ROOT/extras\ntargets: {}\nprojects:\n" + body
	data = strings.ReplaceAll(data, "$ROOT", dir)
	writeFile(t, path, data)
	cfg, err := config.LoadReadOnly()
	if err != nil {
		t.Fatal(err)
	}
	return cfg, dir
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	mustMkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func symlink(t *testing.T, dest, path string) {
	t.Helper()
	mustMkdir(t, filepath.Dir(path))
	if err := os.Symlink(dest, path); err != nil {
		t.Fatal(err)
	}
}

func rels(t *testing.T, root string, paths []string) []string {
	t.Helper()
	out := []string{}
	for _, p := range paths {
		rel, err := filepath.Rel(root, p)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, filepath.ToSlash(rel))
	}
	return out
}

// Merge mode: links into the source count, the user's own folder and a link
// elsewhere do not. Agents links count too.
func TestProjectDeliveries_MergeCountsLinksIntoSource(t *testing.T) {
	cfg, dir := deliveriesFixture(t, "  $ROOT/app:\n    targets: [claude]\n    skills: {}\n    agents: {}\n")
	root := filepath.Join(dir, "app")
	symlink(t, filepath.Join(dir, "skills", "team"), filepath.Join(root, ".claude", "skills", "team"))
	symlink(t, t.TempDir(), filepath.Join(root, ".claude", "skills", "elsewhere"))
	mustMkdir(t, filepath.Join(root, ".claude", "skills", "mine"))
	symlink(t, filepath.Join(dir, "agents", "reviewer.md"), filepath.Join(root, ".claude", "agents", "reviewer.md"))

	got := rels(t, root, ProjectDeliveries(cfg, root))

	want := []string{".claude/agents/reviewer.md", ".claude/skills/team"}
	if !slices.Equal(got, want) {
		t.Fatalf("deliveries = %v, want %v", got, want)
	}
}

// Copy mode: entries the manifest records and still exist count, with the
// manifest itself; an unrecorded folder does not.
func TestProjectDeliveries_CopyCountsManifestEntries(t *testing.T) {
	cfg, dir := deliveriesFixture(t, "  $ROOT/app:\n    targets: [claude]\n    skills:\n      mode: copy\n")
	root := filepath.Join(dir, "app")
	skills := filepath.Join(root, ".claude", "skills")
	writeFile(t, filepath.Join(skills, "team", "SKILL.md"), "x")
	writeFile(t, filepath.Join(skills, "mine", "SKILL.md"), "x")
	if err := WriteManifest(skills, &Manifest{Managed: map[string]string{"team": "abc", "gone": "def"}}); err != nil {
		t.Fatal(err)
	}

	got := rels(t, root, ProjectDeliveries(cfg, root))

	want := []string{".claude/skills/" + ManifestFile, ".claude/skills/team"}
	if !slices.Equal(got, want) {
		t.Fatalf("deliveries = %v, want %v", got, want)
	}
}

// Symlink mode: the skills folder itself is the one delivered path.
func TestProjectDeliveries_SymlinkCountsTheFolder(t *testing.T) {
	cfg, dir := deliveriesFixture(t, "  $ROOT/app:\n    targets: [claude]\n    skills:\n      mode: symlink\n")
	root := filepath.Join(dir, "app")
	symlink(t, filepath.Join(dir, "skills"), filepath.Join(root, ".claude", "skills"))

	got := rels(t, root, ProjectDeliveries(cfg, root))

	if want := []string{".claude/skills"}; !slices.Equal(got, want) {
		t.Fatalf("deliveries = %v, want %v", got, want)
	}
}

// A synced file extra inside the folder counts; one an extra edits in place
// (append) is the user's file and does not; one outside the folder is ignored.
func TestProjectDeliveries_FileExtras(t *testing.T) {
	cfg, dir := deliveriesFixture(t, "  $ROOT/app:\n    targets: [claude]\n    skills: {}\n"+
		"extras:\n  - name: rules\n    file: AGENTS.md\n    targets:\n      - path: $ROOT/app\n      - path: $ROOT/elsewhere\n"+
		"  - name: notes\n    source: $ROOT/extras/rules\n    file: NOTES.md\n    targets:\n      - path: $ROOT/app\n        mode: append\n")
	root := filepath.Join(dir, "app")
	symlink(t, filepath.Join(dir, "extras", "rules", "AGENTS.md"), filepath.Join(root, "AGENTS.md"))
	writeFile(t, filepath.Join(root, "NOTES.md"), "mine\n# Notes")

	got := rels(t, root, ProjectDeliveries(cfg, root))

	if want := []string{"AGENTS.md"}; !slices.Equal(got, want) {
		t.Fatalf("deliveries = %v, want %v", got, want)
	}
}

// A directory extra run through a transform extension counts its outputs,
// under the extension's output extension, as the extras status does.
func TestProjectDeliveries_TransformOutputs(t *testing.T) {
	cfg, dir := deliveriesFixture(t, "  $ROOT/app:\n    targets: [claude]\n    skills: {}\n"+
		"extras:\n  - name: rules\n    targets:\n      - path: $ROOT/app/.gemini/rules\n        extension: totoml\n")
	writeFile(t, filepath.Join(dir, "extensions", "totoml", "extension.yaml"), "run: [cat]\noutput_ext: .toml\n")
	root := filepath.Join(dir, "app")
	writeFile(t, filepath.Join(root, ".gemini", "rules", "AGENTS.toml"), "converted")
	writeFile(t, filepath.Join(root, ".gemini", "rules", "mine.toml"), "mine")

	got := rels(t, root, ProjectDeliveries(cfg, root))

	if want := []string{".gemini/rules/AGENTS.toml"}; !slices.Equal(got, want) {
		t.Fatalf("deliveries = %v, want %v", got, want)
	}
}

func TestProjectDeliveries_MergeFallbackCopies(t *testing.T) {
	withoutFileLinks(t)
	src, dst := setupExtrasTest(t, map[string]string{"own.md": "same", "new.md": "delivered"})
	writeFile(t, filepath.Join(dst, "own.md"), "same")
	target := config.ExtraTargetConfig{}
	if _, err := syncExtraDir(src, dst, "", target, nil, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	delivered := func(name string) bool {
		return slices.Contains(extraDeliveries(config.ExtraConfig{}, target, src, dst, ""), filepath.Join(dst, name))
	}
	if !delivered("new.md") || delivered("own.md") {
		t.Fatal("merge should count only the tracked copy")
	}
	target.Mode = "copy"
	writeFile(t, filepath.Join(src, "new.md"), "updated")
	if !delivered("new.md") {
		t.Fatal("copy mode should still count the tracked fallback copy after a source change")
	}
	target.Mode = ""
	writeFile(t, filepath.Join(dst, "new.md"), "edited")
	if delivered("new.md") {
		t.Fatal("edited fallback copy still counted as delivered")
	}
	target.Mode = "copy"
	if !delivered("own.md") {
		t.Fatal("explicit copy mode should count matching content")
	}
}
