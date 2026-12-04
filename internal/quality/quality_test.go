package quality

import (
	"os"
	"path/filepath"
	"testing"

	ssync "skillshare/internal/sync"
)

func TestGradeBoundaries(t *testing.T) {
	tests := []struct {
		score int
		want  string
	}{
		{100, "A"}, {90, "A"}, {89, "B"}, {80, "B"}, {79, "C"},
		{70, "C"}, {69, "D"}, {60, "D"}, {59, "F"}, {0, "F"},
	}
	for _, tt := range tests {
		if got := Grade(tt.score); got != tt.want {
			t.Errorf("Grade(%d) = %q, want %q", tt.score, got, tt.want)
		}
	}
}

func TestEvaluateUsesLintTokensAndHygiene(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# Demo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	skill := ssync.DiscoveredSkill{
		RelPath:    "demo",
		SourcePath: dir,
		DescTokens: 301,
		BodyTokens: 2001,
		LintIssues: []ssync.LintIssue{{Rule: "missing-description", Severity: ssync.LintError, Message: "missing"}},
	}
	got, err := Evaluate(skill)
	if err != nil {
		t.Fatal(err)
	}
	if got.Score != 65 { // 100 - 15 lint - 5 desc - 10 body - 5 hidden
		t.Fatalf("score = %d, want 65 (%+v)", got.Score, got.Checks)
	}
	if got.Grade != "D" {
		t.Fatalf("grade = %q, want D", got.Grade)
	}
}

func TestEvaluateRejectsUnreadableSkillFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := Evaluate(ssync.DiscoveredSkill{RelPath: "demo", SourcePath: dir}); err == nil {
		t.Fatal("expected missing SKILL.md to be rejected")
	}
	link := filepath.Join(dir, "SKILL.md")
	if err := os.Symlink(filepath.Join(dir, "missing"), link); err != nil {
		t.Fatal(err)
	}
	if _, err := Evaluate(ssync.DiscoveredSkill{RelPath: "demo", SourcePath: dir}); err == nil {
		t.Fatal("expected dangling SKILL.md symlink to be rejected")
	}
}
