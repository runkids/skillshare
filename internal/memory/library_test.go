package memory

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func hitPaths(t *testing.T, root string, history History) ([]string, map[string]int) {
	t.Helper()
	results, err := Recall(root, "upload", 50, history)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, hit := range results.Hits {
		paths = append(paths, hit.Path)
	}
	slices.Sort(paths)
	return slices.Compact(paths), results.Skipped
}

func TestOnlyADeclaredFolderLeavesNotesOut(t *testing.T) {
	notes := map[string]string{
		"index.md":      "# Upload index\n\n- [Wiki](wiki/)\n- [Draft](draft.md)\n- [Dropped](dropped.md)\n- [Log](log.md)\n",
		"log.md":        "# Upload log\n",
		"wiki/index.md": "# Upload wiki\n",
		"wiki/log.md":   "# Upload wiki log\n",
		"draft.md":      "---\nstatus: draft\n---\n# Upload draft\n",
		"odd.md":        "---\nstatus: published\n---\n# Upload odd\n",
		"dropped.md":    "---\nstatus: deprecated\n---\n# Upload dropped\n",
		"plain.md":      "# Upload plain\n",
		"stable.md":     "---\nstatus: stable\n---\n# Upload stable\n",
	}
	all := slices.Sorted(maps.Keys(notes))
	root := recallCorpus(t, notes)
	if got, skipped := hitPaths(t, root, History{}); !slices.Equal(got, all) || len(skipped) != 0 {
		t.Fatalf("plain folder: %v %v", got, skipped)
	}

	notes["index.md"] = "---\nokf_version: \"0.3\"\n---\n" + notes["index.md"]
	root = recallCorpus(t, notes)
	got, skipped := hitPaths(t, root, History{})
	if want := map[string]int{"index": 2, "log": 2, "draft": 1, "status": 1, "deprecated": 1}; !slices.Equal(got, []string{"plain.md", "stable.md"}) || !maps.Equal(skipped, want) {
		t.Fatalf("declared folder: %v %v", got, skipped)
	}
	if got, skipped := hitPaths(t, root, History{Skipped: true}); !slices.Equal(got, all) || len(skipped) != 0 {
		t.Fatalf("on request: %v %v", got, skipped)
	}
	brief, err := Brief(root, "", "upload", 4000, false)
	if err != nil || brief.Skipped["draft"] != 1 {
		t.Fatalf("%+v %v", brief, err)
	}
	for rel, want := range map[string]bool{"wiki/index.md": true, "plain.md": true, "draft.md": false, "dropped.md": false, "log.md": false, "odd.md": false} {
		if strings.Contains(brief.Text, rel) != want {
			t.Errorf("brief has %s = %v:\n%s", rel, !want, brief.Text)
		}
	}
	findings, err := Doctor(root, "")
	if err != nil {
		t.Fatal(err)
	}
	var unlisted []string
	for _, f := range findings {
		if f.Code == "unindexed" {
			unlisted = append(unlisted, f.Path)
		}
	}
	if slices.Sort(unlisted); !slices.Equal(unlisted, []string{"odd.md", "plain.md", "stable.md"}) {
		t.Errorf("unindexed: %v", unlisted)
	}
}

func TestFolderIndexesListTheirNotes(t *testing.T) {
	root := recallCorpus(t, map[string]string{
		"index.md":           "---\nokf_version: \"0.3\"\n---\n[CI](ci/)\n",
		"ci/index.md":        "[Release](release.md) [Up](../top.md) [Root](/rooted.md) [Gone](gone.md) [Deep](deep/index.md) [Out](../../out.md) [Disk](/nowhere.md)\n",
		"ci/release.md":      "# Release\n",
		"ci/deep/index.md":   "[Note](note.md)\n",
		"ci/deep/note.md":    "# Note\n",
		"ci/deep/release.md": "# Same name elsewhere\n",
		"top.md":             "# Top\n",
		"rooted.md":          "# Rooted\n",
	})
	findings, err := Doctor(root, "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range findings {
		got = append(got, f.Code+" "+f.Path+" "+f.Target)
	}
	if slices.Sort(got); !slices.Equal(got, []string{"broken_link ci/index.md ci/gone.md", "unindexed ci/deep/release.md index.md"}) {
		t.Fatalf("findings: %q", got)
	}
}

func TestInstructionsBeforeInitHoldAfterIt(t *testing.T) {
	root := filepath.Join(t.TempDir(), "memory")
	before := Instructions(root, "", ModeActive)
	if err := Init(root, false); err != nil {
		t.Fatal(err)
	}
	if after := Instructions(root, "", ModeActive); after != before {
		t.Errorf("guidance changed with the folder:\n%s\n---\n%s", before, after)
	}
}

func TestFolderWithoutAnIndexWorks(t *testing.T) {
	root := recallCorpus(t, map[string]string{"a.md": "# Upload\nRetry.\n"})
	if brief, err := Brief(root, "", "upload", 2000, false); err != nil || !strings.Contains(brief.Text, "Retry.") {
		t.Errorf("brief: %+v %v", brief, err)
	}
	if findings, err := Doctor(root, ""); err != nil || len(findings) != 0 {
		t.Errorf("doctor: %+v %v", findings, err)
	}
	if _, err := PlanIndexLink(root, "a.md", "x", ""); !errors.Is(err, ErrNoIndex) {
		t.Errorf("index link: %v", err)
	}
	if text := Instructions(root, "", ModeActive); strings.Contains(text, "index.md") || !strings.Contains(text, "has no index") {
		t.Errorf("guidance: %s", text)
	}
	// An index that is there but cannot be read is still an error.
	if err := os.WriteFile(filepath.Join(root, "index.md"), []byte{0xff}, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Brief(root, "", "upload", 2000, false); err == nil {
		t.Error("brief hid an unreadable index")
	}
	if hits, err := recallHits(root, "upload", 5, History{}); err != nil || len(hits) != 1 {
		t.Errorf("recall: %+v %v", hits, err)
	}
	if findings, err := Doctor(root, ""); err != nil || len(findings) != 1 || findings[0].Code != "index_error" || findings[0].Path != "index.md" {
		t.Errorf("doctor: %+v %v", findings, err)
	}
}

func TestIndexNameComesFromTheDisk(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	for _, name := range []string{"INDEX.md", "index.md", "Index.md"} {
		root := recallCorpus(t, map[string]string{name: "# Index\n\n## Pinned\nCheck the branch.\n", "a.md": "# A\n"})
		status := InspectIndex(root, mustList(t, root))
		if status.Path != name || len(status.Conflict) != 0 {
			t.Fatalf("status: %+v", status)
		}
		if _, err := LinkFromIndex(root, "a.md", status.Version, ""); err != nil {
			t.Fatal(err)
		}
		brief, err := Brief(root, "", "", 2000, false)
		if err != nil || !strings.HasPrefix(brief.Text, name+":3 Pinned") {
			t.Errorf("brief: %q %v", brief.Text, err)
		}
		if text := Instructions(root, "", ModeActive); !strings.Contains(text, "Read `"+name+"`") {
			t.Errorf("guidance does not name %s", name)
		}
		if names, _ := rootFiles(root, indexName); !slices.Equal(names, []string{name}) {
			t.Errorf("files: %v", names)
		}
	}
}

func TestTwoIndexesAreReportedAndNotEdited(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := recallCorpus(t, map[string]string{"INDEX.md": "# Upload old\n\n## Pinned\nFirst.\n", "a.md": "# Upload\n"})
	if _, err := Write(root, "index.md", "# New\n", ""); err == nil {
		t.Fatal("a second index was created")
	}
	if err := os.WriteFile(filepath.Join(root, "index.md"), []byte("# Upload new\n\n## Pinned\nSecond.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	names, _ := rootFiles(root, indexName)
	if len(names) != 2 {
		t.Skip("this disk ignores case")
	}
	status := InspectIndex(root, mustList(t, root))
	// a.md is not linked, but adding it would be refused until the user merges the two.
	if len(status.Conflict) != 2 || len(status.Unindexed) != 0 {
		t.Fatalf("status: %+v", status)
	}
	if _, err := PlanIndexLink(root, "a.md", status.Version, ""); !errors.Is(err, ErrIndexConflict) {
		t.Errorf("index link: %v", err)
	}
	brief, err := Brief(root, "", "", 2000, false)
	if err != nil || !strings.Contains(brief.Text, "First.") || !strings.Contains(brief.Text, "Second.") {
		t.Errorf("brief: %q %v", brief.Text, err)
	}
	findings, _ := Doctor(root, "")
	if len(findings) != 1 || findings[0].Code != "index_conflict" || len(findings[0].Paths) != 2 {
		t.Errorf("doctor: %+v", findings)
	}
}

func TestListSaysWhatCannotBeArchivedAndSearchShowsAnUnusualStatus(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	files := map[string]string{
		"index.md": "# Notes\n", "wiki/index.md": "# Wiki\n", "log.md": "# Log\n", "a.md": "---\nstatus: draft\n---\n# Upload\n",
	}
	for _, tc := range []struct{ index, kept string }{
		{"# Notes\n", "index.md"},
		{"---\nokf_version: \"0.3\"\n---\n# Notes\n", "index.md log.md wiki/index.md"},
	} {
		files["index.md"] = tc.index
		root := recallCorpus(t, files)
		notes, _, err := ListWithReplacements(root, "")
		if err != nil {
			t.Fatal(err)
		}
		var kept []string
		for _, note := range notes {
			if note.Kept {
				kept = append(kept, note.Path)
			}
		}
		slices.Sort(kept)
		if got := strings.Join(kept, " "); got != tc.kept {
			t.Errorf("kept: %q, want %q", got, tc.kept)
		}
		results, err := Recall(root, "upload", 5, History{Skipped: true})
		if err != nil || len(results.Hits) != 1 || results.Hits[0].Status != StatusDraft {
			t.Errorf("status: %+v %v", results.Hits, err)
		}
	}
}

func TestADraftReplacementDoesNotHideTheOldNote(t *testing.T) {
	old := "---\nstatus: deprecated\nsuperseded_by: ./new.md\n---\n# Zebra\nStripes.\n"
	for status, want := range map[string]string{"draft": "old.md replacement_skipped", "done": "old.md replacement_skipped", "deprecated": "", "stable": "new.md "} {
		root := recallCorpus(t, map[string]string{
			"index.md": "---\nokf_version: \"0.3\"\n---\n# Notes\n", "old.md": old, "new.md": "---\nstatus: " + status + "\n---\n# New\nSpots.\n",
		})
		results, err := Recall(root, "zebra", 5, History{})
		got := ""
		for _, hit := range results.Hits {
			got += hit.Path + " " + hit.Warning
		}
		if err != nil || got != want {
			t.Errorf("%s: %q %v, want %q", status, got, err, want)
		}
		findings, err := Doctor(root, "")
		told := slices.ContainsFunc(findings, func(f Finding) bool {
			return f.Path == "old.md" && f.Reason == "replacement_skipped" && strings.Contains(f.Detail, "status: stable")
		})
		if err != nil || told != (status == "draft" || status == "done") {
			t.Errorf("%s: doctor %+v %v", status, findings, err)
		}
		// Searching drafts too does not make one the current advice.
		results, err = Recall(root, "zebra", 5, History{Skipped: true})
		if status == "draft" && (err != nil || len(results.Hits) != 1 || results.Hits[0].Warning != "replacement_skipped") {
			t.Errorf("with drafts: %+v %v", results.Hits, err)
		}
	}
}

func TestAnIndexOrLogReplacesNoNote(t *testing.T) {
	old := "---\nstatus: deprecated\nsuperseded_by: ./%s\n---\n# Zebra\nStripes.\n"
	for _, target := range []string{"index.md", "log.md"} {
		root := recallCorpus(t, map[string]string{
			"index.md": "---\nokf_version: \"0.3\"\n---\n# Notes\n", "log.md": "# Log\n", "old.md": strings.ReplaceAll(old, "%s", target),
		})
		results, err := Recall(root, "zebra", 5, History{})
		if err != nil || len(results.Hits) != 1 || results.Hits[0].Warning != "replacement_invalid" {
			t.Errorf("%s: %+v %v", target, results.Hits, err)
		}
	}
}

func TestAnUnreadableLogIsNotCountedAsLeftOut(t *testing.T) {
	root := recallCorpus(t, map[string]string{"index.md": "---\nokf_version: \"0.3\"\n---\n# Notes\n"})
	if err := os.WriteFile(filepath.Join(root, "log.md"), []byte("\xff\xfe"), 0600); err != nil {
		t.Fatal(err)
	}
	if results, err := Recall(root, "notes", 5, History{}); err != nil || results.Skipped[SkipLog] != 0 {
		t.Errorf("%+v %v", results.Skipped, err)
	}
}

func TestEitherOfTwoIndexesCanDeclareTheFormat(t *testing.T) {
	declared := "---\nokf_version: \"0.3\"\n---\n# Notes\n"
	for _, files := range []map[string]string{{"INDEX.md": declared, "index.md": "# Notes\n"}, {"INDEX.md": "# Notes\n", "index.md": declared}} {
		root := t.TempDir()
		for name, text := range files {
			if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if names, _ := rootFiles(root, indexName); len(names) < 2 {
			t.Skip("this disk ignores letter case")
		}
		if lib, err := openLibrary(root); err != nil || !lib.okf {
			t.Errorf("%v: %+v %v", files, lib.okf, err)
		}
	}
}

func TestAnArchivedNoteIsNotAlsoCountedAsLeftOut(t *testing.T) {
	root := recallCorpus(t, map[string]string{
		"index.md": "---\nokf_version: \"0.3\"\n---\n# Notes\n",
		"old.md":   "---\nstatus: deprecated\nx-skillshare-archived-at: 2026-01-01\n---\n# Old\n",
	})
	results, err := Recall(root, "old", 5, History{})
	if err != nil || len(results.Hits) != 0 || results.Skipped[SkipDeprecated] != 0 {
		t.Errorf("%+v %v", results, err)
	}
}

func TestInitStopsAtAnIndexItCannotRead(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "index.md"), []byte("\xff\xfe"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Init(root, false); err == nil {
		t.Error("init went ahead")
	}
	if names, _ := rootFiles(root, learnedName); len(names) != 0 {
		t.Errorf("wrote %v", names)
	}
	if Ready(mustList(t, root)) {
		t.Error("ready with an unreadable index")
	}
}

func TestInitDeclaresNothingWhenItCannotSeeEveryNote(t *testing.T) {
	root := t.TempDir()
	closed := filepath.Join(root, "closed")
	if err := os.Mkdir(closed, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(closed, 0700) })
	if _, err := os.ReadDir(closed); err == nil {
		t.Skip("root, and Windows, read directories regardless of mode")
	}
	if err := Init(root, false); err != nil {
		t.Fatal(err)
	}
	if index, err := Read(root, indexName); err != nil || index.Metadata != nil {
		t.Errorf("%q %v", index.Content, err)
	}
}
