//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"skillshare/internal/testutil"
)

func TestExtras_DiffExtrasFlattenAndCopy(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	source := filepath.Join(sb.Home, ".config", "skillshare", "extras")
	rule := filepath.Join(source, "rules", "a.md")
	sb.WriteFile(filepath.Join(source, "prompts", "writing", "short.md"), "prompt")
	sb.WriteFile(rule, "first")
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude:
    path: ` + sb.CreateTarget("claude") + `
extras:
  - name: prompts
    targets:
      - path: ` + filepath.Join(sb.Home, ".claude", "prompts") + `
        flatten: true
  - name: rules
    targets:
      - path: ` + filepath.Join(sb.Home, ".claude", "rules") + `
        mode: copy
`)
	sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
	sb.WriteFile(rule, "other")

	result := sb.RunCLI("diff", "--json", "-g")
	result.AssertSuccess(t)
	var diff struct {
		Extras []struct {
			Name   string
			Synced bool
			Items  []struct{ Action, File, Reason string }
		}
	}
	if err := json.Unmarshal([]byte(result.Stdout), &diff); err != nil {
		t.Fatal(err)
	}
	if len(diff.Extras) != 2 {
		t.Fatalf("unexpected extras: %+v", diff.Extras)
	}
	prompts, rules := diff.Extras[0], diff.Extras[1]
	if prompts.Name != "prompts" || !prompts.Synced || len(prompts.Items) != 0 {
		t.Errorf("expected synced flattened prompt: %+v", prompts)
	}
	if rules.Name != "rules" || rules.Synced || len(rules.Items) != 1 ||
		rules.Items[0].Action != "modify" || rules.Items[0].File != "a.md" ||
		rules.Items[0].Reason != "content differs (use --force)" {
		t.Errorf("expected modified copy: %+v", rules)
	}

	plain := sb.RunCLI("diff", "--no-tui", "-g")
	plain.AssertSuccess(t)
	plain.AssertAnyOutputContains(t, "a.md  content differs (use --force)")

	sb.WriteFile(rule, "first")
	for name, path := range map[string]string{
		"source": rule,
		"target": filepath.Join(sb.Home, ".claude", "rules", "a.md"),
	} {
		t.Run("unreadable "+name, func(t *testing.T) {
			if runtime.GOOS == "windows" || os.Geteuid() == 0 {
				t.Skip("requires non-root Unix file permissions")
			}
			if err := os.Chmod(path, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chmod(path, 0644); err != nil {
					t.Error(err)
				}
			})

			result := sb.RunCLI("diff", "--json", "-g")
			result.AssertSuccess(t)
			if err := json.Unmarshal([]byte(result.Stdout), &diff); err != nil {
				t.Fatal(err)
			}
			if len(diff.Extras) != 2 {
				t.Fatalf("unexpected extras: %+v", diff.Extras)
			}
			rules := diff.Extras[1]
			if rules.Synced || len(rules.Items) != 1 || rules.Items[0].Reason != "cannot compare contents" {
				t.Errorf("expected unreadable copy: %+v", rules)
			}
		})
	}
}
