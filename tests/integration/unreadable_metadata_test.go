//go:build !online

package integration

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// A .metadata.json that a hand-made merge left with conflict markers holds the
// only record of where every skill came from. No command may replace it with a
// new one, and each says which file to fix instead of crashing (#1644).
func TestUnreadableMetadata_IsNamedAndKept(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)

	remote, work := filepath.Join(sb.Root, "skills.git"), filepath.Join(sb.Root, "skills-work")
	gitInit(t, remote, true)
	gitClone(t, remote, work)
	for _, name := range []string{"one", "two", "three"} {
		sb.WriteFile(filepath.Join(work, name, "SKILL.md"), "---\nname: "+name+"\ndescription: Skill\n---\n")
	}
	gitAddCommit(t, work, "skills")
	gitPush(t, work)
	url := "file://" + remote
	sb.RunCLI("install", url, "-s", "one,two", "--skip-audit").AssertSuccess(t)

	path := filepath.Join(sb.SourcePath, ".metadata.json")
	broken := "<<<<<<< HEAD\n" + sb.ReadFile(path) + "=======\n>>>>>>> theirs\n"
	sb.WriteFile(path, broken)

	for _, args := range [][]string{
		{"install", url, "-s", "three", "--skip-audit"},
		{"install", url + "//three", "--skip-audit"},
		{"install", url, "--track", "--skip-audit"},
		{"update", "two"},
		{"update", "--all"},
		{"update", "--group", "two"},
		{"check"},
		{"check", "two"},
		{"uninstall", "two", "--force"},
	} {
		for _, asJSON := range []bool{false, true} {
			name := strings.Join(args, " ")
			if asJSON {
				args = append(args, "--json")
			}
			result := sb.RunCLI(append(args, "-g")...)
			if result.ExitCode == 0 {
				t.Errorf("%s (json %v) succeeded:\n%s", name, asJSON, result.Output())
			}
			if out := result.Output(); strings.Contains(out, "panic") || !strings.Contains(out, ".metadata.json") {
				t.Errorf("%s (json %v) does not name the file:\n%s", name, asJSON, out)
			}
			if asJSON && !json.Valid([]byte(result.Stdout)) {
				t.Errorf("%s: stdout is not JSON:\n%s", name, result.Stdout)
			}
			if got := sb.ReadFile(path); got != broken {
				t.Fatalf("%s (json %v) rewrote the file:\n%s", name, asJSON, got)
			}
			if sb.FileExists(filepath.Join(sb.SourcePath, "three")) || !sb.FileExists(filepath.Join(sb.SourcePath, "two", "SKILL.md")) {
				t.Fatalf("%s (json %v) changed the skills it could not record", name, asJSON)
			}
		}
	}
}
