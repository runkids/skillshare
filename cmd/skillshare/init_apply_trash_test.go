package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
	"skillshare/internal/trash"
)

// identicalCopySetup makes a source skill and a byte-identical folder in a
// merge-mode target, with the trash under a temporary data home.
func identicalCopySetup(t *testing.T) (cfg *config.Config, skills []ssync.DiscoveredSkill, tgt string) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	src := filepath.Join(t.TempDir(), "alpha")
	tgt = t.TempDir()
	for _, dir := range []string{src, filepath.Join(tgt, "alpha")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: alpha\n---\nsame"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg = &config.Config{Mode: "merge", Targets: map[string]config.TargetConfig{"claude": {Path: tgt}}}
	return cfg, []ssync.DiscoveredSkill{{SourcePath: src, FlatName: "alpha"}}, tgt
}

// init's import replaces a target folder that matches the source byte for byte
// with a link. The folder must go to the trash, not be deleted, so it can be
// copied back.
func TestReplaceIdenticalCopiesMovesCopiesToTrash(t *testing.T) {
	cfg, skills, tgt := identicalCopySetup(t)

	if notTrashed := replaceIdenticalCopies(cfg, skills); len(notTrashed) != 0 {
		t.Errorf("identical copy reported as not trashed: %v", notTrashed)
	}
	if _, err := os.Lstat(filepath.Join(tgt, "alpha")); !os.IsNotExist(err) {
		t.Fatalf("identical copy still in the target: %v", err)
	}
	matches, _ := filepath.Glob(filepath.Join(trash.TrashDir(), trash.ReplacedByInitDir, "claude", "alpha_*", "SKILL.md"))
	if len(matches) != 1 {
		t.Fatalf("want the copy in the trash, found %v", matches)
	}
}

// Hermes keeps a skill in a folder (mlops/axolotl) while the import writes a
// flat link (mlops__axolotl). An identical original is the same copy as a
// top-level one and goes to the trash, so the tool does not see both.
func TestReplaceIdenticalCopiesKeepsLinkedParent(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	src := filepath.Join(t.TempDir(), "mlops", "axolotl")
	tgt := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(tgt, "mlops")); err != nil {
		t.Skip(err)
	}
	body := []byte("---\nname: axolotl\n---\nsame")
	for _, dir := range []string{src, filepath.Join(tgt, "mlops", "axolotl")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &config.Config{Mode: "merge", Targets: map[string]config.TargetConfig{"hermes": {Path: tgt}}}
	skills := []ssync.DiscoveredSkill{{SourcePath: src, RelPath: "mlops/axolotl", FlatName: "mlops__axolotl"}}

	replaceIdenticalCopies(cfg, skills)
	if _, err := os.Stat(filepath.Join(outside, "axolotl", "SKILL.md")); err != nil {
		t.Fatalf("moved a skill outside the target: %v", err)
	}
}

func TestReplaceIdenticalCopiesMovesNestedOriginal(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	src := filepath.Join(t.TempDir(), "mlops", "axolotl")
	tgt := t.TempDir()
	body := []byte("---\nname: axolotl\n---\nsame")
	for _, dir := range []string{src, filepath.Join(tgt, "mlops", "axolotl")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &config.Config{Mode: "merge", Targets: map[string]config.TargetConfig{"hermes": {Path: tgt}}}
	skills := []ssync.DiscoveredSkill{{SourcePath: src, RelPath: "mlops/axolotl", FlatName: "mlops__axolotl"}}

	if notTrashed := replaceIdenticalCopies(cfg, skills); len(notTrashed) != 0 {
		t.Fatalf("nested original reported as not trashed: %v", notTrashed)
	}
	if _, err := os.Lstat(filepath.Join(tgt, "mlops", "axolotl")); !os.IsNotExist(err) {
		t.Fatalf("nested original still in the target: %v", err)
	}
	matches, _ := filepath.Glob(filepath.Join(trash.TrashDir(), trash.ReplacedByInitDir, "hermes", "mlops", "axolotl_*", "SKILL.md"))
	if len(matches) != 1 {
		t.Fatalf("want the nested copy in the trash, found %v", matches)
	}
}

func TestReplaceIdenticalCopiesKeepsADifferentNestedOriginal(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	src := filepath.Join(t.TempDir(), "mlops", "axolotl")
	tgt := t.TempDir()
	for _, dir := range []string{src, filepath.Join(tgt, "mlops", "axolotl")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("---\nname: axolotl\n---\nnew"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tgt, "mlops", "axolotl", "SKILL.md"), []byte("---\nname: axolotl\n---\nold"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Mode: "merge", Targets: map[string]config.TargetConfig{"hermes": {Path: tgt}}}
	skills := []ssync.DiscoveredSkill{{SourcePath: src, RelPath: "mlops/axolotl", FlatName: "mlops__axolotl"}}

	replaceIdenticalCopies(cfg, skills)
	if _, err := os.Stat(filepath.Join(tgt, "mlops", "axolotl", "SKILL.md")); err != nil {
		t.Fatalf("a different nested original must stay: %v", err)
	}
}

func TestReplaceIdenticalCopiesKeepsLocalRepository(t *testing.T) {
	cfg, skills, tgt := identicalCopySetup(t)
	gitDir := filepath.Join(tgt, "alpha", ".git")
	if err := os.Mkdir(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}

	replaceIdenticalCopies(cfg, skills)
	if _, err := os.Stat(gitDir); err != nil {
		t.Fatalf("local Git directory must stay in the target: %v", err)
	}
}

func TestReplaceIdenticalCopiesIgnoresSourceGitDirectory(t *testing.T) {
	for _, kind := range []string{"directory", "file"} {
		t.Run(kind, func(t *testing.T) {
			cfg, skills, tgt := identicalCopySetup(t)
			gitPath := filepath.Join(skills[0].SourcePath, ".git")
			if kind == "directory" {
				if err := os.Mkdir(gitPath, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(gitPath, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(gitPath, []byte("gitdir: ../repo/.git/worktrees/alpha\n"), 0o644); err != nil {
				t.Fatal(err)
			}

			replaceIdenticalCopies(cfg, skills)
			if _, err := os.Lstat(filepath.Join(tgt, "alpha")); !os.IsNotExist(err) {
				t.Fatalf("identical copy still in the target: %v", err)
			}
		})
	}
}

func TestReplaceIdenticalCopiesKeepsSkillRoutedElsewhere(t *testing.T) {
	cfg, skills, tgt := identicalCopySetup(t)
	skills[0].Targets = []string{"codex"}

	replaceIdenticalCopies(cfg, skills)
	if _, err := os.Stat(filepath.Join(tgt, "alpha", "SKILL.md")); err != nil {
		t.Fatalf("skill excluded from claude must stay in the target: %v", err)
	}
}

// With `init --source ~/.claude/skills` the target folder is the source, so
// every skill matches itself. None of them is a copy.
func TestReplaceIdenticalCopiesKeepsTheSourceItself(t *testing.T) {
	cfg, skills, tgt := identicalCopySetup(t)
	skills[0].SourcePath = filepath.Join(tgt, "alpha")

	replaceIdenticalCopies(cfg, skills)

	if _, err := os.Stat(filepath.Join(tgt, "alpha", "SKILL.md")); err != nil {
		t.Errorf("the source skill is gone: %v", err)
	}
}

// A folder the trash cannot take stays where it is, and is reported with the
// error instead of as a copy that differs from the source.
func TestReplaceIdenticalCopiesReportsFailedMove(t *testing.T) {
	cfg, skills, tgt := identicalCopySetup(t)
	// A file where the trash folder belongs makes the move fail.
	if err := os.MkdirAll(trash.TrashDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(trash.TrashDir(), trash.ReplacedByInitDir), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	notTrashed := replaceIdenticalCopies(cfg, skills)

	if len(notTrashed) != 1 || !strings.HasPrefix(notTrashed[0], "claude/alpha: ") {
		t.Errorf("want one failed move for claude/alpha, got %v", notTrashed)
	}
	if _, err := os.Stat(filepath.Join(tgt, "alpha", "SKILL.md")); err != nil {
		t.Errorf("the folder must stay in the target: %v", err)
	}
}

// The first sync keeps a link another tool put on a skill's name. init must
// say so instead of only reporting the skill as synced.
func TestFirstSyncReportsLinkKeptFromAnotherTool(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	source, tgt, other := t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(source, "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "alpha", "SKILL.md"), []byte("---\nname: alpha\n---\nours"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, filepath.Join(tgt, "alpha")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	cfg := &config.Config{Source: source, Mode: "merge", Targets: map[string]config.TargetConfig{"claude": {Path: tgt}}}

	var warnings []string
	captureStdout(t, func() {
		var err error
		if _, warnings, err = firstSync(cfg); err != nil {
			t.Fatal(err)
		}
	})

	if len(warnings) != 1 || !strings.Contains(warnings[0], "claude: kept local: alpha") {
		t.Fatalf("want the kept link reported, got %v", warnings)
	}
}

// The first sync keeps an agent file a tool already has under an agent's
// name. init must name it, with the command that replaces it.
func TestFirstSyncReportsAgentFileKeptInTool(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	agents, agentsTgt := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(agents, "helper.md"), []byte("---\nname: helper\ndescription: x\n---\nours"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentsTgt, "helper.md"), []byte("theirs"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Source: t.TempDir(), AgentsSource: agents, Mode: "merge", Targets: map[string]config.TargetConfig{
		"claude": {Path: t.TempDir(), Agents: &config.ResourceTargetConfig{Path: agentsTgt}},
	}}

	var warnings []string
	captureStdout(t, func() {
		var err error
		if _, warnings, err = firstSync(cfg); err != nil {
			t.Fatal(err)
		}
	})

	want := "claude: kept local agents: helper.md (sync agents --force replaces them)"
	if len(warnings) != 1 || warnings[0] != want {
		t.Fatalf("warnings = %v, want %q", warnings, want)
	}
}

// A Git checkout is not a copy of the source, which has neither its history nor
// its unpushed commits: the first sync keeps it and says so.
func TestFirstSync_KeepsGitCheckouts(t *testing.T) {
	for _, git := range []string{".git", filepath.Join("docs", ".git")} {
		t.Run(git, func(t *testing.T) {
			cfg, skills, tgt := identicalCopySetup(t)
			cfg.Source = filepath.Dir(skills[0].SourcePath)
			head := filepath.Join(tgt, "alpha", git, "HEAD")
			if err := os.MkdirAll(filepath.Dir(head), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(head, []byte("ref: refs/heads/main\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			_, warnings, err := firstSync(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(head); err != nil {
				t.Errorf("the checkout is gone: %v", err)
			}
			if !strings.Contains(strings.Join(warnings, "\n"), "alpha") {
				t.Errorf("warnings = %q, want the kept folder named", warnings)
			}
		})
	}
}
