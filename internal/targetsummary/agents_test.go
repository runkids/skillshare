package targetsummary

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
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

func TestBuildSummaryOpenCodeTools(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	for name, body := range map[string]string{"native.md": "# Native", "review.md": "---\ntools: Read\n---\nReview"} {
		if err := os.WriteFile(filepath.Join(source, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := newBuilder(source, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	summary, err := b.buildSummary("opencode", target, target, config.ResourceTargetConfig{})
	if err != nil || summary.ExpectedCount != 1 {
		t.Fatalf("expected only native agent, got %+v, %v", summary, err)
	}
}

func TestBuildSummary_CountsConvertedAgentsByOutputName(t *testing.T) {
	root, target := t.TempDir(), t.TempDir()
	source := filepath.Join(root, ".skillshare", "agents")
	extension := filepath.Join(root, ".skillshare", "extensions", "review", "extension.yaml")
	for path, body := range map[string]string{filepath.Join(source, "guide.md"): "# Guide", extension: "run: [cat]\noutput_ext: agent.md\n"} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := newBuilder(source, root, nil)
	if err != nil {
		t.Fatal(err)
	}
	spec := &ssync.ExtensionSpec{Run: []string{"cat"}, Dir: root, Name: "review", OutputExt: "agent.md"}
	if _, err := ssync.SyncAgentsTransform(b.activeAgents, source, target, "copy", spec, false, false); err != nil {
		t.Fatal(err)
	}

	summary, err := b.buildSummary("claude", target, target, config.ResourceTargetConfig{Extension: "review"})

	if err != nil || summary.ManagedCount != 1 {
		t.Errorf("summary = %+v, %v; want 1 synced agent", summary, err)
	}
}
