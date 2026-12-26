package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillsCell_ConflictBrokenLinkSaysMissing(t *testing.T) {
	tmp := t.TempDir()
	gone := filepath.Join(tmp, "gone")
	existing := filepath.Join(tmp, "existing")
	if err := os.MkdirAll(existing, 0o755); err != nil {
		t.Fatal(err)
	}

	brokenLink := filepath.Join(tmp, "broken-skills")
	if err := os.Symlink(gone, brokenLink); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	liveLink := filepath.Join(tmp, "live-skills")
	if err := os.Symlink(existing, liveLink); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	brokenCell := skillsCell(targetStatusResult{statusStr: "conflict"}, brokenLink, "merge", 1)
	if !strings.Contains(brokenCell.text, "broken link") || !strings.Contains(brokenCell.text, gone) {
		t.Errorf("broken target cell = %q, want broken link pointing to %q", brokenCell.text, gone)
	}

	liveCell := skillsCell(targetStatusResult{statusStr: "conflict"}, liveLink, "symlink", 1)
	if strings.Contains(liveCell.text, "broken") || !strings.Contains(liveCell.text, "links to ") {
		t.Errorf("live conflict cell = %q, want links to ...", liveCell.text)
	}
}
