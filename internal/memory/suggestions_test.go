package memory

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPreviewChangedLines(t *testing.T) {
	root := recallCorpus(t, map[string]string{"a.md": "Retry after 3 minutes.\n\nBuild the release.\n", "b.md": "Build the release.\n"})
	n, err := Read(root, "a.md")
	if err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, root)
	for _, tc := range []struct{ body, want string }{
		{n.Content, "unchanged"},
		{"Retry after 6 minutes.\n\nBuild the release.\n", "update"},
	} {
		got, err := PreviewWrite(root, n.Path, tc.body, n.Version)
		if err != nil || got.Action != tc.want || len(got.Items) != 0 {
			t.Errorf("%+v %v", got, err)
		}
	}
	got, err := PreviewWrite(root, n.Path, n.Content+"\nRetry after 3 minutes.\n", n.Version)
	if err != nil || len(got.Items) != 1 || got.Items[0].Location.Start != 1 || got.Items[0].Peer.Start != 5 {
		t.Fatal(got, err)
	}
	if _, err := PreviewWrite(root, n.Path, "update", "wrong"); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	if _, err := PreviewWrite(root, "draft.md", fakeToken, ""); err == nil {
		t.Fatal("accepted credential")
	}
	if !reflect.DeepEqual(before, snapshot(t, root)) {
		t.Fatal("preview changed files")
	}
}

func TestReviewEvidence(t *testing.T) {
	root := recallCorpus(t, map[string]string{
		"index.md":   declared + "# Notes\n\n- [A](a.md)\n- Confirm releases.\n",
		"a.md":       "---\nstale_after: 2020-01-01\nx-skillshare-watch: missing.md\n---\n# Publish\n\nConfirm releases.\n",
		"old.md":     "---\nstatus: deprecated\nsuperseded_by: ./a.md\n---\nConfirm releases.\n",
		"archive.md": archivedText("2020-01-01", "past", "Confirm releases.\n"),
		"draft.md":   "---\nstatus: draft\n---\nConfirm releases.\n",
		"example.md": "> Confirm releases.\n\n~~~md\nConfirm releases.\n~~~\n\n[A](a.md)\n",
	})
	// An external edit can introduce a credential. Skip the entire note even
	// when it would otherwise trigger both a duplicate and a review reminder.
	secret := "---\nstale_after: 2020-01-01\n---\nConfirm releases.\n\n" + fakeToken
	if err := os.WriteFile(filepath.Join(root, "secret.md"), []byte(secret), 0600); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, root)
	got, err := SuggestReview(root, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, item := range got.Items {
		counts[item.Reason]++
		if item.Reason == "same_text" && (item.Location.Start != 7 || item.Peer == nil || item.Peer.Start != 7) {
			t.Error(item)
		}
	}
	if !reflect.DeepEqual(counts, map[string]int{"review_due": 1, "source_missing": 1, "check_replacement": 1, "same_text": 1}) {
		t.Error(got)
	}
	if !reflect.DeepEqual(before, snapshot(t, root)) {
		t.Fatal("review changed files")
	}
}

func TestSuggestionsLeaveConflictingIndexesAlone(t *testing.T) {
	root := recallCorpus(t, map[string]string{"ci/tool.md": "Tools."})
	body := "---\nstale_after: 2020-01-01\n---\nPublish after approval."
	spellings(t, root, "ci", body, body)
	if s, err := SuggestReview(root, ""); err != nil || len(s.Items) != 0 {
		t.Errorf("review: %+v %v", s, err)
	}
	if s, err := PreviewWrite(root, "release.md", body, ""); err != nil || len(s.Items) != 0 {
		t.Errorf("preview: %+v %v", s, err)
	}
}

func TestSuggestionsWithUnreadableIndex(t *testing.T) {
	root := recallCorpus(t, map[string]string{"a.md": "Tools.", "b.md": "Tools."})
	if err := os.WriteFile(filepath.Join(root, indexName), []byte{0xff}, 0600); err != nil {
		t.Fatal(err)
	}
	if s, err := SuggestReview(root, ""); err != nil || s.Unreadable != 1 || len(s.Items) != 1 {
		t.Errorf("review: %+v %v", s, err)
	}
	if s, err := PreviewWrite(root, "c.md", "Tools.", ""); err != nil || s.Unreadable != 1 || len(s.Items) != 2 {
		t.Errorf("preview: %+v %v", s, err)
	}
}

func TestPreviewDuplicateBeforeOriginal(t *testing.T) {
	root := recallCorpus(t, map[string]string{"a.md": "First policy.\n\nRetry after 3 minutes.\n"})
	n, err := Read(root, "a.md")
	if err != nil {
		t.Fatal(err)
	}
	s, err := PreviewWrite(root, n.Path, "Retry after 3 minutes.\n\nRetry after 3 minutes.\n", n.Version)
	if err != nil || len(s.Items) != 1 || s.Items[0].Location.Start != 3 || s.Items[0].Peer.Start != 1 {
		t.Errorf("preview: %+v %v", s, err)
	}
}
