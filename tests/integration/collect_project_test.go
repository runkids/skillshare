//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"skillshare/internal/testutil"
)

func TestCollectProject_FindsLocalSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")

	// Place a local (non-symlinked) skill in the target
	targetSkillDir := filepath.Join(projectRoot, ".claude", "skills", "local-skill")
	os.MkdirAll(targetSkillDir, 0755)
	os.WriteFile(filepath.Join(targetSkillDir, "SKILL.md"), []byte("# Local Skill"), 0644)

	result := sb.RunCLIInDir(projectRoot, "collect", "-p", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "local-skill")
}

func TestCollectProject_DryRun(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	sourcePath := filepath.Join(projectRoot, ".skillshare", "skills")

	// Place a local skill in the target
	targetSkillDir := filepath.Join(projectRoot, ".claude", "skills", "dry-skill")
	os.MkdirAll(targetSkillDir, 0755)
	os.WriteFile(filepath.Join(targetSkillDir, "SKILL.md"), []byte("# Dry Skill"), 0644)

	result := sb.RunCLIInDir(projectRoot, "collect", "-p", "--dry-run")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "Dry run")

	// Verify skill was NOT copied to source
	if sb.FileExists(filepath.Join(sourcePath, "dry-skill", "SKILL.md")) {
		t.Error("dry-run should not copy skills to source")
	}
}

func TestCollectProject_Force(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	sourcePath := filepath.Join(projectRoot, ".skillshare", "skills")

	// Create existing skill in source
	existingDir := filepath.Join(sourcePath, "my-skill")
	os.MkdirAll(existingDir, 0755)
	os.WriteFile(filepath.Join(existingDir, "SKILL.md"), []byte("# Old Version"), 0644)

	// Place updated version in target
	targetSkillDir := filepath.Join(projectRoot, ".claude", "skills", "my-skill")
	os.MkdirAll(targetSkillDir, 0755)
	os.WriteFile(filepath.Join(targetSkillDir, "SKILL.md"), []byte("# New Version"), 0644)

	result := sb.RunCLIInDir(projectRoot, "collect", "-p", "--force")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "copied to source")

	// Verify source was overwritten
	content, err := os.ReadFile(filepath.Join(sourcePath, "my-skill", "SKILL.md"))
	if err != nil {
		t.Fatalf("failed to read collected skill: %v", err)
	}
	if string(content) != "# New Version" {
		t.Errorf("source should be overwritten, got: %s", string(content))
	}
}

func TestCollectProject_NoLocalSkills(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")

	// Create a skill in source and symlink it (no local skills)
	sb.CreateProjectSkill(projectRoot, "synced-skill", map[string]string{"SKILL.md": "# Synced"})
	targetDir := filepath.Join(projectRoot, ".claude", "skills")
	os.MkdirAll(targetDir, 0755)
	os.Symlink(
		filepath.Join(projectRoot, ".skillshare", "skills", "synced-skill"),
		filepath.Join(targetDir, "synced-skill"),
	)

	result := sb.RunCLIInDir(projectRoot, "collect", "-p")

	result.AssertSuccess(t)
	result.AssertOutputContains(t, "No local skills")
}

// Regression (#1487): dotfiles-style source link — source and target are one
// directory under two spellings. Preview must not offer the source's own
// skills, and --force apply must leave the originals byte-identical.
func TestCollectProject_SourceSymlinkSelfCollect(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")

	realSkills := filepath.Join(projectRoot, "real-skills")
	skillDir := filepath.Join(realSkills, "keep-skill")
	os.MkdirAll(skillDir, 0755)
	original := []byte("# Keep Skill\noriginal content\n")
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), original, 0644)

	sourcePath := filepath.Join(projectRoot, ".skillshare", "skills")
	os.RemoveAll(sourcePath)
	if err := os.Symlink(realSkills, sourcePath); err != nil {
		t.Fatal(err)
	}
	targetDir := filepath.Join(projectRoot, ".claude", "skills")
	os.RemoveAll(targetDir)
	os.MkdirAll(filepath.Join(projectRoot, ".claude"), 0755)
	if err := os.Symlink(realSkills, targetDir); err != nil {
		t.Fatal(err)
	}

	preview := sb.RunCLIInDir(projectRoot, "collect", "-p", "--dry-run")
	preview.AssertSuccess(t)
	preview.AssertOutputContains(t, "No local skills")

	apply := sb.RunCLIInDir(projectRoot, "collect", "-p", "--force")
	apply.AssertSuccess(t)

	got, err := os.ReadFile(filepath.Join(skillDir, "SKILL.md"))
	if err != nil {
		t.Fatalf("original skill must survive collect --force: %v", err)
	}
	if string(got) != string(original) {
		t.Errorf("original changed: %q", got)
	}
}

// Preview/apply consistency: an entry already in source is skipped in
// dry-run preview (not predicted as pulled), matching apply without --force.
func TestCollectProject_PreviewSkipsAlreadyInSource(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	projectRoot := sb.SetupProjectDir("claude")
	sourcePath := filepath.Join(projectRoot, ".skillshare", "skills")
	existingDir := filepath.Join(sourcePath, "dup-skill")
	os.MkdirAll(existingDir, 0755)
	os.WriteFile(filepath.Join(existingDir, "SKILL.md"), []byte("# Source"), 0644)

	targetSkillDir := filepath.Join(projectRoot, ".claude", "skills", "dup-skill")
	os.MkdirAll(targetSkillDir, 0755)
	os.WriteFile(filepath.Join(targetSkillDir, "SKILL.md"), []byte("# Local"), 0644)

	preview := sb.RunCLIInDir(projectRoot, "collect", "-p", "--dry-run", "--json")
	preview.AssertSuccess(t)
	preview.AssertOutputContains(t, `"skipped"`)
	preview.AssertOutputContains(t, "dup-skill")
	// Pulled must be empty/null in preview, dup-skill only under skipped.
	preview.AssertOutputNotContains(t, "\"pulled\": [\n    \"dup-skill\"")
}

func TestCollectProject_KeepsGroup(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("claude")
	group := filepath.Join(root, ".skillshare", "skills", "team")
	children := []string{"alpha", "beta"}
	for _, name := range children {
		sb.WriteFile(filepath.Join(root, name, "SKILL.md"), "# "+name)
		install := sb.RunCLIInDir(root, "install", "./"+name, "--into", "team", "-p")
		install.AssertSuccess(t)
		sb.WriteFile(filepath.Join(group, name, "SKILL.md"), "edited "+name)
	}
	sb.WriteFile(filepath.Join(root, ".claude", "skills", "team", "SKILL.md"), "# Team")
	args := []string{"collect", "claude", "-p", "--force", "--json"}
	for _, cmd := range [][]string{append(args, "--dry-run"), args} {
		result := sb.RunCLIInDir(root, cmd...)
		result.AssertSuccess(t)
		var out struct {
			Pulled, Skipped []string
			Warnings        map[string]string
		}
		if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
			t.Fatal(err)
		}
		if len(out.Pulled) != 0 || len(out.Skipped) != 1 || out.Skipped[0] != "team" || out.Warnings["team"] != "source folder holds other skills; rename the skill in the target to collect it" {
			t.Errorf("%v: unexpected result: %+v", cmd, out)
		}
		list := sb.RunCLIInDir(root, "list", "-p", "--json")
		list.AssertSuccess(t)
		for _, name := range children {
			list.AssertOutputContains(t, "team/"+name)
			if got := sb.ReadFile(filepath.Join(group, name, "SKILL.md")); got != "edited "+name {
				t.Errorf("%s changed: %q", name, got)
			}
		}
	}
}

func TestCollectProject_SharedName(t *testing.T) {
	for _, tc := range []struct {
		name, path, second string
		args               []string
	}{
		{"notes", "skills/notes/SKILL.md", ".agents", []string{"collect"}},
		{"tutor.md", "agents/tutor.md", ".cursor", []string{"collect", "agents"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("cursor", "claude")
			sb.WriteFile(filepath.Join(root, ".claude", tc.path), "claude")
			sb.WriteFile(filepath.Join(root, tc.second, tc.path), "cursor")
			dest := filepath.Join(root, ".skillshare", tc.path)

			type report struct {
				Pulled, Skipped []string
				Warnings        map[string]string
			}
			check := func(want report, flags ...string) {
				t.Helper()
				args := append(tc.args, "--all", "-p", "--json")
				result := sb.RunCLIInDir(root, append(args, flags...)...)
				result.AssertSuccess(t)
				var got report
				if err := json.Unmarshal([]byte(result.Stdout), &got); err != nil {
					t.Fatalf("%v: %s", err, result.Stdout)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("flags %v: got %+v, want %+v", flags, got, want)
				}
			}
			want := report{
				Pulled: []string{tc.name}, Skipped: []string{tc.name},
				Warnings: map[string]string{tc.name: "in more than one target; selected the one from claude"},
			}
			check(want, "--dry-run")
			if sb.FileExists(dest) {
				t.Fatal("preview wrote to source")
			}
			check(want)
			check(want, "--dry-run", "--force")
			check(want, "--force")
			if data, err := os.ReadFile(dest); err != nil || string(data) != "claude" {
				t.Fatalf("collected %q, err %v", data, err)
			}
		})
	}
}
