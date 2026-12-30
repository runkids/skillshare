package clisource

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSplit(t *testing.T) {
	got, err := Split(`tool  skills install --dir "my skills" 'a"b' ""`)
	if want := []string{"tool", "skills", "install", "--dir", "my skills", `a"b`, ""}; err != nil || !slices.Equal(got, want) {
		t.Fatalf("Split = %q, %v; want %q", got, err, want)
	}
	for _, bad := range []string{"", "  ", `""`, "a | b", "a && b", "a; b", "a > f", "a $HOME", "a `b`", `a "b`, "a\nb"} {
		if got, err := Split(bad); err == nil {
			t.Errorf("Split(%q) = %q, want an error", bad, got)
		}
	}
}

func TestProvidersAreConsistent(t *testing.T) {
	seen := map[string]string{}
	for _, p := range providers {
		if (p.Repo == "") == (p.Command == "") {
			t.Errorf("%s needs exactly one of Repo and Command", p.ID)
		}
		if p.Command != "" {
			if got, ok := ForCommand(p.Command); !ok || got.ID != p.ID {
				t.Errorf("%s: command %q does not run its own CLI", p.ID, p.Command)
			}
		}
		for _, skill := range p.Skills {
			if other := seen[skill]; other != "" {
				t.Errorf("%s is listed by %s and %s", skill, other, p.ID)
			}
			seen[skill] = p.ID
		}
	}
}

func TestLocateFindsCLIInsideItsApp(t *testing.T) {
	apps := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	old := applicationDirs
	applicationDirs = func() []string { return []string{apps} }
	defer func() { applicationDirs = old }()

	if _, err := Locate("rex"); err == nil {
		t.Fatal("rex found before it is installed")
	}
	bin := filepath.Join(apps, "Rex.app", "Contents", "Helpers", "Rex Server.rex", "Contents", "MacOS", "rex")
	if err := os.MkdirAll(filepath.Dir(bin), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("x"), 0755); err != nil {
		t.Fatal(err)
	}
	if got, err := Locate("rex"); err != nil || got != bin {
		t.Fatalf("Locate = %q, %v; want %q", got, err, bin)
	}
	if _, err := Locate("./rex"); err == nil {
		t.Fatal("a relative path must be refused")
	}
}

func TestApprovalIsForTheExactCommand(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if err := Approve(dir, "tool install"); err != nil {
		t.Fatal(err)
	}
	if ok, err := Approved(dir, "tool install"); !ok || err != nil {
		t.Fatalf("approved command: %v, %v", ok, err)
	}
	if ok, _ := Approved(dir, "tool install --force"); ok {
		t.Fatal("a changed command must ask again")
	}
	if err := os.WriteFile(filepath.Join(dir, approvalsFile), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if ok, err := Approved(dir, "tool install"); ok || err == nil {
		t.Fatalf("a damaged list must not approve: %v, %v", ok, err)
	}
}

func TestForSourceTellsHerdrFromHerdrCore(t *testing.T) {
	for source, want := range map[string]string{
		"github.com/herdrdev/herdr/skills/herdr":           "herdr",
		"github.com/herdrdev/herdr-core/skills/herdr-core": "herdr-core",
	} {
		if got, ok := ForSource(source); !ok || got.ID != want {
			t.Errorf("ForSource(%q) = %q, want %q", source, got.ID, want)
		}
	}
}
