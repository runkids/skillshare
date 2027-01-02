package memory

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	syncpkg "skillshare/internal/sync"
)

func guidanceInput(t *testing.T, readers ...GuidanceReader) GuidanceInput {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	return GuidanceInput{Root: filepath.Join(t.TempDir(), "memory"), Readers: readers}
}

func guidanceReader(name string, files ...string) GuidanceReader {
	r := GuidanceReader{Name: name}
	for _, file := range files {
		r.Sources = append(r.Sources, GuidanceSource{Read: file, Live: true})
	}
	return r
}

func writeText(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func isStale(f GuidanceFailure) bool { return errors.Is(f.Err, ErrGuidanceStale) }

func TestGuidancePlanAndApply(t *testing.T) {
	dir := t.TempDir()
	own := writeText(t, filepath.Join(dir, "own.md"), "own\n")
	fresh := filepath.Join(dir, "new", "AGENTS.md")
	in := guidanceInput(t, guidanceReader("a", own), guidanceReader("b", fresh))
	names := []string{"b", "a"}

	plan, err := PlanGuidance(in, names, nil)
	if err != nil || len(plan.Changes) != 2 || plan.Changes[0].Created || !plan.Changes[1].Created || plan.Changes[0].Before != "own\n" {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
	var written []string
	res, err := ApplyGuidance(in, names, nil, plan.Token, func(c GuidanceChange) []GuidanceFailure {
		written = append(written, c.Path)
		return nil
	})
	if err != nil || len(res.Failures) != 0 || strings.Join(res.Applied, ",") != own+","+fresh || strings.Join(written, ",") != own+","+fresh {
		t.Fatalf("apply = %+v, %v, written %v", res, err, written)
	}
	if got := readText(t, own); got != plan.Changes[0].After || !strings.HasPrefix(got, "own\n\n<!-- skillshare:memory scope=global") {
		t.Errorf("own = %q", got)
	}
	if got := readText(t, fresh); got != plan.Changes[1].After {
		t.Errorf("new file = %q", got)
	}
	if backups, err := syncpkg.FileBackupVersions(own); err != nil || len(backups) == 0 {
		t.Errorf("backups of the changed file = %v, %v", backups, err)
	}
	for _, target := range GuidanceStatus(in) {
		if target.State != "configured" || target.Mode != ModePassive {
			t.Errorf("status = %+v", target)
		}
	}
	if again, err := PlanGuidance(in, names, nil); err != nil || len(again.Changes) != 0 || len(again.Skipped) != 2 || again.Skipped[0].Reason != "configured" {
		t.Errorf("second plan = %+v, %v", again, err)
	}
}

func TestApplyGuidanceRejectsPlanStaleSinceReview(t *testing.T) {
	own := writeText(t, filepath.Join(t.TempDir(), "own.md"), "own\n")
	in := guidanceInput(t, guidanceReader("a", own))
	names := []string{"a"}

	plan, _ := PlanGuidance(in, names, nil)
	writeText(t, own, "edited elsewhere\n")
	if _, err := ApplyGuidance(in, names, nil, plan.Token, nil); !errors.Is(err, ErrGuidanceStale) {
		t.Fatalf("file change: %v", err)
	}

	plan, _ = PlanGuidance(in, names, nil)
	in.Config = "changed"
	if _, err := ApplyGuidance(in, names, nil, plan.Token, nil); !errors.Is(err, ErrGuidanceStale) {
		t.Fatalf("config change: %v", err)
	}
	if _, err := ApplyGuidance(in, names, nil, "", nil); !errors.Is(err, ErrGuidanceStale) {
		t.Fatalf("empty token: %v", err)
	}
	if got := readText(t, own); got != "edited elsewhere\n" {
		t.Errorf("own = %q", got)
	}
}

func TestApplyGuidanceRechecksAfterBackup(t *testing.T) {
	own := writeText(t, filepath.Join(t.TempDir(), "own.md"), "own\n")
	in := guidanceInput(t, guidanceReader("a", own))
	plan, _ := PlanGuidance(in, []string{"a"}, nil)

	// An external editor changes the file while it is backed up.
	backupGuidanceFile = func(path, reason string) error {
		err := syncpkg.BackupFile(path, reason)
		writeText(t, path, "external edit after backup\n")
		return err
	}
	t.Cleanup(func() { backupGuidanceFile = syncpkg.BackupFile })

	res, err := ApplyGuidance(in, []string{"a"}, nil, plan.Token, nil)
	if err != nil || len(res.Applied) != 0 || len(res.Failures) != 1 || res.Failures[0].Path != own || !isStale(res.Failures[0]) {
		t.Fatalf("apply = %+v, %v", res, err)
	}
	if got := readText(t, own); got != "external edit after backup\n" {
		t.Errorf("external edit lost: %q", got)
	}
}

func TestApplyGuidanceRechecksEachReviewedFile(t *testing.T) {
	for _, change := range []string{"edited", "deleted", "created"} {
		t.Run(change, func(t *testing.T) {
			dir := t.TempDir()
			first := writeText(t, filepath.Join(dir, "first.md"), "first\n")
			second := filepath.Join(dir, "second.md")
			if change != "created" {
				writeText(t, second, "second\n")
			}
			in := guidanceInput(t, guidanceReader("a", first), guidanceReader("b", second))
			names := []string{"a", "b"}
			plan, _ := PlanGuidance(in, names, nil)
			if len(plan.Changes) != 2 {
				t.Fatalf("plan = %+v", plan)
			}
			want := map[string]string{"edited": "external edit\n", "created": ""}[change]
			// An external editor changes the later file while the earlier file is applied.
			res, err := ApplyGuidance(in, names, nil, plan.Token, func(GuidanceChange) []GuidanceFailure {
				if change == "deleted" {
					if err := os.Remove(second); err != nil {
						t.Fatal(err)
					}
				} else {
					writeText(t, second, want)
				}
				return nil
			})
			if err != nil || len(res.Applied) != 1 || res.Applied[0] != first || len(res.Failures) != 1 || res.Failures[0].Path != second || !isStale(res.Failures[0]) {
				t.Fatalf("apply = %+v, %v", res, err)
			}
			if change == "deleted" {
				if _, err := os.Stat(second); !os.IsNotExist(err) {
					t.Fatal("deleted instructions recreated")
				}
			} else if got := readText(t, second); got != want {
				t.Fatalf("external edit lost: %q", got)
			}
		})
	}
}

func TestApplyGuidanceCompetingCreates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "AGENTS.md")
	in := guidanceInput(t, guidanceReader("a", path))
	plan, _ := PlanGuidance(in, []string{"a"}, nil)
	if len(plan.Changes) != 1 || !plan.Changes[0].Created {
		t.Fatalf("plan = %+v", plan)
	}
	type result struct {
		res GuidanceResult
		err error
	}
	const writers = 8
	results := make(chan result, writers)
	start := make(chan struct{})
	for range writers {
		go func() {
			<-start
			res, err := ApplyGuidance(in, []string{"a"}, nil, plan.Token, nil)
			results <- result{res, err}
		}()
	}
	close(start)
	wins, stale := 0, 0
	for range writers {
		r := <-results
		switch {
		case r.err == nil && len(r.res.Applied) == 1 && len(r.res.Failures) == 0:
			wins++
		case errors.Is(r.err, ErrGuidanceStale), r.err == nil && len(r.res.Applied) == 0 && len(r.res.Failures) == 1 && isStale(r.res.Failures[0]):
			stale++
		default:
			t.Fatalf("apply = %+v, %v", r.res, r.err)
		}
	}
	if wins != 1 || stale != writers-1 {
		t.Fatalf("wins = %d, stale = %d", wins, stale)
	}
	if got := readText(t, path); got != plan.Changes[0].After {
		t.Errorf("winner overwritten: %q", got)
	}
}

// The concurrent test cannot choose which check a loser fails; this one
// creates the file after the final review check, where only O_EXCL protects it.
func TestGuidanceCreateIsExclusive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "AGENTS.md")
	change := GuidanceChange{Path: path, Created: true, After: "reviewed guidance"}
	if err := checkGuidanceChange(change); err != nil {
		t.Fatal(err)
	}
	writeText(t, path, "external instructions")
	if err := commitGuidanceChange(change); !errors.Is(err, ErrGuidanceStale) {
		t.Fatalf("expected stale plan, got %v", err)
	}
	if got := readText(t, path); got != "external instructions" {
		t.Fatalf("external instructions lost: %q", got)
	}
}

func TestCreateExclusiveRemovesUnfinishedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.md")
	failed := errors.New("write failed")
	if err := createExclusive(path, func(*os.File) error { return failed }); err != failed {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("unfinished file kept: %v", err)
	}
}

func TestGuidanceSettlesBlocksOfDifferentModes(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.md"), filepath.Join(dir, "b.md")
	in := guidanceInput(t, guidanceReader("claude", a, b))
	writeText(t, a, in.instructions(ModePassive))
	writeText(t, b, in.instructions(ModeActive))

	want := []GuidanceBlock{{a, ModePassive}, {b, ModeActive}}
	if got := GuidanceStatus(in)[0]; got.State != "broken" || got.Detail != "mixed_modes" || got.Mode != "" || !slices.Equal(got.Blocks, want) {
		t.Fatalf("status = %+v", got)
	}
	// Without a mode there is nothing to settle on.
	plan, err := PlanGuidance(in, []string{"claude"}, nil)
	if err != nil || len(plan.Changes) != 0 || len(plan.Skipped) != 1 || plan.Skipped[0].Reason != "mixed_modes" {
		t.Fatalf("plan without a mode = %+v, %v", plan, err)
	}
	plan, err = PlanGuidance(in, []string{"claude"}, map[string]string{"claude": ModeActive})
	if err != nil || len(plan.Changes) != 1 || plan.Changes[0].Path != a || plan.Changes[0].After != in.instructions(ModeActive) {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
}

func TestGuidanceSettlesWhileAnotherFileLosesItsBlock(t *testing.T) {
	dir := t.TempDir()
	own, shared := filepath.Join(dir, "own.md"), filepath.Join(dir, "shared.md")
	in := guidanceInput(t, guidanceReader("codex", own, shared), guidanceReader("gemini", shared))
	writeText(t, own, in.instructions(ModePassive))
	writeText(t, shared, in.instructions(ModeActive))

	in.Remove = []string{"gemini"}
	plan, err := PlanGuidance(in, []string{"codex"}, map[string]string{"codex": ModeActive})
	if err != nil || len(plan.Changes) != 2 || plan.Changes[0].Path != own || plan.Changes[0].Removed || !plan.Changes[1].Removed {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
}

func TestGuidanceNamesTheBlockThatKeepsModesApart(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.md"), filepath.Join(dir, "b.md")
	in := guidanceInput(t, guidanceReader("claude", a, b))
	writeText(t, a, in.instructions(ModePassive))
	writeText(t, b, strings.Replace(in.instructions(ModeActive), "Open only", "Always open", 1))

	if got := GuidanceStatus(in)[0]; got.State != "broken" || got.Detail != StateModified || got.File != b {
		t.Fatalf("status = %+v", got)
	}
}

func TestGuidanceSwitchesEveryBlockATargetReads(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.md"), filepath.Join(dir, "b.md")
	in := guidanceInput(t, guidanceReader("claude", a, b))
	writeText(t, a, in.instructions(ModePassive))
	writeText(t, b, in.instructions(ModePassive))

	modes := map[string]string{"claude": ModeActive}
	plan, err := PlanGuidance(in, []string{"claude"}, modes)
	if err != nil || len(plan.Changes) != 2 {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
	if res, err := ApplyGuidance(in, []string{"claude"}, modes, plan.Token, nil); err != nil || len(res.Applied) != 2 {
		t.Fatalf("apply = %+v, %v", res, err)
	}
	if got := GuidanceStatus(in)[0]; got.State != "configured" || got.Mode != ModeActive {
		t.Errorf("status = %+v", got)
	}
}

// A target nobody picked reads the switched file and one of its own.
func TestGuidanceSwitchTakesAlongTheOtherBlocksOfItsReaders(t *testing.T) {
	dir := t.TempDir()
	shared, own := filepath.Join(dir, "shared.md"), filepath.Join(dir, "own.md")
	in := guidanceInput(t, guidanceReader("gemini", shared), guidanceReader("codex", own, shared))
	for _, before := range []string{in.instructions(ModePassive), "no guidance yet\n"} {
		writeText(t, shared, before)
		writeText(t, own, in.instructions(ModePassive))
		plan, err := PlanGuidance(in, []string{"gemini"}, map[string]string{"gemini": ModeActive})
		if err != nil || len(plan.Changes) != 2 || plan.Changes[1].Path != own || !slices.Equal(plan.Changes[1].Targets, []string{"codex"}) {
			t.Fatalf("plan = %+v, %v", plan, err)
		}
	}
}

func TestGuidanceSwitchSaysWhichReaderItCannotTakeAlong(t *testing.T) {
	dir := t.TempDir()
	shared, own := filepath.Join(dir, "shared.md"), filepath.Join(dir, "own.md")
	in := guidanceInput(t, guidanceReader("gemini", shared), guidanceReader("codex", own, shared))
	writeText(t, shared, in.instructions(ModePassive))
	writeText(t, own, strings.Replace(in.instructions(ModePassive), "Open only", "Always open", 1))

	plan, err := PlanGuidance(in, []string{"gemini"}, map[string]string{"gemini": ModeActive})
	if err != nil || len(plan.Changes) != 1 || !slices.Equal(plan.Skipped, []GuidanceSkip{{"codex", StateModified}}) {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
}

func TestGuidanceSwitchTakesAlongAReaderThatIsNotSynced(t *testing.T) {
	dir := t.TempDir()
	own, shared, pending := filepath.Join(dir, "own.md"), filepath.Join(dir, "shared.md"), filepath.Join(dir, "pending.md")
	for _, order := range [][]string{{own, shared, pending}, {pending, own, shared}} {
		in := guidanceInput(t, guidanceReader("gemini", shared), guidanceReader("codex", order...))
		for _, path := range order {
			writeText(t, path, in.instructions(ModePassive))
		}
		sources := in.Readers[1].Sources
		sources[slices.Index(order, pending)].Live = false

		plan, err := PlanGuidance(in, []string{"gemini"}, map[string]string{"gemini": ModeActive})
		paths := []string{}
		for _, c := range plan.Changes {
			paths = append(paths, c.Path)
		}
		if err != nil || !slices.Equal(slices.Sorted(slices.Values(paths)), []string{own, shared}) {
			t.Fatalf("changes = %v, %v", paths, err)
		}
		if got := GuidanceStatus(in)[1]; got.Detail != "not_synced" || got.File != pending {
			t.Fatalf("status = %+v", got)
		}
	}
}

func TestGuidanceSwitchSaysWhichReaderItCannotCheck(t *testing.T) {
	block := Instructions("/notes", "", ModePassive)
	for reason, content := range map[string]string{
		"unsupported":  "caf\xe9 rules\n",
		StateMalformed: strings.Replace(block, "<!-- /skillshare:memory -->", "", 1),
	} {
		dir := t.TempDir()
		shared, own := filepath.Join(dir, "shared.md"), filepath.Join(dir, "own.md")
		in := guidanceInput(t, guidanceReader("gemini", shared), guidanceReader("codex", own, shared))
		writeText(t, shared, in.instructions(ModePassive))
		writeText(t, own, content)

		plan, err := PlanGuidance(in, []string{"gemini"}, map[string]string{"gemini": ModeActive})
		if err != nil || len(plan.Changes) != 1 || !slices.Equal(plan.Skipped, []GuidanceSkip{{"codex", reason}}) {
			t.Fatalf("%s: plan = %+v, %v", reason, plan, err)
		}
	}
}

func TestGuidanceRefusesTwoModesForAFileReadByBoth(t *testing.T) {
	dir := t.TempDir()
	shared, own := filepath.Join(dir, "shared.md"), filepath.Join(dir, "own.md")
	in := guidanceInput(t, guidanceReader("gemini", shared), guidanceReader("codex", own, shared))
	writeText(t, shared, in.instructions(ModePassive))
	writeText(t, own, in.instructions(ModeActive))

	_, err := PlanGuidance(in, []string{"codex", "gemini"}, map[string]string{"codex": ModePassive, "gemini": ModeActive})
	if !errors.Is(err, ErrGuidanceModes) {
		t.Fatalf("err = %v", err)
	}
}

func TestGuidanceLeavesUnsafeFilesUntouched(t *testing.T) {
	block := Instructions("/notes", "", ModePassive)
	cases := map[string]struct{ content, detail string }{
		"non-UTF-8": {"caf\xe9 rules\n", "unsupported"},
		"modified":  {"own\n" + strings.Replace(block, "Open only", "Always open", 1), "modified"},
		"malformed": {"own\n" + strings.TrimSuffix(block, blockEnd+"\n"), "malformed"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			own := writeText(t, filepath.Join(t.TempDir(), "own.md"), tc.content)
			in := guidanceInput(t, guidanceReader("a", own))
			in.Root = "/notes"
			if got := GuidanceStatus(in)[0]; got.State != "broken" || got.Detail != tc.detail || got.File != own {
				t.Fatalf("status = %+v", got)
			}
			plan, err := PlanGuidance(in, []string{"a"}, nil)
			if err != nil || len(plan.Changes) != 0 || len(plan.Skipped) != 1 || plan.Skipped[0].Reason != tc.detail {
				t.Fatalf("plan = %+v, %v", plan, err)
			}
			if res, err := ApplyGuidance(in, []string{"a"}, nil, plan.Token, nil); err != nil || len(res.Applied) != 0 || len(res.Failures) != 0 {
				t.Fatalf("apply = %+v, %v", res, err)
			}
			if got := readText(t, own); got != tc.content {
				t.Errorf("bytes changed: %q", got)
			}
		})
	}
}

func TestInstructionsByModeIsWhatEachModeGives(t *testing.T) {
	root := t.TempDir()
	texts := InstructionsByMode(root, "")
	if texts[ModePassive] == texts[ModeActive] || texts[ModePassive] != Instructions(root, "", ModePassive) || texts[ModeActive] != Instructions(root, "", ModeActive) {
		t.Errorf("%q", texts)
	}
	if got := (GuidanceInput{Root: root, Texts: map[string]string{ModeActive: "given"}}).instructions(ModeActive); got != "given" {
		t.Errorf("the folder was looked at again: %q", got)
	}
}

func TestGuidanceResetPutsTheStandardTextBack(t *testing.T) {
	t.Run("global", func(t *testing.T) { testGuidanceReset(t, "") })
	t.Run("project", func(t *testing.T) { testGuidanceReset(t, t.TempDir()) })
}

func testGuidanceReset(t *testing.T, project string) {
	in := guidanceInput(t)
	in.ProjectRoot = project
	block := in.instructions(ModeActive)
	before := "mine\r\n\r\n" + strings.ReplaceAll(strings.Replace(block, "Open only", "Always open", 1), "\n", "\r\n") + "after\r\n"
	own := writeText(t, filepath.Join(t.TempDir(), "own.md"), before)
	in.Readers = []GuidanceReader{guidanceReader("a", own), guidanceReader("b", own)}
	in.Reset = []string{"a", "b"}

	plan, err := PlanGuidance(in, nil, nil)
	if err != nil || len(plan.Changes) != 1 || !slices.Equal(plan.Changes[0].Targets, in.Reset) {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
	if res, err := ApplyGuidance(in, nil, nil, plan.Token, nil); err != nil || len(res.Applied) != 1 {
		t.Fatalf("apply = %+v, %v", res, err)
	}
	if got, want := readText(t, own), "mine\r\n\r\n"+strings.ReplaceAll(block, "\n", "\r\n")+"after\r\n"; got != want {
		t.Errorf("file = %q", got)
	}
	versions, err := syncpkg.FileBackupVersions(own)
	if err != nil || len(versions) != 1 {
		t.Fatalf("backups = %+v, %v", versions, err)
	}
	if _, err := syncpkg.RestoreFileBackup(own, versions[0].ID, false); err != nil || readText(t, own) != before {
		t.Errorf("the edit cannot be restored: %v", err)
	}
}

func TestGuidanceResetChangesOnlyTheEditedBlock(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.md"), filepath.Join(dir, "b.md")
	in := guidanceInput(t, guidanceReader("claude", a, b))
	writeText(t, a, in.instructions(ModePassive))
	writeText(t, b, strings.Replace(in.instructions(ModeActive), "Open only", "Always open", 1))
	in.Reset = []string{"claude"}

	plan, err := PlanGuidance(in, nil, nil)
	if err != nil || len(plan.Changes) != 1 || plan.Changes[0].Path != b || plan.Changes[0].After != in.instructions(ModeActive) {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
}

func TestGuidanceResetSkipsWhatWasNotEdited(t *testing.T) {
	block := Instructions("/notes", "", ModePassive)
	for reason, content := range map[string]string{
		"configured":   block,
		"unconfigured": "own\n",
		StateMalformed: strings.TrimSuffix(block, blockEnd+"\n"),
	} {
		in := guidanceInput(t, guidanceReader("a", writeText(t, filepath.Join(t.TempDir(), "own.md"), content)))
		in.Root, in.Reset = "/notes", []string{"a"}
		plan, err := PlanGuidance(in, nil, nil)
		if err != nil || len(plan.Changes) != 0 || !slices.Equal(plan.Skipped, []GuidanceSkip{{"a", reason}}) {
			t.Errorf("%s: plan = %+v, %v", reason, plan, err)
		}
	}
}

func TestGuidanceResetRefusesASecondRequestForTheTarget(t *testing.T) {
	in := guidanceInput(t, guidanceReader("a", filepath.Join(t.TempDir(), "own.md")))
	in.Reset = []string{"a"}
	if _, err := PlanGuidance(in, []string{"a"}, nil); err == nil {
		t.Error("connect and reset succeeded")
	}
	in.Remove = []string{"a"}
	if _, err := PlanGuidance(in, nil, nil); err == nil {
		t.Error("remove and reset succeeded")
	}
}

// Someone renamed the index in the file by hand, as skillshare would have done.
func TestGuidanceEditedIntoTheCurrentTextCanBeChanged(t *testing.T) {
	for _, c := range []struct{ now, mode string }{{ModePassive, ""}, {ModePassive, ModeActive}, {ModePassive, "remove"}, {ModeActive, "remove"}} {
		in, mode := guidanceInput(t), c.mode
		want := in.instructions(c.now)
		_, _, body := splitWant(want)
		stale := "mine\n" + strings.Replace(want, bodyHash(body), "0123456789abcdef", 1)
		own := writeText(t, filepath.Join(t.TempDir(), "own.md"), stale)
		in.Readers = []GuidanceReader{guidanceReader("a", own)}
		if got := GuidanceStatus(in)[0]; got.State != "outdated" {
			t.Fatalf("status = %+v", got)
		}
		names, modes, after := []string{"a"}, map[string]string{"a": mode}, "mine\n"+in.instructions(mode)
		if mode == "remove" {
			names, modes, after, in.Remove = nil, nil, "mine\n", names
		}
		plan, err := PlanGuidance(in, names, modes)
		if err != nil || len(plan.Changes) != 1 || plan.Changes[0].After != after {
			t.Errorf("%s to %q: plan = %+v, %v", c.now, mode, plan, err)
		}
	}
}
