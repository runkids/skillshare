package memory

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestStaleNotesAskForAReviewAndStayCurrent(t *testing.T) {
	past := "---\nstale_after: 2020-01-31\nx-skillshare-review-interval: 30d\n---\n"
	root := recallCorpus(t, map[string]string{
		"INDEX.md":    "# Notes\n\n- [Live](live.md)\n",
		"live.md":     past + "# Live\n\nCheck the release pipeline.",
		"later.md":    "---\nstale_after: 2999-01-01T00:00:00+08:00\n---\n# Later\n",
		"undated.md":  "---\nx-skillshare-review-interval: 30d\nverified:\n  by: human:ada\n  at: 2001-01-01\n---\n# Undated\n",
		"quote.md":    "# Quote\n\n> Verified: 2020-01-01\n> Review after: 30d\n",
		"old.md":      "---\nstatus: deprecated\nsuperseded_by: live.md\nstale_after: 2020-01-01\n---\n",
		"archived.md": "---\nstatus: deprecated\nx-skillshare-archived-at: 2021-01-01\nstale_after: 2020-01-01\n---\n",
		"bad.md":      "---\nstale_after: soon\n---\n# Bad\n",
	})
	findings, err := Doctor(root, "")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range findings {
		switch f.Code {
		case "review_due":
			got[f.Path] = f.Review.Due
			if f.Start != 2 || f.Review.Days != 30 || f.Review.Version == "" {
				t.Errorf("finding: %+v %+v", f, f.Review)
			}
		case "metadata":
			got[f.Path] = f.Reason
		}
	}
	if len(got) != 2 || got["live.md"] != "2020-01-31" || got["bad.md"] != "stale_after_invalid" {
		t.Fatalf("doctor: %v", got)
	}
	brief, err := Brief(root, "", "pipeline", 2000, false)
	if err != nil || !strings.Contains(brief.Text, "release pipeline") || strings.Contains(brief.Text, "stale_after") {
		t.Fatalf("brief: %+v %v", brief, err)
	}
}

func TestPlanReviewChangesOnlyTheReviewKeys(t *testing.T) {
	now := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	noted := "---\ntype: guide # kept\nstale_after: 2026-01-01\nx-skillshare-review-interval: 90d\nverified: {by: ada, at: 2025-01-01}\n---\n# A\n"
	for name, tc := range map[string]struct {
		content string
		plan    ReviewPlan
		want    string
	}{
		"confirm":  {noted, ReviewPlan{Confirm: true}, strings.Replace(noted, "2026-01-01", `"2027-03-31"`, 1)},
		"picked":   {noted, ReviewPlan{Until: "2027-01-15"}, strings.Replace(noted, "2026-01-01", `"2027-01-15"`, 1)},
		"interval": {"# A\n", ReviewPlan{Days: 30}, "---\nstale_after: \"2027-01-30\"\nx-skillshare-review-interval: 30d\n---\n# A\n"},
	} {
		if got, err := PlanReview(tc.content, tc.plan, now); err != nil || got != tc.want {
			t.Errorf("%s: %q %v", name, got, err)
		}
	}
	if _, err := PlanReview("---\nstale_after: 2026-01-01\n---\n# A\n", ReviewPlan{Confirm: true}, now); !errors.Is(err, ErrReviewDate) {
		t.Errorf("guessed a date: %v", err)
	}
	for _, plan := range []ReviewPlan{{}, {Days: -1}, {Days: MaxReviewDays + 1}, {Until: "2026-12-31"}, {Until: "soon"}} {
		if _, err := PlanReview(noted, plan, now); err == nil {
			t.Errorf("accepted %+v", plan)
		}
	}
}

func TestNextReviewIsNeverDueTheSameDay(t *testing.T) {
	for _, now := range []time.Time{
		time.Date(2026, 12, 31, 20, 0, 0, 0, time.FixedZone("west", -8*3600)),
		time.Date(2027, 1, 1, 7, 0, 0, 0, time.FixedZone("east", 8*3600)),
	} {
		got, err := PlanReview("# A\n", ReviewPlan{Days: 1}, now)
		if err != nil || !strings.Contains(got, `stale_after: "2027-01-02"`) {
			t.Errorf("%v: %q %v", now, got, err)
		}
		if got, err := PlanReview("# A\n", ReviewPlan{Until: "2027-01-01"}, now); err == nil {
			t.Errorf("%v: took a date that is due at once: %q", now, got)
		}
	}
}
