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

var archiveDay = time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)

func archiveNote(t *testing.T, root, rel, reason string) Note {
	t.Helper()
	note, err := Read(root, rel)
	if err != nil {
		t.Fatal(err)
	}
	archived, err := Archive(root, rel, reason, note.Version, archiveDay)
	if err != nil {
		t.Fatal(err)
	}
	return archived
}

func TestArchiveRestoreKeepsEveryByte(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	bodies := map[string]string{
		"plain.md":       "# CI\nRetry the upload job.\n",
		"frontmatter.md": "---\ntype: project\n---\n# Build notes\nUse the devcontainer.\n",
		"crlf.md":        "# CI\r\nRetry.\r\n",
		"no-newline.md":  "# CI\nRetry",
		"quote.md":       "> Superseded by [new](plain.md)\n\n# Old\n",
		"blank.md":       "\n\n# Leading blank lines\n",
		"empty.md":       "",
		"nested/deep.md": "# 發版\n先確認 CI。\n",
	}
	root := recallCorpus(t, bodies)
	for rel, body := range bodies {
		archived := archiveNote(t, root, rel, "  Fixed upstream ")
		if archived.Archived != "2026-12-31" || archived.ArchiveReason != "Fixed upstream" {
			t.Fatalf("%s: state %+v", rel, archived)
		}
		eol := "\n"
		if strings.Contains(body, "\r\n") {
			eol = "\r\n"
		}
		if want := "> Archived: 2026-12-31" + eol + "> Reason: Fixed upstream" + eol + eol + body; archived.Content != want {
			t.Fatalf("%s: content %q", rel, archived.Content)
		}
		if _, err := Archive(root, rel, "again", archived.Version, archiveDay); !errors.Is(err, ErrAlreadyArchived) {
			t.Fatalf("%s: second archive: %v", rel, err)
		}
		restored, err := Restore(root, rel, archived.Version)
		if err != nil || restored.Content != body || restored.Archived != "" {
			t.Fatalf("%s: restore %q %v", rel, restored.Content, err)
		}
		if _, err := Restore(root, rel, restored.Version); !errors.Is(err, ErrNotArchived) {
			t.Fatalf("%s: second restore: %v", rel, err)
		}
	}
	if note, _ := Read(root, "frontmatter.md"); note.Title != "Build notes" {
		t.Fatalf("title %q", note.Title)
	}
	note := archiveNote(t, root, "frontmatter.md", "Fixed upstream")
	if note.Title != "Build notes" {
		t.Fatalf("archived title %q", note.Title)
	}
	// The marker does not join or hide the redirect below it.
	archiveNote(t, root, "quote.md", "Fixed upstream")
	catalog, err := scanCatalog(root, nil)
	if err != nil || catalog.targets["quote.md"] != "plain.md" || !catalog.archived["quote.md"] {
		t.Fatalf("catalog %+v %v", catalog, err)
	}
}

func TestArchiveRefusalsLeaveTheFileAlone(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	if err := Init(root); err != nil {
		t.Fatal(err)
	}
	large := "# Large\n" + strings.Repeat("x", MaxNoteBytes-20)
	for rel, body := range map[string]string{"ci.md": "# CI\nRetry.\n", "large.md": large} {
		if _, err := Write(root, rel, body, ""); err != nil {
			t.Fatal(err)
		}
	}
	ci, _ := Read(root, "ci.md")
	index, _ := Read(root, "INDEX.md")
	learned, _ := Read(root, "LEARNED.md")
	big, _ := Read(root, "large.md")
	cases := []struct {
		rel, reason, version string
		want                 error
	}{
		{"ci.md", "Fixed upstream", "", ErrConflict},
		{"ci.md", "Fixed upstream", "stale", ErrConflict},
		{"ci.md", "", ci.Version, nil},
		{"ci.md", "  ", ci.Version, nil},
		{"ci.md", "two\nlines", ci.Version, nil},
		{"INDEX.md", "Fixed upstream", index.Version, ErrArchiveKept},
		{"index.md", "Fixed upstream", index.Version, ErrArchiveKept},
		{" INDEX.md", "Fixed upstream", index.Version, ErrArchiveKept},
		{" LEARNED.md", "Fixed upstream", learned.Version, ErrArchiveKept},
		{"LEARNED.md", "Fixed upstream", learned.Version, ErrArchiveKept},
		{"../ci.md", "Fixed upstream", ci.Version, nil},
		{"missing.md", "Fixed upstream", ci.Version, os.ErrNotExist},
		// The marker would take the note past the size limit.
		{"large.md", "Fixed upstream", big.Version, nil},
	}
	for _, tc := range cases {
		_, err := Archive(root, tc.rel, tc.reason, tc.version, archiveDay)
		if err == nil || tc.want != nil && !errors.Is(err, tc.want) {
			t.Errorf("archive %q %q: %v", tc.rel, tc.reason, err)
		}
	}
	for _, rel := range []string{"../ci.md", "INDEX.md", "missing.md"} {
		if _, err := Restore(root, rel, ci.Version); err == nil {
			t.Errorf("restore %s accepted", rel)
		}
	}
	for rel, want := range map[string]string{"ci.md": ci.Version, "INDEX.md": index.Version, "LEARNED.md": learned.Version, "large.md": big.Version} {
		if note, err := Read(root, rel); err != nil || note.Version != want {
			t.Errorf("%s changed: %v", rel, err)
		}
	}
	archived := archiveNote(t, root, "ci.md", "Fixed upstream")
	if err := os.WriteFile(filepath.Join(root, "ci.md"), []byte(archived.Content+"edited outside\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Restore(root, "ci.md", archived.Version); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale restore: %v", err)
	}
}

func TestArchiveMarkerIsOnlyTheGeneratedPrefix(t *testing.T) {
	marker := "> Archived: 2026-12-31\n> Reason: Fixed upstream\n"
	for content, archived := range map[string]bool{
		marker + "\n# CI\n":                       true,
		marker:                                    true,
		strings.TrimSuffix(marker, "\n"):          true,
		strings.ReplaceAll(marker, "\n", "\r\n"):  true,
		"```md\n" + marker + "```\n":              false,
		"# CI\n\n" + marker:                       false,
		"\n" + marker:                             false,
		marker + "> more of the quote\n":          false,
		"> Archived: soon\n> Reason: maybe\n":     false,
		"> Archived: 2026-12-31\n\n> Reason: x\n": false,
	} {
		if _, _, length := archiveMarker(content); (length > 0) != archived {
			t.Errorf("%q archived = %v", content, length > 0)
		}
	}
}

func TestArchivedNotesLeaveRecallBriefAndIndexAdvice(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	redirect := func(to string) string { return "> Superseded by [new](" + to + ")\n" }
	root := recallCorpus(t, map[string]string{
		"INDEX.md":    "# Index\n\n- [CI](ci.md)\n- [Live](live.md)\n",
		"ci.md":       "# CI workaround\nRetry the upload job.\n",
		"live.md":     "# Upload\nThe upload job is stable.\n",
		"loose.md":    "# Loose\nAn upload reminder nobody linked.\n",
		"old.md":      "# Legacy upload\n" + redirect("gone.md"),
		"gone.md":     "# Gone\nReplaced upload advice.\n",
		"first.md":    "# First upload\n" + redirect("middle.md"),
		"middle.md":   "# Middle upload\n" + redirect("last.md"),
		"last.md":     "# Last\nCurrent upload advice.\n",
		"example.md":  "# Example\n\n```md\n> Archived: 2026-12-31\n> Reason: Fixed upstream\n```\n\nupload example\n",
		"unlisted.md": "# Unlisted\nNothing.\n",
	})
	for _, rel := range []string{"ci.md", "gone.md", "middle.md", "loose.md"} {
		archiveNote(t, root, rel, "Fixed upstream")
	}
	paths := func(history History) []string {
		t.Helper()
		hits, err := Recall(root, "upload", 50, history)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, hit := range hits {
			out = append(out, hit.Path)
			if archived := slices.Contains([]string{"ci.md", "gone.md", "middle.md", "loose.md"}, hit.Path); hit.Archived != archived {
				t.Errorf("%s archived = %v", hit.Path, hit.Archived)
			}
			if hit.Archived && strings.Contains(hit.Excerpt, "Archived:") {
				t.Errorf("marker in hit %+v", hit)
			}
		}
		slices.Sort(out)
		return out
	}
	for name, tc := range map[string]struct {
		history History
		want    []string
	}{
		// old.md leads only to an archived note; first.md skips its archived middle.
		"current":    {History{}, []string{"example.md", "last.md", "live.md"}},
		"superseded": {History{Superseded: true}, []string{"example.md", "first.md", "last.md", "live.md", "old.md"}},
		"archived":   {History{Archived: true}, []string{"ci.md", "example.md", "gone.md", "last.md", "live.md", "loose.md"}},
		"both":       {History{Superseded: true, Archived: true}, []string{"ci.md", "example.md", "first.md", "gone.md", "last.md", "live.md", "loose.md", "middle.md", "old.md"}},
	} {
		if got := paths(tc.history); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v", name, got)
		}
	}
	hits, err := Recall(root, "workaround", 5, History{Archived: true})
	if err != nil || len(hits) != 1 || hits[0].Start != 4 || hits[0].End != 5 || hits[0].Excerpt != "Retry the upload job." {
		t.Fatalf("archived hit keeps file lines: %+v %v", hits, err)
	}
	brief, err := Brief(root, "", "upload", 4000, false)
	if err != nil || strings.Contains(brief.Text, "ci.md") || strings.Contains(brief.Text, "Retry the upload job") || !strings.Contains(brief.Text, "live.md") {
		t.Fatalf("brief: %q %v", brief.Text, err)
	}
	findings, err := Doctor(root, "")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, f := range findings {
		got[f.Code] = append(got[f.Code], f.Path+">"+f.Target)
	}
	if !slices.Equal(got["archived_link"], []string{"INDEX.md>ci.md"}) {
		t.Errorf("archived link: %v", got)
	}
	for _, entry := range got["unindexed"] {
		if rel, _, _ := strings.Cut(entry, ">"); slices.Contains([]string{"loose.md", "gone.md", "middle.md"}, rel) {
			t.Errorf("archived note suggested for the index: %s", rel)
		}
	}
	if index, _ := Read(root, "INDEX.md"); index.Content != "# Index\n\n- [CI](ci.md)\n- [Live](live.md)\n" {
		t.Errorf("index prose changed: %q", index.Content)
	}
	notes, err := List(root, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, note := range notes {
		if note.Path == "ci.md" && (note.Archived != "2026-12-31" || note.ArchiveReason != "Fixed upstream" || note.Title != "CI workaround") {
			t.Errorf("list: %+v", note)
		}
		if note.Path == "example.md" && note.Archived != "" {
			t.Errorf("fenced example archived a note")
		}
	}
}
