package git

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/gitenv"
	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

// Every outgoing version is listed, a merge resolved to a symlink included,
// and commits the remote already has are left out.
func TestOutgoingBlobs(t *testing.T) {
	dir := initTestRepo(t)
	gitExec(t, dir, "branch", "-M", "main")
	name := "team file.yaml"
	path := filepath.Join(dir, name)
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("base\n")
	gitExec(t, dir, "add", "--", name)
	gitExec(t, dir, "commit", "-m", "base")
	gitExec(t, dir, "checkout", "-b", "side")
	write("side\n")
	gitExec(t, dir, "commit", "-am", "side")
	gitExec(t, dir, "checkout", "main")
	write("main\n")
	gitExec(t, dir, "commit", "-am", "main")
	cmd := gitenv.Command("merge", "--no-ff", "side")
	cmd.Dir = dir
	if err := cmd.Run(); err == nil {
		t.Fatal("expected merge conflict")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("clean.yaml", path); err != nil {
		t.Fatal(err)
	}
	gitExec(t, dir, "add", "--", name)
	gitExec(t, dir, "commit", "-m", "resolution")
	blobs, err := OutgoingBlobs(dir, []string{name}, install.ParseOptions{})
	if err != nil || len(blobs) != 4 {
		t.Fatalf("outgoing: %+v %v", blobs, err)
	}
	head := testutil.RunGit(t, dir, "rev-parse", "HEAD")
	for _, blob := range blobs {
		if blob.Path != name || (blob.Commit == head) != (blob.Symlink && blob.Text == "clean.yaml") {
			t.Fatalf("blob: %+v", blob)
		}
	}
	gitExec(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	if blobs, err := OutgoingBlobs(dir, []string{name}, install.ParseOptions{}); err != nil || len(blobs) != 0 {
		t.Fatalf("published: %+v %v", blobs, err)
	}
}

func TestOutgoingBlobsSubdirectoryAndCase(t *testing.T) {
	dir := initTestRepo(t)
	gitExec(t, dir, "config", "core.ignorecase", "true")
	sub := filepath.Join(dir, "skills")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(sub, "team.yaml")
	for _, content := range []string{"secret", "clean"} {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		gitExec(t, dir, "add", "skills/team.yaml")
		gitExec(t, dir, "commit", "-m", content)
	}
	for _, name := range []string{"team.yaml", "Team.yaml"} {
		t.Run(name, func(t *testing.T) {
			blobs, err := OutgoingBlobs(sub, []string{name}, install.ParseOptions{})
			if err != nil || len(blobs) != 2 || blobs[1].Path != "team.yaml" || blobs[1].Text != "secret" {
				t.Fatalf("outgoing: %+v %v", blobs, err)
			}
		})
	}
}
