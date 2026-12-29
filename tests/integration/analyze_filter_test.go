//go:build !online

package integration

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"skillshare/internal/testutil"
)

func TestAnalyzeProject_FilterSelectsTheSameSkillsForGateTextAndJSON(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude", "codex")
	sb.CreateProjectSkill(root, "alpha", map[string]string{"SKILL.md": "---\nname: alpha\ndescription: Write notes\n---\nNotes."})
	sb.CreateProjectSkill(root, "team/beta", map[string]string{"SKILL.md": "---\nname: beta\n---\nNotes."})
	sb.RunCLIInDir(root, "target", "claude", "-p", "--add-include", "alpha").AssertSuccess(t)
	sb.RunCLIInDir(root, "target", "codex", "-p", "--add-include", "team__beta").AssertSuccess(t)
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)

	for _, tc := range []struct {
		filter, target string
		total          int
	}{
		{"team/beta", "", 2},
		{"TEAM__Beta", "", 2},
		{"TEAM__Beta", "codex", 1},
	} {
		t.Run(tc.filter+"/"+tc.target, func(t *testing.T) {
			args := []string{"analyze", "-p", "--filter", tc.filter}
			if tc.target != "" {
				args = append(args, tc.target)
			}
			plain := sb.RunCLIInDir(root, append(args, "--no-tui")...)
			plain.AssertSuccess(t)
			plain.AssertOutputContains(t, "codex · 1 skill")
			result := sb.RunCLIInDir(root, append(args, "--json", "--fail-on", "error")...)
			result.AssertExitCode(t, 1)
			var out struct {
				Matched int `json:"matched_count"`
				Total   int `json:"total_count"`
				Skills  []struct {
					Name   string
					Issues []struct{ Rule string } `json:"lint_issues"`
				}
			}
			if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
				t.Fatal(err)
			}
			if out.Matched != 1 || out.Total != tc.total || len(out.Skills) != 1 || out.Skills[0].Name != "team__beta" ||
				len(out.Skills[0].Issues) == 0 || out.Skills[0].Issues[0].Rule != "missing-description" {
				t.Errorf("unexpected filtered result: %+v", out)
			}
		})
	}
}

func TestAnalyze_JSONFilterListsEachSkillFolderOnce(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude", "codex", "cursor")
	sb.CreateProjectSkill(root, "team-shared", map[string]string{"SKILL.md": "---\nname: team-shared\ndescription: Write notes\n---\nNotes."})
	for _, name := range []string{"team-lost", "team-ignored"} {
		sb.CreateProjectSkill(root, name, map[string]string{"SKILL.md": "---\nname: " + name + "\n---\nNotes."})
	}
	sb.WriteFile(filepath.Join(root, ".skillshare", "skills", ".skillignore"), "team-ignored\n")
	sb.CreateProjectSkill(root, "team-copy", map[string]string{"SKILL.md": "---\nname: team-copy\ndescription: Copy\n---\nCopied notes."})
	sb.RunCLIInDir(root, "target", "cursor", "-p", "--mode", "copy").AssertSuccess(t)
	sb.RunCLIInDir(root, "target", "cursor", "-p", "--add-include", "team-copy").AssertSuccess(t)
	for _, target := range []string{"claude", "codex"} {
		sb.RunCLIInDir(root, "target", target, "-p", "--add-exclude", "team-copy").AssertSuccess(t)
		sb.RunCLIInDir(root, "target", target, "-p", "--add-exclude", "team-lost").AssertSuccess(t)
	}
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)
	sb.RunCLIInDir(root, "target", "cursor", "-p", "--skills=false").AssertSuccess(t)
	result := sb.RunCLIInDir(root, "analyze", "-p", "--json", "--filter", "team", "--fail-on", "error")
	result.AssertExitCode(t, 1)
	var out struct {
		Matched int                                  `json:"matched_count"`
		Total   int                                  `json:"total_count"`
		Summary struct{ Total struct{ Tokens int } } `json:"filtered_summary"`
		Skills  []struct {
			Name              string
			DescriptionTokens int                     `json:"description_tokens"`
			BodyTokens        int                     `json:"body_tokens"`
			Issues            []struct{ Rule string } `json:"lint_issues"`
		}
	}
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatal(err)
	}
	if out.Matched != 4 || out.Total != 4 || len(out.Skills) != 4 ||
		out.Skills[0].Name != "team-shared" || out.Skills[1].Name != "team-copy" || out.Skills[2].Name != "team-copy" || out.Skills[3].Name != "team-lost" ||
		len(out.Skills[3].Issues) == 0 || out.Skills[3].Issues[0].Rule != "missing-description" {
		t.Fatalf("unexpected skills: %s", result.Stdout)
	}
	tokens := 0
	for _, skill := range out.Skills[:2] {
		tokens += skill.DescriptionTokens + skill.BodyTokens
	}
	if out.Summary.Total.Tokens != tokens {
		t.Errorf("total tokens = %d, want %d", out.Summary.Total.Tokens, tokens)
	}
}
