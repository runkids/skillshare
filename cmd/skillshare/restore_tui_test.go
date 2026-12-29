package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	xansi "github.com/charmbracelet/x/ansi"

	"skillshare/internal/backup"
	"skillshare/internal/config"
)

func testRestoreModel() restoreTUIModel {
	m := newRestoreTUIModel([]backup.TargetBackupSummary{
		{Entry: backup.SkillsEntry("claude"), BackupCount: 2, Latest: time.Now(), Oldest: time.Now()},
	}, "", nil, "")
	m.termWidth = 120
	return m
}

func TestRestoreTitleLine_NamesTheChosenTarget(t *testing.T) {
	m := testRestoreModel()
	if got := xansi.Strip(m.renderTitleLine()); !strings.Contains(got, "1 target") {
		t.Fatalf("target phase title %q should count targets", got)
	}
	m.selectedTarget = backup.SkillsEntry("claude")
	m.versionItems = []backup.BackupVersion{{Label: "2026-10-03 16:00"}, {Label: "2026-10-02 09:00"}}
	if got := xansi.Strip(m.renderTitleLine()); !strings.Contains(got, "claude") || !strings.Contains(got, "2 backups") {
		t.Fatalf("version phase title %q should name the target and count its backups", got)
	}
}

// Regression for #2031: names alone are compared, so an edited skill was shown
// as the same one, and the restore replaced the edit.
func TestRestoreDetail_SaysThatEditsAreNotCompared(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "pdf"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := testRestoreModel()
	m.selectedTarget = backup.SkillsEntry("claude")
	m.targets = map[string]config.TargetConfig{"claude": {Skills: &config.ResourceTargetConfig{Path: dir}}}
	for _, names := range [][]string{{"pdf"}, {"docx", "pdf"}} {
		got := strings.ToLower(xansi.Strip(m.renderVersionDetail(backup.BackupVersion{SkillCount: len(names), SkillNames: names, TotalSize: -1})))
		if !strings.Contains(got, "edits are not compared") {
			t.Errorf("backup of %v does not say that edits are not compared:\n%s", names, got)
		}
	}
}

func TestRestoreDeleteAsksOnTheKeyLine(t *testing.T) {
	m := testRestoreModel()
	m.phase = phaseConfirm
	m.confirmAction = "delete"
	m.selectedTarget = backup.SkillsEntry("claude")
	m.selectedVersion = &backup.BackupVersion{Label: "2026-10-03 16:00", SkillCount: 3, TotalSize: -1}

	got := xansi.Strip(m.renderBottom())
	if !strings.Contains(got, "Delete backup 2026-10-03 16:00?") || !strings.Contains(got, "3 skills") {
		t.Fatalf("delete confirmation should name the backup and its skills, got %q", got)
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	if next.(restoreTUIModel).phase != phaseVersionList {
		t.Fatal("n should go back to the backups")
	}
}

// Regression for #1451: the TUI read the kind from the folder name, so the skills
// of a target named claude-agents replaced the agents of claude.
func TestRestoreTUI_SharedNameAndOtherFolder(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "backups")
	agents, skills, moved := filepath.Join(root, "agents"), filepath.Join(root, "skills"), filepath.Join(root, "moved")
	for path, content := range map[string]string{
		filepath.Join(agents, "writer.md"):        "agent",
		filepath.Join(skills, "mine", "SKILL.md"): "skill",
		filepath.Join(moved, "other", "SKILL.md"): "other",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := backup.CreateInDir(dir, backup.SkillsEntry("claude-agents"), skills, ""); err != nil {
		t.Fatal(err)
	}
	open := func(skillsPath string) restoreTUIModel {
		summaries, err := backup.ListTargetsWithBackups(dir, backup.EntryIn)
		if err != nil {
			t.Fatal(err)
		}
		m := newRestoreTUIModel(summaries, dir, map[string]config.TargetConfig{
			"claude":        {Agents: &config.ResourceTargetConfig{Path: agents}},
			"claude-agents": {Skills: &config.ResourceTargetConfig{Path: skillsPath}},
		}, filepath.Join(root, "config.yaml"))
		var next tea.Model = m
		for _, msg := range []tea.Msg{tea.WindowSizeMsg{Width: 160, Height: 40}, tea.KeyMsg{Type: tea.KeyEnter}, tea.KeyMsg{Type: tea.KeyEnter}} {
			next, _ = next.Update(msg)
		}
		return next.(restoreTUIModel)
	}
	restore := func(m restoreTUIModel) error {
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
		for _, c := range cmd().(tea.BatchMsg) {
			if done, ok := c().(restoreDoneMsg); ok {
				return done.err
			}
		}
		t.Fatal("no restore ran")
		return nil
	}

	m := open(skills)
	if m.phase != phaseConfirm || m.otherFolder != "" {
		t.Fatalf("phase %v, other folder %q; want a plain confirmation", m.phase, m.otherFolder)
	}
	if err := restore(m); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(agents, "writer.md")); err != nil {
		t.Errorf("the agents of claude were replaced: %v", err)
	}

	m = open(moved)
	if got := xansi.Strip(m.renderBottom()); !strings.Contains(got, "made from another folder") || !strings.Contains(got, filepath.Base(skills)) {
		t.Errorf("confirmation %q does not name the folder the backup was made from", got)
	}
	if next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd != nil || next.(restoreTUIModel).phase != phaseConfirm {
		t.Error("Enter answered the question about the other folder")
	}
	if err := restore(m); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(moved, "mine", "SKILL.md")); err != nil {
		t.Errorf("a confirmed restore into another folder: %v", err)
	}

	// A question left with n is not an answer for the next backup.
	m = open(skills)
	m.phase, m.otherFolder = phaseVersionList, moved
	if next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter}); next.(restoreTUIModel).otherFolder != "" {
		t.Error("the other folder of an earlier question is still accepted")
	}

	// Backups of older versions do not say which of the two they hold.
	records, _ := filepath.Glob(filepath.Join(dir, "*", ".*.origin.json"))
	if len(records) != 1 || os.Remove(records[0]) != nil {
		t.Fatalf("records = %v, want one to remove", records)
	}
	m = open(skills)
	if m.phase == phaseConfirm || !strings.Contains(m.resultMsg, "may hold the skills of claude-agents instead") {
		t.Errorf("phase %v, message %q; want the backup refused", m.phase, m.resultMsg)
	}

	// With the agents of claude gone from the config, it is what the name says.
	m = open(skills)
	delete(m.targets, "claude")
	if err := m.checkRestore(); err != nil || m.restoreDest() != skills {
		t.Errorf("only claude-agents configured: %v into %q, want %q", err, m.restoreDest(), skills)
	}
	if got := xansi.Strip(m.renderVersionDetail(*m.selectedVersion)); !strings.Contains(got, "the skills of claude-agents") {
		t.Errorf("the details do not say what the backup holds: %q", got)
	}
}

func TestRestoreTUI_DeleteLeavesNoRecord(t *testing.T) {
	root := t.TempDir()
	dir, skills := filepath.Join(root, "backups"), filepath.Join(root, "skills")
	if err := os.MkdirAll(filepath.Join(skills, "mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skills, "mine", "SKILL.md"), []byte("skill"), 0o644); err != nil {
		t.Fatal(err)
	}
	at := time.Now()
	kept, err := backup.CreateInDirAt(dir, backup.SkillsEntry("codex"), skills, "", at)
	if err != nil {
		t.Fatal(err)
	}
	path, err := backup.CreateInDirAt(dir, backup.SkillsEntry("claude"), skills, "", at)
	if err != nil {
		t.Fatal(err)
	}
	m := newRestoreTUIModel(nil, dir, nil, filepath.Join(root, "config.yaml"))
	m.phase, m.confirmAction = phaseConfirm, "delete"
	m.selectedTarget = backup.SkillsEntry("claude")
	m.selectedVersion = &backup.BackupVersion{Dir: path}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	for _, c := range cmd().(tea.BatchMsg) {
		c()
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*claude*")); len(left) != 0 {
		t.Errorf("the deleted backup left %v behind", left)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Errorf("the other target of the snapshot is gone: %v", err)
	}
}

// A backup made while the question is open is not the one that was agreed to.
func TestRestoreEntry_AnswerIsForTheBackupShown(t *testing.T) {
	root := t.TempDir()
	dir, one, two := filepath.Join(root, "backups"), filepath.Join(root, "one"), filepath.Join(root, "two")
	for path, content := range map[string]string{filepath.Join(one, "a.md"): "one", filepath.Join(two, "a.md"): "two"} {
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(content), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	entry := backup.AgentsEntry("claude")
	shown, err := backup.CreateInDirAt(dir, entry, one, "", time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Dir(shown), past, past); err != nil {
		t.Fatal(err)
	}

	in, answer, inErr := os.Pipe()
	out, printed, outErr := os.Pipe()
	if err := errors.Join(inErr, outErr); err != nil {
		t.Fatal(err)
	}
	stdin, stdout := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = in, printed
	defer func() { os.Stdin, os.Stdout = stdin, stdout }()
	done := make(chan error, 1)
	go func() {
		err := restoreEntry(dir, entry, two, true, restoreOptions{force: true})
		printed.Close()
		done <- err
	}()
	var seen strings.Builder
	for buf := make([]byte, 256); !strings.Contains(seen.String(), "[y/N]"); {
		n, err := out.Read(buf)
		if err != nil {
			t.Fatalf("no question in %q: %v", seen.String(), err)
		}
		seen.Write(buf[:n])
	}
	if _, err := backup.CreateInDirAt(dir, entry, two, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := answer.WriteString("y\n"); err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, out)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(two, "a.md")); string(got) != "one" {
		t.Errorf("restored %q, want the backup the question was about", got)
	}
}

func TestJoinRestoreResults(t *testing.T) {
	const skills, agents = backup.KindSkills, backup.KindAgents
	failed := errors.New("failed")
	for _, tc := range []struct {
		name     string
		results  map[backup.Kind]error
		declined string
		want     error
	}{
		{"both declined", map[backup.Kind]error{skills: errRestoreDeclined, agents: errRestoreDeclined}, "", errRestoreDeclined},
		{"only skills, declined", map[backup.Kind]error{skills: errRestoreDeclined}, "", errRestoreDeclined},
		{"agents declined", map[backup.Kind]error{skills: nil, agents: errRestoreDeclined}, "agents", nil},
		{"skills declined, agents failed", map[backup.Kind]error{skills: errRestoreDeclined, agents: failed}, "skills", failed},
		{"both restored", map[backup.Kind]error{skills: nil, agents: nil}, "", nil},
	} {
		declined, err := joinRestoreResults(tc.results)
		if declined != tc.declined || !errors.Is(err, tc.want) || tc.want == nil && err != nil {
			t.Errorf("%s: %q, %v; want %q, %v", tc.name, declined, err, tc.declined, tc.want)
		}
	}
}

// A "no" in a terminal is an answer, not a failure; without one a script has to notice.
func TestRestoreEntry_Declined(t *testing.T) {
	root := t.TempDir()
	dir, one, two := filepath.Join(root, "backups"), filepath.Join(root, "one"), filepath.Join(root, "two")
	if err := errors.Join(os.MkdirAll(one, 0o755), os.WriteFile(filepath.Join(one, "a.md"), []byte("one"), 0o644)); err != nil {
		t.Fatal(err)
	}
	entry := backup.AgentsEntry("claude")
	if _, err := backup.CreateInDir(dir, entry, one, ""); err != nil {
		t.Fatal(err)
	}
	in, answer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	answer.Close() // end of input takes the default, no
	stdin, ask := os.Stdin, canAsk
	os.Stdin = in
	defer func() { os.Stdin, canAsk = stdin, ask }()
	for _, terminal := range []bool{true, false} {
		canAsk = func() bool { return terminal }
		if err := restoreEntry(dir, entry, two, true, restoreOptions{}); err == nil || (err == errRestoreDeclined) != terminal {
			t.Errorf("terminal %v: %v", terminal, err)
		}
	}
}

// Backups of older versions do not say what they hold; the config does.
func TestEntryReader_BackupsWithoutARecord(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "2025-01-01_00-00-00", "work-agents", "mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	targets := map[string]config.TargetConfig{"work-agents": {}}
	read := entryReader(targets)
	summaries, err := backup.ListTargetsWithBackups(dir, read)
	if err != nil || len(summaries) != 1 || summaries[0].Entry != backup.SkillsEntry("work-agents") {
		t.Errorf("summaries = %+v, %v; want the skills of work-agents", summaries, err)
	}
	backups, err := backup.ListInDir(dir)
	if err != nil || len(backups) != 1 {
		t.Fatalf("backups = %+v, %v", backups, err)
	}
	if got := backupLabels(backups[0], read); got[0] != "work-agents (skills)" {
		t.Errorf("label = %q, want it marked as skills", got[0])
	}

	// The list of its backups opens from the target list.
	model := newRestoreTUIModel(summaries, dir, targets, filepath.Join(dir, "config.yaml"))
	next, _ := model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m := next.(restoreTUIModel); m.phase != phaseVersionList || len(m.versionItems) != 1 {
		t.Errorf("phase %v with %d backups, want the list with one", m.phase, len(m.versionItems))
	}
}

func TestCheckAgentBackupName_NamesTheTarget(t *testing.T) {
	cfg := &config.Config{Targets: map[string]config.TargetConfig{"claude": {}, "Claude-Agents": {}}}
	if err := checkAgentBackupName(cfg, "claude"); err == nil || !strings.Contains(err.Error(), `skills target "Claude-Agents"`) {
		t.Errorf("error = %v, want the name as it is in the config", err)
	}
}
