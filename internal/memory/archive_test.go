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
		"plain.md":         "# CI\nRetry the upload job.\n",
		"frontmatter.md":   "---\ntype: project\n---\n# Build notes\nUse the devcontainer.\n",
		"status.md":        "---\n# keep this comment\nstatus:   'draft'  # not ready\nowner: {name: Ada, tags: [a, b]}\n\nlong: |\n  ---\n  text\n---\n\n# Draft\n",
		"empty-status.md":  "---\nstatus:\ntype: guide\n---\n# Empty status\n",
		"replaced.md":      "---\nstatus: deprecated\nsuperseded_by: ./plain.md\n---\n# Old\n",
		"crlf.md":          "# CI\r\nRetry.\r\n",
		"crlf-meta.md":     "---\r\ntype: guide\r\nstatus: stable\r\n---\r\n# CI\r\n",
		"bom.md":           "\ufeff---\ntype: guide\n---\n# BOM\n",
		"bom-plain.md":     "\ufeff# BOM\n",
		"no-newline.md":    "# CI\nRetry",
		"rule.md":          "---\nJust text between two rules.\n---\n",
		"empty-block.md":   "---\n---\n# Empty block\n",
		"open-rule.md":     "---\n# Never closed\n",
		"blank.md":         "\n\n# Leading blank lines\n",
		"empty.md":         "",
		"nested/deep.md":   "# 發版\n先確認 CI。\n",
		"old-marker.md":    "> Archived: 2026-01-01\n> Reason: ordinary text\n\n# Quote\n",
		"nested-key.md":    "---\nmeta:\n  status: draft\n  x-skillshare-archived-at: no\n---\n# Nested\n",
		"quoted-status.md": "---\ntype: guide\nstatus: \"stable\"\n---\n# Quoted\n",
	}
	root := recallCorpus(t, bodies)
	for rel, body := range bodies {
		before, err := Read(root, rel)
		if err != nil || before.Archived != "" {
			t.Fatalf("%s starts archived: %v", rel, err)
		}
		archived := archiveNote(t, root, rel, "  Fixed: \"upstream\" # 1 ")
		if archived.Archived != "2026-12-31" || archived.ArchiveReason != "Fixed: \"upstream\" # 1" || archived.Title != before.Title {
			t.Fatalf("%s: state %+v", rel, archived)
		}
		if archived.body() != before.body() || archived.Metadata.Status != StatusDeprecated {
			t.Fatalf("%s: content %q", rel, archived.Content)
		}
		if strings.Contains(body, "\r\n") && strings.Count(archived.Content, "\n") != strings.Count(archived.Content, "\r\n") {
			t.Fatalf("%s: mixed line endings %q", rel, archived.Content)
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
	// An archived note keeps its replacement.
	archiveNote(t, root, "replaced.md", "Fixed upstream")
	catalog, err := scanCatalog(root, library{}, nil, nil)
	if err != nil || catalog.targets["replaced.md"] != "plain.md" || !catalog.archived["replaced.md"] {
		t.Fatalf("catalog %+v %v", catalog, err)
	}
}

// A block the editor cannot change line by line is left for the user.
func TestArchiveRefusesFrontmatterItCannotEdit(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := recallCorpus(t, map[string]string{
		"flow.md":   "---\n{type: guide, status: draft}\n---\n# Flow\n",
		"broken.md": "---\ntype: [\n---\n# Broken\n",
		"twice.md":  "---\nstatus: draft\nstatus: stable\n---\n# Twice\n",
		"list.md":   "---\nstatus: [draft]\n---\n# List\n",
		"anchor.md": "---\nstatus: &s draft\nother: *s\n---\n# Anchor\n",
	})
	for _, note := range mustList(t, root) {
		before, _ := Read(root, note.Path)
		if _, err := Archive(root, note.Path, "Fixed upstream", note.Version, archiveDay); !errors.Is(err, ErrFrontmatter) {
			t.Errorf("%s: %v", note.Path, err)
		}
		if after, _ := Read(root, note.Path); after.Content != before.Content {
			t.Errorf("%s changed", note.Path)
		}
	}
}

func TestDeprecatedAloneIsNotAnArchive(t *testing.T) {
	root := recallCorpus(t, map[string]string{"old.md": "---\nstatus: deprecated\n---\n# Old\n"})
	note, _ := Read(root, "old.md")
	if _, err := Restore(root, "old.md", note.Version); !errors.Is(err, ErrNotArchived) {
		t.Fatal(err)
	}
}

func TestArchiveRefusalsLeaveTheFileAlone(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	if err := Init(root, false); err != nil {
		t.Fatal(err)
	}
	large := "# Large\n" + strings.Repeat("x", MaxNoteBytes-20)
	for rel, body := range map[string]string{"ci.md": "# CI\nRetry.\n", "large.md": large} {
		if _, err := Write(root, rel, body, ""); err != nil {
			t.Fatal(err)
		}
	}
	ci, _ := Read(root, "ci.md")
	index, _ := Read(root, indexName)
	learned, _ := Read(root, learnedName)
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
		{indexName, "Fixed upstream", index.Version, ErrArchiveKept},
		{"wiki/index.md", "Fixed upstream", "", ErrArchiveKept},
		{"log.md", "Fixed upstream", "", ErrArchiveKept},
		{"INDEX.md", "Fixed upstream", index.Version, ErrArchiveKept},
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
	for rel, want := range map[string]string{"ci.md": ci.Version, indexName: index.Version, learnedName: learned.Version, "large.md": big.Version} {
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

func TestArchivedNotesLeaveRecallBriefAndIndexAdvice(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	redirect := func(to string) string { return "---\nstatus: deprecated\nsuperseded_by: " + to + "\n---\n" }
	root := recallCorpus(t, map[string]string{
		"INDEX.md":    "# Index\n\n- [CI](ci.md)\n- [Live](live.md)\n",
		"ci.md":       "# CI workaround\nRetry the upload job.\n",
		"live.md":     "# Upload\nThe upload job is stable.\n",
		"loose.md":    "# Loose\nAn upload reminder nobody linked.\n",
		"old.md":      redirect("gone.md") + "# Legacy upload\n",
		"gone.md":     "# Gone\nReplaced upload advice.\n",
		"first.md":    redirect("middle.md") + "# First upload\n",
		"middle.md":   redirect("last.md") + "# Middle upload\n",
		"last.md":     "# Last\nCurrent upload advice.\n",
		"example.md":  "> Archived: 2026-12-31\n> Reason: Fixed upstream\n\n# Example\n\n```md\n---\nstatus: deprecated\nx-skillshare-archived-at: 2026-12-31\n---\n```\n\nupload example\n",
		"unlisted.md": "# Unlisted\nNothing.\n",
	})
	for _, rel := range []string{"ci.md", "gone.md", "middle.md", "loose.md"} {
		archiveNote(t, root, rel, "Fixed upstream")
	}
	paths := func(history History) []string {
		t.Helper()
		hits, err := recallHits(root, "upload", 50, history)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, hit := range hits {
			out = append(out, hit.Path)
			if archived := slices.Contains([]string{"ci.md", "gone.md", "middle.md", "loose.md"}, hit.Path); hit.Archived != archived {
				t.Errorf("%s archived = %v", hit.Path, hit.Archived)
			}
			if hit.Archived && strings.Contains(hit.Excerpt, "archived-at") {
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
	hits, err := recallHits(root, "workaround", 5, History{Archived: true})
	if err != nil || len(hits) != 1 || hits[0].Start != 6 || hits[0].End != 7 || hits[0].Excerpt != "Retry the upload job." {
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
