package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// AcceptKey returns a stable key for acknowledging a finding across updates.
// It omits the reported line number; detector-specific acceptance context can
// still bind the key to surrounding or file-wide evidence. A different rule,
// file, matched text, or acceptance context yields a new key and blocks again.
func AcceptKey(f Finding) string {
	parts := []string{
		f.RuleID, f.Pattern, f.Analyzer, f.File, normalizeSnippet(f.Snippet),
	}
	if f.acceptanceContext != "" {
		parts = append(parts, f.acceptanceContext)
	}
	raw := strings.Join(parts, "|")
	h := sha256.Sum256([]byte(strings.ToLower(raw)))
	return hex.EncodeToString(h[:])
}

// CanAccept reports whether f can be accepted on its own. A changed file is
// known by its name alone, so accepting it would hide every later change, and a
// cross-skill finding belongs to no single skill.
func CanAccept(f Finding) bool {
	return f.Analyzer != AnalyzerIntegrity && f.Analyzer != AnalyzerCrossSkill && f.RuleID != "low-analyzability"
}

// HasAcceptEvidence reports whether f's AcceptKey covers matched text or other
// evidence. Without it, an acceptance still applies after the files change.
func HasAcceptEvidence(f Finding) bool {
	return normalizeSnippet(f.Snippet) != "" || f.acceptanceContext != ""
}

// Acknowledge flags the findings accepted reports true for. They stay in the
// result for display but no longer count toward blocking. Returns the number of
// findings flagged.
func (r *Result) Acknowledge(accepted func(Finding) bool) int {
	n := 0
	for i := range r.Findings {
		if !r.Findings[i].Acknowledged && accepted(r.Findings[i]) {
			r.Findings[i].Acknowledged = true
			n++
		}
	}
	return n
}

// AcceptKeysAtOrAbove returns keys for unacknowledged findings at or above
// threshold — the set a --force override accepts.
func (r *Result) AcceptKeysAtOrAbove(threshold string) []string {
	normalized, err := NormalizeThreshold(threshold)
	if err != nil {
		normalized = DefaultThreshold()
	}
	cutoff := SeverityRank(normalized)
	var keys []string
	for _, f := range r.Findings {
		if !f.Acknowledged && SeverityRank(f.Severity) <= cutoff {
			keys = append(keys, AcceptKey(f))
		}
	}
	return keys
}
