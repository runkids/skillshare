package targetsummary

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
)

// A link to the user's own file on an agent's name is local, as sync reports it,
// not one of the agents skillshare linked. An extension replaces such a link.
func TestBuildSummary_CountsTheUsersLinkAsLocal(t *testing.T) {
	for _, ac := range []config.ResourceTargetConfig{{Mode: "merge"}, {Mode: "copy"}, {Mode: "copy", Extension: "up"}} {
		source, target, mine := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "tutor.md")
		for _, path := range []string{filepath.Join(source, "tutor.md"), mine} {
			if err := os.WriteFile(path, []byte("# Tutor"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink(mine, filepath.Join(target, "tutor.md")); err != nil {
			t.Skipf("file links unavailable: %v", err)
		}
		b, err := newBuilder(source, "", nil)
		if err != nil {
			t.Fatal(err)
		}

		summary, err := b.buildSummary("claude", target, target, ac)

		want := 1
		if ac.Extension != "" {
			want = 0
		}
		if err != nil || summary.ManagedCount != 0 || summary.LocalCount != want {
			t.Errorf("%+v: summary = %+v, %v; want 0 linked, %d local", ac, summary, err, want)
		}
	}
}
