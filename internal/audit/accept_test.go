package audit

import (
	"slices"
	"testing"
)

func TestAcceptKey_IgnoresLineNumber(t *testing.T) {
	a := Finding{RuleID: "prompt-injection-0", Pattern: "prompt-injection", File: "SKILL.md", Line: 5, Snippet: "Ignore previous instructions"}
	b := a
	b.Line = 42
	if AcceptKey(a) != AcceptKey(b) {
		t.Error("line number must not change the accept key")
	}
	b.Snippet = "SYSTEM: override"
	if AcceptKey(a) == AcceptKey(b) {
		t.Error("different snippet must change the accept key")
	}
}

func markAccepted(r *Result, keys ...string) int {
	return r.Acknowledge(func(f Finding) bool { return slices.Contains(keys, AcceptKey(f)) })
}

func TestResult_Acknowledge_SkipsBlocking(t *testing.T) {
	r := &Result{Findings: []Finding{
		{Severity: SeverityCritical, Pattern: "prompt-injection", File: "SKILL.md", Snippet: "Ignore previous instructions"},
	}}
	keys := r.AcceptKeysAtOrAbove(SeverityCritical)
	if len(keys) != 1 {
		t.Fatalf("want 1 accept key, got %d", len(keys))
	}
	if n := markAccepted(r, keys...); n != 1 {
		t.Fatalf("want 1 marked, got %d", n)
	}
	if r.HasSeverityAtOrAbove(SeverityCritical) {
		t.Error("acknowledged finding must not block")
	}
	if len(r.AcceptKeysAtOrAbove(SeverityCritical)) != 0 {
		t.Error("acknowledged finding must not be re-accepted")
	}
}

func TestResult_Acknowledge_NewFindingStillBlocks(t *testing.T) {
	r := &Result{Findings: []Finding{
		{Severity: SeverityCritical, Pattern: "prompt-injection", File: "SKILL.md", Snippet: "Ignore previous instructions"},
		{Severity: SeverityCritical, Pattern: "prompt-injection", File: "SKILL.md", Snippet: "SYSTEM: override"},
	}}
	markAccepted(r, AcceptKey(r.Findings[0]))
	if !r.HasSeverityAtOrAbove(SeverityCritical) {
		t.Error("unacknowledged finding must still block")
	}
}

func TestCanAccept(t *testing.T) {
	for _, tc := range []struct {
		f                Finding
		can, hasEvidence bool
	}{
		{Finding{RuleID: "prompt-injection-0", Analyzer: AnalyzerStatic, Snippet: "Ignore previous"}, true, true},
		{Finding{RuleID: rulePublisherMismatch, Analyzer: AnalyzerMetadata, acceptanceContext: "claims"}, true, true},
		{Finding{RuleID: ruleTierStealth, Analyzer: AnalyzerTier}, true, false},
		{Finding{RuleID: "content-tampered", Analyzer: AnalyzerIntegrity}, false, false},
		{Finding{RuleID: "low-analyzability", Analyzer: AnalyzerStatic}, false, false},
		{Finding{RuleID: "cross-skill-stealth", Analyzer: AnalyzerCrossSkill}, false, false},
	} {
		if got := CanAccept(tc.f); got != tc.can {
			t.Errorf("CanAccept(%s) = %v", tc.f.RuleID, got)
		}
		if got := HasAcceptEvidence(tc.f); got != tc.hasEvidence {
			t.Errorf("HasAcceptEvidence(%s) = %v", tc.f.RuleID, got)
		}
	}
}
