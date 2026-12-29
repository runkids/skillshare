package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	xansi "github.com/charmbracelet/x/ansi"

	"skillshare/internal/trash"
)

func TestTrashTUIRestoreDestination_UsesAgentDestination(t *testing.T) {
	model := newTrashTUIModel(nil, "", "", "/tmp/skills", "/tmp/agents", "", "global")
	model.confirmEntries = []trash.TrashEntry{{Name: "tutor", Kind: "agent"}}

	// The destination is shown home-relative, and CI sandboxes use /tmp as HOME.
	got := model.restoreDestination()
	if got != shortenPath("/tmp/agents") {
		t.Fatalf("agent restore should go to the agent destination only, got %q", got)
	}
}

func TestTrashTUIRestoreDestination_ShowsMixedDestinations(t *testing.T) {
	model := newTrashTUIModel(nil, "", "", "/tmp/skills", "/tmp/agents", "", "global")
	model.confirmEntries = []trash.TrashEntry{{Name: "demo-skill", Kind: "skill"}, {Name: "tutor", Kind: "agent"}}

	got := model.restoreDestination()
	if !strings.Contains(got, "skills to "+shortenPath("/tmp/skills")) || !strings.Contains(got, "agents to "+shortenPath("/tmp/agents")) {
		t.Fatalf("mixed restore should name both destinations, got %q", got)
	}
}

func TestTrashTUIRestoreDestination_NamesThePluginCopiesFolder(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "/state")
	m := trashTUIModel{
		destDir:        "/skills",
		confirmEntries: []trash.TrashEntry{{Name: trash.PluginCopyName("0123456789abcdef", "skillshare-demo-0123456789abcdef")}},
	}
	want := shortenPath(trash.PluginCopiesDir())
	if got := m.restoreDestination(); got != want {
		t.Fatalf("restoreDestination() = %q, want %q", got, want)
	}
	m.confirmEntries = append(m.confirmEntries, trash.TrashEntry{Name: "demo"})
	if got := m.restoreDestination(); got != "skills to "+shortenPath("/skills")+", plugin copies to "+want {
		t.Fatalf("restoreDestination() = %q", got)
	}
}

// Regression for #1814: after a restore the list of skills also showed agents,
// and emptying it deleted them for good.
func TestTrashTUIReload_KeepsToTheListedKind(t *testing.T) {
	skills, agents := t.TempDir(), t.TempDir()
	for _, dir := range []string{filepath.Join(skills, "one_2026-01-02_03-04-05"), filepath.Join(agents, "tutor_2026-01-02_03-04-05")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for kind, want := range map[resourceKindFilter]string{kindSkills: "skill", kindAgents: "agent", kindAll: "agent skill"} {
		m := newTrashTUIModel(nil, skills, agents, t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "config.yaml"), "global")
		m.kind = kind
		m.confirmAction = "delete"
		_, cmd := m.startOperation()
		var got []string
		for _, c := range cmd().(tea.BatchMsg) {
			if done, ok := c().(trashOpDoneMsg); ok {
				for _, e := range done.reloadedItems {
					got = append(got, e.Kind)
				}
			}
		}
		slices.Sort(got)
		if strings.Join(got, " ") != want {
			t.Errorf("kind %v reloads %v, want %s", kind, got, want)
		}
	}
}

func TestTrashTUIDeleteWithoutSelectionAsksAboutTheCursorRow(t *testing.T) {
	model := newTrashTUIModel([]trash.TrashEntry{{Name: "old-tool"}, {Name: "another"}}, "", "", "/tmp/skills", "/tmp/agents", "", "global")

	next, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	got := next.(trashTUIModel)

	if !got.confirming || len(got.confirmEntries) != 1 || got.confirmEntries[0].Name != "old-tool" {
		t.Fatalf("d with nothing selected should ask about the row under the cursor; confirming=%v entries=%v", got.confirming, got.confirmEntries)
	}
}

func TestTrashEnter_OpensTheTrashedFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: old-tool\n---\n# Old tool\n\nKept for reference.\n"), 0644); err != nil {
		t.Fatal(err)
	}
	model := newTrashTUIModel([]trash.TrashEntry{{Name: "old-tool", Path: dir}}, "", "", "/tmp/skills", "/tmp/agents", "", "global")
	next, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyEnter})
	view := xansi.Strip(next.View())

	if !strings.Contains(view, "skillshare trash · old-tool · SKILL.md") || !strings.Contains(view, "Kept for reference.") {
		t.Fatalf("enter should open the trashed skill's SKILL.md:\n%s", view)
	}
}

func TestTrashEnter_KeepsLinkDetails(t *testing.T) {
	checkout := t.TempDir()
	link := filepath.Join(t.TempDir(), "_dev-skills")
	if err := os.Symlink(checkout, link); err != nil {
		t.Skip(err)
	}
	model := newTrashTUIModel([]trash.TrashEntry{{Name: "_dev-skills", Path: link, LinkTarget: checkout}}, "", "", "", "", "", "global")
	next, _ := model.Update(tea.WindowSizeMsg{Width: 160, Height: 30})
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got := next.(trashTUIModel)
	if got.browser != nil {
		t.Fatal("enter must not browse a trashed link's live target")
	}
	if view := xansi.Strip(got.View()); !strings.Contains(view, "Link") || strings.Contains(view, "open files") {
		t.Fatalf("expected link details without open-files hint:\n%s", view)
	}
}

func TestTrashDetail_ShowsEscapeSequencesInThePreviewAsSymbols(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# Old\n\x1b]0;pwned\x07\n"), 0644); err != nil {
		t.Fatal(err)
	}
	model := newTrashTUIModel(nil, "", "", "/tmp/skills", "/tmp/agents", "", "global")
	got := model.renderTrashDetailPanel(trash.TrashEntry{Name: "old", Path: dir}, 80)

	if strings.Contains(got, "\x1b]") || !strings.Contains(xansi.Strip(got), "␛]0;pwned␇") {
		t.Fatalf("the preview should show escape sequences as symbols, got %q", got)
	}
}
