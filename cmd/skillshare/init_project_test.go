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
