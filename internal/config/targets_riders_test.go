package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setRiderHome(t *testing.T, home string) {
	t.Helper()
	setHome(t, home)
	t.Setenv("PATH", home)
	t.Setenv("GEMINI_CLI_HOME", "")
}

func riderNames(riders []InstructionsRider) string {
	names := make([]string, len(riders))
	for i, r := range riders {
		names[i] = r.Name
	}
	return strings.Join(names, ",")
}

func TestInstructionRiders_CodexDetected(t *testing.T) {
	home := t.TempDir()
	setRiderHome(t, home)
	os.MkdirAll(filepath.Join(home, ".codex"), 0755)

	riders := InstructionRiders("universal", map[string]TargetConfig{"universal": {Path: "~/.agents/skills"}})
	if riderNames(riders) != "codex" || riders[0].Path != filepath.Join(home, ".codex", "AGENTS.md") || riders[0].Via != "universal" {
		t.Errorf("riders = %+v", riders)
	}
}

func TestInstructionRiders_CodexNotInstalled(t *testing.T) {
	setRiderHome(t, t.TempDir())
	if riders := InstructionRiders("universal", map[string]TargetConfig{"universal": {Path: "~/.agents/skills"}}); len(riders) != 0 {
		t.Errorf("riders = %+v, want none", riders)
	}
}

func TestInstructionRiders_CodexConfigured(t *testing.T) {
	home := t.TempDir()
	setRiderHome(t, home)
	os.MkdirAll(filepath.Join(home, ".codex"), 0755)

	targets := map[string]TargetConfig{"universal": {Path: "~/.agents/skills"}, "codex": {Path: "~/.agents/skills"}}
	if riders := InstructionRiders("universal", targets); len(riders) != 0 {
		t.Errorf("riders = %+v, want none", riders)
	}
}

func TestInstructionRiders_SortedByName(t *testing.T) {
	home := t.TempDir()
	setRiderHome(t, home)
	os.MkdirAll(filepath.Join(home, ".codex"), 0755)
	os.MkdirAll(filepath.Join(home, ".config", "goose"), 0755)

	if got := riderNames(InstructionRiders("universal", map[string]TargetConfig{"universal": {Path: "~/.agents/skills"}})); got != "codex,goose" {
		t.Errorf("riders = %s, want codex,goose", got)
	}
}

// A tool that also scans the shared folder (Gemini, Pi) reads its skills too,
// and counts as installed when its own install signal exists.
func TestInstructionRiders_AlsoScansTools(t *testing.T) {
	home := t.TempDir()
	setRiderHome(t, home)
	os.MkdirAll(filepath.Join(home, ".gemini"), 0755)
	if err := os.WriteFile(filepath.Join(home, ".gemini", "installation_id"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(home, ".pi", "agent"), 0755)

	riders := InstructionRiders("universal", map[string]TargetConfig{"universal": {Path: "~/.agents/skills"}})
	if got := riderNames(riders); got != "gemini,pi" {
		t.Errorf("riders = %s, want gemini,pi", got)
	}
}

// Zed has no detect entry and its skills folder is the shared one, so the
// folder of its instruction file tells whether it is installed.
func TestInstructionRiders_DetectedByInstructionFolder(t *testing.T) {
	home := t.TempDir()
	setRiderHome(t, home)
	os.MkdirAll(filepath.Join(home, ".agents", "skills"), 0755)
	os.MkdirAll(filepath.Join(home, ".config", "zed"), 0755)

	if got := riderNames(InstructionRiders("universal", map[string]TargetConfig{"universal": {Path: "~/.agents/skills"}})); got != "zed" {
		t.Errorf("riders = %s, want zed", got)
	}
}

// Antigravity reads Gemini's GEMINI.md (same_as gemini); one file is listed
// once, under the tool that owns it.
func TestInstructionRiders_OneEntryPerFile(t *testing.T) {
	home := t.TempDir()
	setRiderHome(t, home)
	os.MkdirAll(filepath.Join(home, ".gemini", "config"), 0755)

	targets := map[string]TargetConfig{"universal": {Path: "~/.agents/skills"}}
	if got := riderNames(InstructionRiders("universal", targets)); got != "" {
		t.Errorf("Antigravity alone should not add Gemini, got %s", got)
	}
	if err := os.WriteFile(filepath.Join(home, ".gemini", "installation_id"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if got := riderNames(InstructionRiders("universal", targets)); got != "gemini" {
		t.Errorf("riders = %s, want gemini", got)
	}
}

// With gemini configured, GEMINI.md is managed on gemini's page, so
// Antigravity, which reads that same file, is not listed under universal.
func TestInstructionRiders_FileOfConfiguredTarget(t *testing.T) {
	home := t.TempDir()
	setRiderHome(t, home)
	os.MkdirAll(filepath.Join(home, ".gemini", "config"), 0755)

	targets := map[string]TargetConfig{"universal": {Path: "~/.agents/skills"}, "gemini": {Path: "~/.gemini/skills"}}
	if riders := InstructionRiders("universal", targets); len(riders) != 0 {
		t.Errorf("riders = %s, want none", riderNames(riders))
	}
}

// codex writes to ~/.agents/skills too, but riders belong on universal's page:
// with universal not configured, codex's page lists none.
func TestInstructionRiders_OnlyUniversal(t *testing.T) {
	home := t.TempDir()
	setRiderHome(t, home)
	os.MkdirAll(filepath.Join(home, ".agents", "skills"), 0755)
	os.MkdirAll(filepath.Join(home, ".config", "zed"), 0755)
	targets := map[string]TargetConfig{"codex": {Path: "~/.agents/skills"}}
	if riders := InstructionRiders("codex", targets); len(riders) != 0 {
		t.Errorf("riders = %s, want none", riderNames(riders))
	}
}

func TestInstructionReaders_Universal(t *testing.T) {
	home, _ := os.UserHomeDir()
	it := InstructionsTarget{Path: filepath.Join(home, ".agents", "AGENTS.md")}
	if got := strings.Join(WithSharedReaders("universal", it, nil, false).ReadBy, ","); got != "cline,crow,jazz,warp" {
		t.Errorf("readers = %s, want cline,crow,jazz,warp", got)
	}
}

// With PI_CODING_AGENT_DIR set, Pi and OMP read one AGENTS.md, listed once under OMP.
// Pi does not read @import lines, so the entry must not offer them.
func TestInstructionRiders_FileOfPiAndOMP(t *testing.T) {
	home := t.TempDir()
	setRiderHome(t, home)
	os.MkdirAll(filepath.Join(home, ".omp", "agent"), 0755)
	os.MkdirAll(filepath.Join(home, ".pi", "agent"), 0755)
	t.Setenv("PI_CODING_AGENT_DIR", filepath.Join(home, "agent"))
	os.MkdirAll(filepath.Join(home, "agent"), 0755)

	for _, r := range InstructionRiders("universal", map[string]TargetConfig{"universal": {Path: "~/.agents/skills"}}) {
		if r.Name == "omp" {
			if r.Import || r.NoImport != "pi" {
				t.Errorf("import = %v, blocked by %q; want false, pi", r.Import, r.NoImport)
			}
			return
		}
	}
	t.Error("omp is not listed")
}

func TestInstructionReaders_ReplacingLinkKeepsDownstreamReaders(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	if err := os.WriteFile(filepath.Join(home, "shared"), []byte("rules"), 0644); err != nil {
		t.Fatal(err)
	}
	for name, dest := range map[string]string{"claude": "shared", "middle": "claude", "codex": "middle", "other": "shared"} {
		if err := os.Symlink(dest, filepath.Join(home, name)); err != nil {
			t.Skip(err)
		}
	}
	targets := map[string]TargetConfig{}
	for _, name := range []string{"codex", "other"} {
		targets[name] = TargetConfig{Instructions: &TargetInstructionsConfig{Path: filepath.Join(home, name)}}
	}
	it := InstructionsTarget{Path: filepath.Join(home, "claude"), Import: true}
	got := WithSharedReaders("claude", it, targets, true)
	if got.Import || got.NoImport != "codex" || strings.Join(got.ReadBy, ",") != "codex" {
		t.Errorf("replacing link: %+v", got)
	}
	if readers := WithSharedReaders("claude", it, targets, false).ReadBy; strings.Join(readers, ",") != "codex,other" {
		t.Errorf("writing through link: %v", readers)
	}
}
