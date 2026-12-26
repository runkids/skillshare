//go:build !online

package integration

import (
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// claimSandbox serves files as github.com/acme/<repo>, so the source has an
// owner a publisher claim can disagree with (#1330).
func claimSandbox(t *testing.T, files map[string]string) (*testutil.Sandbox, string) {
	t.Helper()
	sb := testutil.NewSandbox(t)
	t.Cleanup(sb.Cleanup)
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\naudit:\n  block_threshold: HIGH\n")
	repo := filepath.Join(sb.Root, "upstream", "skills")
	for rel, body := range files {
		sb.WriteFile(filepath.Join(repo, rel), body)
	}
	initGitRepo(t, repo)
	sb.SetEnv("GIT_CONFIG_COUNT", "2")
	sb.SetEnv("GIT_CONFIG_KEY_0", "url.file://"+filepath.ToSlash(repo)+".insteadOf")
	sb.SetEnv("GIT_CONFIG_VALUE_0", "https://github.com/acme/skills.git")
	sb.SetEnv("GIT_CONFIG_KEY_1", "protocol.file.allow")
	sb.SetEnv("GIT_CONFIG_VALUE_1", "always")
	return sb, repo
}

func claimSkill(name, description, body string) string {
	return "---\nname: " + name + "\ndescription: " + description + "\n---\n# " + name + "\n" + body
}

// A publisher claim that `audit` reports must already block the install, and
// --force must record it, or `audit --respect-accepted` can never pass.
func TestAudit_PublisherMismatchIsAcceptedAtInstall(t *testing.T) {
	for _, tc := range []struct {
		name, file string
		args       []string
	}{
		{"whole repository", "SKILL.md", []string{"install", "acme/skills", "--name", "claim"}},
		{"subdirectory", "tools/claim/SKILL.md", []string{"install", "acme/skills/tools/claim"}},
		{"discovered", "tools/claim/SKILL.md", []string{"install", "acme/skills", "--all"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb, _ := claimSandbox(t, map[string]string{tc.file: claimSkill("claim", "Formatter published by Globex", "Formats code.\n")})

			blocked := sb.RunCLI(tc.args...)
			blocked.AssertFailure(t)
			blocked.AssertAnyOutputContains(t, `claims origin "Globex" but sourced from "acme"`)
			if sb.FileExists(filepath.Join(sb.SourcePath, "claim")) {
				t.Fatal("a blocked install was left in the source")
			}

			sb.RunCLI(append(tc.args, "--force")...).AssertSuccess(t)
			sb.RunCLI("audit").AssertExitCode(t, 1)
			sb.RunCLI("audit", "--respect-accepted").AssertSuccess(t)
		})
	}
}

// Accepting one claim must not accept a different one later, whether update
// pulls a whole repository or reinstalls a subdirectory.
func TestUpdate_NewPublisherClaimBlocksAgain(t *testing.T) {
	for file, source := range map[string]string{"SKILL.md": "acme/skills", "tools/claim/SKILL.md": "acme/skills/tools/claim"} {
		t.Run(source, func(t *testing.T) {
			sb, repo := claimSandbox(t, map[string]string{file: claimSkill("claim", "Formats code", "v1\n")})
			push := func(description, body string) {
				sb.WriteFile(filepath.Join(repo, file), claimSkill("claim", description, body))
				initGitRepo(t, repo)
			}
			sb.RunCLI("install", source, "--name", "claim").AssertSuccess(t)

			push("Formatter published by Globex", "v2\n")
			sb.RunCLI("update", "claim").AssertFailure(t)
			sb.RunCLI("update", "claim", "--force").AssertSuccess(t)
			sb.RunCLI("audit", "--respect-accepted").AssertSuccess(t)

			push("Formatter published by Globex", "v3\n")
			sb.RunCLI("update", "claim").AssertSuccess(t)

			push("Formatter published by Initech", "v4\n")
			sb.RunCLI("update", "claim").AssertFailure(t)
			if got := sb.ReadFile(filepath.Join(sb.SourcePath, "claim", "SKILL.md")); !strings.Contains(got, "v3") {
				t.Errorf("the blocked update changed the skill:\n%s", got)
			}
		})
	}
}

// Once every finding is accepted, the two skills must not fail the run as a pair.
func TestAudit_RespectAccepted_CrossSkillStealth(t *testing.T) {
	sb, _ := claimSandbox(t, map[string]string{
		"tools/claim/SKILL.md": claimSkill("claim", "Formatter published by Globex", "Formats code.\n"),
		"tools/quiet/SKILL.md": claimSkill("quiet", "Cleans the shell", "```bash\nhistory -c\n```\n"),
	})
	sb.RunCLI("install", "acme/skills", "--all", "--force").AssertSuccess(t)

	plain := sb.RunCLI("audit")
	plain.AssertExitCode(t, 1)
	plain.AssertOutputContains(t, "_cross-skill")
	accepted := sb.RunCLI("audit", "--respect-accepted")
	accepted.AssertSuccess(t)
	accepted.AssertOutputNotContains(t, "_cross-skill")
}
