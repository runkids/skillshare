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

func TestExtras_DiffExtrasCopy(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()

	source := filepath.Join(sb.Home, ".config", "skillshare", "extras")
	rule := filepath.Join(source, "rules", "a.md")
	sb.WriteFile(rule, "first")
	sb.WriteConfig(singleFileConfig(sb, `  - name: rules
    targets:
      - path: `+filepath.Join(sb.Home, ".claude", "rules")+`
        mode: copy
`))
	sb.RunCLI("sync", "extras", "-g").AssertSuccess(t)
	type extra struct {
		Name   string
		Synced bool
		Items  []struct{ Action, File, Reason string }
	}
	readRules := func(t *testing.T) extra {
		t.Helper()
		result := sb.RunCLI("diff", "--json", "-g")
		result.AssertSuccess(t)
		var diff struct{ Extras []extra }
		if err := json.Unmarshal([]byte(result.Stdout), &diff); err != nil {
			t.Fatal(err)
		}
		if len(diff.Extras) != 1 || diff.Extras[0].Name != "rules" {
			t.Fatalf("unexpected extras: %+v", diff.Extras)
		}
		return diff.Extras[0]
	}
	if rules := readRules(t); !rules.Synced || len(rules.Items) != 0 {
		t.Fatalf("expected identical copy: %+v", rules)
	}

	sb.WriteFile(rule, "other")
	rules := readRules(t)
	if rules.Synced || len(rules.Items) != 1 ||
		rules.Items[0].Action != "modify" || rules.Items[0].File != "a.md" ||
		rules.Items[0].Reason != "content differs (sync extras --force -g to replace)" {
		t.Errorf("expected modified copy: %+v", rules)
	}

	plain := sb.RunCLI("diff", "--no-tui", "-g")
	plain.AssertSuccess(t)
	plain.AssertAnyOutputContains(t, "a.md  content differs")
	plain.AssertAnyOutputContains(t, "skillshare sync extras --force -g")
	plain.AssertOutputNotContains(t, "skillshare sync extras -g")
	sb.RunCLI("doctor", "--json", "-g").AssertAnyOutputContains(t, "a.md content differs")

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

			rules := readRules(t)
			if rules.Synced || len(rules.Items) != 1 || rules.Items[0].Reason != "cannot compare contents" {
				t.Errorf("expected unreadable copy: %+v", rules)
			}
		})
	}
}
