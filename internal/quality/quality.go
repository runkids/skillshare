// Package quality computes a deterministic quality score for one skill.
package quality

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	ssync "skillshare/internal/sync"
)

// Result is the quality report for a single skill.
type Result struct {
	Name       string            `json:"name"`
	Score      int               `json:"score"`
	Grade      string            `json:"grade"`
	Checks     []Check           `json:"checks"`
	LintIssues []ssync.LintIssue `json:"lint_issues"`
}

// Check describes one deterministic deduction from the score.
type Check struct {
	Name      string `json:"name"`
	Deduction int    `json:"deduction"`
	Message   string `json:"message"`
}

// Evaluate scores a discovered skill. Discovery should use
// DiscoverSourceSkillsForAnalyze so lint issues and token counts are already
// populated from the same SKILL.md read.
func Evaluate(skill ssync.DiscoveredSkill) (Result, error) {
	if _, err := os.ReadFile(filepath.Join(skill.SourcePath, "SKILL.md")); err != nil {
		return Result{}, fmt.Errorf("read SKILL.md: %w", err)
	}
	result := Result{
		Name:       skill.RelPath,
		Checks:     []Check{},
		LintIssues: skill.LintIssues,
	}
	for _, issue := range skill.LintIssues {
		deduction := 5
		if issue.Severity == ssync.LintError {
			deduction = 15
		}
		result.Checks = append(result.Checks, Check{
			Name:      "lint:" + issue.Rule,
			Deduction: deduction,
			Message:   issue.Message,
		})
	}

	// Keep the always-loaded routing description compact and the body useful
	// to an agent. These limits are intentionally independent of any target's
	// context budget so the score is stable across machines.
	if skill.DescTokens > 300 {
		result.Checks = append(result.Checks, Check{
			Name: "description-token-budget", Deduction: 5,
			Message: fmt.Sprintf("description uses %d estimated tokens (budget 300)", skill.DescTokens),
		})
	}
	if skill.BodyTokens > 2000 {
		deduction := 10
		if skill.BodyTokens > 4000 {
			deduction = 20
		}
		result.Checks = append(result.Checks, Check{
			Name: "body-token-budget", Deduction: deduction,
			Message: fmt.Sprintf("body uses %d estimated tokens (budget 2000)", skill.BodyTokens),
		})
	}

	entries, err := os.ReadDir(skill.SourcePath)
	if err != nil {
		return Result{}, fmt.Errorf("read skill files: %w", err)
	}
	for _, entry := range entries {
		if entry.Name() == "SKILL.md" {
			continue
		}
		if strings.HasPrefix(entry.Name(), ".") {
			result.Checks = append(result.Checks, Check{
				Name: "hidden-file", Deduction: 5,
				Message: fmt.Sprintf("hidden file %s is included in the skill", entry.Name()),
			})
		}
		if entry.Type()&os.ModeSymlink != 0 {
			result.Checks = append(result.Checks, Check{
				Name: "symlink", Deduction: 5,
				Message: fmt.Sprintf("symlink %s makes the skill non-portable", entry.Name()),
			})
		}
	}

	score := 100
	for _, check := range result.Checks {
		score -= check.Deduction
	}
	if score < 0 {
		score = 0
	}
	result.Score = score
	result.Grade = Grade(score)
	return result, nil
}

// Grade maps a score to a stable letter grade.
func Grade(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	default:
		return "F"
	}
}
