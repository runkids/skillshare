package backup

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofrs/flock"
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
	summaries, err := ListTargetsWithBackups(dir, EntryIn)
	if err != nil || len(summaries) != 2 || summaries[0].Entry == summaries[1].Entry {
		t.Errorf("summaries = %+v, %v; want one for each kind", summaries, err)
	}
	if versions, _ := ListBackupVersions(dir, AgentsEntry("claude"), EntryIn); len(versions) != 1 || versions[0].Dir != newer {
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
		{map[string]bool{"claude-agents": false, "Claude": true}, skills}, // refused on restore, but by its own name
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
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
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
	if err := os.RemoveAll(filepath.Join(moved, "dot", "skills")); err != nil {
		t.Fatal(err)
	}
	check(filepath.Join(moved, "dot", "skills"))
}

// Links in a project do not keep it from being recognized after a move.
func TestRestore_SameFolderAfterAMoveWithLinks(t *testing.T) {
	for name, links := range map[string]map[string]string{
		"tool folder outside": {".claude": "OUT/claude"},
		"tool folder inside":  {".claude": "dot/claude"},
		"backups outside":     {".skillshare/backups": "OUT/backups"},
		"both outside":        {".claude": "OUT/claude", ".skillshare/backups": "OUT/backups"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			project, moved := filepath.Join(root, "app"), filepath.Join(root, "deeper", "down", "app")
			for _, dir := range []string{"app/.skillshare", "app/dot/claude", "out/claude", "out/backups", "deeper/down"} {
				if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
					t.Fatal(err)
				}
			}
			for link, to := range links {
				to = strings.Replace(to, "OUT", filepath.Join(root, "out"), 1)
				if err := os.Symlink(to, filepath.Join(project, link)); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
			}
			in := func(project string) (backups, agents string) {
				return filepath.Join(project, ".skillshare", "backups"), filepath.Join(project, ".claude", "agents")
			}
			dir, agents := in(project)
			writeFileAt(t, filepath.Join(agents, "a.md"), "a")
			stamp := filepath.Base(filepath.Dir(mustCreate(t, dir, AgentsEntry("claude"), agents, time.Now())))
			if err := os.Rename(project, moved); err != nil {
				t.Fatal(err)
			}
			dir, agents = in(moved)
			for _, state := range []string{"present", "missing"} {
				if err := ValidateRestore(filepath.Join(dir, stamp), AgentsEntry("claude"), agents, RestoreOptions{Force: true}); err != nil {
					t.Errorf("folder %s: %v", state, err)
				}
				if err := os.RemoveAll(agents); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

// Records are not part of what a backup saved, so they do not use up the limit.
func TestCleanup_SizeLimitLeavesRecordsOut(t *testing.T) {
	root := t.TempDir()
	dir, target := filepath.Join(root, "backups"), filepath.Join(root, "skills")
	for i := range 2 {
		writeFileAt(t, filepath.Join(target, "mine", "SKILL.md"), strings.Repeat(strconv.Itoa(i), 512<<10))
		mustCreate(t, dir, SkillsEntry("claude"), target, time.Now().Add(time.Duration(i)*time.Minute))
	}
	if removed, err := CleanupInDir(dir, CleanupConfig{MaxSizeMB: 1}); err != nil || removed != 0 {
		t.Errorf("removed %d, %v; two backups of 512 KB fit in 1 MB", removed, err)
	}
}

// A run with sudo creates the lock file too; the user still has to open it.
func TestCreateInDir_PublishLockIsReadableForOthers(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no file modes")
	}
	root := t.TempDir()
	writeFileAt(t, filepath.Join(root, "skills", "mine", "SKILL.md"), "skill")
	mustCreate(t, filepath.Join(root, "backups"), SkillsEntry("claude"), filepath.Join(root, "skills"), time.Now())
	info, err := os.Stat(filepath.Join(root, "backups", publishLockName))
	if err != nil || info.Mode().Perm()&0444 != 0444 {
		t.Errorf("lock file: %v, %v; want it readable for everyone", info, err)
	}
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

// An interrupted removal can leave the record of a snapshot whose folder is gone.
// It is the newest one by date and must not push out the last real backup.
func TestCleanup_SnapshotWithOnlyARecord(t *testing.T) {
	root := t.TempDir()
	dir, target := filepath.Join(root, "backups"), filepath.Join(root, "skills")
	writeFileAt(t, filepath.Join(target, "mine", "SKILL.md"), "skill")
	kept := mustCreate(t, dir, SkillsEntry("claude"), target, time.Now().Add(-time.Hour))
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Dir(kept), past, past); err != nil {
		t.Fatal(err)
	}
	left := filepath.Join(dir, "2025-01-01_00-00-00")
	writeFileAt(t, recordPath(left, "claude"), `{"kind":"skills"}`)

	if backups, err := ListInDir(dir); err != nil || len(backups) != 1 || backups[0].Size() != int64(len("skill")) {
		t.Errorf("backups = %+v, %v; want only the real one, without its record in the size", backups, err)
	}
	if _, err := CleanupInDir(dir, CleanupConfig{MaxCount: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Errorf("the only real backup is gone: %v", err)
	}
	if _, err := os.Stat(left); !os.IsNotExist(err) {
		t.Errorf("the leftover record is still there: %v", err)
	}
}

// Two commands can back up one target in the same second: each content is saved
// once, and neither command fails.
func TestCreateInDirAt_SameSecondAtTheSameTime(t *testing.T) {
	root, at := t.TempDir(), time.Now()
	dir, target := filepath.Join(root, "backups"), filepath.Join(root, "skills")
	writeFileAt(t, filepath.Join(target, "mine", "SKILL.md"), "local")
	const contents, writers = 4, 32
	errs := make([]error, contents*writers)
	var copied, done sync.WaitGroup
	copied.Add(len(errs))
	for i := range errs {
		done.Go(func() {
			_, errs[i] = createInDir(dir, SkillsEntry("claude"), target, at, func(_, dst string) error {
				err := os.WriteFile(filepath.Join(dst, "SKILL.md"), []byte(strconv.Itoa(i%contents)), 0644)
				// All copies are ready before the first one is published.
				copied.Done()
				copied.Wait()
				return err
			})
		})
	}
	done.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Errorf("backup failed: %v", err)
	}
	if backups, err := ListInDir(dir); err != nil || len(backups) != contents {
		t.Errorf("%d snapshots, %v; want one for each of the %d contents", len(backups), err, contents)
	}
}

// Only one backup at a time may publish: while another one does, it waits.
func TestCreateInDir_WaitsToPublish(t *testing.T) {
	root := t.TempDir()
	dir, target := filepath.Join(root, "backups"), filepath.Join(root, "skills")
	writeFileAt(t, filepath.Join(target, "mine", "SKILL.md"), "skill")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	other := flock.New(filepath.Join(dir, publishLockName))
	if err := other.RLock(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := CreateInDir(dir, SkillsEntry("claude"), target, "")
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("published while another backup did: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	if err := other.Unlock(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Error(err)
	}
}

func mustSnapshotTime(t *testing.T, dir string, at time.Time, batch bool) time.Time {
	t.Helper()
	stamp, err := snapshotTime(dir, at, batch)
	if err != nil {
		t.Fatal(err)
	}
	return stamp
}

func TestSameSecondRestoreLatest(t *testing.T) {
	for _, scenario := range []string{"another target", "reverted content"} {
		t.Run(scenario, func(t *testing.T) {
			root, at := t.TempDir(), time.Now().Truncate(time.Second)
			dir, target := filepath.Join(root, "backups"), filepath.Join(root, "skills")
			entry := SkillsEntry("claude")
			file := filepath.Join(target, "notes", "SKILL.md")
			save := func(text string) string {
				t.Helper()
				writeFileAt(t, file, text)
				saved, err := NewRun(dir, at, false).Create(entry, target, "")
				if err != nil {
					t.Fatal(err)
				}
				return saved
			}
			first, second := save("first"), save("second")
			latest, want := second, "second"
			if scenario == "reverted content" {
				latest, want = save("first"), "first"
				if latest <= second || save("first") != latest {
					t.Fatalf("expected a new, reusable snapshot after %s, got %s", second, latest)
				}
			} else {
				other := filepath.Join(root, "other")
				writeFileAt(t, filepath.Join(other, "SKILL.md"), "other")
				cursor, err := NewRun(dir, at, false).Create(SkillsEntry("cursor"), other, "")
				if err != nil {
					t.Fatal(err)
				}
				if filepath.Dir(cursor) != filepath.Dir(second) {
					t.Fatal("another target joined an older snapshot")
				}
			}
			// Coarse filesystems can assign every snapshot the same mtime.
			for _, saved := range []string{first, second, latest} {
				if err := os.Chtimes(filepath.Dir(saved), at, at); err != nil {
					t.Fatal(err)
				}
			}
			writeFileAt(t, file, "changed")
			stamp, err := RestoreLatestInDir(dir, entry, target, RestoreOptions{Force: true})
			if err != nil || stamp != filepath.Base(filepath.Dir(latest)) {
				t.Fatalf("restored %q, %v; want %s", stamp, err, latest)
			}
			for path, text := range map[string]string{target: want, first: "first", second: "second"} {
				if got, err := os.ReadFile(filepath.Join(path, "notes", "SKILL.md")); err != nil || string(got) != text {
					t.Errorf("%s: got %q, %v; want %q", path, got, err, text)
				}
			}
		})
	}
}

func TestSameSecondManualBatchSurvivesCleanup(t *testing.T) {
	dir, target := t.TempDir(), t.TempDir()
	at := time.Now()
	file := filepath.Join(target, "SKILL.md")
	writeFileAt(t, file, "before")
	mustCreate(t, dir, SkillsEntry("cursor"), target, at)
	writeFileAt(t, file, "after")
	batch := mustSnapshotTime(t, dir, at, true)
	first := mustCreate(t, dir, SkillsEntry("claude"), target, batch)
	second := mustCreate(t, dir, SkillsEntry("cursor"), target, batch)
	if _, err := CleanupInDir(dir, CleanupConfig{MaxCount: 1}); err != nil {
		t.Fatal(err)
	}
	for _, saved := range []string{first, second} {
		assertFileContent(t, filepath.Join(saved, "SKILL.md"), "after")
	}
}

func TestSameSecondSnapshotClockChange(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip(err)
	}
	for _, day := range []string{"2026-03-08", "2026-11-01"} {
		t.Run(day, func(t *testing.T) {
			at, err := time.ParseInLocation(snapshotLayout, day+"_01-59-59", loc)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			if err := os.Mkdir(snapshotDir(dir, at), 0755); err != nil {
				t.Fatal(err)
			}
			next := mustSnapshotTime(t, dir, at, true).Format(snapshotLayout)
			parsed, err := time.ParseInLocation(snapshotLayout, next, loc)
			if err != nil || parsed.Format(snapshotLayout) != next || next <= at.Format(snapshotLayout) {
				t.Fatalf("invalid next snapshot %s after %s", next, at)
			}
		})
	}
}

func TestBackupRunObstructedDirectory(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "backups")
	writeFileAt(t, dir, "obstruction")
	run := NewRun(dir, time.Now(), true)
	target := t.TempDir()
	if path, err := run.Create(SkillsEntry("empty"), target, ""); err != nil || path != "" {
		t.Fatalf("empty target should be skipped, got %q, %v", path, err)
	}
	writeFileAt(t, filepath.Join(target, "SKILL.md"), "local")
	if _, err := run.Create(SkillsEntry("local"), target, ""); err == nil {
		t.Error("expected backup failure for local files")
	}
}

func TestSameSecondOverlappingBackupRuns(t *testing.T) {
	dir, target, at := t.TempDir(), t.TempDir(), time.Now()
	first, second := NewRun(dir, at, true), NewRun(dir, at, true)
	save := func(run *Run, name, content string) string {
		t.Helper()
		writeFileAt(t, filepath.Join(target, "SKILL.md"), content)
		path, err := run.Create(SkillsEntry(name), target, "")
		if err != nil {
			t.Fatal(err)
		}
		return filepath.Dir(path)
	}
	a := save(first, "claude", "first")
	b := save(second, "claude", "second")
	if a == b || save(first, "cursor", "same") != a || save(second, "cursor", "same") != b {
		t.Error("overlapping batches must keep separate snapshots")
	}
}
