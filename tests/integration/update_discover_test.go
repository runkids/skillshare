//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/testutil"
)

type newSkillsOutput struct {
	NewSkills []struct {
		Name string `json:"name"`
		Path string `json:"path"`
	} `json:"new_skills"`
}

func checkNewSkills(t *testing.T, sb *testutil.Sandbox) newSkillsOutput {
	t.Helper()
	result := sb.RunCLI("check", "--json")
	result.AssertSuccess(t)
	var out newSkillsOutput
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("check --json is not JSON: %v\n%s", err, result.Stdout)
	}
	return out
}

// A skill the source gains after the install is reported by check, installed by
// update --discover, and reported no more. One it already had at install time
// (other) is never new.
func TestUpdateDiscover_InstallsWhatCheckReports(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	sb.RunCLI("install", source).AssertSuccess(t)

	if out := checkNewSkills(t, sb); len(out.NewSkills) != 0 {
		t.Fatalf("new_skills before anything was added = %+v, want none", out.NewSkills)
	}

	seed := filepath.Join(sb.Root, "seed-main")
	if err := os.MkdirAll(filepath.Join(seed, "skills", "fresh"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(seed, "skills", "fresh", "SKILL.md"), []byte("---\nname: fresh\n---\n# fresh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, seed, "add", ".")
	testutil.RunGit(t, seed, "commit", "-m", "add fresh")
	testutil.RunGit(t, seed, "push", "origin", "HEAD:main")

	text := sb.RunCLI("check")
	text.AssertSuccess(t)
	text.AssertOutputContains(t, "New upstream")
	text.AssertOutputContains(t, "skills/fresh")
	text.AssertOutputContains(t, "1 new upstream")
	text.AssertOutputContains(t, "skillshare update --all --discover")
	if out := checkNewSkills(t, sb); len(out.NewSkills) != 1 || out.NewSkills[0].Name != "fresh" || out.NewSkills[0].Path != "skills/fresh" {
		t.Fatalf("new_skills = %+v, want only fresh", out.NewSkills)
	}
	// check reads: it moved nothing.
	if _, err := os.Stat(filepath.Join(sb.SourcePath, "fresh")); err == nil {
		t.Fatal("check installed a skill")
	}

	sb.RunCLI("update", "--all", "--discover").AssertSuccess(t)

	if _, err := os.Stat(filepath.Join(sb.SourcePath, "fresh", "SKILL.md")); err != nil {
		t.Fatalf("update --all --discover did not install fresh: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sb.SourcePath, "other")); err == nil {
		t.Error("a skill the source already had at install time was installed")
	}
	if out := checkNewSkills(t, sb); len(out.NewSkills) != 0 {
		t.Errorf("new_skills after the install = %+v, want none", out.NewSkills)
	}
}

func TestUpdateDiscover_ProjectMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, _ := lockRemote(t, sb)
	project := sb.SetupProjectDir("claude")
	sb.RunCLIInDir(project, "install", source, "-p").AssertSuccess(t)

	seed := filepath.Join(sb.Root, "seed-main")
	if err := os.MkdirAll(filepath.Join(seed, "skills", "fresh"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(seed, "skills", "fresh", "SKILL.md"), []byte("---\nname: fresh\n---\n# fresh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, seed, "add", ".")
	testutil.RunGit(t, seed, "commit", "-m", "add fresh")
	testutil.RunGit(t, seed, "push", "origin", "HEAD:main")

	result := sb.RunCLIInDir(project, "check", "-p", "--json")
	result.AssertSuccess(t)
	var out newSkillsOutput
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("check -p --json is not JSON: %v\n%s", err, result.Stdout)
	}
	if len(out.NewSkills) != 1 || out.NewSkills[0].Name != "fresh" {
		t.Fatalf("new_skills = %+v, want only fresh", out.NewSkills)
	}

	sb.RunCLIInDir(project, "update", "-p", "--all", "--discover").AssertSuccess(t)
	if _, err := os.Stat(filepath.Join(project, ".skillshare", "skills", "fresh", "SKILL.md")); err != nil {
		t.Fatalf("fresh was not installed in the project: %v", err)
	}
}
