package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The picker lists every tool: the ones found in the project, then
// universal, then the rest. huh opens the list scrolled to the first checked
// row, so anything above it would start off screen.
func TestPickerOrder_FoundThenUniversal(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}

	choices := pickerOrder(projectTargetChoices(detectProjectCLIDirectories(root)))

	if len(choices) != len(listAllProjectTargets()) {
		t.Fatalf("got %d choices, want every project target", len(choices))
	}
	if got := []string{choices[0].name, choices[1].name}; !slices.Equal(got, []string{"claude", "universal"}) {
		t.Errorf("first rows = %v, want [claude universal]", got)
	}
}

// A long universal row would be cut at the terminal edge and hide the tools
// it serves, so the note above the list names every one of them.
func TestPickerNote_NamesEveryUniversalTool(t *testing.T) {
	choices := projectTargetChoices(nil)
	note := pickerNote(choices)
	for _, c := range choices {
		if c.name != "universal" {
			continue
		}
		for _, m := range c.members {
			if !strings.Contains(note, m) {
				t.Errorf("note %q does not name %s", note, m)
			}
		}
		if strings.Contains(pickerLabel(c), c.members[0]) {
			t.Errorf("universal row %q still lists its tools", pickerLabel(c))
		}
		return
	}
	t.Fatal("no universal project target")
}

// A project's .codex/ (config.toml, hooks.json) belongs to Codex. It must not
// pick xcode-codex, the assistant inside Xcode, which shares the folder name
// (issues #1904 and #1774). The shared .agents/skills folder is offered instead.
func TestDetectProjectCLIDirectories_CodexProjectOffersUniversal(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".codex"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".codex", "config.toml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	got := detectProjectCLIDirectories(root)
	var names []string
	for _, d := range got {
		names = append(names, d.name)
	}
	if !slices.Equal(names, []string{"universal"}) {
		t.Fatalf("detected %v, want [universal] for a project with .codex/config.toml", names)
	}
	if names[0] == "universal" {
		if err := performProjectInit(root, projectInitOptions{}); err != nil {
			t.Fatalf("init -p failed: %v", err)
		}
		cfg, err := os.ReadFile(filepath.Join(root, ".skillshare", "config.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(cfg), "- universal") || strings.Contains(string(cfg), "xcode-codex") {
			t.Errorf("project config targets = %s, want universal, not xcode-codex", cfg)
		}
	}
}

// Most repositories have .github/ for workflows. Only Copilot files in it mark
// a Copilot project; .github/workflows alone does not (issue #1774).
func TestDetectProjectCLIDirectories_GitHubFolderAloneIsNotCopilot(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".github", "workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := detectProjectCLIDirectories(root); len(got) != 0 {
		t.Errorf("detected %v for a repository with only .github/workflows", got)
	}
	if err := os.WriteFile(filepath.Join(root, ".github", "copilot-instructions.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	got := detectProjectCLIDirectories(root)
	if len(got) != 1 || got[0].name != "copilot" {
		t.Errorf("detected %v with .github/copilot-instructions.md, want [copilot]", got)
	}
}

func TestDetectProjectCLIDirectories_ExistingSkillsAndCopilotInstructions(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{".codex/skills/example/SKILL.md", "universal"},
		{".claude/skills/example/SKILL.md", "claude"},
		{".github/instructions/go.instructions.md", "copilot"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, tc.path)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			got := detectProjectCLIDirectories(root)
			if len(got) != 1 || got[0].name != tc.want {
				t.Errorf("detected %v, want only %s", got, tc.want)
			}
		})
	}
}

// A project with both .claude/ and .agents/ still finds both rows once.
func TestDetectProjectCLIDirectories_ClaudeAndAgents(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{".claude", ".agents"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var names []string
	for _, d := range detectProjectCLIDirectories(root) {
		names = append(names, d.name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"claude", "universal"}) {
		t.Errorf("detected %v, want [claude universal]", names)
	}
}
