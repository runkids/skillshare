//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// Regression for #1619: a command that writes stops at an argument it does not
// know. It used to skip a mistyped --dry-run and run for real.
func TestUnknownArguments_StopBeforeWriting(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("demo", map[string]string{"SKILL.md": "---\nname: demo\ndescription: Demo\n---\n"})
	claude, cursor := sb.CreateTarget("claude"), sb.CreateTarget("cursor")
	config := "source: " + sb.SourcePath + "\ntargets:\n  claude:\n    path: " + claude + "\n  cursor:\n    path: " + cursor + "\n"
	sb.WriteConfig(config)
	backup := filepath.Join(sb.Home, ".local", "share", "skillshare", "backups", "2024-01-15_14-30-45")
	sb.WriteFile(filepath.Join(backup, "claude", "demo", "SKILL.md"), "# Demo\n")

	for _, tt := range []struct{ args, want string }{
		{"sync --dryrun", "unknown option: --dryrun"},
		{"sync --all --dryrun", "unknown option: --dryrun"},
		{"sync agents --dryrun", "unknown option: --dryrun"},
		{"sync extras --dryrun", "unknown option: --dryrun"},
		{"sync claude --force", "unexpected argument: claude"},
		{"commit --dryrun", "unknown option: --dryrun"},
		{"push --dryrun -g", "unknown option: --dryrun"},
		{"push -m", "-m requires a value"},
		{"pull --dryrun", "unknown option: --dryrun"},
		{"collect claude --force --dryrun", "unknown option: --dryrun"},
		{"collect claude cursor", "unexpected argument: cursor"},
		{"collect agents claude --dryrun", "unknown option: --dryrun"},
		{"backup claude --dryrun", "unknown option: --dryrun"},
		{"backup --cleanup --dryrun", "unknown option: --dryrun"},
		{"backup --delete 2024-01-15_14-30-45 --dryrun", "unknown option: --dryrun"},
		{"backup --delete 2024-01-15_14-30-45 claude", "leave the target out"},
		{"restore claude --dryrun", "unknown option: --dryrun"},
		{"restore claude --from", "--from requires a value"},
		{"target claude --mode copy --dryrun", "unknown option: --dryrun"},
		{"target remove --all --dryrun", "unknown option: --dryrun"},
	} {
		t.Run(tt.args, func(t *testing.T) {
			r := sb.RunCLI(strings.Fields(tt.args)...)
			r.AssertFailure(t)
			r.AssertAnyOutputContains(t, tt.want)
			if got := sb.ReadFile(sb.ConfigPath); got != config {
				t.Fatalf("the config changed:\n%s", got)
			}
			if _, err := os.Stat(backup); err != nil {
				t.Fatalf("the backup is gone: %v", err)
			}
			for _, dir := range []string{claude, cursor} {
				if _, err := os.Lstat(filepath.Join(dir, "demo")); !os.IsNotExist(err) {
					t.Fatalf("the skill was synced to %s", dir)
				}
			}
		})
	}

	// push, pull and commit have one scope, so naming it is fine.
	for _, args := range []string{"commit -g --dry-run", "push -g --dry-run", "pull -g --dry-run"} {
		if r := sb.RunCLI(strings.Fields(args)...); strings.Contains(r.Stdout+r.Stderr, "unknown option") {
			t.Errorf("%s: %s", args, r.Stdout+r.Stderr)
		}
	}
}
