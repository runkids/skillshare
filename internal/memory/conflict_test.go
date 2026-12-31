package memory

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const declared = "---\nokf_version: \"0.3\"\n---\n"

// findingList is "code path target" for every finding, sorted.
func findingList(t *testing.T, root, project string) []string {
	t.Helper()
	findings, err := Doctor(root, project)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range findings {
		got = append(got, strings.Join(strings.Fields(strings.Join([]string{f.Code, f.Path, f.Reason, f.Target}, " ")), " "))
	}
	slices.Sort(got)
	return got
}

// spellings writes both spellings of an index, or skips on a disk that ignores case.
func spellings(t *testing.T, root, dir, upper, lower string) {
	t.Helper()
	for name, content := range map[string]string{"INDEX.md": upper, "index.md": lower} {
		if err := os.WriteFile(filepath.Join(root, dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if names, _ := rootFiles(filepath.Join(root, dir), indexName); len(names) != 2 {
		t.Skip("this disk ignores case")
	}
}

func TestAnArchivedLinkIsReportedWhereItIsWritten(t *testing.T) {
	notes := map[string]string{
		"dir/index.md":      "- [Entry](entry.md)\n- [Up](../up.md)\n",
		"dir/deep/a.md":     "# A\n",
		"dir/deep/INDEX.md": "- [Entry](../entry.md)\n- [A](a.md)\n",
		"dir/entry.md":      archivedText("2026-01-01", "Moved.", "# Entry\n"),
		"up.md":             archivedText("2026-01-01", "Moved.", "# Up\n"),
	}
	notes["index.md"] = declared + "- [Dir](dir/)\n- [Up](up.md)\n- [Deep](dir/deep/)\n"
	want := []string{
		"archived_link dir/deep/INDEX.md dir/entry.md",
		"archived_link dir/index.md dir/entry.md",
		"archived_link dir/index.md up.md",
		"archived_link index.md up.md",
	}
	if got := findingList(t, recallCorpus(t, notes), ""); !slices.Equal(got, want) {
		t.Errorf("declared: %q", got)
	}
	// Without the declaration a file of this name can be an ordinary note.
	notes["index.md"] = strings.TrimPrefix(notes["index.md"], declared)
	if got := findingList(t, recallCorpus(t, notes), ""); !slices.Equal(got, want[3:]) {
		t.Errorf("undeclared: %q", got)
	}
}

func TestTwoIndexesInAFolderAreReportedAndLeftAlone(t *testing.T) {
	long := strings.Repeat("Wait for the health check before removing the old release. ", 3)
	stale := "---\nstale_after: 2020-01-01\n---\n"
	for name, head := range map[string]string{"declared": declared, "undeclared": ""} {
		t.Run(name, func(t *testing.T) {
			root := recallCorpus(t, map[string]string{
				"index.md":    head + "- [Dir](dir/)\n",
				"dir/one.md":  "# One\n\n" + long + "\n",
				"dir/two.md":  "# Two\n\n" + long + "\n",
				"dir/gone.md": archivedText("2026-01-01", "Moved.", "# Gone\n"),
			})
			// Each could be repaired: a broken link, an archived one, a repeated passage, a review.
			body := "- [One](one.md)\n- [Two](two.md)\n- [Gone](gone.md)\n- [Missing](missing.md)\n\n" + long + "\n"
			spellings(t, root, "dir", stale+body, body)
			findings, err := Doctor(root, "")
			if err != nil {
				t.Fatal(err)
			}
			if len(findings) != 2 {
				t.Fatalf("findings: %+v", findings)
			}
			for _, f := range findings {
				want := []string{"dir/one.md", "dir/two.md"}
				if f.Code == "index_conflict" {
					want = []string{"dir/INDEX.md", "dir/index.md"}
				}
				if !slices.Equal(f.Paths, want) {
					t.Errorf("%s: %q", f.Code, f.Paths)
				}
			}
		})
	}
}

func TestTwoRootIndexesLeaveTheOtherFilesToTheirChecks(t *testing.T) {
	long := strings.Repeat("Wait for the health check before removing the old release. ", 3)
	root := recallCorpus(t, map[string]string{
		"a.md":         "# A\n\n" + long + "\n",
		"dir/index.md": "- [Gone](gone.md)\n- [Old](old.md)\n",
		"dir/old.md":   archivedText("2026-01-01", "Moved.", "# Old\n"),
		"both/note.md": "# Note\n",
	})
	spellings(t, root, "both", "# One\n", "# Two\n")
	spellings(t, root, ".", declared+"[Missing](missing.md)\n\n"+long+"\n", "[Old](dir/old.md)\n\n"+long+"\n")
	want := []string{
		"archived_link dir/index.md dir/old.md",
		"broken_link dir/index.md dir/gone.md",
		"index_conflict INDEX.md",
		"index_conflict both/INDEX.md",
	}
	if got := findingList(t, root, ""); !slices.Equal(got, want) {
		t.Errorf("findings: %q", got)
	}
}

func TestAConflictIsReportedBesideAnIndexThatCannotBeRead(t *testing.T) {
	root := recallCorpus(t, map[string]string{"a.md": "# A\n"})
	spellings(t, root, ".", "# Index\n", "\xff")
	want := []string{"index_conflict INDEX.md", "index_error INDEX.md"}
	if got := findingList(t, root, ""); !slices.Equal(got, want) {
		t.Errorf("findings: %q", got)
	}
}

func TestAFolderOfADeclaredLibraryGetsNoSecondIndex(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := recallCorpus(t, map[string]string{"index.md": declared + "[CI](ci/)\n", "ci/INDEX.md": "# CI\n", "ci/a.md": "# A\n"})
	if _, err := os.Stat(filepath.Join(root, "INDEX.md")); err == nil {
		t.Skip("this disk ignores case")
	}
	if _, err := Write(root, "ci/index.md", "# Second\n", ""); !errors.Is(err, ErrIndexConflict) {
		t.Errorf("write: %v", err)
	}
	a, _ := Read(root, "ci/a.md")
	if _, err := Move(root, "ci/a.md", "ci/index.md", a.Version); !errors.Is(err, ErrIndexConflict) {
		t.Errorf("move: %v", err)
	}
	// Another folder has none yet, and the one here may change its spelling.
	if _, err := Write(root, "docs/index.md", "# Docs\n", ""); err != nil {
		t.Errorf("first index: %v", err)
	}
	index, _ := Read(root, "ci/INDEX.md")
	if _, err := Move(root, "ci/INDEX.md", "ci/index.md", index.Version); err != nil {
		t.Errorf("rename: %v", err)
	}
	// Moving an index elsewhere must not put it beside another one either.
	docs, _ := Read(root, "docs/index.md")
	if _, err := Move(root, "docs/index.md", "ci/INDEX.md", docs.Version); !errors.Is(err, ErrIndexConflict) {
		t.Errorf("move of an index: %v", err)
	}

	plain := recallCorpus(t, map[string]string{"index.md": "# Notes\n", "ci/INDEX.md": "# CI\n"})
	if _, err := Write(plain, "ci/index.md", "# A note of this name\n", ""); err != nil {
		t.Errorf("undeclared: %v", err)
	}
}

func TestAConflictedIndexTakesOnlyTheUsersOwnChanges(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := recallCorpus(t, map[string]string{"index.md": declared + "[Dir](dir/)\n", "dir/a.md": "# A\n"})
	spellings(t, root, "dir", "# One\n", "# Two\n")
	for rel, want := range map[string]error{"dir/INDEX.md": ErrIndexConflict, "dir/index.md": ErrIndexConflict, "dir/a.md": nil, "index.md": nil} {
		if err := RefuseRepair(root, rel); !errors.Is(err, want) {
			t.Errorf("%s: %v", rel, err)
		}
	}
	upper, _ := Read(root, "dir/INDEX.md")
	if _, err := Write(root, "dir/INDEX.md", "# One and two\n", upper.Version); err != nil {
		t.Errorf("write: %v", err)
	}
	lower, _ := Read(root, "dir/index.md")
	if _, err := Delete(root, "dir/index.md", lower.Version); err != nil {
		t.Errorf("delete: %v", err)
	}
	if err := RefuseRepair(root, "dir/INDEX.md"); err != nil {
		t.Errorf("after the merge: %v", err)
	}
}

func TestAChainWithoutACurrentVersionIsReportedOnce(t *testing.T) {
	notes := map[string]string{
		"a.md":     "---\nstatus: deprecated\nsuperseded_by: b.md\n---\n# Upload a\n",
		"b.md":     "---\nstatus: deprecated\nsuperseded_by: c.md\n---\n# Upload b\n",
		"c.md":     "---\nstatus: deprecated\nstale_after: 2020-01-01\nx-skillshare-watch: gone.go\n---\n# Upload c\n",
		"past.md":  "---\nstatus: deprecated\nsuperseded_by: alone.md\nx-skillshare-archived-at: 2026-01-01\n---\n# Past\n",
		"alone.md": "---\nstatus: deprecated\nstale_after: 2020-01-01\n---\n# Alone\n",
		"old.md":   "---\nstatus: deprecated\nsuperseded_by: ended.md\n---\n# Old\n",
		"ended.md": archivedText("2026-01-01", "Over.", "# Ended\n"),
		"index.md": declared,
	}
	root := recallCorpus(t, notes)
	findings, err := Doctor(root, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].Reason != "replacement_deprecated" || !slices.Equal(findings[0].Paths, []string{"c.md", "a.md", "b.md"}) || !strings.Contains(findings[0].Detail, "or archive it") {
		t.Fatalf("declared: %+v", findings)
	}
	if results, err := Recall(root, "upload", 5, History{}); err != nil || len(results.Hits) != 0 {
		t.Errorf("recall: %+v %v", results, err)
	}

	// In any other folder c.md is still found and in use, so nothing is missing and its dates count.
	notes["index.md"] = "[c](c.md) [alone](alone.md)\n"
	root = recallCorpus(t, notes)
	if hits, err := recallHits(root, "upload", 5, History{}); err != nil || len(hits) == 0 || hits[0].Path != "c.md" {
		t.Errorf("undeclared recall: %+v %v", hits, err)
	}
	want := []string{"review_due alone.md", "review_due c.md", "source_missing c.md file_unavailable gone.go"}
	if got := findingList(t, root, t.TempDir()); !slices.Equal(got, want) {
		t.Errorf("undeclared: %q", got)
	}
}

func TestAReviewReminderDoesNotCallTheNoteActive(t *testing.T) {
	meta, _, _ := parseMeta("---\nstatus: draft\nstale_after: 2020-01-01\n---\n")
	f := dueReview(Note{Path: "a.md", Metadata: meta}, time.Now())
	if f == nil || strings.Contains(f.Detail, "active") {
		t.Errorf("finding: %+v", f)
	}
}

// A folder or link of that name is no note, but it is in the way all the same.
func TestAConflictIsReportedWhenOneOfTheTwoIsNoNote(t *testing.T) {
	root := recallCorpus(t, map[string]string{"index.md": declared + "[A](dir/a.md)\n", "dir/index.md": "[Gone](gone.md)\n", "dir/a.md": "# A\n"})
	if err := os.Mkdir(filepath.Join(root, "dir", "INDEX.md"), 0755); err != nil {
		t.Skip("this disk ignores case")
	}
	if got := findingList(t, root, ""); !slices.Equal(got, []string{"index_conflict dir/index.md"}) {
		t.Errorf("findings: %q", got)
	}
}

// One of them goes in the merge, and a link to it would then lead nowhere.
func TestTwoIndexesAreNotSuggestedForTheRootIndex(t *testing.T) {
	root := recallCorpus(t, map[string]string{"index.md": "# Mine\n", "dir/a.md": "# A\n"})
	spellings(t, root, "dir", "# One\n", "# Two\n")
	if got := findingList(t, root, ""); !slices.Equal(got, []string{"index_conflict dir/INDEX.md", "unindexed dir/a.md index.md"}) {
		t.Errorf("findings: %q", got)
	}
}

func TestAnIndexFromAFolderSpelledAlikeIsNoNewSpelling(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := recallCorpus(t, map[string]string{"index.md": declared, "ci/index.md": "# CI\n"})
	if _, err := os.Stat(filepath.Join(root, "CI")); err == nil {
		t.Skip("this disk ignores case")
	}
	other, err := Write(root, "CI/index.md", "# Other\n", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Move(root, "CI/index.md", "ci/INDEX.md", other.Version); !errors.Is(err, ErrIndexConflict) {
		t.Errorf("move: %v", err)
	}
}

func TestABrokenChainIsReportedAtItsLastLink(t *testing.T) {
	root := recallCorpus(t, map[string]string{
		"index.md": declared,
		"a.md":     "---\nstatus: deprecated\nsuperseded_by: b.md\n---\n# A\n",
		"b.md":     "---\nstatus: deprecated\nsuperseded_by: c.md\n---\n# B\n",
		"c.md":     "---\nstatus: draft\n---\n# C\n",
		"m.md":     "---\nstatus: deprecated\nsuperseded_by: n.md\n---\n# M\n",
		"n.md":     "---\nstatus: deprecated\nsuperseded_by: gone.md\n---\n# N\n",
		"x.md":     "---\nstatus: deprecated\nsuperseded_by: y.md\n---\n# X\n",
		"y.md":     "---\nstatus: deprecated\nsuperseded_by: x.md\n---\n# Y\n",
	})
	findings, err := Doctor(root, "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range findings {
		if f.Code == "replacement" {
			got = append(got, f.Path+" "+f.Reason)
		}
	}
	// Every note of a circle is part of the mistake.
	want := []string{"b.md replacement_skipped", "n.md replacement_missing", "x.md replacement_cycle", "y.md replacement_cycle"}
	if !slices.Equal(got, want) {
		t.Errorf("findings: %q", got)
	}
}

func TestARetiredLessonsFileIsNotToldToBeArchived(t *testing.T) {
	root := recallCorpus(t, map[string]string{
		"index.md":   declared + "[L](learned.md)\n",
		"learned.md": "---\nstatus: deprecated\n---\n# Lessons\n",
		"a.md":       "---\nstatus: deprecated\nsuperseded_by: learned.md\n---\n# A\n",
	})
	findings, err := Doctor(root, "")
	if err != nil || len(findings) != 1 || findings[0].Path != "learned.md" || strings.Contains(findings[0].Detail, "archive") {
		t.Errorf("findings: %+v %v", findings, err)
	}
}

func TestADueLessonsFileIsNotToldToBeArchived(t *testing.T) {
	due := "---\nstale_after: 2020-01-01\n---\n# Due\n"
	root := recallCorpus(t, map[string]string{"index.md": "[L](learned.md) [A](a.md)\n", "learned.md": due, "a.md": due})
	findings, err := Doctor(root, "")
	if err != nil || len(findings) != 2 {
		t.Fatalf("findings: %+v %v", findings, err)
	}
	for _, f := range findings {
		if archive := strings.HasSuffix(f.Detail, "to the next date, or archive the note."); archive != (f.Path == "a.md") || !strings.HasSuffix(f.Detail, ".") {
			t.Errorf("%s: %s", f.Path, f.Detail)
		}
	}
}

func TestAReplacedNoteShowsNoStatusOfItsOwn(t *testing.T) {
	root := recallCorpus(t, map[string]string{
		"old.md": "---\nstatus: deprecated\nsuperseded_by: new.md\n---\n# Zebra\n",
		"new.md": "# New\n",
	})
	hits, err := recallHits(root, "zebra", 5, History{Superseded: true})
	if err != nil || len(hits) != 1 || hits[0].Status != "" {
		t.Errorf("hits: %+v %v", hits, err)
	}
}
