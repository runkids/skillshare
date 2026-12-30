package main

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"skillshare/internal/oplog"
)

var testANSIRegex = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return testANSIRegex.ReplaceAllString(s, "")
}

func TestPrintLogEntries_TTYBasic(t *testing.T) {
	entries := []oplog.Entry{
		{
			Timestamp: "2026-02-10T03:28:00Z",
			Command:   "sync",
			Args: map[string]any{
				"targets": 1,
				"scope":   "project",
			},
			Status:   "ok",
			Duration: 32,
		},
	}

	var buf bytes.Buffer
	printLogEntriesTo(&buf, entries, true, 120)

	out := stripANSI(buf.String())
	if !strings.Contains(out, "✓ sync      2026-02-10 03:28 · 32ms") {
		t.Fatalf("expected row with mark, command, timestamp and duration, got:\n%s", out)
	}
	if !strings.Contains(out, "targets: 1") {
		t.Fatalf("expected targets detail line, got:\n%s", out)
	}
	if !strings.Contains(out, "scope: project") {
		t.Fatalf("expected scope detail line, got:\n%s", out)
	}
}

func TestPrintLogEntries_TTYLongDetailWrapsWithoutTruncation(t *testing.T) {
	entry := oplog.Entry{
		Timestamp: "2026-02-10T03:04:00Z",
		Command:   "install",
		Args: map[string]any{
			"source": "https://github.com/openai/skills/tree/main/very/long/path/with/many/segments",
		},
		Message:  "tracked repo '_openai-skills' already exists and needs overwrite flag to proceed safely",
		Status:   "error",
		Duration: 2150,
	}

	// TTY detail should not be truncated.
	detail := formatLogDetail(entry, false)
	if strings.Contains(detail, "...") {
		t.Fatalf("expected untruncated detail in TTY mode, got: %s", detail)
	}
	if len(detail) <= logDetailTruncateLen {
		t.Fatalf("expected long detail (> %d), got len=%d", logDetailTruncateLen, len(detail))
	}

	var buf bytes.Buffer
	printLogEntriesTo(&buf, []oplog.Entry{entry}, true, 62)
	out := stripANSI(buf.String())

	if lines := strings.Count(out, "\n"); lines < 3 {
		t.Fatalf("expected wrapped multi-line output, got:\n%s", out)
	}
	if !strings.Contains(out, "overwrite") || !strings.Contains(out, "proceed") || !strings.Contains(out, "safely") {
		t.Fatalf("expected full detail content to be preserved, got:\n%s", out)
	}
}

func TestPrintLogEntries_TTYBlankLineBetweenEntries(t *testing.T) {
	entries := []oplog.Entry{
		{
			Timestamp: "2026-02-10T03:28:00Z",
			Command:   "sync",
			Args:      map[string]any{"targets": 1},
			Status:    "ok",
			Duration:  32,
		},
		{
			Timestamp: "2026-02-10T03:29:00Z",
			Command:   "audit",
			Args:      map[string]any{"scope": "all", "scanned": 5, "passed": 5},
			Status:    "ok",
			Duration:  100,
		},
	}

	var buf bytes.Buffer
	printLogEntriesTo(&buf, entries, true, 120)
	out := stripANSI(buf.String())

	// Find lines for both entries
	lines := strings.Split(out, "\n")
	syncIdx, auditIdx := -1, -1
	for i, line := range lines {
		if strings.HasPrefix(line, "✓ sync") {
			syncIdx = i
		}
		if strings.HasPrefix(line, "✓ audit") {
			auditIdx = i
		}
	}
	if syncIdx < 0 || auditIdx < 0 {
		t.Fatalf("expected both sync and audit entries, got:\n%s", out)
	}

	// There should be a blank line between the last detail of SYNC and the AUDIT header
	hasBlank := false
	for i := syncIdx + 1; i < auditIdx; i++ {
		if strings.TrimSpace(lines[i]) == "" {
			hasBlank = true
			break
		}
	}
	if !hasBlank {
		t.Fatalf("expected blank line between entries, got:\n%s", out)
	}
}

func TestPrintLogEntries_TTYNoDetailOnlyCoreLine(t *testing.T) {
	entry := oplog.Entry{
		Timestamp: "2026-02-10T03:05:00Z",
		Command:   "sync",
		Status:    "ok",
		Duration:  2,
	}

	var buf bytes.Buffer
	printLogEntriesTo(&buf, []oplog.Entry{entry}, true, 100)
	out := stripANSI(buf.String())

	if strings.Contains(out, "detail:") {
		t.Fatalf("did not expect detail line, got:\n%s", out)
	}
}

func TestPrintLogEntries_TTYAuditSkillsWrappedAndIndented(t *testing.T) {
	entry := oplog.Entry{
		Timestamp: "2026-02-10T03:45:00Z",
		Command:   "audit",
		Args: map[string]any{
			"scope":   "all",
			"scanned": 33,
			"passed":  29,
			"failed":  4,
			"failed_skills": []any{
				"cloudflare-deploy",
				"doc",
				"pdf",
				"spreadsheet",
				"ultra-long-skill-name-for-wrap-checking",
			},
		},
		Status:   "blocked",
		Duration: 906,
	}

	var buf bytes.Buffer
	printLogEntriesTo(&buf, []oplog.Entry{entry}, true, 64)
	out := stripANSI(buf.String())

	if !strings.Contains(out, "failed skills:") {
		t.Fatalf("expected failed skills line, got:\n%s", out)
	}
	if !strings.Contains(out, "- cloudflare-deploy") {
		t.Fatalf("expected failed skill list item, got:\n%s", out)
	}
	if !strings.Contains(out, "ultra-long-skill-name-for-wrap-checking") {
		t.Fatalf("expected full failed skill list content, got:\n%s", out)
	}
}

func TestPrintLogEntries_NonTTYRemainsSingleLineAndTruncated(t *testing.T) {
	entry := oplog.Entry{
		Timestamp: "2026-02-10T03:04:00Z",
		Command:   "install",
		Args: map[string]any{
			"source": "https://github.com/openai/skills/tree/main/very/long/path/with/many/segments",
		},
		Message:  "tracked repo '_openai-skills' already exists and needs overwrite flag to proceed safely",
		Status:   "error",
		Duration: 155,
	}

	var buf bytes.Buffer
	printLogEntriesTo(&buf, []oplog.Entry{entry}, false, 120)
	out := buf.String()

	if strings.Contains(out, "TIME | CMD | STATUS | DUR") {
		t.Fatalf("did not expect table header in non-TTY output, got:\n%s", out)
	}
	if !strings.Contains(out, "install") || !strings.Contains(out, "error") {
		t.Fatalf("expected command and status in non-TTY row, got:\n%s", out)
	}
	if !strings.Contains(out, "...") {
		t.Fatalf("expected truncated detail in non-TTY output, got:\n%s", out)
	}
}

func TestFormatInstallLogDetail_IncludesInstalledSkills(t *testing.T) {
	args := map[string]any{
		"source":           "https://github.com/example/skills",
		"mode":             "project",
		"threshold":        "high",
		"skip_audit":       true,
		"skill_count":      2,
		"installed_skills": []string{"skill-a", "skill-b"},
		"failed_skills":    []string{"skill-c"},
		"skipped_skills":   []string{"skill-d"},
	}

	detail := formatInstallLogDetail(args)
	if !strings.Contains(detail, "mode=project") {
		t.Fatalf("expected mode in detail, got: %s", detail)
	}
	if !strings.Contains(detail, "threshold=HIGH") {
		t.Fatalf("expected threshold in detail, got: %s", detail)
	}
	if !strings.Contains(detail, "skills=2") {
		t.Fatalf("expected skill count in detail, got: %s", detail)
	}
	if !strings.Contains(detail, "skip-audit") {
		t.Fatalf("expected skip-audit in detail, got: %s", detail)
	}
	if !strings.Contains(detail, "installed=skill-a, skill-b") {
		t.Fatalf("expected installed skills in detail, got: %s", detail)
	}
	if !strings.Contains(detail, "failed=skill-c") {
		t.Fatalf("expected failed skills in detail, got: %s", detail)
	}
	if !strings.Contains(detail, "skipped=skill-d") {
		t.Fatalf("expected skipped skills in detail, got: %s", detail)
	}
	var skipped []string
	for _, p := range formatInstallLogPairs(args) {
		if p.key == "skipped" {
			skipped = p.listValues
		}
	}
	if strings.Join(skipped, ",") != "skill-d" {
		t.Fatalf("expected skipped pair listing skill-d, got: %v", skipped)
	}
}

func TestFormatAuditLogDetail_IncludesExtendedFields(t *testing.T) {
	args := map[string]any{
		"scope":      "all",
		"mode":       "global",
		"threshold":  "medium",
		"scanned":    10,
		"passed":     5,
		"warning":    3,
		"failed":     2,
		"critical":   2,
		"high":       1,
		"medium":     2,
		"low":        4,
		"info":       6,
		"risk_score": 67,
		"risk_label": "high",
	}

	detail := formatAuditLogDetail(args)
	if !strings.Contains(detail, "threshold=MEDIUM") {
		t.Fatalf("expected threshold in detail, got: %s", detail)
	}
	if !strings.Contains(detail, "sev(c/h/m/l/i)=2/1/2/4/6") {
		t.Fatalf("expected extended severity summary in detail, got: %s", detail)
	}
	if !strings.Contains(detail, "risk=HIGH(67/100)") {
		t.Fatalf("expected risk score/label in detail, got: %s", detail)
	}
}

func TestFormatAuditLogDetail_ShowsAcceptedCount(t *testing.T) {
	args := map[string]any{"scope": "all", "scanned": 2, "passed": 1, "accepted": 3}

	if detail := formatAuditLogDetail(args); !strings.Contains(detail, "accepted=3") {
		t.Fatalf("expected accepted count in detail, got: %s", detail)
	}
}

func TestFormatAuditLogPairs_ShowsAcceptedCount(t *testing.T) {
	args := map[string]any{"scope": "all", "scanned": 2, "passed": 1, "accepted": 3}

	for _, p := range formatAuditLogPairs(args) {
		if p.key == "accepted" && p.value == "3" {
			return
		}
	}
	t.Fatalf("expected accepted pair, got: %+v", formatAuditLogPairs(args))
}

func TestRenderLogDetailPanel_BulletListShort(t *testing.T) {
	// ≤5 items: all shown as bullets, no "... and N more"
	item := logItem{
		entry: oplog.Entry{
			Timestamp: "2026-02-10T10:00:00Z",
			Command:   "install",
			Status:    "ok",
			Args: map[string]any{
				"installed_skills": []any{"skill-a", "skill-b", "skill-c"},
			},
		},
	}
	out := stripANSI(renderLogDetailPanel(item))
	if !strings.Contains(out, "- skill-a") {
		t.Fatalf("expected bullet for skill-a, got:\n%s", out)
	}
	if !strings.Contains(out, "- skill-c") {
		t.Fatalf("expected bullet for skill-c, got:\n%s", out)
	}
	if strings.Contains(out, "... and") {
		t.Fatalf("did not expect condensed summary for short list, got:\n%s", out)
	}
}

func TestRenderLogDetailPanel_BulletListCondensed(t *testing.T) {
	// >100 items: first 100 shown, rest condensed into "... and N more"
	skills := make([]any, 105)
	for i := range skills {
		skills[i] = fmt.Sprintf("skill-%03d", i+1)
	}
	item := logItem{
		entry: oplog.Entry{
			Timestamp: "2026-02-10T10:00:00Z",
			Command:   "install",
			Status:    "ok",
			Args: map[string]any{
				"installed_skills": skills,
			},
		},
	}
	out := stripANSI(renderLogDetailPanel(item))

	// First 100 should be visible
	for i := 1; i <= 100; i++ {
		needle := fmt.Sprintf("- skill-%03d", i)
		if !strings.Contains(out, needle) {
			t.Fatalf("expected bullet for %s, got:\n%s", needle, out)
		}
	}
	// 101st should NOT be visible as a bullet
	if strings.Contains(out, "- skill-101") {
		t.Fatalf("did not expect bullet for skill-101 (should be condensed), got:\n%s", out)
	}
	// Summary line
	if !strings.Contains(out, "... and 5 more") {
		t.Fatalf("expected '... and 5 more' summary, got:\n%s", out)
	}
}

func TestPrintLogAuditSkillLinesNonTTY_IncludesLowAndInfoSkills(t *testing.T) {
	entry := oplog.Entry{
		Command: "audit",
		Args: map[string]any{
			"failed_skills":  []string{"critical-a"},
			"warning_skills": []string{"high-a"},
			"low_skills":     []string{"low-a"},
			"info_skills":    []string{"info-a"},
		},
	}

	var buf bytes.Buffer
	printLogAuditSkillLinesNonTTY(&buf, entry, "  ")
	out := buf.String()

	if !strings.Contains(out, "failed skills: critical-a") {
		t.Fatalf("expected failed skills output, got:\n%s", out)
	}
	if !strings.Contains(out, "warning skills: high-a") {
		t.Fatalf("expected warning skills output, got:\n%s", out)
	}
	if !strings.Contains(out, "low skills: low-a") {
		t.Fatalf("expected low skills output, got:\n%s", out)
	}
	if !strings.Contains(out, "info skills: info-a") {
		t.Fatalf("expected info skills output, got:\n%s", out)
	}
}

func TestPrintLogEntries_ZeroDurationHasNoTrailingSeparator(t *testing.T) {
	entry := oplog.Entry{Timestamp: "2026-02-10T03:05:00Z", Command: "diff", Status: "ok"}

	var buf bytes.Buffer
	printLogEntriesTo(&buf, []oplog.Entry{entry}, false, 120)
	line := strings.Split(stripANSI(buf.String()), "\n")[0]

	if strings.HasSuffix(strings.TrimSpace(line), "·") {
		t.Fatalf("expected no trailing separator, got %q", line)
	}
}

func TestFormatProjectLog_ShowsActionAndRoot(t *testing.T) {
	e := oplog.Entry{Command: "project", Args: map[string]any{"action": "convert", "root": "~/work/app", "targets": []any{"claude", "cursor"}, "scope": "ui"}}

	detail := formatLogDetail(e, false)
	if detail != "convert ~/work/app, targets=claude, cursor, scope=ui" {
		t.Fatalf("unexpected project detail: %q", detail)
	}

	pairs := formatLogDetailPairs(e)
	got := map[string]string{}
	for _, p := range pairs {
		got[p.key] = p.value
		if p.isList {
			got[p.key] = strings.Join(p.listValues, ",")
		}
	}
	want := map[string]string{"action": "convert", "root": "~/work/app", "targets": "claude,cursor", "scope": "ui"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("pair %s = %q, want %q (all: %v)", k, got[k], v, got)
		}
	}
}

func TestFormatProjectLog_ShowsScan(t *testing.T) {
	// Args as read back from operations.log: JSON numbers decode as float64.
	e := oplog.Entry{Command: "project", Args: map[string]any{"action": "add", "root": "~/work/suite", "scan": []any{".", ".worktrees"}, "added": float64(3), "scope": "cli"}}
	if detail := formatLogDetail(e, false); detail != "add ~/work/suite, scan=., .worktrees, added=3, scope=cli" {
		t.Fatalf("unexpected scan detail: %q", detail)
	}
}

func TestFormatSyncLog_ShowsProjectRoot(t *testing.T) {
	e := oplog.Entry{Command: "sync", Args: map[string]any{"action": "sync", "root": "~/work/app", "targets_total": 2, "scope": "cli"}}

	if detail := formatLogDetail(e, false); detail != "root=~/work/app, targets=2, scope=cli" {
		t.Fatalf("unexpected sync detail: %q", detail)
	}
	pairs := formatLogDetailPairs(e)
	if len(pairs) == 0 || pairs[0].key != "root" || pairs[0].value != "~/work/app" {
		t.Fatalf("sync pairs should lead with the project root: %+v", pairs)
	}
}

func TestFormatHooksExternalLog_NamesTheRule(t *testing.T) {
	e := oplog.Entry{Command: "hooks external", Args: map[string]any{"action": "add", "command": "*/moshi-hook *", "scope": "ui"}}
	if detail := formatLogDetail(e, false); detail != "add command '*/moshi-hook *', scope=ui" {
		t.Fatalf("unexpected detail: %q", detail)
	}
	pairs := formatLogDetailPairs(e)
	if len(pairs) < 2 || pairs[0].value != "add" || pairs[1].key != "command" || pairs[1].value != "*/moshi-hook *" {
		t.Fatalf("unexpected pairs: %+v", pairs)
	}
}

func TestFormatAuditRulesLog_ShowsActionTargetSeverityAndScope(t *testing.T) {
	tests := []struct {
		name       string
		args       map[string]any
		wantDetail string
		wantPairs  map[string]string
	}{
		{
			name:       "enable ids",
			args:       map[string]any{"action": "enable", "ids": []any{"rule-a", "rule-b"}, "scope": "global"},
			wantDetail: "enable, ids=rule-a, rule-b, scope=global",
			wantPairs:  map[string]string{"action": "enable", "ids": "rule-a,rule-b", "scope": "global"},
		},
		{
			name:       "severity pattern",
			args:       map[string]any{"action": "severity", "pattern": "prompt-injection", "severity": "medium", "scope": "project"},
			wantDetail: "severity, pattern=prompt-injection, severity=MEDIUM, scope=project",
			wantPairs:  map[string]string{"action": "severity", "pattern": "prompt-injection", "severity": "MEDIUM", "scope": "project"},
		},
		{
			name:       "reset",
			args:       map[string]any{"action": "reset", "scope": "global"},
			wantDetail: "reset, scope=global",
			wantPairs:  map[string]string{"action": "reset", "scope": "global"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := oplog.Entry{Command: "audit-rules", Args: tc.args}
			if got := formatLogDetail(e, false); got != tc.wantDetail {
				t.Fatalf("detail = %q, want %q", got, tc.wantDetail)
			}
			gotPairs := map[string]string{}
			for _, p := range formatLogDetailPairs(e) {
				if p.isList {
					gotPairs[p.key] = strings.Join(p.listValues, ",")
				} else {
					gotPairs[p.key] = p.value
				}
			}
			if len(gotPairs) != len(tc.wantPairs) {
				t.Fatalf("pairs = %v, want %v", gotPairs, tc.wantPairs)
			}
			for k, want := range tc.wantPairs {
				if gotPairs[k] != want {
					t.Errorf("pair %s = %q, want %q", k, gotPairs[k], want)
				}
			}
		})
	}
}

func TestProjectLogShowsSkillsSwitch(t *testing.T) {
	// The dashboard's per-project skills switch (#2199).
	detail := formatProjectLogDetail(map[string]any{
		"action": "turn-off", "roots": []any{"~/work/app", "~/work/web"}, "skills": float64(3), "scope": "ui",
	})
	if want := "turn-off, projects=~/work/app, ~/work/web, skills=3, scope=ui"; detail != want {
		t.Errorf("got %q, want %q", detail, want)
	}
}
