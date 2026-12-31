package sync

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/pelletier/go-toml/v2"

	"skillshare/internal/config"
)

func TestResolveExtensionMode(t *testing.T) {
	for _, tc := range []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{"", "copy", false},     // empty defaults to copy, NOT the generic merge
		{"copy", "copy", false}, // explicit copy is accepted
		{"merge", "", true},     // transforms require copy semantics
		{"symlink", "", true},
	} {
		got, err := ResolveExtensionMode(tc.raw)
		if tc.wantErr {
			if err == nil {
				t.Errorf("mode %q: expected error, got %q", tc.raw, got)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("mode %q: got (%q, %v), want (%q, nil)", tc.raw, got, err, tc.want)
		}
	}
}

func TestLoadExtensionSpec_Directory(t *testing.T) {
	dir := t.TempDir()
	extDir := filepath.Join(dir, "gemini-commands")
	if err := os.MkdirAll(extDir, 0755); err != nil {
		t.Fatal(err)
	}
	manifest := "run: [\"python\", \"convert.py\"]\noutput_ext: toml\ndescription: x\n"
	if err := os.WriteFile(filepath.Join(extDir, "extension.yaml"), []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}

	spec, err := LoadExtensionSpec(extDir, "gemini-commands")
	if err != nil {
		t.Fatalf("LoadExtensionSpec: %v", err)
	}
	if got := spec.Run; len(got) != 2 || got[0] != "python" || got[1] != "convert.py" {
		t.Errorf("Run = %v", got)
	}
	if spec.OutputExt != "toml" {
		t.Errorf("OutputExt = %q, want toml", spec.OutputExt)
	}
	if spec.Dir != extDir {
		t.Errorf("Dir = %q, want %q", spec.Dir, extDir)
	}
}

func TestLoadExtensionSpec_SingleFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "conv.sh")
	if err := os.WriteFile(file, []byte("#!/bin/sh\ncat\n"), 0755); err != nil {
		t.Fatal(err)
	}
	spec, err := LoadExtensionSpec(file, "conv.sh")
	if err != nil {
		t.Fatalf("LoadExtensionSpec: %v", err)
	}
	if len(spec.Run) != 1 || spec.Run[0] != file {
		t.Errorf("Run = %v, want [%q]", spec.Run, file)
	}
	if spec.OutputExt != "" {
		t.Errorf("OutputExt = %q, want empty", spec.OutputExt)
	}
}

func TestLoadExtensionSpec_NotFound(t *testing.T) {
	if _, err := LoadExtensionSpec(filepath.Join(t.TempDir(), "nope"), "nope"); err == nil {
		t.Error("expected error for missing extension")
	}
}

func TestListExtensions(t *testing.T) {
	dir := t.TempDir()

	// (a) directory-form extension (has extension.yaml)
	geminiDir := filepath.Join(dir, "gemini-commands")
	if err := os.MkdirAll(geminiDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(geminiDir, "extension.yaml"), []byte("run: [\"cat\"]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	// (b) single-file executable extension; it relies on the shebang and the
	// executable bit, so it exists only on Unix
	if runtime.GOOS != "windows" {
		if err := os.WriteFile(filepath.Join(dir, "conv.sh"), []byte("#!/bin/sh\ncat\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	// (c) directory without manifest — excluded
	if err := os.MkdirAll(filepath.Join(dir, "notanext"), 0755); err != nil {
		t.Fatal(err)
	}
	// (d) non-executable regular file — excluded
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	got, err := ListExtensions(dir)
	if err != nil {
		t.Fatalf("ListExtensions: %v", err)
	}
	want := []string{"conv.sh", "gemini-commands"} // sorted
	if runtime.GOOS == "windows" {
		want = []string{"gemini-commands"}
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
			break
		}
	}
}

func TestListExtensions_MissingDirReturnsEmpty(t *testing.T) {
	got, err := ListExtensions(filepath.Join(t.TempDir(), "nope"))
	if err != nil {
		t.Fatalf("expected nil error for missing dir, got %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want empty", got)
	}
}

func TestApplyOutputExt(t *testing.T) {
	if got := ApplyOutputExt("review/x.md", "toml"); got != "review/x.toml" {
		t.Errorf("got %q, want review/x.toml", got)
	}
	if got := ApplyOutputExt("x.md", ""); got != "x.md" {
		t.Errorf("got %q, want x.md (empty ext keeps original)", got)
	}
}

func TestRunExtensionFile_TransformsAndWrites(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "in.md")
	if err := os.WriteFile(src, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	// Extension uppercases stdin via tr.
	spec := &ExtensionSpec{Run: []string{"tr", "a-z", "A-Z"}, Dir: dir, Name: "upper"}
	tgt := filepath.Join(dir, "out", "in.toml")

	err := runExtensionFile(spec, src, tgt, map[string]string{"SS_MODE": "sync"})
	if err != nil {
		t.Fatalf("runExtensionFile: %v", err)
	}
	out, _ := os.ReadFile(tgt)
	if string(out) != "HELLO" {
		t.Errorf("output = %q, want HELLO", string(out))
	}
}

func TestRunExtensionFile_NonZeroExitReturnsError(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "in.md")
	if err := os.WriteFile(src, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	spec := &ExtensionSpec{Run: []string{"sh", "-c", "echo boom >&2; exit 3"}, Dir: dir, Name: "fail"}
	err := runExtensionFile(spec, src, filepath.Join(dir, "out.toml"), nil)
	if err == nil {
		t.Fatal("expected error on non-zero exit")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("error should include stderr, got: %v", err)
	}
}

func TestSyncExtraTransform_GeneratesRenamedFiles(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	if err := os.MkdirAll(filepath.Join(srcDir, "review"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "review", "pr.md"), []byte("body"), 0644); err != nil {
		t.Fatal(err)
	}
	tgtDir := filepath.Join(dir, "tgt")
	spec := &ExtensionSpec{Run: []string{"cat"}, Dir: dir, Name: "id", OutputExt: "toml"}

	res, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("syncExtraDir: %v", err)
	}
	if res.Synced != 1 {
		t.Errorf("Synced = %d, want 1", res.Synced)
	}
	out := filepath.Join(tgtDir, "review", "pr.toml")
	if _, statErr := os.Stat(out); statErr != nil {
		t.Errorf("expected generated file %s: %v", out, statErr)
	}
}

func TestSyncExtraTransform_PreservesGeneratedOrphansWithoutOwnership(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "a.md"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	tgtDir := filepath.Join(dir, "tgt")
	if err := os.MkdirAll(tgtDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tgtDir, "old.toml"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	spec := &ExtensionSpec{Run: []string{"cat"}, Dir: dir, Name: "id", OutputExt: "toml"}

	res, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("syncExtraDir: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(tgtDir, "a.toml")); statErr != nil {
		t.Errorf("expected a.toml to exist (not pruned): %v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(tgtDir, "old.toml")); statErr != nil {
		t.Errorf("old.toml must be preserved without ownership metadata: %v", statErr)
	}
	if res.Pruned != 0 {
		t.Errorf("Pruned = %d, want 0", res.Pruned)
	}
}

func TestSyncExtraTransform_DryRunNoSpawn(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "a.md"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	tgtDir := filepath.Join(dir, "tgt")
	spec := &ExtensionSpec{Run: []string{"false"}, Dir: dir, Name: "x", OutputExt: "toml"}

	res, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{DryRun: true})
	if err != nil {
		t.Fatalf("syncExtraDir dry-run: %v", err)
	}
	if res.Synced != 1 {
		t.Errorf("Synced = %d, want 1 (counted, not run)", res.Synced)
	}
	if _, statErr := os.Stat(filepath.Join(tgtDir, "a.toml")); !os.IsNotExist(statErr) {
		t.Errorf("dry-run must not write files")
	}
}

// transformFixture writes a single source file and returns (srcDir, tgtDir, spec).
// The extension is `cat` so the transformed output equals the source content,
// renamed to .toml.
func transformFixture(t *testing.T) (string, string, *ExtensionSpec) {
	t.Helper()
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "a.md"), []byte("fresh"), 0644); err != nil {
		t.Fatal(err)
	}
	tgtDir := filepath.Join(dir, "tgt")
	if err := os.MkdirAll(tgtDir, 0755); err != nil {
		t.Fatal(err)
	}
	spec := &ExtensionSpec{Run: []string{"cat"}, Dir: dir, Name: "id", OutputExt: "toml"}
	return srcDir, tgtDir, spec
}

// A regular local file at the generated path must not be clobbered without
// --force — transforms follow the same conflict contract as copy mode.
func TestSyncExtraTransform_ConflictSkippedWithoutForce(t *testing.T) {
	srcDir, tgtDir, spec := transformFixture(t)
	out := filepath.Join(tgtDir, "a.toml")
	if err := os.WriteFile(out, []byte("local edits"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("syncExtraDir: %v", err)
	}
	if res.Synced != 0 || res.Skipped != 1 {
		t.Errorf("Synced=%d Skipped=%d, want 0/1", res.Synced, res.Skipped)
	}
	if data, _ := os.ReadFile(out); string(data) != "local edits" {
		t.Errorf("conflicting file overwritten without --force: %q", data)
	}
}

// With --force the generated output replaces the existing local file.
func TestSyncExtraTransform_ConflictForceOverwrites(t *testing.T) {
	srcDir, tgtDir, spec := transformFixture(t)
	out := filepath.Join(tgtDir, "a.toml")
	if err := os.WriteFile(out, []byte("local edits"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{Force: true})
	if err != nil {
		t.Fatalf("syncExtraDir: %v", err)
	}
	if res.Synced != 1 || res.Skipped != 0 {
		t.Errorf("Synced=%d Skipped=%d, want 1/0", res.Synced, res.Skipped)
	}
	if data, _ := os.ReadFile(out); string(data) != "fresh" {
		t.Errorf("force did not overwrite: %q", data)
	}
}

// An already-up-to-date target is idempotent: counted Synced, never rewritten,
// and not treated as a conflict even without --force.
func TestSyncExtraTransform_IdempotentWhenIdentical(t *testing.T) {
	srcDir, tgtDir, spec := transformFixture(t)
	out := filepath.Join(tgtDir, "a.toml")
	if err := os.WriteFile(out, []byte("fresh"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("syncExtraDir: %v", err)
	}
	if res.Synced != 1 || res.Skipped != 0 {
		t.Errorf("Synced=%d Skipped=%d, want 1/0", res.Synced, res.Skipped)
	}

	manifest := filepath.Join(tgtDir, ManifestFile)
	stamp := time.Unix(1000000000, 0)
	if err := os.Chtimes(manifest, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if _, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(manifest); err != nil || !info.ModTime().Equal(stamp) {
		t.Errorf("unchanged sync rewrote or lost manifest: %v", err)
	}
}

// A symlink left over from a prior merge sync is safe to replace with the
// generated file (auto-replace), no --force required.
func TestSyncExtraTransform_ReplacesLeftoverSymlink(t *testing.T) {
	srcDir, tgtDir, spec := transformFixture(t)
	out := filepath.Join(tgtDir, "a.toml")
	if err := os.Symlink(filepath.Join(srcDir, "a.md"), out); err != nil {
		t.Fatal(err)
	}

	res, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("syncExtraDir: %v", err)
	}
	if res.Synced != 1 || res.Skipped != 0 {
		t.Errorf("Synced=%d Skipped=%d, want 1/0", res.Synced, res.Skipped)
	}
	info, lstatErr := os.Lstat(out)
	if lstatErr != nil {
		t.Fatalf("lstat: %v", lstatErr)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Errorf("expected a regular file, got symlink")
	}
}

// A real directory at the generated path must never be destroyed without
// --force — it is skipped like any copy-mode conflict, contents preserved.
func TestSyncExtraTransform_DirConflictSkippedWithoutForce(t *testing.T) {
	srcDir, tgtDir, spec := transformFixture(t)
	dirAtOutput := filepath.Join(tgtDir, "a.toml")
	if err := os.MkdirAll(dirAtOutput, 0755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(dirAtOutput, "keep.txt")
	if err := os.WriteFile(keep, []byte("precious"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{})
	if err != nil {
		t.Fatalf("syncExtraDir: %v", err)
	}
	if res.Synced != 0 || res.Skipped != 1 {
		t.Errorf("Synced=%d Skipped=%d, want 0/1", res.Synced, res.Skipped)
	}
	info, statErr := os.Stat(dirAtOutput)
	if statErr != nil || !info.IsDir() {
		t.Fatalf("directory must be preserved without --force (statErr=%v)", statErr)
	}
	if data, _ := os.ReadFile(keep); string(data) != "precious" {
		t.Errorf("directory contents destroyed: %q", data)
	}
}

// With --force, a conflicting directory is replaced wholesale by the generated
// file (explicitly defined behavior).
func TestSyncExtraTransform_DirConflictForceReplaces(t *testing.T) {
	srcDir, tgtDir, spec := transformFixture(t)
	dirAtOutput := filepath.Join(tgtDir, "a.toml")
	if err := os.MkdirAll(dirAtOutput, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dirAtOutput, "keep.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := syncExtraDir(srcDir, tgtDir, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{Force: true})
	if err != nil {
		t.Fatalf("syncExtraDir: %v", err)
	}
	if res.Synced != 1 || res.Skipped != 0 {
		t.Errorf("Synced=%d Skipped=%d, want 1/0", res.Synced, res.Skipped)
	}
	info, statErr := os.Lstat(dirAtOutput)
	if statErr != nil {
		t.Fatalf("lstat: %v", statErr)
	}
	if info.IsDir() {
		t.Errorf("expected directory to be replaced by a regular file")
	}
	if data, _ := os.ReadFile(dirAtOutput); string(data) != "fresh" {
		t.Errorf("generated file content = %q, want fresh", data)
	}
}

// Transforms require copy semantics; merge/symlink modes are rejected so the
// API and CLI enforce the same contract.
func TestSyncExtra_TransformRejectsNonCopyMode(t *testing.T) {
	srcDir, tgtDir, spec := transformFixture(t)
	for _, mode := range []string{"merge", "symlink"} {
		if _, err := syncExtraDir(srcDir, tgtDir, mode, config.ExtraTargetConfig{}, spec, ExtraSyncOptions{}); err == nil {
			t.Errorf("mode %q with extension: expected error, got nil", mode)
		}
	}
	// Empty and explicit copy are both accepted.
	for _, mode := range []string{"", "copy"} {
		if _, err := syncExtraDir(srcDir, tgtDir, mode, config.ExtraTargetConfig{}, spec, ExtraSyncOptions{}); err != nil {
			t.Errorf("mode %q with extension: unexpected error: %v", mode, err)
		}
	}
}

func TestBundledCodexAgentExtension_TransformsRequiredFields(t *testing.T) {
	out, err := runBundledCodexAgentExtension(t, "---\nname: \"  reviewer  \"\ndescription: \"  Review PRs for correctness  \"\nmodel: gpt-5.4\n---\nReview code like an owner.\n")
	if err != nil {
		t.Fatalf("codex-agents convert failed: %v\n%s", err, out)
	}

	got := out
	for _, want := range []string{
		`name = "reviewer"`,
		`description = "Review PRs for correctness"`,
		`model = "gpt-5.4"`,
		`developer_instructions = """`,
		`Review code like an owner.`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("converted output missing %q:\n%s", want, got)
		}
	}
}

func TestBundledCodexAgentExtension_DropsClaudeModels(t *testing.T) {
	for _, tc := range []struct {
		name  string
		model string
	}{
		{name: "inherit", model: "inherit"},
		{name: "opus", model: "opus"},
		{name: "sonnet", model: "sonnet"},
		{name: "haiku", model: "haiku"},
		{name: "fable", model: "fable"},
		{name: "case-insensitive-alias", model: "Opus"},
		{name: "claude-sonnet", model: "claude-sonnet-4-5"},
		{name: "claude-opus-date", model: "claude-opus-4-6-20260205"},
		{name: "case-insensitive-claude-prefix", model: "Claude-3-5-Haiku"},
		{name: "quoted-with-spaces", model: `"  sonnet  "`},
		{name: "whitespace-only", model: `"   "`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := "---\nname: reviewer\ndescription: Review PRs\nmodel: " + tc.model + "\n---\nReview code like an owner.\n"
			out, err := runBundledCodexAgentExtension(t, input)
			if err != nil {
				t.Fatalf("codex-agents convert failed: %v\n%s", err, out)
			}
			if strings.Contains(out, "model =") {
				t.Errorf("expected Claude/blank model %s to be omitted, got:\n%s", tc.model, out)
			}
			for _, want := range []string{
				`name = "reviewer"`,
				`description = "Review PRs"`,
				`developer_instructions = """`,
			} {
				if !strings.Contains(out, want) {
					t.Errorf("converted output missing %q:\n%s", want, out)
				}
			}
		})
	}
}

func TestBundledCodexAgentExtension_KeepsNonClaudeModels(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
		want string
	}{
		{name: "gpt-5.4", raw: "gpt-5.4", want: `model = "gpt-5.4"`},
		{name: "o3", raw: "o3", want: `model = "o3"`},
		{name: "codex-model-trimmed", raw: `"  gpt-5.3-codex  "`, want: `model = "gpt-5.3-codex"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := "---\nname: reviewer\ndescription: Review PRs\nmodel: " + tc.raw + "\n---\nReview code like an owner.\n"
			out, err := runBundledCodexAgentExtension(t, input)
			if err != nil {
				t.Fatalf("codex-agents convert failed: %v\n%s", err, out)
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("converted output missing %q:\n%s", tc.want, out)
			}
		})
	}
}

func TestBundledCodexAgentExtension_UsesStemWhenNameIsMissing(t *testing.T) {
	out, err := runBundledCodexAgentExtension(t, "---\ndescription: Review PRs\n---\nReview code like an owner.\n")
	if err != nil {
		t.Fatalf("codex-agents convert failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, `name = "reviewer"`) {
		t.Fatalf("expected missing name to fall back to SS_REL_PATH stem, got:\n%s", out)
	}
}

func TestBundledCodexAgentExtension_RequiresDescription(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
	}{
		{
			name:  "missing",
			input: "# Reviewer\nReview code like an owner.\n",
		},
		{
			name:  "whitespace-only",
			input: "---\ndescription: \"   \"\n---\nReview code like an owner.\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runBundledCodexAgentExtension(t, tc.input)
			if err == nil {
				t.Fatalf("expected missing description to fail, got success:\n%s", out)
			}
			if !strings.Contains(out, "missing required frontmatter 'description'") {
				t.Fatalf("expected missing description error, got:\n%s", out)
			}
		})
	}
}

func TestBundledCodexAgentExtension_RequiresNameAndBody(t *testing.T) {
	for _, tc := range []struct {
		name      string
		input     string
		wantError string
	}{
		{
			name:      "whitespace-only-name",
			input:     "---\nname: \"   \"\ndescription: Review PRs\n---\nReview code like an owner.\n",
			wantError: "missing required field 'name'",
		},
		{
			name:      "empty-body",
			input:     "---\nname: reviewer\ndescription: Review PRs\n---\n",
			wantError: "developer_instructions",
		},
		{
			name:      "whitespace-only-body",
			input:     "---\nname: reviewer\ndescription: Review PRs\n---\n   \n\t\n",
			wantError: "developer_instructions",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runBundledCodexAgentExtension(t, tc.input)
			if err == nil {
				t.Fatalf("expected required field check to fail, got success:\n%s", out)
			}
			if !strings.Contains(out, tc.wantError) {
				t.Fatalf("expected error containing %q, got:\n%s", tc.wantError, out)
			}
		})
	}
}

func TestBundledOpencodeAgentExtension_ConvertsClaudeAgent(t *testing.T) {
	out, err := runBundledExtension(t, "opencode-agents", "---\nname: code-reviewer\ndescription: Reviews code\nmodel: sonnet\ncolor: blue\n---\nReview carefully.\n")
	if err != nil {
		t.Fatalf("opencode-agents convert failed: %v\n%s", err, out)
	}
	// name, a non provider/model-id model and a Claude color are dropped; mode defaults to subagent.
	want := "---\ndescription: Reviews code\nmode: subagent\n---\nReview carefully.\n"
	if out != want {
		t.Errorf("output =\n%s\nwant\n%s", out, want)
	}
}

func TestBundledOpencodeAgentExtension_KeepsOpencodeFields(t *testing.T) {
	input := "---\ndescription: d\nmode: primary\nmodel: anthropic/claude-sonnet-4-5\npermission:\n  edit: deny\n---\nbody\n"
	out, err := runBundledExtension(t, "opencode-agents", input)
	if err != nil {
		t.Fatalf("opencode-agents convert failed: %v\n%s", err, out)
	}
	if out != input {
		t.Errorf("output =\n%s\nwant unchanged\n%s", out, input)
	}
}

// OpenCode refuses to start when an agent has a color it does not accept (#1900).
func TestBundledOpencodeAgentExtension_KeepsOnlyOpencodeColors(t *testing.T) {
	for _, tc := range []struct {
		color string
		keep  bool
	}{
		{`primary`, true},
		{`"accent"`, true},
		{`info # theme color`, true},
		{`"#FF5733"`, true},
		{`'#ff6b6b'`, true},
		{`blue`, false},
		{`"purple"`, false},
		{`"#FFF"`, false},
		{`#FF5733`, false}, // a YAML comment, so OpenCode reads null
	} {
		t.Run(tc.color, func(t *testing.T) {
			line := "color: " + tc.color + "\n"
			out, err := runBundledExtension(t, "opencode-agents", "---\ndescription: d\nmode: subagent\n"+line+"---\nbody\n")
			if err != nil {
				t.Fatalf("opencode-agents convert failed: %v\n%s", err, out)
			}
			want := "---\ndescription: d\nmode: subagent\n---\nbody\n"
			if tc.keep {
				want = "---\ndescription: d\nmode: subagent\n" + line + "---\nbody\n"
			}
			if out != want {
				t.Errorf("output =\n%s\nwant\n%s", out, want)
			}
		})
	}
}

func TestBundledOpencodeAgentExtension_RejectsClaudeTools(t *testing.T) {
	out, err := runBundledExtension(t, "opencode-agents", "---\ndescription: d\ntools: Read, Bash(git log)\n---\nbody\n")
	if err == nil {
		t.Fatalf("expected tools to fail, got success:\n%s", out)
	}
	if !strings.Contains(out, "'tools'") {
		t.Fatalf("expected error naming 'tools', got:\n%s", out)
	}
}

func TestBundledOpencodeAgentExtension_RejectsClaudeToolRestrictions(t *testing.T) {
	for _, field := range []string{"disallowedTools: Bash", "permissionMode: plan"} {
		out, err := runBundledExtension(t, "opencode-agents", "---\ndescription: d\n"+field+"\n---\nbody\n")
		if err == nil {
			t.Errorf("%s: expected failure, got success:\n%s", field, out)
		}
	}
}

func TestBundledOpencodeAgentExtension_RequiresDescription(t *testing.T) {
	out, err := runBundledExtension(t, "opencode-agents", "# Reviewer\nbody\n")
	if err == nil {
		t.Fatalf("expected missing description to fail, got success:\n%s", out)
	}
	if !strings.Contains(out, "missing required frontmatter 'description'") {
		t.Fatalf("expected missing description error, got:\n%s", out)
	}
}

func TestBundledExtensions_InModuleProject(t *testing.T) {
	requireNode(t)
	root := testRepoRoot(t)
	for _, tc := range []struct {
		name string
		want string
	}{
		{"codex-agents", "developer_instructions = \"\"\"\nUse $ARGUMENTS\n\"\"\""},
		{"gemini-commands", "prompt = \"\"\"\nUse {{args}}\n\"\"\""},
		{"opencode-agents", "mode: subagent\n---\nUse $ARGUMENTS\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			if err := os.WriteFile(filepath.Join(project, "package.json"), []byte(`{"type":"module"}`), 0644); err != nil {
				t.Fatal(err)
			}
			extDir := filepath.Join(project, ".skillshare", "extensions", tc.name)
			if err := os.CopyFS(extDir, os.DirFS(filepath.Join(root, "extensions", tc.name))); err != nil {
				t.Fatal(err)
			}
			spec, err := LoadExtensionSpec(extDir, tc.name)
			if err != nil {
				t.Fatal(err)
			}
			src := filepath.Join(project, "reviewer.md")
			if err := os.WriteFile(src, []byte("---\ndescription: Review code\n---\nUse $ARGUMENTS\n"), 0644); err != nil {
				t.Fatal(err)
			}
			out, err := runExtension(spec, src, map[string]string{"SS_REL_PATH": "reviewer.md"})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(out), tc.want) {
				t.Fatalf("output = %q, want %q", out, tc.want)
			}
		})
	}
}

// The text must reach the tool unchanged, so parse the TOML instead of matching it.
func TestBundledTOMLExtensions_KeepBodyText(t *testing.T) {
	for _, ext := range []struct{ name, key string }{
		{"codex-agents", "developer_instructions"},
		{"gemini-commands", "prompt"},
	} {
		for _, tc := range []struct{ name, body string }{
			{"regular expression", `Match \d+`},
			{"windows path", `C:\temp\notes`},
			{"trailing backslash", "make \\\n  build \\"},
			{"double quotes", `Print """ and C:\temp`},
			{"single quotes", `Print ''' and C:\temp`},
			{"both quotes", `Print """", ''' and C:\temp`},
		} {
			t.Run(ext.name+"/"+tc.name, func(t *testing.T) {
				got := convertBundledTOML(t, ext.name, "---\ndescription: d\n---\n"+tc.body+"\n")
				if want := tc.body + "\n"; got[ext.key] != want {
					t.Errorf("%s = %q, want %q", ext.key, got[ext.key], want)
				}
			})
		}
	}
}

func TestBundledTOMLExtensions_ReadBlockDescriptions(t *testing.T) {
	for _, ext := range []string{"codex-agents", "gemini-commands"} {
		for _, tc := range []struct{ name, frontmatter, want string }{
			{"folded", "description: >\n  Reviews code.\n  Use when: a PR opens.\n\n  Second paragraph.", "Reviews code. Use when: a PR opens.\nSecond paragraph."},
			{"folded keeps indented lines", "description: >-\n  Examples:\n    - one\n    - two\n  Done.", "Examples:\n  - one\n  - two\nDone."},
			{"literal", "description: |\n  Reviews code.\n    Indented.\n\n  Last.\n", "Reviews code.\n  Indented.\n\nLast."},
			{"indentation indicator", "description: |2-\n    Example:\n  Reviews code.", "  Example:\nReviews code."},
			{"header comment", "description: > # note\n  Reviews\n  code.", "Reviews code."},
			{"windows line endings", "description: >\r\n  Reviews\r\n  code.\r", "Reviews code."},
		} {
			t.Run(ext+"/"+tc.name, func(t *testing.T) {
				got := convertBundledTOML(t, ext, "---\n"+tc.frontmatter+"\nname: after\n---\nbody\n")
				want := tc.want
				if ext == "codex-agents" {
					want = strings.TrimSpace(want) // its convert.js trims the description
					if got["name"] != "after" {
						t.Errorf("name = %q, want the key after the block", got["name"])
					}
				}
				if got["description"] != want {
					t.Errorf("description = %q, want %q", got["description"], want)
				}
			})
		}
	}
}

func TestBundledGeminiCommandExtension_KeepsDollarAmounts(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"Use $ARGUMENTS", "Use {{args}}"},
		{"Compare $0, $1 and $9.", "Compare {{args}}, {{args}} and {{args}}."},
		{"240 hours × $150/hour = $36,000", "240 hours × $150/hour = $36,000"},
		{"Pay $1,500 or $0.5M", "Pay $1,500 or $0.5M"},
	} {
		t.Run(tc.body, func(t *testing.T) {
			got := convertBundledTOML(t, "gemini-commands", "---\ndescription: d\n---\n"+tc.body+"\n")
			if want := tc.want + "\n"; got["prompt"] != want {
				t.Errorf("prompt = %q, want %q", got["prompt"], want)
			}
		})
	}
}

func convertBundledTOML(t *testing.T, name, input string) map[string]string {
	t.Helper()
	out, err := runBundledExtension(t, name, input)
	if err != nil {
		t.Fatalf("%s convert failed: %v\n%s", name, err, out)
	}
	var doc map[string]string
	if err := toml.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("invalid TOML: %v\n%s", err, out)
	}
	return doc
}

func runBundledCodexAgentExtension(t *testing.T, input string) (string, error) {
	t.Helper()
	return runBundledExtension(t, "codex-agents", input)
}

// runBundledExtension runs extensions/<name>/convert.js over input and returns
// its combined output.
func runBundledExtension(t *testing.T, name, input string) (string, error) {
	t.Helper()
	node := requireNode(t)
	root := testRepoRoot(t)

	cmd := exec.Command(node, filepath.Join(root, "extensions", name, "convert.js"))
	cmd.Env = append(os.Environ(), "SS_REL_PATH=reviewer.md")
	cmd.Stdin = strings.NewReader(input)

	out, err := cmd.CombinedOutput()
	return string(out), err
}

func requireNode(t *testing.T) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available; skipping bundled JavaScript extension check")
	}
	return node
}

func testRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find repo root")
		}
		dir = parent
	}
}

func TestExtraTransformForceKeepsOtherSource(t *testing.T) {
	src, dst, spec := transformFixture(t)
	other := filepath.Join(dst, "a.toml", "team")
	if err := os.MkdirAll(other, 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(other, "rule.md")
	if err := os.WriteFile(file, []byte("Team"), 0644); err != nil {
		t.Fatal(err)
	}
	mine := config.ExtraConfig{Name: "mine", Source: src}
	check := config.NewExtraDirectoryCheck([]config.ExtraConfig{mine, {Name: "team", Source: other}},
		func(e config.ExtraConfig) string { return e.Source }, func(p string) string { return p })
	res, err := SyncExtraTarget(mine, config.ExtraTargetConfig{}, src, dst, "copy", spec, ExtraSyncOptions{Force: true, CheckDir: check})
	if err != nil || len(res.Errors) == 0 || !strings.Contains(res.Errors[0], "team") {
		t.Errorf("expected conflict with team, result=%+v err=%v", res, err)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "Team" {
		t.Fatalf("team source changed: %q, %v", data, err)
	}
}
