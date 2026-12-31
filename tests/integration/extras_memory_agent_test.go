//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestExtrasMemoryAgentEdits(t *testing.T) {
	for _, scope := range []string{"-p", "-g"} {
		t.Run(scope, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			dir := sb.Home
			if scope == "-p" {
				dir = filepath.Join(dir, "project")
				sb.WriteProjectConfig(dir, "targets: []\n")
			} else {
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			}
			run := func(args ...string) string {
				r := sb.RunCLIInDir(dir, append([]string{"extras", "memory", scope}, args...)...)
				r.AssertSuccess(t)
				return r.Stdout
			}
			var lib struct{ Root string }
			if err := json.Unmarshal([]byte(run("init", "--json")), &lib); err != nil || lib.Root == "" {
				t.Fatal(err)
			}
			put := func(path, body string) {
				if err := os.WriteFile(path, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			file := filepath.Join(lib.Root, "ops.md")
			before := "# Retry\r\nRetry the deployment after 3 minutes.\r\n\r\n## Leave alone\r\nOther advice."
			put(file, before)
			draft := filepath.Join(dir, "draft.txt")
			put(draft, "Retry the deployment after 3 minutes.\n")
			out := run("write", "copy.md", "--preview", "--from", draft, "--json")
			if !strings.Contains(out, "same_text") || !strings.Contains(out, "ops.md") || strings.Contains(out, "Retry the") {
				t.Fatal(out)
			}
			if _, err := os.Stat(filepath.Join(lib.Root, "copy.md")); !os.IsNotExist(err) {
				t.Fatal("preview wrote a note")
			}
			var part struct{ Content, Version string }
			out = run("show", "ops.md", "--lines", "2:2", "--json")
			if err := json.Unmarshal([]byte(out), &part); err != nil || part.Content != "Retry the deployment after 3 minutes.\r\n" || part.Version == "" || strings.Contains(out, "Other advice") {
				t.Fatal(out)
			}
			if raw := run("show", "ops.md", "--lines", "2:2"); raw != part.Content {
				t.Errorf("extra text: %q", raw)
			}
			put(filepath.Join(lib.Root, "due.md"), "---\nstale_after: 2020-01-01\n---\nConfirm this.\n")
			if raw := run("show", "due.md", "--lines", "4:4", "--json"); !strings.Contains(raw, "2020-01-01") {
				t.Errorf("missing review date: %s", raw)
			}
			put(draft, "Retry the deployment after 5 minutes.\n")
			put(filepath.Join(lib.Root, "other.md"), "Retry the deployment after 5 minutes.\n")
			if out := run("doctor", "--suggest", "--json"); !strings.Contains(out, "possible_conflict") || strings.Contains(out, "minutes") {
				t.Fatal(out)
			}
			args := []string{"write", "ops.md", "--lines", "2:2", "--version", part.Version, "--from", draft, "--json"}
			if out := run(append(args, "--preview")...); !strings.Contains(out, "same_text") {
				t.Fatal(out)
			}
			if raw, err := os.ReadFile(file); err != nil || string(raw) != before {
				t.Fatal("preview or suggestions wrote changes")
			}
			if out := run(args...); strings.Contains(out, "Other advice") {
				t.Fatal(out)
			}
			want := strings.Replace(before, "3 minutes", "5 minutes", 1)
			if raw, err := os.ReadFile(file); err != nil || string(raw) != want {
				t.Fatal("unrelated lines changed", string(raw))
			}
			for _, bad := range [][]string{args, {"write", "ops.md", "--lines", "2:2", "--from", draft}, {"show", "ops.md", "--lines", "3:2"}, {"show", "ops.md", "--preview"}, {"list", "--suggest"}, {"write", "ops.md", "--from", draft, "--lines", ""}} {
				sb.RunCLIInDir(dir, append([]string{"extras", "memory", scope}, bad...)...).AssertFailure(t)
			}
			if raw, err := os.ReadFile(file); err != nil || string(raw) != want {
				t.Fatal("conflict overwritten")
			}
		})
	}
}
