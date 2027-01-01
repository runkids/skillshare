package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"skillshare/internal/ui"
)

var whitespaceRun = regexp.MustCompile(`\s+`)

func normalizeSnippet(s string) string {
	s = ui.StripANSI(s)
	s = strings.TrimSpace(s)
	s = whitespaceRun.ReplaceAllString(s, " ")
	return s
}

// HidesText reports whether r, which follows prev, is a variation selector that
// a reader should see named: any of them except the first of the two that emoji
// use (U+FE0E, U+FE0F).
func HidesText(prev, r rune) bool {
	if r == 0xFE0E || r == 0xFE0F {
		return isVariationSelector(prev)
	}
	return isVariationSelector(r)
}

func isVariationSelector(r rune) bool {
	return r >= 0xFE00 && r <= 0xFE0F || r >= 0xE0100 && r <= 0xE01EF
}

// QuoteSnippet quotes a snippet for the terminal. strconv.Quote escapes the
// characters that render nothing except variation selectors, which it treats as
// printable.
func QuoteSnippet(s string) string {
	var b strings.Builder
	var prev rune
	for _, r := range strconv.Quote(s) {
		switch {
		case !HidesText(prev, r):
			b.WriteRune(r)
		case r > 0xFFFF:
			fmt.Fprintf(&b, `\U%08x`, r)
		default:
			fmt.Fprintf(&b, `\u%04x`, r)
		}
		prev = r
	}
	return b.String()
}

// ComputeFingerprint returns a stable sha256 hex hash for a finding.
// Formula: sha256(lower(ruleId|pattern|analyzer|file|line|normalizedSnippet[|acceptanceContext]))
func ComputeFingerprint(f Finding) string {
	parts := []string{f.RuleID, f.Pattern, f.Analyzer, f.File, strconv.Itoa(f.Line), normalizeSnippet(f.Snippet)}
	if f.acceptanceContext != "" {
		parts = append(parts, f.acceptanceContext)
	}
	raw := strings.Join(parts, "|")
	h := sha256.Sum256([]byte(strings.ToLower(raw)))
	return hex.EncodeToString(h[:])
}

func dedupeKey(f Finding) string {
	if f.Fingerprint != "" {
		return f.Fingerprint
	}
	return f.Pattern + "|" + f.File + "|" + strconv.Itoa(f.Line) + "|" + normalizeSnippet(f.Snippet) + "|" + f.acceptanceContext
}

// StampFingerprints fills the Fingerprint field for every finding that lacks one.
func StampFingerprints(findings []Finding) {
	for i := range findings {
		if findings[i].Fingerprint == "" {
			findings[i].Fingerprint = ComputeFingerprint(findings[i])
		}
	}
}

// DeduplicateGlobal removes duplicate findings based on a composite key
// (pattern|file|line|normalizedSnippet). When duplicates exist, the finding
// with the highest severity is kept; ties keep the first encountered.
func DeduplicateGlobal(findings []Finding) []Finding {
	if len(findings) == 0 {
		return nil
	}

	type entry struct {
		index int
		f     Finding
	}
	seen := make(map[string]*entry)
	var order []string

	for _, f := range findings {
		key := dedupeKey(f)
		if existing, ok := seen[key]; ok {
			if SeverityRank(f.Severity) < SeverityRank(existing.f.Severity) {
				existing.f = f
			}
		} else {
			seen[key] = &entry{index: len(order), f: f}
			order = append(order, key)
		}
	}

	result := make([]Finding, len(order))
	for i, key := range order {
		result[i] = seen[key].f
	}
	return result
}
