package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/gitenv"
	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestOutgoingBlobs(t *testing.T) {
	dir := t.TempDir()
	gitExec(t, dir, "init")
	blobs, err := OutgoingBlobs(dir, []string{"team file.yaml"}, install.ParseOptions{})
	if err != nil || len(blobs) != 0 {
		t.Fatalf("unborn: %v %v", blobs, err)
	}
	path := filepath.Join(dir, "team file.yaml")
	for _, content := range []string{"first\n", "second\n"} {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		gitExec(t, dir, "add", "--", "team file.yaml")
		gitExec(t, dir, "commit", "-m", content)
	}
	gitExec(t, dir, "rm", "--", "team file.yaml")
	gitExec(t, dir, "commit", "-m", "remove")
	before := testutil.RunGit(t, dir, "status", "--porcelain")
	blobs, err = OutgoingBlobs(dir, []string{"team file.yaml"}, install.ParseOptions{})
	if err != nil || len(blobs) != 2 {
		t.Fatalf("outgoing: %+v %v", blobs, err)
	}
	for _, blob := range blobs {
		if blob.Path != "team file.yaml" || blob.ID == "" || blob.Commit == "" {
			t.Fatalf("bad blob: %+v", blob)
		}
	}
	if testutil.RunGit(t, dir, "status", "--porcelain") != before {
		t.Fatal("changed index")
	}
	gitExec(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	blobs, err = OutgoingBlobs(dir, []string{"team file.yaml"}, install.ParseOptions{})
	if err != nil || len(blobs) != 0 {
		t.Fatalf("published: %v %v", blobs, err)
	}
}

func TestOutgoingBlobsMergeResolution(t *testing.T) {
	dir := initTestRepo(t)
	gitExec(t, dir, "branch", "-M", "main")
	gitExec(t, dir, "checkout", "-b", "side")
	gitExec(t, dir, "commit", "--allow-empty", "-m", "side")
	gitExec(t, dir, "checkout", "main")
	gitExec(t, dir, "commit", "--allow-empty", "-m", "main")
	gitExec(t, dir, "merge", "--no-ff", "--no-commit", "side")
	if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte("merge bytes\n"), 0644); err != nil {
		t.Fatal(err)
	}
	gitExec(t, dir, "add", "team.yaml")
	gitExec(t, dir, "commit", "-m", "merge")
	blobs, err := OutgoingBlobs(dir, []string{"team.yaml"}, install.ParseOptions{})
	if err != nil || len(blobs) != 1 {
		t.Fatalf("merge: %+v %v", blobs, err)
	}
	expected := testutil.RunGit(t, dir, "rev-parse", "HEAD:team.yaml")
	if blobs[0].ID != expected {
		t.Fatalf("blob %s, want %s", blobs[0].ID, expected)
	}
}

func TestOutgoingBlobsLargeFile(t *testing.T) {
	dir := initTestRepo(t)
	for _, tc := range []struct{ name, data string }{{"small.yaml", "hello\n"}, {"large.yaml", strings.Repeat("x", (1<<20)+1)}} {
		if err := os.WriteFile(filepath.Join(dir, tc.name), []byte(tc.data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	gitExec(t, dir, "add", "small.yaml", "large.yaml")
	gitExec(t, dir, "commit", "-m", "blobs")
	blobs, err := OutgoingBlobs(dir, []string{"small.yaml", "large.yaml"}, install.ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(blobs) != 2 {
		t.Fatalf("blobs: %+v", blobs)
	}
	for _, b := range blobs {
		if b.Path == "large.yaml" && len(b.Text) != (1<<20)+1 || b.Path == "small.yaml" && b.Text != "hello\n" {
			t.Fatalf("blob: %+v", b)
		}
	}
}

func TestOutgoingBlobsMergeResolvedToSymlink(t *testing.T) {
	dir := initTestRepo(t)
	gitExec(t, dir, "branch", "-M", "main")
	path := filepath.Join(dir, "team.yaml")
	if err := os.WriteFile(path, []byte("base\n"), 0644); err != nil {
		t.Fatal(err)
	}
	gitExec(t, dir, "add", "team.yaml")
	gitExec(t, dir, "commit", "-m", "base")
	gitExec(t, dir, "checkout", "-b", "side")
	if err := os.WriteFile(path, []byte("side\n"), 0644); err != nil {
		t.Fatal(err)
	}
	gitExec(t, dir, "commit", "-am", "side")
	gitExec(t, dir, "checkout", "main")
	if err := os.WriteFile(path, []byte("main\n"), 0644); err != nil {
		t.Fatal(err)
	}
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
	gitExec(t, dir, "add", "team.yaml")
	gitExec(t, dir, "commit", "-m", "resolution")
	blobs, err := OutgoingBlobs(dir, []string{"team.yaml"}, install.ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	head := testutil.RunGit(t, dir, "rev-parse", "HEAD")
	for _, blob := range blobs {
		if blob.Commit == head {
			if !blob.Symlink || blob.Text != "clean.yaml" {
				t.Fatalf("merge resolution: %+v", blob)
			}
			return
		}
	}
	t.Fatal("merge resolution missing")
}
