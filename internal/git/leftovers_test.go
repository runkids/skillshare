package git

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func writeLeftover(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "SKILL.md"), []byte("# old"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSourcePathspec_NilWithoutLeftovers(t *testing.T) {
	root := initTestRepo(t)
	if got := SourcePathspec(root, filepath.Join(root, "skills")); got != nil {
		t.Errorf("got %v, want nil", got)
	}
}

func TestSourcePathspec_LeftoversAreNoChange(t *testing.T) {
	for _, subdir := range []string{"", "skills"} {
		t.Run("skills in "+subdir, func(t *testing.T) {
			root := initTestRepo(t)
			skills := filepath.Join(root, subdir)
			writeLeftover(t, filepath.Join(skills, ".skillshare-notes.old.dnrfdebdvb94"))
			writeLeftover(t, filepath.Join(skills, "group", ".skillshare-collect-dnrfdebdvb94"))

			if got, err := GetStatus(root, SourcePathspec(root, skills)...); err != nil || got != "" {
				t.Errorf("status = %q, %v, want clean", got, err)
			}
		})
	}
}

func TestStageAll_LeavesLeftoversOut(t *testing.T) {
	root := initTestRepo(t)
	writeLeftover(t, filepath.Join(root, "group", ".skillshare-notes.old.dnrfdebdvb94"))
	writeLeftover(t, filepath.Join(root, "group", "fresh"))

	if err := StageAll(root, root, "commit", func(string) {}); err != nil {
		t.Fatal(err)
	}
	if got, _ := GetStatus(root); got != "A  group/fresh/SKILL.md\n?? group/.skillshare-notes.old.dnrfdebdvb94/SKILL.md" {
		t.Errorf("status = %q", got)
	}
}

// git add fails when an exclude names a path that an ignore rule covers.
func TestStageAll_IgnoredLeftover(t *testing.T) {
	for _, rule := range []string{".*", "group/"} {
		t.Run(rule, func(t *testing.T) {
			root := initTestRepo(t)
			if err := os.WriteFile(filepath.Join(root, ".git", "info", "exclude"), []byte(rule+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			writeLeftover(t, filepath.Join(root, "group", ".skillshare-notes.old.dnrfdebdvb94"))
			writeLeftover(t, filepath.Join(root, "fresh"))

			if err := StageAll(root, root, "commit", func(string) {}); err != nil {
				t.Errorf("StageAll: %v", err)
			}
		})
	}
}

// An older version may have committed one: removing it must still be a change.
func TestSourcePathspec_KeepsCommittedLeftover(t *testing.T) {
	root := initTestRepo(t)
	leftover := filepath.Join(root, ".skillshare-notes.old.dnrfdebdvb94")
	writeLeftover(t, leftover)
	gitExec(t, root, "add", "-A")
	gitExec(t, root, "commit", "-q", "-m", "old version")
	if err := os.Remove(filepath.Join(leftover, "SKILL.md")); err != nil {
		t.Fatal(err)
	}

	if got, _ := GetStatus(root, SourcePathspec(root, root)...); got == "" {
		t.Error("the removal of a committed leftover is hidden")
	}
}

func TestNestedRepos_SkipsLeftovers(t *testing.T) {
	root := initTestRepo(t)
	gitExec(t, root, "init", "-q", "skills/.skillshare-_team.old.dnrfdebdvb94")

	if got, err := NestedRepos(root, filepath.Join(root, "skills")); err != nil || len(got) != 0 {
		t.Errorf("got %v, %v, want none", got, err)
	}
}

// Only an override git does not know stays out: one committed earlier keeps
// getting its changes, and git add fails on an exclude that names an ignored one.
func TestStageAll_LeavesLocalOverridesOut(t *testing.T) {
	root := initTestRepo(t)
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stage := func() {
		t.Helper()
		if err := StageAll(root, root, "commit", func(string) {}); err != nil {
			t.Fatal(err)
		}
	}
	write("skills/.skillignore.local", "old")
	write(".gitignore", "/ignored/\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-m", "before")

	write("skills/.skillignore.local", "new")
	write("ignored/.skillignore.local", "x")
	write(".skillignore.local", "x")
	write("agents/.agentignore.local", "x")
	stage()
	if got, _ := GetStatus(root); got != "M  skills/.skillignore.local\n?? .skillignore.local\n?? agents/.agentignore.local" {
		t.Errorf("status = %q", got)
	}
}

// doctor asks from the skills folder of a repo that also holds agents.
func TestSourcePathspec_OverrideOutsideDir(t *testing.T) {
	root := initTestRepo(t)
	for _, name := range []string{"skills/.skillignore.local", "agents/.agentignore.local"} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	skills := filepath.Join(root, "skills")

	if got, err := GetStatus(skills, SourcePathspec(skills, skills)...); err != nil || got != "" {
		t.Errorf("status = %q, %v, want clean", got, err)
	}
}

func TestPythonCachesOnNextCommit(t *testing.T) {
	root := initTestRepo(t)
	cache := filepath.Join(root, "own", "__pycache__")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "old.pyc"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	gitExec(t, root, "add", ".")
	gitExec(t, root, "commit", "-m", "legacy cache")
	preview := func() string {
		t.Helper()
		out, err := PreviewStatus(root, SourcePathspec(root, root)...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if got := preview(); got != "" {
		t.Fatalf("clean checkout has pending changes: %q", got)
	}
	for i := range 500 {
		if err := os.WriteFile(filepath.Join(cache, fmt.Sprintf("some_long_module_name_%d.cpython-311.pyc", i)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if spec := SourcePathspec(root, root); len(spec) > 5 {
		t.Fatalf("expanded cache into %d command arguments", len(spec))
	}
	writeLeftover(t, filepath.Join(root, "new"))
	if got := preview(); got != "D  own/__pycache__/old.pyc\n?? new/SKILL.md" {
		t.Fatalf("preview = %q", got)
	}
	if err := StageAll(root, root, "commit", func(string) {}); err != nil {
		t.Fatal(err)
	}
	gitExec(t, root, "commit", "-m", "new skill")
	if IsTracked(root, "own/__pycache__") {
		t.Fatal("cache is still tracked")
	}
	if got := preview(); got != "" {
		t.Fatalf("cache-only changes: %q", got)
	}
	if err := DiscardChanges(root, root, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cache, "old.pyc")); err != nil {
		t.Fatal(err)
	}
}
