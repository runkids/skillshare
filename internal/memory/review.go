package memory

import (
	"errors"
	"time"
)

// ReviewDue describes the reminder and the exact revision its date belongs to.
type ReviewDue struct {
	Due string `json:"due"`
	// Days is the note's review interval; zero when it has none.
	Days    int    `json:"days,omitempty"`
	Version string `json:"version"`
}

// dueReview reports a note whose stale_after has passed. A note without a date
// is never called stale, and one that is replaced or archived needs no review.
func dueReview(n Note, now time.Time) *Finding {
	m := n.Metadata
	if m == nil || m.staleAt.IsZero() || n.Archived != "" || now.Before(m.staleAt) {
		return nil
	}
	return &Finding{Code: "review_due", Path: n.Path, Paths: []string{n.Path}, Start: m.staleLine,
		Review: &ReviewDue{Due: m.StaleAfter, Days: m.ReviewDays, Version: n.Version},
		Detail: "Review due since " + m.StaleAfter + ". Check the advice, then move stale_after to the next date, or archive the note."}
}

// ReviewPlan is a change to the review keys of a note's text.
type ReviewPlan struct {
	// Confirm moves stale_after by the note's own interval, or to Until.
	Confirm bool `json:"confirm,omitempty"`
	// Days sets the interval and the first date counted from today.
	Days int `json:"days,omitempty"`
	// Until sets a date and leaves the interval alone.
	Until string `json:"until,omitempty"`
}

// ErrReviewDate asks for a date: without an interval the next one is the user's to choose.
var ErrReviewDate = errors.New("choose the next review date; this note has no review interval")

// ErrReviewLater refuses a review date that has come already.
var ErrReviewLater = errors.New("the next review date must be a later day, as YYYY-MM-DD")

var errReviewDays = errors.New("the review interval must be between 1 and 36500 days")

// PlanReview returns content with its review keys changed. It writes nothing
// and never records a verification: nobody has said who checked the note.
func PlanReview(content string, plan ReviewPlan, now time.Time) (string, error) {
	var edits []metaEdit
	// Dates start at midnight UTC. Counting from the later of the two days keeps
	// the next review from being due before the user's own day is over.
	from := now
	if utc := now.UTC(); utc.Format(time.DateOnly) > now.Format(time.DateOnly) {
		from = utc
	}
	date := plan.Until
	switch {
	case date != "":
		if _, err := time.Parse(time.DateOnly, date); err != nil || date <= from.Format(time.DateOnly) {
			return "", ErrReviewLater
		}
	case plan.Days != 0:
		if plan.Days < 1 || plan.Days > MaxReviewDays {
			return "", errReviewDays
		}
		date = from.AddDate(0, 0, plan.Days).Format(time.DateOnly)
		edits = append(edits, metaEdit{key: keyReviewInterval, value: formatInterval(plan.Days)})
	case plan.Confirm:
		meta, _, _ := parseMeta(content)
		if meta == nil || meta.ReviewDays == 0 {
			return "", ErrReviewDate
		}
		date = from.AddDate(0, 0, meta.ReviewDays).Format(time.DateOnly)
	default:
		return "", errors.New("no review change given")
	}
	return editMeta(content, append([]metaEdit{{key: keyStaleAfter, value: quoted(date)}}, edits...)...)
}
