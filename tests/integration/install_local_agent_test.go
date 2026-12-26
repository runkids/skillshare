//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/testutil"
)

func TestInstall_LocalDirect_RejectsAgentOnlyRequest(t *testing.T) {
	setupPack := func(t *testing.T, root string) string {
		t.Helper()
		pack := filepath.Join(root, "pack")
		if err := os.MkdirAll(filepath.Join(pack, "agents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(pack, "skills", "notes"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pack, "agents", "tutor.md"), []byte("---\nname: tutor\ndescription: Teach\n---\nTeach.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pack, "skills", "notes", "SKILL.md"), []byte("---\nname: notes\ndescription: Notes\n---\nNotes.\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return pack
	}

	for _, tc := range []struct {
		name string
		flag []string
	}{
		{name: "kind_agent", flag: []string{"--kind", "agent"}},
		{name: "agent_filter", flag: []string{"-a", "tutor"}},
	} {
		t.Run("project_"+tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()

			work := t.TempDir()
			setupPack(t, work)
			app := filepath.Join(work, "app")
			if err := os.MkdirAll(app, 0o755); err != nil {
				t.Fatal(err)
			}
			sb.RunCLIInDir(app, "init", "-p", "--targets", "claude").AssertSuccess(t)

			args := append([]string{"install", "../pack", "-p"}, append(tc.flag, "--json")...)
			res := sb.RunCLIInDir(app, args...)
			res.AssertFailure(t)
			res.AssertAnyOutputContains(t, "do not support --kind agent or --agent")

			if _, err := os.Stat(filepath.Join(app, ".skillshare", "skills", "pack")); !os.IsNotExist(err) {
				t.Fatalf("expected nothing installed in project skills, stat err=%v", err)
			}
		})

		t.Run("global_"+tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()

			pack := setupPack(t, t.TempDir())
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + sb.CreateTarget("claude") + "\n")

			args := append([]string{"install", pack, "-g"}, append(tc.flag, "--json")...)
			res := sb.RunCLI(args...)
			res.AssertFailure(t)
			res.AssertAnyOutputContains(t, "do not support --kind agent or --agent")

			if _, err := os.Stat(filepath.Join(sb.SourcePath, "pack")); !os.IsNotExist(err) {
				t.Fatalf("expected nothing installed in global source, stat err=%v", err)
			}
		})
	}
}

// A refused --json install still reports what was asked for.
func TestInstall_LocalDirect_AgentRefusalKeepsJSONFields(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	app := t.TempDir()
	sb.RunCLIInDir(app, "init", "-p", "--targets", "claude").AssertSuccess(t)

	res := sb.RunCLIInDir(app, "install", t.TempDir(), "-p", "--kind", "agent", "--into", "team", "--dry-run", "--json")
	res.AssertFailure(t)

	var out struct {
		Source string `json:"source"`
		DryRun bool   `json:"dry_run"`
		Into   string `json:"into"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &out); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, res.Stdout)
	}
	if out.Source == "" || !out.DryRun || out.Into != "team" {
		t.Errorf("refusal lost the request: %+v", out)
	}
}

func TestInstall_LocalDirect_AgentRefusalCreatesNoIntoFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	app := t.TempDir()
	sb.RunCLIInDir(app, "init", "-p", "--targets", "claude").AssertSuccess(t)

	sb.RunCLIInDir(app, "install", t.TempDir(), "-p", "--kind", "agent", "--into", "team").AssertFailure(t)

	if _, err := os.Stat(filepath.Join(app, ".skillshare", "skills", "team")); !os.IsNotExist(err) {
		t.Errorf("a refused install created the --into folder, stat err=%v", err)
	}
}

// An installed skill's name resolves to its recorded source, which skips the
// dispatch a path goes through.
func TestInstall_InstalledSkillName_RejectsAgentOnlyRequest(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	app := t.TempDir()
	src := filepath.Join(t.TempDir(), "notes")
	skillFile := filepath.Join(src, "SKILL.md")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(skillFile, []byte("---\nname: notes\n---\nOld.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(app, "init", "-p", "--targets", "claude").AssertSuccess(t)
	sb.RunCLIInDir(app, "install", src, "-p").AssertSuccess(t)
	if err := os.WriteFile(skillFile, []byte("---\nname: notes\n---\nNew.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	sb.RunCLIInDir(app, "install", "notes", "-p", "--update", "--kind", "agent").AssertFailure(t)

	if got := sb.ReadFile(filepath.Join(app, ".skillshare", "skills", "notes", "SKILL.md")); got != "---\nname: notes\n---\nOld.\n" {
		t.Errorf("a refused update changed the skill: %q", got)
	}
}

// With --update, a folder already in the way must not turn the refusal into
// advice to use --force, which would not install the agents either.
func TestInstall_LocalDirect_AgentRefusalComesBeforeForceAdvice(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	app := t.TempDir()
	pack := filepath.Join(t.TempDir(), "pack")
	if err := os.MkdirAll(pack, 0o755); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(app, "init", "-p", "--targets", "claude").AssertSuccess(t)
	own := filepath.Join(app, ".skillshare", "skills", "pack")
	if err := os.MkdirAll(own, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(own, "SKILL.md"), []byte("---\nname: pack\n---\nMine.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := sb.RunCLIInDir(app, "install", pack, "-p", "--update", "--kind", "agent")
	res.AssertFailure(t)
	res.AssertAnyOutputContains(t, "do not support --kind agent or --agent")
}
