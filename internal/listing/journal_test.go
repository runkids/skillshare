package listing

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofrs/flock"
)

func readBackups(t *testing.T, dir string) []backup {
	t.Helper()
	entries, err := os.ReadDir(backupDir(dir))
	if err != nil {
		t.Fatal(err)
	}
	var out []backup
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(backupDir(dir), e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var b backup
		if err := json.Unmarshal(data, &b); err != nil || b.ID+".json" != e.Name() {
			t.Fatalf("backup %s: %v", e.Name(), err)
		}
		out = append(out, b)
	}
	return out
}

func TestSyncWaitsForNoOtherWriter(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	state := filepath.Join(dir, "state", "state.json")
	wants := []Want{{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction", Value: value(0.02)}}
	if err := os.MkdirAll(filepath.Dir(state), 0o700); err != nil {
		t.Fatal(err)
	}
	other := flock.New(filepath.Join(filepath.Dir(state), "operation.lock"))
	if ok, err := other.TryLock(); err != nil || !ok {
		t.Fatalf("lock: %v %v", ok, err)
	}
	if _, err := Sync(wants, state, false); err == nil || !strings.Contains(err.Error(), "another sync") {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Stat(settings); !os.IsNotExist(err) {
		t.Fatalf("settings written while another sync held the lock: %v", err)
	}
	// A dry run only reads.
	if r, err := Sync(wants, state, true); err != nil || len(r.Changes) != 1 || r.Changes[0].Action != ActionAdd {
		t.Fatalf("dry run = %+v, %v", r, err)
	}
	if err := other.Unlock(); err != nil {
		t.Fatal(err)
	}
	if r, err := Sync(wants, state, false); err != nil || !r.Applied {
		t.Fatalf("after the other writer = %+v, %v", r, err)
	}
}

func TestSyncWithoutBudgetsTakesNoLock(t *testing.T) {
	dir := t.TempDir()
	stateDir := filepath.Join(dir, "state")
	state := filepath.Join(stateDir, "state.json")
	wants := []Want{{Target: "claude", File: filepath.Join(dir, "settings.json"), Key: "skillListingBudgetFraction", Unit: "fraction"}}
	if r, err := Sync(wants, state, false); err != nil || len(r.Changes) != 0 {
		t.Fatalf("Sync = %+v, %v", r, err)
	}
	if _, err := os.Stat(stateDir); !os.IsNotExist(err) {
		t.Fatalf("state directory created without a budget: %v", err)
	}

	// A sync running at the same time does not fail it either.
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	other := flock.New(filepath.Join(stateDir, "operation.lock"))
	if ok, err := other.TryLock(); err != nil || !ok {
		t.Fatalf("lock: %v %v", ok, err)
	}
	defer other.Unlock()
	if _, err := Sync(wants, state, false); err != nil {
		t.Fatalf("Sync while another holds the lock: %v", err)
	}
}

// Once a removed budget's key is gone, the empty ownership record left behind
// does not bring the lock back.
func TestSyncAfterARemovedBudgetTakesNoLock(t *testing.T) {
	dir := t.TempDir()
	stateDir := filepath.Join(dir, "state")
	state := filepath.Join(stateDir, "state.json")
	settings := filepath.Join(dir, "settings.json")
	want := Want{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction", Value: value(0.02)}
	if _, err := Sync([]Want{want}, state, false); err != nil {
		t.Fatal(err)
	}
	want.Value = nil
	if r, err := Sync([]Want{want}, state, false); err != nil || r.Changes[0].Action != ActionRemove {
		t.Fatalf("remove = %+v, %v", r, err)
	}
	other := flock.New(filepath.Join(stateDir, "operation.lock"))
	if ok, err := other.TryLock(); err != nil || !ok {
		t.Fatalf("lock: %v %v", ok, err)
	}
	defer other.Unlock()
	if _, err := Sync([]Want{want}, state, false); err != nil {
		t.Fatalf("Sync while another holds the lock: %v", err)
	}
}

func TestApplyLeavesAValueSetSinceThePlan(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	state := filepath.Join(dir, "state.json")
	for _, tc := range []struct {
		file string
		c    Change
	}{
		// The plan read no key, and someone added one.
		{`{"skillListingBudgetFraction": 0.05}`, Change{Action: ActionAdd, Value: "0.02"}},
		// The plan read 0.02, and someone changed it.
		{`{"skillListingBudgetFraction": 0.05}`, Change{Action: ActionUpdate, Value: "0.03", Current: "0.02"}},
		{`{"skillListingBudgetFraction": 0.05}`, Change{Action: ActionRemove, Current: "0.02"}},
		// The plan read 0.02, and someone removed it.
		{`{}`, Change{Action: ActionRemove, Current: "0.02"}},
	} {
		if err := os.WriteFile(settings, []byte(tc.file), 0o644); err != nil {
			t.Fatal(err)
		}
		c := tc.c
		c.File, c.Key, c.unit, c.Targets = settings, "skillListingBudgetFraction", "fraction", []string{"claude"}
		_, written, err := apply(dir, state, &c, ledger{Version: 1, Entries: map[string]record{}})
		if written || err == nil || !strings.Contains(err.Error(), "changed while sync ran") {
			t.Fatalf("%s %s: written %v, err %v", c.Action, tc.file, written, err)
		}
		if data, _ := os.ReadFile(settings); string(data) != tc.file {
			t.Fatalf("%s: settings = %s", c.Action, data)
		}
	}
}

func TestSyncBacksUpTheValueItReplaces(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	state := filepath.Join(dir, "state", "state.json")
	if err := os.WriteFile(settings, []byte("{\"model\": \"opus\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := func(v *float64) []Want {
		return []Want{{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction", Value: v}}
	}
	for _, v := range []*float64{value(0.02), value(0.03), nil} {
		if _, err := Sync(want(v), state, false); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(pendingPath(filepath.Dir(state))); !os.IsNotExist(err) {
		t.Fatalf("journal left after a finished sync: %v", err)
	}
	got := readBackups(t, filepath.Dir(state))
	if len(got) != 3 {
		t.Fatalf("backups = %+v", got)
	}
	// Oldest first: the add replaced nothing, the update replaced the value
	// skillshare owned, and the removal kept the last one.
	add, update, remove := got[0], got[1], got[2]
	if add.Action != ActionAdd || add.Before != "" || add.After != "0.02" || add.Ownership != nil {
		t.Errorf("add backup = %+v", add)
	}
	if update.Action != ActionUpdate || update.Before != "0.02" || update.After != "0.03" || update.Ownership == nil || update.Ownership.Value != "0.02" {
		t.Errorf("update backup = %+v", update)
	}
	if remove.Action != ActionRemove || remove.Before != "0.03" || remove.After != "" || remove.Targets[0] != "claude" {
		t.Errorf("remove backup = %+v", remove)
	}
}

func TestSyncRecoversAnInterruptedWrite(t *testing.T) {
	for _, written := range []bool{false, true} {
		t.Run(map[bool]string{false: "before the file", true: "after the file"}[written], func(t *testing.T) {
			dir := t.TempDir()
			settings := filepath.Join(dir, "settings.json")
			state := filepath.Join(dir, "state", "state.json")
			before := []byte("{\"model\": \"opus\"}\n")
			if err := os.WriteFile(settings, before, 0o644); err != nil {
				t.Fatal(err)
			}
			after, _, err := setValue(settings, before, "skillListingBudgetFraction", 0.02, "fraction")
			if err != nil {
				t.Fatal(err)
			}
			// A sync stopped after writing the journal, and maybe the file,
			// but before recording the ownership.
			k := ledgerKey(settings, "skillListingBudgetFraction")
			owned := ledger{Version: 1, Entries: map[string]record{k: {File: settings, Key: "skillListingBudgetFraction", Value: "0.02", Targets: []string{"claude"}}}}
			if err := writeJSON(pendingPath(filepath.Dir(state)), journal{File: settings, Before: digest(before), After: digest(after), State: owned}); err != nil {
				t.Fatal(err)
			}
			if written {
				if err := os.WriteFile(settings, after, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want := []Want{{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction", Value: value(0.02)}}
			wantAction := map[bool]string{false: ActionAdd, true: ActionUnchanged}[written]

			// A dry run plans from the record recovery will keep, and writes nothing.
			r, err := Sync(want, state, true)
			if err != nil || r.Changes[0].Action != wantAction || r.Changes[0].Message != "" {
				t.Fatalf("dry run = %+v, %v", r, err)
			}
			if _, err := os.Stat(pendingPath(filepath.Dir(state))); err != nil {
				t.Fatalf("dry run touched the journal: %v", err)
			}
			if r, err = Sync(want, state, false); err != nil || r.Changes[0].Action != wantAction {
				t.Fatalf("sync = %+v, %v", r, err)
			}
			if _, err := os.Stat(pendingPath(filepath.Dir(state))); !os.IsNotExist(err) {
				t.Fatalf("journal kept: %v", err)
			}
			// Either way skillshare owns the value now, so dropping the
			// budget removes it.
			if r, err = Sync([]Want{{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction"}}, state, false); err != nil || r.Changes[0].Action != ActionRemove {
				t.Fatalf("remove after recovery = %+v, %v", r, err)
			}
		})
	}
}

func TestSyncDropsAJournalWhoseFileChangedAgain(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	state := filepath.Join(dir, "state.json")
	if err := os.WriteFile(settings, []byte("{\"skillListingBudgetFraction\": 0.05}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	k := ledgerKey(settings, "skillListingBudgetFraction")
	owned := ledger{Version: 1, Entries: map[string]record{k: {File: settings, Key: "skillListingBudgetFraction", Value: "0.02", Targets: []string{"claude"}}}}
	if err := writeJSON(pendingPath(dir), journal{File: settings, Before: digest(nil), After: digest([]byte("{}")), State: owned}); err != nil {
		t.Fatal(err)
	}
	// The value someone else set is not taken over.
	r, err := Sync([]Want{{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction", Value: value(0.02)}}, state, false)
	if err != nil || r.Changes[0].Action != ActionConflict {
		t.Fatalf("%+v, %v", r, err)
	}
	if _, err := os.Stat(pendingPath(dir)); !os.IsNotExist(err) {
		t.Fatalf("stale journal kept: %v", err)
	}
}

func TestSyncRefusesADamagedJournal(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(pendingPath(dir), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, dryRun := range []bool{true, false} {
		if _, err := Sync(nil, filepath.Join(dir, "state.json"), dryRun); err == nil || !strings.Contains(err.Error(), "manual recovery") {
			t.Fatalf("dry run %v: %v", dryRun, err)
		}
	}
}

func TestSyncKeepsABoundedNumberOfBackups(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	state := filepath.Join(dir, "state.json")
	for i := 0; i < keepBackups+3; i++ {
		v := 0.01 + float64(i)/1000
		if _, err := Sync([]Want{{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction", Value: &v}}, state, false); err != nil {
			t.Fatal(err)
		}
	}
	got := readBackups(t, dir)
	if len(got) != keepBackups || got[len(got)-1].After != FormatValue(0.01+float64(keepBackups+2)/1000) {
		t.Fatalf("%d backups, newest %+v", len(got), got[len(got)-1])
	}
}

func TestSyncFinishesAWriteWhoseOwnershipWasNotRecorded(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	state := filepath.Join(dir, "state.json")
	// A record that is a symlink reads, but the writer refuses to replace it,
	// so saving it fails after the native file is written.
	linked := filepath.Join(dir, "linked-state.json")
	if err := os.WriteFile(linked, []byte("{\"version\": 1, \"entries\": {}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(linked, state); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	want := []Want{
		{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction", Value: value(0.02)},
		{Target: "codex", File: filepath.Join(dir, "config.toml"), Key: "skills.max_context_tokens", Unit: "tokens", Value: value(4000)},
	}
	r, err := Sync(want, state, false)
	if err == nil || !strings.Contains(err.Error(), "run sync again to recover") || !r.Applied {
		t.Fatalf("first sync = %+v, %v", r, err)
	}
	// It stops at the first such write, config.toml in path order, so the
	// journal holds every record and settings.json is not written yet.
	if _, err := os.Stat(settings); !os.IsNotExist(err) {
		t.Fatalf("sync went on after the failed record: %v", err)
	}
	if err := os.Remove(state); err != nil {
		t.Fatal(err)
	}
	if r, err = Sync(want, state, false); err != nil || r.Changes[0].File != filepath.Join(dir, "config.toml") || r.Changes[0].Action != ActionUnchanged || r.Changes[0].Message != "" || r.Changes[1].Action != ActionAdd {
		t.Fatalf("recovered sync = %+v, %v", r, err)
	}
}
