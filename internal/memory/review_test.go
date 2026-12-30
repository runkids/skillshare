package memory

import (
	"strings"
	"testing"
)

func TestDueReview(t *testing.T) {
	const pair = "> Verified: 2024-02-28\n> Review after: 1d"
	const today = "2024-02-29"
	for _, eol := range []string{"\n", "\r\n"} {
		n := Note{Path: "a.md", Content: strings.ReplaceAll("# A\n\n"+pair, "\n", eol), Version: "v1"}
		if dueReview(n, "2024-02-28") != nil {
			t.Fatal("early reminder")
		}
		f := dueReview(n, today)
		if f == nil || f.Start != 3 || f.Review.Due != today || f.Review.Version != "v1" {
			t.Fatalf("due: %+v", f)
		}
	}
	for _, body := range []string{"# Old note", "> Verified: 2020-01-01", "~~~md\n" + pair + "\n~~~", pair + "\n\n" + pair, strings.Replace(pair, "1d", "0d", 1), strings.Replace(pair, "02-28", "02-31", 1)} {
		if dueReview(Note{Content: body}, today) != nil {
			t.Errorf("unexpected reminder for %q", body)
		}
	}
}

func TestDoctorReviewKeepsCurrentNotes(t *testing.T) {
	const pair = "> Verified: 2020-01-01\n> Review after: 30d\n\n"
	root := recallCorpus(t, map[string]string{
		"INDEX.md":    "# Notes\n\n- [Live](live.md)\n",
		"live.md":     "# Live\n\n" + pair + "Check the release pipeline.",
		"old.md":      "> Superseded by [new](live.md)\n\n" + pair,
		"archived.md": "> Archived: 2021-01-01\n> Reason: Retired\n\n" + pair,
	})
	findings, err := Doctor(root, "")
	if err != nil || len(findings) != 1 || findings[0].Code != "review_due" || findings[0].Path != "live.md" {
		t.Fatalf("doctor: %+v %v", findings, err)
	}
	hits, err := Recall(root, "pipeline", 5, History{})
	if err != nil || len(hits) != 1 || hits[0].Path != "live.md" {
		t.Fatalf("recall: %+v %v", hits, err)
	}
	brief, err := Brief(root, "", "pipeline", 2000, false)
	if err != nil || !strings.Contains(brief.Text, "release pipeline") || strings.Contains(brief.Text, "Verified:") {
		t.Fatalf("brief: %+v %v", brief, err)
	}
}
