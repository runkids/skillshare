package listing

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func value(v float64) *float64 { return &v }

func TestSyncOwnsOnlyWhatItWrote(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	state := filepath.Join(dir, "state", "listing.json")
	if err := os.WriteFile(settings, []byte("{\n  \"model\": \"opus\"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := func(v *float64) []Want {
		return []Want{{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction", Value: v}}
	}
	read := func() string {
		data, err := os.ReadFile(settings)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	// Dry run plans without writing.
	r, err := Sync(want(value(0.02)), state, true)
	if err != nil || r.Changes[0].Action != ActionAdd || strings.Contains(read(), "skillListing") {
		t.Fatalf("dry run: %+v, %v\n%s", r, err, read())
	}

	r, err = Sync(want(value(0.02)), state, false)
	if err != nil || r.Changes[0].Action != ActionAdd || !strings.Contains(read(), "\"skillListingBudgetFraction\": 0.02") {
		t.Fatalf("add: %+v, %v\n%s", r, err, read())
	}

	r, err = Sync(want(value(0.03)), state, false)
	if err != nil || r.Changes[0].Action != ActionUpdate || !strings.Contains(read(), ": 0.03") {
		t.Fatalf("update: %+v, %v\n%s", r, err, read())
	}

	// Someone else changes it: skillshare reports and leaves it.
	if err := os.WriteFile(settings, []byte(strings.Replace(read(), "0.03", "0.05", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err = Sync(want(value(0.04)), state, false)
	if err != nil || r.Changes[0].Action != ActionConflict || !strings.Contains(read(), "0.05") {
		t.Fatalf("conflict: %+v, %v\n%s", r, err, read())
	}

	// Back in line with the record, then the value is removed from the config.
	if err := os.WriteFile(settings, []byte(strings.Replace(read(), "0.05", "0.03", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err = Sync(want(nil), state, false)
	if err != nil || r.Changes[0].Action != ActionRemove || strings.Contains(read(), "skillListing") || !strings.Contains(read(), "\"model\": \"opus\"") {
		t.Fatalf("remove: %+v, %v\n%s", r, err, read())
	}
	r, err = Sync(want(nil), state, false)
	if err != nil || len(r.Changes) != 0 {
		t.Fatalf("after removal nothing is owned: %+v, %v", r, err)
	}
}

func TestSyncLeavesAValueItDidNotWrite(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	state := filepath.Join(dir, "state.json")
	if err := os.WriteFile(settings, []byte("{\"skillListingBudgetFraction\": 0.05}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := Sync([]Want{{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction", Value: value(0.02)}}, state, false)
	if err != nil || r.Changes[0].Action != ActionConflict {
		t.Fatalf("%+v, %v", r, err)
	}
	// Without a value in the config, a key skillshare never wrote is not touched.
	r, err = Sync([]Want{{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction"}}, state, false)
	if err != nil || len(r.Changes) != 0 {
		t.Fatalf("%+v, %v", r, err)
	}
}

func TestSyncRefusesDifferentValuesForOneFile(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "config.toml")
	wants := []Want{
		{Target: "codex", File: config, Key: "skills.max_context_tokens", Unit: "tokens", Value: value(8000)},
		{Target: "codex-work", File: config, Key: "skills.max_context_tokens", Unit: "tokens", Value: value(6000)},
	}
	r, err := Sync(wants, filepath.Join(dir, "state.json"), false)
	if err != nil || len(r.Changes) != 1 || r.Changes[0].Action != ActionConflict {
		t.Fatalf("%+v, %v", r, err)
	}
	if _, err := os.Stat(config); !os.IsNotExist(err) {
		t.Fatal("a conflict must not write")
	}
}

func TestSyncRemovesTheTOMLTableItCreated(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "config.toml")
	state := filepath.Join(dir, "state.json")
	if err := os.WriteFile(config, []byte("model = \"o3\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	w := Want{Target: "codex", File: config, Key: "skills.max_context_tokens", Unit: "tokens", Value: value(8000)}
	if _, err := Sync([]Want{w}, state, false); err != nil {
		t.Fatal(err)
	}
	w.Value = nil
	if _, err := Sync([]Want{w}, state, false); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(config)
	if string(data) != "model = \"o3\"\n" {
		t.Fatalf("got %q", data)
	}
}

func TestSyncKeepsTheKeyOfASkippedTarget(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "config.toml")
	state := filepath.Join(dir, "state.json")
	w := Want{Target: "codex", File: config, Key: "skills.max_context_tokens", Unit: "tokens", Value: value(8000)}
	if _, err := Sync([]Want{w}, state, false); err != nil {
		t.Fatal(err)
	}

	// A target sync skips for invalid settings neither removes nor changes the key.
	r, err := Sync([]Want{{Target: "codex", File: config, Key: "skills.max_context_tokens", Unit: "tokens", Keep: true}}, state, false)
	if err != nil || len(r.Changes) != 0 {
		t.Fatalf("%+v, %v", r, err)
	}

	// Two targets disagreeing is a conflict, and the key stays owned.
	other := w
	other.Target, other.Value = "codex-2", value(6000)
	if r, err := Sync([]Want{w, other}, state, false); err != nil || r.Changes[0].Action != ActionConflict {
		t.Fatalf("%+v, %v", r, err)
	}
	w.Value = nil
	if r, err := Sync([]Want{w}, state, false); err != nil || r.Changes[0].Action != ActionRemove {
		t.Fatalf("the key must still be owned after a conflict: %+v, %v", r, err)
	}
}

func TestSyncFailsOnAFileItCannotRead(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	// A directory in place of the settings file cannot be read as one.
	if err := os.Mkdir(settings, 0o755); err != nil {
		t.Fatal(err)
	}
	want := []Want{{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction", Value: value(0.02)}}
	if r, err := Sync(want, filepath.Join(dir, "state.json"), false); err == nil {
		t.Fatalf("expected an error, got %+v", r)
	}
	// A value that does not parse fails as well.
	broken := filepath.Join(dir, "broken.json")
	if err := os.WriteFile(broken, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	want[0].File = broken
	if r, err := Sync(want, filepath.Join(dir, "state.json"), false); err == nil {
		t.Fatalf("expected a parse error, got %+v", r)
	}
}

func TestSyncCreatesAPrivateSettingsFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions")
	}
	dir := t.TempDir()
	settings := filepath.Join(dir, "settings.json")
	want := []Want{{Target: "claude", File: settings, Key: "skillListingBudgetFraction", Unit: "fraction", Value: value(0.02)}}
	if _, err := Sync(want, filepath.Join(dir, "state.json"), false); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(settings)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, %v", info.Mode().Perm(), err)
	}
}
