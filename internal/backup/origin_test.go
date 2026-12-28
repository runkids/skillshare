package backup

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFileAt(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, path, content)
}

func mustCreate(t *testing.T, dir string, e Entry, target string, at time.Time) string {
	t.Helper()
	path, err := CreateInDirAt(dir, e, target, "", at)
	if err != nil || path == "" {
		t.Fatalf("CreateInDirAt(%s) = %q, %v", e, path, err)
	}
	return path
}

// The skills of "claude-agents" and the agents of "claude" share a folder name (#1451).
func TestRestore_SharedNameKeepsKindsApart(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "backups")
	skills, agents := filepath.Join(root, "acct", "skills"), filepath.Join(root, "claude", "agents")
	writeFileAt(t, filepath.Join(skills, "mine", "SKILL.md"), "skill")
	writeFileAt(t, filepath.Join(agents, "writer.md"), "agent")
	at := time.Now().Add(-time.Hour)
	older := mustCreate(t, dir, SkillsEntry("claude-agents"), skills, at)
	newer := mustCreate(t, dir, AgentsEntry("claude"), agents, at)
	if older == newer {
		t.Fatal("both kinds were saved in one folder")
	}
	past := at.Add(-time.Hour)
	if err := os.Chtimes(filepath.Dir(older), past, past); err != nil {
		t.Fatal(err)
	}

	writeFileAt(t, filepath.Join(skills, "mine", "SKILL.md"), "edited")
	opts := RestoreOptions{Force: true}
	stamp, err := RestoreLatestInDir(dir, SkillsEntry("claude-agents"), skills, opts)
	if err != nil || stamp != filepath.Base(filepath.Dir(older)) {
		t.Fatalf("restored %q, %v; want the older skills backup", stamp, err)
	}
	if got, _ := os.ReadFile(filepath.Join(skills, "mine", "SKILL.md")); string(got) != "skill" {
		t.Errorf("skill = %q, want the saved one", got)
	}

	var wrong *WrongKindError
	if err := RestoreToPath(filepath.Dir(newer), SkillsEntry("claude-agents"), skills, opts); !errors.As(err, &wrong) {
		t.Errorf("restoring the agents backup as skills: %v, want a WrongKindError", err)
	}
	if _, err := os.Stat(filepath.Join(skills, "mine", "SKILL.md")); err != nil {
		t.Errorf("the refused restore changed the skills: %v", err)
	}
	summaries, err := ListTargetsWithBackups(dir)
	if err != nil || len(summaries) != 2 || summaries[0].Entry == summaries[1].Entry {
		t.Errorf("summaries = %+v, %v; want one for each kind", summaries, err)
	}
	if versions, _ := ListBackupVersions(dir, AgentsEntry("claude")); len(versions) != 1 || versions[0].Dir != newer {
		t.Errorf("versions of the agents = %+v, want only %s", versions, newer)
	}
}

func TestValidateRestore_WithoutRecord(t *testing.T) {
	root := t.TempDir()
	snapshot := filepath.Join(root, "backups", "2025-01-01_00-00-00")
	writeFileAt(t, filepath.Join(snapshot, "claude-agents", "a.md"), "a")
	writeFileAt(t, filepath.Join(snapshot, "claude", "s", "SKILL.md"), "s")
	dest := filepath.Join(root, "dest")

	var unknown *UnknownKindError
	for _, e := range []Entry{AgentsEntry("claude"), SkillsEntry("claude-agents")} {
		if err := ValidateRestore(snapshot, e, dest, RestoreOptions{}); !errors.As(err, &unknown) {
			t.Errorf("%s: %v, want an UnknownKindError", e, err)
		}
		if err := ValidateRestore(snapshot, e, dest, RestoreOptions{OwnName: true}); err != nil {
			t.Errorf("%s with a name of its own: %v", e, err)
		}
	}
	if err := ValidateRestore(snapshot, SkillsEntry("claude"), dest, RestoreOptions{}); err != nil {
		t.Errorf("a name no other entry can have: %v", err)
	}
	// A record cut off by a crash says nothing.
	writeFileAt(t, recordPath(snapshot, "claude-agents"), `{"kind":"ski`)
	if err := ValidateRestore(snapshot, AgentsEntry("claude"), dest, RestoreOptions{}); !errors.As(err, &unknown) {
		t.Errorf("broken record: %v, want an UnknownKindError", err)
	}
}

func TestNameShared(t *testing.T) {
	// The value tells whether the target has an agents folder.
	targets := map[string]bool{"claude": true, "Claude-Agents": false, "work-agents": false, "plain": false, "plain-agents": false}
	for e, want := range map[Entry]string{
		AgentsEntry("claude"):        "Claude-Agents",
		SkillsEntry("claude-agents"): "claude",
		SkillsEntry("claude"):        "",
		SkillsEntry("work-agents"):   "",
		AgentsEntry("work"):          "work-agents",
		AgentsEntry("codex"):         "",
		SkillsEntry("plain-agents"):  "",
	} {
		got, shared := NameShared(e, targets, func(_ string, agents bool) bool { return agents })
		if got != want || shared != (want != "") {
			t.Errorf("NameShared(%s) = %q, %v; want %q", e, got, shared, want)
		}
	}
}

func TestEntryFor(t *testing.T) {
	snapshot := t.TempDir()
	read := func(targets map[string]bool) Entry {
		return EntryFor(snapshot, "claude-agents", targets, func(_ string, agents bool) bool { return agents })
	}
	skills, agents := SkillsEntry("claude-agents"), AgentsEntry("claude")
	onlySkills := map[string]bool{"claude-agents": false}
	for _, tc := range []struct {
		targets map[string]bool
		want    Entry
	}{
		{onlySkills, skills},
		{map[string]bool{"claude-agents": false, "claude": false}, skills}, // claude has no agents folder
		{map[string]bool{"claude-agents": false, "claude": true}, agents},
		{map[string]bool{"claude": true}, agents},
		{nil, agents},
	} {
		if got := read(tc.targets); got != tc.want {
			t.Errorf("without a record, targets %v: %s, want %s", tc.targets, got, tc.want)
		}
	}
	writeFileAt(t, recordPath(snapshot, "claude-agents"), `{"kind":"agents"}`)
	if got := read(onlySkills); got != agents {
		t.Errorf("the record says agents, got %s", got)
	}
}

// One damaged record must not keep the other backups from being restored.
func TestRestoreLatest_DamagedOlderRecord(t *testing.T) {
	root := t.TempDir()
	dir, target := filepath.Join(root, "backups"), filepath.Join(root, "skills")
	writeFileAt(t, filepath.Join(target, "mine", "SKILL.md"), "skill")
	older := mustCreate(t, dir, SkillsEntry("claude"), target, time.Now().Add(-time.Hour))
	newer := mustCreate(t, dir, SkillsEntry("claude"), target, time.Now())
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Dir(older), past, past); err != nil {
		t.Fatal(err)
	}
	bad := recordPath(filepath.Dir(older), "claude")
	if err := errors.Join(os.Remove(bad), os.Mkdir(bad, 0755), os.Chtimes(filepath.Dir(older), past, past)); err != nil {
		t.Fatal(err)
	}
	stamp, err := RestoreLatestInDir(dir, SkillsEntry("claude"), target, RestoreOptions{Force: true})
	if err != nil || stamp != filepath.Base(filepath.Dir(newer)) {
		t.Errorf("restored %q, %v; want the newer backup", stamp, err)
	}
	if err := ValidateRestore(filepath.Dir(older), SkillsEntry("claude"), target, RestoreOptions{Force: true}); err == nil {
		t.Error("a backup whose record cannot be read was accepted")
	}
}

func TestRestore_FromAnotherFolderNeedsConsent(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "backups")
	first, second := filepath.Join(root, "one"), filepath.Join(root, "two")
	writeFileAt(t, filepath.Join(first, "one.md"), "one")
	writeFileAt(t, filepath.Join(second, "two.md"), "two")
	snapshot := filepath.Dir(mustCreate(t, dir, AgentsEntry("app@claude"), first, time.Now()))

	opts := RestoreOptions{Force: true}
	var other *OtherFolderError
	if err := RestoreToPath(snapshot, AgentsEntry("app@claude"), second, opts); !errors.As(err, &other) || other.From != first || other.To != second {
		t.Fatalf("restore into another folder: %v, want an OtherFolderError with both paths", err)
	}
	if got, _ := os.ReadFile(filepath.Join(second, "two.md")); string(got) != "two" {
		t.Fatalf("two.md = %q after a refused restore", got)
	}
	// Without force the full folder is the first thing in the way.
	if err := ValidateRestore(snapshot, AgentsEntry("app@claude"), second, RestoreOptions{}); err == nil || errors.As(err, &other) {
		t.Errorf("without force: %v, want the destination refused", err)
	}
	opts.OtherFolder = true
	if err := RestoreToPath(snapshot, AgentsEntry("app@claude"), second, opts); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(second); len(entries) != 1 || entries[0].Name() != "one.md" {
		t.Errorf("restored folder holds %v, want only one.md", entries)
	}
}

func TestRestore_SameFolderAfterAMove(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "app")
	agents := filepath.Join(project, ".claude", "agents")
	writeFileAt(t, filepath.Join(agents, "a.md"), "a")
	mustCreate(t, filepath.Join(project, ".skillshare", "backups"), AgentsEntry("claude"), agents, time.Now())

	moved := filepath.Join(root, "renamed")
	if err := os.Rename(project, moved); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreLatestInDir(filepath.Join(moved, ".skillshare", "backups"), AgentsEntry("claude"), filepath.Join(moved, ".claude", "agents"), RestoreOptions{Force: true}); err != nil {
		t.Errorf("a project moved together with its backups: %v", err)
	}
}

// The folder of the backup under another path, and a home folder moved while it
// is reached through a link, are still the same folder.
func TestRestore_SameFolderThroughLinks(t *testing.T) {
	root := t.TempDir()
	home, link := filepath.Join(root, "old"), filepath.Join(root, "home")
	writeFileAt(t, filepath.Join(home, "dot", "skills", "mine", "SKILL.md"), "skill")
	if err := os.Symlink(home, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	made := filepath.Join(home, "dot", "skills") // targets are resolved before a backup
	stamp := filepath.Base(filepath.Dir(mustCreate(t, filepath.Join(link, "backups"), SkillsEntry("claude"), made, time.Now())))
	check := func(dest string) {
		t.Helper()
		if err := ValidateRestore(filepath.Join(link, "backups", stamp), SkillsEntry("claude"), dest, RestoreOptions{Force: true}); err != nil {
			t.Error(err)
		}
	}
	check(filepath.Join(link, "dot", "skills"))

	moved := filepath.Join(root, "new")
	if err := errors.Join(os.Rename(home, moved), os.Remove(link), os.Symlink(moved, link)); err != nil {
		t.Fatal(err)
	}
	check(filepath.Join(moved, "dot", "skills"))
}

func TestCreateInDirAt_SameSecondFromAnotherFolder(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "backups")
	first, second := filepath.Join(root, "one"), filepath.Join(root, "two")
	writeFileAt(t, filepath.Join(first, "a.md"), "same")
	writeFileAt(t, filepath.Join(second, "a.md"), "same")
	at := time.Now()
	a, b := mustCreate(t, dir, SkillsEntry("work"), first, at), mustCreate(t, dir, SkillsEntry("work"), second, at)
	if a == b {
		t.Error("one snapshot stands for two folders")
	}
	if again := mustCreate(t, dir, SkillsEntry("work"), first, at); again != a {
		t.Errorf("an unchanged folder was saved again as %s", again)
	}
}

func TestCreateInDir_RecordFailureLeavesNoSnapshot(t *testing.T) {
	root := t.TempDir()
	dir, target := filepath.Join(root, "backups"), filepath.Join(root, "target")
	writeFileAt(t, filepath.Join(target, "a.md"), "a")
	at := time.Now()
	// A folder where the record goes makes writing it fail.
	blocker := filepath.Join(recordPath(snapshotDir(dir, at), "work"), "x")
	writeFileAt(t, blocker, "x")
	if path, err := CreateInDirAt(dir, SkillsEntry("work"), target, "", at); err == nil || path != "" {
		t.Fatalf("CreateInDirAt = %q, %v; want an error", path, err)
	}
	if _, err := os.Stat(filepath.Join(snapshotDir(dir, at), "work")); !os.IsNotExist(err) {
		t.Errorf("a snapshot without a record was left behind: %v", err)
	}
}

func TestRemoveEntry_TakesItsRecord(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	writeFileAt(t, filepath.Join(target, "a.md"), "a")
	path := mustCreate(t, filepath.Join(root, "backups"), SkillsEntry("work"), target, time.Now())
	if err := RemoveEntry(path); err != nil {
		t.Fatal(err)
	}
	if left, _ := os.ReadDir(filepath.Dir(path)); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}
