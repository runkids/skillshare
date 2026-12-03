//go:build !online

package integration

import (
	"encoding/json"
	"testing"

	"skillshare/internal/testutil"
)

func TestQuality_JSONAndFailUnder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("demo", map[string]string{
		"SKILL.md": "---\nname: demo\ndescription: Use this skill when testing quality reports\n---\n# Demo\n\nA short body.",
		".env":     "not a secret in this fixture",
	})
	sb.WriteConfig("source: " + sb.SourcePath + "\n")

	result := sb.RunCLI("quality", "demo", "--json", "--fail-under", "90", "-g")
	result.AssertSuccess(t)
	var report struct {
		Name   string `json:"name"`
		Score  int    `json:"score"`
		Grade  string `json:"grade"`
		Passed bool   `json:"passed"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &report); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, result.Stdout)
	}
	if report.Name != "demo" || report.Score != 90 || report.Grade != "A" || !report.Passed {
		t.Fatalf("unexpected report: %+v", report)
	}

	failed := sb.RunCLI("quality", "demo", "--fail-under", "91", "-g")
	failed.AssertFailure(t)
}
