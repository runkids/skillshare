package profileapply

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestApplyDryRunDoesNotWriteState(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config.yaml"))
	for _, key := range []string{"XDG_CONFIG_HOME", "XDG_STATE_HOME", "XDG_DATA_HOME"} {
		t.Setenv(key, filepath.Join(home, key))
	}
	os.MkdirAll(filepath.Join(home, "skills"), 0o755)
	path := filepath.Join(home, "config.yaml")
	if err := os.WriteFile(path, []byte("source: "+filepath.Join(home, "skills")+"\nprofiles:\n  work: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := Apply(context.Background(), Request{Scope: Scope{ConfigPath: path}, Name: "work", DryRun: true})
	if err != nil || !result.Complete || result.Selection.Active != "work" {
		t.Fatalf("dry run = %+v, %v", result, err)
	}
	if _, err := os.Stat(filepath.Join(home, ".local", "state")); !os.IsNotExist(err) {
		t.Fatalf("dry run created state: %v", err)
	}
}
