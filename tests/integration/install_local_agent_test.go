//go:build !online

package integration

import (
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
